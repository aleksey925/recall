package store

import (
	"database/sql"
	"errors"
	"fmt"
)

type StudyEntry struct {
	CategoryID int64 `json:"category_id"`
	AddedAt    int64 `json:"added_at"`
	Rev        int64 `json:"rev"`
}

func (tx *Tx) StudyAdd(user string, categoryID, at int64) error {
	if _, err := tx.ReadableCategory(user, categoryID); err != nil {
		return err
	}
	if _, err := tx.exec(`INSERT INTO study_set (user_name, category_id, added_at, removed, rev) VALUES (?, ?, ?, 0, ?)
		ON CONFLICT (user_name, category_id) DO UPDATE SET
		added_at = CASE WHEN study_set.removed = 1 THEN excluded.added_at ELSE study_set.added_at END,
		removed = 0, rev = excluded.rev`, user, categoryID, at, tx.rev); err != nil {
		return fmt.Errorf("add to study set: %w", err)
	}
	return nil
}

func (tx *Tx) StudyRemove(user string, categoryID int64) error {
	if _, err := tx.exec("UPDATE study_set SET removed = 1, rev = ? WHERE user_name = ? AND category_id = ? AND removed = 0",
		tx.rev, user, categoryID); err != nil {
		return fmt.Errorf("remove from study set: %w", err)
	}
	return nil
}

func (tx *Tx) StudyEntry(user string, categoryID int64) (StudyEntry, bool, error) {
	var e StudyEntry
	var removed bool
	err := tx.queryRow("SELECT category_id, added_at, removed, rev FROM study_set WHERE user_name = ? AND category_id = ?",
		user, categoryID).Scan(&e.CategoryID, &e.AddedAt, &removed, &e.Rev)
	if errors.Is(err, sql.ErrNoRows) {
		return StudyEntry{}, false, nil
	}
	if err != nil {
		return StudyEntry{}, false, fmt.Errorf("read study row: %w", err)
	}
	return e, !removed, nil
}

func (tx *Tx) PutStudy(user string, categoryID, addedAt int64) error {
	if _, err := tx.exec(`INSERT INTO study_set (user_name, category_id, added_at, removed, rev) VALUES (?, ?, ?, 0, ?)
		ON CONFLICT (user_name, category_id) DO UPDATE SET added_at = excluded.added_at, removed = 0, rev = excluded.rev`,
		user, categoryID, addedAt, tx.rev); err != nil {
		return fmt.Errorf("put study row: %w", err)
	}
	return nil
}
