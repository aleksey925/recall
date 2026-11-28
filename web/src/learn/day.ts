export const dayStartHour = 4;

export function nowSeconds(): number {
  return Math.floor(Date.now() / 1000);
}

export function dayStart(at: Date = new Date()): Date {
  const start = new Date(at);
  start.setHours(dayStartHour, 0, 0, 0);
  if (at < start) {
    start.setDate(start.getDate() - 1);
  }
  return start;
}

export function dayEnd(at: Date = new Date()): Date {
  const end = dayStart(at);
  end.setDate(end.getDate() + 1);
  return end;
}

export function daysUntil(due: number, at: Date = new Date()): number {
  const end = dayEnd(at).getTime() / 1000;
  if (due < end) {
    return 0;
  }
  return Math.floor((due - end) / 86400) + 1;
}
