import { MagnifyingGlass, Plus, X, XCircle } from '@phosphor-icons/react';
import { useEffect, useMemo, useRef, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router';

import { IconMark } from '../icons/IconTile';
import type { LocalCopy } from '../offline/copy';
import { categoriesOf, categoryNames } from '../learn/categories';
import { wordStatus } from '../learn/status';
import { useLocal, useOnline, useSession } from '../offline/hooks';
import { chip, type Hit, maxQuery, SearchIndex } from '../search/search';
import { Group, WordRow } from '../shell/List';
import { useBack, useSwipeAction } from '../shell/nav';
import ui from '../shell/ui.module.css';
import { speech } from '../tts/speech';
import { useVoices } from '../tts/useVoices';

import s from './search.module.css';
import { WordMenu } from './WordMenu';

const searchDelay = 150;
const indexes = new WeakMap<LocalCopy, SearchIndex>();

function useIndex(): SearchIndex {
  const session = useSession();
  const state = useLocal();
  return useMemo(() => {
    let idx = indexes.get(session.copy);
    if (idx === undefined) {
      idx = new SearchIndex();
      indexes.set(session.copy, idx);
    }
    idx.update(
      [...state.words.values()].filter((w) => w.categories.some((id) => state.categories.has(id))),
      (w) => w.owner === session.user,
    );
    return idx;
  }, [state.version, session]);
}

export function Search() {
  const state = useLocal();
  const online = useOnline();
  const navigate = useNavigate();
  const leave = useBack('/vocabulary');
  useSwipeAction(leave);
  const [params, setParams] = useSearchParams();
  const [text, setText] = useState(params.get('q') ?? '');
  const [query, setQuery] = useState(text);
  const [menu, setMenu] = useState<number | null>(null);
  const input = useRef<HTMLInputElement>(null);
  const idx = useIndex();
  const voices = useVoices([...state.categories.values()].map((c) => c.lang));

  useEffect(() => {
    const timer = setTimeout(() => {
      setQuery(text);
      setParams(text === '' ? {} : { q: text }, { replace: true });
    }, searchDelay);
    return () => clearTimeout(timer);
  }, [text]);

  const hits = useMemo(() => idx.search(query), [idx, query]);
  const best = hits.filter((h) => h.rank <= 2);
  const close = hits.filter((h) => h.rank > 2);

  const row = (hit: Hit) => {
    const category = categoriesOf(hit.word, state.categories)[0];
    const status = wordStatus(hit.word, state.cards, state.settings);
    const label = chip(hit);
    return (
      <WordRow
        key={hit.word.id}
        color={status.color}
        meta={
          <>
            {category !== undefined && <IconMark icon={category.icon} name={category.name} />}
            {categoryNames(hit.word, state.categories)}
          </>
        }
        term={hit.word.term}
        translation={hit.word.translation}
        end={
          label !== null && (
            <span className={hit.rank === 2 ? `${s.chip} ${s.chipGreen}` : hit.rank === 3 ? `${s.chip} ${s.chipAccent}` : s.chip} data-testid="search-chip">
              {label}
            </span>
          )
        }
        canPlay={voices.has(hit.word.lang)}
        onOpen={() => navigate(`/words/${hit.word.id}/edit`)}
        onMenu={() => setMenu(hit.word.id)}
        onPlay={() => void speech.speak(hit.word.term, hit.word.lang, state.settings.speech_rate)}
        testId="search-hit"
      />
    );
  };

  return (
    <div>
      <div className={s.top}>
        <label className={s.field}>
          <MagnifyingGlass size={22} />
          <input
            ref={input}
            className={s.input}
            value={text}
            maxLength={maxQuery}
            autoFocus
            placeholder="Search words…"
            aria-label="Search words"
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            enterKeyHint="search"
            onChange={(e) => setText(e.target.value)}
            data-testid="search-input"
          />
          {text !== '' && (
            <button type="button" className={s.clear} aria-label="Clear" onClick={() => {
              setText('');
              input.current?.focus();
            }}>
              <XCircle size={24} weight="fill" />
            </button>
          )}
        </label>
        <button type="button" className={s.close} aria-label="Close search" onClick={leave} data-testid="search-close">
          <X size={26} />
        </button>
      </div>
      {query.trim() === '' && <p className={s.hint}>Fuzzy search across all categories - ignores accents, case and small typos.</p>}
      {query.trim() !== '' && hits.length === 0 && (
        <div className={s.empty} data-testid="search-empty">
          <MagnifyingGlass size={56} className={s.emptyIcon} />
          <h2>Nothing found</h2>
          <p>No close matches either. Add it as a new word?</p>
          <button type="button" className={s.add} disabled={!online} onClick={() => navigate(`/words/new?term=${encodeURIComponent(query.trim())}`)} data-testid="search-add">
            <Plus size={20} />
            Add “{query.trim()}” as a word
          </button>
        </div>
      )}
      {best.length > 0 && (
        <>
          <Group label="Best match" flush>{best.map(row)}</Group>
        </>
      )}
      {close.length > 0 && (
        <>
          <Group label="Close matches · ranked by similarity" flush>{close.map(row)}</Group>
        </>
      )}
      {hits.length > 0 && (
        <button type="button" className={ui.fab} disabled={!online} onClick={() => navigate('/words/new')}>
          <Plus size={20} weight="bold" />
          Word
        </button>
      )}
      <WordMenu wordId={menu} onClose={() => setMenu(null)} />
    </div>
  );
}
