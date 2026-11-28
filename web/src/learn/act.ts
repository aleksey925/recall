import type { Action, ActionKind, Direction } from '../api/types';
import type { Session } from '../offline/session';

import { nowSeconds } from './day';

export interface ActionTarget {
  word_id?: number;
  direction?: Direction;
  category_id?: number;
  ref_id?: string;
}

export function actionId(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  bytes[6] = ((bytes[6] ?? 0) & 0x0f) | 0x40;
  bytes[8] = ((bytes[8] ?? 0) & 0x3f) | 0x80;
  const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('');
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

export function newAction(kind: ActionKind, target: ActionTarget): Action {
  return { id: actionId(), action: kind, at: nowSeconds(), ...target };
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
