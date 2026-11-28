package server

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type writeResponse struct {
	ID      int64          `json:"id"`
	UndoID  string         `json:"undo_id"`
	ImageID int64          `json:"image_id"`
	Changes map[string]any `json:"changes"`
}

func (ts *testServer) call(s session, method, target, body string) *httptest.ResponseRecorder {
	ts.t.Helper()
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
		return ts.do(method, target, reader, s.write)
	}
	return ts.do(method, target, nil, s.write)
}

func (ts *testServer) mkCategory(s session, name string) int64 {
	ts.t.Helper()
	rec := ts.call(s, http.MethodPost, "/api/categories", `{"name":"`+name+`","lang":"el"}`)
	require.Equal(ts.t, http.StatusOK, rec.Code, rec.Body.String())
	return decode[writeResponse](ts.t, rec).ID
}

func (ts *testServer) mkWord(s session, categoryID int64, term string) int64 {
	ts.t.Helper()
	rec := ts.call(s, http.MethodPost, "/api/words",
		`{"category_ids":[`+strconv.FormatInt(categoryID, 10)+`],"term":"`+term+`","translation":"x","examples":[]}`)
	require.Equal(ts.t, http.StatusOK, rec.Code, rec.Body.String())
	return decode[writeResponse](ts.t, rec).ID
}

func idPath(format string, id int64) string {
	return strings.Replace(format, "{id}", strconv.FormatInt(id, 10), 1)
}

func TestCreateCategoryAnswersWithChanges(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)

	// act
	rec := ts.call(s, http.MethodPost, "/api/categories", `{"name":"Verbs","lang":"el"}`)

	// assert
	require.Equal(t, http.StatusOK, rec.Code)
	res := decode[writeResponse](t, rec)
	assert.Positive(t, res.ID)
	assert.Len(t, res.Changes["categories"], 1)
	assert.Len(t, res.Changes["study_set"], 1)
}

func TestCategoryIconComesBackInChanges(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	id := ts.mkCategory(s, "Animals")

	// act
	rec := ts.call(s, http.MethodPatch, idPath("/api/categories/{id}", id), `{"icon":"elephant"}`)

	// assert
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	categories := decode[writeResponse](t, rec).Changes["categories"].([]any)
	require.Len(t, categories, 1)
	assert.Equal(t, "elephant", categories[0].(map[string]any)["icon"])
}

