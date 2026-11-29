package store

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aleksey925/recall/internal/srs"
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
			err := txErr(s, func(tx *Tx) error {
				_, createErr := tx.CreateWord(alice, []int64{c.ID}, tt.fields, false)
				return createErr
			})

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
	w := inTx(t, s, func(tx *Tx) (Word, error) { return tx.CreateWord(alice, []int64{c.ID}, fields, false) })

	// assert
	assert.Equal(t, Word{
		ID: w.ID, Owner: new(alice), Lang: "el", Categories: []int64{c.ID}, Term: "ο πατέρας", Transcription: "о патэрас", Translation: "отец",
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

func TestCreateWordStartedByHandIsLearning(t *testing.T) {
	// arrange
	s, clock := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")

	// act
	w := inTx(t, s, func(tx *Tx) (Word, error) {
		return tx.CreateWord(alice, []int64{c.ID}, WordFields{Term: "a", Translation: "b"}, true)
	})

	// assert
	cards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(alice, w.ID) })
	require.Len(t, cards, 1)
	want := Card{
		WordID: w.ID, Direction: srs.Forward, State: srs.StateQueued, Priority: clock.now.Unix(), Ease: srs.EaseStart,
		UpdatedAt: clock.now.Unix(), Rev: cards[0].Rev,
	}
	assert.Equal(t, []Card{want}, cards)
}

func TestCreateWordNotStartedHasNoCards(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")

	// act
	w := inTx(t, s, func(tx *Tx) (Word, error) {
		return tx.CreateWord(alice, []int64{c.ID}, WordFields{Term: "a", Translation: "b"}, false)
	})

	// assert
	cards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(alice, w.ID) })
	assert.Empty(t, cards)
}

func TestWordCategoriesChangeWithinOneLanguage(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	from := mkCategory(t, s, alice, "Verbs", "el")
	same := mkCategory(t, s, alice, "Other", "el")
	english := mkCategory(t, s, alice, "English", "en")
	w := mkWord(t, s, alice, from.ID, "μπορώ")
	putCard(t, s, alice, w.ID, srs.Forward)
	fields := WordFields{Term: w.Term, Translation: w.Translation}

	// act
	moved := inTx(t, s, func(tx *Tx) (Word, error) { return tx.UpdateWord(alice, w.ID, []int64{same.ID}, fields) })
	err := txErr(s, func(tx *Tx) error {
		_, updErr := tx.UpdateWord(alice, w.ID, []int64{english.ID}, fields)
		return updErr
	})

	// assert
	assert.Equal(t, []int64{same.ID}, moved.Categories)
	require.ErrorIs(t, err, ErrLangMismatch)
	cards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(alice, w.ID) })
	assert.Len(t, cards, 1)
}

func TestDeleteWordDropsItsCards(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, c.ID, "μπορώ")
	putCard(t, s, alice, w.ID, srs.Forward)
	putCard(t, s, alice, w.ID, srs.Reverse)

	// act
	removed := inTx(t, s, func(tx *Tx) (Removed, error) { return tx.DeleteWord(alice, w.ID, c.ID) })

	// assert
	assert.Equal(t, Removed{
		Links: []Link{{WordID: w.ID, CategoryID: c.ID}},
		Words: []int64{w.ID},
		Cards: []CardKey{{WordID: w.ID, Direction: srs.Forward}, {WordID: w.ID, Direction: srs.Reverse}},
	}, removed)
}

func TestCopyOwnWordPutsTheSameWordIntoTheCategory(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	animals := mkCategory(t, s, alice, "Animals", "el")
	pets := mkCategory(t, s, alice, "Pets", "el")
	w := mkWord(t, s, alice, animals.ID, "γάτα")
	putCard(t, s, alice, w.ID, srs.Forward)
	before := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(alice, w.ID) })

	// act
	copied := inTx(t, s, func(tx *Tx) (Word, error) { return tx.CopyWord(alice, w.ID, pets.ID) })

	// assert
	assert.Equal(t, w.ID, copied.ID)
	assert.Equal(t, []int64{animals.ID, pets.ID}, copied.Categories)
	assert.Equal(t, []int64{w.ID}, wordsIn(t, s, pets.ID))
	cards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(alice, w.ID) })
	assert.Equal(t, before, cards)
}

