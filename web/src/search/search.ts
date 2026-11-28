import type { Word } from '../api/types';

import { norm } from './norm';

export const maxResults = 50;
export const maxQuery = 100;

export type Rank = 1 | 2 | 3 | 4 | 5;

export interface Hit {
  word: Word;
  rank: Rank;
  field: number;
  off: number;
  own: boolean;
}

interface Field {
  raw: string;
  rawTokens: string[];
  norm: string;
  tokens: string[];
}

interface Entry {
  word: Word;
  own: boolean;
  fields: Field[];
  termLength: number;
}

const collator = new Intl.Collator();

function field(text: string): Field {
  const raw = text.toLowerCase().trim();
  const normalized = norm(text);
  return {
    raw,
    rawTokens: raw.split(/[\s,;]+/u).filter((t) => t !== ''),
    norm: normalized,
    tokens: normalized === '' ? [] : normalized.split(' '),
  };
}

export function distance(a: string, b: string, limit: number): number {
  const x = [...a];
  const y = [...b];
  if (Math.abs(x.length - y.length) > limit) {
    return limit + 1;
  }
  const rows: number[][] = [];
  for (let i = 0; i <= x.length; i++) {
    const row = new Array<number>(y.length + 1).fill(0);
    row[0] = i;
    rows.push(row);
  }
  for (let j = 0; j <= y.length; j++) {
    (rows[0] as number[])[j] = j;
  }
  for (let i = 1; i <= x.length; i++) {
    const row = rows[i] as number[];
    const prev = rows[i - 1] as number[];
    let best = Infinity;
    for (let j = 1; j <= y.length; j++) {
      const cost = x[i - 1] === y[j - 1] ? 0 : 1;
      let v = Math.min((prev[j] as number) + 1, (row[j - 1] as number) + 1, (prev[j - 1] as number) + cost);
      if (i > 1 && j > 1 && x[i - 1] === y[j - 2] && x[i - 2] === y[j - 1]) {
        v = Math.min(v, ((rows[i - 2] as number[])[j - 2] as number) + 1);
      }
      row[j] = v;
      best = Math.min(best, v);
    }
    if (best > limit) {
      return limit + 1;
    }
  }
  return (rows[x.length] as number[])[y.length] as number;
}

export function allowedTypos(token: string): number {
  const length = [...token].length;
  if (length >= 8) {
    return 2;
  }
  return length >= 4 ? 1 : 0;
}

function tokenRank(raw: string, normalized: string, f: Field): { rank: Rank; off: number } | null {
  if (f.rawTokens.includes(raw) || f.raw === raw) {
    return { rank: 1, off: 0 };
  }
  if (f.tokens.includes(normalized) || f.norm === normalized) {
    return { rank: 2, off: 0 };
  }
  if (f.tokens.some((t) => t.startsWith(normalized)) || f.norm.startsWith(normalized)) {
    return { rank: 3, off: 0 };
  }
  if (f.norm.includes(normalized)) {
    return { rank: 4, off: 0 };
  }
  const limit = allowedTypos(normalized);
  if (limit === 0) {
    return null;
  }
  let off = limit + 1;
  for (const t of f.tokens) {
    off = Math.min(off, distance(normalized, t, limit));
  }
  return off <= limit ? { rank: 5, off } : null;
}

export class SearchIndex {
  private entries = new Map<number, Entry & { stamp: string }>();

  update(words: Iterable<Word>, isOwn: (w: Word) => boolean): void {
    const seen = new Set<number>();
    for (const word of words) {
      seen.add(word.id);
      const own = isOwn(word);
      const stamp = `${word.updated_at}:${word.rev}:${word.categories.join(",")}:${own}`;
      if (this.entries.get(word.id)?.stamp === stamp) {
        continue;
      }
      this.entries.set(word.id, {
        word,
        own,
        stamp,
        fields: [field(word.term), field(word.translation), field(word.transcription)],
        termLength: [...word.term].length,
      });
    }
    for (const id of this.entries.keys()) {
      if (!seen.has(id)) {
        this.entries.delete(id);
      }
    }
  }

  get size(): number {
    return this.entries.size;
  }

  search(query: string): Hit[] {
    const text = query.slice(0, maxQuery);
    const rawTokens = text.toLowerCase().split(/[\s,;]+/u).filter((t) => t !== '');
    const normTokens = rawTokens.map((t) => norm(t));
    const pairs = rawTokens.map((raw, i) => ({ raw, normalized: normTokens[i] ?? '' })).filter((p) => p.normalized !== '');
    if (pairs.length === 0) {
      return [];
    }
    const whole = text.toLowerCase().trim();
    const hits: { hit: Hit; termLength: number }[] = [];
    for (const entry of this.entries.values()) {
      let best: Hit | null = null;
      entry.fields.forEach((f, index) => {
        let rank: Rank = 1;
        let off = 0;
        if (f.raw !== whole) {
          for (const p of pairs) {
            const r = tokenRank(p.raw, p.normalized, f);
            if (r === null) {
              return;
            }
            rank = Math.max(rank, r.rank) as Rank;
            off = Math.max(off, r.off);
          }
        }
        if (best === null || rank < best.rank) {
          best = { word: entry.word, rank, field: index, off, own: entry.own };
        }
      });
      if (best !== null) {
        hits.push({ hit: best, termLength: entry.termLength });
      }
    }
    hits.sort(
      (a, b) =>
        a.hit.rank - b.hit.rank ||
        a.hit.field - b.hit.field ||
        Number(b.hit.own) - Number(a.hit.own) ||
        a.termLength - b.termLength ||
        collator.compare(a.hit.word.term, b.hit.word.term),
    );
    return hits.slice(0, maxResults).map((h) => h.hit);
  }
}

export function chip(hit: Hit): string | null {
  switch (hit.rank) {
    case 2:
      return 'accents ignored';
    case 3:
      return 'starts with';
    case 4:
      return 'contains';
    case 5:
      return hit.off === 1 ? '1 letter off' : `${hit.off} letters off`;
    default:
      return null;
  }
}
