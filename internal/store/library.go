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
		merged := mergeFields(existing, row)
		if merged.Transcription == existing.Transcription && merged.Translation == existing.Translation &&
			slices.Equal(merged.Examples, existing.Examples) {
			continue
		}
		if _, err = tx.exec(`UPDATE words SET transcription = ?, translation = ?, trans_norm = ?, examples = ?, updated_at = ?,
			rev = ? WHERE id = ?`, merged.Transcription, merged.Translation, search.Norm(merged.Translation),
			examplesJSON(merged.Examples), tx.now, tx.rev, existing.ID); err != nil {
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

func equalPtr(a, b *string) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}
