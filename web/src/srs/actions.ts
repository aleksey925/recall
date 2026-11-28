import type { Action } from '../api/types';
import type { LocalState } from '../offline/copy';

import { apply, type Change, type Progress } from './apply';

export function applyAction(progress: Progress, action: Action, state: LocalState, history: Map<string, Change>): Change | null {
  return apply(
    progress,
    action,
    { user: state.user, masteredDays: state.settings.mastered_days, reviewBothWays: state.settings.review_both_ways },
    {
      wordExists: (id) => {
        const word = state.words.get(id);
        return word !== undefined && state.categories.has(word.category_id);
      },
      categoryReadable: (id) => state.categories.has(id),
      prev: (id) => history.get(id),
    },
  );
}
