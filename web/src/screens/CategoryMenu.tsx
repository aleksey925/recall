import { ArrowCounterClockwise, Copy, DownloadSimple, FileArrowDown, PencilSimple, ShareNetwork, Trash, X } from '@phosphor-icons/react';
import { type ReactNode, useMemo, useState } from 'react';
import { useLocation, useNavigate } from 'react-router';

import { exportCategory } from '../api/importing';
import { vocab, type WriteResult } from '../api/vocab';
import type { Category, Word } from '../api/types';
import { IconMark } from '../icons/IconTile';
import { langName } from '../langs';
import { categoriesOf, sourceOf, wordCount } from '../learn/categories';
import { wordCards } from '../learn/status';
import { useLocal, useOnline, useSession } from '../offline/hooks';
import { Switch } from '../shell/Bits';
import { confirm } from '../shell/confirm';
import { errorText } from '../shell/errors';
import { Group, Row } from '../shell/List';
import { MenuSheet } from '../shell/Sheet';
import { useToast } from '../shell/Toast';

import { CategorySheet } from './CategorySheet';

function learnersText(n: number): string {
  return n === 1 ? '1 person' : `${n} people`;
}

function sourceLabel(category: Category, user: string): string {
  switch (sourceOf(category, user)) {
    case 'mine':
      return 'Mine';
    case 'sharedByYou':
      return 'Shared';
    case 'others':
      return `Shared by ${category.owner ?? ''}`;
    case 'builtin':
      return 'Built-in';
  }
}

export function CategoryMenu({ categoryId, onClose }: { categoryId: number | null; onClose: () => void }) {
  const session = useSession();
  const state = useLocal();
  const online = useOnline();
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const toast = useToast();
  const [edit, setEdit] = useState(false);
  const [kept, setKept] = useState(categoryId);
  if (categoryId !== null && categoryId !== kept) {
    setKept(categoryId);
  }
  const category = kept === null ? undefined : state.categories.get(kept);
  const words = useMemo(
    () =>
      kept === null ? [] : (state.wordsByCategory.get(kept) ?? []).map((wid) => state.words.get(wid)).filter((w): w is Word => w !== undefined),
    [state.wordsByCategory, state.words, kept],
  );
  if (category === undefined) {
    return null;
  }
  const id = category.id;
  const own = category.owner === session.user;
  const onScreen = pathname === `/vocabulary/${id}`;
  const learners = category.learners ?? 0;
  const started = words.some((w) => wordCards(state.cards, w.id).length > 0);
  const elsewhere = words.filter((w) => categoriesOf(w, state.categories).length > 1).length;

  const run = async (fn: () => Promise<void>) => {
    try {
      await fn();
    } catch (err) {
      toast(errorText(err));
    }
  };
  const undoToast = (text: string, res: WriteResult) => {
    const undoId = res.undo_id;
    toast(text, { undo: undoId === undefined ? undefined : () => vocab.undo(session, undoId) });
  };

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
        title: own ? 'Reset progress?' : 'Reset your progress?',
        text: `Your progress on ${wordCount(words.length)} starts over${elsewhere > 0 ? ', also in their other categories' : ''}.`,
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
        text:
          elsewhere === 0
            ? `${wordCount(words.length)} will be deleted.`
            : `${wordCount(words.length - elsewhere)} will be deleted. ${elsewhere === 1 ? '1 word stays' : `${elsewhere} words stay`} in other categories.`,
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
      if (onScreen) {
        navigate('/vocabulary', { replace: true });
      }
      undoToast('Category deleted', res);
    });

  const copy = () =>
    run(async () => {
      const res = await vocab.copyCategory(session, id);
      if (res.id !== undefined) {
        navigate(`/vocabulary/${res.id}`, { replace: onScreen });
      }
      toast(!own && started ? 'Copy made · your progress moved to it' : 'Copy made');
    });

  const exportWords = () =>
    run(async () => {
      const how = await exportCategory(id, category.name);
      if (how !== 'cancelled') {
        toast(`${category.name}.csv ${how === 'shared' ? 'shared' : 'downloaded'} · ${wordCount(words.length)}`);
      }
    });

  const item = (key: string, icon: ReactNode, label: string, action: () => void, opts: { disabled?: boolean; danger?: boolean } = {}) => (
    <Row
      key={key}
      icon={icon}
      danger={opts.danger}
      disabled={opts.disabled}
      onClick={() => {
        onClose();
        action();
      }}
      testId={key}
    >
      {label}
    </Row>
  );
  const subtitle = [
    langName(category.lang),
    wordCount(words.length),
    sourceLabel(category, session.user),
    ...(own && category.shared ? [`${learnersText(learners)} learning`] : []),
  ].join(' · ');

  return (
    <>
      <MenuSheet
        open={categoryId !== null}
        onClose={onClose}
        icon={<IconMark icon={category.icon} name={category.name} />}
        title={category.name}
        subtitle={subtitle}
        testId="category-menu"
      >
        {own ? (
          <>
            <Group>
              {item('edit-category', <PencilSimple size={22} weight="light" />, 'Edit category', () => setEdit(true), { disabled: !online })}
              {item('copy-category', <Copy size={22} weight="light" />, 'Make a copy', () => void copy(), { disabled: !online })}
              <Row
                icon={<ShareNetwork size={22} weight="light" />}
                end={<Switch checked={category.shared} onChange={(value) => void toggleShare(value)} disabled={!online} label="Share with everyone" testId="share" />}
              >
                Share with everyone
              </Row>
              {item('category-import', <FileArrowDown size={22} weight="light" />, 'Import words', () => navigate(`/import?category=${id}`), { disabled: !online })}
              {item('export', <DownloadSimple size={22} weight="light" />, 'Export to CSV', () => void exportWords(), { disabled: !online || words.length === 0 })}
            </Group>
            <Group>
              {item('reset-category', <ArrowCounterClockwise size={22} weight="light" />, 'Reset progress', () => void resetProgress(), { disabled: !online || !started })}
              {item('clear-category', <X size={22} weight="light" />, 'Clear category', () => void clearCategory(), { disabled: !online || words.length === 0 })}
            </Group>
            <Group>
              {item('delete-category', <Trash size={22} weight="light" />, 'Delete category', () => void deleteCategory(), { disabled: !online, danger: true })}
            </Group>
          </>
        ) : (
          <>
            <Group>
              {item('copy-category', <Copy size={22} weight="light" />, 'Make a copy', () => void copy(), { disabled: !online })}
              {item('export', <DownloadSimple size={22} weight="light" />, 'Export to CSV', () => void exportWords(), { disabled: !online || words.length === 0 })}
            </Group>
            <Group>
              {item('reset-my-progress', <ArrowCounterClockwise size={22} weight="light" />, 'Reset my progress', () => void resetProgress(), { disabled: !online || !started })}
            </Group>
          </>
        )}
      </MenuSheet>
      {own && <CategorySheet open={edit} onClose={() => setEdit(false)} category={category} hasWords={words.length > 0} />}
    </>
  );
}
