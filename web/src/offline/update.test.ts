import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';

import { skipWaitingMessage } from './keys';
import { applyUpdate, watchUpdates } from './update';

const reload = vi.fn();
const addEventListener = vi.fn();

function waitingWorker() {
  const worker = Object.assign(new EventTarget(), { state: 'installed', postMessage: vi.fn() });
  const reg = Object.assign(new EventTarget(), { waiting: worker, installing: null, update: vi.fn() });
  watchUpdates(reg as unknown as ServiceWorkerRegistration);
  return worker;
}

beforeEach(() => {
  reload.mockReset();
  addEventListener.mockReset();
  vi.stubGlobal('window', { location: { reload } });
  vi.stubGlobal('document', new EventTarget());
  vi.stubGlobal('navigator', { serviceWorker: { controller: {}, addEventListener } });
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('applyUpdate', () => {
  test('a waiting worker is told to take over', () => {
    // arrange
    const worker = waitingWorker();

    // act
    applyUpdate();

    // assert
    expect([worker.postMessage.mock.calls, reload.mock.calls.length]).toEqual([[[skipWaitingMessage]], 0]);
  });

  test('a worker that is no longer waiting reloads the page', () => {
    // arrange
    const worker = waitingWorker();
    worker.state = 'activated';

    // act
    applyUpdate();

    // assert
    expect([worker.postMessage.mock.calls, reload.mock.calls.length]).toEqual([[], 1]);
  });
});
