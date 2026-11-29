package server

import (
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/aleksey925/recall/internal/assist"
	"github.com/aleksey925/recall/internal/auth"
	"github.com/aleksey925/recall/internal/store"
)

const assistSamples = 10

type assistRequest struct {
	WordID        int64           `json:"word_id"`
	Lang          string          `json:"lang"`
	Categories    []string        `json:"categories"`
	Term          string          `json:"term"`
	Transcription string          `json:"transcription"`
	Translation   string          `json:"translation"`
	Examples      []store.Example `json:"examples"`
	Want          []assist.Field  `json:"want"`
}

func (req assistRequest) check() error {
	switch {
	case req.Lang == "":
		return &store.ValidationError{Field: "lang", Message: "is required"}
	case strings.TrimSpace(req.Term) == "" && strings.TrimSpace(req.Translation) == "":
		return &store.ValidationError{Field: "term", Message: "is required without a translation"}
	case len(req.Want) == 0:
		return &store.ValidationError{Field: "want", Message: "is required"}
	case strings.TrimSpace(req.Term) == "" && !slices.Contains(req.Want, assist.Term):
		return &store.ValidationError{Field: "want", Message: "needs the term when the term is empty"}
	}
	for _, f := range req.Want {
		if !f.Valid() {
			return &store.ValidationError{Field: "want", Message: "has an unknown field " + string(f)}
		}
	}
	return nil
}

func (wb *Web) apiAssist(w http.ResponseWriter, r *http.Request) {
	var req assistRequest
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	if err := req.check(); err != nil {
		fail(w, r, err)
		return
	}
	settings, err := wb.Store.Settings(r.Context(), currentUser(r))
	if err != nil {
		fail(w, r, err)
		return
	}
	words, err := wb.Store.SampleWords(r.Context(), currentUser(r), req.Lang, req.WordID, assistSamples)
	if err != nil {
		fail(w, r, err)
		return
	}
	samples := make([]assist.Sample, 0, len(words))
	for _, row := range words {
		samples = append(samples, assist.Sample{Term: row.Term, Transcription: row.Transcription, Translation: row.Translation})
	}
	card, err := wb.Assist.Fill(r.Context(), assist.Request{
		Lang: req.Lang, NativeLang: settings.NativeLang, Categories: req.Categories, Term: req.Term, Transcription: req.Transcription,
		Translation: req.Translation, Examples: req.Examples, Want: req.Want, Samples: samples,
	})
	if err != nil {
		log.Printf("[WARN] assist %q / %q: %v", req.Term, req.Translation, err)
		auth.WriteError(w, http.StatusBadGateway, "assist_failed", err.Error())
		return
	}
	writeJSON(w, card)
}
