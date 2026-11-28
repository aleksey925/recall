package server

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aleksey925/recall/internal/csvio"
	"github.com/aleksey925/recall/internal/search"
	"github.com/aleksey925/recall/internal/store"
)

const (
	planTTL         = 30 * time.Minute
	plansPerUser    = 5
	maxImportUpload = csvio.MaxBytes + 64<<10

	StatusNew       = "new"
	StatusDuplicate = "duplicate"
	StatusSame      = "same"
	StatusInFileDup = "in_file_dup"
	StatusError     = "error"
)

var errPlanExpired = errors.New("the import plan is gone, choose the file again")

type importTarget struct {
	CategoryID int64  `json:"category_id,omitempty"`
	Name       string `json:"name"`
	Lang       string `json:"lang"`
	Icon       string `json:"icon,omitempty"`
	New        bool   `json:"new"`
}

type planRow struct {
	Line          int             `json:"line"`
	Term          string          `json:"term"`
	Transcription string          `json:"transcription"`
	Translation   string          `json:"translation"`
	Examples      []store.Example `json:"examples"`
	Status        string          `json:"status"`
	Error         string          `json:"error,omitempty"`
	Existing      []store.Word    `json:"existing,omitempty"`
}

type importPlan struct {
	ID       string       `json:"plan_id"`
	FileName string       `json:"file_name"`
	Format   csvio.Format `json:"format"`
	Target   importTarget `json:"target"`
	Rows     []planRow    `json:"rows"`
	user     string
	created  time.Time
}

type plans struct {
	mu    sync.Mutex
	items map[string]*importPlan
}

func (p *plans) put(plan *importPlan) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.items == nil {
		p.items = map[string]*importPlan{}
	}
	p.sweep(plan.created)
	var oldest *importPlan
	count := 0
	for _, other := range p.items {
		if other.user == plan.user {
			count++
			if oldest == nil || other.created.Before(oldest.created) {
				oldest = other
			}
		}
	}
	if count >= plansPerUser && oldest != nil {
		delete(p.items, oldest.ID)
	}
	p.items[plan.ID] = plan
}

func (p *plans) take(user, id string, now time.Time) (*importPlan, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sweep(now)
	plan, ok := p.items[id]
	if !ok || plan.user != user {
		return nil, false
	}
	delete(p.items, id)
	return plan, true
}

func (p *plans) sweep(now time.Time) {
	for id, plan := range p.items {
		if now.Sub(plan.created) > planTTL {
			delete(p.items, id)
		}
	}
}

func newPlanID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (wb *Web) apiImportPlan(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImportUpload)
	file, header, err := r.FormFile("file")
	if err != nil {
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			fail(w, r, err)
			return
		}
		fail(w, r, &store.ValidationError{Field: "file", Message: "is required"})
		return
	}
	defer file.Close()
	user := currentUser(r)
	target, err := wb.importTarget(r, user)
	if err != nil {
		fail(w, r, err)
		return
	}
	table, err := csvio.Read(file)
	if err != nil {
		fail(w, r, &store.ValidationError{Field: "file", Message: err.Error()})
		return
	}
	existing, err := wb.Store.OwnWordsInLang(r.Context(), user, target.Lang)
	if err != nil {
		fail(w, r, err)
		return
	}
	plan := &importPlan{ID: newPlanID(), FileName: path.Base(header.Filename), Format: table.Format, Target: target,
		Rows: classify(table.Rows, existing), user: user, created: time.Now()}
	wb.plans.put(plan)
	writeJSON(w, plan)
}

func (wb *Web) importTarget(r *http.Request, user string) (importTarget, error) {
	if raw := r.FormValue("category_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return importTarget{}, store.ErrNotFound
		}
		c, err := wb.Store.Category(r.Context(), user, id)
		if err != nil {
			return importTarget{}, err
		}
		if !c.OwnedBy(user) {
			return importTarget{}, store.ErrNotOwner
		}
		return importTarget{CategoryID: c.ID, Name: c.Name, Lang: c.Lang}, nil
	}
	name, err := store.CleanName(r.FormValue("name"))
	if err != nil {
		return importTarget{}, err
	}
	lang, err := store.CleanLang(r.FormValue("lang"))
	if err != nil {
		return importTarget{}, err
	}
	if _, err = store.CleanIcon(r.FormValue("icon")); err != nil {
		return importTarget{}, err
	}
	taken, err := wb.Store.CategoryNameTaken(r.Context(), user, name, lang)
	if err != nil {
		return importTarget{}, err
	}
	if taken {
		return importTarget{}, store.ErrNameTaken
	}
	return importTarget{Name: name, Lang: lang, Icon: r.FormValue("icon"), New: true}, nil
}

func toExamples(examples []csvio.Example) []store.Example {
	res := make([]store.Example, 0, len(examples))
	for _, ex := range examples {
		res = append(res, store.Example{Text: ex.Text, Translation: ex.Translation})
	}
	return res
}

