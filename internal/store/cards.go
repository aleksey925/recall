package store

import (
	"database/sql"
	"errors"
	"fmt"
)

const (
	Forward = "fwd"
	Reverse = "rev"
)

const (
	StateQueued   = "queued"
	StatePaused   = "paused"
	StateReview   = "review"
	StateMastered = "mastered"
	StateKnown    = "known"
)

type Card struct {
	WordID     int64    `json:"word_id"`
	Direction  string   `json:"direction"`
	State      string   `json:"state"`
	Priority   int64    `json:"priority"`
	DueAt      *int64   `json:"due_at"`
	Stability  *float64 `json:"stability"`
	Difficulty *float64 `json:"difficulty"`
	Reps       int      `json:"reps"`
	Lapses     int      `json:"lapses"`
	LastReview *int64   `json:"last_review"`
	UpdatedAt  int64    `json:"updated_at"`
	Rev        int64    `json:"rev"`
	DeletedAt  *int64   `json:"-"`
}

const cardColumns = "word_id, direction, state, priority, due_at, stability, difficulty, reps, lapses, last_review, " +
	"updated_at, deleted_at, rev"

func scanCard(row scanner) (Card, error) {
	var c Card
	var dueAt, lastReview, deletedAt sql.NullInt64
	var stability, difficulty sql.NullFloat64
	if err := row.Scan(&c.WordID, &c.Direction, &c.State, &c.Priority, &dueAt, &stability, &difficulty,
		&c.Reps, &c.Lapses, &lastReview, &c.UpdatedAt, &deletedAt, &c.Rev); err != nil {
		return Card{}, err
	}
	c.DueAt = nullInt(dueAt)
	c.LastReview = nullInt(lastReview)
	c.DeletedAt = nullInt(deletedAt)
	if stability.Valid {
		c.Stability = &stability.Float64
	}
	if difficulty.Valid {
		c.Difficulty = &difficulty.Float64
	}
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
	if _, err := tx.exec(`INSERT INTO cards (user_name, word_id, direction, state, priority, due_at, stability, difficulty,
		reps, lapses, last_review, updated_at, deleted_at, rev) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_name, word_id, direction) DO UPDATE SET state = excluded.state, priority = excluded.priority,
		due_at = excluded.due_at, stability = excluded.stability, difficulty = excluded.difficulty, reps = excluded.reps,
		lapses = excluded.lapses, last_review = excluded.last_review, updated_at = excluded.updated_at,
		deleted_at = excluded.deleted_at, rev = excluded.rev`,
		user, c.WordID, c.Direction, c.State, c.Priority, c.DueAt, c.Stability, c.Difficulty, c.Reps, c.Lapses,
		c.LastReview, tx.now, c.DeletedAt, tx.rev); err != nil {
		return fmt.Errorf("put card: %w", err)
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

func (tx *Tx) moveCards(user string, from, to int64) error {
	cards, err := tx.Cards(user, from)
	if err != nil {
		return err
	}
	for _, c := range cards {
		c.WordID = to
		if err := tx.PutCard(user, c); err != nil {
			return err
		}
		if err := tx.DeleteCard(user, from, c.Direction); err != nil {
			return err
		}
	}
	return nil
}

func (tx *Tx) ResetAllProgress(user string) (int, error) {
	keys, err := tx.dropCards("user_name = ?", user)
	return len(keys), err
}
