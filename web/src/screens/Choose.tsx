import { Check } from '@phosphor-icons/react';
import { useMemo } from 'react';
import { useSearchParams } from 'react-router';

import { act } from '../learn/act';
import { compareCategories, wordCount } from '../learn/categories';
import { categoryPercent } from '../learn/status';
import { langName } from '../langs';
import { useLocal, useSession } from '../offline/hooks';
import { LangChip, SheetHeader } from '../shell/Bits';
import { Row } from '../shell/List';
import { useBack, useSheetClose } from '../shell/nav';
import shell from '../shell/shell.module.css';
import ui from '../shell/ui.module.css';

import c from './choose.module.css';

export function Choose() {
  const session = useSession();
  const state = useLocal();
  const back = useBack('/');
  useSheetClose(back);
  const [query] = useSearchParams();
  const groups = useMemo(() => {
    const sorted = [...state.categories.values()].sort(compareCategories(session.user));
    const res = new Map<string, typeof sorted>();
    for (const category of sorted) {
      res.set(category.lang, [...(res.get(category.lang) ?? []), category]);
    }
    return [...res.entries()];
  }, [state.categories, session.user]);

  const toggle = (id: number) => void act(session, state.study.has(id) ? 'study_remove' : 'study_add', { category_id: id });
  const selectAll = (ids: number[]) => {
    for (const id of ids) {
      if (!state.study.has(id)) {
        void act(session, 'study_add', { category_id: id });
      }
    }
  };

  return (
    <div data-testid="choose">
      <SheetHeader title="Choose categories" action="Done" onAction={back} actionTestId="choose-done" />
      {(query.has('hint') || state.study.size === 0) && <p className={c.hint}>Choose what to learn</p>}
      {groups.map(([lang, list]) => (
        <section key={lang}>
          <div className={c.groupHead}>
            <LangChip lang={lang} />
            <span className={c.groupName}>{langName(lang)}</span>
            <button type="button" className={ui.link} onClick={() => selectAll(list.map((x) => x.id))}>
              Select all
            </button>
          </div>
          <div className={shell.group}>
            {list.map((category) => {
              const words = (state.wordsByCategory.get(category.id) ?? []).map((id) => state.words.get(id)).filter((w) => w !== undefined);
              const on = state.study.has(category.id);
              const percent = categoryPercent(words, state.cards, state.settings);
              return (
                <Row
                  key={category.id}
                  hint={`${wordCount(words.length)}${category.owner !== null && category.owner !== session.user ? ` · by ${category.owner}` : category.owner === null ? ' · Built-in' : ''}`}
                  end={
                    <>
                      {percent !== null && <span className={c.pct}>{percent}</span>}
                      <span className={on ? `${ui.box} ${ui.boxOn}` : ui.box} role="checkbox" aria-checked={on}>
                        {on && <Check size={16} weight="bold" />}
                      </span>
                    </>
                  }
                  onClick={() => toggle(category.id)}
                  testId="choose-row"
                >
                  {category.name}
                </Row>
              );
            })}
          </div>
        </section>
      ))}
      {groups.length === 0 && <p className={ui.empty}>No categories yet. Add one in Vocabulary.</p>}
    </div>
  );
}
