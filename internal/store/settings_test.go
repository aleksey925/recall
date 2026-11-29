package store

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aleksey925/recall/internal/srs"
)

func TestSettingsDefaultsBeforeTheFirstSignIn(t *testing.T) {
	// arrange
	s, _ := newStore(t)

	// act
	got := inTx(t, s, func(tx *Tx) (Settings, error) { return tx.Settings(alice) })

	// assert
	assert.Equal(t, DefaultSettings, got)
}

func TestUpdateSettings(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	patch := SettingsPatch{NativeLang: new("pt-br"), DailyGoal: new(20), MasteredDays: new(90), SpeechRate: new(1.2),
		NewSideFirst: new("native"), ReviewBothWays: new(false), ShowTranscription: new(false), AutoPronounce: new(true)}

	// act
	got := inTx(t, s, func(tx *Tx) (Settings, error) { return tx.UpdateSettings(alice, patch) })

	// assert
	assert.Equal(t, Settings{NativeLang: "pt-BR", NewSideFirst: "native", DailyGoal: 20, MasteredDays: 90, SpeechRate: 1.2,
		AutoPronounce: true, Rev: got.Rev}, got)
	other := inTx(t, s, func(tx *Tx) (Settings, error) { return tx.Settings(bob) })
	assert.Equal(t, DefaultSettings, other)
}

func TestUpdateSettingsValidates(t *testing.T) {
	tests := []struct {
		name  string
		patch SettingsPatch
		field string
	}{
		{name: "goal too small", patch: SettingsPatch{DailyGoal: new(4)}, field: "daily_goal"},
		{name: "goal too big", patch: SettingsPatch{DailyGoal: new(51)}, field: "daily_goal"},
		{name: "mastered days", patch: SettingsPatch{MasteredDays: new(45)}, field: "mastered_days"},
		{name: "speech rate too slow", patch: SettingsPatch{SpeechRate: new(0.4)}, field: "speech_rate"},
		{name: "speech rate off the step", patch: SettingsPatch{SpeechRate: new(1.05)}, field: "speech_rate"},
		{name: "side", patch: SettingsPatch{NewSideFirst: new("both")}, field: "new_side_first"},
		{name: "native language", patch: SettingsPatch{NativeLang: new("not a language")}, field: "native_lang"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)

			// act
			err := txErr(s, func(tx *Tx) error { _, updErr := tx.UpdateSettings(alice, tt.patch); return updErr })

			// assert
			var verr *ValidationError
			require.ErrorAs(t, err, &verr)
			assert.Equal(t, tt.field, verr.Field)
		})
	}
}

func cardsOf(t *testing.T, s *Store, user string, wordIDs ...int64) map[int64][]Card {
	t.Helper()
	return inTx(t, s, func(tx *Tx) (map[int64][]Card, error) {
		res := map[int64][]Card{}
		for _, id := range wordIDs {
			list, err := tx.Cards(user, id)
			if err != nil {
				return nil, err
			}
			res[id] = list
		}
		return res, nil
	})
}

