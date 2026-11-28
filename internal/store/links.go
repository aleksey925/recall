package store

import (
	"database/sql"
	"fmt"
)

type Link struct {
	WordID     int64 `json:"word_id"`
	CategoryID int64 `json:"category_id"`
}

func readableBy(alias string) string {
	return alias + ".owner = :user AND " + alias + ".deleted_at IS NULL"
}

func (tx *Tx) wordReadable(user string, wordID int64) (bool, error) {
	var n int
	if err := tx.queryRow("SELECT COUNT(*) FROM words w WHERE w.id = :word AND "+readableBy("w"),
		sql.Named("word", wordID), sql.Named("user", user)).Scan(&n); err != nil {
		return false, fmt.Errorf("check word access: %w", err)
	}
	return n > 0, nil
}

func (tx *Tx) link(wordID, categoryID int64) (bool, error) {
	res, err := tx.exec(`INSERT INTO word_categories (word_id, category_id, added_at, rev) VALUES (?, ?, ?, ?)
		ON CONFLICT (word_id, category_id) DO UPDATE SET deleted_at = NULL, added_at = excluded.added_at, rev = excluded.rev
		WHERE deleted_at IS NOT NULL`, wordID, categoryID, tx.now, tx.rev)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("count links: %w", err)
	}
	return n > 0, nil
}

func (tx *Tx) linkedCategories(wordID int64) ([]int64, error) {
	return tx.int64s(`SELECT category_id FROM word_categories WHERE word_id = ? AND deleted_at IS NULL
		ORDER BY added_at, category_id`, wordID)
}

func (tx *Tx) liveLinks(where, order string, args ...any) ([]Link, error) {
	rows, err := tx.query("SELECT word_id, category_id FROM word_categories WHERE deleted_at IS NULL AND "+where+" ORDER BY "+order, args...)
	if err != nil {
		return nil, err
	}
	var res []Link
	for rows.Next() {
		var l Link
		if err = rows.Scan(&l.WordID, &l.CategoryID); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan link: %w", err)
		}
		res = append(res, l)
	}
	return res, closeRows(rows)
}

func (tx *Tx) removeLinks(where string, args ...any) (Removed, error) {
	var res Removed
	var err error
	if res.Links, err = tx.liveLinks(where, "word_id, category_id", args...); err != nil {
		return Removed{}, err
	}
	var touched []int64
	for _, l := range res.Links {
		if _, err = tx.exec("UPDATE word_categories SET deleted_at = ?, rev = ? WHERE word_id = ? AND category_id = ?",
			tx.now, tx.rev, l.WordID, l.CategoryID); err != nil {
			return Removed{}, err
		}
		if len(touched) == 0 || touched[len(touched)-1] != l.WordID {
			touched = append(touched, l.WordID)
		}
	}
	for _, wordID := range touched {
		if err := tx.settleWord(wordID, &res); err != nil {
			return Removed{}, err
		}
	}
	return res, nil
}

func (tx *Tx) settleWord(wordID int64, res *Removed) error {
	left, err := tx.linkedCategories(wordID)
	if err != nil {
		return err
	}
	if len(left) > 0 {
		return nil
	}
	keys, err := tx.dropCards("word_id = ?", wordID)
	if err != nil {
		return err
	}
	res.Cards = append(res.Cards, keys...)
	res.Words = append(res.Words, wordID)
	_, err = tx.exec("UPDATE words SET deleted_at = ?, updated_at = ?, rev = ? WHERE id = ? AND deleted_at IS NULL",
		tx.now, tx.now, tx.rev, wordID)
	return err
}
