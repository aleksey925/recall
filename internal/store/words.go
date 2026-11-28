package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/aleksey925/recall/internal/search"
)

const (
	maxTerm          = 200
	maxTranscription = 200
	maxTranslation   = 500
	maxExamples      = 10
	maxExampleText   = 500
)

type Example struct {
	Text        string `json:"text"`
	Translation string `json:"translation"`
}

type Word struct {
	ID            int64     `json:"id"`
	CategoryID    int64     `json:"category_id"`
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

const wordColumns = "id, category_id, term, transcription, translation, image_id, examples, created_at, updated_at, deleted_at, rev"

func scanWord(row scanner) (Word, error) {
	var w Word
	var imageID, deletedAt sql.NullInt64
	var examples string
	if err := row.Scan(&w.ID, &w.CategoryID, &w.Term, &w.Transcription, &w.Translation, &imageID, &examples,
		&w.CreatedAt, &w.UpdatedAt, &deletedAt, &w.Rev); err != nil {
		return Word{}, err
	}
	w.ImageID = nullInt(imageID)
	w.DeletedAt = nullInt(deletedAt)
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
	return w, nil
}

func (tx *Tx) ReadableWord(user string, id int64) (Word, Category, error) {
	w, err := tx.wordRow(id)
	if err != nil {
		return Word{}, Category{}, err
	}
	if w.DeletedAt != nil {
		return Word{}, Category{}, ErrNotFound
	}
	c, err := tx.ReadableCategory(user, w.CategoryID)
	if err != nil {
		return Word{}, Category{}, err
	}
	return w, c, nil
}

func (tx *Tx) OwnWord(user string, id int64) (Word, Category, error) {
	w, c, err := tx.ReadableWord(user, id)
	if err != nil {
		return Word{}, Category{}, err
	}
	if !c.OwnedBy(user) {
		return Word{}, Category{}, ErrNotOwner
	}
	return w, c, nil
}

func CleanWord(f WordFields) (WordFields, error) {
	f.Term = strings.TrimSpace(f.Term)
	f.Transcription = strings.TrimSpace(f.Transcription)
	f.Translation = strings.TrimSpace(f.Translation)
	switch {
	case f.Term == "":
		return f, invalid("term", "is required")
	case utf8.RuneCountInString(f.Term) > maxTerm:
		return f, invalid("term", "is longer than 200 characters")
	case f.Translation == "":
		return f, invalid("translation", "is required")
	case utf8.RuneCountInString(f.Translation) > maxTranslation:
		return f, invalid("translation", "is longer than 500 characters")
	case utf8.RuneCountInString(f.Transcription) > maxTranscription:
		return f, invalid("transcription", "is longer than 200 characters")
	}
	examples := make([]Example, 0, len(f.Examples))
	for _, ex := range f.Examples {
		ex.Text = strings.TrimSpace(ex.Text)
		ex.Translation = strings.TrimSpace(ex.Translation)
		if ex.Text == "" {
			continue
		}
		if utf8.RuneCountInString(ex.Text) > maxExampleText || utf8.RuneCountInString(ex.Translation) > maxExampleText {
			return f, invalid("examples", "an example is longer than 500 characters")
		}
		examples = append(examples, ex)
	}
	if len(examples) > maxExamples {
		return f, invalid("examples", "more than 10 examples")
	}
	f.Examples = examples
	return f, nil
}

func (tx *Tx) checkImage(user string, imageID *int64) error {
	if imageID == nil {
		return nil
	}
	var owner string
	err := tx.queryRow("SELECT owner FROM images WHERE id = ?", *imageID).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return invalid("image_id", "no such image")
	}
	if err != nil {
		return fmt.Errorf("read image: %w", err)
	}
	if owner == user {
		return nil
	}
	var n int
	if err = tx.queryRow(`SELECT COUNT(*) FROM words w JOIN categories c ON c.id = w.category_id
		WHERE w.image_id = ? AND w.deleted_at IS NULL AND c.deleted_at IS NULL
		AND (c.owner IS NULL OR c.shared = 1 OR c.owner = ?)`, *imageID, user).Scan(&n); err != nil {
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

func (tx *Tx) insertWord(categoryID int64, f WordFields) (int64, error) {
	var id int64
	err := tx.queryRow(`INSERT INTO words (category_id, term, term_norm, transcription, translation, trans_norm,
		image_id, examples, created_at, updated_at, rev) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		categoryID, f.Term, search.Norm(f.Term), f.Transcription, f.Translation, search.Norm(f.Translation),
		f.ImageID, examplesJSON(f.Examples), tx.now, tx.now, tx.rev).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert word: %w", err)
	}
	return id, nil
}

func (tx *Tx) CreateWord(user string, categoryID int64, f WordFields, paused bool) (Word, error) {
	if _, err := tx.OwnCategory(user, categoryID); err != nil {
		return Word{}, err
	}
	f, err := CleanWord(f)
	if err != nil {
		return Word{}, err
	}
	if imgErr := tx.checkImage(user, f.ImageID); imgErr != nil {
		return Word{}, imgErr
	}
	id, err := tx.insertWord(categoryID, f)
	if err != nil {
		return Word{}, err
	}
	if paused {
		if err := tx.PutCard(user, Card{WordID: id, Direction: Forward, State: StatePaused}); err != nil {
			return Word{}, err
		}
	}
	return tx.wordRow(id)
}

func (tx *Tx) UpdateWord(user string, id, categoryID int64, f WordFields) (Word, error) {
	_, from, err := tx.OwnWord(user, id)
	if err != nil {
		return Word{}, err
	}
	if categoryID != from.ID {
		to, toErr := tx.OwnCategory(user, categoryID)
		if errors.Is(toErr, ErrNotOwner) {
			return Word{}, ErrNotFound
		}
		if toErr != nil {
			return Word{}, toErr
		}
		if to.Lang != from.Lang {
			return Word{}, ErrLangMismatch
		}
	}
	if f, err = CleanWord(f); err != nil {
		return Word{}, err
	}
	if imgErr := tx.checkImage(user, f.ImageID); imgErr != nil {
		return Word{}, imgErr
	}
	if _, err = tx.exec(`UPDATE words SET category_id = ?, term = ?, term_norm = ?, transcription = ?, translation = ?,
		trans_norm = ?, image_id = ?, examples = ?, updated_at = ?, rev = ? WHERE id = ?`,
		categoryID, f.Term, search.Norm(f.Term), f.Transcription, f.Translation, search.Norm(f.Translation),
		f.ImageID, examplesJSON(f.Examples), tx.now, tx.rev, id); err != nil {
		return Word{}, err
	}
	return tx.wordRow(id)
}

func (tx *Tx) DeleteWord(user string, id int64) (Removed, error) {
	if _, _, err := tx.OwnWord(user, id); err != nil {
		return Removed{}, err
	}
	return tx.removeWords("id = ?", id)
}

func (tx *Tx) CopyWord(user string, id, categoryID int64) (Word, error) {
	_, from, err := tx.ReadableWord(user, id)
	if err != nil {
		return Word{}, err
	}
	to, err := tx.OwnCategory(user, categoryID)
	if errors.Is(err, ErrNotOwner) {
		return Word{}, ErrNotFound
	}
	if err != nil {
		return Word{}, err
	}
	if to.Lang != from.Lang {
		return Word{}, ErrLangMismatch
	}
	newID, err := tx.copyWordRow(id, categoryID)
	if err != nil {
		return Word{}, err
	}
	if err := tx.moveCards(user, id, newID); err != nil {
		return Word{}, err
	}
	return tx.wordRow(newID)
}

func (tx *Tx) copyWordRow(id, categoryID int64) (int64, error) {
	w, err := tx.wordRow(id)
	if err != nil {
		return 0, err
	}
	return tx.insertWord(categoryID, WordFields{
		Term: w.Term, Transcription: w.Transcription, Translation: w.Translation, ImageID: w.ImageID, Examples: w.Examples,
	})
}
