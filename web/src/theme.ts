import dark from '../../internal/theme/themes/dark.json';
import light from '../../internal/theme/themes/light.json';

export type ThemeChoice = 'auto' | 'light' | 'dark';
export type Scheme = 'light' | 'dark';

export const themeKey = 'recall.theme';
const attribute = 'data-recall-theme';
const darkQuery = '(prefers-color-scheme: dark)';

export const barColors: Record<Scheme, string> = { light: light.palette.bg, dark: dark.palette.bg };

type Listener = () => void;
const listeners = new Set<Listener>();

export function themeChoice(): ThemeChoice {
  try {
    const value = localStorage.getItem(themeKey);
    return value === 'light' || value === 'dark' ? value : 'auto';
  } catch {
    return 'auto';
  }
}

export function resolvedScheme(choice: ThemeChoice = themeChoice()): Scheme {
  if (choice !== 'auto') {
    return choice;
  }
  return typeof matchMedia !== 'undefined' && matchMedia(darkQuery).matches ? 'dark' : 'light';
}

function updateBars(choice: ThemeChoice): void {
  const metas = document.querySelectorAll<HTMLMetaElement>('meta[name="theme-color"]');
  for (const meta of metas) {
    const media = meta.dataset.media ?? meta.getAttribute('media') ?? '';
    meta.dataset.media = media;
    if (choice === 'auto') {
      meta.setAttribute('media', media);
      meta.content = media.includes('dark') ? barColors.dark : barColors.light;
    } else {
      meta.removeAttribute('media');
      meta.content = barColors[choice];
    }
  }
}

export function applyTheme(choice: ThemeChoice): void {
  const root = document.documentElement;
  if (choice === 'auto') {
    root.removeAttribute(attribute);
  } else {
    root.setAttribute(attribute, choice);
  }
  updateBars(choice);
  for (const listener of listeners) {
    listener();
  }
}

export function setThemeChoice(choice: ThemeChoice): void {
  try {
    if (choice === 'auto') {
      localStorage.removeItem(themeKey);
    } else {
      localStorage.setItem(themeKey, choice);
    }
  } catch {
    return;
  } finally {
    applyTheme(choice);
  }
}

export function subscribeTheme(listener: Listener): () => void {
  listeners.add(listener);
  const media = typeof matchMedia === 'undefined' ? null : matchMedia(darkQuery);
  media?.addEventListener('change', listener);
  const onStorage = (event: StorageEvent): void => {
    if (event.key === themeKey) {
      applyTheme(themeChoice());
    }
  };
  window.addEventListener('storage', onStorage);
  return () => {
    listeners.delete(listener);
    media?.removeEventListener('change', listener);
    window.removeEventListener('storage', onStorage);
  };
}
