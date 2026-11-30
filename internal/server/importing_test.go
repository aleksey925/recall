package server

import (
	"bytes"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aleksey925/recall/internal/csvio"
	"github.com/aleksey925/recall/internal/store"
)

func (ts *testServer) plan(s session, csv string, fields map[string]string) *httptest.ResponseRecorder {
	ts.t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("file", "greek_verbs.csv")
	require.NoError(ts.t, err)
	_, _ = part.Write([]byte(csv))
	for k, v := range fields {
		require.NoError(ts.t, mw.WriteField(k, v))
	}
	require.NoError(ts.t, mw.Close())
	return ts.do(http.MethodPost, "/api/import/plan", &body, s.write, func(r *http.Request) {
		r.Header.Set("Content-Type", mw.FormDataContentType())
	})
}

func statuses(p importPlan) []string {
	res := make([]string, 0, len(p.Rows))
	for _, row := range p.Rows {
		res = append(res, row.Status)
	}
	return res
}

const importFile = `"μπορώ";"боро";"мочь"
"ξέρω";"ксэро";"знать, уметь";"Το ξέρω.";"Я это знаю."
"μένω";"мэно";"жить, оставаться"
"ΜΠΟΡΏ";"";"мочь"
"τρώω";"троо";""
`

func seedVerbs(t *testing.T, ts *testServer, s session) int64 {
	t.Helper()
	c := ts.mkCategory(s, "Verbs")
	ts.call(s, http.MethodPost, "/api/words", `{"category_ids":[`+strconv.FormatInt(c, 10)+`],"term":"ξέρω","translation":"знать","examples":[]}`)
	ts.call(s, http.MethodPost, "/api/words", `{"category_ids":[`+strconv.FormatInt(c, 10)+`],"term":"μένω","transcription":"мэно","translation":"жить, оставаться","examples":[]}`)
	return c
}

func TestImportPlanStatuses(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	c := seedVerbs(t, ts, s)

	// act
	rec := ts.plan(s, importFile, map[string]string{"category_id": strconv.FormatInt(c, 10)})

	// assert
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	p := decode[importPlan](t, rec)
	assert.Equal(t, []string{StatusNew, StatusDuplicate, StatusSame, StatusInFileDup, StatusError}, statuses(p))
	assert.Equal(t, "no translation", p.Rows[4].Error)
	assert.Equal(t, "greek_verbs.csv", p.FileName)
	require.Len(t, p.Rows[1].Existing, 1)
	assert.Equal(t, "знать", p.Rows[1].Existing[0].Translation)
}

