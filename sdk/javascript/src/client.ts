import type { Breadcrumb, InitOptions, SentinelEvent, User } from './types';
import { parseStack } from './stack';

// The Client is the SDK's tiny core: hold init state, maintain a ring buffer
// of breadcrumbs, build events, and POST them to the server. Platform-specific
// pieces (browser DOM hooks, Node process hooks) plug in via initBrowser /
// initNode wrappers.
export class Client {
  private opts: InitOptions;
  private breadcrumbs: Breadcrumb[] = [];
  private user: User = {};
  private tags: Record<string, string> = {};
  private extras: Record<string, any> = {};
  private maxBc: number;
  private isNode: boolean;

  constructor(opts: InitOptions) {
    if (!opts.dsn) throw new Error('Sentinel: dsn is required');
    this.opts = opts;
    this.maxBc = opts.maxBreadcrumbs ?? 30;
    this.isNode = typeof process !== 'undefined'
      && !!(process as any).versions
      && !!(process as any).versions.node;
  }

  setUser(user: User) { this.user = { ...user }; }
  setTag(key: string, value: string) { this.tags[key] = value; }
  setExtra(key: string, value: any) { this.extras[key] = value; }

  addBreadcrumb(b: Omit<Breadcrumb, 'timestamp'> & { timestamp?: string }) {
    const bc: Breadcrumb = {
      ...b,
      timestamp: b.timestamp ?? new Date().toISOString(),
    };
    this.breadcrumbs.push(bc);
    if (this.breadcrumbs.length > this.maxBc) {
      this.breadcrumbs.splice(0, this.breadcrumbs.length - this.maxBc);
    }
  }

  captureException(err: unknown, hint?: { level?: SentinelEvent['level']; message?: string }) {
    const event = this.buildEvent(err, hint);
    return this.send(event);
  }

  captureMessage(message: string, level: SentinelEvent['level'] = 'info') {
    const event: SentinelEvent = {
      platform: this.isNode ? 'node' : 'javascript',
      release: this.opts.release,
      environment: this.opts.environment,
      level,
      message,
      timestamp: new Date().toISOString(),
      exception: { type: 'Message', value: message },
      stacktrace: [],
      breadcrumbs: this.breadcrumbs.slice(),
      tags: { ...this.tags },
      extra: { ...this.extras },
      user: { ...this.user },
    };
    return this.send(event);
  }

  private buildEvent(err: unknown, hint?: { level?: SentinelEvent['level']; message?: string }): SentinelEvent {
    let type = 'Error';
    let value = '';
    let stackStr: string | undefined;

    if (err instanceof Error) {
      type = err.name || 'Error';
      value = err.message;
      stackStr = err.stack;
    } else if (typeof err === 'string') {
      value = err;
      stackStr = new Error(err).stack;
    } else {
      try { value = JSON.stringify(err); } catch { value = String(err); }
    }

    return {
      platform: this.isNode ? 'node' : 'javascript',
      release: this.opts.release,
      environment: this.opts.environment,
      level: hint?.level ?? 'error',
      message: hint?.message,
      timestamp: new Date().toISOString(),
      exception: { type, value },
      stacktrace: parseStack(stackStr, this.opts.notInApp),
      breadcrumbs: this.breadcrumbs.slice(),
      tags: { ...this.tags },
      extra: { ...this.extras },
      user: { ...this.user },
    };
  }

  private async send(event: SentinelEvent): Promise<void> {
    if (this.opts.beforeSend) {
      const maybe = this.opts.beforeSend(event);
      if (!maybe) return;
      event = maybe;
    }
    try {
      const body = JSON.stringify(event);
      // Browser: prefer sendBeacon if available — survives page unloads.
      if (typeof navigator !== 'undefined' && navigator.sendBeacon && event.level !== 'fatal') {
        try {
          const blob = new Blob([body], { type: 'application/json' });
          if (navigator.sendBeacon(this.opts.dsn, blob)) return;
        } catch { /* fall through to fetch */ }
      }
      await fetch(this.opts.dsn, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body,
        // SDKs should never block app shutdown on network calls.
        keepalive: true,
      });
    } catch (err) {
      // Last-resort: log to console but never throw — the SDK must never
      // become the thing that crashes the app.
      // eslint-disable-next-line no-console
      console.warn('[sentinel] failed to send event', err);
    }
  }
}
