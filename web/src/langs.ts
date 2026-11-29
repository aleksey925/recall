const isoCodes =
  'aa ab ae af ak am an ar as av ay az ba be bg bi bm bn bo br bs ca ce ch co cr cs cu cv cy da de dv dz ee el en eo es et eu fa ff fi ' +
  'fj fo fr fy ga gd gl gn gu gv ha he hi ho hr ht hu hy hz ia id ie ig ii ik io is it iu ja jv ka kg ki kj kk kl km kn ko kr ks ku ' +
  'kv kw ky la lb lg li ln lo lt lu lv mg mh mi mk ml mn mr ms mt my na nb nd ne ng nl nn no nr nv ny oc oj om or os pa pi pl ps pt ' +
  'qu rm rn ro ru rw sa sc sd se sg si sk sl sm sn so sq sr ss st su sv sw ta te tg th ti tk tl tn to tr ts tt tw ty ug uk ur uz ve ' +
  'vi vo wa wo xh yi yo za zh zu';

export interface Language {
  code: string;
  name: string;
  endonym: string;
}

function namesIn(locale: string): Intl.DisplayNames | null {
  try {
    return new Intl.DisplayNames([locale], { type: 'language' });
  } catch {
    return null;
  }
}

const english = namesIn('en');

export function cleanLang(code: string): string | null {
  try {
    return Intl.getCanonicalLocales(code.trim())[0] ?? null;
  } catch {
    return null;
  }
}

export function langName(code: string): string {
  try {
    return english?.of(code) ?? code;
  } catch {
    return code;
  }
}

function endonym(code: string, name: string): string {
  try {
    if (Intl.DisplayNames.supportedLocalesOf([code]).length === 0) {
      return '';
    }
    const own = namesIn(code)?.of(code) ?? '';
    return own === name || own === code ? '' : own;
  } catch {
    return '';
  }
}

export function language(code: string): Language {
  const name = langName(code);
  return { code, name, endonym: endonym(code, name) };
}

let all: Language[] | null = null;

export function allLanguages(): Language[] {
  if (all === null) {
    const named = new Map<string, Language>();
    for (const code of isoCodes.split(' ')) {
      const lang = language(code);
      if (lang.name !== code && !named.has(lang.name)) {
        named.set(lang.name, lang);
      }
    }
    all = [...named.values()].sort((a, b) => a.name.localeCompare(b.name, 'en'));
  }
  return all;
}

export function searchLanguages(query: string): Language[] {
  const q = query.trim().toLocaleLowerCase();
  if (q === '') {
    return allLanguages();
  }
  const rank = (l: Language): number => {
    const names = [l.name, l.endonym].map((text) => text.toLocaleLowerCase());
    if (l.code.toLowerCase() === q) {
      return 0;
    }
    if (names.some((text) => text.startsWith(q))) {
      return 1;
    }
    return names.some((text) => text.includes(q)) ? 2 : 3;
  };
  return allLanguages()
    .map((l) => ({ l, at: rank(l) }))
    .filter((entry) => entry.at < 3)
    .sort((a, b) => a.at - b.at)
    .map((entry) => entry.l);
}

export function baseLang(code: string): string {
  return code.split('-')[0] ?? code;
}

export function browserLanguages(): string[] {
  const list = typeof navigator === 'undefined' ? [] : navigator.languages;
  return [...new Set(list.map((code) => cleanLang(baseLang(code))).filter((code): code is string => code !== null))];
}

export function langLabel(code: string): string {
  return baseLang(code).slice(0, 2).toUpperCase();
}
