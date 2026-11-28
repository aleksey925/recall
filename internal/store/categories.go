package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/language"

	"github.com/aleksey925/recall/internal/icons"
	"github.com/aleksey925/recall/internal/search"
)

const maxCategoryName = 100

type Category struct {
	ID         int64   `json:"id"`
	Owner      *string `json:"owner"`
	Name       string  `json:"name"`
	Lang       string  `json:"lang"`
	Icon       *string `json:"icon"`
	Shared     bool    `json:"shared"`
	LibraryKey *string `json:"library_key,omitempty"`
	CopiedFrom *int64  `json:"copied_from"`
	CreatedAt  int64   `json:"created_at"`
	UpdatedAt  int64   `json:"updated_at"`
	Learners   *int    `json:"learners,omitempty"`
	Rev        int64   `json:"rev"`
	DeletedAt  *int64  `json:"-"`
}

func (c Category) OwnedBy(user string) bool { return c.Owner != nil && *c.Owner == user }

func (c Category) ReadableBy(user string) bool {
	return c.DeletedAt == nil && (c.Owner == nil || c.Shared || *c.Owner == user)
}

const categoryColumns = "id, owner, name, lang, icon, shared, library_key, copied_from, created_at, updated_at, deleted_at, rev"

type scanner interface{ Scan(dest ...any) error }

func scanCategory(row scanner) (Category, error) {
	var c Category
	var owner, icon, libraryKey sql.NullString
	var copiedFrom, deletedAt sql.NullInt64
	if err := row.Scan(&c.ID, &owner, &c.Name, &c.Lang, &icon, &c.Shared, &libraryKey, &copiedFrom,
		&c.CreatedAt, &c.UpdatedAt, &deletedAt, &c.Rev); err != nil {
		return Category{}, err
	}
	c.Owner = nullString(owner)
	c.Icon = nullString(icon)
	c.LibraryKey = nullString(libraryKey)
	c.CopiedFrom = nullInt(copiedFrom)
	c.DeletedAt = nullInt(deletedAt)
	return c, nil
}

func nullString(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	return &v.String
}

func nullInt(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	return &v.Int64
}

func (tx *Tx) categoryRow(id int64) (Category, error) {
	c, err := scanCategory(tx.queryRow("SELECT "+categoryColumns+" FROM categories WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	if err != nil {
		return Category{}, fmt.Errorf("read category %d: %w", id, err)
	}
	return c, nil
}

func (tx *Tx) ReadableCategory(user string, id int64) (Category, error) {
	c, err := tx.categoryRow(id)
	if err != nil {
		return Category{}, err
	}
	if !c.ReadableBy(user) {
		return Category{}, ErrNotFound
	}
	return c, nil
}

func (tx *Tx) OwnCategory(user string, id int64) (Category, error) {
	c, err := tx.ReadableCategory(user, id)
	if err != nil {
		return Category{}, err
	}
	if !c.OwnedBy(user) {
		return Category{}, ErrNotOwner
	}
	return c, nil
}

func CleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", invalid("name", "is required")
	}
	if utf8.RuneCountInString(name) > maxCategoryName {
		return "", invalid("name", "is longer than 100 characters")
	}
	return name, nil
}

func CleanLang(lang string) (string, error) {
	tag, err := language.Parse(strings.TrimSpace(lang))
	if err != nil || tag == language.Und {
		return "", invalid("lang", "is not a BCP-47 language code")
	}
	return tag.String(), nil
}

func CleanIcon(icon string) (*string, error) {
	if icon == "" {
		return nil, nil
	}
	if !icons.Known(icon) {
		return nil, invalid("icon", "is not a known icon")
	}
	return &icon, nil
}

func (tx *Tx) nameTaken(user, lang, name string, except int64) (bool, error) {
	var n int
	err := tx.queryRow(`SELECT COUNT(*) FROM categories
		WHERE owner = ? AND lang = ? AND name_norm = ? AND deleted_at IS NULL AND id != ?`,
		user, lang, search.Norm(name), except).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("check name: %w", err)
	}
	return n > 0, nil
}

