import { ClockCounterClockwise, Lightbulb, PencilSimple, PlusCircle, WifiSlash } from '@phosphor-icons/react';
import { useLayoutEffect, useMemo, useRef, useState } from 'react';

import type { Category } from '../api/types';
import { IconMark } from '../icons/IconTile';
import { compareCategories } from '../learn/categories';
import { dueCards, learnedToday } from '../learn/queue';
import { useDueTick } from '../learn/useDueTick';
import { useLocal, useSession, useSyncState } from '../offline/hooks';
import { Group, Header, Row } from '../shell/List';

import s from './main.module.css';

const maxMarks = 12;

function ChosenMarks({ list }: { list: readonly Category[] }) {
  const strip = useRef<HTMLSpanElement>(null);
  const [cut, setCut] = useState(false);
  useLayoutEffect(() => {
    const el = strip.current;
    if (el === null) {
      return undefined;
    }
    const check = () => setCut(el.scrollWidth > el.clientWidth);
    check();
    const observer = new ResizeObserver(check);
    observer.observe(el);
    return () => observer.disconnect();
  }, [list]);
  return (
    <span ref={strip} className={cut ? `${s.marks} ${s.marksCut}` : s.marks}>
      {list.slice(0, maxMarks).map((c) => (
        <IconMark key={c.id} icon={c.icon} name={c.name} />
      ))}
    </span>
  );
}

export function Main() {
  const { user } = useSession();
  const state = useLocal();
  const sync = useSyncState();
  const tick = useDueTick(state);
  const learned = useMemo(() => learnedToday(state), [state, tick]);
  const review = useMemo(() => dueCards(state).length, [state, tick]);
  const chosenList = useMemo(
    () =>
      [...state.study.keys()]
        .map((id) => state.categories.get(id))
        .filter((c) => c !== undefined)
        .sort(compareCategories(user)),
    [state.study, state.categories, user],
  );
  const chosen = chosenList.length;
  const empty = chosen === 0;
  const to = (mode: string) => (empty ? '/choose' : `/study/${mode}`);

  return (
    <>
      <Header center>
        <h1 className={s.logo} aria-label="Recall">
          <svg className={s.bars} viewBox="0 0 20 20" aria-hidden="true">
            <rect x="1.5" y="2.05" width="17" height="3" rx="1.5" />
            <rect x="1.5" y="6.35" width="17" height="3" rx="1.5" />
            <rect x="1.5" y="10.65" width="17" height="3" rx="1.5" />
            <rect x="1.5" y="14.95" width="17" height="3" rx="1.5" />
          </svg>
          Recall
        </h1>
      </Header>
      <div className={s.main} data-testid="main">
      {!sync.online && (
        <div className={s.banner} data-testid="offline-banner">
          <WifiSlash size={18} />
          Offline{sync.pending > 0 ? ` · ${sync.pending} ${sync.pending === 1 ? 'answer' : 'answers'} will sync later` : ''}
        </div>
      )}
      {sync.online && sync.pending > 0 && <div className={s.syncing}>Syncing…</div>}
      <div className={s.label}>Spaced repetition</div>
      <Group>
        <Row icon={<PencilSimple size={22} />} to="/choose" testId="main-choose">
          <span className={s.chosen}>
            <span className={s.chosenText}>{chosen === 1 ? '1 category chosen' : `${chosen} categories chosen`}</span>
            <ChosenMarks list={chosenList} />
          </span>
        </Row>
        <Row icon={<PlusCircle size={22} className={s.learn} />} hint={`Learned today: ${learned} of ${state.settings.daily_goal}`} to={to('learn')} testId="main-learn">
          Learn new words
        </Row>
        <Row icon={<ClockCounterClockwise size={22} className={s.review} />} hint={`Words to review: ${review}`} to={to('review')} testId="main-review">
          Review words
        </Row>
        <Row icon={<Lightbulb size={22} className={s.accent} />} hint="New words and reviews mixed together" to={to('mixed')} testId="main-mixed">
          Mixed mode
        </Row>
        </Group>
      </div>
    </>
  );
}
