package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryNameUniqueness(t *testing.T) {
	tests := []struct {
		name    string
		first   [3]string
		second  [3]string
		wantErr error
	}{
		{name: "same name in another case", first: [3]string{alice, "Глаголы", "el"}, second: [3]string{alice, "глаголы", "el"},
			wantErr: ErrNameTaken},
		{name: "same name with spaces around", first: [3]string{alice, "Verbs", "el"}, second: [3]string{alice, "  Verbs ", "el"},
			wantErr: ErrNameTaken},
		{name: "same name in another language", first: [3]string{alice, "Глаголы", "el"}, second: [3]string{alice, "Глаголы", "en"}},
		{name: "same name of another user", first: [3]string{alice, "Глаголы", "el"}, second: [3]string{bob, "Глаголы", "el"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)
			mkCategory(t, s, tt.first[0], tt.first[1], tt.first[2])

			// act
			err := txErr(s, func(tx *Tx) error {
				_, createErr := tx.CreateCategory(tt.second[0], tt.second[1], tt.second[2], "")
				return createErr
			})

			// assert
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestDeletedCategoryNameIsFreeAgain(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	require.NoError(t, txErr(s, func(tx *Tx) error { _, err := tx.DeleteCategory(alice, c.ID); return err }))

	// act
	again := mkCategory(t, s, alice, "verbs", "el")

	// assert
	assert.NotEqual(t, c.ID, again.ID)
}

func TestCreateCategoryValidates(t *testing.T) {
	tests := []struct {
		name, catName, lang, icon, field string
	}{
		{name: "empty name", catName: "  ", lang: "el", field: "name"},
		{name: "unknown icon", catName: "Verbs", lang: "el", icon: "unicorn", field: "icon"},
		{name: "long name", catName: string(make([]rune, 101)), lang: "el", field: "name"},
		{name: "bad language", catName: "Verbs", lang: "not a code", field: "lang"},
		{name: "empty language", catName: "Verbs", lang: "", field: "lang"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)

			// act
			err := txErr(s, func(tx *Tx) error {
				_, createErr := tx.CreateCategory(alice, tt.catName, tt.lang, tt.icon)
				return createErr
			})

			// assert
			var verr *ValidationError
			require.ErrorAs(t, err, &verr)
			assert.Equal(t, tt.field, verr.Field)
		})
	}
}

func TestCreateCategoryCanonicalizesTheLanguageAndStudiesIt(t *testing.T) {
	// arrange
	s, _ := newStore(t)

	// act
	c := mkCategory(t, s, alice, " Verbs ", "EL")

	// assert
	assert.Equal(t, "Verbs", c.Name)
	assert.Equal(t, "el", c.Lang)
	entry, active := inTx2(t, s, func(tx *Tx) (StudyEntry, bool, error) { return tx.StudyEntry(alice, c.ID) })
	assert.True(t, active)
	assert.Equal(t, testNow.Unix(), entry.AddedAt)
}

func inTx2[A, B any](t *testing.T, s *Store, fn func(tx *Tx) (A, B, error)) (A, B) {
	t.Helper()
	var a A
	var b B
	require.NoError(t, txErr(s, func(tx *Tx) error {
		var err error
		a, b, err = fn(tx)
		return err
	}))
	return a, b
}

func TestLanguageChangesOnlyWhileEmpty(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	empty := mkCategory(t, s, alice, "Empty", "el")
	full := mkCategory(t, s, alice, "Full", "el")
	mkWord(t, s, alice, full.ID, "μπορώ")
	en := "en"

	// act
	changed := inTx(t, s, func(tx *Tx) (Category, error) { return tx.UpdateCategory(alice, empty.ID, CategoryPatch{Lang: &en}) })
	err := txErr(s, func(tx *Tx) error {
		_, updErr := tx.UpdateCategory(alice, full.ID, CategoryPatch{Lang: &en})
		return updErr
	})

	// assert
	assert.Equal(t, "en", changed.Lang)
	require.ErrorIs(t, err, ErrLangLocked)
}

func TestRenameToATakenName(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	mkCategory(t, s, alice, "Verbs", "el")
	other := mkCategory(t, s, alice, "Nouns", "el")
	name := "VERBS"

	// act
	err := txErr(s, func(tx *Tx) error {
		_, updErr := tx.UpdateCategory(alice, other.ID, CategoryPatch{Name: &name})
		return updErr
	})

	// assert
	require.ErrorIs(t, err, ErrNameTaken)
}

func TestDeleteCategoryCascades(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkShared(t, s, alice, "Verbs", "el")
	w1 := mkWord(t, s, alice, c.ID, "μπορώ")
	w2 := mkWord(t, s, alice, c.ID, "θέλω")
	putCard(t, s, alice, w1.ID, Forward)
	putCard(t, s, bob, w2.ID, Forward)
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.StudyAdd(bob, c.ID, 100) }))

	// act
	removed := inTx(t, s, func(tx *Tx) (Removed, error) { return tx.DeleteCategory(alice, c.ID) })

	// assert
	assert.Equal(t, Removed{
		CategoryID: c.ID,
		Links:      []Link{{WordID: w1.ID, CategoryID: c.ID}, {WordID: w2.ID, CategoryID: c.ID}},
		Words:      []int64{w1.ID, w2.ID},
		Cards:      []CardKey{{User: alice, WordID: w1.ID, Direction: Forward}},
		Study:      []StudyMember{{User: alice, AddedAt: testNow.Unix()}},
	}, removed)
	err := txErr(s, func(tx *Tx) error { _, readErr := tx.ReadableCategory(alice, c.ID); return readErr })
	require.ErrorIs(t, err, ErrNotFound)
	cards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(bob, w2.ID) })
	assert.Empty(t, cards)
}

