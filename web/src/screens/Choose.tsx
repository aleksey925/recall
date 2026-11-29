import { Check } from '@phosphor-icons/react';
import { useState } from 'react';

import { act } from '../learn/act';
import { usableLang } from '../learn/categories';
import { useLocal, useSession } from '../offline/hooks';
import { SheetHeader } from '../shell/Bits';
import { useBack, useSheetClose } from '../shell/nav';
import ui from '../shell/ui.module.css';
import { recall, remember } from '../storage';

import { CategoryRow, CategorySections, LangFilter, useSortedCategories } from './CategoryList';
import c from './choose.module.css';

const langKey = 'recall.choose.lang';

export function Choose() {
  const session = useSession();
  const state = useLocal();
  const back = useBack('/');
  useSheetClose(back);
  const [savedLang, setLang] = useState(() => recall(langKey, ''));
  const { all, langs } = useSortedCategories();
  const lang = usableLang(savedLang, langs);
  const shown = all.filter((x) => lang === '' || x.lang === lang);

  const chooseLang = (value: string) => {
    setLang(value);
    remember(langKey, value);
  };
  const toggle = (id: number) => void act(session, state.study.has(id) ? 'study_remove' : 'study_add', { category_id: id });
  const setAll = (ids: number[], on: boolean) => {
    for (const id of ids) {
      if (state.study.has(id) !== on) {
        void act(session, on ? 'study_add' : 'study_remove', { category_id: id });
      }
    }
  };

  return (
    <div data-testid="choose">
      <SheetHeader title="Choose categories" onClose={back} />
      <div className={c.filters}>
        <LangFilter value={lang} langs={langs} onChange={chooseLang} />
      </div>
      <CategorySections
        list={shown}
        aside={(list) => {
          const ids = list.map((x) => x.id);
          const allOn = ids.every((id) => state.study.has(id));
          return (
            <button type="button" className={c.selectAll} onClick={() => setAll(ids, !allOn)} data-testid={`select-all-${list[0]?.library === true ? 'library' : 'own'}-${list[0]?.lang}`}>
              {allOn ? 'Deselect all' : 'Select all'}
            </button>
          );
        }}
        row={(category) => {
          const on = state.study.has(category.id);
          return (
            <CategoryRow
              key={category.id}
              category={category}
              after={
                <span className={on ? `${ui.box} ${ui.boxOn} ${c.box}` : `${ui.box} ${c.box}`} role="checkbox" aria-checked={on}>
                  {on && <Check size={16} weight="bold" />}
                </span>
              }
              onClick={() => toggle(category.id)}
              testId="choose-row"
            />
          );
        }}
      />
      {all.length === 0 && <p className={ui.empty}>No categories yet. Add one in Vocabulary.</p>}
    </div>
  );
}
