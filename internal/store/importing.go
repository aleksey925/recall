package store

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/aleksey925/recall/internal/search"
)

const (
	RuleSkip   = "skip"
	RuleUpdate = "update"
	RuleMerge  = "merge"
	RuleAdd    = "add"
)

func ValidRule(rule string) bool {
	return slices.Contains([]string{RuleSkip, RuleUpdate, RuleMerge, RuleAdd}, rule)
}

type ImportRow struct {
	Line   int
	Fields WordFields
	Rule   string
}

type ImportTarget struct {
	CategoryID int64
	Name       string
	Lang       string
}

type ImportSummary struct {
	CategoryID int64 `json:"category_id"`
	Added      int   `json:"added"`
	Updated    int   `json:"updated"`
	Skipped    int   `json:"skipped"`
}

type importUndo struct {
	CategoryID  int64          `json:"category_id,omitempty"`
	NewCategory bool           `json:"new_category,omitempty"`
	StudyAdded  bool           `json:"study_added,omitempty"`
	Created     []int64        `json:"created,omitempty"`
	Previous    []previousWord `json:"previous,omitempty"`
}

type previousWord struct {
	ID            int64     `json:"id"`
	Transcription string    `json:"transcription"`
	Translation   string    `json:"translation"`
	Examples      []Example `json:"examples"`
}

func (s *Store) OwnWordsInLang(ctx context.Context, user, lang string) ([]Word, error) {
	rows, err := s.db.R.QueryContext(ctx, ownWordsQuery, user, lang)
	if err != nil {
		return nil, fmt.Errorf("read own words: %w", err)
	}
	var res []Word
	for rows.Next() {
		w, scanErr := scanWord(rows)
		if scanErr != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan word: %w", scanErr)
		}
		res = append(res, w)
	}
	return res, closeRows(rows)
}

func (s *Store) CategoryWords(ctx context.Context, user string, categoryID int64) (Category, []Word, error) {
	var c Category
	var words []Word
	err := s.Tx(ctx, func(tx *Tx) error {
		var err error
		if c, err = tx.ReadableCategory(user, categoryID); err != nil {
			return err
		}
		words, err = tx.words("category_id = ? AND deleted_at IS NULL ORDER BY created_at, id", categoryID)
		return err
	})
	return c, words, err
}

func (tx *Tx) words(where string, args ...any) ([]Word, error) {
	rows, err := tx.query("SELECT "+wordColumns+" FROM words WHERE "+where, args...)
	if err != nil {
		return nil, err
	}
	var res []Word
	for rows.Next() {
		w, scanErr := scanWord(rows)
		if scanErr != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan word: %w", scanErr)
		}
		res = append(res, w)
	}
	return res, closeRows(rows)
}

func (tx *Tx) ownDuplicates(user, lang, term string) ([]Word, error) {
	return tx.words(`term_norm = ? AND deleted_at IS NULL AND category_id IN
		(SELECT id FROM categories WHERE owner = ? AND lang = ? AND deleted_at IS NULL) ORDER BY id`, search.Norm(term), user, lang)
}

func (tx *Tx) Import(user string, target ImportTarget, rows []ImportRow, startLearning bool) (ImportSummary, string, error) {
	var undo importUndo
	var category Category
	var err error
	if target.CategoryID == 0 {
		if category, err = tx.NewCategory(user, target.Name, target.Lang, false); err != nil {
			return ImportSummary{}, "", err
		}
		undo.NewCategory = true
	} else if category, err = tx.OwnCategory(user, target.CategoryID); err != nil {
		return ImportSummary{}, "", err
	}
	undo.CategoryID = category.ID
	sum := ImportSummary{CategoryID: category.ID}
	for _, row := range rows {
		if err = tx.importRow(user, category, row, &undo, &sum); err != nil {
			return ImportSummary{}, "", fmt.Errorf("line %d: %w", row.Line, err)
		}
	}
	_, active, err := tx.StudyEntry(user, category.ID)
	if err != nil {
		return ImportSummary{}, "", err
	}
	if startLearning && !active {
		if addErr := tx.StudyAdd(user, category.ID, tx.now); addErr != nil {
			return ImportSummary{}, "", addErr
		}
		undo.StudyAdded = true
	}
	undoID, err := tx.SaveUndo(user, UndoImport, undo)
	return sum, undoID, err
}

