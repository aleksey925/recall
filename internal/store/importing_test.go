package store

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aleksey925/recall/internal/srs"
)

type queueState struct {
	State    string
	Priority int64
}

func seedQueue(t *testing.T, s *Store, categoryID int64) map[string]int64 {
	t.Helper()
	cards := map[string]*srs.Card{
		"fresh":    nil,
		"paused":   {State: srs.StatePaused},
		"later":    {State: srs.StateQueued, Priority: -5},
		"learning": {State: srs.StateQueued, Priority: 5},
		"known":    {State: srs.StateReview, Reps: 1},
		"skipped":  nil,
	}
	ids := map[string]int64{}
	for term, c := range cards {
		ids[term] = mkWord(t, s, alice, categoryID, term).ID
		if c != nil {
			c.WordID, c.Direction, c.Ease = ids[term], srs.Forward, srs.EaseStart
			require.NoError(t, txErr(s, func(tx *Tx) error { return tx.PutCard(alice, Card{Card: *c}) }))
		}
	}
	return ids
}

func importRows() []ImportRow {
	var rows []ImportRow
	for i, term := range []string{"fresh", "paused", "later", "learning", "known", "added"} {
		rows = append(rows, ImportRow{Line: i + 1, Fields: WordFields{Term: term, Translation: "tr"}, Rule: RuleUse})
	}
	return append(rows, ImportRow{Line: 7, Fields: WordFields{Term: "skipped", Translation: "tr"}, Rule: RuleSkip})
}

func queueStates(t *testing.T, s *Store, ids map[string]int64) map[string]queueState {
	t.Helper()
	res := map[string]queueState{}
	for term, id := range ids {
		cards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(alice, id) })
		for _, c := range cards {
			res[term] = queueState{State: c.State, Priority: c.Priority}
		}
	}
	return res
}

func TestImportStartLearningMakesPlacedWordsLearning(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	ids := seedQueue(t, s, c.ID)

	// act
	sum, _ := inTx2(t, s, func(tx *Tx) (ImportSummary, string, error) {
		return tx.Import(alice, ImportTarget{CategoryID: c.ID}, importRows(), ImportOptions{StartLearning: true})
	})

	// assert
	words := inTx(t, s, func(tx *Tx) ([]Word, error) { return tx.words("owner = ? AND term = ?", alice, "added") })
	require.Len(t, words, 1)
	ids["added"] = words[0].ID
	now := testNow.Unix()
	assert.Equal(t, map[string]queueState{
		"fresh":    {State: srs.StateQueued, Priority: now},
		"paused":   {State: srs.StateQueued, Priority: now},
		"later":    {State: srs.StateQueued, Priority: now},
		"learning": {State: srs.StateQueued, Priority: 5},
		"known":    {State: srs.StateReview},
		"added":    {State: srs.StateQueued, Priority: now},
	}, queueStates(t, s, ids))
	assert.Equal(t, ImportSummary{CategoryID: c.ID, Added: 1, Used: 5, Skipped: 1}, sum)
}

func TestImportWithoutStartLearningLeavesCards(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	ids := seedQueue(t, s, c.ID)
	before := queueStates(t, s, ids)

	// act
	inTx2(t, s, func(tx *Tx) (ImportSummary, string, error) {
		return tx.Import(alice, ImportTarget{CategoryID: c.ID}, importRows(), ImportOptions{Study: true})
	})

	// assert
	assert.Equal(t, before, queueStates(t, s, ids))
	assert.True(t, inTx(t, s, func(tx *Tx) (bool, error) { _, active, err := tx.StudyEntry(alice, c.ID); return active, err }))
}

func TestUndoImportPutsStartedCardsBack(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	ids := seedQueue(t, s, c.ID)
	before := queueStates(t, s, ids)
	_, undoID := inTx2(t, s, func(tx *Tx) (ImportSummary, string, error) {
		return tx.Import(alice, ImportTarget{CategoryID: c.ID}, importRows(), ImportOptions{StartLearning: true})
	})

	// act
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.Undo(alice, undoID) }))

	// assert
	assert.Equal(t, before, queueStates(t, s, ids))
	assert.ElementsMatch(t, slices.Collect(maps.Values(ids)), wordsIn(t, s, c.ID))
}