func TestClearCategoryKeepsTheCategory(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkCategory(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, c.ID, "μπορώ")

	// act
	removed := inTx(t, s, func(tx *Tx) (Removed, error) { return tx.ClearCategory(alice, c.ID) })

	// assert
	assert.Equal(t, Removed{CategoryID: c.ID, Links: []Link{{WordID: w.ID, CategoryID: c.ID}}, Words: []int64{w.ID}}, removed)
	count := inTx(t, s, func(tx *Tx) (int, error) { return tx.liveWordCount(c.ID) })
	assert.Equal(t, 0, count)
	still := inTx(t, s, func(tx *Tx) (Category, error) { return tx.OwnCategory(alice, c.ID) })
	assert.Equal(t, c.ID, still.ID)
}

func TestResetCategoryProgressTouchesOnlyOwnCards(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := mkShared(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, c.ID, "μπορώ")
	putCard(t, s, alice, w.ID, Forward)
	putCard(t, s, bob, w.ID, Forward)

	// act
	removed := inTx(t, s, func(tx *Tx) (Removed, error) { return tx.ResetCategoryProgress(bob, c.ID) })

	// assert
	assert.Equal(t, Removed{Cards: []CardKey{{User: bob, WordID: w.ID, Direction: Forward}}}, removed)
	aliceCards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(alice, w.ID) })
	assert.Len(t, aliceCards, 1)
}

func TestCopyCategoryMovesProgressAndStudySet(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	src := mkShared(t, s, alice, "Verbs", "el")
	w := mkWord(t, s, alice, src.ID, "μπορώ")
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.StudyAdd(bob, src.ID, 77) }))
	putCard(t, s, bob, w.ID, Forward)
	mkCategory(t, s, bob, "verbs", "el")

	// act
	dst := inTx(t, s, func(tx *Tx) (Category, error) { return tx.CopyCategory(bob, src.ID) })

	// assert
	assert.Equal(t, "Verbs (2)", dst.Name)
	assert.True(t, dst.OwnedBy(bob))
	words := wordsIn(t, s, dst.ID)
	require.Len(t, words, 1)
	moved := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(bob, words[0]) })
	require.Len(t, moved, 1)
	assert.Equal(t, 3.0, moved[0].Ease)
	old := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(bob, w.ID) })
	assert.Empty(t, old)
	entry, active := inTx2(t, s, func(tx *Tx) (StudyEntry, bool, error) { return tx.StudyEntry(bob, dst.ID) })
	assert.True(t, active)
	assert.Equal(t, int64(77), entry.AddedAt)
	_, srcActive := inTx2(t, s, func(tx *Tx) (StudyEntry, bool, error) { return tx.StudyEntry(bob, src.ID) })
	assert.False(t, srcActive)
}

