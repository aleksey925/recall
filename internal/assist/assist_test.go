package assist

import (
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aleksey925/recall/internal/store"
)

type call struct {
	path   string
	header http.Header
	body   map[string]any
}

func fakeService(t *testing.T, status int, answer any) (*httptest.Server, *call) {
	t.Helper()
	got := &call{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.path = r.URL.Path
		got.header = r.Header.Clone()
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &got.body))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		require.NoError(t, json.NewEncoder(w).Encode(answer))
	}))
	t.Cleanup(srv.Close)
	return srv, got
}

func openAIAnswer(content string) map[string]any {
	return map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": content}}}}
}

func newAssistant(t *testing.T, provider, baseURL string) *Assistant {
	t.Helper()
	a, err := New(Config{Provider: provider, Model: "some-model", APIKey: "secret", BaseURL: baseURL, Timeout: time.Second})
	require.NoError(t, err)
	return a
}

var house = Card{
	Term:          "το σπίτι",
	Transcription: "то спити",
	Translation:   "дом",
	Examples: []store.Example{
		{Text: "Μένω σε ένα μικρό #σπίτι#.", Translation: "Я живу в маленьком #доме#."},
		{Text: "Πάμε #σπίτι#.", Translation: "Пойдём #домой#."},
	},
}

func houseJSON(t *testing.T) string {
	t.Helper()
	data, err := json.Marshal(house)
	require.NoError(t, err)
	return string(data)
}

var everything = []Field{Term, Transcription, Translation, Examples}

func TestFillOverTheOpenAIProtocol(t *testing.T) {
	// arrange
	srv, got := fakeService(t, http.StatusOK, openAIAnswer("<think>a {draft}</think>```json\n"+houseJSON(t)+"\n```"))
	a := newAssistant(t, "qwen", srv.URL+"/")
	req := Request{
		Lang: "el", NativeLang: "ru", Categories: []string{"Home"}, Term: "σπιτι", Want: everything,
		Samples: []Sample{{Term: "η πόρτα", Transcription: "и порта", Translation: "дверь"}},
	}

	// act
	card, err := a.Fill(context.Background(), req)

	// assert
	require.NoError(t, err)
	assert.Equal(t, house, card)
	assert.Equal(t, "/chat/completions", got.path)
	assert.Equal(t, "Bearer secret", got.header.Get("Authorization"))
	user, err := userPrompt(req)
	require.NoError(t, err)
	system, err := a.systemPrompt("el", "ru")
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"model": "some-model",
		"messages": []any{
			map[string]any{"role": "system", "content": system},
			map[string]any{"role": "user", "content": user},
		},
	}, got.body)
}

func TestFillOverTheAnthropicProtocol(t *testing.T) {
	// arrange
	srv, got := fakeService(t, http.StatusOK, map[string]any{
		"content":     []any{map[string]any{"type": "thinking", "thinking": ""}, map[string]any{"type": "text", "text": houseJSON(t)}},
		"stop_reason": "end_turn",
	})
	a := newAssistant(t, "anthropic", srv.URL)
	req := Request{Lang: "el", NativeLang: "ru", Term: "σπιτι", Want: everything}

	// act
	card, err := a.Fill(context.Background(), req)

	// assert
	require.NoError(t, err)
	assert.Equal(t, house, card)
	assert.Equal(t, "/messages", got.path)
	assert.Equal(t, "secret", got.header.Get("X-Api-Key"))
	assert.Equal(t, "2023-06-01", got.header.Get("Anthropic-Version"))
	user, err := userPrompt(req)
	require.NoError(t, err)
	system, err := a.systemPrompt("el", "ru")
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"model":      "some-model",
		"max_tokens": float64(anthropicTokens),
		"system":     system,
		"messages":   []any{map[string]any{"role": "user", "content": user}},
	}, got.body)
}

