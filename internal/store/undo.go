package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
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