func TestDeleteWordFromOneCategory(t *testing.T) {
	tests := []struct {
		name     string
		linked   bool
		removed  func(w Word, animals Category) Removed
		readable bool
	}{
		{name: "it stays in the other one", linked: true, readable: true,
			removed: func(w Word, animals Category) Removed {
				return Removed{Links: []Link{{WordID: w.ID, CategoryID: animals.ID}}}
			}},
		{name: "the last one deletes it", linked: false, readable: false,
			removed: func(w Word, animals Category) Removed {
				return Removed{Links: []Link{{WordID: w.ID, CategoryID: animals.ID}}, Words: []int64{w.ID},
					Cards: []CardKey{{WordID: w.ID, Direction: srs.Forward}}}
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)
			animals := mkCategory(t, s, alice, "Animals", "el")
			pets := mkCategory(t, s, alice, "Pets", "el")
			w := mkWord(t, s, alice, animals.ID, "γάτα")
			putCard(t, s, alice, w.ID, srs.Forward)
			if tt.linked {
				inTx(t, s, func(tx *Tx) (Word, error) { return tx.CopyWord(alice, w.ID, pets.ID) })
			}

			// act
			removed := inTx(t, s, func(tx *Tx) (Removed, error) { return tx.DeleteWord(alice, w.ID, animals.ID) })

			// assert
			assert.Equal(t, tt.removed(w, animals), removed)
			_, err := readWord(t, s, w.ID)
			if tt.readable {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, ErrNotFound)
		})
	}
}

func TestDeleteWordFromACategoryItIsNotIn(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	animals := mkCategory(t, s, alice, "Animals", "el")
	pets := mkCategory(t, s, alice, "Pets", "el")
	w := mkWord(t, s, alice, animals.ID, "γάτα")

	// act
	err := txErr(s, func(tx *Tx) error { _, delErr := tx.DeleteWord(alice, w.ID, pets.ID); return delErr })

	// assert
	require.ErrorIs(t, err, ErrNotFound)
}

func TestUpdateWordCategories(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	animals := mkCategory(t, s, alice, "Animals", "el")
	pets := mkCategory(t, s, alice, "Pets", "el")
	home := mkCategory(t, s, alice, "Home", "el")
	w := mkWord(t, s, alice, animals.ID, "γάτα")
	fields := WordFields{Term: w.Term, Translation: w.Translation}

	// act
	both := inTx(t, s, func(tx *Tx) (Word, error) { return tx.UpdateWord(alice, w.ID, []int64{animals.ID, pets.ID}, fields) })
	moved := inTx(t, s, func(tx *Tx) (Word, error) { return tx.UpdateWord(alice, w.ID, []int64{home.ID}, fields) })
	err := txErr(s, func(tx *Tx) error { _, updErr := tx.UpdateWord(alice, w.ID, nil, fields); return updErr })

	// assert
	assert.Equal(t, []int64{animals.ID, pets.ID}, both.Categories)
	assert.Equal(t, []int64{home.ID}, moved.Categories)
	var invalidErr *ValidationError
	require.ErrorAs(t, err, &invalidErr)
}

func TestCreateWordInTwoCategories(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	animals := mkCategory(t, s, alice, "Animals", "el")
	pets := mkCategory(t, s, alice, "Pets", "el")

	// act
	w := inTx(t, s, func(tx *Tx) (Word, error) {
		return tx.CreateWord(alice, []int64{animals.ID, pets.ID}, WordFields{Term: "γάτα", Translation: "кошка"}, false)
	})

	// assert
	assert.Equal(t, []int64{animals.ID, pets.ID}, w.Categories)
	assert.Equal(t, []int64{w.ID}, wordsIn(t, s, pets.ID))
}

func TestWordExists(t *testing.T) {
	tests := []struct {
		name string
		user string
		gone bool
		want bool
	}{
		{name: "an own word", user: alice, want: true},
		{name: "a word of another user", user: bob, want: false},
		{name: "a deleted word", user: alice, gone: true, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)
			c := mkCategory(t, s, alice, "Verbs", "el")
			w := mkWord(t, s, alice, c.ID, "μπορώ")
			if tt.gone {
				inTx(t, s, func(tx *Tx) (Removed, error) { return tx.DeleteWord(alice, w.ID, c.ID) })
			}

			// act
			got := inTx(t, s, func(tx *Tx) (bool, error) { return tx.WordExists(tt.user, w.ID) })

			// assert
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSampleWordsPutTheLanguageAndTranscriptionsFirst(t *testing.T) {
	// arrange
	s, clock := newStore(t)
	greek := mkCategory(t, s, alice, "Numbers", "el")
	english := mkCategory(t, s, alice, "Numbers", "en")
	mk := func(user string, categoryID int64, term, transcription string) Word {
		clock.now = clock.now.Add(time.Hour)
		return inTx(t, s, func(tx *Tx) (Word, error) {
			return tx.CreateWord(user, []int64{categoryID}, WordFields{Term: term, Transcription: transcription, Translation: "x"}, false)
		})
	}
	one := mk(alice, greek.ID, "ένα", "")
	two := mk(alice, greek.ID, "δύο", "зио")
	edited := mk(alice, greek.ID, "τρία", "триа")
	en := mk(alice, english.ID, "one", "wʌn")
	mk(bob, mkCategory(t, s, bob, "Numbers", "el").ID, "τέσσερα", "тэсэра")

	// act
	words, err := s.SampleWords(context.Background(), alice, "el", edited.ID, 10)

	// assert
	require.NoError(t, err)
	terms := make([]string, 0, len(words))
	for _, w := range words {
		terms = append(terms, w.Term)
	}
	assert.Equal(t, []string{two.Term, one.Term, en.Term}, terms)
}
