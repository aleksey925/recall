import type { Category, Word } from '../api/types';

export type Source = 'mine' | 'sharedByYou' | 'builtin' | 'others';

export function sourceOf(c: Category, user: string): Source {
  if (c.owner === null) {
    return 'builtin';
  }
  if (c.owner !== user) {
    return 'others';
  }
  return c.shared ? 'sharedByYou' : 'mine';
}

export function sourceTag(c: Category, user: string): string {
  switch (sourceOf(c, user)) {
    case 'mine':
      return ' · Mine';
    case 'sharedByYou':
    case 'others':
      return ' · Shared';
    case 'builtin':
      return '';
  }
}

export function byLang(list: readonly Category[]): [string, Category[]][] {
  const res = new Map<string, Category[]>();
  for (const category of list) {
    res.set(category.lang, [...(res.get(category.lang) ?? []), category]);
  }
  return [...res.entries()];
}

export function usableLang(lang: string, langs: readonly string[]): string {
  return langs.includes(lang) ? lang : '';
}

const sourceOrder: Record<Source, number> = { mine: 0, sharedByYou: 0, builtin: 1, others: 2 };

export function compareCategories(user: string) {
  return (a: Category, b: Category): number =>
    a.lang.localeCompare(b.lang) ||
    sourceOrder[sourceOf(a, user)] - sourceOrder[sourceOf(b, user)] ||
    a.name.localeCompare(b.name);
}

export function wordCount(n: number): string {
  return n === 1 ? '1 word' : `${n} words`;
}

export function remember(key: string, value: string): void {
  try {
    localStorage.setItem(key, value);
  } catch {
    return;
  }
}

export function recall(key: string, fallback: string): string {
  try {
    return localStorage.getItem(key) ?? fallback;
  } catch {
    return fallback;
  }
}

export function categoriesOf(word: Word, categories: ReadonlyMap<number, Category>): Category[] {
  return word.categories.map((id) => categories.get(id)).filter((c): c is Category => c !== undefined);
}

export function categoryNames(word: Word, categories: ReadonlyMap<number, Category>): string {
  return categoriesOf(word, categories)
    .map((c) => c.name)
    .join(', ');
}
