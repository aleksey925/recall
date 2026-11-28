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

var users = []string{"alice", "bob"}

func byTerm(snap store.Snapshot) map[string]store.Word {
	res := map[string]store.Word{}
	for _, w := range snap.Words {
		res[w.Term] = w.Word
	}
	return res
}

func inTx(t *testing.T, st *store.Store, fn func(tx *store.Tx) error) {
	t.Helper()
	require.NoError(t, st.Tx(context.Background(), fn))
}

func TestSyncGivesEveryUserOwnCopies(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/Greetings.csv", "\"καλημέρα\";\"калимэра\";\"доброе утро\"\n\"ευχαριστώ\";\"\";\"спасибо\"\n")
	writeFile(t, dir, "en/Basics.csv", "\"apple\";\"\";\"яблоко\"\n")
	writeFile(t, dir, "notes.txt", "ignored")

	// act
	require.NoError(t, Sync(context.Background(), st, dir, users))

	// assert
	for _, user := range users {
		snap := snapshotOf(t, st, user)
		names := map[string]string{}
		for _, c := range snap.Categories {
			assert.True(t, c.OwnedBy(user))
			names[c.Name] = c.Lang
		}
		assert.Equal(t, map[string]string{"Greetings": "el", "Basics": "en"}, names)
		assert.Len(t, snap.Words, 3)
	}
	assert.Empty(t, snapshotOf(t, st, "carol").Categories)
}

func TestSyncAgainUpdatesUntouchedWordsAndKeepsProgress(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/Greetings.csv", "\"καλημέρα\";\"\";\"доброе утро\"\n\"ευχαριστώ\";\"\";\"спасибо\"\n")
	require.NoError(t, Sync(context.Background(), st, dir, users))
	first := snapshotOf(t, st, "alice")
	morning := byTerm(first)["καλημέρα"]
	inTx(t, st, func(tx *store.Tx) error {
		return tx.PutCard("alice", store.Card{WordID: morning.ID, Direction: store.Forward, State: store.StateQueued})
	})
	writeFile(t, dir, "el/Greetings.csv", "\"καλημέρα\";\"калимэра\";\"другое\"\n\"νερό\";\"\";\"вода\"\n")

	// act
	require.NoError(t, Sync(context.Background(), st, dir, users))

	// assert
	snap := snapshotOf(t, st, "alice")
	require.Len(t, snap.Categories, 1)
	assert.Equal(t, first.Categories[0].ID, snap.Categories[0].ID)
	words := byTerm(snap)
	assert.Len(t, words, 3)
	assert.Equal(t, morning.ID, words["καλημέρα"].ID)
	assert.Equal(t, "калимэра", words["καλημέρα"].Transcription)
	assert.Equal(t, "другое", words["καλημέρα"].Translation)
	assert.Len(t, snap.Cards, 1)
}

func TestSyncLeavesWhatTheUserChanged(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/Greetings.csv", "\"καλημέρα\";\"\";\"доброе утро\"\n\"ευχαριστώ\";\"\";\"спасибо\"\n")
	writeFile(t, dir, "el/Food.csv", "\"νερό\";\"\";\"вода\"\n")
	require.NoError(t, Sync(context.Background(), st, dir, users))
	snap := snapshotOf(t, st, "alice")
	words := byTerm(snap)
	morning, thanks := words["καλημέρα"], words["ευχαριστώ"]
	var food int64
	for _, c := range snap.Categories {
		if c.Name == "Food" {
			food = c.ID
		}
	}
	inTx(t, st, func(tx *store.Tx) error {
		if _, err := tx.UpdateWord("alice", morning.ID, morning.Categories,
			store.WordFields{Term: morning.Term, Translation: "добрый день"}); err != nil {
			return err
		}
		if _, err := tx.DeleteWord("alice", thanks.ID, 0); err != nil {
			return err
		}
		_, err := tx.DeleteCategory("alice", food)
		return err
	})
	writeFile(t, dir, "el/Greetings.csv", "\"καλημέρα\";\"\";\"утро\"\n\"ευχαριστώ\";\"\";\"спасибо\"\n")
	writeFile(t, dir, "el/Food.csv", "\"νερό\";\"\";\"вода\"\n\"ψωμί\";\"\";\"хлеб\"\n")

	// act
	require.NoError(t, Sync(context.Background(), st, dir, users))

	// assert
	after := snapshotOf(t, st, "alice")
	require.Len(t, after.Categories, 1)
	assert.Equal(t, map[string]string{"καλημέρα": "добрый день"}, translations(after))
	assert.Equal(t, map[string]string{"καλημέρα": "утро", "ευχαριστώ": "спасибо", "νερό": "вода", "ψωμί": "хлеб"},
		translations(snapshotOf(t, st, "bob")))
}

func translations(snap store.Snapshot) map[string]string {
	res := map[string]string{}
	for _, w := range snap.Words {
		res[w.Term] = w.Translation
	}
	return res
}

func TestSyncNamesACopyBesideAnOwnCategory(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/Greetings.csv", "\"καλημέρα\";\"\";\"доброе утро\"\n")
	inTx(t, st, func(tx *store.Tx) error {
		_, err := tx.CreateCategory("alice", "Greetings", "el", "")
		return err
	})

	// act
	require.NoError(t, Sync(context.Background(), st, dir, []string{"alice"}))

	// assert
	names := []string{}
	for _, c := range snapshotOf(t, st, "alice").Categories {
		names = append(names, c.Name)
	}
	assert.ElementsMatch(t, []string{"Greetings", "Greetings (2)"}, names)
}

func TestSyncSkipsABrokenFile(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/Good.csv", "\"νερό\";\"\";\"вода\"\n")
	writeFile(t, dir, "el/Bad.csv", "\"νερό\";\"\";\"\"\n")
	writeFile(t, dir, "nope!/Odd.csv", "\"a\";\"\";\"b\"\n")

	// act
	err := Sync(context.Background(), st, dir, users)

	// assert
	require.NoError(t, err)
	snap := snapshotOf(t, st, "alice")
	require.Len(t, snap.Categories, 1)
	assert.Equal(t, "Good", snap.Categories[0].Name)
}

func TestSyncWithoutExtraDirectory(t *testing.T) {
	// act & assert
	require.NoError(t, Sync(context.Background(), newStore(t), "", users))
}
