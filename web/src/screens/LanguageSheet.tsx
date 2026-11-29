import { Check, MagnifyingGlass } from '@phosphor-icons/react';
import { useEffect, useState } from 'react';

import { browserLanguages, cleanLang, type Language, language, searchLanguages } from '../langs';
import { useLocal } from '../offline/hooks';
import { LangChip, SheetHeader } from '../shell/Bits';
import { Group, Row } from '../shell/List';
import { Sheet } from '../shell/Sheet';
import ui from '../shell/ui.module.css';

import s from './language.module.css';

interface Props {
  open: boolean;
  onClose: () => void;
  value: string;
  onPick: (code: string) => void;
  testId?: string;
}

const maxSuggested = 5;

export function useSuggestedLanguages(value: string): string[] {
  const state = useLocal();
  const inUse = [state.settings.native_lang, ...[...state.categories.values()].map((c) => c.lang)];
  return [...new Set([value, ...browserLanguages(), ...inUse])].filter((code) => code !== '').slice(0, maxSuggested);
}

export function LanguageRow({ lang, selected, onPick, testId }: { lang: Language; selected: boolean; onPick: () => void; testId?: string }) {
  return (
    <Row
      icon={<LangChip lang={lang.code} neutral={!selected} />}
      hint={lang.endonym === '' ? undefined : lang.endonym}
      onClick={onPick}
      end={selected ? <Check size={20} className={ui.check} /> : undefined}
      testId={testId ?? `lang-${lang.code}`}
    >
      {lang.name}
    </Row>
  );
}

export function LanguageSheet({ open, onClose, value, onPick, testId = 'lang-sheet' }: Props) {
  const [query, setQuery] = useState('');
  const [other, setOther] = useState('');
  const suggested = useSuggestedLanguages(value);

  useEffect(() => {
    if (open) {
      setQuery('');
      setOther('');
    }
  }, [open]);

  const pick = (code: string) => {
    onPick(code);
    onClose();
  };
  const searching = query.trim() !== '';
  const found = searchLanguages(query).filter((l) => searching || !suggested.includes(l.code));
  const otherCode = other.trim() === '' ? null : cleanLang(other);
  const row = (lang: Language) => <LanguageRow key={lang.code} lang={lang} selected={lang.code === value} onPick={() => pick(lang.code)} />;

  return (
    <Sheet open={open} onClose={onClose} plain testId={testId}>
      <SheetHeader title="Language" onClose={onClose} />
      <label className={`${ui.search} ${s.search}`}>
        <MagnifyingGlass size={20} />
        <input
          className={s.searchInput}
          value={query}
          placeholder="Search languages"
          aria-label="Search languages"
          autoCapitalize="none"
          autoCorrect="off"
          spellCheck={false}
          enterKeyHint="search"
          onChange={(e) => setQuery(e.target.value)}
          data-testid="lang-search"
        />
      </label>
      {!searching && suggested.length > 0 && <Group label="Suggested">{suggested.map((code) => row(language(code)))}</Group>}
      {found.length > 0 && <Group label={searching ? undefined : 'All languages'}>{found.map(row)}</Group>}
      {found.length === 0 && <p className={s.none}>No languages found</p>}
      <Group label="Other code">
        <input
          className={ui.input}
          value={other}
          placeholder="Language code, like pt-BR"
          aria-label="Language code"
          autoCapitalize="none"
          autoCorrect="off"
          spellCheck={false}
          onChange={(e) => setOther(e.target.value)}
          data-testid="lang-other-input"
        />
        {otherCode !== null && <LanguageRow lang={language(otherCode)} selected={otherCode === value} onPick={() => pick(otherCode)} testId="lang-other" />}
      </Group>
      <p className={ui.hint}>Any language code (BCP 47) works. The name comes from your browser.</p>
    </Sheet>
  );
}