func (tx *Tx) importRow(user string, category Category, row ImportRow, undo *importUndo, sum *ImportSummary) error {
	fields, err := CleanWord(row.Fields)
	if err != nil {
		return err
	}
	dups, err := tx.ownDuplicates(user, category.Lang, fields.Term)
	if err != nil {
		return err
	}
	if len(dups) > 0 && row.Rule != RuleAdd {
		return tx.importDuplicate(dups[0], fields, row.Rule, undo, sum)
	}
	id, err := tx.insertWord(category.ID, fields)
	if err != nil {
		return err
	}
	undo.Created = append(undo.Created, id)
	sum.Added++
	return nil
}

func (tx *Tx) importDuplicate(existing Word, fields WordFields, rule string, undo *importUndo, sum *ImportSummary) error {
	next := WordFields{Term: existing.Term, Transcription: existing.Transcription, Translation: existing.Translation,
		ImageID: existing.ImageID, Examples: existing.Examples}
	switch rule {
	case RuleUpdate:
		next.Transcription, next.Translation, next.Examples = fields.Transcription, fields.Translation, fields.Examples
	case RuleMerge:
		if next.Transcription == "" {
			next.Transcription = fields.Transcription
		}
		if next.Translation == "" {
			next.Translation = fields.Translation
		}
		for _, ex := range fields.Examples {
			if !slices.Contains(next.Examples, ex) && len(next.Examples) < maxExamples {
				next.Examples = append(next.Examples, ex)
			}
		}
	default:
		sum.Skipped++
		return nil
	}
	undo.Previous = append(undo.Previous, previousWord{
		ID: existing.ID, Transcription: existing.Transcription, Translation: existing.Translation, Examples: existing.Examples,
	})
	if _, err := tx.exec(`UPDATE words SET transcription = ?, translation = ?, trans_norm = ?, examples = ?, updated_at = ?, rev = ?
		WHERE id = ?`, next.Transcription, next.Translation, search.Norm(next.Translation), examplesJSON(next.Examples),
		tx.now, tx.rev, existing.ID); err != nil {
		return err
	}
	sum.Updated++
	return nil
}

func (tx *Tx) undoImport(user string, payload json.RawMessage) error {
	var undo importUndo
	if err := json.Unmarshal(payload, &undo); err != nil {
		return fmt.Errorf("decode import undo: %w", err)
	}
	for _, id := range undo.Created {
		if _, err := tx.removeWords("id = ?", id); err != nil {
			return err
		}
	}
	for _, prev := range slices.Backward(undo.Previous) {
		if _, err := tx.exec(`UPDATE words SET transcription = ?, translation = ?, trans_norm = ?, examples = ?, updated_at = ?,
			rev = ? WHERE id = ? AND deleted_at IS NULL`, prev.Transcription, prev.Translation, search.Norm(prev.Translation),
			examplesJSON(prev.Examples), tx.now, tx.rev, prev.ID); err != nil {
			return err
		}
	}
	if undo.StudyAdded {
		if err := tx.StudyRemove(user, undo.CategoryID); err != nil {
			return err
		}
	}
	if undo.NewCategory {
		if _, err := tx.DeleteCategory(user, undo.CategoryID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) CategoryNameTaken(ctx context.Context, user, name, lang string) (bool, error) {
	var n int
	err := s.db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM categories
		WHERE owner = ? AND lang = ? AND name_norm = ? AND deleted_at IS NULL`, user, lang, search.Norm(name)).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("check name: %w", err)
	}
	return n > 0, nil
}

func (s *Store) Category(ctx context.Context, user string, id int64) (Category, error) {
	var c Category
	err := s.Tx(ctx, func(tx *Tx) error {
		var err error
		c, err = tx.ReadableCategory(user, id)
		return err
	})
	return c, err
}

const ownWordsQuery = `SELECT w.id, w.category_id, w.term, w.transcription, w.translation, w.image_id, w.examples,
	w.created_at, w.updated_at, w.deleted_at, w.rev FROM words w
	JOIN categories c ON c.id = w.category_id
	WHERE c.owner = ? AND c.lang = ? AND c.deleted_at IS NULL AND w.deleted_at IS NULL ORDER BY w.id`