func TestTurningOnBothWaysAddsReverseCards(t *testing.T) {
	// arrange
	s, clock := newStore(t)
	cat := mkCategory(t, s, alice, "Verbs", "el")
	reviewed := mkWord(t, s, alice, cat.ID, "reviewed")
	justLearned := mkWord(t, s, alice, cat.ID, "just learned")
	mastered := mkWord(t, s, alice, cat.ID, "mastered")
	withReverse := mkWord(t, s, alice, cat.ID, "with reverse")
	withDeletedReverse := mkWord(t, s, alice, cat.ID, "with deleted reverse")
	queued := mkWord(t, s, alice, cat.ID, "queued")
	deleted := mkWord(t, s, alice, cat.ID, "deleted")
	inTx(t, s, func(tx *Tx) (Settings, error) {
		return tx.UpdateSettings(alice, SettingsPatch{ReviewBothWays: new(false)})
	})
	for _, id := range []int64{reviewed.ID, withReverse.ID, withDeletedReverse.ID, deleted.ID} {
		putCard(t, s, alice, id, srs.Forward)
	}
	putCard(t, s, alice, withReverse.ID, srs.Reverse)
	require.NoError(t, txErr(s, func(tx *Tx) error {
		if err := tx.PutCard(alice, Card{WordID: withDeletedReverse.ID, Direction: srs.Reverse, State: srs.StateReview,
			Priority: 5, DueAt: new(testNow.Unix()), Ease: 1.75, Reps: 2, Lapses: 3, LastReview: new(testNow.Unix()),
			LearnedAt: new(testNow.Unix())}); err != nil {
			return err
		}
		if err := tx.DeleteCard(alice, deleted.ID, srs.Forward); err != nil {
			return err
		}
		if err := tx.PutCard(alice, Card{WordID: justLearned.ID, Direction: srs.Forward,
			State: srs.StateReview, DueAt: new(testNow.Unix()), Ease: srs.EaseStart}); err != nil {
			return err
		}
		if err := tx.PutCard(alice, Card{WordID: mastered.ID, Direction: srs.Forward,
			State: srs.StateMastered, Ease: srs.EaseStart, Reps: 6}); err != nil {
			return err
		}
		if err := tx.PutCard(alice, Card{WordID: queued.ID, Direction: srs.Forward,
			State: srs.StateQueued, Ease: srs.EaseStart}); err != nil {
			return err
		}
		return tx.DeleteCard(alice, withDeletedReverse.ID, srs.Reverse)
	}))
	ids := []int64{reviewed.ID, justLearned.ID, mastered.ID, withReverse.ID, withDeletedReverse.ID, queued.ID, deleted.ID}
	before := cardsOf(t, s, alice, ids...)
	clock.now = testNow.Add(time.Hour)
	now := clock.now.Unix()

	// act
	got := inTx(t, s, func(tx *Tx) (Settings, error) {
		return tx.UpdateSettings(alice, SettingsPatch{ReviewBothWays: new(true)})
	})

	// assert
	added := func(wordID int64) Card {
		return Card{WordID: wordID, Direction: srs.Reverse, State: srs.StateReview, DueAt: &now,
			Ease: srs.EaseStart, UpdatedAt: now, Rev: got.Rev}
	}
	want := map[int64][]Card{
		reviewed.ID:           append(before[reviewed.ID], added(reviewed.ID)),
		justLearned.ID:        before[justLearned.ID],
		mastered.ID:           before[mastered.ID],
		withReverse.ID:        before[withReverse.ID],
		withDeletedReverse.ID: append(before[withDeletedReverse.ID], added(withDeletedReverse.ID)),
		queued.ID:             before[queued.ID],
		deleted.ID:            before[deleted.ID],
	}
	assert.Equal(t, want, cardsOf(t, s, alice, ids...))
}

func TestBothWaysAddsReverseCardsOnlyWhenTurnedOn(t *testing.T) {
	tests := []struct {
		name  string
		off   bool
		patch SettingsPatch
	}{
		{name: "already on", patch: SettingsPatch{ReviewBothWays: new(true)}},
		{name: "another setting while on", patch: SettingsPatch{DailyGoal: new(20)}},
		{name: "another setting while off", off: true, patch: SettingsPatch{DailyGoal: new(20)}},
		{name: "turned off", patch: SettingsPatch{ReviewBothWays: new(false)}},
		{name: "kept off", off: true, patch: SettingsPatch{ReviewBothWays: new(false)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			s, _ := newStore(t)
			cat := mkCategory(t, s, alice, "Verbs", "el")
			w := mkWord(t, s, alice, cat.ID, "word")
			if tt.off {
				inTx(t, s, func(tx *Tx) (Settings, error) {
					return tx.UpdateSettings(alice, SettingsPatch{ReviewBothWays: new(false)})
				})
			}
			putCard(t, s, alice, w.ID, srs.Forward)
			before := cardsOf(t, s, alice, w.ID)

			// act
			inTx(t, s, func(tx *Tx) (Settings, error) { return tx.UpdateSettings(alice, tt.patch) })

			// assert
			assert.Equal(t, before, cardsOf(t, s, alice, w.ID))
		})
	}
}

func TestTurningOnBothWaysLeavesOtherUsers(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	cat := mkCategory(t, s, bob, "Verbs", "el")
	w := mkWord(t, s, bob, cat.ID, "word")
	inTx(t, s, func(tx *Tx) (Settings, error) {
		return tx.UpdateSettings(alice, SettingsPatch{ReviewBothWays: new(false)})
	})
	putCard(t, s, bob, w.ID, srs.Forward)
	before := cardsOf(t, s, bob, w.ID)

	// act
	inTx(t, s, func(tx *Tx) (Settings, error) {
		return tx.UpdateSettings(alice, SettingsPatch{ReviewBothWays: new(true)})
	})

	// assert
	assert.Equal(t, before, cardsOf(t, s, bob, w.ID))
}