func TestVocabularyErrors(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	full := ts.mkCategory(s, "Full")
	ts.mkWord(s, full, "μπορώ")
	english := ts.call(s, http.MethodPost, "/api/categories", `{"name":"English","lang":"en"}`)
	englishID := decode[writeResponse](t, english).ID
	word := ts.mkWord(s, full, "θέλω")
	tests := []struct {
		name, method, target, body string
		status                     int
		code, field                string
	}{
		{name: "taken name", method: http.MethodPost, target: "/api/categories", body: `{"name":"full","lang":"el"}`,
			status: http.StatusConflict, code: "name_taken"},
		{name: "empty name", method: http.MethodPost, target: "/api/categories", body: `{"name":" ","lang":"el"}`,
			status: http.StatusBadRequest, code: "validation", field: "name"},
		{name: "unknown icon", method: http.MethodPost, target: "/api/categories", body: `{"name":"Zoo","lang":"el","icon":"unicorn"}`,
			status: http.StatusBadRequest, code: "validation", field: "icon"},
		{name: "unknown icon in an edit", method: http.MethodPatch, target: idPath("/api/categories/{id}", full),
			body: `{"icon":"unicorn"}`, status: http.StatusBadRequest, code: "validation", field: "icon"},
		{name: "language of a full category", method: http.MethodPatch, target: idPath("/api/categories/{id}", full),
			body: `{"lang":"en"}`, status: http.StatusConflict, code: "lang_locked"},
		{name: "move to another language", method: http.MethodPatch, target: idPath("/api/words/{id}", word),
			body:   `{"category_ids":[` + strconv.FormatInt(englishID, 10) + `],"term":"a","translation":"b"}`,
			status: http.StatusUnprocessableEntity, code: "lang_mismatch"},
		{name: "empty translation", method: http.MethodPost, target: "/api/words",
			body:   `{"category_ids":[` + strconv.FormatInt(full, 10) + `],"term":"a","translation":""}`,
			status: http.StatusBadRequest, code: "validation", field: "translation"},
		{name: "bad id", method: http.MethodDelete, target: "/api/words/abc", status: http.StatusNotFound, code: "not_found"},
		{name: "delete without a category", method: http.MethodDelete, target: idPath("/api/words/{id}", word),
			status: http.StatusNotFound, code: "not_found"},
		{name: "delete from a bad category", method: http.MethodDelete, target: idPath("/api/words/{id}", word) + "?category=abc",
			status: http.StatusNotFound, code: "not_found"},
		{name: "delete from a category without the word", method: http.MethodDelete,
			target: idPath("/api/words/{id}", word) + "?category=" + strconv.FormatInt(englishID, 10),
			status: http.StatusNotFound, code: "not_found"},
		{name: "categories of two languages", method: http.MethodPost, target: "/api/words",
			body:   `{"category_ids":[` + strconv.FormatInt(full, 10) + `,` + strconv.FormatInt(englishID, 10) + `],"term":"a","translation":"b"}`,
			status: http.StatusUnprocessableEntity, code: "lang_mismatch"},
		{name: "no category", method: http.MethodPost, target: "/api/words", body: `{"category_ids":[],"term":"a","translation":"b"}`,
			status: http.StatusBadRequest, code: "validation", field: "category_ids"},
		{name: "used undo", method: http.MethodPost, target: "/api/undo/nope", status: http.StatusNotFound, code: "not_found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// act
			rec := ts.call(s, tt.method, tt.target, tt.body)

			// assert
			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
			body := decode[errorBody](t, rec)
			assert.Equal(t, tt.code, body.Error.Code)
			assert.Equal(t, tt.field, body.Error.Field)
		})
	}
}

func TestDeleteAndUndo(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	c := ts.mkCategory(s, "Verbs")
	ts.mkWord(s, c, "μπορώ")
	deleted := ts.call(s, http.MethodDelete, idPath("/api/categories/{id}", c), "")
	require.Equal(t, http.StatusOK, deleted.Code)
	undoID := decode[writeResponse](t, deleted).UndoID

	// act
	first := ts.call(s, http.MethodPost, "/api/undo/"+undoID, "")
	second := ts.call(s, http.MethodPost, "/api/undo/"+undoID, "")

	// assert
	assert.Equal(t, http.StatusOK, first.Code)
	changes := decode[writeResponse](t, first).Changes
	assert.Len(t, changes["categories"], 1)
	assert.Len(t, changes["words"], 1)
	assert.Equal(t, http.StatusNotFound, second.Code)
}

func TestWordLifecycle(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	c := ts.mkCategory(s, "Verbs")
	other := ts.mkCategory(s, "Other")
	word := ts.mkWord(s, c, "μπορώ")

	// act
	moved := ts.call(s, http.MethodPatch, idPath("/api/words/{id}", word),
		`{"category_ids":[`+strconv.FormatInt(other, 10)+`],"term":"μπορώ","translation":"мочь","examples":[{"text":"a","translation":"b"}]}`)
	copied := ts.call(s, http.MethodPost, idPath("/api/words/{id}/copy", word), `{"category_id":`+strconv.FormatInt(c, 10)+`}`)
	removed := ts.call(s, http.MethodDelete, idPath("/api/words/{id}", word)+"?category="+strconv.FormatInt(other, 10), "")
	deleted := ts.call(s, http.MethodDelete, idPath("/api/words/{id}", word)+"?category="+strconv.FormatInt(c, 10), "")

	// assert
	assert.Equal(t, http.StatusOK, moved.Code, moved.Body.String())
	assert.Equal(t, http.StatusOK, copied.Code, copied.Body.String())
	assert.Equal(t, word, decode[writeResponse](t, copied).ID)
	assert.Equal(t, http.StatusOK, removed.Code, removed.Body.String())
	left := decode[writeResponse](t, removed).Changes["words"].([]any)
	require.Len(t, left, 1)
	assert.Equal(t, []any{float64(c)}, left[0].(map[string]any)["categories"])
	assert.Equal(t, http.StatusOK, deleted.Code)
	assert.NotEmpty(t, decode[writeResponse](t, deleted).UndoID)
}

