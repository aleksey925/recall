package store

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/aleksey925/recall/internal/icons"
	"github.com/aleksey925/recall/internal/search"
)

type LibraryResult struct {
	Added   int
	Updated int
}

func (tx *Tx) libraryCategory(key, name, lang, translation string) (Category, error) {
	var icon *string
	if match := icons.Match(name); match != "" {
		icon = &match
	}
	c, err := scanCategory(tx.queryRow("SELECT "+categoryColumns+" FROM categories WHERE library_key = ?", key))
	switch {
	case errors.Is(err, sql.ErrNoRows):
		c, err = tx.insertCategory(nil, name, lang, icon, &key, nil)
		if err != nil {
			return Category{}, err
		}
		_, err = tx.exec("UPDATE categories SET translation_lang = ? WHERE id = ?", translation, c.ID)
		return c, err
	case err != nil:
		return Category{}, fmt.Errorf("read library category %s: %w", key, err)
	case c.Name != name || !equalPtr(c.Icon, icon):
		if _, err = tx.exec(`UPDATE categories SET name = ?, name_norm = ?, icon = ?, updated_at = ?, rev = ? WHERE id = ?`,
			name, search.Norm(name), icon, tx.now, tx.rev, c.ID); err != nil {
			return Category{}, err
		}
	}
	return c, nil
}

func (tx *Tx) SyncLibrary(key, name, lang, translation string, rows []WordFields) (LibraryResult, error) {
	var res LibraryResult
	c, err := tx.libraryCategory(key, name, lang, translation)
	if err != nil {
		return res, err
	}
	words, err := tx.words(`id IN (SELECT word_id FROM word_categories WHERE category_id = ?) ORDER BY id`, c.ID)
	if err != nil {
		return res, err
	}
	byNorm := map[string]Word{}
	for _, w := range words {
		if _, seen := byNorm[search.Norm(w.Term)]; !seen {
			byNorm[search.Norm(w.Term)] = w
		}
	}
	for _, row := range rows {
		key := search.Norm(row.Term)
		existing, found := byNorm[key]
		if !found {
			id, insertErr := tx.insertWord(nil, c.Lang, row)
			if insertErr != nil {
				return res, insertErr
			}
			if _, insertErr = tx.insertLink(id, c.ID); insertErr != nil {
				return res, insertErr
			}
			byNorm[key] = Word{ID: id, Term: row.Term, Transcription: row.Transcription, Translation: row.Translation,
				Examples: row.Examples}
			res.Added++
			continue
		}
		if row.Term == existing.Term && row.Transcription == existing.Transcription && row.Translation == existing.Translation &&
			slices.Equal(row.Examples, existing.Examples) {
			continue
		}
		if _, err = tx.exec(`UPDATE words SET term = ?, transcription = ?, translation = ?, examples = ?,
			updated_at = ?, rev = ? WHERE id = ?`, row.Term, row.Transcription, row.Translation,
			examplesJSON(row.Examples), tx.now, tx.rev, existing.ID); err != nil {
			return res, err
		}
		existing.Term, existing.Transcription, existing.Translation, existing.Examples = row.Term, row.Transcription, row.Translation,
			row.Examples
		byNorm[key] = existing
		res.Updated++
	}
	return res, nil
}

func equalPtr[T comparable](a, b *T) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

type SeedResult struct {
	Categories int
	Words      int
	Updated    int
}

const (
	givenCategory = "category"
	givenWord     = "word"
)

func (tx *Tx) SeedLibrary(user string) (SeedResult, error) {
	var res SeedResult
	templates, err := tx.int64s(`SELECT id FROM categories WHERE owner IS NULL
		AND (translation_lang = (SELECT native_lang FROM user_settings WHERE user_name = ?)
			OR id IN (SELECT template_id FROM library_given WHERE user_name = ? AND kind = ?))
		ORDER BY id`, user, user, givenCategory)
	if err != nil {
		return res, err
	}
	for _, templateID := range templates {
		if seedErr := tx.seedCategory(user, templateID, &res); seedErr != nil {
			return res, seedErr
		}
	}
	updated, err := tx.exec(`UPDATE words SET term = t.term, transcription = t.transcription, translation = t.translation,
		examples = t.examples, updated_at = ?, rev = ?
		FROM words t WHERE t.id = words.template_id AND words.owner = ? AND words.edited = 0 AND words.deleted_at IS NULL
		AND (words.term != t.term OR words.transcription != t.transcription OR words.translation != t.translation
			OR words.examples != t.examples)`,
		tx.now, tx.rev, user)
	if err != nil {
		return res, err
	}
	n, err := updated.RowsAffected()
	if err != nil {
		return res, fmt.Errorf("count followed words: %w", err)
	}
	res.Updated = int(n)
	return res, nil
}

func (tx *Tx) seedCategory(user string, templateID int64, res *SeedResult) error {
	copyID, err := tx.libraryCopy(user, templateID, res)
	if err != nil || copyID == 0 {
		return err
	}
	words, err := tx.int64s(`SELECT word_id FROM word_categories WHERE category_id = ?
		AND word_id NOT IN (SELECT template_id FROM library_given WHERE user_name = ? AND kind = ?) ORDER BY word_id`,
		templateID, user, givenWord)
	if err != nil {
		return err
	}
	for _, wordID := range words {
		var newID int64
		if err = tx.queryRow(`INSERT INTO words (owner, lang, term, term_norm, transcription, translation, examples,
			template_id, created_at, updated_at, rev) SELECT ?, lang, term, term_norm, transcription, translation, examples,
			id, ?, ?, ? FROM words WHERE id = ? RETURNING id`, user, tx.now, tx.now, tx.rev, wordID).Scan(&newID); err != nil {
			return fmt.Errorf("copy word %d: %w", wordID, err)
		}
		if _, err = tx.insertLink(newID, copyID); err != nil {
			return err
		}
		if giveErr := tx.give(user, givenWord, wordID); giveErr != nil {
			return giveErr
		}
		res.Words++
	}
	return nil
}

func (tx *Tx) libraryCopy(user string, templateID int64, res *SeedResult) (int64, error) {
	var given int
	if err := tx.queryRow("SELECT COUNT(*) FROM library_given WHERE user_name = ? AND kind = ? AND template_id = ?",
		user, givenCategory, templateID).Scan(&given); err != nil {
		return 0, fmt.Errorf("check the given category: %w", err)
	}
	if given > 0 {
		ids, err := tx.int64s(`SELECT c.id FROM categories c JOIN categories t ON t.id = c.template_id
			WHERE c.owner = ? AND c.template_id = ? AND c.deleted_at IS NULL AND c.lang = t.lang`, user, templateID)
		if err != nil || len(ids) == 0 {
			return 0, err
		}
		return ids[0], nil
	}
	template, err := tx.categoryRow(templateID)
	if err != nil {
		return 0, err
	}
	name, err := tx.freeName(user, template.Lang, template.Name)
	if err != nil {
		return 0, err
	}
	c, err := tx.insertCategory(&user, name, template.Lang, template.Icon, nil, &templateID)
	if err != nil {
		return 0, err
	}
	res.Categories++
	return c.ID, tx.give(user, givenCategory, templateID)
}

func (tx *Tx) give(user, kind string, templateID int64) error {
	_, err := tx.exec("INSERT OR IGNORE INTO library_given (user_name, kind, template_id) VALUES (?, ?, ?)", user, kind, templateID)
	return err
}
