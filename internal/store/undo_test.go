package store

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/aleksey925/recall/internal/srs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUndoIsTakenOnce(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	id := inTx(t, s, func(tx *Tx) (string, error) { return tx.SaveUndo(alice, UndoDeleteWord, Removed{Words: []int64{7}}) })

	// act
	kind, payload := inTx2(t, s, func(tx *Tx) (string, json.RawMessage, error) { return tx.TakeUndo(alice, id) })
	err := txErr(s, func(tx *Tx) error { _, _, takeErr := tx.TakeUndo(alice, id); return takeErr })

	// assert
	assert.Equal(t, UndoDeleteWord, kind)
	assert.JSONEq(t, `{"words":[7]}`, string(payload))
	require.ErrorIs(t, err, ErrNotFound)
}

func TestUndoOfAnotherUserOrExpiredIsNotFound(t *testing.T) {
	// arrange
	s, clock := newStore(t)
	foreign := inTx(t, s, func(tx *Tx) (string, error) { return tx.SaveUndo(alice, UndoDeleteWord, Removed{}) })
	expired := inTx(t, s, func(tx *Tx) (string, error) { return tx.SaveUndo(bob, UndoDeleteWord, Removed{}) })
	clock.now = clock.now.Add(UndoTTL + time.Second)

	// act
	foreignErr := txErr(s, func(tx *Tx) error { _, _, err := tx.TakeUndo(bob, foreign); return err })
	expiredErr := txErr(s, func(tx *Tx) error { _, _, err := tx.TakeUndo(bob, expired); return err })

	// assert
	require.ErrorIs(t, foreignErr, ErrNotFound)
	require.ErrorIs(t, expiredErr, ErrNotFound)
}

func TestActionResultIsRemembered(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	require.NoError(t, txErr(s, func(tx *Tx) error {
		return tx.SaveAction(alice, Action{ID: "a1", Result: ResultApplied})
	}))

	// act
	result, found := inTx2(t, s, func(tx *Tx) (string, bool, error) { return tx.ActionResult(alice, "a1") })
	_, missing := inTx2(t, s, func(tx *Tx) (string, bool, error) { return tx.ActionResult(alice, "a2") })

	// assert
	assert.True(t, found)
	assert.Equal(t, ResultApplied, result)
	assert.False(t, missing)
}

func undoOf(t *testing.T, s *Store, user, kind string, op func(tx *Tx) (Removed, error)) string {
	t.Helper()
	return inTx(t, s, func(tx *Tx) (string, error) {
		removed, err := op(tx)
		if err != nil {
			return "", err
		}
		return tx.SaveUndo(user, kind, removed)
	})
}

func TestUndoDeleteWordBringsBackItsCards(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, c.ID, "μπορώ")
	putCard(t, s, alice, w.ID, srs.Forward)
	id := undoOf(t, s, alice, UndoDeleteWord, func(tx *Tx) (Removed, error) { return tx.DeleteWord(alice, w.ID, c.ID) })

	// act
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.Undo(alice, id) }))

	// assert
	back := inTx(t, s, func(tx *Tx) (Word, error) { return tx.OwnWord(alice, w.ID) })
	assert.Equal(t, w.Term, back.Term)
	cards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(alice, w.ID) })
	assert.Len(t, cards, 1)
}

func TestUndoDeleteCategory(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, c.ID, "μπορώ")
	id := undoOf(t, s, alice, UndoDeleteCategory, func(tx *Tx) (Removed, error) { return tx.DeleteCategory(alice, c.ID) })
	mkCategory(t, s, alice, "verbs", "el")

	// act
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.Undo(alice, id) }))

	// assert
	back := inTx(t, s, func(tx *Tx) (Category, error) { return tx.OwnCategory(alice, c.ID) })
	assert.Equal(t, "Verbs (2)", back.Name)
	_, err := readWord(t, s, w.ID)
	require.NoError(t, err)
	_, active := inTx2(t, s, func(tx *Tx) (StudyEntry, bool, error) { return tx.StudyEntry(alice, c.ID) })
	assert.True(t, active)
}

func readWord(t *testing.T, s *Store, wordID int64) (Word, error) {
	t.Helper()
	var w Word
	var res error
	require.NoError(t, txErr(s, func(tx *Tx) error {
		w, res = tx.OwnWord(alice, wordID)
		return nil
	}))
	return w, res
}

func TestUndoClearAndReset(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, c.ID, "μπορώ")
	putCard(t, s, alice, w.ID, srs.Forward)
	reset := undoOf(t, s, alice, UndoResetCategory, func(tx *Tx) (Removed, error) { return tx.ResetCategoryProgress(alice, c.ID) })
	cleared := undoOf(t, s, alice, UndoClearCategory, func(tx *Tx) (Removed, error) { return tx.ClearCategory(alice, c.ID) })

	// act
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.Undo(alice, cleared) }))
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.Undo(alice, reset) }))

	// assert
	_, err := readWord(t, s, w.ID)
	require.NoError(t, err)
	cards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(alice, w.ID) })
	assert.Len(t, cards, 1)
}

