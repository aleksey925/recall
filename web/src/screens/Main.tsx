import { ClockCounterClockwise, Lightbulb, PencilSimple, PlusCircle, WifiSlash } from '@phosphor-icons/react';
import { useMemo } from 'react';

import { dueCards, learnedToday } from '../learn/queue';
import { useDueTick } from '../learn/useDueTick';
import { langLabel } from '../langs';
import { useLocal, useSyncState } from '../offline/hooks';
import { Group, Header, Row } from '../shell/List';
import ui from '../shell/ui.module.css';

import s from './main.module.css';

export function Main() {
  const state = useLocal();
  const sync = useSyncState();
  const tick = useDueTick(state);
  const learned = useMemo(() => learnedToday(state), [state, tick]);
  const review = useMemo(() => dueCards(state).length, [state, tick]);
  const byLang = useMemo(() => {
    const counts = new Map<string, number>();
    for (const id of state.study.keys()) {
      const lang = state.categories.get(id)?.lang;
      if (lang !== undefined) {
        counts.set(lang, (counts.get(lang) ?? 0) + 1);
      }
    }
    return [...counts.entries()].sort((a, b) => b[1] - a[1]);
  }, [state.study, state.categories]);
  const chosen = byLang.reduce((n, [, c]) => n + c, 0);
  const empty = chosen === 0;
  const to = (mode: string) => (empty ? '/choose?hint' : `/study/${mode}`);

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
        <Row
          icon={<PencilSimple size={22} />}
          to="/choose"
          end={
            <span className={s.chips}>
              {byLang.map(([lang, n], i) => (
                <span key={lang} className={i === 0 ? ui.langChip : `${ui.langChip} ${ui.chipNeutral}`}>
                  {langLabel(lang)} · {n}
                </span>
              ))}
            </span>
          }
          testId="main-choose"
        >
          {chosen === 1 ? '1 category chosen' : `${chosen} categories chosen`}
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
