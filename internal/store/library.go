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

func (tx *Tx) libraryCategory(key, name, lang string) (Category, error) {
	var icon *string
	if match := icons.Match(name); match != "" {
		icon = &match
	}
	c, err := scanCategory(tx.queryRow("SELECT "+categoryColumns+" FROM categories WHERE library_key = ?", key))
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return tx.insertCategory(nil, name, lang, icon, &key)
	case err != nil:
		return Category{}, fmt.Errorf("read library category %s: %w", key, err)
	case c.Name != name || c.Lang != lang || !equalPtr(c.Icon, icon) || c.DeletedAt != nil:
		if _, err = tx.exec(`UPDATE categories SET name = ?, name_norm = ?, lang = ?, icon = ?, deleted_at = NULL,
			updated_at = ?, rev = ? WHERE id = ?`, name, search.Norm(name), lang, icon, tx.now, tx.rev, c.ID); err != nil {
			return Category{}, err
		}
	}
	return c, nil
}

func (tx *Tx) SyncLibrary(key, name, lang string, rows []WordFields) (LibraryResult, error) {
	var res LibraryResult
	c, err := tx.libraryCategory(key, name, lang)
	if err != nil {
		return res, err
	}
	words, err := tx.words(`id IN (SELECT word_id FROM word_categories WHERE category_id = ? AND deleted_at IS NULL)
		AND deleted_at IS NULL ORDER BY id`, c.ID)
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
			if _, insertErr = tx.link(id, c.ID); insertErr != nil {
				return res, insertErr
			}
			byNorm[key] = Word{ID: id, Term: row.Term, Transcription: row.Transcription, Translation: row.Translation,
				Examples: row.Examples}
			res.Added++
			continue
		}
		if row.Transcription == existing.Transcription && row.Translation == existing.Translation &&
			slices.Equal(row.Examples, existing.Examples) {
			continue
		}
		if _, err = tx.exec(`UPDATE words SET transcription = ?, translation = ?, trans_norm = ?, examples = ?, updated_at = ?,
			rev = ? WHERE id = ?`, row.Transcription, row.Translation, search.Norm(row.Translation),
			examplesJSON(row.Examples), tx.now, tx.rev, existing.ID); err != nil {
			return res, err
		}
		res.Updated++
	}
	return res, nil
}

func mergeFields(existing Word, row WordFields) WordFields {
	next := WordFields{Term: existing.Term, Transcription: existing.Transcription, Translation: existing.Translation,
		Examples: slices.Clone(existing.Examples)}
	if next.Transcription == "" {
		next.Transcription = row.Transcription
	}
	if next.Translation == "" {
		next.Translation = row.Translation
	}
	for _, ex := range row.Examples {
		if !slices.Contains(next.Examples, ex) && len(next.Examples) < maxExamples {
			next.Examples = append(next.Examples, ex)
		}
	}
	return next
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
	templates, err := tx.int64s("SELECT id FROM categories WHERE owner IS NULL AND library_key IS NOT NULL AND deleted_at IS NULL ORDER BY id")
	if err != nil {
		return res, err
	}
	for _, templateID := range templates {
		if seedErr := tx.seedCategory(user, templateID, &res); seedErr != nil {
			return res, seedErr
		}
	}
	updated, err := tx.exec(`UPDATE words SET transcription = t.transcription, translation = t.translation,
		trans_norm = t.trans_norm, examples = t.examples, updated_at = ?, rev = ?
		FROM words t WHERE t.id = words.template_id AND words.owner = ? AND words.edited = 0 AND words.deleted_at IS NULL
		AND (words.transcription != t.transcription OR words.translation != t.translation OR words.examples != t.examples)`,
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
	words, err := tx.int64s(`SELECT l.word_id FROM word_categories l JOIN words w ON w.id = l.word_id
		WHERE l.category_id = ? AND l.deleted_at IS NULL AND w.deleted_at IS NULL
		AND NOT EXISTS (SELECT 1 FROM library_given g WHERE g.user_name = ? AND g.kind = ? AND g.template_id = l.word_id)
		ORDER BY l.word_id`, templateID, user, givenWord)
	if err != nil {
		return err
	}
	for _, wordID := range words {
		w, readErr := tx.wordRow(wordID)
		if readErr != nil {
			return readErr
		}
		newID, copyErr := tx.copyWordRow(user, w, copyID)
		if copyErr != nil {
			return copyErr
		}
		if _, err = tx.exec("UPDATE words SET template_id = ? WHERE id = ?", wordID, newID); err != nil {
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
		ids, err := tx.int64s("SELECT id FROM categories WHERE owner = ? AND template_id = ? AND deleted_at IS NULL", user, templateID)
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
	c, err := tx.insertCategory(&user, name, template.Lang, template.Icon, nil)
	if err != nil {
		return 0, err
	}
	if _, err = tx.exec("UPDATE categories SET template_id = ? WHERE id = ?", templateID, c.ID); err != nil {
		return 0, err
	}
	res.Categories++
	return c.ID, tx.give(user, givenCategory, templateID)
}

func (tx *Tx) give(user, kind string, templateID int64) error {
	_, err := tx.exec("INSERT OR IGNORE INTO library_given (user_name, kind, template_id) VALUES (?, ?, ?)", user, kind, templateID)
	return err
}
