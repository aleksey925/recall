import type { Session } from '../offline/session';

import { request, withFreshCsrf } from './client';
import type { Example, Word } from './types';
import { mutate, type WriteResult } from './vocab';

export type RowStatus = 'new' | 'duplicate' | 'same' | 'in_file_dup' | 'error';
export type Rule = 'skip' | 'update' | 'merge' | 'add';

export interface PlanRow {
  line: number;
  term: string;
  transcription: string;
  translation: string;
  examples: Example[];
  status: RowStatus;
  error?: string;
  existing?: Word[];
}

export interface Plan {
  plan_id: string;
  file_name: string;
  target: { category_id?: number; name: string; lang: string; new: boolean };
  rows: PlanRow[];
}

export type Target = { categoryId: number } | { name: string; lang: string };

export async function makePlan(file: File, target: Target): Promise<Plan> {
  const form = new FormData();
  form.append('file', file);
  if ('categoryId' in target) {
    form.append('category_id', String(target.categoryId));
  } else {
    form.append('name', target.name);
    form.append('lang', target.lang);
  }
  return withFreshCsrf(async () => (await request('POST', '/api/import/plan', form)).json() as Promise<Plan>);
}

export interface ApplyInput {
  plan_id: string;
  lines: number[];
  rule: Rule;
  overrides: Record<string, Rule>;
  start_learning: boolean;
}

export interface ApplyResult extends WriteResult {
  summary: { category_id: number; added: number; updated: number; skipped: number };
}

export function applyPlan(session: Session, input: ApplyInput): Promise<ApplyResult> {
  return mutate(session, 'POST', '/api/import/apply', input) as Promise<ApplyResult>;
}

export async function exportCategory(id: number, name: string): Promise<'shared' | 'downloaded' | 'cancelled'> {
  const res = await request('GET', `/api/categories/${id}/export.csv`);
  const blob = await res.blob();
  const fileName = `${name.replace(/[/\\:*?"<>|\u0000-\u001f]/gu, '_')}.csv`;
  const file = new File([blob], fileName, { type: 'text/csv' });
  if (typeof navigator.canShare === 'function' && navigator.canShare({ files: [file] }) && 'ontouchend' in document) {
    try {
      await navigator.share({ files: [file], title: fileName });
      return 'shared';
    } catch {
      return 'cancelled';
    }
  }
  const url = URL.createObjectURL(file);
  const link = document.createElement('a');
  link.href = url;
  link.download = fileName;
  document.body.append(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
  return 'downloaded';
}
