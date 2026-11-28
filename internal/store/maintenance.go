package store

import (
	"context"
	"fmt"
	"time"
)

const (
	TombstoneAge = 30 * 24 * time.Hour
	ImageAge     = 24 * time.Hour
	ActionAge    = 60 * 24 * time.Hour
)

type CleanupStats struct {
	Categories int64
	Links      int64
	Words      int64
	Cards      int64
	Study      int64
	Images     int64
	Undo       int64
	Actions    int64
}

const (
	purgedLinks = `deleted_at < ?1 OR word_id IN (SELECT id FROM words WHERE deleted_at < ?1)
		OR category_id IN (SELECT id FROM categories WHERE deleted_at < ?1)`
	purgedCards = "deleted_at < ?1 OR word_id IN (SELECT id FROM words WHERE deleted_at < ?1)"
)

func (s *Store) Cleanup(ctx context.Context) (CleanupStats, error) {
	var st CleanupStats
	err := s.Tx(ctx, func(tx *Tx) error {
		before := tx.now - int64(TombstoneAge/time.Second)
		var maxRev int64
		if err := tx.queryRow(`SELECT MAX(
			COALESCE((SELECT MAX(rev) FROM categories WHERE deleted_at < ?1), 0),
			COALESCE((SELECT MAX(rev) FROM word_categories WHERE `+purgedLinks+`), 0),
			COALESCE((SELECT MAX(rev) FROM words WHERE deleted_at < ?1), 0),
			COALESCE((SELECT MAX(rev) FROM cards WHERE `+purgedCards+`), 0),
			COALESCE((SELECT MAX(rev) FROM study_set WHERE category_id IN
				(SELECT id FROM categories WHERE deleted_at < ?1)), 0))`, before).Scan(&maxRev); err != nil {
			return fmt.Errorf("find purged revs: %w", err)
		}

		steps := []struct {
			count *int64
			query string
			args  []any
		}{
			{&st.Links, "DELETE FROM word_categories WHERE " + purgedLinks, []any{before}},
			{&st.Cards, "DELETE FROM cards WHERE " + purgedCards, []any{before}},
			{&st.Study, "DELETE FROM study_set WHERE category_id IN (SELECT id FROM categories WHERE deleted_at < ?1)",
				[]any{before}},
			{&st.Words, "DELETE FROM words WHERE deleted_at < ?1", []any{before}},
			{&st.Categories, "DELETE FROM categories WHERE deleted_at < ?1", []any{before}},
			{&st.Images, "DELETE FROM images WHERE created_at < ? AND NOT EXISTS (SELECT 1 FROM words w WHERE w.image_id = images.id)",
				[]any{tx.now - int64(ImageAge/time.Second)}},
			{&st.Undo, "DELETE FROM undo_log WHERE expires_at < ?", []any{tx.now}},
			{&st.Actions, "DELETE FROM actions WHERE received_at < ?", []any{tx.now - int64(ActionAge/time.Second)}},
		}
		for _, step := range steps {
			res, err := tx.exec(step.query, step.args...)
			if err != nil {
				return err
			}
			if *step.count, err = res.RowsAffected(); err != nil {
				return fmt.Errorf("count purged rows: %w", err)
			}
		}
		if _, err := tx.exec("UPDATE meta SET value = MAX(value, ?) WHERE key = 'min_rev'", maxRev); err != nil {
			return err
		}
		return nil
	})
	return st, err
}

func (s *Store) PurgeUser(ctx context.Context, user string) error {
	return s.Tx(ctx, func(tx *Tx) error {
		shared, err := tx.int64s("SELECT id FROM categories WHERE owner = ? AND shared = 1 AND deleted_at IS NULL", user)
		if err != nil {
			return err
		}
		for _, id := range shared {
			c, readErr := tx.categoryRow(id)
			if readErr != nil {
				return readErr
			}
			if copyErr := tx.giveCopies(user, c, broadLearners); copyErr != nil {
				return copyErr
			}
		}
		own := "SELECT id FROM words WHERE owner = ?1"
		for _, query := range []string{
			"DELETE FROM cards WHERE user_name = ?1 OR word_id IN (" + own + ")",
			"DELETE FROM study_set WHERE user_name = ?1 OR category_id IN (SELECT id FROM categories WHERE owner = ?1)",
			"DELETE FROM word_categories WHERE word_id IN (" + own + ") OR category_id IN (SELECT id FROM categories WHERE owner = ?1)",
			"DELETE FROM words WHERE owner = ?1",
			"DELETE FROM categories WHERE owner = ?1",
			"DELETE FROM images WHERE owner = ?1 AND NOT EXISTS (SELECT 1 FROM words w WHERE w.image_id = images.id)",
			"DELETE FROM actions WHERE user_name = ?1",
			"DELETE FROM undo_log WHERE user_name = ?1",
			"DELETE FROM library_given WHERE user_name = ?1",
			"DELETE FROM user_settings WHERE user_name = ?1",
		} {
			if _, err = tx.exec(query, user); err != nil {
				return err
			}
		}
		_, err = tx.exec("UPDATE meta SET value = ? WHERE key = 'min_rev'", tx.rev)
		return err
	})
}
