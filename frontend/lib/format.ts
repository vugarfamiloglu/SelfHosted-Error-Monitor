import { format, formatDistanceToNow } from 'date-fns';

export function timeAgo(d: string | Date | undefined | null): string {
  if (!d) return '—';
  try { return formatDistanceToNow(new Date(d), { addSuffix: true }); } catch { return '—'; }
}

export function formatTime(d: string | Date | undefined | null): string {
  if (!d) return '—';
  try { return format(new Date(d), 'MMM d, HH:mm:ss'); } catch { return '—'; }
}

export function levelClass(l: string): string {
  return {
    error:   'badge-error',
    fatal:   'badge-fatal',
    warning: 'badge-warning',
    info:    'badge-info',
    debug:   'badge-debug',
  }[l] ?? 'badge-info';
}

export function compactNumber(n: number): string {
  if (n < 1000) return String(n);
  if (n < 1_000_000) return (n / 1000).toFixed(n < 10_000 ? 1 : 0) + 'k';
  return (n / 1_000_000).toFixed(1) + 'M';
}
