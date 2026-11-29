import { CaretDown, Check, Globe } from '@phosphor-icons/react';
import { type ReactNode, useMemo, useState } from 'react';

import type { Category } from '../api/types';
import { RowMark } from '../icons/IconTile';
import { byLang, categoryWords, compareCategories, ownFirst, wordCount } from '../learn/categories';
import { categoryProgress } from '../learn/status';
import { langName } from '../langs';
import { useCategories, useLocal } from '../offline/hooks';
import { LangChip } from '../shell/Bits';
import { Group, Row } from '../shell/List';
import { Sheet } from '../shell/Sheet';
import ui from '../shell/ui.module.css';

import s from './categoryList.module.css';

export function useSortedCategories(): { all: Category[]; langs: string[] } {
  const categories = useCategories();
  return useMemo(() => {
    const all = [...categories].sort(compareCategories);
    return { all, langs: [...new Set(all.map((c) => c.lang))].sort() };
  }, [categories]);
}

function percentClass(percent: number): string | undefined {
  if (percent === 0) {
    return `${s.percent} ${s.percentNone}`;
  }
  return percent === 100 ? `${s.percent} ${s.percentDone}` : s.percent;
}

interface CategorySectionsProps {
  list: readonly Category[];
  aside?: (list: Category[]) => ReactNode;
  row: (category: Category) => ReactNode;
}

export function CategorySections({ list, aside, row }: CategorySectionsProps) {
  return ownFirst(list).map((part) => {
    const library = part[0]?.library === true;
    return (
      <section key={library ? 'library' : 'own'} data-testid={library ? 'library-section' : 'own-section'}>
        <h2 className={s.kind}>{library ? 'Built-in' : 'My categories'}</h2>
        {byLang(part).map(([code, cats]) => (
          <div key={code} className={s.langSection} data-testid="lang-section">
            <Group label={langName(code)} aside={aside?.(cats)}>
              {cats.map(row)}
            </Group>
          </div>
        ))}
      </section>
    );
  });
}

function CategoryCheck({ on }: { on: boolean }) {
  return (
    <span className={on ? `${ui.box} ${ui.boxOn} ${s.box}` : `${ui.box} ${s.box}`}>
      {on && <Check size={16} weight="bold" />}
    </span>
  );
}

export function CategoryCount({ count }: { count: number }) {
  return <span className={s.count}>{count === 1 ? '1 category' : `${count} categories`}</span>;
}

interface RowProps {
  category: Category;
  checked?: boolean;
  to?: string;
  onClick?: () => void;
  onMenu?: () => void;
  testId: string;
}

export function CategoryRow({ category, checked, to, onClick, onMenu, testId }: RowProps) {
  const state = useLocal();
  const words = categoryWords(state, category.id);
  const percent = categoryProgress(words, state.cards, state.settings);
  return (
    <Row
      icon={<RowMark icon={category.icon} name={category.name} />}
      hint={wordCount(words.length)}
      end={
        <>
          <span className={percentClass(percent)}>{percent}%</span>
          {checked !== undefined && <CategoryCheck on={checked} />}
        </>
      }
      to={to}
      onClick={onClick}
      checked={checked}
      onMenu={onMenu}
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
      <button type="button" className={`${ui.filterChip} ${s.langPill}`} onClick={() => setOpen(true)} data-testid="filter-lang">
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
