import { Client } from './client';
import type { Breadcrumb, InitOptions, SentinelEvent, User } from './types';

let client: Client | null = null;

/**
 * Initialise the SDK. Call once at app startup, before everything else.
 * The SDK auto-detects whether it's running in a browser or Node and installs
 * the appropriate global handlers.
 */
export function init(opts: InitOptions): Client {
  if (client) return client; // idempotent
  client = new Client(opts);

  // Lazy require so neither side pulls in the other's environment-specific code.
  if (typeof window !== 'undefined') {
    import('./browser').then((m) => m.installBrowserHooks(client!, opts)).catch(() => {});
  } else if (typeof process !== 'undefined' && (process as any).versions?.node) {
    import('./node').then((m) => m.installNodeHooks(client!, opts)).catch(() => {});
  }
  return client;
}

export function captureException(err: unknown, hint?: { level?: SentinelEvent['level']; message?: string }) {
  return client?.captureException(err, hint);
}

export function captureMessage(message: string, level: SentinelEvent['level'] = 'info') {
  return client?.captureMessage(message, level);
}

export function setUser(user: User) {
  client?.setUser(user);
}

export function setTag(key: string, value: string) {
  client?.setTag(key, value);
}

export function setExtra(key: string, value: any) {
  client?.setExtra(key, value);
}

export function addBreadcrumb(b: Omit<Breadcrumb, 'timestamp'>) {
  client?.addBreadcrumb(b);
}

export { Client };
export type { Breadcrumb, InitOptions, SentinelEvent, User };
