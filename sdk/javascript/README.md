# sentinel-sdk

Zero-dependency JavaScript SDK for the Sentinel self-hosted error monitor. Works in browsers and Node 18+.

## Install

This SDK isn't published to npm — it lives in the same repository as the server. From your app:

```bash
# 1. From the repo root, build the SDK once:
cd sdk/javascript
npm install
npm run build

# 2. From your app, install it via a relative path:
npm install file:../path/to/Sentinel-SelfHosted\ Error\ Monitor/sdk/javascript
```

(Or vendor `dist/` directly into your app — it's tiny.)

## Use

```ts
import { init, captureException, captureMessage, setUser, addBreadcrumb } from 'sentinel-sdk';

init({
  dsn: 'http://localhost:9000/api/ingest/<your-project-public-key>',
  release: 'myapp@1.4.2',
  environment: 'production',
});

setUser({ id: 'u_42', email: 'alice@example.com' });

try {
  riskyOperation();
} catch (err) {
  captureException(err);
}

captureMessage('Migration ran successfully', 'info');
```

That's it. The SDK:
- installs `window.onerror` and `unhandledrejection` listeners (browser) or `uncaughtException` / `unhandledRejection` (Node)
- collects breadcrumbs for navigation, `fetch`, and `console.warn`/`console.error` automatically (browser)
- parses the `Error.stack` of every captured exception into structured frames
- marks frames as `in_app` unless they come from `node_modules`, the SDK itself, or anything you put in `notInApp`
- uses `navigator.sendBeacon` when available so events flush during page unloads
- never throws — if the network call fails, it warns to console and moves on

## API

| Function | Description |
|---|---|
| `init(options)` | Configure the SDK. Call once. |
| `captureException(err, hint?)` | Send an error. `hint.level` defaults to `'error'`. |
| `captureMessage(text, level?)` | Send a non-error message at `info` / `warning` / `debug`. |
| `setUser({ id?, email?, username? })` | Attach the current user to subsequent events. |
| `setTag(key, value)` | Attach a tag (shown as a filterable chip in the dashboard). |
| `setExtra(key, value)` | Attach arbitrary context (shown in the event detail). |
| `addBreadcrumb({ type, category, message?, data?, level? })` | Manually drop a breadcrumb. |

## Options

```ts
init({
  dsn: string;                 // required
  release?: string;            // e.g. 'myapp@1.4.2'
  environment?: string;        // 'production', 'staging', ...
  notInApp?: RegExp[];         // extra patterns that mark frames as library code
  maxBreadcrumbs?: number;     // ring buffer size (default 30)
  beforeSend?: (event) => event | null;  // return null to drop the event
  captureGlobals?: boolean;    // default true; set false to skip auto breadcrumbs
});
```

## What gets sent

The event payload sent to `POST /api/ingest/:key` is plain JSON. Inspect any event in the dashboard to see the exact shape; the SDK's source is also small and unminified (`src/client.ts`).

## License

MIT.