func TestFillKeepsOnlyTheWantedFields(t *testing.T) {
	// arrange
	srv, _ := fakeService(t, http.StatusOK, openAIAnswer(houseJSON(t)))
	a := newAssistant(t, "openai", srv.URL)

	// act
	card, err := a.Fill(context.Background(), Request{Lang: "el", Term: house.Term, Want: []Field{Translation}})

	// assert
	require.NoError(t, err)
	assert.Equal(t, Card{Translation: house.Translation}, card)
}

func TestFillGivesOneNewExample(t *testing.T) {
	// arrange
	srv, _ := fakeService(t, http.StatusOK, openAIAnswer(houseJSON(t)))
	a := newAssistant(t, "openai", srv.URL)

	// act
	card, err := a.Fill(context.Background(), Request{Lang: "el", Term: house.Term, Want: []Field{Example}})

	// assert
	require.NoError(t, err)
	assert.Equal(t, Card{Examples: house.Examples[:1]}, card)
}

func TestFillRejectsAnAnswerThatIsNotACard(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    []Field
	}{
		{name: "no JSON", content: "I cannot help with that.", want: []Field{Term}},
		{name: "broken JSON", content: `{"term": "το σπίτι"`, want: []Field{Term}},
		{name: "empty wanted field", content: `{"term": "το σπίτι", "translation": " "}`, want: []Field{Term, Translation}},
		{name: "too long", content: `{"transcription": "` + strings.Repeat("а", store.MaxTranscription+1) + `"}`, want: []Field{Transcription}},
		{name: "no examples", content: `{"examples": []}`, want: []Field{Examples}},
		{name: "example without translation", content: `{"examples": [{"text": "Πάμε #σπίτι#."}]}`, want: []Field{Example}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// arrange
			srv, _ := fakeService(t, http.StatusOK, openAIAnswer(tc.content))
			a := newAssistant(t, "openai", srv.URL)

			// act
			_, err := a.Fill(context.Background(), Request{Lang: "el", Term: "σπίτι", Want: tc.want})

			// assert
			require.ErrorIs(t, err, ErrAnswer)
		})
	}
}

func TestFillReportsTheServiceError(t *testing.T) {
	// arrange
	srv, _ := fakeService(t, http.StatusUnauthorized, map[string]any{"error": map[string]any{"message": "invalid api key"}})
	a := newAssistant(t, "openai", srv.URL)

	// act
	_, err := a.Fill(context.Background(), Request{Lang: "el", Term: "σπίτι", Want: []Field{Term}})

	// assert
	require.EqualError(t, err, "the AI service answered 401: invalid api key")
}

func TestFillReportsARefusal(t *testing.T) {
	// arrange
	srv, _ := fakeService(t, http.StatusOK, map[string]any{"content": []any{}, "stop_reason": "refusal"})
	a := newAssistant(t, "anthropic", srv.URL)

	// act
	_, err := a.Fill(context.Background(), Request{Lang: "el", Term: "σπίτι", Want: []Field{Term}})

	// assert
	require.EqualError(t, err, "the AI service refused to answer")
}

func TestNewChecksTheConfig(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		err  string
	}{
		{name: "unknown provider", cfg: Config{Provider: "acme", Model: "m"}, err: `unknown AI provider "acme", known: anthropic, custom, ` +
			"deepseek, fireworks, gemini, groq, lmstudio, mistral, moonshot, ollama, openai, openrouter, qwen, together, xai, zhipu"},
		{name: "no model", cfg: Config{Provider: "openai"}, err: "the AI provider needs a model"},
		{name: "custom without a base URL", cfg: Config{Provider: "custom", Model: "m"}, err: `the AI provider "custom" needs a base URL`},
		{name: "prompt folder is a file", cfg: Config{Provider: "openai", Model: "m", PromptDir: "assist.go"}, err: "the AI prompt folder: mkdir assist.go: not a directory"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// act
			_, err := New(tc.cfg)

			// assert
			require.EqualError(t, err, tc.err)
		})
	}
}

func folderFiles(t *testing.T, fsys fs.FS) map[string]string {
	t.Helper()
	res := map[string]string{}
	err := fs.WalkDir(fsys, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, path)
		res[path] = string(data)
		return err
	})
	require.NoError(t, err)
	return res
}

