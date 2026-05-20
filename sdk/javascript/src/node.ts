import { Client } from './client';
import type { InitOptions } from './types';

// Node-side hooks: uncaughtException, unhandledRejection.
export function installNodeHooks(client: Client, opts: InitOptions) {
  if (typeof process === 'undefined' || !(process as any).versions?.node) return;

  process.on('uncaughtException', (err) => {
    client.captureException(err, { level: 'fatal' });
  });
  process.on('unhandledRejection', (reason) => {
    client.captureException(reason);
  });

  if (opts.captureGlobals === false) return;

  // Minimal "process started" breadcrumb so the timeline isn't empty for the
  // first crash.
  client.addBreadcrumb({
    type: 'lifecycle',
    category: 'lifecycle',
    message: `Process started (pid ${process.pid}, node ${process.version})`,
  });
}
