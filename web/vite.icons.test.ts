import { describe, expect, test } from 'vitest';

import { keepWeights, usedWeights } from './vite.icons.ts';

function iconModule(names: readonly string[]): string {
  const entries = names.map((name, i) => `  [\n    "${name}",\n    a.createElement("path", { d: "M${i}" })\n  ]${i < names.length - 1 ? ',' : ''}`);
  return ['import * as a from "react";', 'const e = new Map([', ...entries, ']);', 'export {', '  e as default', '};'].join('\n');
}

describe('usedWeights', () => {
  test('are the literal weights in the sources and regular', () => {
    // arrange
    const sources = ['<Check weight="bold" />', '<X size={18} />\n<Play weight="fill" />\n<Gear weight="bold" />'];

    // act
    const used = usedWeights(sources);

    // assert
    expect(used).toEqual(new Set(['regular', 'bold', 'fill']));
  });

  test('stop the build on a weight that is not a literal', () => {
    // act & assert
    expect(() => usedWeights(['<Check weight={on ? "fill" : "regular"} />'])).toThrow(/string literal/);
  });
});

describe('keepWeights', () => {
  test('leaves only the kept weights in an icon module', () => {
    // arrange
    const code = iconModule(['bold', 'duotone', 'fill', 'light', 'regular', 'thin']);

    // act
    const kept = keepWeights(code, new Set(['regular', 'fill']));

    // assert
    expect(kept).toBe(
      [
        'import * as a from "react";',
        'const e = new Map([',
        '  [\n    "fill",\n    a.createElement("path", { d: "M2" })\n  ],',
        '  [\n    "regular",\n    a.createElement("path", { d: "M4" })\n  ],',
        ']);',
        'export {',
        '  e as default',
        '};',
      ].join('\n'),
    );
  });

  test('stop the build on an icon module of an unknown shape', () => {
    // act & assert
    expect(() => keepWeights(iconModule(['regular']), new Set(['regular']))).toThrow(/expected/);
  });
});
