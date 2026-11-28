package server

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/aleksey925/recall/internal/auth"
	"github.com/aleksey925/recall/internal/store"
)

const maxJSONBody = 1 << 20

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		log.Printf("[DEBUG] write json: %v", err)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return err
		}
		return &store.ValidationError{Field: "body", Message: "is not valid JSON: " + err.Error()}
	}
	return nil
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	var verr *store.ValidationError
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &verr):
		auth.WriteFieldError(w, http.StatusBadRequest, "validation", verr.Error(), verr.Field)
	case errors.As(err, &tooLarge):
		auth.WriteError(w, http.StatusRequestEntityTooLarge, "too_large", "the request body is too large")
	case errors.Is(err, errPlanExpired):
		auth.WriteError(w, http.StatusGone, "plan_expired", err.Error())
	case errors.Is(err, store.ErrNotFound):
		auth.WriteError(w, http.StatusNotFound, "not_found", "not found")
	case errors.Is(err, store.ErrNotOwner):
		auth.WriteError(w, http.StatusForbidden, "not_owner", "only the owner can change this")
	case errors.Is(err, store.ErrNameTaken):
		auth.WriteError(w, http.StatusConflict, "name_taken", "you already have a category with this name")
	case errors.Is(err, store.ErrLangLocked):
		auth.WriteError(w, http.StatusConflict, "lang_locked", "the language of a category with words cannot change")
	case errors.Is(err, store.ErrLangMismatch):
		auth.WriteError(w, http.StatusUnprocessableEntity, "lang_mismatch", "the categories have different languages")
	default:
		log.Printf("[ERROR] %s %s: %v", r.Method, r.URL.Path, err)
		auth.WriteError(w, http.StatusInternalServerError, "internal", "internal error")
	}
}

func currentUser(r *http.Request) string {
	user, _ := auth.User(r)
	return user
}

type changesResponse struct {
	Changes store.Snapshot `json:"changes"`
}
