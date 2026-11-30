package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/aleksey925/recall/internal/search"
	"github.com/aleksey925/recall/internal/srs"
)

const (
	RuleSkip   = "skip"
	RuleUpdate = "update"
	RuleMerge  = "merge"
	RuleAdd    = "add"
	RuleUse    = "use"
)

func ValidRule(rule string) bool {
	return slices.Contains([]string{RuleSkip, RuleUse, RuleUpdate, RuleMerge, RuleAdd}, rule)
}

type ImportRow struct {
	Line   int
	Fields WordFields
	Rule   string
}

type ImportTarget struct {
	CategoryID int64
	Name       string
	Lang       string
	Icon       string
}

type ImportOptions struct {
	Study         bool
	StartLearning bool
}

type ImportSummary struct {
	CategoryID int64 `json:"category_id"`
	Added      int   `json:"added"`
	Used       int   `json:"used"`
	Updated    int   `json:"updated"`
	Skipped    int   `json:"skipped"`
}

type importUndo struct {
	Rev         int64          `json:"rev"`
	CategoryID  int64          `json:"category_id,omitempty"`
	NewCategory bool           `json:"new_category,omitempty"`
	StudyAdded  bool           `json:"study_added,omitempty"`
	Created     []int64        `json:"created,omitempty"`
	Linked      []int64        `json:"linked,omitempty"`
	Previous    []previousWord `json:"previous,omitempty"`
	Started     []startedCard  `json:"started,omitempty"`
}

type startedCard struct {
	WordID   int64 `json:"word_id"`
	Previous *Card `json:"previous"`
}

type previousWord struct {
	ID            int64     `json:"id"`
	Transcription string    `json:"transcription"`
	Translation   string    `json:"translation"`
	Examples      []Example `json:"examples"`
	Edited        bool      `json:"edited"`
}

func (s *Store) OwnWordsInLang(ctx context.Context, user, lang string) ([]Word, error) {
	var words []Word
	err := s.view(ctx, func(tx *Tx) error {
		var err error
		const where = "owner = ? AND lang = ? AND deleted_at IS NULL"
		if words, err = tx.words(where+" ORDER BY id", user, lang); err != nil {
			return err
		}
		links, err := tx.links("word_id IN (SELECT id FROM words WHERE "+where+")", "added_at, category_id", user, lang)
		if err != nil {
			return err
		}
		byID := make(map[int64]int, len(words))
		for i, w := range words {
			byID[w.ID] = i
		}
		for _, l := range links {
			words[byID[l.WordID]].Categories = append(words[byID[l.WordID]].Categories, l.CategoryID)
		}
		return nil
	})
	return words, err
}

func (s *Store) CategoryWords(ctx context.Context, user string, categoryID int64) (Category, []Word, error) {
	var c Category
	var words []Word
	err := s.view(ctx, func(tx *Tx) error {
		var err error
		if c, err = tx.OwnCategory(user, categoryID); err != nil {
			return err
		}
		words, err = tx.words(`id IN (SELECT word_id FROM word_categories WHERE category_id = ?)
			AND deleted_at IS NULL ORDER BY created_at, id`, categoryID)
		return err
	})
	return c, words, err
}

func (tx *Tx) words(where string, args ...any) ([]Word, error) {
	rows, err := tx.query("SELECT "+wordColumns+" FROM words WHERE "+where, args...)
	if err != nil {
		return nil, err
	}
	var res []Word
	for rows.Next() {
		w, scanErr := scanWord(rows)
		if scanErr != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan word: %w", scanErr)
		}
		res = append(res, w)
	}
	return res, closeRows(rows)
}

func (tx *Tx) ownDuplicates(user, lang, term string) ([]Word, error) {
	return tx.words("owner = ? AND lang = ? AND term_norm = ? AND deleted_at IS NULL ORDER BY id", user, lang, search.Norm(term))
}

func closestDuplicate(dups []Word, fields WordFields) Word {
	for _, w := range dups {
		if search.Norm(w.Translation) == search.Norm(fields.Translation) {
			return w
		}
	}
	return dups[0]
}