func TestFreeNameCountsUp(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	mkCategory(t, s, bob, "Verbs", "el")
	mkCategory(t, s, bob, "Verbs (2)", "el")

	// act
	name := inTx(t, s, func(tx *Tx) (string, error) { return tx.freeName(bob, "el", "Verbs") })

	// assert
	assert.Equal(t, "Verbs (3)", name)
}

func TestStopSharingGivesLearnersCopiesWithProgress(t *testing.T) {
	for _, how := range []string{"unshare", "delete"} {
		t.Run(how, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)
			c := mkShared(t, s, alice, "Verbs", "el")
			w := mkWord(t, s, alice, c.ID, "μπορώ")
			mkWord(t, s, alice, c.ID, "θέλω")
			require.NoError(t, txErr(s, func(tx *Tx) error { return tx.StudyAdd(bob, c.ID, 50) }))
			putCard(t, s, bob, w.ID, Forward)
			putCard(t, s, carol, w.ID, Forward)
			mkCategory(t, s, carol, "Verbs", "el")
			shared := false

			// act
			require.NoError(t, txErr(s, func(tx *Tx) error {
				if how == "delete" {
					_, err := tx.DeleteCategory(alice, c.ID)
					return err
				}
				_, err := tx.UpdateCategory(alice, c.ID, CategoryPatch{Shared: &shared})
				return err
			}))

			// assert
			bobs := snapshot(t, s, bob, -1)
			require.Len(t, bobs.Categories, 1)
			copied := bobs.Categories[0]
			assert.Equal(t, "Verbs", copied.Name)
			assert.True(t, copied.OwnedBy(bob))
			assert.Len(t, bobs.Words, 2)
			require.Len(t, bobs.Cards, 1)
			assert.Equal(t, 3.0, bobs.Cards[0].Ease)
			require.Len(t, bobs.StudySet, 1)
			assert.Equal(t, StudyEntry{CategoryID: copied.ID, AddedAt: 50, Rev: bobs.StudySet[0].Rev}, bobs.StudySet[0].StudyEntry)
			carols := snapshot(t, s, carol, -1)
			names := []string{}
			for _, row := range carols.Categories {
				names = append(names, row.Name)
			}
			assert.ElementsMatch(t, []string{"Verbs", "Verbs (2)"}, names)
		})
	}
}

func TestCreateCategoryKeepsTheIcon(t *testing.T) {
	// arrange
	s, _ := newStore(t)

	// act
	c := inTx(t, s, func(tx *Tx) (Category, error) { return tx.CreateCategory(alice, "Animals", "el", "elephant") })

	// assert
	assert.Equal(t, new("elephant"), c.Icon)
}

func TestUpdateCategoryIcon(t *testing.T) {
	tests := []struct {
		name string
		icon string
		want *string
	}{
		{name: "another icon", icon: "dog", want: new("dog")},
		{name: "no icon", icon: "", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)
			c := inTx(t, s, func(tx *Tx) (Category, error) { return tx.CreateCategory(alice, "Animals", "el", "elephant") })

			// act
			got := inTx(t, s, func(tx *Tx) (Category, error) { return tx.UpdateCategory(alice, c.ID, CategoryPatch{Icon: &tt.icon}) })

			// assert
			assert.Equal(t, tt.want, got.Icon)
		})
	}
}

