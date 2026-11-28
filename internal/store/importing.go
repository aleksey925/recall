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
	RuleUse    = "use"
)

func ValidRule(rule string) bool {
	return slices.Contains([]string{RuleSkip, RuleUse, RuleUpdate, RuleMerge, RuleAdd}, rule)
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
	Icon       string
}

type ImportSummary struct {
	CategoryID int64 `json:"category_id"`
	Added      int   `json:"added"`
	Used       int   `json:"used"`
	Updated    int   `json:"updated"`
	Skipped    int   `json:"skipped"`
}

type importUndo struct {
	CategoryID  int64          `json:"category_id,omitempty"`
	NewCategory bool           `json:"new_category,omitempty"`
	StudyAdded  bool           `json:"study_added,omitempty"`
	Created     []int64        `json:"created,omitempty"`
	Linked      []int64        `json:"linked,omitempty"`
	Previous    []previousWord `json:"previous,omitempty"`
}

type previousWord struct {
	ID            int64     `json:"id"`
	Transcription string    `json:"transcription"`
	Translation   string    `json:"translation"`
	Examples      []Example `json:"examples"`
}

func (s *Store) OwnWordsInLang(ctx context.Context, user, lang string) ([]Word, error) {
	var words []Word
	err := s.Tx(ctx, func(tx *Tx) error {
		var err error
		words, err = tx.words("owner = ? AND lang = ? AND deleted_at IS NULL ORDER BY id", user, lang)
		return err
	})
	return words, err
}

func (s *Store) CategoryWords(ctx context.Context, user string, categoryID int64) (Category, []Word, error) {
	var c Category
	var words []Word
	err := s.Tx(ctx, func(tx *Tx) error {
		var err error
		if c, err = tx.ReadableCategory(user, categoryID); err != nil {
			return err
		}
		words, err = tx.words(`id IN (SELECT word_id FROM word_categories WHERE category_id = ? AND deleted_at IS NULL)
			AND deleted_at IS NULL ORDER BY created_at, id`, categoryID)
		return err
	})
	return c, words, err
}

func (tx *Tx) words(where string, args ...any) ([]Word, error) {
	res, err := tx.scanWords(where, args...)
	if err != nil {
		return nil, err
	}
	links, err := tx.liveLinks("word_id IN (SELECT id FROM words WHERE "+where+")", "added_at, category_id", args...)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]int, len(res))
	for i, w := range res {
		byID[w.ID] = i
	}
	for _, l := range links {
		res[byID[l.WordID]].Categories = append(res[byID[l.WordID]].Categories, l.CategoryID)
	}
	return res, nil
}

func (tx *Tx) scanWords(where string, args ...any) ([]Word, error) {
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
	return tx.words("owner = ? AND lang = ? AND term_norm = ? AND deleted_at IS NULL ORDER BY id", user, lang, search.Norm(term))
}

func closestDuplicate(dups []Word, fields WordFields) Word {
	for _, w := range dups {
		if search.Norm(w.Translation) == search.Norm(fields.Translation) {
			return w
		}
	}
	return dups[0]
}

func (tx *Tx) Import(user string, target ImportTarget, rows []ImportRow, startLearning bool) (ImportSummary, string, error) {
	var undo importUndo
	var category Category
	var err error
	if target.CategoryID == 0 {
		if category, err = tx.NewCategory(user, target.Name, target.Lang, target.Icon, false); err != nil {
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
		return tx.importDuplicate(closestDuplicate(dups, fields), category, fields, row.Rule, undo, sum)
	}
	id, err := tx.insertWord(&user, category.Lang, fields)
	if err != nil {
		return err
	}
	if _, err = tx.link(id, category.ID); err != nil {
		return err
	}
	undo.Created = append(undo.Created, id)
	sum.Added++
	return nil
}

func (tx *Tx) importDuplicate(existing Word, category Category, fields WordFields, rule string, undo *importUndo,
	sum *ImportSummary) error {
	next := WordFields{Term: existing.Term, Transcription: existing.Transcription, Translation: existing.Translation,
		ImageID: existing.ImageID, Examples: existing.Examples}
	switch rule {
	case RuleUse:
		sum.Used++
	case RuleUpdate:
		next.Transcription, next.Translation, next.Examples = fields.Transcription, fields.Translation, fields.Examples
		sum.Updated++
	case RuleMerge:
		next = mergeFields(existing, fields)
		next.ImageID = existing.ImageID
		sum.Updated++
	default:
		sum.Skipped++
		return nil
	}
	linked, err := tx.link(existing.ID, category.ID)
	if err != nil {
		return err
	}
	if linked {
		undo.Linked = append(undo.Linked, existing.ID)
	}
	if rule == RuleUse {
		return nil
	}
	undo.Previous = append(undo.Previous, previousWord{
		ID: existing.ID, Transcription: existing.Transcription, Translation: existing.Translation, Examples: existing.Examples,
	})
	changed := next.Transcription != existing.Transcription || next.Translation != existing.Translation ||
		!slices.Equal(next.Examples, existing.Examples)
	_, err = tx.exec(`UPDATE words SET transcription = ?, translation = ?, trans_norm = ?, examples = ?, edited = edited OR ?,
		updated_at = ?, rev = ? WHERE id = ?`, next.Transcription, next.Translation, search.Norm(next.Translation),
		examplesJSON(next.Examples), changed, tx.now, tx.rev, existing.ID)
	return err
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

func (tx *Tx) undoImport(user string, payload json.RawMessage) error {
	var undo importUndo
	if err := json.Unmarshal(payload, &undo); err != nil {
		return fmt.Errorf("decode import undo: %w", err)
	}
	for _, id := range slices.Concat(undo.Created, undo.Linked) {
		if _, err := tx.removeLinks("word_id = ? AND category_id = ?", id, undo.CategoryID); err != nil {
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
