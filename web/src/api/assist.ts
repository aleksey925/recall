import { requestJSON, withFreshCsrf } from './client';
import type { Example } from './types';

export type AssistField = 'term' | 'transcription' | 'translation' | 'examples' | 'example';

export interface AssistInput {
  word_id: number;
  lang: string;
  categories: string[];
  term: string;
  transcription: string;
  translation: string;
  examples: Example[];
  want: AssistField[];
}

export interface AssistAnswer {
  term?: string;
  transcription?: string;
  translation?: string;
  examples?: Example[];
}

export function assistCard(input: AssistInput): Promise<AssistAnswer> {
  return withFreshCsrf(() => requestJSON<AssistAnswer>('POST', '/api/assist', input));
}
