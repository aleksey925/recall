package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aleksey925/recall/internal/assist"
)

func withAssist(t *testing.T, status int, answer string) (func(*Web), *[]string) {
	t.Helper()
	var prompts []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		var body struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		require.NoError(t, json.Unmarshal(raw, &body))
		prompts = append(prompts, body.Messages[len(body.Messages)-1].Content)
		w.WriteHeader(status)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": answer}}},
		}))
	}))
	t.Cleanup(srv.Close)
	a, err := assist.New(assist.Config{Provider: "custom", Model: "m", BaseURL: srv.URL, Timeout: time.Second})
	require.NoError(t, err)
	return func(wb *Web) { wb.Assist = a }, &prompts
}

func TestAssistFillsTheCardWithTheUsersOwnWordsAsSamples(t *testing.T) {
	// arrange
	option, prompts := withAssist(t, http.StatusOK, `{"term": "το σπίτι", "transcription": "то спити"}`)
	ts := newTestServer(t, option)
	s := ts.login(alice)
	require.Equal(t, http.StatusOK, ts.call(s, http.MethodPatch, "/api/settings", `{"native_lang": "ru"}`).Code)
	c := ts.mkCategory(s, "Home")
	ts.mkWord(s, c, "η πόρτα")
	edited := ts.mkWord(s, c, "σπιτι")
	b := ts.login(bob)
	ts.mkWord(b, ts.mkCategory(b, "Home"), "το παράθυρο")

	// act
	rec := ts.call(s, http.MethodPost, "/api/assist",
		`{"word_id": `+strconv.FormatInt(edited, 10)+`, "lang": "el", "categories": ["Home"], "term": "σπιτι", "want": ["term", "transcription"]}`)

	// assert
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, assist.Card{Term: "το σπίτι", Transcription: "то спити"}, decode[assist.Card](t, rec))
	require.Len(t, *prompts, 1)
	var sent struct {
		TranslationLanguage string          `json:"translation_language"`
		UserWords           []assist.Sample `json:"user_words"`
	}
	require.NoError(t, json.Unmarshal([]byte((*prompts)[0]), &sent))
	assert.Equal(t, "ru", sent.TranslationLanguage)
	assert.Equal(t, []assist.Sample{{Term: "η πόρτα", Translation: "x"}}, sent.UserWords)
}

func TestAssistFindsTheTermOfATranslation(t *testing.T) {
	// arrange
	option, prompts := withAssist(t, http.StatusOK, `{"term": "το σπίτι"}`)
	ts := newTestServer(t, option)
	s := ts.login(alice)

	// act
	rec := ts.call(s, http.MethodPost, "/api/assist", `{"lang": "el", "translation": "дом", "want": ["term"]}`)

	// assert
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, assist.Card{Term: "το σπίτι"}, decode[assist.Card](t, rec))
	require.Len(t, *prompts, 1)
	var sent struct {
		Card assist.Card `json:"card"`
	}
	require.NoError(t, json.Unmarshal([]byte((*prompts)[0]), &sent))
	assert.Equal(t, assist.Card{Translation: "дом"}, sent.Card)
}

func TestAssistAnswersBadGatewayWhenTheServiceFails(t *testing.T) {
	// arrange
	option, _ := withAssist(t, http.StatusInternalServerError, "")
	ts := newTestServer(t, option)
	s := ts.login(alice)

	// act
	rec := ts.call(s, http.MethodPost, "/api/assist", `{"lang": "el", "term": "σπίτι", "want": ["translation"]}`)

	// assert
	assert.Equal(t, http.StatusBadGateway, rec.Code)
	assert.Equal(t, "assist_failed", decode[errorBody](t, rec).Error.Code)
}

func TestAssistChecksTheRequest(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		field string
	}{
		{name: "no language", body: `{"term": "σπίτι", "want": ["term"]}`, field: "lang"},
		{name: "no term and no translation", body: `{"lang": "el", "term": " ", "translation": " ", "want": ["term"]}`, field: "term"},
		{name: "only a translation without the term wanted", body: `{"lang": "el", "translation": "дом", "want": ["example"]}`, field: "want"},
		{name: "nothing wanted", body: `{"lang": "el", "term": "σπίτι", "want": []}`, field: "want"},
		{name: "unknown field", body: `{"lang": "el", "term": "σπίτι", "want": ["picture"]}`, field: "want"},
	}
	option, prompts := withAssist(t, http.StatusOK, `{}`)
	ts := newTestServer(t, option)
	s := ts.login(alice)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// act
			rec := ts.call(s, http.MethodPost, "/api/assist", tc.body)

			// assert
			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Equal(t, tc.field, decode[errorBody](t, rec).Error.Field)
		})
	}
	assert.Empty(t, *prompts)
}

func TestMeSaysWhetherTheAssistantIsOn(t *testing.T) {
	// arrange
	option, _ := withAssist(t, http.StatusOK, `{}`)
	on := newTestServer(t, option)
	off := newTestServer(t)

	me := func(ts *testServer) bool {
		return decode[meResponse](t, ts.do(http.MethodGet, "/api/me", nil, ts.login(alice).apply)).Assist
	}

	// act
	got := []bool{me(on), me(off)}

	// assert
	assert.Equal(t, []bool{true, false}, got)
}

func TestAssistIsMissingWithoutAProvider(t *testing.T) {
	// arrange
	ts := newTestServer(t)
	s := ts.login(alice)

	// act
	rec := ts.call(s, http.MethodPost, "/api/assist", `{"lang": "el", "term": "σπίτι", "want": ["term"]}`)

	// assert
	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
}