func (tx *Tx) Import(user string, target ImportTarget, rows []ImportRow, opts ImportOptions) (ImportSummary, string, error) {
	undo := importUndo{Rev: tx.rev}
	var category Category
	var err error
	if target.CategoryID == 0 {
		if category, err = tx.NewCategory(user, target.Name, target.Lang, target.Icon, false); err != nil {
			return ImportSummary{}, "", err
		}
		undo.NewCategory = true
	} else if category, err = tx.OwnCategory(user, target.CategoryID); err != nil {
		return ImportSummary{}, "", err
	}
	undo.CategoryID = category.ID
	sum := ImportSummary{CategoryID: category.ID}
	for _, row := range rows {
		id, rowErr := tx.importRow(user, category, row, &undo, &sum)
		if rowErr != nil {
			return ImportSummary{}, "", fmt.Errorf("line %d: %w", row.Line, rowErr)
		}
		if opts.StartLearning && id != 0 {
			if startErr := tx.startImported(user, id, &undo); startErr != nil {
				return ImportSummary{}, "", startErr
			}
		}
	}
	_, active, err := tx.StudyEntry(user, category.ID)
	if err != nil {
		return ImportSummary{}, "", err
	}
	if opts.Study && !active {
		if addErr := tx.StudyAdd(user, category.ID, tx.now); addErr != nil {
			return ImportSummary{}, "", addErr
		}
		undo.StudyAdded = true
	}
	undoID, err := tx.SaveUndo(user, UndoImport, undo)
	return sum, undoID, err
}

func (tx *Tx) importRow(user string, category Category, row ImportRow, undo *importUndo, sum *ImportSummary) (int64, error) {
	fields, err := CleanWord(row.Fields)
	if err != nil {
		return 0, err
	}
	dups, err := tx.ownDuplicates(user, category.Lang, fields.Term)
	if err != nil {
		return 0, err
	}
	if len(dups) > 0 && row.Rule != RuleAdd {
		existing := closestDuplicate(dups, fields)
		if err = tx.importDuplicate(existing, category, fields, row.Rule, undo, sum); err != nil || row.Rule == RuleSkip {
			return 0, err
		}
		return existing.ID, nil
	}
	id, err := tx.insertWord(&user, category.Lang, fields)
	if err != nil {
		return 0, err
	}
	if _, err = tx.insertLink(id, category.ID); err != nil {
		return 0, err
	}
	undo.Created = append(undo.Created, id)
	sum.Added++
	return id, nil
}

func (tx *Tx) startImported(user string, wordID int64, undo *importUndo) error {
	c, err := tx.Card(user, wordID, srs.Forward)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	var prev *Card
	if err == nil && c.DeletedAt == nil {
		if c.State != srs.StateQueued && c.State != srs.StatePaused || c.State == srs.StateQueued && c.Priority > 0 {
			return nil
		}
		prev = &c
	}
	next := Card{WordID: wordID, Direction: srs.Forward, Ease: srs.EaseStart}
	if prev != nil {
		next = *prev
	}
	next.State, next.Priority = srs.StateQueued, tx.now
	if putErr := tx.PutCard(user, next); putErr != nil {
		return putErr
	}
	undo.Started = append(undo.Started, startedCard{WordID: wordID, Previous: prev})
	return nil
}

