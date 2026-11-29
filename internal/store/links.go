package store

import (
	"fmt"
)

type Link struct {
	WordID     int64 `json:"word_id"`
	CategoryID int64 `json:"category_id"`
}

func (tx *Tx) linkAndTouch(wordID, categoryID int64) (bool, error) {
	linked, err := tx.insertLink(wordID, categoryID)
	if err != nil || !linked {
		return linked, err
	}
	return true, tx.touchWord(wordID)
}

func (tx *Tx) insertLink(wordID, categoryID int64) (bool, error) {
	res, err := tx.exec("INSERT OR IGNORE INTO word_categories (word_id, category_id, added_at) VALUES (?, ?, ?)",
		wordID, categoryID, tx.now)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("count links: %w", err)
	}
	return n > 0, nil
}

func (tx *Tx) touchWord(wordID int64) error {
	_, err := tx.exec("UPDATE words SET rev = ? WHERE id = ?", tx.rev, wordID)
	return err
}

func (tx *Tx) linkedCategories(wordID int64) ([]int64, error) {
	return tx.int64s("SELECT category_id FROM word_categories WHERE word_id = ? ORDER BY added_at, category_id", wordID)
}

func (tx *Tx) links(where, order string, args ...any) ([]Link, error) {
	rows, err := tx.query("SELECT word_id, category_id FROM word_categories WHERE "+where+" ORDER BY "+order, args...)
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
	if res.Links, err = tx.links(where, "word_id, category_id", args...); err != nil {
		return Removed{}, err
	}
	if _, err = tx.exec("DELETE FROM word_categories WHERE "+where, args...); err != nil {
		return Removed{}, err
	}
	var touched []int64
	for _, l := range res.Links {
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
		return tx.touchWord(wordID)
	}
	keys, err := tx.dropCards("word_id = ?", wordID)
	if err != nil {
		return err
	}
	res.Cards = append(res.Cards, keys...)
	res.Words = append(res.Words, wordID)
	_, err = tx.exec("UPDATE words SET deleted_at = ?, updated_at = ?, rev = ? WHERE id = ?", tx.now, tx.now, tx.rev, wordID)
	return err
}