func rowError(row csvio.Row) string {
	if row.Problem != "" {
		return row.Problem
	}
	fields := store.WordFields{Term: row.Term, Transcription: row.Transcription, Translation: row.Translation,
		Examples: toExamples(row.Examples)}
	if _, err := store.CleanWord(fields); err != nil {
		if verr, ok := errors.AsType[*store.ValidationError](err); ok {
			switch {
			case verr.Field == "term" && strings.TrimSpace(row.Term) == "":
				return "no word"
			case verr.Field == "translation" && strings.TrimSpace(row.Translation) == "":
				return "no translation"
			default:
				return verr.Field + " " + verr.Message
			}
		}
		return err.Error()
	}
	return ""
}

func sameWord(w store.Word, row planRow) bool {
	if w.Term != row.Term || w.Transcription != row.Transcription || w.Translation != row.Translation ||
		len(w.Examples) != len(row.Examples) {
		return false
	}
	for i, ex := range w.Examples {
		if ex != row.Examples[i] {
			return false
		}
	}
	return true
}

func classify(rows []csvio.Row, existing []store.Word) []planRow {
	byNorm := map[string][]store.Word{}
	for _, w := range existing {
		key := search.Norm(w.Term)
		byNorm[key] = append(byNorm[key], w)
	}
	seen := map[string]bool{}
	res := make([]planRow, 0, len(rows))
	for _, row := range rows {
		cleaned, _ := store.CleanWord(store.WordFields{Term: row.Term, Transcription: row.Transcription,
			Translation: row.Translation, Examples: toExamples(row.Examples)})
		pr := planRow{Line: row.Line, Term: cleaned.Term, Transcription: cleaned.Transcription, Translation: cleaned.Translation,
			Examples: cleaned.Examples}
		if pr.Examples == nil {
			pr.Examples = []store.Example{}
		}
		key := search.Norm(row.Term)
		switch msg := rowError(row); {
		case msg != "":
			pr.Status, pr.Error = StatusError, msg
		case seen[key]:
			pr.Status = StatusInFileDup
		case len(byNorm[key]) > 0:
			pr.Status, pr.Existing = StatusDuplicate, byNorm[key]
			for _, w := range byNorm[key] {
				if sameWord(w, pr) {
					pr.Status = StatusSame
				}
			}
		default:
			pr.Status = StatusNew
		}
		if key != "" {
			seen[key] = true
		}
		res = append(res, pr)
	}
	return res
}

type applyRequest struct {
	PlanID        string            `json:"plan_id"`
	Lines         []int             `json:"lines"`
	Rule          string            `json:"rule"`
	Overrides     map[string]string `json:"overrides"`
	StartLearning bool              `json:"start_learning"`
}

func (wb *Web) apiImportApply(w http.ResponseWriter, r *http.Request) {
	var req applyRequest
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	if req.Rule == "" {
		req.Rule = store.RuleSkip
	}
	if !store.ValidRule(req.Rule) {
		fail(w, r, &store.ValidationError{Field: "rule", Message: "must be skip, use, update, merge or add"})
		return
	}
	for _, rule := range req.Overrides {
		if !store.ValidRule(rule) {
			fail(w, r, &store.ValidationError{Field: "overrides", Message: "must be skip, use, update, merge or add"})
			return
		}
	}
	user := currentUser(r)
	plan, ok := wb.plans.take(user, req.PlanID, time.Now())
	if !ok {
		fail(w, r, errPlanExpired)
		return
	}
	chosen := map[int]bool{}
	for _, line := range req.Lines {
		chosen[line] = true
	}
	var rows []store.ImportRow
	for _, row := range plan.Rows {
		if !chosen[row.Line] || row.Status == StatusError {
			continue
		}
		rule := req.Rule
		if override, found := req.Overrides[strconv.Itoa(row.Line)]; found {
			rule = override
		}
		rows = append(rows, store.ImportRow{Line: row.Line, Rule: rule, Fields: store.WordFields{
			Term: row.Term, Transcription: row.Transcription, Translation: row.Translation, Examples: row.Examples}})
	}
	target := store.ImportTarget{CategoryID: plan.Target.CategoryID, Name: plan.Target.Name, Lang: plan.Target.Lang,
		Icon: plan.Target.Icon}
	wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
		summary, undoID, err := tx.Import(user, target, rows, req.StartLearning)
		return result{"undo_id": undoID, "summary": summary}, err
	})
}

var unsafeFileChars = strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", `"`, "_", "<", "_", ">", "_",
	"|", "_", "\x00", "_", "\r", "_", "\n", "_")

func (wb *Web) apiExport(w http.ResponseWriter, r *http.Request, id int64) {
	c, words, err := wb.Store.CategoryWords(r.Context(), currentUser(r), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	rows := make([]csvio.Row, 0, len(words))
	for _, word := range words {
		examples := make([]csvio.Example, 0, len(word.Examples))
		for _, ex := range word.Examples {
			examples = append(examples, csvio.Example{Text: ex.Text, Translation: ex.Translation})
		}
		rows = append(rows, csvio.Row{Term: word.Term, Transcription: word.Transcription, Translation: word.Translation,
			Examples: examples})
	}
	name := unsafeFileChars.Replace(c.Name) + ".csv"
	h := w.Header()
	h.Set("Content-Type", "text/csv; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name})+
		"; filename*=UTF-8''"+url.PathEscape(name))
	if err = csvio.Write(w, rows); err != nil {
		log.Printf("[DEBUG] write the export of category %d: %v", id, err)
	}
}
