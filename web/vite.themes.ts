import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

import type { Plugin } from 'vite';

const virtualId = 'virtual:recall-themes.css';
const themeAttribute = 'data-recall-theme';
const themesDir = resolve(import.meta.dirname, '../internal/theme/themes');

interface ThemeFile {
  scheme: 'light' | 'dark';
  fontSmoothing: string;
  palette: Record<string, string>;
}

function readTheme(id: 'light' | 'dark'): ThemeFile {
  const theme = JSON.parse(readFileSync(resolve(themesDir, `${id}.json`), 'utf8')) as ThemeFile;
  if (theme.scheme !== id) {
    throw new Error(`theme ${id}: scheme is ${theme.scheme}`);
  }
  return theme;
}

function declarations(theme: ThemeFile): string {
  const lines = Object.entries(theme.palette).map(([key, value]) => `  --recall-${key}: ${value};`);
  lines.push(`  --recall-font-smoothing: ${theme.fontSmoothing};`, `  color-scheme: ${theme.scheme};`);
  return lines.join('\n');
}

export function themesStylesheet(): string {
  const light = readTheme('light');
  const dark = readTheme('dark');
  const keys = (t: ThemeFile): string => Object.keys(t.palette).sort().join(' ');
  if (keys(light) !== keys(dark)) {
    throw new Error(`the themes name different tokens: light ${keys(light)}, dark ${keys(dark)}`);
  }
  for (const theme of [light, dark]) {
    for (const [key, value] of Object.entries(theme.palette)) {
      if (value.trim() === '') {
        throw new Error(`theme ${theme.scheme}: token ${key} is empty`);
      }
    }
  }
  return [
    `:root,\n:root[${themeAttribute}="light"] {\n${declarations(light)}\n}`,
    `:root[${themeAttribute}="dark"] {\n${declarations(dark)}\n}`,
    `@media (prefers-color-scheme: dark) {\n  :root:not([${themeAttribute}]) {\n${declarations(dark).replaceAll('\n', '\n  ')}\n  }\n}`,
    '',
  ].join('\n\n');
}

export function themes(emit: string): Plugin {
  return {
    name: 'recall-themes',
    resolveId(id) {
      return id === virtualId ? `\0${virtualId}` : undefined;
    },
    load(id) {
      return id === `\0${virtualId}` ? themesStylesheet() : undefined;
    },
    generateBundle() {
      this.emitFile({ type: 'asset', fileName: emit, source: themesStylesheet() });
    },
  };
}
