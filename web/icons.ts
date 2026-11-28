import { readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

import { Resvg } from '@resvg/resvg-js';

const root = join(import.meta.dirname, '..');
const assets = join(root, 'internal', 'server', 'assets');

const palette = (JSON.parse(readFileSync(join(root, 'internal', 'theme', 'themes', 'light.json'), 'utf8')) as {
  palette: Record<string, string>;
}).palette;
const accent = palette.accent ?? '';
const onAccent = palette.onAccent ?? '';

const logo = readFileSync(join(assets, 'logo.svg'), 'utf8');
const inner = logo.replace(/^\s*<svg[^>]*>/, '').replace(/<\/svg>\s*$/, '');
const size = 64;
const middle = size / 2;

function icon(radius: number, scale: number): string {
  return [
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${size} ${size}">`,
    `<rect width="${size}" height="${size}" rx="${radius}" fill="${accent}"/>`,
    `<g color="${onAccent}" transform="translate(${middle} ${middle}) scale(${scale}) translate(${-middle} ${-middle})">`,
    inner,
    '</g></svg>',
    '',
  ].join('');
}

function png(svg: string, width: number): Buffer {
  return new Resvg(svg, { fitTo: { mode: 'width', value: width } }).render().asPng();
}

writeFileSync(join(assets, 'favicon.svg'), `${icon(14, 1)}\n`);
const files: ReadonlyArray<[string, number, number, number]> = [
  ['apple-touch-icon.png', 180, 0, 1],
  ['icon-192.png', 192, 0, 1],
  ['icon-512.png', 512, 0, 1],
  ['icon-maskable-512.png', 512, 0, 0.8],
];
for (const [name, width, radius, scale] of files) {
  writeFileSync(join(assets, 'icons', name), png(icon(radius, scale), width));
}
