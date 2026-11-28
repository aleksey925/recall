package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type actionsResponse struct {
	Results []actionResult `json:"results"`
	Changes struct {
		Cards    []map[string]any `json:"cards"`
		StudySet []map[string]any `json:"study_set"`
	} `json:"changes"`
}

func actionJSON(id, kind string, wordID, at int64) string {
	return `{"id":"` + id + `","action":"` + kind + `","word_id":` + strconv.FormatInt(wordID, 10) +
		`,"direction":"fwd","at":` + strconv.FormatInt(at, 10) + `}`
}

func (ts *testServer) send(s session, actions ...string) *httptest.ResponseRecorder {
	ts.t.Helper()
	return ts.call(s, http.MethodPost, "/api/actions", `{"actions":[`+strings.Join(actions, ",")+`]}`)
}

func TestActionsAreIdempotent(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	word := ts.mkWord(s, ts.mkCategory(s, "Verbs"), "μπορώ")
	now := time.Now().Unix()
	batch := []string{actionJSON("a1", "got", word, now-10), actionJSON("a2", "got", word, now)}

	// act
	first := decode[actionsResponse](t, ts.send(s, batch...))
	second := decode[actionsResponse](t, ts.send(s, batch...))

	// assert
	want := []actionResult{{ID: "a1", Result: "applied"}, {ID: "a2", Result: "applied"}}
	assert.Equal(t, want, first.Results)
	assert.Equal(t, want, second.Results)
	assert.Empty(t, second.Changes.Cards)
	require.Len(t, first.Changes.Cards, 2)
	assert.InDelta(t, 1.0, first.Changes.Cards[0]["reps"], 0)
}

func TestActionsRunInTimeOrder(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	word := ts.mkWord(s, ts.mkCategory(s, "Verbs"), "μπορώ")
	now := time.Now().Unix()

	// act
	res := decode[actionsResponse](t, ts.send(s, actionJSON("late", "known", word, now), actionJSON("early", "got", word, now-60)))

	// assert
	assert.Equal(t, []actionResult{{ID: "early", Result: "applied"}, {ID: "late", Result: "applied"}}, res.Results)
}

func TestAnActionTooOldKeepsItsPlaceInTimeOrder(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	word := ts.mkWord(s, ts.mkCategory(s, "Verbs"), "μπορώ")
	now := time.Now().Unix()
	day := int64(24 * 60 * 60)

	// act
	res := decode[actionsResponse](t, ts.send(s, actionJSON("late", "got", word, now-29*day),
		actionJSON("early", "got", word, now-31*day)))

	// assert
	assert.Equal(t, []actionResult{{ID: "early", Result: "applied"}, {ID: "late", Result: "applied"}}, res.Results)
}

func TestActionOnADeletedWordIsSkipped(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	c := ts.mkCategory(s, "Verbs")
	word := ts.mkWord(s, c, "μπορώ")
	require.Equal(t, http.StatusOK, ts.call(s, http.MethodDelete, idPath("/api/words/{id}", word)+"?category="+strconv.FormatInt(c, 10), "").Code)

	// act
	res := decode[actionsResponse](t, ts.send(s, actionJSON("a1", "got", word, time.Now().Unix())))

	// assert
	assert.Equal(t, []actionResult{{ID: "a1", Result: "skipped"}}, res.Results)
}

func TestUndoAction(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	word := ts.mkWord(s, ts.mkCategory(s, "Verbs"), "μπορώ")
	now := time.Now().Unix()
	ts.send(s, actionJSON("a1", "got", word, now-10))

	// act
	res := decode[actionsResponse](t, ts.send(s, `{"id":"u1","action":"undo","ref_id":"a1","at":`+strconv.FormatInt(now, 10)+`}`))
	again := decode[actionsResponse](t, ts.send(s, `{"id":"u2","action":"undo","ref_id":"a1","at":`+strconv.FormatInt(now, 10)+`}`))

	// assert
	assert.Equal(t, []actionResult{{ID: "u1", Result: "applied"}}, res.Results)
	require.Len(t, res.Changes.Cards, 1)
	assert.Equal(t, true, res.Changes.Cards[0]["deleted"])
	assert.Equal(t, []actionResult{{ID: "u2", Result: "skipped"}}, again.Results)
	var result string
	require.NoError(t, ts.store.DB().R.QueryRowContext(t.Context(), "SELECT result FROM actions WHERE id = 'a1'").Scan(&result))
	assert.Equal(t, "undone", result)
}