func TestPausedWord(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	c := ts.mkCategory(s, "Verbs")

	// act
	rec := ts.call(s, http.MethodPost, "/api/words",
		`{"category_ids":[`+strconv.FormatInt(c, 10)+`],"term":"a","translation":"b","start_learning":false}`)

	// assert
	require.Equal(t, http.StatusOK, rec.Code)
	cards := decode[writeResponse](t, rec).Changes["cards"].([]any)
	require.Len(t, cards, 1)
	assert.Equal(t, "paused", cards[0].(map[string]any)["state"])
}

func jpegBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, width, height)), nil))
	return buf.Bytes()
}

func webpBytes(width, height int) []byte {
	data := make([]byte, 30)
	copy(data, "RIFF")
	copy(data[8:], "WEBPVP8X")
	w, h := width-1, height-1
	data[24], data[25], data[26] = byte(w), byte(w>>8), byte(w>>16)
	data[27], data[28], data[29] = byte(h), byte(h>>8), byte(h>>16)
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	return data
}

func TestImageUpload(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	tests := []struct {
		name   string
		data   []byte
		status int
	}{
		{name: "jpeg", data: jpegBytes(t, 64, 32), status: http.StatusOK},
		{name: "webp", data: webpBytes(1024, 700), status: http.StatusOK},
		{name: "too wide", data: jpegBytes(t, 1025, 10), status: http.StatusBadRequest},
		{name: "webp too tall", data: webpBytes(10, 2000), status: http.StatusBadRequest},
		{name: "png", data: []byte("\x89PNG\r\n\x1a\n0000000000"), status: http.StatusBadRequest},
		{name: "too heavy", data: append(jpegBytes(t, 8, 8), make([]byte, maxImageBytes)...), status: http.StatusRequestEntityTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// act
			rec := ts.do(http.MethodPost, "/api/images", bytes.NewReader(tt.data), s.write)

			// assert
			assert.Equal(t, tt.status, rec.Code, rec.Body.String())
		})
	}
}

func TestImageAccessAndCaching(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	a := ts.login(alice)
	b := ts.login(bob)
	data := jpegBytes(t, 4, 4)
	up := ts.do(http.MethodPost, "/api/images", bytes.NewReader(data), a.write)
	id := decode[writeResponse](t, up).ImageID

	// act
	own := ts.do(http.MethodGet, idPath("/api/images/{id}", id), nil, a.apply)
	foreign := ts.do(http.MethodGet, idPath("/api/images/{id}", id), nil, b.apply)

	// assert
	assert.Equal(t, http.StatusOK, own.Code)
	assert.Equal(t, data, own.Body.Bytes())
	assert.Equal(t, "image/jpeg", own.Header().Get("Content-Type"))
	assert.Equal(t, "private, max-age=31536000, immutable", own.Header().Get("Cache-Control"))
	assert.Equal(t, http.StatusNotFound, foreign.Code)
}

