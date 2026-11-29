package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/aleksey925/recall/internal/search"
	"github.com/aleksey925/recall/internal/srs"
)

const (
	MaxTerm          = 200
	MaxTranscription = 200
	MaxTranslation   = 500
	MaxExamples      = 10
	MaxExampleText   = 500
)

type Example struct {
	Text        string `json:"text"`
	Translation string `json:"translation"`
}

type Word struct {
	ID            int64     `json:"id"`
	Owner         *string   `json:"-"`
	Lang          string    `json:"lang"`
	Categories    []int64   `json:"categories"`
	Term          string    `json:"term"`
	Transcription string    `json:"transcription"`
	Translation   string    `json:"translation"`
	ImageID       *int64    `json:"image_id"`
	Examples      []Example `json:"examples"`
	CreatedAt     int64     `json:"created_at"`
	UpdatedAt     int64     `json:"updated_at"`
	Rev           int64     `json:"rev"`
	DeletedAt     *int64    `json:"-"`
}

type WordFields struct {
	Term          string
	Transcription string
	Translation   string
	ImageID       *int64
	Examples      []Example
}

const wordColumns = "id, owner, lang, term, transcription, translation, image_id, examples, created_at, updated_at, deleted_at, rev"

func scanWord(row scanner) (Word, error) {
	var w Word
	var owner sql.NullString
	var imageID, deletedAt sql.NullInt64
	var examples string
	if err := row.Scan(&w.ID, &owner, &w.Lang, &w.Term, &w.Transcription, &w.Translation, &imageID, &examples,
		&w.CreatedAt, &w.UpdatedAt, &deletedAt, &w.Rev); err != nil {
		return Word{}, err
	}
	w.Owner = nullString(owner)
	w.ImageID = nullInt(imageID)
	w.DeletedAt = nullInt(deletedAt)
	w.Categories = []int64{}
	if err := json.Unmarshal([]byte(examples), &w.Examples); err != nil {
		return Word{}, fmt.Errorf("examples of word %d: %w", w.ID, err)
	}
	if w.Examples == nil {
		w.Examples = []Example{}
	}
	return w, nil
}

func (tx *Tx) wordRow(id int64) (Word, error) {
	w, err := scanWord(tx.queryRow("SELECT "+wordColumns+" FROM words WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return Word{}, ErrNotFound
	}
	if err != nil {
		return Word{}, fmt.Errorf("read word %d: %w", id, err)
	}
	if w.Categories, err = tx.linkedCategories(id); err != nil {
		return Word{}, err
	}
	return w, nil
}

func (tx *Tx) OwnWord(user string, id int64) (Word, error) {
	w, err := tx.wordRow(id)
	if err != nil {
		return Word{}, err
	}
	if w.DeletedAt != nil || w.Owner == nil || *w.Owner != user {
		return Word{}, ErrNotFound
	}
	return w, nil
}

func (tx *Tx) WordExists(user string, id int64) (bool, error) {
	var ok bool
	err := tx.queryRow("SELECT EXISTS (SELECT 1 FROM words WHERE id = ? AND owner = ? AND deleted_at IS NULL)", id, user).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("check word: %w", err)
	}
	return ok, nil
}

func CleanWord(f WordFields) (WordFields, error) {
	f.Term = strings.TrimSpace(f.Term)
	f.Transcription = strings.TrimSpace(f.Transcription)
	f.Translation = strings.TrimSpace(f.Translation)
	switch {
	case f.Term == "":
		return f, invalid("term", "is required")
	case utf8.RuneCountInString(f.Term) > MaxTerm:
		return f, invalid("term", "is longer than 200 characters")
	case f.Translation == "":
		return f, invalid("translation", "is required")
	case utf8.RuneCountInString(f.Translation) > MaxTranslation:
		return f, invalid("translation", "is longer than 500 characters")
	case utf8.RuneCountInString(f.Transcription) > MaxTranscription:
		return f, invalid("transcription", "is longer than 200 characters")
	}
	examples := make([]Example, 0, len(f.Examples))
	for _, ex := range f.Examples {
		ex.Text = strings.TrimSpace(ex.Text)
		ex.Translation = strings.TrimSpace(ex.Translation)
		if ex.Text == "" {
			continue
		}
		if utf8.RuneCountInString(ex.Text) > MaxExampleText || utf8.RuneCountInString(ex.Translation) > MaxExampleText {
			return f, invalid("examples", "an example is longer than 500 characters")
		}
		examples = append(examples, ex)
	}
	if len(examples) > MaxExamples {
		return f, invalid("examples", "more than 10 examples")
	}
	f.Examples = examples
	return f, nil
}

func (tx *Tx) checkImage(user string, imageID *int64) error {
	if imageID == nil {
		return nil
	}
	var n int
	if err := tx.queryRow("SELECT COUNT(*) FROM images WHERE id = ? AND owner = ?", *imageID, user).Scan(&n); err != nil {
		return fmt.Errorf("check image: %w", err)
	}
	if n == 0 {
		return invalid("image_id", "no such image")
	}
	return nil
}

func examplesJSON(examples []Example) string {
	if examples == nil {
		examples = []Example{}
	}
	data, _ := json.Marshal(examples)
	return string(data)
}

