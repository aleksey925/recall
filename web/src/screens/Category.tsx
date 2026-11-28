import {
  ArrowCounterClockwise,
  DownloadSimple,
  FileArrowDown,
  PencilSimple,
  Play,
  Plus,
  ShareNetwork,
  SortAscending,
  Trash,
  X,
} from '@phosphor-icons/react';
import { useMemo, useState } from 'react';
import { Navigate, useNavigate, useParams } from 'react-router';

import { exportCategory } from '../api/importing';
import { vocab, type WriteResult } from '../api/vocab';
import type { Word } from '../api/types';
import { recall, remember, wordCount } from '../learn/categories';
import { wordCards, wordStatus } from '../learn/status';
import { useLocal, useOnline, useSession } from '../offline/hooks';
import { BackHeader, LangChip, OfflineNote, Switch } from '../shell/Bits';
import { confirm } from '../shell/confirm';
import { errorText } from '../shell/errors';
import { Group, Row } from '../shell/List';
import { useToast } from '../shell/Toast';
import ui from '../shell/ui.module.css';
import { speech } from '../tts/speech';
import { useCanSpeak } from '../tts/useVoices';

import { CategorySheet } from './CategorySheet';
import { SharedCategory } from './SharedCategory';
import v from './vocab.module.css';
import { WordSheet } from './WordSheet';

type Order = 'newest' | 'alpha' | 'status';

const orderLabels: Record<Order, string> = { newest: 'Newest first', alpha: 'Alphabetical', status: 'By status' };
const nextOrder: Record<Order, Order> = { newest: 'alpha', alpha: 'status', status: 'newest' };
const orderKey = 'recall.category.order';
const statusRank = { new: 0, paused: 1, review: 2, mastered: 3, known: 4 } as const;

export function CategoryScreen() {
  const id = Number(useParams().id);
  const state = useLocal();
  const { user } = useSession();
  const category = state.categories.get(id);
  if (category === undefined) {
    return <Navigate to="/vocabulary" replace />;
  }
  if (category.owner !== user) {
    return <SharedCategory category={category} />;
  }
  return <OwnCategory id={id} />;
}

export function WordList({ words, lang, label }: { words: Word[]; lang: string; label?: string }) {
  const state = useLocal();
  const canSpeak = useCanSpeak(lang);
  const [order, setOrder] = useState<Order>(() => recall(orderKey, 'newest') as Order);
  const [open, setOpen] = useState<number | null>(null);
  const sorted = useMemo(() => {
    const list = [...words];
    if (order === 'newest') {
      list.sort((a, b) => b.created_at - a.created_at || b.id - a.id);
    } else if (order === 'alpha') {
      list.sort((a, b) => a.term.localeCompare(b.term));
    } else {
      const rank = (w: Word) => statusRank[wordStatus(w, state.cards, state.settings).kind];
      list.sort((a, b) => rank(a) - rank(b) || a.term.localeCompare(b.term));
    }
    return list;
  }, [words, order, state.cards, state.settings]);
  return (
    <>
      <div className={v.sectionLabel}>{label ?? `Words · ${words.length}`}</div>
      <Group>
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
      {sorted.length > 0 && (
        <div className={v.words}>
          {sorted.map((word) => {
            const status = wordStatus(word, state.cards, state.settings);
            return (
              <div
                key={word.id}
                role="button"
                tabIndex={0}
                className={v.wordCard}
                style={{ '--strip': `var(--recall-${status.color})` } as React.CSSProperties}
                onClick={() => setOpen(word.id)}
                onKeyDown={(e) => e.key === 'Enter' && setOpen(word.id)}
                data-testid="word-row"
              >
                <span className={v.wordBody}>
                  <span className={v.wordStatus}>{status.label}</span>
                  <span className={v.wordTerm}>{word.term}</span>
                  <span className={v.wordTranslation}>{word.translation}</span>
                </span>
                <button
                  type="button"
                  className={v.play}
                  aria-label="Listen"
                  disabled={!canSpeak}
                  onClick={(e) => {
                    e.stopPropagation();
                    void speech.speak(word.term, lang, state.settings.speech_rate);
                  }}
                >
                  <Play size={22} />
                </button>
              </div>
            );
          })}
        </div>
      )}
      <WordSheet wordId={open} onClose={() => setOpen(null)} />
    </>
  );
}

