import type { Action, ActionKind, Direction } from '../api/types';
import type { Session } from '../offline/session';

import { nowSeconds } from './day';

export interface ActionTarget {
  word_id?: number;
  direction?: Direction;
  category_id?: number;
  ref_id?: string;
}

export function newAction(kind: ActionKind, target: ActionTarget): Action {
  return { id: crypto.randomUUID(), action: kind, at: nowSeconds(), ...target };
}

export async function act(session: Session, kind: ActionKind, target: ActionTarget): Promise<Action> {
  const action = newAction(kind, target);
  await session.sync.enqueue(action);
  return action;
}

export async function undoAction(session: Session, action: Action): Promise<void> {
  if (!(await session.sync.cancel(action.id))) {
    await act(session, 'undo', { ref_id: action.id });
  }
}
