import { readdirSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';

import type { Plugin } from 'vite';

const srcDir = resolve(import.meta.dirname, 'src');
const defsPath = /@phosphor-icons\/react\/dist\/defs\/\w+\.es\.js$/;
const weights = ['bold', 'duotone', 'fill', 'light', 'regular', 'thin'];

export function usedWeights(sources: readonly string[]): Set<string> {
  const used = new Set(['regular']);
  for (const code of sources) {
    for (const [attr, weight] of code.matchAll(/\bweight=(?:"(\w+)"|\{)/g)) {
      if (weight === undefined) {
        throw new Error(`an icon weight must be a string literal, found ${attr}`);
      }
      used.add(weight);
    }
  }
  return used;
}

export function keepWeights(code: string, keep: ReadonlySet<string>): string {
  const out: string[] = [];
  let entry: string[] | null = null;
  const found: string[] = [];
  for (const line of code.split('\n')) {
    if (entry === null) {
      if (line === '  [') {
        entry = [line];
      } else {
        out.push(line);
      }
      continue;
    }
    entry.push(line);
    if (/^ {2}\],?$/.test(line)) {
      const weight = /^ {4}"(\w+)",$/.exec(entry[1] ?? '')?.[1] ?? '';
      found.push(weight);
      if (keep.has(weight)) {
        out.push(...entry);
      }
      entry = null;
    }
  }
  if (found.sort().join() !== weights.join()) {
    throw new Error(`an icon module has the weights ${found.join()}, expected ${weights.join()}`);
  }
  return out.join('\n');
}

function sources(): string[] {
  return readdirSync(srcDir, { recursive: true, encoding: 'utf8' })
    .filter((name) => name.endsWith('.tsx'))
    .map((name) => readFileSync(resolve(srcDir, name), 'utf8'));
}

export function iconWeights(): Plugin {
  let keep = new Set(weights);
  return {
    name: 'recall-icon-weights',
    apply: 'build',
    buildStart() {
      keep = usedWeights(sources());
    },
    transform(code, id) {
      return defsPath.test(id) ? keepWeights(code, keep) : null;
    },
  };
}
