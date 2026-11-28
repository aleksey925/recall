package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

type Snapshot struct {
	Rev        int64         `json:"rev"`
	Full       bool          `json:"full"`
	Settings   Settings      `json:"settings"`
	Categories []CategoryRow `json:"categories"`
	Words      []WordRow     `json:"words"`
	StudySet   []StudyRow    `json:"study_set"`
	Cards      []CardRow     `json:"cards"`
}

type CategoryRow struct {
	Category
	Deleted bool
}

func (r CategoryRow) MarshalJSON() ([]byte, error) {
	if r.Deleted {
		return json.Marshal(struct {
			ID      int64 `json:"id"`
			Deleted bool  `json:"deleted"`
		}{r.ID, true})
	}
	return json.Marshal(r.Category)
}

type WordRow struct {
	Word
	Deleted bool
}

func (r WordRow) MarshalJSON() ([]byte, error) {
	if r.Deleted {
		return json.Marshal(struct {
			ID      int64 `json:"id"`
			Deleted bool  `json:"deleted"`
		}{r.ID, true})
	}
	return json.Marshal(r.Word)
}

type StudyRow struct {
	StudyEntry
	Deleted bool
}

func (r StudyRow) MarshalJSON() ([]byte, error) {
	if r.Deleted {
		return json.Marshal(struct {
			CategoryID int64 `json:"category_id"`
			Deleted    bool  `json:"deleted"`
		}{r.CategoryID, true})
	}
	return json.Marshal(r.StudyEntry)
}

type CardRow struct {
	Card
	Deleted bool
}

func (r CardRow) MarshalJSON() ([]byte, error) {
	if r.Deleted {
		return json.Marshal(struct {
			WordID    int64  `json:"word_id"`
			Direction string `json:"direction"`
			Deleted   bool   `json:"deleted"`
		}{r.WordID, r.Direction, true})
	}
	return json.Marshal(r.Card)
}

const readableCategory = "(c.owner IS NULL OR c.shared = 1 OR c.owner = :user) AND c.deleted_at IS NULL"

func (s *Store) Snapshot(ctx context.Context, user string, since int64) (Snapshot, error) {
	var res Snapshot
	err := s.read(ctx, func(tx *sql.Tx) error {
		var minRev int64
		if err := tx.QueryRowContext(ctx, "SELECT (SELECT value FROM meta WHERE key = 'rev'), (SELECT value FROM meta WHERE key = 'min_rev')").
			Scan(&res.Rev, &minRev); err != nil {
			return fmt.Errorf("read rev: %w", err)
		}
		res.Full = since < 0 || since < minRev || since > res.Rev
		if res.Full {
			since = -1
		}
		return collect(ctx, tx, user, since, res.Rev, &res)
	})
	if err != nil {
		return Snapshot{}, err
	}
	return res, nil
}

func (tx *Tx) Changes(user string) (Snapshot, error) {
	res := Snapshot{Rev: tx.rev}
	if err := collect(tx.ctx, tx.tx, user, tx.rev-1, tx.rev, &res); err != nil {
		return Snapshot{}, err
	}
	return res, nil
}

type rowsQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func collect(ctx context.Context, q rowsQuerier, user string, since, until int64, res *Snapshot) error {
	args := []any{sql.Named("user", user), sql.Named("since", since), sql.Named("until", until)}
	settings, err := scanSettings(q.QueryRowContext(ctx, "SELECT "+settingsColumns+" FROM user_settings WHERE user_name = :user", args...))
	switch err {
	case nil:
		res.Settings = settings
	case sql.ErrNoRows: //nolint:errorlint // database/sql returns the sentinel itself
		res.Settings = DefaultSettings
	default:
		return fmt.Errorf("read settings: %w", err)
	}

	if err := collectCategories(ctx, q, user, since, args, res); err != nil {
		return err
	}
	if err := collectWords(ctx, q, since, args, res); err != nil {
		return err
	}
	if err := collectStudy(ctx, q, since, args, res); err != nil {
		return err
	}
	return collectCards(ctx, q, since, args, res)
}

