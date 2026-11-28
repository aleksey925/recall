package server

import (
	"net/http"
	"strconv"

	"github.com/aleksey925/recall/internal/store"
)

type result map[string]any

func (wb *Web) write(w http.ResponseWriter, r *http.Request, fn func(tx *store.Tx, user string) (result, error)) {
	user := currentUser(r)
	var res result
	err := wb.Store.Tx(r.Context(), func(tx *store.Tx) error {
		var err error
		if res, err = fn(tx, user); err != nil {
			return err
		}
		if res == nil {
			res = result{}
		}
		res["changes"], err = tx.Changes(user)
		return err
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, res)
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, store.ErrNotFound
	}
	return id, nil
}

func (wb *Web) withID(fn func(w http.ResponseWriter, r *http.Request, id int64)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r)
		if err != nil {
			fail(w, r, err)
			return
		}
		fn(w, r, id)
	}
}

type categoryRequest struct {
	Name string `json:"name"`
	Lang string `json:"lang"`
	Icon string `json:"icon"`
}

func (wb *Web) apiCreateCategory(w http.ResponseWriter, r *http.Request) {
	var req categoryRequest
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
		c, err := tx.CreateCategory(user, req.Name, req.Lang, req.Icon)
		return result{"id": c.ID}, err
	})
}

type categoryPatch struct {
	Name   *string `json:"name"`
	Lang   *string `json:"lang"`
	Icon   *string `json:"icon"`
	Shared *bool   `json:"shared"`
}

func (wb *Web) apiUpdateCategory(w http.ResponseWriter, r *http.Request, id int64) {
	var req categoryPatch
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
		_, err := tx.UpdateCategory(user, id, store.CategoryPatch{Name: req.Name, Lang: req.Lang, Icon: req.Icon,
			Shared: req.Shared})
		return nil, err
	})
}

func (wb *Web) undoable(kind string, op func(tx *store.Tx, user string, id int64) (store.Removed, error)) func(
	w http.ResponseWriter, r *http.Request, id int64) {
	return func(w http.ResponseWriter, r *http.Request, id int64) {
		wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
			removed, err := op(tx, user, id)
			if err != nil {
				return nil, err
			}
			undoID, err := tx.SaveUndo(user, kind, removed)
			return result{"undo_id": undoID}, err
		})
	}
}

func (wb *Web) apiCopyCategory(w http.ResponseWriter, r *http.Request, id int64) {
	wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
		c, err := tx.CopyCategory(user, id)
		return result{"id": c.ID}, err
	})
}

type wordRequest struct {
	CategoryIDs   []int64         `json:"category_ids"`
	Term          string          `json:"term"`
	Transcription string          `json:"transcription"`
	Translation   string          `json:"translation"`
	Examples      []store.Example `json:"examples"`
	ImageID       *int64          `json:"image_id"`
	StartLearning *bool           `json:"start_learning"`
}

func (req wordRequest) fields() store.WordFields {
	return store.WordFields{
		Term: req.Term, Transcription: req.Transcription, Translation: req.Translation, Examples: req.Examples, ImageID: req.ImageID,
	}
}

func (wb *Web) apiCreateWord(w http.ResponseWriter, r *http.Request) {
	var req wordRequest
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	paused := req.StartLearning != nil && !*req.StartLearning
	wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
		word, err := tx.CreateWord(user, req.CategoryIDs, req.fields(), paused)
		return result{"id": word.ID}, err
	})
}

func (wb *Web) apiUpdateWord(w http.ResponseWriter, r *http.Request, id int64) {
	var req wordRequest
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
		_, err := tx.UpdateWord(user, id, req.CategoryIDs, req.fields())
		return nil, err
	})
}

type copyRequest struct {
	CategoryID int64 `json:"category_id"`
}

func (wb *Web) apiCopyWord(w http.ResponseWriter, r *http.Request, id int64) {
	var req copyRequest
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
		word, err := tx.CopyWord(user, id, req.CategoryID)
		return result{"id": word.ID}, err
	})
}

func (wb *Web) apiUndo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
		return nil, tx.Undo(user, id)
	})
}

func clearCategory(tx *store.Tx, user string, id int64) (store.Removed, error) {
	return tx.ClearCategory(user, id)
}

func resetCategory(tx *store.Tx, user string, id int64) (store.Removed, error) {
	return tx.ResetCategoryProgress(user, id)
}

func (wb *Web) apiDeleteCategory(w http.ResponseWriter, r *http.Request, id int64) {
	wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
		c, err := tx.OwnCategory(user, id)
		if err != nil {
			return nil, err
		}
		removed, err := tx.DeleteCategory(user, id)
		if err != nil || c.Shared {
			return nil, err
		}
		undoID, err := tx.SaveUndo(user, store.UndoDeleteCategory, removed)
		return result{"undo_id": undoID}, err
	})
}

func (wb *Web) apiResetProgress(w http.ResponseWriter, r *http.Request) {
	wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
		n, err := tx.ResetAllProgress(user)
		return result{"cards": n}, err
	})
}

func (wb *Web) apiDeleteWord(w http.ResponseWriter, r *http.Request, id int64) {
	var categoryID int64
	if raw := r.URL.Query().Get("category"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			fail(w, r, store.ErrNotFound)
			return
		}
		categoryID = parsed
	}
	wb.undoable(store.UndoDeleteWord, func(tx *store.Tx, user string, id int64) (store.Removed, error) {
		return tx.DeleteWord(user, id, categoryID)
	})(w, r, id)
}
