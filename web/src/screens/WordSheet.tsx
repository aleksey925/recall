import {
  ArrowCounterClockwise,
  ClipboardText,
  Copy,
  ListBullets,
  PencilSimple,
  Play,
  Plus,
  Trash,
  X,
} from '@phosphor-icons/react';
import { useState } from 'react';
import { useLocation, useNavigate } from 'react-router';

import { imageURL, vocab } from '../api/vocab';
import { act, undoAction } from '../learn/act';
import { wordCards, wordStatus } from '../learn/status';
import { useLocal, useOnline, useSession } from '../offline/hooks';
import { LangChip } from '../shell/Bits';
import { errorText } from '../shell/errors';
import { SheetFrame } from '../shell/Sheet';
import { useToast } from '../shell/Toast';
import ui from '../shell/ui.module.css';
import { speech } from '../tts/speech';
import { useCanSpeak } from '../tts/useVoices';

import { CopySheet } from './CopySheet';
import { Examples } from './Examples';
import w from './word.module.css';

export function WordSheet({ wordId, onClose }: { wordId: number | null; onClose: () => void }) {
  const session = useSession();
  const state = useLocal();
  const online = useOnline();
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const toast = useToast();
  const [copyOf, setCopyOf] = useState<number | null>(null);
  const [kept, setKept] = useState(wordId);
  if (wordId !== null && wordId !== kept) {
    setKept(wordId);
  }
  const shownId = wordId ?? kept;
  const word = shownId === null ? undefined : state.words.get(shownId);
  const category = word === undefined ? undefined : state.categories.get(word.category_id);
  const canSpeak = useCanSpeak(category?.lang ?? '');

  if (word === undefined || category === undefined) {
    return null;
  }
  const own = category.owner === session.user;
  const status = wordStatus(word, state.cards, state.settings);
  const hasCards = wordCards(state.cards, word.id).length > 0;
  const fresh = status.kind === 'new' || status.kind === 'paused';

  const run = async (fn: () => Promise<void>) => {
    try {
      await fn();
    } catch (err) {
      toast(errorText(err));
    }
  };
  const actions = [
    own && { key: 'edit', icon: <PencilSimple size={24} />, label: 'Edit', online: true, run: () => navigate(`/words/${word.id}/edit`) },
    { key: 'copy', icon: <Copy size={24} />, label: 'Copy to category…', online: true, run: () => setCopyOf(word.id) },
    fresh && {
      key: 'start',
      icon: <Plus size={24} />,
      label: 'Start learning',
      online: false,
      run: () => void run(async () => {
        await act(session, 'start', { word_id: word.id });
        toast('Added to Learn new');
      }),
    },
    fresh && {
      key: 'known',
      icon: <ClipboardText size={24} />,
      label: 'Mark as already known',
      online: false,
      run: () => void run(async () => {
        const action = await act(session, 'known', { word_id: word.id });
        toast('Marked as known', { undo: () => undoAction(session, action) });
      }),
    },
    hasCards && {
      key: 'reset',
      icon: <ArrowCounterClockwise size={24} />,
      label: 'Reset word progress',
      online: false,
      run: () => void run(async () => {
        const action = await act(session, 'reset', { word_id: word.id });
        toast('Progress reset', { undo: () => undoAction(session, action) });
      }),
    },
    {
      key: 'show',
      icon: <ListBullets size={24} />,
      label: 'Show in category',
      online: false,
      run: () => {
        onClose();
        if (pathname !== `/vocabulary/${category.id}`) {
          navigate(`/vocabulary/${category.id}`);
        }
      },
    },
    own && {
      key: 'delete',
      icon: <Trash size={24} />,
      label: 'Delete',
      online: true,
      danger: true,
      run: () => void run(async () => {
        const res = await vocab.deleteWord(session, word.id);
        onClose();
        const undoId = res.undo_id;
        toast('Word deleted', { undo: undoId === undefined ? undefined : () => vocab.undo(session, undoId) });
      }),
    },
  ].filter((a) => a !== false);

  return (
    <>
      <SheetFrame
        open={wordId !== null}
        onClose={onClose}
        panelClass={w.sheet}
        overlayClass={w.overlay}
        testId="word-sheet"
        onExited={() => setKept(null)}
      >
        <div className={w.card}>
          <div className={w.cardTop}>
            <span className={w.status}>
              <span className={ui.dot} style={{ background: `var(--recall-${status.color})` }} />
              {status.label}
            </span>
            <button type="button" className={w.close} aria-label="Close" onClick={onClose}>
              <X size={20} />
            </button>
          </div>
          {pathname !== `/vocabulary/${category.id}` && (
            <div className={w.meta}>
              <LangChip lang={category.lang} />
              {category.name}
            </div>
          )}
          <div className={w.termRow}>
            <div className={w.term} data-testid="word-term">
              {word.term}
            </div>
            <button
              type="button"
              className={ui.speak}
              aria-label="Listen"
              disabled={!canSpeak}
              onClick={() => void speech.speak(word.term, category.lang, state.settings.speech_rate)}
            >
              <Play size={22} />
            </button>
          </div>
          {word.transcription !== '' && <div className={w.transcription}>{word.transcription}</div>}
          <div className={w.translation}>{word.translation}</div>
          {word.image_id !== null && <img className={w.image} src={imageURL(word.image_id)} alt="" />}
          <Examples examples={word.examples} lang={category.lang} />
        </div>
        <div className={w.actions}>
          {actions.map((a) => (
            <button
              key={a.key}
              type="button"
              className={a.danger === true ? `${w.action} ${w.danger}` : w.action}
              disabled={a.online && !online}
              onClick={a.run}
              data-testid={`word-${a.key}`}
            >
              {a.icon}
              {a.label}
            </button>
          ))}
        </div>
      </SheetFrame>
      <CopySheet wordId={copyOf} lang={category.lang} onClose={() => setCopyOf(null)} />
    </>
  );
}