func collectCategories(ctx context.Context, q rowsQuerier, user string, since int64, args []any, res *Snapshot) error {
	query := "SELECT " + prefixed("c.", categoryColumns) + " FROM categories c WHERE "
	if since < 0 {
		query += readableCategory
	} else {
		query += "(c.rev > :since AND c.rev <= :until) OR (c.owner = :user AND c.shared = 1 AND c.deleted_at IS NULL)"
	}
	rows, err := q.QueryContext(ctx, query+" ORDER BY c.id", args...)
	if err != nil {
		return fmt.Errorf("read categories: %w", err)
	}
	res.Categories = []CategoryRow{}
	for rows.Next() {
		c, scanErr := scanCategory(rows)
		if scanErr != nil {
			_ = rows.Close()
			return fmt.Errorf("scan category: %w", scanErr)
		}
		res.Categories = append(res.Categories, CategoryRow{Category: c, Deleted: !c.ReadableBy(user)})
	}
	if err := closeRows(rows); err != nil {
		return err
	}
	for i, row := range res.Categories {
		if row.Deleted || !row.Shared || !row.OwnedBy(user) {
			continue
		}
		n, countErr := countLearners(func(query string, a ...any) *sql.Row { return q.QueryRowContext(ctx, query, a...) }, user, row.ID)
		if countErr != nil {
			return countErr
		}
		res.Categories[i].Learners = &n
	}
	return nil
}

func collectWords(ctx context.Context, q rowsQuerier, since int64, args []any, res *Snapshot) error {
	query := "SELECT " + prefixed("w.", wordColumns) + " FROM words w JOIN categories c ON c.id = w.category_id WHERE " + readableCategory
	if since < 0 {
		query += " AND w.deleted_at IS NULL"
	} else {
		query += " AND w.id IN (SELECT id FROM words WHERE rev > :since AND rev <= :until" +
			" UNION ALL SELECT cw.id FROM categories cc JOIN words cw ON cw.category_id = cc.id" +
			" WHERE cc.rev > :since AND cc.rev <= :until AND cw.deleted_at IS NULL)"
	}
	rows, err := q.QueryContext(ctx, query+" ORDER BY w.id", args...)
	if err != nil {
		return fmt.Errorf("read words: %w", err)
	}
	res.Words = []WordRow{}
	for rows.Next() {
		w, scanErr := scanWord(rows)
		if scanErr != nil {
			_ = rows.Close()
			return fmt.Errorf("scan word: %w", scanErr)
		}
		res.Words = append(res.Words, WordRow{Word: w, Deleted: w.DeletedAt != nil})
	}
	return closeRows(rows)
}

func collectStudy(ctx context.Context, q rowsQuerier, since int64, args []any, res *Snapshot) error {
	query := "SELECT s.category_id, s.added_at, s.removed, s.rev FROM study_set s" +
		" JOIN categories c ON c.id = s.category_id WHERE s.user_name = :user"
	if since < 0 {
		query += " AND s.removed = 0 AND " + readableCategory
	} else {
		query += " AND s.rev > :since AND s.rev <= :until"
	}
	rows, err := q.QueryContext(ctx, query+" ORDER BY s.category_id", args...)
	if err != nil {
		return fmt.Errorf("read study set: %w", err)
	}
	res.StudySet = []StudyRow{}
	for rows.Next() {
		var e StudyEntry
		var removed bool
		if err = rows.Scan(&e.CategoryID, &e.AddedAt, &removed, &e.Rev); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan study row: %w", err)
		}
		res.StudySet = append(res.StudySet, StudyRow{StudyEntry: e, Deleted: removed})
	}
	return closeRows(rows)
}

func collectCards(ctx context.Context, q rowsQuerier, since int64, args []any, res *Snapshot) error {
	query := "SELECT " + prefixed("k.", cardColumns) + " FROM cards k"
	if since < 0 {
		query += " JOIN words w ON w.id = k.word_id JOIN categories c ON c.id = w.category_id" +
			" WHERE k.user_name = :user AND k.deleted_at IS NULL AND w.deleted_at IS NULL AND " + readableCategory
	} else {
		query += " WHERE k.user_name = :user AND k.rev > :since AND k.rev <= :until"
	}
	rows, err := q.QueryContext(ctx, query+" ORDER BY k.word_id, k.direction", args...)
	if err != nil {
		return fmt.Errorf("read cards: %w", err)
	}
	res.Cards = []CardRow{}
	for rows.Next() {
		c, scanErr := scanCard(rows)
		if scanErr != nil {
			_ = rows.Close()
			return fmt.Errorf("scan card: %w", scanErr)
		}
		res.Cards = append(res.Cards, CardRow{Card: c, Deleted: c.DeletedAt != nil})
	}
	return closeRows(rows)
}

func prefixed(prefix, columns string) string {
	out := make([]byte, 0, len(columns)*2)
	out = append(out, prefix...)
	for i := range len(columns) {
		out = append(out, columns[i])
		if columns[i] == ' ' && i > 0 && columns[i-1] == ',' {
			out = append(out, prefix...)
		}
	}
	return string(out)
}