func TestActionsOfBobOnAlicesWords(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	a := ts.login(alice)
	b := ts.login(bob)
	private := ts.mkCategory(a, "Private")
	privateWord := ts.mkWord(a, private, "κρυφό")
	now := time.Now().Unix()

	// act
	res := decode[actionsResponse](t, ts.send(b,
		actionJSON("b1", "got", privateWord, now),
		`{"id":"b2","action":"study_add","category_id":`+strconv.FormatInt(private, 10)+`,"at":`+strconv.FormatInt(now, 10)+`}`))
	aliceSnap := decode[map[string]any](t, ts.do(http.MethodGet, "/api/offline/snapshot", nil, a.apply))

	// assert
	assert.Equal(t, []actionResult{{ID: "b1", Result: "skipped"}, {ID: "b2", Result: "skipped"}}, res.Results)
	assert.Empty(t, aliceSnap["cards"])
}

func TestAnotherUsersActionIDIsNotReused(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	a := ts.login(alice)
	b := ts.login(bob)
	word := ts.mkWord(a, ts.mkCategory(a, "Verbs"), "μπορώ")
	ts.send(a, actionJSON("same", "got", word, time.Now().Unix()))

	// act
	res := decode[actionsResponse](t, ts.send(b, actionJSON("same", "got", word, time.Now().Unix())))

	// assert
	assert.Equal(t, []actionResult{{ID: "same", Result: "skipped"}}, res.Results)
}

func TestFutureActionTimeIsClamped(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	word := ts.mkWord(s, ts.mkCategory(s, "Verbs"), "μπορώ")
	future := time.Now().Add(48 * time.Hour).Unix()

	// act
	res := decode[actionsResponse](t, ts.send(s, actionJSON("a1", "got", word, future)))

	// assert
	require.Len(t, res.Changes.Cards, 1)
	assert.Less(t, res.Changes.Cards[0]["last_review"], float64(future))
}

func TestTooManyActions(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)
	items := make([]string, maxActions+1)
	for i := range items {
		items[i] = actionJSON("a"+strconv.Itoa(i), "got", 1, time.Now().Unix())
	}

	// act
	rec := ts.send(s, items...)

	// assert
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	var body errorBody
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "actions", body.Error.Field)
}

func TestResetAllProgressTouchesOnlyOwnCards(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	a := ts.login(alice)
	b := ts.login(bob)
	word := ts.mkWord(a, ts.mkCategory(a, "Verbs"), "μπορώ")
	bobsWord := ts.mkWord(b, ts.mkCategory(b, "Verbs"), "μπορώ")
	ts.send(a, actionJSON("a1", "got", word, time.Now().Unix()))
	ts.send(b, actionJSON("b1", "got", bobsWord, time.Now().Unix()))

	// act
	rec := ts.call(a, http.MethodPost, "/api/progress/reset", "")

	// assert
	require.Equal(t, http.StatusOK, rec.Code)
	aliceSnap := decode[map[string]any](t, ts.do(http.MethodGet, "/api/offline/snapshot", nil, a.apply))
	bobSnap := decode[map[string]any](t, ts.do(http.MethodGet, "/api/offline/snapshot", nil, b.apply))
	assert.Empty(t, aliceSnap["cards"])
	assert.Len(t, bobSnap["cards"], 1)
	assert.Len(t, aliceSnap["study_set"], 1)
	assert.Len(t, aliceSnap["words"], 1)
}
