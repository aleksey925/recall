const articles = new Set(['ο', 'η', 'το', 'οι', 'τα', 'the', 'a', 'an']);
const mark = /\p{Mn}/u;
const punct = /\p{P}/u;
const space = /\s/u;

function fold(ch: string): string {
  if (ch === 'ς') {
    return 'σ';
  }
  if (ch === 'ё') {
    return 'е';
  }
  return ch;
}

export function norm(input: string): string {
  let out = '';
  let pendingSpace = false;
  const write = (ch: string) => {
    if (pendingSpace && out !== '') {
      out += ' ';
    }
    out += ch;
    pendingSpace = false;
  };
  for (const ch of input.toLowerCase()) {
    if (ch === 'й') {
      write(ch);
    } else if (space.test(ch)) {
      pendingSpace = true;
    } else {
      for (const part of ch.normalize('NFD')) {
        if (mark.test(part) || punct.test(part)) {
          continue;
        }
        write(fold(part));
      }
    }
  }
  const cut = out.indexOf(' ');
  if (cut > 0 && articles.has(out.slice(0, cut))) {
    return out.slice(cut + 1);
  }
  return out;
}
