package store

import (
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
			c := inTx(t, s, func(tx *Tx) (Category, error) { return tx.libraryCategory("el/x.csv", tt.catName, "el") })

			// assert
			assert.Equal(t, tt.want, c.Icon)
		})
	}
}

func TestSyncLibrarySetsTheIconOfAnOldCategory(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	key := "el/Animals.csv"
	old := inTx(t, s, func(tx *Tx) (Category, error) { return tx.insertCategory(nil, "Animals", "el", nil, &key, nil) })

	// act
	inTx(t, s, func(tx *Tx) (Category, error) { return tx.libraryCategory(key, "Animals", "el") })

	// assert
	got := inTx(t, s, func(tx *Tx) (Category, error) { return tx.categoryRow(old.ID) })
	assert.Equal(t, new("elephant"), got.Icon)
}

func TestSyncLibraryLeavesAnUnchangedCategory(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	key := "el/Animals.csv"
	first := inTx(t, s, func(tx *Tx) (Category, error) { return tx.libraryCategory(key, "Animals", "el") })

	// act
	inTx(t, s, func(tx *Tx) (Category, error) { return tx.libraryCategory(key, "Animals", "el") })

	// assert
	got := inTx(t, s, func(tx *Tx) (Category, error) { return tx.categoryRow(first.ID) })
	assert.Equal(t, first, got)
}

func TestSnapshotTellsTheLibraryCopiesFromOwnCategories(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	base := mkBase(t, s, "Basics", "el")
	inTx(t, s, func(tx *Tx) (LibraryResult, error) {
		return tx.SyncLibrary("el/Basics.csv", base.Name, base.Lang, []WordFields{{Term: "νερό", Translation: "вода"}})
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