func TestBobAndAlicesVocabulary(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	a := ts.login(alice)
	b := ts.login(bob)
	private := ts.mkCategory(a, "Private")
	privateWord := ts.mkWord(a, private, "κρυφό")
	shared := ts.mkCategory(a, "Shared")
	sharedWord := ts.mkWord(a, shared, "κοινό")
	require.Equal(t, http.StatusOK, ts.call(a, http.MethodPatch, idPath("/api/categories/{id}", shared), `{"shared":true}`).Code)
	bobs := ts.mkCategory(b, "Bobs")
	into := `{"category_id":` + strconv.FormatInt(bobs, 10) + `}`
	tests := []struct {
		name, method, path, body string
		word                     bool
		sharedStatus             int
		sharedCode               string
	}{
		{name: "rename", method: http.MethodPatch, path: "/api/categories/{id}", body: `{"name":"x"}`,
			sharedStatus: http.StatusForbidden, sharedCode: "not_owner"},
		{name: "delete category", method: http.MethodDelete, path: "/api/categories/{id}",
			sharedStatus: http.StatusForbidden, sharedCode: "not_owner"},
		{name: "clear", method: http.MethodPost, path: "/api/categories/{id}/clear",
			sharedStatus: http.StatusForbidden, sharedCode: "not_owner"},
		{name: "reset progress", method: http.MethodPost, path: "/api/categories/{id}/reset-progress", sharedStatus: http.StatusOK},
		{name: "copy category", method: http.MethodPost, path: "/api/categories/{id}/copy", sharedStatus: http.StatusOK},
		{name: "add word", method: http.MethodPost, path: "/api/words",
			sharedStatus: http.StatusForbidden, sharedCode: "not_owner"},
		{name: "edit word", method: http.MethodPatch, path: "/api/words/{id}", word: true,
			sharedStatus: http.StatusForbidden, sharedCode: "not_owner"},
		{name: "delete word", method: http.MethodDelete, path: "/api/words/{id}", word: true,
			sharedStatus: http.StatusForbidden, sharedCode: "not_owner"},
		{name: "copy word", method: http.MethodPost, path: "/api/words/{id}/copy", body: into, word: true, sharedStatus: http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := func(category, word int64) (string, string) {
				id := category
				if tt.word {
					id = word
				}
				body := tt.body
				if tt.path == "/api/words" || (tt.word && tt.method == http.MethodPatch) {
					body = `{"category_ids":[` + strconv.FormatInt(category, 10) + `],"term":"a","translation":"b"}`
				}
				if tt.word && tt.method == http.MethodDelete {
					return idPath(tt.path, id) + "?category=" + strconv.FormatInt(category, 10), body
				}
				return idPath(tt.path, id), body
			}
			privatePath, privateBody := target(private, privateWord)
			sharedPath, sharedBody := target(shared, sharedWord)

			// act
			onPrivate := ts.call(b, tt.method, privatePath, privateBody)
			onShared := ts.call(b, tt.method, sharedPath, sharedBody)

			// assert
			assert.Equal(t, http.StatusNotFound, onPrivate.Code, onPrivate.Body.String())
			assert.Equal(t, "not_found", decode[errorBody](t, onPrivate).Error.Code)
			assert.Equal(t, tt.sharedStatus, onShared.Code, onShared.Body.String())
			if tt.sharedCode != "" {
				assert.Equal(t, tt.sharedCode, decode[errorBody](t, onShared).Error.Code)
			}
		})
	}
}

func TestBobCannotUseAlicesUndo(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	a := ts.login(alice)
	b := ts.login(bob)
	c := ts.mkCategory(a, "Verbs")
	undoID := decode[writeResponse](t, ts.call(a, http.MethodDelete, idPath("/api/categories/{id}", c), "")).UndoID

	// act
	rec := ts.call(b, http.MethodPost, "/api/undo/"+undoID, "")

	// assert
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestDeletingASharedCategoryHasNoUndo(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	a := ts.login(alice)
	b := ts.login(bob)
	c := ts.mkCategory(a, "Verbs")
	ts.mkWord(a, c, "μπορώ")
	ts.call(a, http.MethodPatch, idPath("/api/categories/{id}", c), `{"shared":true}`)
	ts.call(b, http.MethodPost, "/api/actions", `{"actions":[{"id":"s1","action":"study_add","category_id":`+
		strconv.FormatInt(c, 10)+`,"at":`+strconv.FormatInt(time.Now().Unix(), 10)+`}]}`)

	// act
	rec := ts.call(a, http.MethodDelete, idPath("/api/categories/{id}", c), "")

	// assert
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Empty(t, decode[writeResponse](t, rec).UndoID)
	bobs := decode[map[string]any](t, ts.do(http.MethodGet, "/api/offline/snapshot", nil, b.apply))
	require.Len(t, bobs["categories"], 1)
	assert.Equal(t, "Verbs", bobs["categories"].([]any)[0].(map[string]any)["name"])
}