func (tx *Tx) freeName(user, lang, name string) (string, error) {
	candidate := name
	for i := 2; ; i++ {
		taken, err := tx.nameTaken(user, lang, candidate, 0)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
		suffix := " (" + strconv.Itoa(i) + ")"
		base := []rune(name)
		if len(base)+utf8.RuneCountInString(suffix) > maxCategoryName {
			base = base[:maxCategoryName-utf8.RuneCountInString(suffix)]
		}
		candidate = string(base) + suffix
	}
}

func (tx *Tx) insertCategory(owner *string, name, lang string, icon *string, copiedFrom *int64, libraryKey *string) (Category, error) {
	var id int64
	err := tx.queryRow(`INSERT INTO categories (owner, name, name_norm, lang, icon, library_key, copied_from, created_at, updated_at, rev)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		owner, name, search.Norm(name), lang, icon, libraryKey, copiedFrom, tx.now, tx.now, tx.rev).Scan(&id)
	if err != nil {
		return Category{}, fmt.Errorf("insert category: %w", err)
	}
	return tx.categoryRow(id)
}

func (tx *Tx) CreateCategory(user, name, lang, icon string) (Category, error) {
	return tx.NewCategory(user, name, lang, icon, true)
}

func (tx *Tx) NewCategory(user, name, lang, icon string, study bool) (Category, error) {
	name, err := CleanName(name)
	if err != nil {
		return Category{}, err
	}
	if lang, err = CleanLang(lang); err != nil {
		return Category{}, err
	}
	cleanIcon, err := CleanIcon(icon)
	if err != nil {
		return Category{}, err
	}
	taken, err := tx.nameTaken(user, lang, name, 0)
	if err != nil {
		return Category{}, err
	}
	if taken {
		return Category{}, ErrNameTaken
	}
	c, err := tx.insertCategory(&user, name, lang, cleanIcon, nil, nil)
	if err != nil {
		return Category{}, err
	}
	if !study {
		return c, nil
	}
	if err := tx.StudyAdd(user, c.ID, tx.now); err != nil {
		return Category{}, err
	}
	return c, nil
}

type CategoryPatch struct {
	Name   *string
	Lang   *string
	Icon   *string
	Shared *bool
}

func (tx *Tx) patchedFields(c Category, patch CategoryPatch) (name, lang string, icon *string, err error) {
	name, lang, icon = c.Name, c.Lang, c.Icon
	if patch.Name != nil {
		if name, err = CleanName(*patch.Name); err != nil {
			return "", "", nil, err
		}
	}
	if patch.Lang != nil {
		if lang, err = tx.changeLang(c, *patch.Lang); err != nil {
			return "", "", nil, err
		}
	}
	if patch.Icon != nil {
		if icon, err = CleanIcon(*patch.Icon); err != nil {
			return "", "", nil, err
		}
	}
	return name, lang, icon, nil
}

func (tx *Tx) UpdateCategory(user string, id int64, patch CategoryPatch) (Category, error) {
	c, err := tx.OwnCategory(user, id)
	if err != nil {
		return Category{}, err
	}
	name, lang, icon, err := tx.patchedFields(c, patch)
	if err != nil {
		return Category{}, err
	}
	shared := c.Shared
	if patch.Shared != nil {
		shared = *patch.Shared
	}
	if c.Shared && !shared {
		if copyErr := tx.giveCopies(user, c); copyErr != nil {
			return Category{}, copyErr
		}
	}
	if name != c.Name || lang != c.Lang {
		taken, takenErr := tx.nameTaken(user, lang, name, id)
		if takenErr != nil {
			return Category{}, takenErr
		}
		if taken {
			return Category{}, ErrNameTaken
		}
	}
	if _, err = tx.exec(`UPDATE categories SET name = ?, name_norm = ?, lang = ?, icon = ?, shared = ?, updated_at = ?, rev = ?
		WHERE id = ?`, name, search.Norm(name), lang, icon, shared, tx.now, tx.rev, id); err != nil {
		return Category{}, err
	}
	return tx.categoryRow(id)
}

func (tx *Tx) liveWordCount(categoryID int64) (int, error) {
	var n int
	if err := tx.queryRow("SELECT COUNT(*) FROM words WHERE category_id = ? AND deleted_at IS NULL",
		categoryID).Scan(&n); err != nil {
		return 0, fmt.Errorf("count words: %w", err)
	}
	return n, nil
}

type CardKey struct {
	User      string `json:"user"`
	WordID    int64  `json:"word_id"`
	Direction string `json:"direction"`
}

type StudyMember struct {
	User    string `json:"user"`
	AddedAt int64  `json:"added_at"`
}

type Removed struct {
	CategoryID int64         `json:"category_id,omitempty"`
	Words      []int64       `json:"words,omitempty"`
	Cards      []CardKey     `json:"cards,omitempty"`
	Study      []StudyMember `json:"study,omitempty"`
}

func (tx *Tx) DeleteCategory(user string, id int64) (Removed, error) {
	c, err := tx.OwnCategory(user, id)
	if err != nil {
		return Removed{}, err
	}
	if c.Shared {
		if copyErr := tx.giveCopies(user, c); copyErr != nil {
			return Removed{}, copyErr
		}
	}
	res, err := tx.removeWords("category_id = ?", id)
	if err != nil {
		return Removed{}, err
	}
	res.CategoryID = id
	if res.Study, err = tx.dropStudyRows(id); err != nil {
		return Removed{}, err
	}
	if _, err = tx.exec("UPDATE categories SET deleted_at = ?, updated_at = ?, rev = ? WHERE id = ?",
		tx.now, tx.now, tx.rev, id); err != nil {
		return Removed{}, err
	}
	return res, nil
}

func (tx *Tx) ClearCategory(user string, id int64) (Removed, error) {
	if _, err := tx.OwnCategory(user, id); err != nil {
		return Removed{}, err
	}
	return tx.removeWords("category_id = ?", id)
}

func (tx *Tx) removeWords(where string, args ...any) (Removed, error) {
	ids, err := tx.int64s("SELECT id FROM words WHERE deleted_at IS NULL AND "+where, args...)
	if err != nil {
		return Removed{}, err
	}
	res := Removed{Words: ids}
	for _, wordID := range ids {
		keys, keysErr := tx.dropCards("word_id = ?", wordID)
		if keysErr != nil {
			return Removed{}, keysErr
		}
		res.Cards = append(res.Cards, keys...)
		if _, err = tx.exec("UPDATE words SET deleted_at = ?, updated_at = ?, rev = ? WHERE id = ?",
			tx.now, tx.now, tx.rev, wordID); err != nil {
			return Removed{}, err
		}
	}
	return res, nil
}

func (tx *Tx) dropCards(where string, args ...any) ([]CardKey, error) {
	rows, err := tx.query("SELECT user_name, word_id, direction FROM cards WHERE deleted_at IS NULL AND "+where, args...)
	if err != nil {
		return nil, err
	}
	var keys []CardKey
	for rows.Next() {
		var k CardKey
		if err = rows.Scan(&k.User, &k.WordID, &k.Direction); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan card key: %w", err)
		}
		keys = append(keys, k)
	}
	if closeErr := closeRows(rows); closeErr != nil {
		return nil, closeErr
	}
	for _, k := range keys {
		if _, err = tx.exec(`UPDATE cards SET deleted_at = ?, updated_at = ?, rev = ?
			WHERE user_name = ? AND word_id = ? AND direction = ?`, tx.now, tx.now, tx.rev, k.User, k.WordID, k.Direction); err != nil {
			return nil, err
		}
	}
	return keys, nil
}

func (tx *Tx) dropStudyRows(categoryID int64) ([]StudyMember, error) {
	rows, err := tx.query("SELECT user_name, added_at FROM study_set WHERE category_id = ? AND removed = 0", categoryID)
	if err != nil {
		return nil, err
	}
	var res []StudyMember
	for rows.Next() {
		var r StudyMember
		if err = rows.Scan(&r.User, &r.AddedAt); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan study row: %w", err)
		}
		res = append(res, r)
	}
	if closeErr := closeRows(rows); closeErr != nil {
		return nil, closeErr
	}
	if _, err = tx.exec("UPDATE study_set SET removed = 1, rev = ? WHERE category_id = ? AND removed = 0",
		tx.rev, categoryID); err != nil {
		return nil, err
	}
	return res, nil
}

func (tx *Tx) ResetCategoryProgress(user string, id int64) (Removed, error) {
	if _, err := tx.ReadableCategory(user, id); err != nil {
		return Removed{}, err
	}
	keys, err := tx.dropCards("user_name = ? AND word_id IN (SELECT id FROM words WHERE category_id = ? AND deleted_at IS NULL)",
		user, id)
	if err != nil {
		return Removed{}, err
	}
	return Removed{Cards: keys}, nil
}

func (tx *Tx) Learners(user string, id int64) (int, error) {
	if _, err := tx.OwnCategory(user, id); err != nil {
		return 0, err
	}
	return countLearners(tx.queryRow, user, id)
}

func countLearners(queryRow func(string, ...any) *sql.Row, owner string, id int64) (int, error) {
	var n int
	err := queryRow(`SELECT COUNT(*) FROM (
		SELECT user_name FROM study_set WHERE category_id = ?1 AND removed = 0 AND user_name != ?2
		UNION
		SELECT c.user_name FROM cards c JOIN words w ON w.id = c.word_id
		WHERE w.category_id = ?1 AND w.deleted_at IS NULL AND c.deleted_at IS NULL AND c.user_name != ?2)`,
		id, owner).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count learners: %w", err)
	}
	return n, nil
}

func (tx *Tx) CopyCategory(user string, id int64) (Category, error) {
	src, err := tx.ReadableCategory(user, id)
	if err != nil {
		return Category{}, err
	}
	return tx.copyCategoryFor(user, src)
}

func (tx *Tx) copyCategoryFor(user string, src Category) (Category, error) {
	name, err := tx.freeName(user, src.Lang, src.Name)
	if err != nil {
		return Category{}, err
	}
	dst, err := tx.insertCategory(&user, name, src.Lang, src.Icon, &src.ID, nil)
	if err != nil {
		return Category{}, err
	}
	words, err := tx.int64s("SELECT id FROM words WHERE category_id = ? AND deleted_at IS NULL ORDER BY id", src.ID)
	if err != nil {
		return Category{}, err
	}
	for _, wordID := range words {
		newID, copyErr := tx.copyWordRow(wordID, dst.ID)
		if copyErr != nil {
			return Category{}, copyErr
		}
		if moveErr := tx.moveCards(user, wordID, newID); moveErr != nil {
			return Category{}, moveErr
		}
	}
	var addedAt int64
	err = tx.queryRow("SELECT added_at FROM study_set WHERE user_name = ? AND category_id = ? AND removed = 0",
		user, src.ID).Scan(&addedAt)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return Category{}, fmt.Errorf("read study row: %w", err)
	default:
		if err := tx.StudyRemove(user, src.ID); err != nil {
			return Category{}, err
		}
		if err := tx.StudyAdd(user, dst.ID, addedAt); err != nil {
			return Category{}, err
		}
	}
	return dst, nil
}

func (tx *Tx) int64s(query string, args ...any) ([]int64, error) {
	rows, err := tx.query(query, args...)
	if err != nil {
		return nil, err
	}
	var res []int64
	for rows.Next() {
		var v int64
		if err = rows.Scan(&v); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan: %w", err)
		}
		res = append(res, v)
	}
	return res, closeRows(rows)
}

func closeRows(rows *sql.Rows) error {
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("rows: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close rows: %w", err)
	}
	return nil
}

func (tx *Tx) changeLang(c Category, to string) (string, error) {
	lang, err := CleanLang(to)
	if err != nil || lang == c.Lang {
		return lang, err
	}
	words, err := tx.liveWordCount(c.ID)
	if err != nil {
		return "", err
	}
	if words > 0 {
		return "", ErrLangLocked
	}
	return lang, nil
}

func (tx *Tx) learnerNames(owner string, id int64) ([]string, error) {
	rows, err := tx.query(`SELECT user_name FROM study_set WHERE category_id = ?1 AND removed = 0 AND user_name != ?2
		UNION
		SELECT c.user_name FROM cards c JOIN words w ON w.id = c.word_id
		WHERE w.category_id = ?1 AND w.deleted_at IS NULL AND c.deleted_at IS NULL AND c.user_name != ?2
		ORDER BY 1`, id, owner)
	if err != nil {
		return nil, err
	}
	var res []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan learner: %w", err)
		}
		res = append(res, name)
	}
	return res, closeRows(rows)
}

func (tx *Tx) giveCopies(owner string, src Category) error {
	learners, err := tx.learnerNames(owner, src.ID)
	if err != nil {
		return err
	}
	for _, learner := range learners {
		if _, err = tx.copyCategoryFor(learner, src); err != nil {
			return fmt.Errorf("copy for %s: %w", learner, err)
		}
	}
	return nil
}
