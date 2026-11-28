package store

import (
	"database/sql"
	"errors"
	"fmt"
)

const (
	ResultApplied = "applied"
	ResultSkipped = "skipped"
	ResultUndone  = "undone"
)

type Action struct {
	ID         string
	Action     string
	WordID     *int64
	Direction  *string
	CategoryID *int64
	RefID      *string
	PrevJSON   *string
	Result     string
	At         int64
	ReceivedAt int64
}

func (tx *Tx) ActionResult(user, id string) (string, bool, error) {
	var owner, result string
	err := tx.queryRow("SELECT user_name, result FROM actions WHERE id = ?", id).Scan(&owner, &result)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read action: %w", err)
	}
	if owner != user {
		return ResultSkipped, true, nil
	}
	return result, true, nil
}

func (tx *Tx) SaveAction(user string, a Action) error {
	if _, err := tx.exec(`INSERT INTO actions (id, user_name, action, word_id, direction, category_id, ref_id, prev_json,
		result, at, received_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, user, a.Action, a.WordID, a.Direction, a.CategoryID, a.RefID, a.PrevJSON, a.Result, a.At, tx.now); err != nil {
		return fmt.Errorf("save action: %w", err)
	}
	return nil
}

func (tx *Tx) ActionByID(user, id string) (Action, error) {
	var a Action
	var wordID, categoryID sql.NullInt64
	var direction, refID, prev sql.NullString
	err := tx.queryRow(`SELECT id, action, word_id, direction, category_id, ref_id, prev_json, result, at, received_at
		FROM actions WHERE id = ? AND user_name = ?`, id, user).Scan(&a.ID, &a.Action, &wordID, &direction, &categoryID,
		&refID, &prev, &a.Result, &a.At, &a.ReceivedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Action{}, ErrNotFound
	}
	if err != nil {
		return Action{}, fmt.Errorf("read action: %w", err)
	}
	a.WordID, a.CategoryID = nullInt(wordID), nullInt(categoryID)
	a.Direction, a.RefID, a.PrevJSON = nullString(direction), nullString(refID), nullString(prev)
	return a, nil
}

func (tx *Tx) SetActionResult(id, result string) error {
	_, err := tx.exec("UPDATE actions SET result = ? WHERE id = ?", result, id)
	return err
}
