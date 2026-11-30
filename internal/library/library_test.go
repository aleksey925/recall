package library

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aleksey925/recall/internal/db"
	"github.com/aleksey925/recall/internal/srs"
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

func syncDir(st *store.Store, dir string, names []string) error {
	russian := "ru"
	for _, user := range names {
		err := st.Tx(context.Background(), func(tx *store.Tx) error {
			_, err := tx.UpdateSettings(user, store.SettingsPatch{NativeLang: &russian})
			return err
		})
		if err != nil {
			return err
		}
	}
	return syncSources(context.Background(), st, []fs.FS{os.DirFS(dir)}, names)
}

func inTx(t *testing.T, st *store.Store, fn func(tx *store.Tx) error) {
	t.Helper()
	require.NoError(t, st.Tx(context.Background(), fn))
}

func TestSyncGivesEveryUserOwnCopies(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/ru/Greetings.csv", "\"καλημέρα\";\"калимэра\";\"доброе утро\"\n\"ευχαριστώ\";\"\";\"спасибо\"\n")
	writeFile(t, dir, "en/ru/Basics.csv", "\"apple\";\"\";\"яблоко\"\n")
	writeFile(t, dir, "notes.txt", "ignored")
	writeFile(t, dir, "el/Old.csv", "\"νερό\";\"\";\"вода\"\n")

	// act
	require.NoError(t, syncDir(st, dir, users))

	// assert
	for _, name := range users {
		snap := snapshotOf(t, st, name)
		names := map[string]string{}
		for _, c := range snap.Categories {
			assert.True(t, c.OwnedBy(name))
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
	writeFile(t, dir, "el/ru/Greetings.csv", "\"καλημέρα\";\"\";\"доброе утро\"\n\"ευχαριστώ\";\"\";\"спасибо\"\n")
	require.NoError(t, syncDir(st, dir, users))
	first := snapshotOf(t, st, "alice")
	morning := byTerm(first)["καλημέρα"]
	inTx(t, st, func(tx *store.Tx) error {
		return tx.PutCard("alice", store.Card{WordID: morning.ID, Direction: srs.Forward, State: srs.StateQueued})
	})
	writeFile(t, dir, "el/ru/Greetings.csv", "\"καλημέρα\";\"калимэра\";\"другое\"\n\"νερό\";\"\";\"вода\"\n")

	// act
	require.NoError(t, syncDir(st, dir, users))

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
	writeFile(t, dir, "el/ru/Greetings.csv", "\"καλημέρα\";\"\";\"доброе утро\"\n\"ευχαριστώ\";\"\";\"спасибо\"\n")
	writeFile(t, dir, "el/ru/Food.csv", "\"νερό\";\"\";\"вода\"\n")
	require.NoError(t, syncDir(st, dir, users))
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
		if _, err := tx.DeleteWord("alice", thanks.ID, thanks.Categories[0]); err != nil {
			return err
		}
		_, err := tx.DeleteCategory("alice", food)
		return err
	})
	writeFile(t, dir, "el/ru/Greetings.csv", "\"καλημέρα\";\"\";\"утро\"\n\"ευχαριστώ\";\"\";\"спасибо\"\n")
	writeFile(t, dir, "el/ru/Food.csv", "\"νερό\";\"\";\"вода\"\n\"ψωμί\";\"\";\"хлеб\"\n")

	// act
	require.NoError(t, syncDir(st, dir, users))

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
	writeFile(t, dir, "el/ru/Greetings.csv", "\"καλημέρα\";\"\";\"доброе утро\"\n")
	inTx(t, st, func(tx *store.Tx) error {
		_, err := tx.CreateCategory("alice", "Greetings", "el", "")
		return err
	})

	// act
	require.NoError(t, syncDir(st, dir, []string{"alice"}))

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
	writeFile(t, dir, "el/ru/Good.csv", "\"νερό\";\"\";\"вода\"\n")
	writeFile(t, dir, "el/ru/Bad.csv", "\"νερό\";\"\";\"\"\n")
	writeFile(t, dir, "nope!/ru/Odd.csv", "\"a\";\"\";\"b\"\n")

	// act
	err := syncDir(st, dir, users)

	// assert
	require.NoError(t, err)
	snap := snapshotOf(t, st, "alice")
	require.Len(t, snap.Categories, 1)
	assert.Equal(t, "Good", snap.Categories[0].Name)
}

