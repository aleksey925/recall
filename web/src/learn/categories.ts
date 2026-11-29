import type { Category, Word } from '../api/types';

export function byLang(list: readonly Category[]): [string, Category[]][] {
  const res = new Map<string, Category[]>();
  for (const category of list) {
    res.set(category.lang, [...(res.get(category.lang) ?? []), category]);
  }
  return [...res.entries()];
}

export function ownFirst(list: readonly Category[]): Category[][] {
  return [list.filter((c) => !c.library), list.filter((c) => c.library)].filter((part) => part.length > 0);
}

export function usableLang(lang: string, langs: readonly string[]): string {
  return langs.includes(lang) ? lang : '';
}

export function compareCategories(a: Category, b: Category): number {
  return a.lang.localeCompare(b.lang) || Number(a.library) - Number(b.library) || a.name.localeCompare(b.name);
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
