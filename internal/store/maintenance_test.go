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
	require.NoError(t, txErr(s, func(tx *Tx) error { _, err := tx.DeleteWord(alice, w.ID); return err }))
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
	assert.Equal(t, CleanupStats{Categories: 1, Words: 1, Cards: 1, Study: 1, Images: 1, Undo: 1}, stats)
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