func TestNewCopiesTheBuiltInPromptIntoAnEmptyFolder(t *testing.T) {
	cases := []struct {
		name string
		dir  func(t *testing.T) string
	}{
		{name: "empty folder", dir: func(t *testing.T) string { return t.TempDir() }},
		{name: "missing folder", dir: func(t *testing.T) string { return filepath.Join(t.TempDir(), "prompts") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// arrange
			dir := tc.dir(t)

			// act
			_, err := New(Config{Provider: "openai", Model: "m", PromptDir: dir})

			// assert
			require.NoError(t, err)
			assert.Equal(t, folderFiles(t, builtin), folderFiles(t, os.DirFS(dir)))
		})
	}
}

func TestNewLeavesAFolderWithFilesAsItIs(t *testing.T) {
	// arrange
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "rules", "en"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "rules", "en", "ru.md"), []byte("my English rules"), 0o600))

	// act
	_, err := New(Config{Provider: "openai", Model: "m", PromptDir: dir})

	// assert
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"rules/en/ru.md": "my English rules"}, folderFiles(t, os.DirFS(dir)))
}

func builtinFile(t *testing.T, name string) string {
	t.Helper()
	data, err := builtin.ReadFile(name)
	require.NoError(t, err)
	return string(data)
}

func systemPrompts(t *testing.T, a *Assistant, pairs ...string) []string {
	t.Helper()
	res := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		lang, native, _ := strings.Cut(pair, " ")
		prompt, err := a.systemPrompt(lang, native)
		require.NoError(t, err)
		res = append(res, prompt)
	}
	return res
}

func TestSystemPromptAddsTheRulesOfTheLanguagePair(t *testing.T) {
	// arrange
	a := newAssistant(t, "openai", "")
	base := builtinFile(t, "prompt.md")

	// act
	prompts := systemPrompts(t, a, "el ru", "el en", "el ", "en ru", "../el ru")

	// assert
	assert.Equal(t, []string{base + "\n" + builtinFile(t, "rules/el/ru.md"), base, base, base, base}, prompts)
}

func TestTheImportSkillHasTheGreekRulesOfThePrompt(t *testing.T) {
	// act
	skill, err := os.ReadFile(filepath.Join("..", "..", "skills", "recall-import", "references", "greek-russian.md"))

	// assert
	require.NoError(t, err)
	assert.Equal(t, builtinFile(t, "rules/el/ru.md"), string(skill))
}

func TestSystemPromptTakesTheFilesOfThePromptFolder(t *testing.T) {
	// arrange
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "rules", "en"), 0o750))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "rules", "el"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "prompt.md"), []byte("my prompt"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "rules", "en", "ru.md"), []byte("my English rules"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "rules", "el", "ru.md"), []byte("\n"), 0o600))
	a, err := New(Config{Provider: "openai", Model: "m", PromptDir: dir})
	require.NoError(t, err)

	// act
	prompts := systemPrompts(t, a, "en ru", "el ru", "de ru")

	// assert
	assert.Equal(t, []string{"my prompt\nmy English rules", "my prompt", "my prompt"}, prompts)
}

func TestSystemPromptKeepsTheBuiltInFilesTheFolderLacks(t *testing.T) {
	// arrange
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "rules", "en"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "rules", "en", "ru.md"), []byte("my English rules"), 0o600))
	a, err := New(Config{Provider: "openai", Model: "m", PromptDir: dir})
	require.NoError(t, err)

	// act
	prompts := systemPrompts(t, a, "el ru")

	// assert
	assert.Equal(t, []string{builtinFile(t, "prompt.md") + "\n" + builtinFile(t, "rules/el/ru.md")}, prompts)
}

func TestSystemPromptReadsAChangedFolderAtTheNextRequest(t *testing.T) {
	// arrange
	dir := t.TempDir()
	a, err := New(Config{Provider: "openai", Model: "m", PromptDir: dir})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "prompt.md"), []byte("changed"), 0o600))

	// act
	prompts := systemPrompts(t, a, "en ru")

	// assert
	assert.Equal(t, []string{"changed"}, prompts)
}