func TestCopyOwnCategoryHoldsTheSameWords(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	src := mkCategory(t, s, bob, "Verbs", "el")
	w := mkWord(t, s, bob, src.ID, "μπορώ")
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.StudyAdd(bob, src.ID, 77) }))
	putCard(t, s, bob, w.ID, Forward)
	before := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(bob, w.ID) })

	// act
	dst := inTx(t, s, func(tx *Tx) (Category, error) { return tx.CopyCategory(bob, src.ID) })

	// assert
	assert.Equal(t, src.Name+" (2)", dst.Name)
	assert.True(t, dst.OwnedBy(bob))
	assert.Equal(t, []int64{w.ID}, wordsIn(t, s, dst.ID))
	word := inTx(t, s, func(tx *Tx) (Word, error) { return tx.OwnWord(bob, w.ID) })
	assert.Equal(t, []int64{src.ID, dst.ID}, word.Categories)
	kept := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(bob, w.ID) })
	assert.Equal(t, before, kept)
	_, dstActive := inTx2(t, s, func(tx *Tx) (StudyEntry, bool, error) { return tx.StudyEntry(bob, dst.ID) })
	assert.False(t, dstActive)
	_, srcActive := inTx2(t, s, func(tx *Tx) (StudyEntry, bool, error) { return tx.StudyEntry(bob, src.ID) })
	assert.True(t, srcActive)
}

func TestCopyCategoryKeepsTheIcon(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	src := inTx(t, s, func(tx *Tx) (Category, error) { return tx.CreateCategory(alice, "Animals", "el", "elephant") })
	require.NoError(t, txErr(s, func(tx *Tx) error {
		_, err := tx.UpdateCategory(alice, src.ID, CategoryPatch{Shared: new(true)})
		return err
	}))

	// act
	dst := inTx(t, s, func(tx *Tx) (Category, error) { return tx.CopyCategory(bob, src.ID) })

	// assert
	assert.Equal(t, src.Icon, dst.Icon)
}

func TestUpdateCategoryWithoutIconKeepsIt(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	c := inTx(t, s, func(tx *Tx) (Category, error) { return tx.CreateCategory(alice, "Animals", "el", "elephant") })

	// act
	got := inTx(t, s, func(tx *Tx) (Category, error) {
		return tx.UpdateCategory(alice, c.ID, CategoryPatch{Shared: new(true)})
	})

	// assert
	assert.Equal(t, c.Icon, got.Icon)
}

func TestStopSharingKeepsProgressOnAWordStillShared(t *testing.T) {
	tests := []struct {
		name    string
		studies []string
		copies  int
	}{
		{name: "a learner of the other category gets no copy", studies: []string{"B"}, copies: 0},
		{name: "a learner of both keeps the card and gets a copy with it", studies: []string{"A", "B"}, copies: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)
			a := mkShared(t, s, alice, "A", "el")
			b := mkShared(t, s, alice, "B", "el")
			w := mkWord(t, s, alice, a.ID, "γάτα")
			inTx(t, s, func(tx *Tx) (Word, error) { return tx.CopyWord(alice, w.ID, b.ID) })
			byName := map[string]int64{"A": a.ID, "B": b.ID}
			for _, name := range tt.studies {
				require.NoError(t, txErr(s, func(tx *Tx) error { return tx.StudyAdd(bob, byName[name], 1) }))
			}
			putCard(t, s, bob, w.ID, Forward)

			// act
			inTx(t, s, func(tx *Tx) (Category, error) {
				return tx.UpdateCategory(alice, a.ID, CategoryPatch{Shared: new(false)})
			})

			// assert
			owned := inTx(t, s, func(tx *Tx) ([]int64, error) {
				return tx.int64s("SELECT id FROM categories WHERE owner = ? AND deleted_at IS NULL", bob)
			})
			assert.Len(t, owned, tt.copies)
			orig := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(bob, w.ID) })
			assert.Len(t, orig, 1)
			for _, id := range owned {
				copied := wordsIn(t, s, id)
				require.Len(t, copied, 1)
				cards := inTx(t, s, func(tx *Tx) ([]Card, error) { return tx.Cards(bob, copied[0]) })
				assert.Len(t, cards, 1)
			}
		})
	}
}
