import { MagnifyingGlass, Plus } from '@phosphor-icons/react';
import { useState } from 'react';
import { useNavigate } from 'react-router';

import { byLang, recall, remember, sourceOf, usableLang } from '../learn/categories';
import { useOnline, useSession } from '../offline/hooks';
import { OfflineNote } from '../shell/Bits';
import { Group, Header, Row, Title } from '../shell/List';
import ui from '../shell/ui.module.css';
import { t } from '../strings';

import { CategoryCount, CategoryRow, LangFilter, LangSection, useSortedCategories } from './CategoryList';
import { CategoryMenu } from './CategoryMenu';
import { CategorySheet } from './CategorySheet';
import v from './vocab.module.css';

type Filter = 'all' | 'mine' | 'shared';

const filters: readonly { value: Filter; label: string }[] = [
  { value: 'all', label: 'All' },
  { value: 'mine', label: 'Mine' },
  { value: 'shared', label: 'Shared' },
];

const filterKey = 'recall.vocabulary.filter';
const langKey = 'recall.vocabulary.lang';

function savedFilter(): Filter {
  const saved = recall(filterKey, 'all');
  return filters.find((f) => f.value === saved)?.value ?? 'all';
}

export function Vocabulary() {
  const { user } = useSession();
  const online = useOnline();
  const navigate = useNavigate();
  const [filter, setFilter] = useState<Filter>(savedFilter);
  const [savedLang, setLang] = useState(() => recall(langKey, ''));
  const [newCategory, setNewCategory] = useState(false);
  const [menu, setMenu] = useState<number | null>(null);

  const { all, langs } = useSortedCategories();
  const lang = usableLang(savedLang, langs);
  const shown = all.filter((c) => {
    const source = sourceOf(c, user);
    const byFilter =
      filter === 'all' ||
      (filter === 'mine' && (source === 'mine' || source === 'sharedByYou')) ||
      (filter === 'shared' && (source === 'sharedByYou' || source === 'others'));
    return byFilter && (lang === '' || c.lang === lang);
  });

  const choose = (value: Filter) => {
    setFilter(value);
    remember(filterKey, value);
  };
  const chooseLang = (value: string) => {
    setLang(value);
    remember(langKey, value);
  };

  return (
    <>
      <Header>
        <Title>{t.screens.vocabulary}</Title>
        <button type="button" className={ui.pill} disabled={!online} onClick={() => navigate('/import')} data-testid="import">
          Import
        </button>
      </Header>
      <button type="button" className={`${ui.search} ${v.searchButton}`} onClick={() => navigate('/search')} data-testid="search-open">
        <MagnifyingGlass size={20} />
        Search words…
      </button>
      <div className={v.filters}>
        <div className={v.chips}>
          {filters.map((f) => (
            <button
              key={f.value}
              type="button"
              className={filter === f.value ? `${ui.filterChip} ${ui.filterChipActive}` : ui.filterChip}
              aria-pressed={filter === f.value}
              onClick={() => choose(f.value)}
              data-testid={`filter-${f.value}`}
            >
              {f.label}
            </button>
          ))}
        </div>
        <div className={v.langSlot}>
          <LangFilter value={lang} langs={langs} onChange={chooseLang} />
        </div>
      </div>
      {!online && <OfflineNote text="Adding and editing words works online. Learning and search work offline." />}
      <Group>
        <Row icon={<Plus size={24} />} onClick={() => setNewCategory(true)} disabled={!online} testId="add-category">
          <span className={v.add}>Add category</span>
        </Row>
      </Group>
      {byLang(shown).map(([code, list]) => (
        <LangSection key={code} lang={code} aside={<CategoryCount count={list.length} />}>
          {list.map((c) => (
            <CategoryRow key={c.id} category={c} to={`/vocabulary/${c.id}`} onMenu={() => setMenu(c.id)} testId="category-row" />
          ))}
        </LangSection>
      ))}
      {shown.length === 0 && <p className={ui.empty}>No categories yet</p>}
      <button type="button" className={ui.fab} disabled={!online} onClick={() => navigate('/words/new')} data-testid="add-word">
        <Plus size={20} weight="bold" />
        Word
      </button>
      <CategoryMenu categoryId={menu} onClose={() => setMenu(null)} />
      <CategorySheet
        open={newCategory}
        onClose={() => setNewCategory(false)}
        onSaved={(id) => navigate(`/vocabulary/${id}`)}
        defaultLang={lang}
      />
      <div className={v.listEnd} />
    </>
  );
}
