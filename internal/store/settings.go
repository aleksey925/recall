package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"slices"
)

type Settings struct {
	NativeLang        string  `json:"native_lang"`
	NewSideFirst      string  `json:"new_side_first"`
	ReviewBothWays    bool    `json:"review_both_ways"`
	DailyGoal         int     `json:"daily_goal"`
	MasteredDays      int     `json:"mastered_days"`
	ShowTranscription bool    `json:"show_transcription"`
	AutoPronounce     bool    `json:"auto_pronounce"`
	SpeechRate        float64 `json:"speech_rate"`
	Rev               int64   `json:"rev"`
}

type SettingsPatch struct {
	NativeLang        *string  `json:"native_lang"`
	NewSideFirst      *string  `json:"new_side_first"`
	ReviewBothWays    *bool    `json:"review_both_ways"`
	DailyGoal         *int     `json:"daily_goal"`
	MasteredDays      *int     `json:"mastered_days"`
	ShowTranscription *bool    `json:"show_transcription"`
	AutoPronounce     *bool    `json:"auto_pronounce"`
	SpeechRate        *float64 `json:"speech_rate"`
}

var DefaultSettings = Settings{
	NewSideFirst: "target", ReviewBothWays: true, DailyGoal: 10, MasteredDays: 60,
	ShowTranscription: true, SpeechRate: 1.0,
}

var masteredChoices = []int{30, 60, 90, 180}

const settingsColumns = "native_lang, new_side_first, review_both_ways, daily_goal, mastered_days, show_transcription, " +
	"auto_pronounce, speech_rate, rev"

func scanSettings(row scanner) (Settings, error) {
	var s Settings
	err := row.Scan(&s.NativeLang, &s.NewSideFirst, &s.ReviewBothWays, &s.DailyGoal, &s.MasteredDays,
		&s.ShowTranscription, &s.AutoPronounce, &s.SpeechRate, &s.Rev)
	return s, err
}

func (tx *Tx) Settings(user string) (Settings, error) {
	return readSettings(tx.queryRow("SELECT "+settingsColumns+" FROM user_settings WHERE user_name = ?", user))
}

func (s *Store) Settings(ctx context.Context, user string) (Settings, error) {
	var res Settings
	err := s.view(ctx, func(tx *Tx) error {
		var err error
		res, err = tx.Settings(user)
		return err
	})
	return res, err
}

func readSettings(row scanner) (Settings, error) {
	res, err := scanSettings(row)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultSettings, nil
	}
	if err != nil {
		return Settings{}, fmt.Errorf("read settings: %w", err)
	}
	return res, nil
}

func (tx *Tx) EnsureSettings(user string) error {
	if _, err := tx.exec("INSERT INTO user_settings (user_name, rev) VALUES (?, ?) ON CONFLICT (user_name) DO NOTHING",
		user, tx.rev); err != nil {
		return fmt.Errorf("create settings: %w", err)
	}
	return nil
}

func (tx *Tx) UpdateSettings(user string, patch SettingsPatch) (Settings, error) {
	if err := tx.EnsureSettings(user); err != nil {
		return Settings{}, err
	}
	before, err := tx.Settings(user)
	if err != nil {
		return Settings{}, err
	}
	cur, err := applySettings(before, patch)
	if err != nil {
		return Settings{}, err
	}
	if cur.ReviewBothWays && !before.ReviewBothWays {
		if addErr := tx.addReverseCards(user); addErr != nil {
			return Settings{}, addErr
		}
	}
	if _, err = tx.exec(`UPDATE user_settings SET native_lang = ?, new_side_first = ?, review_both_ways = ?, daily_goal = ?,
		mastered_days = ?, show_transcription = ?, auto_pronounce = ?, speech_rate = ?, rev = ? WHERE user_name = ?`,
		cur.NativeLang, cur.NewSideFirst, cur.ReviewBothWays, cur.DailyGoal, cur.MasteredDays, cur.ShowTranscription,
		cur.AutoPronounce, cur.SpeechRate, tx.rev, user); err != nil {
		return Settings{}, err
	}
	if cur.NativeLang != before.NativeLang {
		if _, err = tx.SeedLibrary(user); err != nil {
			return Settings{}, err
		}
	}
	return tx.Settings(user)
}

func applySettings(cur Settings, p SettingsPatch) (Settings, error) {
	cur, err := applyChoices(cur, p)
	if err != nil {
		return cur, err
	}
	if p.ReviewBothWays != nil {
		cur.ReviewBothWays = *p.ReviewBothWays
	}
	if p.ShowTranscription != nil {
		cur.ShowTranscription = *p.ShowTranscription
	}
	if p.AutoPronounce != nil {
		cur.AutoPronounce = *p.AutoPronounce
	}
	return cur, nil
}

func applyChoices(cur Settings, p SettingsPatch) (Settings, error) {
	if p.NativeLang != nil {
		lang, err := CleanLang(*p.NativeLang)
		if err != nil {
			return cur, invalid("native_lang", "is not a BCP-47 language code")
		}
		cur.NativeLang = lang
	}
	if p.NewSideFirst != nil {
		if *p.NewSideFirst != "target" && *p.NewSideFirst != "native" {
			return cur, invalid("new_side_first", "must be target or native")
		}
		cur.NewSideFirst = *p.NewSideFirst
	}
	if p.DailyGoal != nil {
		if *p.DailyGoal < 5 || *p.DailyGoal > 50 {
			return cur, invalid("daily_goal", "must be from 5 to 50")
		}
		cur.DailyGoal = *p.DailyGoal
	}
	if p.MasteredDays != nil {
		if !slices.Contains(masteredChoices, *p.MasteredDays) {
			return cur, invalid("mastered_days", "must be 30, 60, 90 or 180")
		}
		cur.MasteredDays = *p.MasteredDays
	}
	if p.SpeechRate != nil {
		rate := math.Round(*p.SpeechRate*10) / 10
		if rate < 0.5 || rate > 1.5 || math.Abs(rate-*p.SpeechRate) > 1e-9 {
			return cur, invalid("speech_rate", "must be from 0.5 to 1.5 in steps of 0.1")
		}
		cur.SpeechRate = rate
	}
	return cur, nil
}
