package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCleanupKeepsRecentTombstones(t *testing.T) {
	// arrange
	s, clock := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, c.ID, "μπορώ")
	require.NoError(t, txErr(s, func(tx *Tx) error { _, err := tx.DeleteWord(alice, w.ID, c.ID); return err }))
	clock.now = clock.now.Add(TombstoneAge - time.Hour)

	// act
	stats, err := s.Cleanup(context.Background())

	// assert
	require.NoError(t, err)
	assert.Equal(t, CleanupStats{}, stats)
}

func TestCleanupPurgesOldRows(t *testing.T) {
	// arrange
	s, clock := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, c.ID, "μπορώ")
	putCard(t, s, alice, w.ID, Forward)
	inTx(t, s, func(tx *Tx) (int64, error) { return tx.CreateImage(alice, "image/webp", []byte("x")) })
	inTx(t, s, func(tx *Tx) (string, error) { return tx.SaveUndo(alice, UndoDeleteCategory, Removed{}) })
	require.NoError(t, txErr(s, func(tx *Tx) error { _, err := tx.DeleteCategory(alice, c.ID); return err }))
	clock.now = clock.now.Add(TombstoneAge + time.Hour)

	// act
	stats, err := s.Cleanup(context.Background())

	// assert
	require.NoError(t, err)
	assert.Equal(t, CleanupStats{Categories: 1, Links: 1, Words: 1, Cards: 1, Study: 1, Images: 1, Undo: 1}, stats)
}

func TestCleanupKeepsStudyRemovals(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.StudyAdd(alice, c.ID, testNow.Unix()) }))
	since := snapshot(t, s, alice, -1).Rev
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.StudyRemove(alice, c.ID) }))
	want := snapshot(t, s, alice, since)

	// act
	stats, err := s.Cleanup(context.Background())

	// assert
	require.NoError(t, err)
	assert.Equal(t, CleanupStats{}, stats)
	got := snapshot(t, s, alice, since)
	require.Len(t, want.StudySet, 1)
	assert.Equal(t, want.StudySet, got.StudySet)
	assert.False(t, got.Full)
}

func TestCleanupPurgesOldActions(t *testing.T) {
	// arrange
	s, clock := newStore(t)
	at := testNow.Add(-29 * 24 * time.Hour).Unix()
	received := map[string]time.Time{"old": testNow, "recent": testNow.Add(ActionAge)}
	for id, when := range received {
		clock.now = when
		require.NoError(t, txErr(s, func(tx *Tx) error {
			return tx.SaveAction(alice, Action{ID: id, Action: "got", Result: ResultApplied, At: at})
		}))
	}
	clock.now = testNow.Add(ActionAge + time.Hour)

	// act
	stats, err := s.Cleanup(context.Background())

	// assert
	require.NoError(t, err)
	assert.Equal(t, int64(1), stats.Actions)
	kept := map[string]bool{}
	for id := range received {
		_, kept[id] = inTx2(t, s, func(tx *Tx) (string, bool, error) { return tx.ActionResult(alice, id) })
	}
	assert.Equal(t, map[string]bool{"old": false, "recent": true}, kept)
}

func TestPurgeUser(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	f := isolationFixture(t, s)
	shared := false
	inTx(t, s, func(tx *Tx) (Category, error) {
		return tx.UpdateCategory(alice, f.shared.ID, CategoryPatch{Shared: &shared})
	})
	putCard(t, s, alice, f.privateWord.ID, Forward)
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.EnsureSettings(alice) }))

	// act
	require.NoError(t, s.PurgeUser(context.Background(), alice))

	// assert
	snap := snapshot(t, s, alice, -1)
	assert.Empty(t, snap.Categories)
	assert.Empty(t, snap.Cards)
	assert.Empty(t, snap.StudySet)
	assert.Len(t, snapshot(t, s, bob, -1).Categories, 1)
}

func TestPurgeUserGivesLearnersCopies(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	f := isolationFixture(t, s)
	putCard(t, s, bob, f.sharedWd.ID, Forward)

	// act
	err := s.PurgeUser(context.Background(), alice)

	// assert
	require.NoError(t, err)
	snap := snapshot(t, s, bob, -1)
	names := map[string]bool{}
	for _, c := range snap.Categories {
		names[c.Name] = c.OwnedBy(bob)
	}
	assert.Equal(t, map[string]bool{"Bobs": true, "Shared": true}, names)
	require.Len(t, snap.Cards, 1)
}

func TestPurgeUserGivesProgressToEveryCopyOfASharedWord(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	animals := mkShared(t, s, alice, "Animals", "el")
	pets := mkShared(t, s, alice, "Pets", "el")
	w := mkWord(t, s, alice, animals.ID, "γάτα")
	inTx(t, s, func(tx *Tx) (Word, error) { return tx.CopyWord(alice, w.ID, pets.ID) })
	putCard(t, s, bob, w.ID, Forward)

	// act
	require.NoError(t, s.PurgeUser(context.Background(), alice))

	// assert
	snap := snapshot(t, s, bob, -1)
	require.Len(t, snap.Categories, 2)
	require.Len(t, snap.Words, 2)
	cards := map[int64]int{}
	for _, row := range snap.Cards {
		cards[row.WordID]++
	}
	assert.Equal(t, map[int64]int{snap.Words[0].ID: 1, snap.Words[1].ID: 1}, cards)
}