func TestRowErrorNamesTheProblem(t *testing.T) {
	tests := []struct {
		name string
		row  csvio.Row
		want string
	}{
		{name: "no word", row: csvio.Row{Term: " ", Translation: "мочь"}, want: "no word"},
		{name: "no translation", row: csvio.Row{Term: "μπορώ", Translation: " "}, want: "no translation"},
		{name: "too long word", row: csvio.Row{Term: strings.Repeat("α", 201), Translation: "мочь"},
			want: "term is longer than 200 characters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			_, cleanErr := store.CleanWord(store.WordFields{Term: tt.row.Term, Translation: tt.row.Translation})

			// act
			got := rowError(tt.row, cleanErr)

			// assert
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestImportPlanReadsOtherShapes(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	input := "word\ttranslation\n\xf3\xf0\xee\xea\t\xec\xe8\xf0\n\"broken\tvoid\n"

	// act
	rec := ts.plan(s, input, map[string]string{"name": "Pasted", "lang": "ru"})

	// assert
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	p := decode[importPlan](t, rec)
	assert.Equal(t, csvio.Format{Encoding: "Windows-1251", Separator: "tab", Header: true}, p.Format)
	assert.Equal(t, []planRow{
		{Line: 2, Term: "урок", Translation: "мир", Examples: []store.Example{}, Status: StatusNew},
		{Line: 3, Term: "broken void", Examples: []store.Example{}, Status: StatusError, Error: "broken quotes"},
	}, p.Rows)
}

func TestImportPlanErrors(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	ts.mkCategory(s, "Verbs")
	tests := []struct {
		name   string
		csv    string
		fields map[string]string
		status int
		code   string
	}{
		{name: "taken name", csv: importFile, fields: map[string]string{"name": "verbs", "lang": "el"}, status: http.StatusConflict,
			code: "name_taken"},
		{name: "not text", csv: "\x00\x01\x02\x03\x04\x05", fields: map[string]string{"name": "New", "lang": "el"},
			status: http.StatusBadRequest, code: "validation"},
		{name: "unknown category", csv: importFile, fields: map[string]string{"category_id": "999"}, status: http.StatusNotFound,
			code: "not_found"},
		{name: "unknown icon", csv: importFile, fields: map[string]string{"name": "New", "lang": "el", "icon": "unicorn"},
			status: http.StatusBadRequest, code: "validation"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// act
			rec := ts.plan(s, tt.csv, tt.fields)

			// assert
			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			assert.Equal(t, tt.code, decode[errorBody](t, rec).Error.Code)
		})
	}
}

func wordsOf(t *testing.T, ts *testServer, user string, categoryID int64) map[string]store.Word {
	t.Helper()
	_, words, err := ts.store.CategoryWords(t.Context(), user, categoryID)
	require.NoError(t, err)
	res := map[string]store.Word{}
	for _, w := range words {
		res[w.Term] = w
	}
	return res
}

func TestImportApplyRules(t *testing.T) {
	tests := []struct {
		name      string
		rule      string
		overrides map[string]string
		check     func(t *testing.T, words map[string]store.Word, sum store.ImportSummary)
	}{
		{name: "skip", rule: "skip", check: func(t *testing.T, words map[string]store.Word, sum store.ImportSummary) {
			assert.Equal(t, "знать", words["ξέρω"].Translation)
			assert.Equal(t, store.ImportSummary{CategoryID: sum.CategoryID, Added: 1, Skipped: 1}, sum)
		}},
		{name: "update", rule: "update", check: func(t *testing.T, words map[string]store.Word, _ store.ImportSummary) {
			assert.Equal(t, "знать, уметь", words["ξέρω"].Translation)
			assert.Equal(t, "ксэро", words["ξέρω"].Transcription)
			assert.Len(t, words["ξέρω"].Examples, 1)
		}},
		{name: "merge", rule: "merge", check: func(t *testing.T, words map[string]store.Word, _ store.ImportSummary) {
			assert.Equal(t, "знать", words["ξέρω"].Translation)
			assert.Equal(t, "ксэро", words["ξέρω"].Transcription)
			assert.Len(t, words["ξέρω"].Examples, 1)
		}},
		{name: "add", rule: "add", check: func(t *testing.T, words map[string]store.Word, sum store.ImportSummary) {
			assert.Equal(t, 2, sum.Added)
		}},
		{name: "override one line", rule: "skip", overrides: map[string]string{"2": "update"},
			check: func(t *testing.T, words map[string]store.Word, _ store.ImportSummary) {
				assert.Equal(t, "знать, уметь", words["ξέρω"].Translation)
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			ts := newTestServer(t)
			s := ts.login(alice)
			c := seedVerbs(t, ts, s)
			p := decode[importPlan](t, ts.plan(s, importFile, map[string]string{"category_id": strconv.FormatInt(c, 10)}))
			overrides := "{}"
			if tt.overrides != nil {
				overrides = `{"2":"` + tt.overrides["2"] + `"}`
			}

			// act
			rec := ts.call(s, http.MethodPost, "/api/import/apply",
				`{"plan_id":"`+p.ID+`","lines":[1,2,5],"rule":"`+tt.rule+`","overrides":`+overrides+`}`)

			// assert
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			res := decode[struct {
				Summary store.ImportSummary `json:"summary"`
			}](t, rec)
			tt.check(t, wordsOf(t, ts, alice, c), res.Summary)
		})
	}
}

func TestImportApplyTwiceAndExpired(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	p := decode[importPlan](t, ts.plan(s, importFile, map[string]string{"name": "Fresh", "lang": "el"}))
	old := decode[importPlan](t, ts.plan(s, importFile, map[string]string{"name": "Other", "lang": "el"}))
	ts.web.plans.items[old.ID].created = time.Now().Add(-planTTL - time.Minute)
	body := `{"plan_id":"` + p.ID + `","lines":[1,2,3],"rule":"skip","study":true}`

	// act
	first := ts.call(s, http.MethodPost, "/api/import/apply", body)
	second := ts.call(s, http.MethodPost, "/api/import/apply", body)
	expired := ts.call(s, http.MethodPost, "/api/import/apply", `{"plan_id":"`+old.ID+`","lines":[1]}`)

	// assert
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	assert.Equal(t, http.StatusGone, second.Code)
	assert.Equal(t, "plan_expired", decode[errorBody](t, second).Error.Code)
	assert.Equal(t, http.StatusGone, expired.Code)
	changes := decode[writeResponse](t, first).Changes
	assert.Len(t, changes["categories"], 1)
	assert.Len(t, changes["words"], 3)
	assert.Len(t, changes["study_set"], 1)
}

func TestImportApplyStudyAndStartLearning(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		wantStudy int
		wantCards int
	}{
		{name: "neither", body: `"study":false,"start_learning":false`},
		{name: "study only", body: `"study":true`, wantStudy: 1},
		{name: "start learning only", body: `"start_learning":true`, wantCards: 3},
		{name: "both", body: `"study":true,"start_learning":true`, wantStudy: 1, wantCards: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			ts := newTestServer(t)
			s := ts.login(alice)
			p := decode[importPlan](t, ts.plan(s, importFile, map[string]string{"name": "Fresh", "lang": "el"}))

			// act
			rec := ts.call(s, http.MethodPost, "/api/import/apply", `{"plan_id":"`+p.ID+`","lines":[1,2,3],`+tt.body+`}`)

			// assert
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			changes := decode[writeResponse](t, rec).Changes
			study, _ := changes["study_set"].([]any)
			cards, _ := changes["cards"].([]any)
			assert.Len(t, study, tt.wantStudy)
			assert.Len(t, cards, tt.wantCards)
		})
	}
}

