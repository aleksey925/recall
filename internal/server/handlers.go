package server

import (
	"net/http"
	"strconv"

	"github.com/aleksey925/recall/internal/store"
)

type meResponse struct {
	User   string `json:"user"`
	CSRF   string `json:"csrf"`
	Assist bool   `json:"assist"`
}

func (wb *Web) apiMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, meResponse{User: currentUser(r), CSRF: wb.Auth.CSRFToken(r), Assist: wb.Assist != nil})
}

func (wb *Web) apiSnapshot(w http.ResponseWriter, r *http.Request) {
	since := int64(-1)
	if raw := r.URL.Query().Get("since"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			fail(w, r, &store.ValidationError{Field: "since", Message: "must be a non-negative number"})
			return
		}
		since = v
	}
	snap, err := wb.Store.Snapshot(r.Context(), currentUser(r), since)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, snap)
}

func (wb *Web) apiSettings(w http.ResponseWriter, r *http.Request) {
	var patch store.SettingsPatch
	if err := decodeJSON(w, r, &patch); err != nil {
		fail(w, r, err)
		return
	}
	wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
		_, err := tx.UpdateSettings(user, patch)
		return nil, err
	})
}
