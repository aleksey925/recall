import { useEffect, useState } from 'react';

import type { LocalState } from '../offline/copy';

import { nextReview } from './queue';

const longestWaitMs = 86400 * 1000;

export function useDueTick(state: LocalState): number {
  const [tick, setTick] = useState(0);
  useEffect(() => {
    const wake = () => setTick((n) => n + 1);
    const onVisible = () => document.visibilityState === 'visible' && wake();
    document.addEventListener('visibilitychange', onVisible);
    const next = nextReview(state);
    const timer = next === null ? undefined : setTimeout(wake, Math.min(next.at * 1000 - Date.now() + 500, longestWaitMs));
    return () => {
      clearTimeout(timer);
      document.removeEventListener('visibilitychange', onVisible);
    };
  }, [state, tick]);
  return tick;
}
