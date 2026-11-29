import { MagnifyingGlass, Plus, X, XCircle } from '@phosphor-icons/react';
import { useLayoutEffect, useRef, useState } from 'react';
import { Outlet, useLocation, useNavigate, useSearchParams } from 'react-router';

import { byLang, recall, remember, usableLang } from '../learn/categories';
import { useOnline } from '../offline/hooks';
import { maxQuery } from '../search/search';
import { OfflineNote } from '../shell/Bits';
import { Group, Header, Row, Title } from '../shell/List';
import { historyIndex } from '../shell/nav';
import { planMotion } from '../shell/screenMotion';
import ui from '../shell/ui.module.css';
import { t } from '../strings';

import { CategoryCount, CategoryRow, LangFilter, LangSection, useSortedCategories } from './CategoryList';
import { CategoryMenu } from './CategoryMenu';
import { CategorySheet } from './CategorySheet';
import s from './search.module.css';
import v from './vocab.module.css';

const langKey = 'recall.vocabulary.lang';

export interface SearchText {
  text: string;
}

export function VocabularyLayout() {
  const online = useOnline();
  const navigate = useNavigate();
  const searching = useLocation().pathname === '/search';
  const [params] = useSearchParams();
  const [text, setText] = useState(() => (searching ? (params.get('q') ?? '') : ''));
  const input = useRef<HTMLInputElement>(null);
  const opening = useRef(false);

  useLayoutEffect(() => {
    opening.current = false;
    if (searching) {
      const q = params.get('q');
      if (q !== null) {
        setText(q);
      }
      input.current?.focus();
    } else {
      setText('');
      input.current?.blur();
    }
  }, [searching]);

  const open = () => {
    if (!searching && !opening.current) {
      opening.current = true;
      planMotion('none');
      void navigate('/search');
    }
  };
  const close = () => {
    planMotion('none');
    if (historyIndex() > 0) {
      void navigate(-1);
    } else {
      void navigate('/vocabulary', { replace: true });
    }
  };

  return (
    <>
      {!searching && (
        <Header>
          <Title>{t.screens.vocabulary}</Title>
          <button type="button" className={ui.pill} disabled={!online} onClick={() => navigate('/import')} data-testid="import">
            Import
          </button>
        </Header>
      )}
      <div className={searching ? s.top : undefined}>
        <label className={searching ? s.field : `${ui.search} ${v.searchField}`}>
          <MagnifyingGlass size={searching ? 22 : 20} />
          <input
            ref={input}
            className={searching ? s.input : v.searchInput}
            value={text}
            maxLength={maxQuery}
            placeholder="Search words…"
            aria-label="Search words"
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            enterKeyHint="search"
            onClick={open}
            onChange={(e) => {
              setText(e.target.value);
              open();
            }}
            data-testid={searching ? 'search-input' : 'search-open'}
          />
          {searching && text !== '' && (
            <button
              type="button"
              className={s.clear}
              aria-label="Clear"
              onClick={() => {
                setText('');
                input.current?.focus();
              }}
            >
              <XCircle size={24} weight="fill" />
            </button>
          )}
        </label>
        {searching && (
          <button type="button" className={s.close} aria-label="Close search" onClick={close} data-testid="search-close">
            <X size={26} />
          </button>
        )}
      </div>
      <Outlet context={{ text } satisfies SearchText} />
    </>
  );
}

export function Vocabulary() {
  const online = useOnline();
  const navigate = useNavigate();
  const [savedLang, setLang] = useState(() => recall(langKey, ''));
  const [newCategory, setNewCategory] = useState(false);
  const [menu, setMenu] = useState<number | null>(null);

  const { all, langs } = useSortedCategories();
  const lang = usableLang(savedLang, langs);
  const shown = all.filter((c) => lang === '' || c.lang === lang);

  const chooseLang = (value: string) => {
    setLang(value);
    remember(langKey, value);
  };

  return (
    <>
      <div className={v.filters}>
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
        <LangSection
          key={code}
          lang={code}
          aside={<CategoryCount count={list.length} />}
          list={list}
          row={(c) => <CategoryRow key={c.id} category={c} to={`/vocabulary/${c.id}`} onMenu={() => setMenu(c.id)} testId="category-row" />}
        />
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
