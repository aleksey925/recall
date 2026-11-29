import { Plus } from '@phosphor-icons/react';
import { useState } from 'react';

import type { Settings } from '../api/types';
import { mutate } from '../api/vocab';
import { browserLanguages, language } from '../langs';
import { SessionGuard } from '../offline/Guard';
import { useSession } from '../offline/hooks';
import { errorText } from '../shell/errors';
import { Group, Row } from '../shell/List';
import shell from '../shell/shell.module.css';
import ui from '../shell/ui.module.css';

import s from './language.module.css';
import { LanguageRow, LanguageSheet } from './LanguageSheet';

const shown = 3;

export function FirstLanguage() {
  const session = useSession();
  const [choice, setChoice] = useState(() => browserLanguages()[0] ?? 'en');
  const [more, setMore] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const options = [...new Set([choice, ...browserLanguages(), 'en'])].slice(0, shown);

  const save = async () => {
    setBusy(true);
    setError('');
    try {
      const patch: Partial<Settings> = { native_lang: choice };
      await mutate(session, 'PATCH', '/api/settings', patch);
    } catch (err) {
      setError(errorText(err));
      setBusy(false);
    }
  };

  return (
    <div className={shell.column}>
      <SessionGuard />
      <main className={`${shell.full} ${s.first}`} data-testid="first-language">
        <h1 className={s.firstTitle}>What language do you speak?</h1>
        <p className={ui.hint}>Translations, built-in categories and AI fill-in use it. You can change it in Settings.</p>
        <Group>
          {options.map((code) => (
            <LanguageRow key={code} lang={language(code)} selected={code === choice} onPick={() => setChoice(code)} />
          ))}
          <Row icon={<Plus size={24} className={ui.check} />} onClick={() => setMore(true)} testId="first-language-more">
            Other language…
          </Row>
        </Group>
        {error !== '' && <p className={ui.error}>{error}</p>}
        <button type="button" className={s.continue} disabled={busy} onClick={() => void save()} data-testid="first-language-continue">
          Continue
        </button>
      </main>
      <LanguageSheet open={more} onClose={() => setMore(false)} value={choice} onPick={setChoice} />
    </div>
  );
}
