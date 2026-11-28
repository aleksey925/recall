import { Play } from '@phosphor-icons/react';
import type { ReactNode } from 'react';

import type { Example } from '../api/types';
import { useSettings } from '../offline/hooks';
import { speech } from '../tts/speech';
import { useCanSpeak } from '../tts/useVoices';

import w from './word.module.css';

export function marked(text: string): ReactNode[] {
  return text.split('#').map((part, i) => (i % 2 === 1 ? <mark key={i}>{part}</mark> : part));
}

export function Examples({ examples, lang }: { examples: readonly Example[]; lang: string }) {
  const settings = useSettings();
  const canSpeak = useCanSpeak(lang);
  if (examples.length === 0) {
    return null;
  }
  return (
    <div className={w.examples}>
      {examples.map((ex, i) => (
        <div key={i} className={w.example}>
          <div className={w.exampleBody}>
            <div>{marked(ex.text)}</div>
            {ex.translation !== '' && <div className={w.exampleTranslation}>{marked(ex.translation)}</div>}
          </div>
          <button type="button" className={w.examplePlay} aria-label="Listen" disabled={!canSpeak} onClick={() => void speech.speak(ex.text, lang, settings.speech_rate)}>
            <Play size={18} />
          </button>
        </div>
      ))}
    </div>
  );
}
