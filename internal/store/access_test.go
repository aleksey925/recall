package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fixtureIDs struct {
	private, bobs Category
	privateWord   Word
}

func isolationFixture(t *testing.T, s *Store) fixtureIDs {
	t.Helper()
	var f fixtureIDs
	f.private = mkCategory(t, s, alice, "Private", "el")
	f.bobs = mkCategory(t, s, bob, "Bobs", "el")
	f.privateWord = mkWord(t, s, alice, f.private.ID, "κρυφό")
	return f
}

func TestBobCannotReachAlicesData(t *testing.T) {
	name := "Renamed"
	fields := WordFields{Term: "x", Translation: "y"}
	tests := []struct {
		name string
		call func(tx *Tx, f fixtureIDs) error
	}{
		{name: "read category", call: func(tx *Tx, f fixtureIDs) error { _, err := tx.OwnCategory(bob, f.private.ID); return err }},
		{name: "update category", call: func(tx *Tx, f fixtureIDs) error {
			_, err := tx.UpdateCategory(bob, f.private.ID, CategoryPatch{Name: &name})
			return err
		}},
		{name: "delete category", call: func(tx *Tx, f fixtureIDs) error { _, err := tx.DeleteCategory(bob, f.private.ID); return err }},
		{name: "clear category", call: func(tx *Tx, f fixtureIDs) error { _, err := tx.ClearCategory(bob, f.private.ID); return err }},
		{name: "reset progress", call: func(tx *Tx, f fixtureIDs) error {
			_, err := tx.ResetCategoryProgress(bob, f.private.ID)
			return err
		}},
		{name: "copy category", call: func(tx *Tx, f fixtureIDs) error { _, err := tx.CopyCategory(bob, f.private.ID); return err }},
		{name: "study add", call: func(tx *Tx, f fixtureIDs) error { return tx.StudyAdd(bob, f.private.ID, 1) }},
		{name: "create word", call: func(tx *Tx, f fixtureIDs) error {
			_, err := tx.CreateWord(bob, []int64{f.private.ID}, fields, false)
			return err
		}},
		{name: "update word", call: func(tx *Tx, f fixtureIDs) error {
			_, err := tx.UpdateWord(bob, f.privateWord.ID, []int64{f.bobs.ID}, fields)
			return err
		}},
		{name: "delete word", call: func(tx *Tx, f fixtureIDs) error {
			_, err := tx.DeleteWord(bob, f.privateWord.ID, f.private.ID)
			return err
		}},
		{name: "copy word", call: func(tx *Tx, f fixtureIDs) error { _, err := tx.CopyWord(bob, f.privateWord.ID, f.bobs.ID); return err }},
		{name: "read word", call: func(tx *Tx, f fixtureIDs) error { _, err := tx.OwnWord(bob, f.privateWord.ID); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)
			f := isolationFixture(t, s)

			// act
			err := txErr(s, func(tx *Tx) error { return tt.call(tx, f) })

			// assert
			require.ErrorIs(t, err, ErrNotFound)
		})
	}
}

func TestBobCannotMoveOrCopyIntoAlicesCategory(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	f := isolationFixture(t, s)
	bobsWord := mkWord(t, s, bob, f.bobs.ID, "δικό")

	// act
	moveErr := txErr(s, func(tx *Tx) error {
		_, err := tx.UpdateWord(bob, bobsWord.ID, []int64{f.private.ID}, WordFields{Term: "a", Translation: "b"})
		return err
	})
	copyErr := txErr(s, func(tx *Tx) error { _, err := tx.CopyWord(bob, bobsWord.ID, f.private.ID); return err })

	// assert
	require.ErrorIs(t, moveErr, ErrNotFound)
	require.ErrorIs(t, copyErr, ErrNotFound)
}

func TestImageAccess(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	f := isolationFixture(t, s)
	ctx := context.Background()
	image := inTx(t, s, func(tx *Tx) (int64, error) { return tx.CreateImage(alice, "image/webp", []byte("private")) })
	require.NoError(t, txErr(s, func(tx *Tx) error {
		_, err := tx.UpdateWord(alice, f.privateWord.ID, f.privateWord.Categories,
			WordFields{Term: f.privateWord.Term, Translation: f.privateWord.Translation, ImageID: &image})
		return err
	}))

	// act
	alices, aliceErr := s.Image(ctx, alice, image)
	_, bobErr := s.Image(ctx, bob, image)
	useErr := txErr(s, func(tx *Tx) error {
		_, err := tx.CreateWord(bob, []int64{f.bobs.ID}, WordFields{Term: "a", Translation: "b", ImageID: &image}, false)
		return err
	})

	// assert
	require.NoError(t, aliceErr)
	assert.Equal(t, Image{Mime: "image/webp", Data: []byte("private")}, alices)
	require.ErrorIs(t, bobErr, ErrNotFound)
	var invalidErr *ValidationError
	require.ErrorAs(t, useErr, &invalidErr)
}

func TestNobodyReachesATemplate(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	base := mkBase(t, s, "Basics", "el")
	inTx(t, s, func(tx *Tx) (LibraryResult, error) {
		return tx.SyncLibrary("el/ru/Basics.csv", base.Name, base.Lang, "ru", []WordFields{{Term: "νερό", Translation: "вода"}})
	})
	word := wordsIn(t, s, base.ID)[0]
	mine := mkCategory(t, s, alice, "Mine", "el")
	calls := []func(tx *Tx) error{
		func(tx *Tx) error { _, err := tx.OwnCategory(alice, base.ID); return err },
		func(tx *Tx) error { _, err := tx.CopyCategory(alice, base.ID); return err },
		func(tx *Tx) error { return tx.StudyAdd(alice, base.ID, 1) },
		func(tx *Tx) error { _, err := tx.OwnWord(alice, word); return err },
		func(tx *Tx) error { _, err := tx.CopyWord(alice, word, mine.ID); return err },
	}

	// act
	errs := make([]error, 0, len(calls))
	for _, fn := range calls {
		errs = append(errs, txErr(s, fn))
	}

	// assert
	for _, got := range errs {
		require.ErrorIs(t, got, ErrNotFound)
	}
}