func TestImportUndo(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	c := seedVerbs(t, ts, s)
	p := decode[importPlan](t, ts.plan(s, importFile, map[string]string{"category_id": strconv.FormatInt(c, 10)}))
	applied := ts.call(s, http.MethodPost, "/api/import/apply", `{"plan_id":"`+p.ID+`","lines":[1,2],"rule":"update"}`)
	undoID := decode[writeResponse](t, applied).UndoID

	// act
	rec := ts.call(s, http.MethodPost, "/api/undo/"+undoID, "")

	// assert
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	words := wordsOf(t, ts, alice, c)
	assert.Len(t, words, 2)
	assert.Equal(t, "знать", words["ξέρω"].Translation)
}

func TestImportIntoANewCategoryKeepsItsIcon(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	p := decode[importPlan](t, ts.plan(s, importFile, map[string]string{"name": "Fresh", "lang": "el", "icon": "dog"}))

	// act
	rec := ts.call(s, http.MethodPost, "/api/import/apply", `{"plan_id":"`+p.ID+`","lines":[1]}`)

	// assert
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	categories := decode[writeResponse](t, rec).Changes["categories"].([]any)
	require.Len(t, categories, 1)
	assert.Equal(t, "dog", categories[0].(map[string]any)["icon"])
}

func TestImportUndoRemovesANewCategory(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	p := decode[importPlan](t, ts.plan(s, importFile, map[string]string{"name": "Fresh", "lang": "el"}))
	applied := decode[writeResponse](t, ts.call(s, http.MethodPost, "/api/import/apply", `{"plan_id":"`+p.ID+`","lines":[1]}`))

	// act
	rec := ts.call(s, http.MethodPost, "/api/undo/"+applied.UndoID, "")

	// assert
	require.Equal(t, http.StatusOK, rec.Code)
	snap := decode[map[string]any](t, ts.do(http.MethodGet, "/api/offline/snapshot", nil, s.apply))
	assert.Empty(t, snap["categories"])
}

func TestImportAnErrorRowLeavesItsTermToTheNextRow(t *testing.T) {
	// arrange
	rows := []csvio.Row{{Line: 1, Term: "σπίτι"}, {Line: 2, Term: "σπίτι", Translation: "дом"}}

	// act
	res := classify(rows, nil)

	// assert
	assert.Equal(t, []string{StatusError, StatusNew}, []string{res[0].Status, res[1].Status})
}

