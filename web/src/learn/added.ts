import { recall, remember } from '../storage';

import { dayStart } from './day';

const addedKey = 'recall.study.added';

function today(now: Date): number {
  return dayStart(now).getTime() / 1000;
}

export function addedLimit(now: Date = new Date()): number {
  const [day, limit] = recall(addedKey, '').split(':').map(Number);
  return day === today(now) && limit !== undefined ? limit : 0;
}

export function saveAddedLimit(limit: number, now: Date = new Date()): void {
  remember(addedKey, `${today(now)}:${limit}`);
}
