// Sentinel SDK · Node example
//
// Run from the SDK folder after `npm run build`:
//   node examples/node.js
//
// Update DSN below first.

import { init, captureException, captureMessage, setUser, addBreadcrumb } from '../dist/index.mjs';

const DSN = 'http://localhost:9000/api/ingest/REPLACE_WITH_YOUR_PUBLIC_KEY';

init({
  dsn: DSN,
  release: 'node-example@1.0.0',
  environment: 'demo',
});

setUser({ id: 'job-runner', email: 'ops@example.com' });
addBreadcrumb({ type: 'lifecycle', category: 'lifecycle', message: 'Job started' });

// 1. Manual capture inside a try/catch.
try {
  JSON.parse('{ definitely not json');
} catch (err) {
  await captureException(err);
}

// 2. captureMessage — non-error events.
await captureMessage('Daily sync completed with 0 records', 'info');

// 3. An uncaught error to demonstrate the global handler. Comment out if you
//    want the script to finish cleanly.
setTimeout(() => {
  throw new Error('boom — uncaught after async');
}, 100);

// Keep the process alive long enough for sendBeacon / fetch to flush.
setTimeout(() => process.exit(0), 1500);
