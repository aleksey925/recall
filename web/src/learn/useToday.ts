import { useEffect, useState } from 'react';

import { dayEnd, dayStart } from './day';

export function useToday(): number {
  const [day, setDay] = useState(() => dayStart().getTime());
  useEffect(() => {
    const check = () => setDay(dayStart().getTime());
    const timer = setTimeout(check, dayEnd().getTime() - Date.now() + 1000);
    const onVisible = () => document.visibilityState === 'visible' && check();
    document.addEventListener('visibilitychange', onVisible);
    return () => {
      clearTimeout(timer);
      document.removeEventListener('visibilitychange', onVisible);
    };
  }, [day]);
  return day;
}
