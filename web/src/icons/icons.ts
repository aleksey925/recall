import list from '../../../internal/icons/icons.json';

export interface CategoryIcon {
  id: string;
  group: string;
  keywords: string[];
  url: string;
}

const urls = import.meta.glob<string>('./svg/*.svg', { query: '?url', import: 'default', eager: true });

export const icons: readonly CategoryIcon[] = list.map((entry) => ({ ...entry, url: urls[`./svg/${entry.id}.svg`] ?? '' }));

export const iconGroups: readonly { key: string; label: string }[] = [
  { key: 'general', label: 'General' },
  { key: 'food', label: 'Food' },
  { key: 'nature', label: 'Nature' },
  { key: 'people', label: 'People' },
  { key: 'home', label: 'Home' },
  { key: 'study', label: 'Study' },
  { key: 'work', label: 'Work' },
  { key: 'travel', label: 'Travel' },
  { key: 'health', label: 'Health' },
  { key: 'culture', label: 'Culture' },
  { key: 'other', label: 'Other' },
];

export const defaultIcon = 'notebook';

export function iconUrl(id: string | null | undefined): string | undefined {
  return icons.find((icon) => icon.id === id)?.url;
}

function singular(word: string): string {
  if (word.endsWith('ies')) {
    return `${word.slice(0, -3)}y`;
  }
  return word.endsWith('s') ? word.slice(0, -1) : word;
}

export function suggestIcons(title: string, limit = 6): CategoryIcon[] {
  const words = title.toLowerCase().split(/[^\p{L}]+/u).filter((w) => w.length >= 2);
  const found: CategoryIcon[] = [];
  for (const word of words) {
    const forms = [word, singular(word)];
    for (const icon of icons) {
      const fits = icon.keywords.some((k) => forms.includes(k) || (word.length >= 4 && k.startsWith(word)));
      if (fits && !found.includes(icon)) {
        found.push(icon);
      }
    }
  }
  return found.slice(0, limit);
}

export function searchIcons(query: string): CategoryIcon[] {
  const q = query.trim().toLowerCase();
  if (q === '') {
    return [...icons];
  }
  return icons.filter((icon) => icon.id.includes(q) || icon.keywords.some((k) => k.includes(q)));
}

export function initials(name: string): string {
  return [...(name.trim().split(/\s+/)[0] ?? '')].slice(0, 3).join('');
}
