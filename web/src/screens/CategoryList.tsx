import { CaretDown, Check, Globe } from '@phosphor-icons/react';
import { type ReactNode, useState } from 'react';

import type { Category } from '../api/types';
import { IconTile } from '../icons/IconTile';
import { sourceOf, wordCount } from '../learn/categories';
import { categoryProgress } from '../learn/status';
import { langName } from '../langs';
import { useLocal, useSession } from '../offline/hooks';
import { LangChip } from '../shell/Bits';
import { Group, Row } from '../shell/List';
import { Sheet } from '../shell/Sheet';
import ui from '../shell/ui.module.css';

import s from './categoryList.module.css';

export function byLang(list: readonly Category[]): [string, Category[]][] {
  const res = new Map<string, Category[]>();
  for (const category of list) {
    res.set(category.lang, [...(res.get(category.lang) ?? []), category]);
  }
  return [...res.entries()];
}

function sourceTag(c: Category, user: string): string {
  switch (sourceOf(c, user)) {
    case 'mine':
      return ' · Mine';
    case 'sharedByYou':
    case 'others':
      return ' · Shared';
    case 'builtin':
      return '';
  }
}

function percentClass(percent: number): string | undefined {
  if (percent === 0) {
    return `${s.percent} ${s.percentNone}`;
  }
  return percent === 100 ? `${s.percent} ${s.percentDone}` : s.percent;
}

export function LangSection({ lang, aside, children }: { lang: string; aside: ReactNode; children: ReactNode }) {
  return (
    <section className={s.section} data-testid="lang-section">
      <div className={s.head}>
        <span>{langName(lang)}</span>
        {aside}
      </div>
      <Group>{children}</Group>
    </section>
  );
}

export function CategoryCount({ count }: { count: number }) {
  return <span className={s.count}>{count === 1 ? '1 category' : `${count} categories`}</span>;
}

interface RowProps {
  category: Category;
  after?: ReactNode;
  to?: string;
  onClick?: () => void;
  testId: string;
}

export function CategoryRow({ category, after, to, onClick, testId }: RowProps) {
  const { user } = useSession();
  const state = useLocal();
  const words = (state.wordsByCategory.get(category.id) ?? []).map((id) => state.words.get(id)).filter((w) => w !== undefined);
  const percent = categoryProgress(words, state.cards, state.settings);
  return (
    <Row
      icon={<IconTile icon={category.icon} name={category.name} />}
      hint={`${wordCount(words.length)}${sourceTag(category, user)}`}
      end={
        <>
          <span className={percentClass(percent)}>{percent}%</span>
          {after}
        </>
      }
      to={to}
      onClick={onClick}
      testId={testId}
    >
      {category.name}
    </Row>
  );
}

export function LangFilter({ value, langs, onChange }: { value: string; langs: readonly string[]; onChange: (lang: string) => void }) {
  const [open, setOpen] = useState(false);
  const pick = (code: string) => {
    onChange(code);
    setOpen(false);
  };
  return (
    <>
      <button type="button" className={ui.filterChip} onClick={() => setOpen(true)} data-testid="filter-lang">
        <Globe size={16} />
        <span className={s.langLabel}>{value === '' ? 'All languages' : langName(value)}</span>
        <CaretDown size={12} />
      </button>
      <Sheet open={open} onClose={() => setOpen(false)}>
        <Group>
          <Row icon={<Globe size={24} />} onClick={() => pick('')} end={value === '' ? <Check size={20} className={ui.check} /> : undefined} testId="lang-all">
            All languages
          </Row>
          {langs.map((code) => (
            <Row
              key={code}
              icon={<LangChip lang={code} neutral={code !== value} />}
              onClick={() => pick(code)}
              end={value === code ? <Check size={20} className={ui.check} /> : undefined}
              testId={`lang-${code}`}
            >
              {langName(code)}
            </Row>
          ))}
        </Group>
      </Sheet>
    </>
  );
}