func TestSyncFollowsOnlyWordsWithoutChanges(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/ru/Greetings.csv", "\"καλημέρα\";\"\";\"доброе утро\"\n\"ευχαριστώ\";\"\";\"спасибо\"\n")
	require.NoError(t, syncDir(st, dir, []string{"alice"}))
	snap := snapshotOf(t, st, "alice")
	words := byTerm(snap)
	morning, thanks := words["καλημέρα"], words["ευχαριστώ"]
	inTx(t, st, func(tx *store.Tx) error {
		if _, err := tx.UpdateWord("alice", thanks.ID, thanks.Categories,
			store.WordFields{Term: thanks.Term, Translation: thanks.Translation, Examples: thanks.Examples}); err != nil {
			return err
		}
		_, _, err := tx.Import("alice", store.ImportTarget{CategoryID: snap.Categories[0].ID}, []store.ImportRow{
			{Line: 1, Rule: store.RuleUpdate, Fields: store.WordFields{Term: morning.Term, Translation: "утро доброе"}},
		}, store.ImportOptions{})
		return err
	})
	writeFile(t, dir, "el/ru/Greetings.csv", "\"καλημέρα\";\"\";\"утро\"\n\"ευχαριστώ\";\"\";\"благодарю\"\n")

	// act
	require.NoError(t, syncDir(st, dir, []string{"alice"}))

	// assert
	assert.Equal(t, map[string]string{"καλημέρα": "утро доброе", "ευχαριστώ": "благодарю"}, translations(snapshotOf(t, st, "alice")))
}

func TestSyncGivesTheLibraryToANewUserOnly(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/ru/Greetings.csv", "\"καλημέρα\";\"\";\"доброе утро\"\n")
	require.NoError(t, syncDir(st, dir, []string{"alice"}))

	// act
	require.NoError(t, syncDir(st, dir, []string{"alice", "carol"}))

	// assert
	for _, name := range []string{"alice", "carol"} {
		snap := snapshotOf(t, st, name)
		require.Len(t, snap.Categories, 1, name)
		assert.Len(t, snap.Words, 1, name)
	}
}

func TestSyncGivesTheLibraryAgainAfterAPurge(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/ru/Greetings.csv", "\"καλημέρα\";\"\";\"доброе утро\"\n")
	require.NoError(t, syncDir(st, dir, []string{"alice"}))
	require.NoError(t, st.PurgeUser(context.Background(), "alice"))

	// act
	require.NoError(t, syncDir(st, dir, []string{"alice"}))

	// assert
	snap := snapshotOf(t, st, "alice")
	assert.Len(t, snap.Categories, 1)
	assert.Len(t, snap.Words, 1)
}

func TestSyncPutsNoWordIntoACopyOfAnotherLanguage(t *testing.T) {
	// arrange
	st := newStore(t)
	dir := t.TempDir()
	writeFile(t, dir, "el/ru/Greetings.csv", "\"καλημέρα\";\"\";\"доброе утро\"\n")
	require.NoError(t, syncDir(st, dir, []string{"alice"}))
	c := snapshotOf(t, st, "alice").Categories[0]
	english := "en"
	inTx(t, st, func(tx *store.Tx) error {
		if _, err := tx.ClearCategory("alice", c.ID); err != nil {
			return err
		}
		_, err := tx.UpdateCategory("alice", c.ID, store.CategoryPatch{Lang: &english})
		return err
	})
	writeFile(t, dir, "el/ru/Greetings.csv", "\"καλημέρα\";\"\";\"доброе утро\"\n\"νερό\";\"\";\"вода\"\n")

	// act
	require.NoError(t, syncDir(st, dir, []string{"alice"}))

	// assert
	assert.Empty(t, snapshotOf(t, st, "alice").Words)
}
