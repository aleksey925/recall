import { DotsThree, Plus, SortAscending } from '@phosphor-icons/react';
import { useMemo, useState } from 'react';
import { Navigate, useNavigate, useParams } from 'react-router';

import type { Word } from '../api/types';
import { IconMark } from '../icons/IconTile';
import { langName } from '../langs';
import { recall, remember } from '../learn/categories';
import { wordStatus } from '../learn/status';
import { useLocal, useOnline } from '../offline/hooks';
import { BackHeader, OfflineNote } from '../shell/Bits';
import { Group, Row, WordRow } from '../shell/List';
import ui from '../shell/ui.module.css';
import { speech } from '../tts/speech';
import { useCanSpeak } from '../tts/useVoices';

import { CategoryMenu } from './CategoryMenu';
import v from './vocab.module.css';
import { WordMenu } from './WordMenu';

type Order = 'newest' | 'alpha' | 'status';

const orderLabels: Record<Order, string> = { newest: 'Newest first', alpha: 'Alphabetical', status: 'By status' };
const nextOrder: Record<Order, Order> = { newest: 'alpha', alpha: 'status', status: 'newest' };
const orderKey = 'recall.category.order';
const statusRank = { new: 0, paused: 1, learning: 2, review: 3, mastered: 4, known: 5 } as const;

export function CategoryScreen() {
  const id = Number(useParams().id);
  const state = useLocal();
  const online = useOnline();
  const navigate = useNavigate();
  const [menu, setMenu] = useState(false);
  const category = state.categories.get(id);
  const words = useMemo(
    () => (state.wordsByCategory.get(id) ?? []).map((wid) => state.words.get(wid)).filter((w): w is Word => w !== undefined),
    [state.wordsByCategory, state.words, id],
  );
  if (category === undefined) {
    return <Navigate to="/vocabulary" replace />;
  }

  return (
    <>
      <BackHeader
        fallback="/vocabulary"
        title={
          <>
            <IconMark icon={category.icon} name={category.name} />
            <span>{category.name}</span>
          </>
        }
        end={
          <button type="button" className={ui.round} aria-label="Category actions" onClick={() => setMenu(true)} data-testid="category-actions">
            <DotsThree size={22} weight="bold" />
          </button>
        }
      />
      {!online && <OfflineNote text="Changing the category works online. Learning works offline." />}
      <WordList words={words} categoryId={category.id} lang={category.lang} />
      {words.length === 0 && <p className={ui.empty}>No words yet</p>}
      <button type="button" className={ui.fab} disabled={!online} onClick={() => navigate(`/words/new?category=${id}`)} data-testid="category-add-word">
        <Plus size={20} weight="bold" />
        Word
      </button>
      <div className={v.listEnd} />
      <CategoryMenu categoryId={menu ? id : null} onClose={() => setMenu(false)} />
    </>
  );
}

export function WordList({ words, categoryId, lang }: { words: Word[]; categoryId: number; lang: string }) {
  const state = useLocal();
  const navigate = useNavigate();
  const canSpeak = useCanSpeak(lang);
  const [order, setOrder] = useState<Order>(() => recall(orderKey, 'newest') as Order);
  const [menu, setMenu] = useState<number | null>(null);
  const sorted = useMemo(() => {
    const list = words.map((word) => ({ word, status: wordStatus(word, state.cards, state.settings) }));
    if (order === 'newest') {
      list.sort((a, b) => b.word.created_at - a.word.created_at || b.word.id - a.word.id);
    } else if (order === 'alpha') {
      list.sort((a, b) => a.word.term.localeCompare(b.word.term));
    } else {
      list.sort((a, b) => statusRank[a.status.kind] - statusRank[b.status.kind] || a.word.term.localeCompare(b.word.term));
    }
    return list;
  }, [words, order, state.cards, state.settings]);
  const speechRate = state.settings.speech_rate;
  const rows = useMemo(
    () =>
      sorted.map(({ word, status }) => (
        <WordRow
          key={word.id}
          color={status.color}
          meta={status.label}
          term={word.term}
          translation={word.translation}
          canPlay={canSpeak}
          onOpen={() => navigate(`/words/${word.id}/edit`)}
          onPlay={() => void speech.speak(word.term, lang, speechRate)}
          onMenu={() => setMenu(word.id)}
          testId="word-row"
        />
      )),
    [sorted, canSpeak, lang, speechRate, navigate],
  );
  return (
    <>
      <Group label={`${langName(lang)} · Words · ${words.length}`}>
        <Row
          icon={<SortAscending size={24} />}
          hint={<span className={v.share}>{orderLabels[order]}</span>}
          onClick={() => {
            const next = nextOrder[order];
            setOrder(next);
            remember(orderKey, next);
          }}
          testId="word-order"
        >
          Word order
        </Row>
      </Group>
      {rows.length > 0 && <Group flush>{rows}</Group>}
      <WordMenu wordId={menu} categoryId={categoryId} onClose={() => setMenu(null)} />
    </>
  );
}
