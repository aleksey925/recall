package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/aleksey925/recall/internal/search"
)

const UndoTTL = 10 * time.Minute

const (
	UndoDeleteWord     = "delete_word"
	UndoDeleteCategory = "delete_category"
	UndoClearCategory  = "clear_category"
	UndoResetCategory  = "reset_category"
	UndoImport         = "import"
)

func (tx *Tx) SaveUndo(user, kind string, payload any) (string, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode undo payload: %w", err)
	}
	id := newID()
	if _, err = tx.exec("INSERT INTO undo_log (id, user_name, kind, payload, expires_at) VALUES (?, ?, ?, ?, ?)",
		id, user, kind, string(data), tx.now+int64(UndoTTL/time.Second)); err != nil {
		return "", fmt.Errorf("save undo: %w", err)
	}
	return id, nil
}

func (tx *Tx) TakeUndo(user, id string) (string, json.RawMessage, error) {
	var kind, payload string
	var expiresAt int64
	err := tx.queryRow("SELECT kind, payload, expires_at FROM undo_log WHERE id = ? AND user_name = ?", id, user).
		Scan(&kind, &payload, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, ErrNotFound
	}
	if err != nil {
		return "", nil, fmt.Errorf("read undo: %w", err)
	}
	if _, err = tx.exec("DELETE FROM undo_log WHERE id = ?", id); err != nil {
		return "", nil, err
	}
	if expiresAt < tx.now {
		return "", nil, ErrNotFound
	}
	return kind, json.RawMessage(payload), nil
}

func (tx *Tx) Undo(user, id string) error {
	kind, payload, err := tx.TakeUndo(user, id)
	if err != nil {
		return err
	}
	var removed Removed
	if kind != UndoImport {
		if err = json.Unmarshal(payload, &removed); err != nil {
			return fmt.Errorf("decode undo payload: %w", err)
		}
	}
	switch kind {
	case UndoDeleteCategory:
		if restoreErr := tx.restoreCategory(user, removed.CategoryID); restoreErr != nil {
			return restoreErr
		}
	case UndoClearCategory:
		if _, err = tx.OwnCategory(user, removed.CategoryID); err != nil {
			return err
		}
	case UndoDeleteWord, UndoResetCategory:
	case UndoImport:
		return tx.undoImport(user, payload)
	default:
		return fmt.Errorf("unknown undo kind %q", kind)
	}
	return tx.restore(user, removed)
}

func (tx *Tx) restoreCategory(user string, id int64) error {
	c, err := tx.categoryRow(id)
	if err != nil {
		return err
	}
	if !c.OwnedBy(user) {
		return ErrNotFound
	}
	if c.DeletedAt == nil {
		return nil
	}
	name, err := tx.freeName(user, c.Lang, c.Name)
	if err != nil {
		return err
	}
	_, err = tx.exec(`UPDATE categories SET deleted_at = NULL, name = ?, name_norm = ?, updated_at = ?, rev = ? WHERE id = ?`,
		name, search.Norm(name), tx.now, tx.rev, id)
	return err
}

func (tx *Tx) restore(user string, r Removed) error {
	removedWords := make(map[int64]bool, len(r.Words))
	for _, id := range r.Words {
		removedWords[id] = true
	}
	for _, l := range r.Links {
		res, err := tx.exec(`INSERT OR IGNORE INTO word_categories (word_id, category_id, added_at) SELECT ?, ?, ?
			WHERE EXISTS (SELECT 1 FROM categories c JOIN words w ON w.id = ? WHERE c.id = ? AND c.owner = ? AND c.deleted_at IS NULL
				AND c.lang = w.lang AND (? OR w.deleted_at IS NULL))`,
			l.WordID, l.CategoryID, tx.now, l.WordID, l.CategoryID, user, removedWords[l.WordID])
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("count restored links: %w", err)
		}
		if n == 0 {
			continue
		}
		if touchErr := tx.touchWord(l.WordID); touchErr != nil {
			return touchErr
		}
	}
	for _, wordID := range r.Words {
		if _, err := tx.exec(`UPDATE words SET deleted_at = NULL, updated_at = ?, rev = ?
			WHERE id = ? AND deleted_at IS NOT NULL AND EXISTS (SELECT 1 FROM word_categories l WHERE l.word_id = words.id)`,
			tx.now, tx.rev, wordID); err != nil {
			return err
		}
	}
	for _, k := range r.Cards {
		if _, err := tx.exec(`UPDATE cards SET deleted_at = NULL, updated_at = ?, rev = ?
			WHERE user_name = ? AND word_id = ? AND direction = ? AND deleted_at IS NOT NULL
			AND EXISTS (SELECT 1 FROM words w WHERE w.id = cards.word_id AND w.deleted_at IS NULL)`,
			tx.now, tx.rev, user, k.WordID, k.Direction); err != nil {
			return err
		}
	}
	if r.StudyAddedAt == nil {
		return nil
	}
	_, err := tx.exec("UPDATE study_set SET removed = 0, added_at = ?, rev = ? WHERE user_name = ? AND category_id = ? AND removed = 1",
		*r.StudyAddedAt, tx.rev, user, r.CategoryID)
	return err
}