func (tx *Tx) insertWord(owner *string, lang string, f WordFields) (int64, error) {
	var id int64
	err := tx.queryRow(`INSERT INTO words (owner, lang, term, term_norm, transcription, translation,
		image_id, examples, created_at, updated_at, rev) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		owner, lang, f.Term, search.Norm(f.Term), f.Transcription, f.Translation,
		f.ImageID, examplesJSON(f.Examples), tx.now, tx.now, tx.rev).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert word: %w", err)
	}
	return id, nil
}

func (tx *Tx) targetCategories(user string, ids []int64) (string, error) {
	if len(ids) == 0 {
		return "", invalid("category_ids", "is required")
	}
	var lang string
	for _, id := range ids {
		c, err := tx.OwnCategory(user, id)
		if err != nil {
			return "", err
		}
		if lang != "" && c.Lang != lang {
			return "", ErrLangMismatch
		}
		lang = c.Lang
	}
	return lang, nil
}

func (tx *Tx) CreateWord(user string, categoryIDs []int64, f WordFields, start bool) (Word, error) {
	lang, err := tx.targetCategories(user, categoryIDs)
	if err != nil {
		return Word{}, err
	}
	if f, err = CleanWord(f); err != nil {
		return Word{}, err
	}
	if imgErr := tx.checkImage(user, f.ImageID); imgErr != nil {
		return Word{}, imgErr
	}
	id, err := tx.insertWord(&user, lang, f)
	if err != nil {
		return Word{}, err
	}
	for _, target := range categoryIDs {
		if _, err = tx.insertLink(id, target); err != nil {
			return Word{}, err
		}
	}
	if start {
		if err := tx.PutCard(user, Card{WordID: id, Direction: srs.Forward, State: srs.StateQueued, Priority: tx.now,
			Ease: srs.EaseStart}); err != nil {
			return Word{}, err
		}
	}
	return tx.wordRow(id)
}

func (tx *Tx) UpdateWord(user string, id int64, categoryIDs []int64, f WordFields) (Word, error) {
	w, err := tx.OwnWord(user, id)
	if err != nil {
		return Word{}, err
	}
	lang, err := tx.targetCategories(user, categoryIDs)
	if err != nil {
		return Word{}, err
	}
	if lang != w.Lang {
		return Word{}, ErrLangMismatch
	}
	if f, err = CleanWord(f); err != nil {
		return Word{}, err
	}
	if imgErr := tx.checkImage(user, f.ImageID); imgErr != nil {
		return Word{}, imgErr
	}
	changed := f.Term != w.Term || f.Transcription != w.Transcription || f.Translation != w.Translation ||
		!equalPtr(f.ImageID, w.ImageID) || !slices.Equal(f.Examples, w.Examples)
	if _, err = tx.exec(`UPDATE words SET term = ?, term_norm = ?, transcription = ?, translation = ?,
		image_id = ?, examples = ?, edited = edited OR ?, updated_at = ?, rev = ? WHERE id = ?`,
		f.Term, search.Norm(f.Term), f.Transcription, f.Translation,
		f.ImageID, examplesJSON(f.Examples), changed, tx.now, tx.rev, id); err != nil {
		return Word{}, err
	}
	if moveErr := tx.moveLinks(id, w.Categories, categoryIDs); moveErr != nil {
		return Word{}, moveErr
	}
	return tx.wordRow(id)
}

func (tx *Tx) moveLinks(wordID int64, from, to []int64) error {
	for _, categoryID := range to {
		if _, err := tx.linkAndTouch(wordID, categoryID); err != nil {
			return err
		}
	}
	for _, categoryID := range from {
		if slices.Contains(to, categoryID) {
			continue
		}
		if _, err := tx.removeLinks("word_id = ? AND category_id = ?", wordID, categoryID); err != nil {
			return err
		}
	}
	return nil
}

func (tx *Tx) DeleteWord(user string, id, categoryID int64) (Removed, error) {
	w, err := tx.OwnWord(user, id)
	if err != nil {
		return Removed{}, err
	}
	if !slices.Contains(w.Categories, categoryID) {
		return Removed{}, ErrNotFound
	}
	return tx.removeLinks("word_id = ? AND category_id = ?", id, categoryID)
}

func (tx *Tx) CopyWord(user string, id, categoryID int64) (Word, error) {
	w, err := tx.OwnWord(user, id)
	if err != nil {
		return Word{}, err
	}
	to, err := tx.OwnCategory(user, categoryID)
	if err != nil {
		return Word{}, err
	}
	if to.Lang != w.Lang {
		return Word{}, ErrLangMismatch
	}
	if _, err = tx.linkAndTouch(id, categoryID); err != nil {
		return Word{}, err
	}
	return tx.wordRow(id)
}

func (s *Store) SampleWords(ctx context.Context, user, lang string, except int64, limit int) ([]Word, error) {
	var res []Word
	err := s.view(ctx, func(tx *Tx) error {
		var err error
		res, err = tx.words("owner = ? AND id != ? AND deleted_at IS NULL "+
			"ORDER BY lang = ? DESC, transcription != '' DESC, updated_at DESC, id DESC LIMIT ?", user, except, lang, limit)
		return err
	})
	return res, err
}