func (tx *Tx) importDuplicate(existing Word, category Category, fields WordFields, rule string, undo *importUndo,
	sum *ImportSummary) error {
	next := WordFields{Term: existing.Term, Transcription: existing.Transcription, Translation: existing.Translation,
		Examples: existing.Examples}
	switch rule {
	case RuleUse:
		sum.Used++
	case RuleUpdate:
		next.Transcription, next.Translation, next.Examples = fields.Transcription, fields.Translation, fields.Examples
		sum.Updated++
	case RuleMerge:
		next = mergeFields(existing, fields)
		sum.Updated++
	default:
		sum.Skipped++
		return nil
	}
	linked, err := tx.linkAndTouch(existing.ID, category.ID)
	if err != nil {
		return err
	}
	if linked {
		undo.Linked = append(undo.Linked, existing.ID)
	}
	if rule == RuleUse {
		return nil
	}
	prev := previousWord{ID: existing.ID, Transcription: existing.Transcription, Translation: existing.Translation,
		Examples: existing.Examples}
	if err = tx.queryRow("SELECT edited FROM words WHERE id = ?", existing.ID).Scan(&prev.Edited); err != nil {
		return fmt.Errorf("read edited: %w", err)
	}
	undo.Previous = append(undo.Previous, prev)
	changed := next.Transcription != existing.Transcription || next.Translation != existing.Translation ||
		!slices.Equal(next.Examples, existing.Examples)
	_, err = tx.exec(`UPDATE words SET transcription = ?, translation = ?, examples = ?, edited = edited OR ?,
		updated_at = ?, rev = ? WHERE id = ?`, next.Transcription, next.Translation,
		examplesJSON(next.Examples), changed, tx.now, tx.rev, existing.ID)
	return err
}

func mergeFields(existing Word, row WordFields) WordFields {
	next := WordFields{Term: existing.Term, Transcription: existing.Transcription, Translation: existing.Translation,
		Examples: slices.Clone(existing.Examples)}
	if next.Transcription == "" {
		next.Transcription = row.Transcription
	}
	if next.Translation == "" {
		next.Translation = row.Translation
	}
	for _, ex := range row.Examples {
		if !slices.Contains(next.Examples, ex) && len(next.Examples) < MaxExamples {
			next.Examples = append(next.Examples, ex)
		}
	}
	return next
}

func (tx *Tx) undoImport(user string, payload json.RawMessage) error {
	var undo importUndo
	if err := json.Unmarshal(payload, &undo); err != nil {
		return fmt.Errorf("decode import undo: %w", err)
	}
	if err := tx.undoStarted(user, undo); err != nil {
		return err
	}
	for _, prev := range slices.Backward(undo.Previous) {
		if _, err := tx.exec(`UPDATE words SET transcription = ?, translation = ?, examples = ?, edited = ?, updated_at = ?,
			rev = ? WHERE id = ? AND deleted_at IS NULL AND rev IN (?, ?)`, prev.Transcription, prev.Translation,
			examplesJSON(prev.Examples), prev.Edited, tx.now, tx.rev, prev.ID, undo.Rev, tx.rev); err != nil {
			return err
		}
	}
	for _, id := range slices.Concat(undo.Created, undo.Linked) {
		if _, err := tx.removeLinks("word_id = ? AND category_id = ?", id, undo.CategoryID); err != nil {
			return err
		}
	}
	if undo.StudyAdded {
		if err := tx.StudyRemove(user, undo.CategoryID); err != nil {
			return err
		}
	}
	if undo.NewCategory {
		if _, err := tx.DeleteCategory(user, undo.CategoryID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) CategoryNameTaken(ctx context.Context, user, name, lang string) (bool, error) {
	var taken bool
	err := s.view(ctx, func(tx *Tx) error {
		var err error
		taken, err = tx.nameTaken(user, lang, name, 0)
		return err
	})
	return taken, err
}

func (s *Store) Category(ctx context.Context, user string, id int64) (Category, error) {
	var c Category
	err := s.view(ctx, func(tx *Tx) error {
		var err error
		c, err = tx.OwnCategory(user, id)
		return err
	})
	return c, err
}

func (tx *Tx) undoStarted(user string, undo importUndo) error {
	for _, started := range undo.Started {
		c, err := tx.Card(user, started.WordID, srs.Forward)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if c.DeletedAt != nil || c.Rev != undo.Rev {
			continue
		}
		if started.Previous == nil {
			err = tx.DeleteCard(user, started.WordID, srs.Forward)
		} else {
			err = tx.PutCard(user, *started.Previous)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
