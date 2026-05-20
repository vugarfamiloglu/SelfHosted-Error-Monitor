export interface InitOptions {
  /** The DSN from your Sentinel project, e.g. http://localhost:9000/api/ingest/<public_key> */
  dsn: string;
  /** App version — shown in the dashboard so you can correlate crashes to deploys. */
  release?: string;
  /** "production" | "staging" | "development" — free-form. */
  environment?: string;
  /** Files/URLs the SDK considers "library code" (not in-app). Regex matches against frame.filename. */
  notInApp?: RegExp[];
  /** Max breadcrumbs kept in the ring buffer (default 30). */
  maxBreadcrumbs?: number;
  /** Hook called before sending — return null to drop the event. */
  beforeSend?: (event: SentinelEvent) => SentinelEvent | null;
  /** If true, install global handlers (window.onerror, unhandledrejection, ...). Default true. */
  captureGlobals?: boolean;
}

export interface StackFrame {
  function: string;
  filename: string;
  lineno: number;
  colno: number;
  in_app: boolean;
  context_line?: string;
}

export interface Breadcrumb {
  timestamp: string;
  type: string;
  category: string;
  message?: string;
  data?: Record<string, any>;
  level?: string;
}

export interface SentinelEvent {
  platform: 'javascript' | 'node';
  release?: string;
  environment?: string;
  level: 'error' | 'warning' | 'info' | 'fatal' | 'debug';
  message?: string;
  timestamp: string;
  exception: { type: string; value: string };
  stacktrace: StackFrame[];
  breadcrumbs: Breadcrumb[];
  tags: Record<string, string>;
  extra: Record<string, any>;
  user: { id?: string; email?: string; username?: string };
}

export interface User {
  id?: string;
  email?: string;
  username?: string;
}
