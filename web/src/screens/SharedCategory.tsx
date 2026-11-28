import { useMemo } from 'react';

import type { Category, Word } from '../api/types';
import { useLocal } from '../offline/hooks';
import { BackHeader, LangChip } from '../shell/Bits';

import { WordList } from './Category';

export function SharedCategory({ category }: { category: Category }) {
  const state = useLocal();
  const words = useMemo(
    () =>
      (state.wordsByCategory.get(category.id) ?? []).map((id) => state.words.get(id)).filter((w): w is Word => w !== undefined),
    [state.wordsByCategory, state.words, category.id],
  );
  return (
    <>
      <BackHeader
        title={
          <>
            <LangChip lang={category.lang} />
            <span>{category.name}</span>
          </>
        }
      />
      <WordList words={words} lang={category.lang} />
    </>
  );
}
