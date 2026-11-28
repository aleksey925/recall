package store

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func snapshot(t *testing.T, s *Store, user string, since int64) Snapshot {
	t.Helper()
	snap, err := s.Snapshot(context.Background(), user, since)
	require.NoError(t, err)
	return snap
}

func categoryIDs(rows []CategoryRow) map[int64]bool {
	res := map[int64]bool{}
	for _, row := range rows {
		res[row.ID] = row.Deleted
	}
	return res
}

func wordIDs(rows []WordRow) map[int64]bool {
	res := map[int64]bool{}
	for _, row := range rows {
		res[row.ID] = row.Deleted
	}
	return res
}

func TestFullSnapshotHoldsWhatTheUserCanRead(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	f := isolationFixture(t, s)
	mkBase(t, s, "Basics", "el")
	putCard(t, s, bob, f.sharedWd.ID, Forward)
	putCard(t, s, alice, f.sharedWd.ID, Forward)

	// act
	snap := snapshot(t, s, bob, -1)

	// assert
	assert.True(t, snap.Full)
	assert.Equal(t, map[int64]bool{f.shared.ID: false, f.bobs.ID: false}, categoryIDs(snap.Categories))
	assert.Equal(t, map[int64]bool{f.sharedWd.ID: false}, wordIDs(snap.Words))
	require.Len(t, snap.Cards, 1)
	assert.Equal(t, f.sharedWd.ID, snap.Cards[0].WordID)
	require.Len(t, snap.StudySet, 1)
	assert.Equal(t, f.bobs.ID, snap.StudySet[0].CategoryID)
	assert.Equal(t, DefaultSettings, snap.Settings)
}

func TestDeltaSeesSoftDeletion(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	w1 := mkWord(t, s, alice, c.ID, "μπορώ")
	w2 := mkWord(t, s, alice, c.ID, "θέλω")
	putCard(t, s, alice, w1.ID, Forward)
	since := snapshot(t, s, alice, -1).Rev

	// act
	require.NoError(t, txErr(s, func(tx *Tx) error { _, err := tx.DeleteWord(alice, w1.ID, c.ID); return err }))
	delta := snapshot(t, s, alice, since)

	// assert
	assert.False(t, delta.Full)
	assert.Equal(t, map[int64]bool{w1.ID: true}, wordIDs(delta.Words))
	require.Len(t, delta.Cards, 1)
	assert.True(t, delta.Cards[0].Deleted)
	assert.Empty(t, delta.Categories)
	assert.NotContains(t, wordIDs(delta.Words), w2.ID)
}

func TestDeletedRowsCarryOnlyTheirKey(t *testing.T) {
	// arrange
	rows := []any{
		CategoryRow{ID: 3, Name: "x", Deleted: true},
		WordRow{ID: 4, Term: "x", Deleted: true},
		StudyRow{CategoryID: 5, AddedAt: 9, Deleted: true},
		CardRow{WordID: 6, Direction: Forward, State: StateReview, Deleted: true},
	}

	// act
	data, err := json.Marshal(rows)

	// assert
	require.NoError(t, err)
	assert.JSONEq(t, `[{"id":3,"deleted":true},{"id":4,"deleted":true},{"category_id":5,"deleted":true},
		{"word_id":6,"direction":"fwd","deleted":true}]`, string(data))
}

func TestSharingBringsAllWordsToOthersInTheDelta(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, c.ID, "μπορώ")
	since := snapshot(t, s, bob, -1).Rev
	shared := true

	// act
	inTx(t, s, func(tx *Tx) (Category, error) { return tx.UpdateCategory(alice, c.ID, CategoryPatch{Shared: &shared}) })
	delta := snapshot(t, s, bob, since)

	// assert
	assert.Equal(t, map[int64]bool{c.ID: false}, categoryIDs(delta.Categories))
	assert.Equal(t, map[int64]bool{w.ID: false}, wordIDs(delta.Words))
}

func TestUnsharingSendsTheCategoryAsDeleted(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkShared(t, s, alice, "Verbs", "el")
	since := snapshot(t, s, bob, -1).Rev
	shared := false

	// act
	inTx(t, s, func(tx *Tx) (Category, error) { return tx.UpdateCategory(alice, c.ID, CategoryPatch{Shared: &shared}) })
	delta := snapshot(t, s, bob, since)

	// assert
	assert.Equal(t, map[int64]bool{c.ID: true}, categoryIDs(delta.Categories))
}

func TestOwnSharedCategoryCarriesLearners(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkShared(t, s, alice, "Verbs", "el")
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.StudyAdd(bob, c.ID, 1) }))
	since := snapshot(t, s, alice, -1).Rev

	// act
	full := snapshot(t, s, alice, -1)
	delta := snapshot(t, s, alice, since)
	bobs := snapshot(t, s, bob, -1)

	// assert
	for _, snap := range []Snapshot{full, delta} {
		require.Len(t, snap.Categories, 1)
		assert.Equal(t, new(1), snap.Categories[0].Learners)
	}
	require.Len(t, bobs.Categories, 1)
	assert.Nil(t, bobs.Categories[0].Learners)
}

func TestSinceAheadOfTheServerGetsAFullSnapshot(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	mkCategory(t, s, alice, "Verbs", "el")

	// act
	snap := snapshot(t, s, alice, 1000)

	// assert
	assert.True(t, snap.Full)
	assert.Len(t, snap.Categories, 1)
}

