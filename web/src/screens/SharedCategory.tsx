import { ArrowCounterClockwise, Check, Copy, DownloadSimple, Lock } from '@phosphor-icons/react';
import { useMemo } from 'react';
import { useNavigate } from 'react-router';

import { exportCategory } from '../api/importing';
import { vocab } from '../api/vocab';
import type { Category, Word } from '../api/types';
import { act } from '../learn/act';
import { wordCount } from '../learn/categories';
import { categoryPercent, wordCards } from '../learn/status';
import { useLocal, useOnline, useSession } from '../offline/hooks';
import { BackHeader, LangChip, Switch } from '../shell/Bits';
import { confirm } from '../shell/confirm';
import { errorText } from '../shell/errors';
import { Group, Row } from '../shell/List';
import { useToast } from '../shell/Toast';

import { WordList } from './Category';
import v from './vocab.module.css';

export function SharedCategory({ category }: { category: Category }) {
  const session = useSession();
  const state = useLocal();
  const online = useOnline();
  const navigate = useNavigate();
  const toast = useToast();
  const words = useMemo(
    () =>
      (state.wordsByCategory.get(category.id) ?? []).map((id) => state.words.get(id)).filter((w): w is Word => w !== undefined),
    [state.wordsByCategory, state.words, category.id],
  );
  const learning = state.study.has(category.id);
  const started = words.some((w) => wordCards(state.cards, w.id).length > 0);
  const percent = categoryPercent(words, state.cards, state.settings);
  const run = async (fn: () => Promise<void>) => {
    try {
      await fn();
    } catch (err) {
      toast(errorText(err));
    }
  };

  const copy = () =>
    run(async () => {
      const res = await vocab.copyCategory(session, category.id);
      if (res.id !== undefined) {
        navigate(`/vocabulary/${res.id}`, { replace: true });
      }
      toast('Copied to your categories');
    });

  const reset = () =>
    run(async () => {
      const ok = await confirm({
        title: 'Reset your progress?',
        text: `Your progress on ${wordCount(words.length)} starts over.`,
        action: 'Reset',
        danger: true,
      });
      if (ok) {
        const res = await vocab.resetCategory(session, category.id);
        const undoId = res.undo_id;
        toast('Progress reset', { undo: undoId === undefined ? undefined : () => vocab.undo(session, undoId) });
      }
    });

  const exportWords = () =>
    run(async () => {
      const how = await exportCategory(category.id, category.name);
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
      <Group>
        <Row icon={<Lock size={24} />}>
          <span className={v.readOnly} data-testid="shared-note">
            {category.owner === null ? 'Built-in category' : `Shared by ${category.owner}`} · read-only. Your progress is your own.
          </span>
        </Row>
      </Group>
      <Group>
        <Row
          icon={<Check size={24} />}
          end={
            <Switch
              checked={learning}
              onChange={(on) => void act(session, on ? 'study_add' : 'study_remove', { category_id: category.id })}
              label="Learn this category"
              testId="learn-category"
            />
          }
        >
          Learn this category
        </Row>
      </Group>
      <Group>
        <Row
          icon={<Copy size={24} />}
          hint={<span className={v.share}>Editable copy, progress moves with it</span>}
          onClick={() => void copy()}
          disabled={!online}
          testId="copy-category"
        >
          Copy to my categories
        </Row>
        <Row icon={<ArrowCounterClockwise size={24} />} onClick={() => void reset()} disabled={!online || !started} testId="reset-my-progress">
          Reset my progress
        </Row>
        <Row icon={<DownloadSimple size={24} />} onClick={() => void exportWords()} disabled={!online || words.length === 0}>
          Export to CSV
        </Row>
      </Group>
      <WordList words={words} lang={category.lang} label={`Words · ${words.length}${percent === null ? '' : ` · ${percent.replace(' ', '')} learned`}`} />
    </>
  );
}
