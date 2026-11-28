import { ArrowCounterClockwise, ClipboardText, Copy, type Icon, ListBullets, PencilSimple, Plus, Trash } from '@phosphor-icons/react';
import { type ReactNode, useState } from 'react';
import { useLocation, useNavigate } from 'react-router';

import { vocab } from '../api/vocab';
import type { Category, Word } from '../api/types';
import { act, undoAction } from '../learn/act';
import { wordCards, wordStatus } from '../learn/status';
import { useLocal, useOnline, useSession } from '../offline/hooks';
import { errorText } from '../shell/errors';
import { Group, Row } from '../shell/List';
import { MenuSheet } from '../shell/Sheet';
import { useToast } from '../shell/Toast';

import { CopySheet } from './CopySheet';

interface WordAction {
  key: string;
  icon: Icon;
  label: string;
  online: boolean;
  group: number;
  danger?: boolean;
  run: () => void;
}

function useWordActions(word: Word | undefined, category: Category | undefined, onClose: () => void): { actions: WordAction[]; copySheet: ReactNode } {
  const session = useSession();
  const state = useLocal();
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const toast = useToast();
  const [copyOf, setCopyOf] = useState<number | null>(null);
  if (word === undefined || category === undefined) {
    return { actions: [], copySheet: null };
  }
  const own = category.owner === session.user;
  const status = wordStatus(word, state.cards, state.settings);
  const hasCards = wordCards(state.cards, word.id).length > 0;
  const fresh = status.kind === 'new' || status.kind === 'paused';
  const home = `/vocabulary/${category.id}`;

  const run = async (fn: () => Promise<void>) => {
    try {
      await fn();
    } catch (err) {
      toast(errorText(err));
    }
  };
  const actions = [
    own && { key: 'edit', icon: PencilSimple, label: 'Edit', online: true, group: 0, run: () => navigate(`/words/${word.id}/edit`) },
    { key: 'copy', icon: Copy, label: 'Copy to category…', online: true, group: 0, run: () => setCopyOf(word.id) },
    fresh && {
      key: 'start',
      icon: Plus,
      label: 'Start learning',
      online: false,
      group: 1,
      run: () => void run(async () => {
        await act(session, 'start', { word_id: word.id });
        toast('Added to Learn new');
      }),
    },
    fresh && {
      key: 'known',
      icon: ClipboardText,
      label: 'Mark as already known',
      online: false,
      group: 1,
      run: () => void run(async () => {
        const action = await act(session, 'known', { word_id: word.id });
        toast('Marked as known', { undo: () => undoAction(session, action) });
      }),
    },
    hasCards && {
      key: 'reset',
      icon: ArrowCounterClockwise,
      label: 'Reset word progress',
      online: false,
      group: 1,
      run: () => void run(async () => {
        const action = await act(session, 'reset', { word_id: word.id });
        toast('Progress reset', { undo: () => undoAction(session, action) });
      }),
    },
    pathname !== home && {
      key: 'show',
      icon: ListBullets,
      label: 'Show in category',
      online: false,
      group: 0,
      run: () => {
        onClose();
        navigate(home);
      },
    },
    own && {
      key: 'delete',
      icon: Trash,
      label: 'Delete word',
      online: true,
      group: 3,
      danger: true,
      run: () => void run(async () => {
        const res = await vocab.deleteWord(session, word.id);
        onClose();
        const undoId = res.undo_id;
        toast('Word deleted', { undo: undoId === undefined ? undefined : () => vocab.undo(session, undoId) });
      }),
    },
  ].filter((a) => a !== false);
  return { actions, copySheet: <CopySheet wordId={copyOf} lang={category.lang} onClose={() => setCopyOf(null)} /> };
}

export function WordMenu({ wordId, onClose }: { wordId: number | null; onClose: () => void }) {
  const state = useLocal();
  const online = useOnline();
  const [kept, setKept] = useState(wordId);
  if (wordId !== null && wordId !== kept) {
    setKept(wordId);
  }
  const shownId = wordId ?? kept;
  const word = shownId === null ? undefined : state.words.get(shownId);
  const category = word === undefined ? undefined : state.categories.get(word.category_id);
  const { actions, copySheet } = useWordActions(word, category, onClose);
  if (word === undefined || category === undefined) {
    return null;
  }
  const groups = [...new Set(actions.map((a) => a.group))];
  return (
    <>
      <MenuSheet open={wordId !== null} onClose={onClose} title={word.term} subtitle={`${word.translation} · in ${category.name}`} testId="word-menu">
        {groups.map((group) => (
          <Group key={group}>
            {actions
              .filter((a) => a.group === group)
              .map((a) => (
                <Row
                  key={a.key}
                  icon={<a.icon size={22} weight="light" />}
                  danger={a.danger}
                  disabled={a.online && !online}
                  onClick={() => {
                    onClose();
                    a.run();
                  }}
                  testId={`word-${a.key}`}
                >
                  {a.label}
                </Row>
              ))}
          </Group>
        ))}
      </MenuSheet>
      {copySheet}
    </>
  );
}