func TestOldSinceGetsAFullSnapshotAfterCleanup(t *testing.T) {
	// arrange
	s, clock := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, c.ID, "μπορώ")
	since := snapshot(t, s, alice, -1).Rev
	require.NoError(t, txErr(s, func(tx *Tx) error { _, err := tx.DeleteWord(alice, w.ID, c.ID); return err }))
	fresh := snapshot(t, s, alice, -1).Rev
	clock.now = clock.now.Add(TombstoneAge + time.Hour)

	// act
	stats, err := s.Cleanup(context.Background())
	require.NoError(t, err)
	old := snapshot(t, s, alice, since)
	recent := snapshot(t, s, alice, fresh)

	// assert
	assert.Equal(t, int64(1), stats.Words)
	assert.True(t, old.Full)
	assert.False(t, recent.Full)
}

func TestChangesHoldOnlyTheTransaction(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	mkWord(t, s, alice, c.ID, "μπορώ")

	// act
	changes := inTx(t, s, func(tx *Tx) (Snapshot, error) {
		w, err := tx.CreateWord(alice, []int64{c.ID}, WordFields{Term: "θέλω", Translation: "хотеть"}, false)
		if err != nil {
			return Snapshot{}, err
		}
		snap, err := tx.Changes(alice)
		if err == nil {
			require.Len(t, snap.Words, 1)
			assert.Equal(t, w.ID, snap.Words[0].ID)
		}
		return snap, err
	})

	// assert
	assert.Empty(t, changes.Categories)
	assert.Empty(t, changes.Cards)
}

func TestLearnersCountOtherPeople(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkShared(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, c.ID, "μπορώ")
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.StudyAdd(bob, c.ID, 1) }))
	putCard(t, s, bob, w.ID, Forward)
	putCard(t, s, carol, w.ID, Forward)
	putCard(t, s, alice, w.ID, Forward)

	// act
	snap := snapshot(t, s, alice, -1)

	// assert
	require.Len(t, snap.Categories, 1)
	assert.Equal(t, new(2), snap.Categories[0].Learners)
}

func TestAWordShowsOnlyCategoriesTheUserCanRead(t *testing.T) {
	// arrange
	s, clock := newStore(t)
	shared := mkShared(t, s, alice, "Shared", "el")
	private := mkCategory(t, s, alice, "Private", "el")
	w := mkWord(t, s, alice, private.ID, "γάτα")
	clock.now = clock.now.Add(time.Minute)
	inTx(t, s, func(tx *Tx) (Word, error) { return tx.CopyWord(alice, w.ID, shared.ID) })

	// act
	bobs := snapshot(t, s, bob, -1)
	alices := snapshot(t, s, alice, -1)

	// assert
	require.Len(t, bobs.Words, 1)
	assert.Equal(t, []int64{shared.ID}, bobs.Words[0].Categories)
	require.Len(t, alices.Words, 1)
	assert.Equal(t, []int64{private.ID, shared.ID}, alices.Words[0].Categories)
}

func TestDeltaFollowsAWordInAndOutOfASharedCategory(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	shared := mkShared(t, s, alice, "Shared", "el")
	private := mkCategory(t, s, alice, "Private", "el")
	w := mkWord(t, s, alice, private.ID, "γάτα")
	start := snapshot(t, s, bob, -1).Rev

	// act
	inTx(t, s, func(tx *Tx) (Word, error) { return tx.CopyWord(alice, w.ID, shared.ID) })
	added := snapshot(t, s, bob, start)
	afterAdd := added.Rev
	inTx(t, s, func(tx *Tx) (Removed, error) { return tx.DeleteWord(alice, w.ID, shared.ID) })
	removed := snapshot(t, s, bob, afterAdd)
	afterRemove := removed.Rev
	inTx(t, s, func(tx *Tx) (Word, error) {
		return tx.UpdateWord(alice, w.ID, []int64{private.ID}, WordFields{Term: "γατούλα", Translation: "кошечка"})
	})
	edited := snapshot(t, s, bob, afterRemove)

	// assert
	assert.Equal(t, map[int64]bool{w.ID: false}, wordIDs(added.Words))
	assert.Equal(t, map[int64]bool{w.ID: true}, wordIDs(removed.Words))
	assert.Empty(t, edited.Words)
}

func TestDeltaSendsNothingAboutAPrivateWordMovingBetweenPrivateCategories(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	home := mkCategory(t, s, alice, "Home", "el")
	work := mkCategory(t, s, alice, "Work", "el")
	w := mkWord(t, s, alice, home.ID, "γάτα")
	since := snapshot(t, s, bob, -1).Rev

	// act
	inTx(t, s, func(tx *Tx) (Word, error) {
		return tx.UpdateWord(alice, w.ID, []int64{work.ID}, WordFields{Term: w.Term, Translation: w.Translation})
	})
	delta := snapshot(t, s, bob, since)

	// assert
	assert.Empty(t, delta.Words)
}

func TestTemplatesAreInNoSnapshot(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	since := snapshot(t, s, bob, -1).Rev
	base := mkBase(t, s, "Basics", "el")
	inTx(t, s, func(tx *Tx) (LibraryResult, error) {
		return tx.SyncLibrary("el/Basics.csv", base.Name, base.Lang, []WordFields{{Term: "νερό", Translation: "вода"}})
	})

	// act
	full := snapshot(t, s, bob, -1)
	delta := snapshot(t, s, bob, since)

	// assert
	for _, snap := range []Snapshot{full, delta} {
		assert.Empty(t, snap.Categories)
		assert.Empty(t, snap.Words)
	}
}
