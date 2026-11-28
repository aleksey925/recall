import type { Action } from '../api/types';
import type { LocalState, Progress } from '../offline/copy';

export function applyAction(progress: Progress, action: Action, _state: LocalState): void {
  switch (action.action) {
    case 'study_add':
      if (action.category_id !== undefined && !progress.study.has(action.category_id)) {
        progress.study.set(action.category_id, { category_id: action.category_id, added_at: action.at, rev: 0 });
      }
      break;
    case 'study_remove':
      if (action.category_id !== undefined) {
        progress.study.delete(action.category_id);
      }
      break;
    default:
      break;
  }
}
