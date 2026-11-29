package assist

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/aleksey925/recall/internal/store"
)

type Field string

const (
	Term          Field = "term"
	Transcription Field = "transcription"
	Translation   Field = "translation"
	Examples      Field = "examples"
	Example       Field = "example"
)

func (f Field) Valid() bool {
	switch f {
	case Term, Transcription, Translation, Examples, Example:
		return true
	}
	return false
}

var ErrAnswer = errors.New("the AI service gave an answer that is not a card")

//go:embed prompt.md rules
var builtin embed.FS

var thinking = regexp.MustCompile(`(?s)<think>.*?</think>`)

type Sample struct {
	Term          string `json:"term"`
	Transcription string `json:"transcription,omitempty"`
	Translation   string `json:"translation"`
}

type Request struct {
	Lang          string
	NativeLang    string
	Categories    []string
	Term          string
	Transcription string
	Translation   string
	Examples      []store.Example
	Want          []Field
	Samples       []Sample
}

type Card struct {
	Term          string          `json:"term,omitempty"`
	Transcription string          `json:"transcription,omitempty"`
	Translation   string          `json:"translation,omitempty"`
	Examples      []store.Example `json:"examples,omitempty"`
}

type Assistant struct {
	complete func(ctx context.Context, system, user string) (string, error)
	prompts  []fs.FS
}

func (a *Assistant) Fill(ctx context.Context, req Request) (Card, error) {
	user, err := userPrompt(req)
	if err != nil {
		return Card{}, err
	}
	system, err := a.systemPrompt(req.Lang, req.NativeLang)
	if err != nil {
		return Card{}, err
	}
	answer, err := a.complete(ctx, system, user)
	if err != nil {
		return Card{}, err
	}
	return parseCard(answer, req.Want)
}

func (a *Assistant) systemPrompt(lang, native string) (string, error) {
	base, err := a.prompt("prompt.md")
	if err != nil {
		return "", err
	}
	own, err := a.prompt("rules/" + lang + "/" + native + ".md")
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return base, nil
	case err != nil:
		return "", err
	case strings.TrimSpace(own) == "":
		return base, nil
	}
	return base + "\n" + own, nil
}

func (a *Assistant) prompt(name string) (string, error) {
	if !fs.ValidPath(name) {
		return "", fs.ErrNotExist
	}
	for _, fsys := range a.prompts {
		data, err := fs.ReadFile(fsys, name)
		if err == nil {
			return string(data), nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("read the prompt %s: %w", name, err)
		}
	}
	return "", fs.ErrNotExist
}

func userPrompt(req Request) (string, error) {
	card := Card{Term: req.Term, Transcription: req.Transcription, Translation: req.Translation, Examples: req.Examples}
	data, err := json.Marshal(struct {
		Language            string   `json:"language"`
		TranslationLanguage string   `json:"translation_language"`
		Categories          []string `json:"categories"`
		Card                Card     `json:"card"`
		UserWords           []Sample `json:"user_words"`
		Fill                []Field  `json:"fill"`
	}{req.Lang, req.NativeLang, req.Categories, card, req.Samples, req.Want})
	if err != nil {
		return "", fmt.Errorf("encode the card: %w", err)
	}
	return string(data), nil
}

func parseCard(answer string, want []Field) (Card, error) {
	text := thinking.ReplaceAllString(answer, "")
	start, end := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if start < 0 || end < start {
		return Card{}, ErrAnswer
	}
	var got Card
	if err := json.Unmarshal([]byte(text[start:end+1]), &got); err != nil {
		return Card{}, fmt.Errorf("%w: %w", ErrAnswer, err)
	}
	var res Card
	var err error
	for _, f := range want {
		switch f {
		case Term:
			res.Term, err = field(got.Term, store.MaxTerm)
		case Transcription:
			res.Transcription, err = field(got.Transcription, store.MaxTranscription)
		case Translation:
			res.Translation, err = field(got.Translation, store.MaxTranslation)
		case Examples:
			res.Examples, err = examples(got.Examples, store.MaxExamples)
		case Example:
			res.Examples, err = examples(got.Examples, 1)
		}
		if err != nil {
			return Card{}, fmt.Errorf("%w: %s: %w", ErrAnswer, f, err)
		}
	}
	return res, nil
}

func field(value string, limit int) (string, error) {
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		return "", errors.New("is empty")
	case utf8.RuneCountInString(value) > limit:
		return "", fmt.Errorf("is longer than %d characters", limit)
	}
	return value, nil
}

func examples(got []store.Example, limit int) ([]store.Example, error) {
	res := make([]store.Example, 0, len(got))
	for _, ex := range got {
		text, err := field(ex.Text, store.MaxExampleText)
		if err != nil {
			return nil, err
		}
		translation, err := field(ex.Translation, store.MaxExampleText)
		if err != nil {
			return nil, err
		}
		res = append(res, store.Example{Text: text, Translation: translation})
	}
	if len(res) == 0 {
		return nil, errors.New("are empty")
	}
	return res[:min(len(res), limit)], nil
}
