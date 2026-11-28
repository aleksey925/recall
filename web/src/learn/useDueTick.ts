import { useEffect, useState } from 'react';

import type { LocalState } from '../offline/copy';

import { dayEnd } from './day';
import { nextReview } from './queue';

export function useDueTick(state: LocalState): number {
  const [tick, setTick] = useState(0);
  useEffect(() => {
    const wake = () => setTick((n) => n + 1);
    const onVisible = () => document.visibilityState === 'visible' && wake();
    document.addEventListener('visibilitychange', onVisible);
    const due = nextReview(state)?.at ?? Infinity;
    const timer = setTimeout(wake, Math.min(due * 1000, dayEnd().getTime()) - Date.now() + 500);
    return () => {
      clearTimeout(timer);
      document.removeEventListener('visibilitychange', onVisible);
    };
  }, [state, tick]);
  return tick;
}
