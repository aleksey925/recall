package store

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSyncLibraryPicksTheIconByName(t *testing.T) {
	tests := []struct {
		name    string
		catName string
		want    *string
	}{
		{name: "a name with a keyword", catName: "Animals", want: new("elephant")},
		{name: "a name without a keyword", catName: "Λέξεις", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)

			// act
			c := inTx(t, s, func(tx *Tx) (Category, error) { return tx.libraryCategory("el/ru/x.csv", tt.catName, "el", "ru") })

			// assert
			assert.Equal(t, tt.want, c.Icon)
		})
	}
}

func TestSyncLibrarySetsTheIconOfAnOldCategory(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	key := "el/ru/Animals.csv"
	old := inTx(t, s, func(tx *Tx) (Category, error) { return tx.insertCategory(nil, "Animals", "el", nil, &key, nil) })

	// act
	inTx(t, s, func(tx *Tx) (Category, error) { return tx.libraryCategory(key, "Animals", "el", "ru") })

	// assert
	got := inTx(t, s, func(tx *Tx) (Category, error) { return tx.categoryRow(old.ID) })
	assert.Equal(t, new("elephant"), got.Icon)
}

func TestSyncLibraryLeavesAnUnchangedCategory(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	key := "el/ru/Animals.csv"
	first := inTx(t, s, func(tx *Tx) (Category, error) { return tx.libraryCategory(key, "Animals", "el", "ru") })

	// act
	inTx(t, s, func(tx *Tx) (Category, error) { return tx.libraryCategory(key, "Animals", "el", "ru") })

	// assert
	got := inTx(t, s, func(tx *Tx) (Category, error) { return tx.categoryRow(first.ID) })
	assert.Equal(t, first, got)
}

func TestSnapshotTellsTheLibraryCopiesFromOwnCategories(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	base := mkBase(t, s, "Basics", "el")
	speak(t, s, alice, "ru")
	inTx(t, s, func(tx *Tx) (LibraryResult, error) {
		return tx.SyncLibrary("el/ru/Basics.csv", base.Name, base.Lang, "ru", []WordFields{{Term: "νερό", Translation: "вода"}})
	})
	inTx(t, s, func(tx *Tx) (SeedResult, error) { return tx.SeedLibrary(alice) })
	own := mkCategory(t, s, alice, "Mine", "el")

	// act
	snap := snapshot(t, s, alice, -1)

	// assert
	got := map[string]bool{}
	for _, row := range snap.Categories {
		got[row.Name] = row.Library
	}
	assert.Equal(t, map[string]bool{base.Name: true, own.Name: false}, got)
}

func copyNames(t *testing.T, s *Store, user string) map[string]int {
	t.Helper()
	res := map[string]int{}
	snap := snapshot(t, s, user, -1)
	for _, c := range snap.Categories {
		for _, w := range snap.Words {
			if slices.Contains(w.Categories, c.ID) {
				res[c.Name]++
			}
		}
	}
	return res
}

func syncPair(t *testing.T, s *Store, translation, name string, terms ...string) {
	t.Helper()
	rows := make([]WordFields, 0, len(terms))
	for _, text := range terms {
		rows = append(rows, WordFields{Term: text, Translation: text + "-" + translation})
	}
	inTx(t, s, func(tx *Tx) (LibraryResult, error) {
		return tx.SyncLibrary("el/"+translation+"/"+name+".csv", name, "el", translation, rows)
	})
}

func TestSeedLibraryGivesTheCategoriesOfTheUsersLanguage(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	syncPair(t, s, "ru", "Russian", "νερό")
	syncPair(t, s, "en", "English", "νερό", "ψωμί")
	speak(t, s, alice, "ru")

	// act
	inTx(t, s, func(tx *Tx) (SeedResult, error) { return tx.SeedLibrary(alice) })

	// assert
	assert.Equal(t, map[string]int{"Russian": 1}, copyNames(t, s, alice))
	assert.Empty(t, copyNames(t, s, bob))
}

func TestANewLanguageAddsItsCategoriesAndKeepsTheOldOnes(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	syncPair(t, s, "ru", "Russian", "νερό")
	syncPair(t, s, "en", "English", "νερό", "ψωμί")
	speak(t, s, alice, "ru")

	// act
	speak(t, s, alice, "en")
	syncPair(t, s, "ru", "Russian", "νερό", "ψωμί")
	inTx(t, s, func(tx *Tx) (SeedResult, error) { return tx.SeedLibrary(alice) })

	// assert
	assert.Equal(t, map[string]int{"Russian": 2, "English": 2}, copyNames(t, s, alice))
}