function OwnCategory({ id }: { id: number }) {
  const session = useSession();
  const state = useLocal();
  const online = useOnline();
  const navigate = useNavigate();
  const toast = useToast();
  const [edit, setEdit] = useState(false);
  const category = state.categories.get(id);
  const words = useMemo(
    () => (state.wordsByCategory.get(id) ?? []).map((wid) => state.words.get(wid)).filter((w): w is Word => w !== undefined),
    [state.wordsByCategory, state.words, id],
  );
  if (category === undefined) {
    return null;
  }

  const undoToast = (text: string, res: WriteResult) => {
    const undoId = res.undo_id;
    toast(text, { undo: undoId === undefined ? undefined : () => vocab.undo(session, undoId) });
  };
  const run = async (fn: () => Promise<void>) => {
    try {
      await fn();
    } catch (err) {
      toast(errorText(err));
    }
  };
  const learners = category.learners ?? 0;
  const started = words.some((w) => wordCards(state.cards, w.id).length > 0);

  const toggleShare = (shared: boolean) =>
    run(async () => {
      if (!shared && learners > 0) {
        const ok = await confirm({
          title: 'Stop sharing?',
          text: `${learners === 1 ? '1 person is' : `${learners} people are`} learning this category - they keep their own copy.`,
          action: 'Stop sharing',
          danger: true,
        });
        if (!ok) {
          return;
        }
      }
      await vocab.updateCategory(session, id, { shared });
    });

  const resetProgress = () =>
    run(async () => {
      const ok = await confirm({
        title: 'Reset progress?',
        text: `Your progress on ${wordCount(words.length)} starts over.`,
        action: 'Reset',
        danger: true,
      });
      if (ok) {
        undoToast('Progress reset', await vocab.resetCategory(session, id));
      }
    });

  const clearCategory = () =>
    run(async () => {
      const ok = await confirm({
        title: 'Clear category?',
        text: `${wordCount(words.length)} will be deleted.`,
        action: 'Clear',
        danger: true,
      });
      if (ok) {
        undoToast('Category cleared', await vocab.clearCategory(session, id));
      }
    });

  const deleteCategory = () =>
    run(async () => {
      if (category.shared) {
        const ok = await confirm({
          title: 'Delete shared category?',
          text:
            learners > 0
              ? `${learners === 1 ? '1 person is' : `${learners} people are`} learning this category - they keep their own copy. This cannot be undone.`
              : 'This cannot be undone.',
          action: 'Delete',
          danger: true,
        });
        if (!ok) {
          return;
        }
      }
      const res = await vocab.deleteCategory(session, id);
      navigate('/vocabulary', { replace: true });
      undoToast('Category deleted', res);
    });

  const exportWords = () =>
    run(async () => {
      const how = await exportCategory(id, category.name);
      if (how !== 'cancelled') {
        toast(`${category.name}.csv ${how === 'shared' ? 'shared' : 'downloaded'} · ${wordCount(words.length)}`);
      }
    });

  return (
    <>
      <BackHeader
        fallback="/vocabulary"
        title={
          <>
            <LangChip lang={category.lang} />
            <span>{category.name}</span>
          </>
        }
      />
      {!online && <OfflineNote text="Changing the category works online. Learning works offline." />}
      <Group>
        <Row
          icon={<ShareNetwork size={24} />}
          hint={<span className={v.share}>Read-only for others{category.shared ? ` · ${learners === 1 ? '1 person' : `${learners} people`} learning` : ''}</span>}
          end={<Switch checked={category.shared} onChange={(value) => void toggleShare(value)} disabled={!online} label="Share with everyone" testId="share" />}
        >
          Share with everyone
        </Row>
      </Group>
      <Group>
        <Row icon={<ArrowCounterClockwise size={24} />} onClick={() => void resetProgress()} disabled={!online || !started} testId="reset-category">
          Reset progress
        </Row>
        <Row icon={<PencilSimple size={24} />} onClick={() => setEdit(true)} disabled={!online} testId="edit-category">
          Edit category
        </Row>
        <Row icon={<X size={24} />} onClick={() => void clearCategory()} disabled={!online || words.length === 0} testId="clear-category">
          Clear category
        </Row>
        <Row icon={<Trash size={24} />} onClick={() => void deleteCategory()} disabled={!online} danger testId="delete-category">
          Delete category
        </Row>
      </Group>
      <Group>
        <Row icon={<Plus size={24} />} to={`/words/new?category=${id}`} disabled={!online} testId="category-add-word">
          Add word
        </Row>
        <Row icon={<FileArrowDown size={24} />} to={`/import?category=${id}`} disabled={!online} testId="category-import">
          Import from CSV
        </Row>
        <Row icon={<DownloadSimple size={24} />} onClick={() => void exportWords()} disabled={!online || words.length === 0} testId="export">
          Export to CSV
        </Row>
      </Group>
      <WordList words={words} lang={category.lang} />
      {words.length === 0 && <p className={ui.empty}>No words yet</p>}
      <CategorySheet open={edit} onClose={() => setEdit(false)} category={category} hasWords={words.length > 0} />
    </>
  );
}
