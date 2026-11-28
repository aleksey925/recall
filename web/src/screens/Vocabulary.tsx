import { CaretRight, MagnifyingGlass, Plus } from '@phosphor-icons/react';
import { useMemo, useState } from 'react';
import { useNavigate } from 'react-router';

import { compareCategories, recall, remember, sourceLabel, sourceOf, wordCount } from '../learn/categories';
import { categoryPercent } from '../learn/status';
import { langName } from '../langs';
import { useLocal, useOnline, useSession } from '../offline/hooks';
import { LangChip, OfflineNote } from '../shell/Bits';
import { Group, Row, Title } from '../shell/List';
import { Sheet } from '../shell/Sheet';
import shell from '../shell/shell.module.css';
import ui from '../shell/ui.module.css';
import { t } from '../strings';

import { CategorySheet } from './CategorySheet';
import v from './vocab.module.css';

type Filter = 'all' | 'mine' | 'shared' | 'builtin';

const filters: readonly { value: Filter; label: string }[] = [
  { value: 'all', label: 'All' },
  { value: 'mine', label: 'Mine' },
  { value: 'shared', label: 'Shared' },
  { value: 'builtin', label: 'Built-in' },
];

const filterKey = 'recall.vocabulary.filter';
const langKey = 'recall.vocabulary.lang';

export function Vocabulary() {
  const { user } = useSession();
  const state = useLocal();
  const online = useOnline();
  const navigate = useNavigate();
  const [filter, setFilter] = useState<Filter>(() => recall(filterKey, 'all') as Filter);
  const [lang, setLang] = useState(() => recall(langKey, ''));
  const [langSheet, setLangSheet] = useState(false);
  const [newCategory, setNewCategory] = useState(false);

  const all = useMemo(() => [...state.categories.values()].sort(compareCategories(user)), [state.categories, state.version, user]);
  const langs = useMemo(() => [...new Set(all.map((c) => c.lang))].sort(), [all]);
  const shown = all.filter((c) => {
    const source = sourceOf(c, user);
    const byFilter =
      filter === 'all' ||
      (filter === 'mine' && (source === 'mine' || source === 'sharedByYou')) ||
      (filter === 'shared' && (source === 'sharedByYou' || source === 'others')) ||
      (filter === 'builtin' && source === 'builtin');
    return byFilter && (lang === '' || c.lang === lang);
  });

  const choose = (value: Filter) => {
    setFilter(value);
    remember(filterKey, value);
  };
  const chooseLang = (value: string) => {
    setLang(value);
    remember(langKey, value);
    setLangSheet(false);
  };

  return (
    <>
      <div className={v.titleRow}>
        <Title>{t.screens.vocabulary}</Title>
        <button type="button" className={ui.pill} disabled={!online} onClick={() => navigate('/import')} data-testid="import">
          Import
        </button>
      </div>
      <button type="button" className={`${ui.search} ${v.searchButton}`} onClick={() => navigate('/search')} data-testid="search-open">
        <MagnifyingGlass size={20} />
        Search words…
      </button>
      <div className={ui.chips}>
        {filters.map((f) => (
          <button
            key={f.value}
            type="button"
            className={filter === f.value ? `${ui.filterChip} ${ui.filterChipActive}` : ui.filterChip}
            onClick={() => choose(f.value)}
            data-testid={`filter-${f.value}`}
          >
            {f.label}
          </button>
        ))}
        <button type="button" className={ui.filterChip} onClick={() => setLangSheet(true)} data-testid="filter-lang">
          {lang === '' ? 'All languages' : <LangChip lang={lang} />}
          <CaretRight size={14} />
        </button>
      </div>
      {!online && <OfflineNote text="Adding and editing words works online. Learning and search work offline." />}
      <Group>
        <Row icon={<Plus size={24} className={ui.check} />} onClick={() => setNewCategory(true)} disabled={!online} testId="add-category">
          Add category
        </Row>
        {shown.map((c) => {
          const words = (state.wordsByCategory.get(c.id) ?? []).map((id) => state.words.get(id)).filter((w) => w !== undefined);
          const percent = categoryPercent(words, state.cards, state.settings);
          return (
            <Row
              key={c.id}
              icon={<LangChip lang={c.lang} neutral={c.lang !== shown[0]?.lang} />}
              hint={`${wordCount(words.length)} · ${sourceLabel(c, user)}`}
              end={percent === null ? undefined : <span className={v.percent}>{percent}</span>}
              to={`/vocabulary/${c.id}`}
              testId="category-row"
            >
              {c.name}
            </Row>
          );
        })}
      </Group>
      {shown.length === 0 && <p className={ui.empty}>No categories yet</p>}
      <button type="button" className={ui.fab} disabled={!online} onClick={() => navigate('/words/new')} data-testid="add-word">
        <Plus size={20} weight="bold" />
        Word
      </button>
      <Sheet open={langSheet} onClose={() => setLangSheet(false)}>
        <Group>
          <Row onClick={() => chooseLang('')} end={lang === '' ? '✓' : undefined}>
            All languages
          </Row>
          {langs.map((code) => (
            <Row key={code} icon={<LangChip lang={code} />} onClick={() => chooseLang(code)} end={lang === code ? '✓' : undefined}>
              {langName(code)}
            </Row>
          ))}
        </Group>
      </Sheet>
      <CategorySheet open={newCategory} onClose={() => setNewCategory(false)} onSaved={(id) => navigate(`/vocabulary/${id}`)} />
      <div className={shell.spacerBottom} />
    </>
  );
}