func TestUndoByAnotherUser(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	id := undoOf(t, s, alice, UndoDeleteCategory, func(tx *Tx) (Removed, error) { return tx.DeleteCategory(alice, c.ID) })

	// act
	err := txErr(s, func(tx *Tx) error { return tx.Undo(bob, id) })

	// assert
	require.ErrorIs(t, err, ErrNotFound)
}

func TestUndoRemoveFromCategory(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	animals := mkCategory(t, s, alice, "Animals", "el")
	pets := mkCategory(t, s, alice, "Pets", "el")
	w := mkWord(t, s, alice, animals.ID, "γάτα")
	inTx(t, s, func(tx *Tx) (Word, error) { return tx.CopyWord(alice, w.ID, pets.ID) })
	id := undoOf(t, s, alice, UndoDeleteWord, func(tx *Tx) (Removed, error) { return tx.DeleteWord(alice, w.ID, pets.ID) })

	// act
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.Undo(alice, id) }))

	// assert
	back, err := readWord(t, s, w.ID)
	require.NoError(t, err)
	assert.Equal(t, []int64{animals.ID, pets.ID}, back.Categories)
}

func TestUndoRemoveFromCategoryOfADeletedWordBringsNothingBack(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	animals := mkCategory(t, s, alice, "Animals", "el")
	pets := mkCategory(t, s, alice, "Pets", "el")
	w := mkWord(t, s, alice, animals.ID, "γάτα")
	inTx(t, s, func(tx *Tx) (Word, error) { return tx.CopyWord(alice, w.ID, pets.ID) })
	id := undoOf(t, s, alice, UndoDeleteWord, func(tx *Tx) (Removed, error) { return tx.DeleteWord(alice, w.ID, animals.ID) })
	inTx(t, s, func(tx *Tx) (Removed, error) { return tx.DeleteWord(alice, w.ID, pets.ID) })

	// act
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.Undo(alice, id) }))

	// assert
	_, err := readWord(t, s, w.ID)
	require.ErrorIs(t, err, ErrNotFound)
	assert.Empty(t, wordsIn(t, s, animals.ID))
}

func TestUndoImportLeavesALibraryWordFollowingTheLibrary(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	base := mkBase(t, s, "Basics", "el")
	key := "el/Basics.csv"
	inTx(t, s, func(tx *Tx) (LibraryResult, error) {
		return tx.SyncLibrary(key, base.Name, base.Lang, []WordFields{{Term: "νερό", Translation: "вода"}})
	})
	inTx(t, s, func(tx *Tx) (SeedResult, error) { return tx.SeedLibrary(alice) })
	own := mkCategory(t, s, alice, "Mine", "el")
	copied := snapshot(t, s, alice, -1).Words[0]
	rows := []ImportRow{{Line: 1, Fields: WordFields{Term: "νερό", Translation: "водичка"}, Rule: RuleUpdate}}
	_, undoID := inTx2(t, s, func(tx *Tx) (ImportSummary, string, error) {
		return tx.Import(alice, ImportTarget{CategoryID: own.ID}, rows, false)
	})

	// act
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.Undo(alice, undoID) }))

	// assert
	library := WordFields{Term: "νερό", Translation: "вода, водичка"}
	inTx(t, s, func(tx *Tx) (LibraryResult, error) {
		return tx.SyncLibrary(key, base.Name, base.Lang, []WordFields{library})
	})
	inTx(t, s, func(tx *Tx) (SeedResult, error) { return tx.SeedLibrary(alice) })
	got, err := readWord(t, s, copied.ID)
	require.NoError(t, err)
	assert.Equal(t, library.Translation, got.Translation)
}

func TestUndoImportKeepsAnEditedLibraryWordEdited(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	base := mkBase(t, s, "Basics", "el")
	key := "el/Basics.csv"
	inTx(t, s, func(tx *Tx) (LibraryResult, error) {
		return tx.SyncLibrary(key, base.Name, base.Lang, []WordFields{{Term: "νερό", Translation: "вода"}})
	})
	inTx(t, s, func(tx *Tx) (SeedResult, error) { return tx.SeedLibrary(alice) })
	own := mkCategory(t, s, alice, "Mine", "el")
	copied := snapshot(t, s, alice, -1).Words[0]
	edited := inTx(t, s, func(tx *Tx) (Word, error) {
		return tx.UpdateWord(alice, copied.ID, copied.Categories, WordFields{Term: "νερό", Translation: "вода (моё)"})
	})
	rows := []ImportRow{{Line: 1, Fields: WordFields{Term: "νερό", Translation: "водичка"}, Rule: RuleUpdate}}
	_, undoID := inTx2(t, s, func(tx *Tx) (ImportSummary, string, error) {
		return tx.Import(alice, ImportTarget{CategoryID: own.ID}, rows, false)
	})

	// act
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.Undo(alice, undoID) }))

	// assert
	inTx(t, s, func(tx *Tx) (LibraryResult, error) {
		return tx.SyncLibrary(key, base.Name, base.Lang, []WordFields{{Term: "νερό", Translation: "вода, водичка"}})
	})
	inTx(t, s, func(tx *Tx) (SeedResult, error) { return tx.SeedLibrary(alice) })
	got, err := readWord(t, s, copied.ID)
	require.NoError(t, err)
	assert.Equal(t, edited.Translation, got.Translation)
}
