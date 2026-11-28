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
	ID       string
	PrevJSON *string
	Result   string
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
	if _, err := tx.exec(`INSERT INTO actions (id, user_name, prev_json, result, received_at) VALUES (?, ?, ?, ?, ?)`,
		a.ID, user, a.PrevJSON, a.Result, tx.now); err != nil {
		return fmt.Errorf("save action: %w", err)
	}
	return nil
}

func (tx *Tx) ActionByID(user, id string) (Action, error) {
	a := Action{ID: id}
	var prev sql.NullString
	err := tx.queryRow("SELECT prev_json, result FROM actions WHERE id = ? AND user_name = ?", id, user).Scan(&prev, &a.Result)
	if errors.Is(err, sql.ErrNoRows) {
		return Action{}, ErrNotFound
	}
	if err != nil {
		return Action{}, fmt.Errorf("read action: %w", err)
	}
	a.PrevJSON = nullString(prev)
	return a, nil
}

func (tx *Tx) SetActionResult(user, id, result string) error {
	_, err := tx.exec("UPDATE actions SET result = ? WHERE id = ? AND user_name = ?", result, id, user)
	return err
}
