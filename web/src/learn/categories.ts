import type { Category } from '../api/types';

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

export function sourceLabel(c: Category, user: string): string {
  switch (sourceOf(c, user)) {
    case 'mine':
      return 'Mine';
    case 'sharedByYou':
      return 'Shared by you';
    case 'builtin':
      return 'Built-in';
    case 'others':
      return `by ${c.owner ?? ''}`;
  }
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
