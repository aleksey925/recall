package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSettingsDefaultsBeforeTheFirstSignIn(t *testing.T) {
	// arrange
	s, _ := newStore(t)

	// act
	got, err := s.Settings(context.Background(), alice)

	// assert
	require.NoError(t, err)
	assert.Equal(t, DefaultSettings, got)
}

func TestUpdateSettings(t *testing.T) {
	// arrange
	s, _ := newStore(t)
	patch := SettingsPatch{DailyGoal: new(20), MasteredDays: new(90), SpeechRate: new(1.2), NativeLang: new("EN"),
		NewSideFirst: new("native"), ReviewBothWays: new(false), ShowTranscription: new(false), AutoPronounce: new(true)}

	// act
	got := inTx(t, s, func(tx *Tx) (Settings, error) { return tx.UpdateSettings(alice, patch) })

	// assert
	assert.Equal(t, Settings{NativeLang: "en", NewSideFirst: "native", DailyGoal: 20, MasteredDays: 90, SpeechRate: 1.2,
		AutoPronounce: true, Rev: got.Rev}, got)
	other, err := s.Settings(context.Background(), bob)
	require.NoError(t, err)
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
		{name: "language", patch: SettingsPatch{NativeLang: new("???")}, field: "native_lang"},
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
