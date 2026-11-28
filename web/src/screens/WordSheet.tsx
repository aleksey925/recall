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
import { useEffect, useState } from 'react';
import { createPortal } from 'react-dom';
import { useNavigate } from 'react-router';

import { imageURL, vocab } from '../api/vocab';
import { act, undoAction } from '../learn/act';
import { wordCards, wordStatus } from '../learn/status';
import { useLocal, useOnline, useSession } from '../offline/hooks';
import { LangChip } from '../shell/Bits';
import { errorText } from '../shell/errors';
import { useToast } from '../shell/Toast';
import { speech } from '../tts/speech';

import { CopySheet } from './CopySheet';
import { Examples } from './Examples';
import w from './word.module.css';

export function WordSheet({ wordId, onClose }: { wordId: number | null; onClose: () => void }) {
  const session = useSession();
  const state = useLocal();
  const online = useOnline();
  const navigate = useNavigate();
  const toast = useToast();
  const [copyOf, setCopyOf] = useState<number | null>(null);
  const [canSpeak, setCanSpeak] = useState(false);
  const word = wordId === null ? undefined : state.words.get(wordId);
  const category = word === undefined ? undefined : state.categories.get(word.category_id);

  useEffect(() => {
    if (category !== undefined) {
      void speech.canSpeak(category.lang).then(setCanSpeak);
    }
  }, [category]);

  if (wordId === null || word === undefined || category === undefined) {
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
        toast('Marked as known', { undo: () => void undoAction(session, action) });
      }),
    },
    hasCards && {
      key: 'reset',
      icon: <ArrowCounterClockwise size={24} />,
      label: 'Reset word progress',
      online: false,
      run: () => void run(async () => {
        const action = await act(session, 'reset', { word_id: word.id });
        toast('Progress reset', { undo: () => void undoAction(session, action) });
      }),
    },
    {
      key: 'show',
      icon: <ListBullets size={24} />,
      label: 'Show in category',
      online: false,
      run: () => {
        onClose();
        navigate(`/vocabulary/${category.id}`);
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
        toast('Word deleted', { undo: undoId === undefined ? undefined : () => void vocab.undo(session, undoId) });
      }),
    },
  ].filter((a) => a !== false);

  return createPortal(
    <>
      <div className={w.overlay} onClick={onClose} aria-hidden="true" />
      <div className={w.sheet} role="dialog" aria-modal="true" data-testid="word-sheet">
        <div className={w.card}>
          <div className={w.cardTop}>
            <span className={w.status}>
              <span className={w.dot} style={{ background: `var(--recall-${status.color})` }} />
              {status.label}
            </span>
            <button type="button" className={w.close} aria-label="Close" onClick={onClose}>
              <X size={22} />
            </button>
          </div>
          <div className={w.meta}>
            <LangChip lang={category.lang} />
            {category.name}
          </div>
          <div className={w.termRow}>
            <div className={w.term} data-testid="word-term">
              {word.term}
            </div>
            {canSpeak && (
              <button
                type="button"
                className={w.speak}
                aria-label="Listen"
                onClick={() => void speech.speak(word.term, category.lang, state.settings.speech_rate)}
              >
                <Play size={22} />
              </button>
            )}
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
      </div>
      <CopySheet wordId={copyOf} lang={category.lang} onClose={() => setCopyOf(null)} />
    </>,
    document.body,
  );
}
