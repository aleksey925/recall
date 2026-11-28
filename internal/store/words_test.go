package store

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateWordValidates(t *testing.T) {
	tests := []struct {
		name   string
		fields WordFields
		field  string
	}{
		{name: "empty term", fields: WordFields{Term: " ", Translation: "x"}, field: "term"},
		{name: "long term", fields: WordFields{Term: strings.Repeat("a", 201), Translation: "x"}, field: "term"},
		{name: "empty translation", fields: WordFields{Term: "a"}, field: "translation"},
		{name: "long translation", fields: WordFields{Term: "a", Translation: strings.Repeat("b", 501)}, field: "translation"},
		{name: "long transcription", fields: WordFields{Term: "a", Translation: "b", Transcription: strings.Repeat("c", 201)},
			field: "transcription"},
		{name: "too many examples", fields: WordFields{Term: "a", Translation: "b", Examples: make11()}, field: "examples"},
		{name: "foreign image", fields: WordFields{Term: "a", Translation: "b", ImageID: new(int64(999))}, field: "image_id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)
			c := mkCategory(t, s, alice, "Verbs", "el")

			// act
			err := txErr(s, func(tx *Tx) error { _, createErr := tx.CreateWord(alice, c.ID, tt.fields, false); return createErr })

			// assert
			var verr *ValidationError
			require.ErrorAs(t, err, &verr)
			assert.Equal(t, tt.field, verr.Field)
		})
	}
}

func make11() []Example {
	res := make([]Example, 11)
	for i := range res {
		res[i] = Example{Text: "text"}
	}
	return res
}

//go:fix inline

func TestCreateWordTrimsAndDropsEmptyExamples(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	fields := WordFields{
		Term: " ο πατέρας ", Translation: " отец ", Transcription: " о патэрас ",
		Examples: []Example{{Text: " Ο #πατέρας# μου. ", Translation: " Мой отец. "}, {Text: " ", Translation: "lost"}},
	}

	// act
	w := inTx(t, s, func(tx *Tx) (Word, error) { return tx.CreateWord(alice, c.ID, fields, false) })

	// assert
	assert.Equal(t, Word{
		ID: w.ID, CategoryID: c.ID, Term: "ο πατέρας", Transcription: "о патэрас", Translation: "отец",
		Examples:  []Example{{Text: "Ο #πατέρας# μου.", Translation: "Мой отец."}},
		CreatedAt: testNow.Unix(), UpdatedAt: testNow.Unix(), Rev: w.Rev,
	}, w)
	norm := inTx(t, s, func(tx *Tx) (string, error) {
		var v string
		err := tx.queryRow("SELECT term_norm FROM words WHERE id = ?", w.ID).Scan(&v)
		return v, err
	})
	assert.Equal(t, "πατερασ", norm)
}

func TestCreatePausedWordGetsAPausedCard(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")

	// act
	w := inTx(t, s, func(tx *Tx) (Word, error) {
		return tx.CreateWord(alice, c.ID, WordFields{Term: "a", Translation: "b"}, true)
	})

	// assert
	cards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(alice, w.ID) })
	require.Len(t, cards, 1)
	assert.Equal(t, StatePaused, cards[0].State)
	assert.Equal(t, Forward, cards[0].Direction)
}

func TestMoveWordKeepsProgressWithinOneLanguage(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	from := mkCategory(t, s, alice, "Verbs", "el")
	same := mkCategory(t, s, alice, "Other", "el")
	english := mkCategory(t, s, alice, "English", "en")
	w := mkWord(t, s, alice, from.ID, "μπορώ")
	putCard(t, s, alice, w.ID, Forward)
	fields := WordFields{Term: w.Term, Translation: w.Translation}

	// act
	moved := inTx(t, s, func(tx *Tx) (Word, error) { return tx.UpdateWord(alice, w.ID, same.ID, fields) })
	err := txErr(s, func(tx *Tx) error { _, updErr := tx.UpdateWord(alice, w.ID, english.ID, fields); return updErr })

	// assert
	assert.Equal(t, same.ID, moved.CategoryID)
	require.ErrorIs(t, err, ErrLangMismatch)
	cards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(alice, w.ID) })
	assert.Len(t, cards, 1)
}

func TestDeleteWordDropsEveryonesCards(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkShared(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, c.ID, "μπορώ")
	putCard(t, s, bob, w.ID, Forward)
	putCard(t, s, bob, w.ID, Reverse)

	// act
	removed := inTx(t, s, func(tx *Tx) (Removed, error) { return tx.DeleteWord(alice, w.ID) })

	// assert
	assert.Equal(t, Removed{
		Words: []int64{w.ID},
		Cards: []CardKey{{User: bob, WordID: w.ID, Direction: Forward}, {User: bob, WordID: w.ID, Direction: Reverse}},
	}, removed)
}

func TestCopyWordMovesProgress(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	base := mkBase(t, s, "Basics", "el")
	w := inTx(t, s, func(tx *Tx) (Word, error) {
		id, err := tx.insertWord(base.ID, WordFields{Term: "νερό", Translation: "вода"})
		if err != nil {
			return Word{}, err
		}
		return tx.wordRow(id)
	})
	putCard(t, s, bob, w.ID, Forward)
	mine := mkCategory(t, s, bob, "Mine", "el")
	english := mkCategory(t, s, bob, "English", "en")

	// act
	copied := inTx(t, s, func(tx *Tx) (Word, error) { return tx.CopyWord(bob, w.ID, mine.ID) })
	err := txErr(s, func(tx *Tx) error { _, copyErr := tx.CopyWord(bob, w.ID, english.ID); return copyErr })

	// assert
	assert.Equal(t, mine.ID, copied.CategoryID)
	assert.Equal(t, w.Term, copied.Term)
	require.ErrorIs(t, err, ErrLangMismatch)
	cards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(bob, copied.ID) })
	assert.Len(t, cards, 1)
}
