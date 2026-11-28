interface Watcher {
  onclose: (() => void) | null;
  destroy(): void;
}

const Watcher = (globalThis as { CloseWatcher?: new () => Watcher }).CloseWatcher;

export const watchesClose = Watcher !== undefined;

export function watchClose(onClose: () => void): () => void {
  if (Watcher === undefined) {
    return () => undefined;
  }
  const watcher = new Watcher();
  watcher.onclose = onClose;
  return () => watcher.destroy();
}