func TestExportThenImportGivesTheSameWords(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	c := seedVerbs(t, ts, s)
	ts.call(s, http.MethodPost, "/api/words", `{"category_ids":[`+strconv.FormatInt(c, 10)+`],"term":"πίνω","translation":"пить","examples":[{"text":"Πίνω #νερό#.","translation":"Я пью воду."}]}`)

	// act
	export := ts.do(http.MethodGet, idPath("/api/categories/{id}/export.csv", c), nil, s.apply)
	p := decode[importPlan](t, ts.plan(s, export.Body.String(), map[string]string{"name": "Copy", "lang": "el"}))
	lines := make([]string, 0, len(p.Rows))
	for _, row := range p.Rows {
		lines = append(lines, strconv.Itoa(row.Line))
	}
	applied := ts.call(s, http.MethodPost, "/api/import/apply", `{"plan_id":"`+p.ID+`","lines":[`+strings.Join(lines, ",")+`],"rule":"add"}`)

	// assert
	require.Equal(t, http.StatusOK, export.Code)
	assert.Equal(t, "attachment; filename=Verbs.csv", export.Header().Get("Content-Disposition"))
	res := decode[struct {
		Summary store.ImportSummary `json:"summary"`
	}](t, applied)
	original := wordsOf(t, ts, alice, c)
	copied := wordsOf(t, ts, alice, res.Summary.CategoryID)
	require.Len(t, copied, len(original))
	for term, w := range original {
		assert.Equal(t, w.Translation, copied[term].Translation)
		assert.Equal(t, w.Transcription, copied[term].Transcription)
		assert.Equal(t, w.Examples, copied[term].Examples)
	}
}

func TestExportFileNameIsSafe(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	c := ts.mkCategory(s, "Греческий: глаголы/1")

	// act
	rec := ts.do(http.MethodGet, idPath("/api/categories/{id}/export.csv", c), nil, s.apply)

	// assert
	_, params, err := mime.ParseMediaType(rec.Header().Get("Content-Disposition"))
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"filename": "Греческий_ глаголы_1.csv"}, params)
	assert.Equal(t, 1, strings.Count(rec.Header().Get("Content-Disposition"), "filename"))
	assert.Empty(t, rec.Body.String())
}

func TestBobAndAlicesImportAndExport(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	a := ts.login(alice)
	b := ts.login(bob)
	private := ts.mkCategory(a, "Private")
	alicePlan := decode[importPlan](t, ts.plan(a, importFile, map[string]string{"name": "Fresh", "lang": "el"}))

	// act
	intoPrivate := ts.plan(b, importFile, map[string]string{"category_id": strconv.FormatInt(private, 10)})
	exportPrivate := ts.do(http.MethodGet, idPath("/api/categories/{id}/export.csv", private), nil, b.apply)
	useAlicesPlan := ts.call(b, http.MethodPost, "/api/import/apply", `{"plan_id":"`+alicePlan.ID+`","lines":[1]}`)

	// assert
	assert.Equal(t, http.StatusNotFound, intoPrivate.Code)
	assert.Equal(t, http.StatusNotFound, exportPrivate.Code)
	assert.Equal(t, http.StatusGone, useAlicesPlan.Code)
}

func TestImportUseExistingPutsTheWordIntoTheTarget(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	verbs := seedVerbs(t, ts, s)
	target := ts.mkCategory(s, "Fresh")
	p := decode[importPlan](t, ts.plan(s, importFile, map[string]string{"category_id": strconv.FormatInt(target, 10)}))
	existing := wordsOf(t, ts, alice, verbs)["ξέρω"]

	// act
	applied := ts.call(s, http.MethodPost, "/api/import/apply", `{"plan_id":"`+p.ID+`","lines":[2],"rule":"use"}`)
	undone := ts.call(s, http.MethodPost, "/api/undo/"+decode[writeResponse](t, applied).UndoID, "")

	// assert
	require.Equal(t, http.StatusOK, applied.Code, applied.Body.String())
	sum := decode[struct {
		Summary store.ImportSummary `json:"summary"`
	}](t, applied).Summary
	assert.Equal(t, store.ImportSummary{CategoryID: target, Used: 1}, sum)
	linked := decode[writeResponse](t, applied).Changes["words"].([]any)
	require.Len(t, linked, 1)
	assert.Equal(t, []any{float64(verbs), float64(target)}, linked[0].(map[string]any)["categories"])
	require.Equal(t, http.StatusOK, undone.Code, undone.Body.String())
	assert.Empty(t, wordsOf(t, ts, alice, target))
	own, err := ts.store.OwnWordsInLang(t.Context(), alice, "el")
	require.NoError(t, err)
	var categories []int64
	for _, w := range own {
		if w.ID == existing.ID {
			categories = w.Categories
		}
	}
	assert.Equal(t, []int64{verbs}, categories)
}
