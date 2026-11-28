package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fixtureIDs struct {
	private, shared, bobs Category
	privateWord, sharedWd Word
}

func isolationFixture(t *testing.T, s *Store) fixtureIDs {
	t.Helper()
	var f fixtureIDs
	f.private = mkCategory(t, s, alice, "Private", "el")
	f.shared = mkShared(t, s, alice, "Shared", "el")
	f.bobs = mkCategory(t, s, bob, "Bobs", "el")
	f.privateWord = mkWord(t, s, alice, f.private.ID, "κρυφό")
	f.sharedWd = mkWord(t, s, alice, f.shared.ID, "κοινό")
	return f
}

func TestBobCannotReachAlicesData(t *testing.T) {
	name := "Renamed"
	fields := WordFields{Term: "x", Translation: "y"}
	tests := []struct {
		name          string
		call          func(tx *Tx, f fixtureIDs) error
		privateErr    error
		sharedErr     error
		sharedAllowed bool
	}{
		{name: "read category", call: func(tx *Tx, f fixtureIDs) error { _, err := tx.ReadableCategory(bob, f.private.ID); return err },
			privateErr: ErrNotFound, sharedAllowed: true},
		{name: "update category", call: func(tx *Tx, f fixtureIDs) error {
			_, err := tx.UpdateCategory(bob, f.private.ID, CategoryPatch{Name: &name})
			return err
		}, privateErr: ErrNotFound, sharedErr: ErrNotOwner},
		{name: "delete category", call: func(tx *Tx, f fixtureIDs) error { _, err := tx.DeleteCategory(bob, f.private.ID); return err },
			privateErr: ErrNotFound, sharedErr: ErrNotOwner},
		{name: "clear category", call: func(tx *Tx, f fixtureIDs) error { _, err := tx.ClearCategory(bob, f.private.ID); return err },
			privateErr: ErrNotFound, sharedErr: ErrNotOwner},
		{name: "reset progress", call: func(tx *Tx, f fixtureIDs) error {
			_, err := tx.ResetCategoryProgress(bob, f.private.ID)
			return err
		}, privateErr: ErrNotFound, sharedAllowed: true},
		{name: "copy category", call: func(tx *Tx, f fixtureIDs) error { _, err := tx.CopyCategory(bob, f.private.ID); return err },
			privateErr: ErrNotFound, sharedAllowed: true},
		{name: "study add", call: func(tx *Tx, f fixtureIDs) error { return tx.StudyAdd(bob, f.private.ID, 1) },
			privateErr: ErrNotFound, sharedAllowed: true},
		{name: "create word", call: func(tx *Tx, f fixtureIDs) error {
			_, err := tx.CreateWord(bob, []int64{f.private.ID}, fields, false)
			return err
		},
			privateErr: ErrNotFound, sharedErr: ErrNotOwner},
		{name: "update word", call: func(tx *Tx, f fixtureIDs) error {
			_, err := tx.UpdateWord(bob, f.privateWord.ID, []int64{f.private.ID}, fields)
			return err
		}, privateErr: ErrNotFound, sharedErr: ErrNotOwner},
		{name: "delete word", call: func(tx *Tx, f fixtureIDs) error {
			_, err := tx.DeleteWord(bob, f.privateWord.ID, f.private.ID)
			return err
		},
			privateErr: ErrNotFound, sharedErr: ErrNotOwner},
		{name: "copy word", call: func(tx *Tx, f fixtureIDs) error { _, err := tx.CopyWord(bob, f.privateWord.ID, f.bobs.ID); return err },
			privateErr: ErrNotFound, sharedAllowed: true},
		{name: "read word", call: func(tx *Tx, f fixtureIDs) error { _, err := tx.ReadableWord(bob, f.privateWord.ID); return err },
			privateErr: ErrNotFound, sharedAllowed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)
			f := isolationFixture(t, s)
			onShared := f
			onShared.private, onShared.privateWord = f.shared, f.sharedWd

			// act
			privateErr := txErr(s, func(tx *Tx) error { return tt.call(tx, f) })
			sharedErr := txErr(s, func(tx *Tx) error { return tt.call(tx, onShared) })

			// assert
			require.ErrorIs(t, privateErr, tt.privateErr)
			if tt.sharedAllowed {
				require.NoError(t, sharedErr)
				return
			}
			require.ErrorIs(t, sharedErr, tt.sharedErr)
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
		_, err := tx.UpdateWord(bob, bobsWord.ID, []int64{f.shared.ID}, WordFields{Term: "a", Translation: "b"})
		return err
	})
	copyErr := txErr(s, func(tx *Tx) error { _, err := tx.CopyWord(bob, bobsWord.ID, f.shared.ID); return err })

	// assert
	require.ErrorIs(t, moveErr, ErrNotFound)
	require.ErrorIs(t, copyErr, ErrNotFound)
}

func TestImageAccess(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	f := isolationFixture(t, s)
	ctx := context.Background()
	loose := inTx(t, s, func(tx *Tx) (int64, error) { return tx.CreateImage(alice, "image/webp", []byte("loose")) })
	private := inTx(t, s, func(tx *Tx) (int64, error) { return tx.CreateImage(alice, "image/webp", []byte("private")) })
	shared := inTx(t, s, func(tx *Tx) (int64, error) { return tx.CreateImage(alice, "image/jpeg", []byte("shared")) })
	for _, link := range []struct {
		word  Word
		image int64
	}{{f.privateWord, private}, {f.sharedWd, shared}} {
		require.NoError(t, txErr(s, func(tx *Tx) error {
			_, err := tx.UpdateWord(alice, link.word.ID, link.word.Categories,
				WordFields{Term: link.word.Term, Translation: link.word.Translation, ImageID: &link.image})
			return err
		}))
	}

	// act
	_, aliceLoose := s.Image(ctx, alice, loose)
	_, bobLoose := s.Image(ctx, bob, loose)
	_, bobPrivate := s.Image(ctx, bob, private)
	bobShared, bobSharedErr := s.Image(ctx, bob, shared)

	// assert
	require.NoError(t, aliceLoose)
	require.ErrorIs(t, bobLoose, ErrNotFound)
	require.ErrorIs(t, bobPrivate, ErrNotFound)
	require.NoError(t, bobSharedErr)
	assert.Equal(t, Image{Mime: "image/jpeg", Data: []byte("shared")}, bobShared)
}

func TestNobodyReachesATemplate(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	base := mkBase(t, s, "Basics", "el")
	inTx(t, s, func(tx *Tx) (LibraryResult, error) {
		return tx.SyncLibrary("el/Basics.csv", base.Name, base.Lang, []WordFields{{Term: "νερό", Translation: "вода"}})
	})
	word := wordsIn(t, s, base.ID)[0]
	mine := mkCategory(t, s, alice, "Mine", "el")
	calls := []func(tx *Tx) error{
		func(tx *Tx) error { _, err := tx.ReadableCategory(alice, base.ID); return err },
		func(tx *Tx) error { _, err := tx.CopyCategory(alice, base.ID); return err },
		func(tx *Tx) error { return tx.StudyAdd(alice, base.ID, 1) },
		func(tx *Tx) error { _, err := tx.ReadableWord(alice, word); return err },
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
