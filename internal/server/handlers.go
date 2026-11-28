package server

import (
	"net/http"
	"strconv"

	"github.com/aleksey925/recall/internal/store"
)

type meResponse struct {
	User     string         `json:"user"`
	CSRF     string         `json:"csrf"`
	Version  string         `json:"version"`
	Settings store.Settings `json:"settings"`
}

func (wb *Web) apiMe(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	settings, err := wb.Store.Settings(r.Context(), user)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, meResponse{User: user, CSRF: wb.Auth.CSRFToken(r), Version: wb.Version, Settings: settings})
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
	writeJSON(w, http.StatusOK, snap)
}

func (wb *Web) apiSettings(w http.ResponseWriter, r *http.Request) {
	var patch store.SettingsPatch
	if err := decodeJSON(w, r, &patch); err != nil {
		fail(w, r, err)
		return
	}
	user := currentUser(r)
	var res changesResponse
	err := wb.Store.Tx(r.Context(), func(tx *store.Tx) error {
		if _, err := tx.UpdateSettings(user, patch); err != nil {
			return err
		}
		var err error
		res.Changes, err = tx.Changes(user)
		return err
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
