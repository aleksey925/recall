package library

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aleksey925/recall/internal/db"
	"github.com/aleksey925/recall/internal/store"
)

func newStore(t *testing.T) *store.Store {
	t.Helper()
	d, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "recall.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = d.Close(context.Background()) })
	return store.New(d)
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(name))
	require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
	require.NoError(t, os.WriteFile(full, []byte(content), 0o644))
}

func snapshotOf(t *testing.T, st *store.Store, user string) store.Snapshot {
	t.Helper()
	snap, err := st.Snapshot(context.Background(), user, -1)
	require.NoError(t, err)
	return snap
}

func TestSyncCreatesBuiltInCategories(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/Greetings.csv", "\"καλημέρα\";\"калимэра\";\"доброе утро\"\n\"ευχαριστώ\";\"\";\"спасибо\"\n")
	writeFile(t, dir, "en/Basics.csv", "\"apple\";\"\";\"яблоко\"\n")
	writeFile(t, dir, "notes.txt", "ignored")

	// act
	require.NoError(t, Sync(context.Background(), st, dir))

	// assert
	for _, user := range []string{"alice", "bob"} {
		snap := snapshotOf(t, st, user)
		names := map[string]string{}
		for _, c := range snap.Categories {
			assert.Nil(t, c.Owner)
			names[c.Name] = c.Lang
		}
		assert.Equal(t, map[string]string{"Greetings": "el", "Basics": "en"}, names)
		assert.Len(t, snap.Words, 3)
	}
}

func TestSyncAgainMergesAndKeepsProgress(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/Greetings.csv", "\"καλημέρα\";\"\";\"доброе утро\"\n\"ευχαριστώ\";\"\";\"спасибо\"\n")
	require.NoError(t, Sync(context.Background(), st, dir))
	first := snapshotOf(t, st, "alice")
	wordID := first.Words[0].ID
	require.NoError(t, st.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.PutCard("alice", store.Card{WordID: wordID, Direction: store.Forward, State: store.StateQueued})
	}))
	writeFile(t, dir, "el/Greetings.csv", "\"καλημέρα\";\"калимэра\";\"другое\"\n\"νερό\";\"\";\"вода\"\n")

	// act
	require.NoError(t, Sync(context.Background(), st, dir))

	// assert
	snap := snapshotOf(t, st, "alice")
	require.Len(t, snap.Categories, 1)
	assert.Equal(t, first.Categories[0].ID, snap.Categories[0].ID)
	byTerm := map[string]store.Word{}
	for _, w := range snap.Words {
		byTerm[w.Term] = w.Word
	}
	assert.Len(t, byTerm, 3)
	assert.Equal(t, "калимэра", byTerm["καλημέρα"].Transcription)
	assert.Equal(t, "доброе утро", byTerm["καλημέρα"].Translation)
	assert.Len(t, snap.Cards, 1)
}

func TestSyncSkipsABrokenFile(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/Good.csv", "\"νερό\";\"\";\"вода\"\n")
	writeFile(t, dir, "el/Bad.csv", "\"νερό\";\"\";\"\"\n")
	writeFile(t, dir, "nope!/Odd.csv", "\"a\";\"\";\"b\"\n")

	// act
	err := Sync(context.Background(), st, dir)

	// assert
	require.NoError(t, err)
	snap := snapshotOf(t, st, "alice")
	require.Len(t, snap.Categories, 1)
	assert.Equal(t, "Good", snap.Categories[0].Name)
}

func TestSyncWithoutExtraDirectory(t *testing.T) {
	// act & assert
	require.NoError(t, Sync(context.Background(), newStore(t), ""))
}
