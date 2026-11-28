package store

import (
	"encoding/json"
	"testing"
	"time"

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
		return tx.SaveAction(alice, Action{ID: "a1", Action: "got", Result: ResultApplied, At: testNow.Unix()})
	}))

	// act
	result, found := inTx2(t, s, func(tx *Tx) (string, bool, error) { return tx.ActionResult(alice, "a1") })
	_, missing := inTx2(t, s, func(tx *Tx) (string, bool, error) { return tx.ActionResult(alice, "a2") })

	// assert
	assert.True(t, found)
	assert.Equal(t, ResultApplied, result)
	assert.False(t, missing)
}
