import { Client } from './client';
import type { InitOptions } from './types';

// Browser-side global hooks: window.onerror, unhandledrejection,
// auto-breadcrumbs for navigation/fetch/console.
export function installBrowserHooks(client: Client, opts: InitOptions) {
  if (typeof window === 'undefined') return;

  // 1. Uncaught exceptions.
  window.addEventListener('error', (ev) => {
    const err = ev.error ?? new Error(ev.message);
    client.captureException(err);
  });

  // 2. Unhandled promise rejections.
  window.addEventListener('unhandledrejection', (ev) => {
    const reason = (ev as PromiseRejectionEvent).reason;
    client.captureException(reason);
  });

  if (opts.captureGlobals === false) return;

  // 3. Navigation breadcrumbs.
  let lastURL = location.href;
  const pushNav = (to: string) => {
    client.addBreadcrumb({
      type: 'navigation',
      category: 'navigation',
      data: { from: lastURL, to },
    });
    lastURL = to;
  };
  // Patch history API so SPA navigations are visible.
  ['pushState', 'replaceState'].forEach((m) => {
    const orig = (history as any)[m];
    (history as any)[m] = function (...args: any[]) {
      const ret = orig.apply(this, args);
      pushNav(location.href);
      return ret;
    };
  });
  window.addEventListener('popstate', () => pushNav(location.href));

  // 4. Fetch breadcrumbs.
  if (window.fetch) {
    const origFetch = window.fetch;
    window.fetch = async (...args: any[]) => {
      const [input, init] = args;
      const method = init?.method ?? (input instanceof Request ? input.method : 'GET');
      const url = typeof input === 'string' ? input : (input as any).url;
      try {
        const res = await origFetch(input as any, init);
        client.addBreadcrumb({
          type: 'http',
          category: 'fetch',
          data: { method, url, status: res.status },
          level: res.status >= 400 ? 'warning' : 'info',
        });
        return res;
      } catch (err) {
        client.addBreadcrumb({
          type: 'http',
          category: 'fetch',
          data: { method, url, error: (err as Error).message },
          level: 'error',
        });
        throw err;
      }
    };
  }

  // 5. Console.error / warn breadcrumbs (cheap).
  for (const level of ['warn', 'error'] as const) {
    const orig = console[level].bind(console);
    console[level] = (...args: any[]) => {
      client.addBreadcrumb({
        type: 'console',
        category: 'console',
        level,
        message: args.map((a) => (typeof a === 'string' ? a : safeStringify(a))).join(' ').slice(0, 1024),
      });
      orig(...args);
    };
  }
}

function safeStringify(v: any) {
  try { return JSON.stringify(v); } catch { return String(v); }
}
