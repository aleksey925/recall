import { useEffect, useState } from 'react';

import { speech } from './speech';

export function useVoices(langs: readonly string[]): ReadonlySet<string> {
  const key = [...new Set(langs)].sort().join(',');
  const [ready, setReady] = useState<ReadonlySet<string>>(new Set());
  useEffect(() => {
    let alive = true;
    const wanted = key === '' ? [] : key.split(',');
    void Promise.all(wanted.map(async (lang) => ((await speech.canSpeak(lang)) ? lang : null))).then((res) => {
      if (alive) {
        setReady(new Set(res.filter((lang): lang is string => lang !== null)));
      }
    });
    return () => {
      alive = false;
    };
  }, [key]);
  return ready;
}

export function useCanSpeak(lang: string): boolean {
  return useVoices([lang]).has(lang);
}
