import { Check } from '@phosphor-icons/react';
import { type ReactNode, useEffect, useState, useSyncExternalStore } from 'react';

import { withFreshCsrf } from '../api/client';
import type { Settings as SettingsData } from '../api/types';
import { mutate } from '../api/vocab';
import { langName } from '../langs';
import { useLocal, useOnline, useSession, useSettings } from '../offline/hooks';
import { BackHeader, OfflineNote, Switch } from '../shell/Bits';
import { errorText } from '../shell/errors';
import { Group, Row } from '../shell/List';
import { Sheet } from '../shell/Sheet';
import { useToast } from '../shell/Toast';
import ui from '../shell/ui.module.css';
import { t } from '../strings';
import { setThemeChoice, subscribeTheme, type ThemeChoice, themeChoice } from '../theme';
import { speech } from '../tts/speech';

import { LanguageSheet } from './LanguageSheet';
import s from './settings.module.css';

interface Choice<T> {
  value: T;
  label: string;
}

const themeOptions: Choice<ThemeChoice>[] = [
  { value: 'auto', label: 'Auto (match system)' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
];
const sideOptions: Choice<SettingsData['new_side_first']>[] = [
  { value: 'target', label: 'Target language' },
  { value: 'native', label: 'Native language' },
];
const reviewOptions: Choice<boolean>[] = [
  { value: true, label: 'Both directions (twice as many cards)' },
  { value: false, label: 'Target → native only' },
];
const goalOptions: Choice<number>[] = [5, 10, 15, 20, 25, 30, 35, 40, 45, 50].map((n) => ({ value: n, label: String(n) }));
const masteredOptions: Choice<number>[] = [30, 60, 90, 180].map((n) => ({ value: n, label: `${n} days` }));

function useThemeChoice(): ThemeChoice {
  return useSyncExternalStore(subscribeTheme, themeChoice);
}

type Open = 'native' | 'theme' | 'side' | 'review' | 'goal' | 'mastered' | null;

export function Settings() {
  const session = useSession();
  const settings = useSettings();
  const state = useLocal();
  const online = useOnline();
  const toast = useToast();
  const theme = useThemeChoice();
  const [open, setOpen] = useState<Open>(null);
  const [rate, setRate] = useState(settings.speech_rate);
  const [missingVoices, setMissingVoices] = useState<string[]>([]);

  useEffect(() => setRate(settings.speech_rate), [settings.speech_rate]);
  useEffect(() => {
    const langs = [...new Set([...state.study.keys()].map((id) => state.categories.get(id)?.lang).filter((l): l is string => l !== undefined))];
    void Promise.all(langs.map(async (lang) => ((await speech.canSpeak(lang)) ? null : lang))).then((res) =>
      setMissingVoices(res.filter((l): l is string => l !== null)),
    );
  }, [state.study, state.categories]);

  const save = async (patch: Partial<SettingsData>) => {
    setOpen(null);
    try {
      await withFreshCsrf(() => mutate(session, 'PATCH', '/api/settings', patch));
    } catch (err) {
      toast(errorText(err));
    }
  };

  const picker = <T,>(key: Open, options: Choice<T>[], value: T, onPick: (v: T) => void, testId: string): ReactNode => (
    <Sheet open={open === key} onClose={() => setOpen(null)} testId={`${testId}-sheet`}>
      <Group>
        {options.map((o) => (
          <Row
            key={String(o.value)}
            onClick={() => onPick(o.value)}
            end={o.value === value ? <Check size={20} className={ui.check} /> : undefined}
            testId={`${testId}-${String(o.value)}`}
          >
            {o.label}
          </Row>
        ))}
      </Group>
    </Sheet>
  );
  const value = (text: string) => <span className={ui.value}>{text}</span>;

  return (
    <>
      <BackHeader title={<span>{t.screens.settings}</span>} fallback="/menu" />
      {!online && <OfflineNote text="Settings other than the theme are saved online." />}
      <Group label="Languages">
        <Row
          hint={value(settings.native_lang === '' ? 'Not set' : langName(settings.native_lang))}
          onClick={() => setOpen('native')}
          disabled={!online}
          testId="settings-native"
        >
          I speak
        </Row>
      </Group>
      <Group label="Appearance">
        <Row hint={value(themeOptions.find((o) => o.value === theme)?.label ?? '')} onClick={() => setOpen('theme')} testId="settings-theme">
          Theme
        </Row>
      </Group>
      <Group label="Learning">
        <Row hint={value(sideOptions.find((o) => o.value === settings.new_side_first)?.label ?? '')} onClick={() => setOpen('side')} disabled={!online}>
          Show new words first in
        </Row>
        <Row hint={value(reviewOptions.find((o) => o.value === settings.review_both_ways)?.label ?? '')} onClick={() => setOpen('review')} disabled={!online}>
          Review mode
        </Row>
        <Row hint={value(String(settings.daily_goal))} onClick={() => setOpen('goal')} disabled={!online} testId="settings-goal">
          Daily goal (new words)
        </Row>
        <Row hint={value(`${settings.mastered_days} days`)} onClick={() => setOpen('mastered')} disabled={!online}>
          Interval to become “Mastered”
        </Row>
        <Row
          end={<Switch checked={settings.show_transcription} onChange={(v) => void save({ show_transcription: v })} disabled={!online} label="Show transcription" />}
        >
          Show transcription
        </Row>
      </Group>
      <Group label="Pronunciation">
        <Row
          end={<Switch checked={settings.auto_pronounce} onChange={(v) => void save({ auto_pronounce: v })} disabled={!online} label="Auto-pronounce words" />}
        >
          Auto-pronounce words
        </Row>
        <div className={s.rate}>
          <div className={s.rateTop}>
            <span>Speech rate</span>
            <span className={ui.value}>{rate.toFixed(1)}×</span>
          </div>
          <input
            type="range"
            min={0.5}
            max={1.5}
            step={0.1}
            value={rate}
            disabled={!online}
            className={s.slider}
            aria-label="Speech rate"
            onChange={(e) => setRate(Number(e.target.value))}
            onPointerUp={() => rate !== settings.speech_rate && void save({ speech_rate: Math.round(rate * 10) / 10 })}
            onKeyUp={() => rate !== settings.speech_rate && void save({ speech_rate: Math.round(rate * 10) / 10 })}
          />
        </div>
      </Group>
      {missingVoices.length > 0 && (
        <p className={ui.hint}>
          No voice for {missingVoices.map(langName).join(', ')} on this device. On iPhone add one in Settings → Accessibility → Spoken
          Content → Voices, then reopen the app.
        </p>
      )}
      <LanguageSheet
        open={open === 'native'}
        onClose={() => setOpen(null)}
        value={settings.native_lang}
        onPick={(v) => v !== settings.native_lang && void save({ native_lang: v })}
        testId="native-sheet"
      />
      {picker('theme', themeOptions, theme, (v) => {
        setThemeChoice(v);
        setOpen(null);
      }, 'theme')}
      {picker('side', sideOptions, settings.new_side_first, (v) => void save({ new_side_first: v }), 'side')}
      {picker('review', reviewOptions, settings.review_both_ways, (v) => void save({ review_both_ways: v }), 'review')}
      {picker('goal', goalOptions, settings.daily_goal, (v) => void save({ daily_goal: v }), 'goal')}
      {picker('mastered', masteredOptions, settings.mastered_days, (v) => void save({ mastered_days: v }), 'mastered')}
    </>
  );
}
