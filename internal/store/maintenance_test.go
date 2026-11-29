package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aleksey925/recall/internal/db"
	"github.com/aleksey925/recall/internal/srs"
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
	putCard(t, s, alice, w.ID, srs.Forward)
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
	received := map[string]time.Time{"old": testNow, "recent": testNow.Add(ActionAge)}
	for id, when := range received {
		clock.now = when
		require.NoError(t, txErr(s, func(tx *Tx) error {
			return tx.SaveAction(alice, Action{ID: id, Result: ResultApplied})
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
	putCard(t, s, alice, f.privateWord.ID, srs.Forward)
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

func TestForceFullSnapshotsSendsEveryEarlierRevAFullSnapshot(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	seen := snapshot(t, s, alice, -1).Rev

	// act
	require.NoError(t, s.ForceFullSnapshots(context.Background()))

	// assert
	snap := snapshot(t, s, alice, seen)
	assert.True(t, snap.Full)
	assert.Equal(t, map[int64]bool{c.ID: false}, categoryIDs(snap.Categories))
	assert.False(t, snapshot(t, s, alice, snap.Rev).Full)
}

func TestForceFullSnapshotsAfterARestoreSendsFullSnapshotsToCopiesOfTheLostChanges(t *testing.T) {
	// arrange
	ctx := context.Background()
	s, clock := newStore(t)
	require.NoError(t, s.ForceFullSnapshots(ctx))
	kept := mkCategory(t, s, alice, "Verbs", "el")
	backup := filepath.Join(t.TempDir(), "backup.db")
	require.NoError(t, s.DB().Backup(ctx, backup))
	for _, name := range []string{"Lost 1", "Lost 2", "Lost 3"} {
		mkCategory(t, s, alice, name, "el")
	}
	seen := snapshot(t, s, alice, -1).Rev
	d, err := db.Open(ctx, backup)
	require.NoError(t, err)
	t.Cleanup(func() { _ = d.Close(ctx) })
	restored := New(d)
	clock.now = clock.now.Add(time.Second)
	restored.now = clock.Now

	// act
	require.NoError(t, restored.ForceFullSnapshots(ctx))
	want := map[int64]bool{kept.ID: false}
	for _, name := range []string{"New 1", "New 2", "New 3", "New 4"} {
		want[mkCategory(t, restored, alice, name, "el").ID] = false
	}

	// assert
	snap := snapshot(t, restored, alice, seen)
	assert.True(t, snap.Full)
	assert.Equal(t, want, categoryIDs(snap.Categories))
}

func TestForceFullSnapshotsWithTheClockBehindKeepsRevGoingUp(t *testing.T) {
	// arrange
	ctx := context.Background()
	s, clock := newStore(t)
	require.NoError(t, s.ForceFullSnapshots(ctx))
	mkCategory(t, s, alice, "Verbs", "el")
	seen := snapshot(t, s, alice, -1).Rev
	clock.now = clock.now.Add(-time.Hour)

	// act
	require.NoError(t, s.ForceFullSnapshots(ctx))

	// assert
	snap := snapshot(t, s, alice, seen)
	assert.True(t, snap.Full)
	assert.Greater(t, snap.Rev, seen)
}
