package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aleksey925/recall/internal/db"
	"github.com/aleksey925/recall/internal/srs"
)

const (
	alice = "alice"
	bob   = "bob"
	carol = "carol"
)

var testNow = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time { return c.now }

func newStore(t *testing.T) (*Store, *testClock) {
	t.Helper()
	d, err := db.Open(context.Background(), filepath.Join(t.TempDir(), "recall.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = d.Close(context.Background()) })
	s := New(d)
	clock := &testClock{now: testNow}
	s.now = clock.Now
	return s, clock
}

func inTx[T any](t *testing.T, s *Store, fn func(tx *Tx) (T, error)) T {
	t.Helper()
	var res T
	require.NoError(t, s.Tx(context.Background(), func(tx *Tx) error {
		var err error
		res, err = fn(tx)
		return err
	}))
	return res
}

func txErr(s *Store, fn func(tx *Tx) error) error {
	return s.Tx(context.Background(), fn)
}

func mkCategory(t *testing.T, s *Store, user, name, lang string) Category {
	t.Helper()
	return inTx(t, s, func(tx *Tx) (Category, error) { return tx.CreateCategory(user, name, lang, "") })
}

func mkBase(t *testing.T, s *Store, name, lang string) Category {
	t.Helper()
	key := lang + "/ru/" + name + ".csv"
	return inTx(t, s, func(tx *Tx) (Category, error) {
		c, err := tx.insertCategory(nil, name, lang, nil, &key, nil)
		if err == nil {
			_, err = tx.exec("UPDATE categories SET translation_lang = 'ru' WHERE id = ?", c.ID)
		}
		return c, err
	})
}

func speak(t *testing.T, s *Store, user, lang string) {
	t.Helper()
	inTx(t, s, func(tx *Tx) (Settings, error) { return tx.UpdateSettings(user, SettingsPatch{NativeLang: &lang}) })
}

func mkWord(t *testing.T, s *Store, user string, categoryID int64, term string) Word {
	t.Helper()
	return inTx(t, s, func(tx *Tx) (Word, error) {
		return tx.CreateWord(user, []int64{categoryID}, WordFields{Term: term, Translation: term + "-tr"}, false)
	})
}

func review(ease float64, due int64) Card {
	return Card{State: srs.StateReview, Ease: ease, DueAt: &due, Reps: 1}
}

func putCard(t *testing.T, s *Store, user string, wordID int64, direction string) {
	t.Helper()
	c := review(3, testNow.Unix()+3*86400)
	c.WordID, c.Direction = wordID, direction
	require.NoError(t, txErr(s, func(tx *Tx) error { return tx.PutCard(user, c) }))
}

func TestRevGrowsByOnePerTransaction(t *testing.T) {
	// arrange
	s, _ := newStore(t)

	// act
	revs := make([]int64, 0, 3)
	for range 3 {
		revs = append(revs, inTx(t, s, func(tx *Tx) (int64, error) { return tx.rev, nil }))
	}

	// assert
	assert.Equal(t, []int64{1, 2, 3}, revs)
}

func TestRolledBackTransactionSpendsNoRev(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	boom := errors.New("boom")

	// act
	err := txErr(s, func(tx *Tx) error {
		if _, createErr := tx.CreateCategory(alice, "Verbs", "el", ""); createErr != nil {
			return createErr
		}
		return boom
	})
	next := inTx(t, s, func(tx *Tx) (int64, error) { return tx.rev, nil })

	// assert
	require.ErrorIs(t, err, boom)
	assert.Equal(t, int64(1), next)
	snap, snapErr := s.Snapshot(context.Background(), alice, -1)
	require.NoError(t, snapErr)
	assert.Empty(t, snap.Categories)
}

func TestRowsCarryTheRevOfTheirTransaction(t *testing.T) {
	// arrange
	s, _ := newStore(t)

	// act
	var rev int64
	var created Category
	require.NoError(t, txErr(s, func(tx *Tx) error {
		rev = tx.rev
		var err error
		created, err = tx.CreateCategory(alice, "Verbs", "el", "")
		return err
	}))

	// assert
	assert.Equal(t, rev, created.Rev)
}

func wordsIn(t *testing.T, s *Store, categoryID int64) []int64 {
	t.Helper()
	return inTx(t, s, func(tx *Tx) ([]int64, error) {
		return tx.int64s("SELECT word_id FROM word_categories WHERE category_id = ? ORDER BY word_id", categoryID)
	})
}
