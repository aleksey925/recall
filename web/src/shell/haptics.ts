export function tick(): void {
  if (typeof navigator.vibrate === 'function') {
    navigator.vibrate(10);
  }
}
