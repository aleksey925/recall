package store

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/aleksey925/recall/internal/srs"
)

type Card struct {
	srs.Card
	UpdatedAt int64  `json:"updated_at"`
	Rev       int64  `json:"rev"`
	DeletedAt *int64 `json:"-"`
}

const cardColumns = "word_id, direction, state, priority, due_at, ease, reps, lapses, last_review, learned_at, " +
	"updated_at, deleted_at, rev"

func scanCard(row scanner) (Card, error) {
	var c Card
	var dueAt, lastReview, learnedAt, deletedAt sql.NullInt64
	if err := row.Scan(&c.WordID, &c.Direction, &c.State, &c.Priority, &dueAt, &c.Ease,
		&c.Reps, &c.Lapses, &lastReview, &learnedAt, &c.UpdatedAt, &deletedAt, &c.Rev); err != nil {
		return Card{}, err
	}
	c.DueAt = nullInt(dueAt)
	c.LastReview = nullInt(lastReview)
	c.LearnedAt = nullInt(learnedAt)
	c.DeletedAt = nullInt(deletedAt)
	return c, nil
}

func (tx *Tx) Card(user string, wordID int64, direction string) (Card, error) {
	c, err := scanCard(tx.queryRow("SELECT "+cardColumns+" FROM cards WHERE user_name = ? AND word_id = ? AND direction = ?",
		user, wordID, direction))
	if errors.Is(err, sql.ErrNoRows) {
		return Card{}, ErrNotFound
	}
	if err != nil {
		return Card{}, fmt.Errorf("read card: %w", err)
	}
	return c, nil
}

func (tx *Tx) PutCard(user string, c Card) error {
	if _, err := tx.exec(`INSERT INTO cards (user_name, word_id, direction, state, priority, due_at, ease,
		reps, lapses, last_review, learned_at, updated_at, deleted_at, rev) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_name, word_id, direction) DO UPDATE SET state = excluded.state, priority = excluded.priority,
		due_at = excluded.due_at, ease = excluded.ease, reps = excluded.reps,
		lapses = excluded.lapses, last_review = excluded.last_review, learned_at = excluded.learned_at, updated_at = excluded.updated_at,
		deleted_at = excluded.deleted_at, rev = excluded.rev`,
		user, c.WordID, c.Direction, c.State, c.Priority, c.DueAt, c.Ease, c.Reps, c.Lapses,
		c.LastReview, c.LearnedAt, tx.now, c.DeletedAt, tx.rev); err != nil {
		return fmt.Errorf("put card: %w", err)
	}
	return nil
}

func (tx *Tx) addReverseCards(user string) error {
	if _, err := tx.exec(`INSERT INTO cards (user_name, word_id, direction, state, due_at, ease, updated_at, rev)
		SELECT user_name, word_id, ?, ?, ?, ?, ?, ? FROM cards
		WHERE user_name = ? AND direction = ? AND state = ? AND reps > 0 AND deleted_at IS NULL
		ON CONFLICT (user_name, word_id, direction) DO UPDATE SET state = excluded.state, priority = 0,
		due_at = excluded.due_at, ease = excluded.ease, reps = 0, lapses = 0, last_review = NULL, learned_at = NULL,
		updated_at = excluded.updated_at, deleted_at = NULL, rev = excluded.rev WHERE cards.deleted_at IS NOT NULL`,
		srs.Reverse, srs.StateReview, tx.now, srs.EaseStart, tx.now, tx.rev,
		user, srs.Forward, srs.StateReview); err != nil {
		return fmt.Errorf("add reverse cards: %w", err)
	}
	return nil
}

func (tx *Tx) DeleteCard(user string, wordID int64, direction string) error {
	_, err := tx.exec(`UPDATE cards SET deleted_at = ?, updated_at = ?, rev = ?
		WHERE user_name = ? AND word_id = ? AND direction = ? AND deleted_at IS NULL`,
		tx.now, tx.now, tx.rev, user, wordID, direction)
	return err
}

func (tx *Tx) Cards(user string, wordID int64) ([]Card, error) {
	rows, err := tx.query("SELECT "+cardColumns+" FROM cards WHERE user_name = ? AND word_id = ? AND deleted_at IS NULL ORDER BY direction",
		user, wordID)
	if err != nil {
		return nil, err
	}
	var res []Card
	for rows.Next() {
		c, scanErr := scanCard(rows)
		if scanErr != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan card: %w", scanErr)
		}
		res = append(res, c)
	}
	return res, closeRows(rows)
}

func (tx *Tx) ResetAllProgress(user string) error {
	_, err := tx.dropCards("user_name = ?", user)
	return err
}
