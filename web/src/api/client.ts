import type { Me, Snapshot } from './types';

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly field: string | undefined;

  constructor(status: number, code: string, message: string, field?: string) {
    super(message);
    this.status = status;
    this.code = code;
    this.field = field;
  }
}

export class NetworkError extends Error {}

let csrfToken = '';

export function setCsrf(token: string): void {
  csrfToken = token;
}

export function csrf(): string {
  return csrfToken;
}

async function parseError(res: Response): Promise<ApiError> {
  try {
    const body = (await res.json()) as { error?: { code?: string; message?: string; field?: string } };
    return new ApiError(res.status, body.error?.code ?? 'unknown', body.error?.message ?? res.statusText, body.error?.field);
  } catch {
    return new ApiError(res.status, 'unknown', res.statusText);
  }
}

export async function request(method: string, path: string, body?: unknown, init: RequestInit = {}): Promise<Response> {
  const headers = new Headers(init.headers);
  if (method !== 'GET') {
    headers.set('X-CSRF-Token', csrfToken);
  }
  let payload: BodyInit | undefined;
  if (body instanceof FormData || body instanceof Blob) {
    payload = body;
  } else if (body !== undefined) {
    headers.set('Content-Type', 'application/json');
    payload = JSON.stringify(body);
  }
  let res: Response;
  try {
    res = await fetch(path, { ...init, method, headers, body: payload, credentials: 'same-origin' });
  } catch (error) {
    throw new NetworkError(error instanceof Error ? error.message : 'network error');
  }
  if (!res.ok) {
    throw await parseError(res);
  }
  return res;
}

export async function requestJSON<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await request(method, path, body);
  return (await res.json()) as T;
}

export async function withFreshCsrf<T>(call: () => Promise<T>): Promise<T> {
  try {
    return await call();
  } catch (error) {
    if (!(error instanceof ApiError) || error.code !== 'csrf') {
      throw error;
    }
    setCsrf((await getMe()).csrf);
    return call();
  }
}

export function getMe(): Promise<Me> {
  return requestJSON<Me>('GET', '/api/me');
}

export function getSnapshot(since: number | null): Promise<Snapshot> {
  return requestJSON<Snapshot>('GET', since === null ? '/api/offline/snapshot' : `/api/offline/snapshot?since=${since}`);
}
