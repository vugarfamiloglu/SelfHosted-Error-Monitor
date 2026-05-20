# Sentinel — Self-Hosted Error Monitoring

> Catch crashes from your apps the moment they happen. Group identical errors. See the stack trace, breadcrumbs, and environment. Optionally ask an AI to explain what went wrong.

Sentinel is a tiny, self-hostable error-tracking server in the spirit of Sentry. You drop a small SDK into your app, exceptions get streamed to a Go backend, the backend deduplicates them into issues, and you get a clean Next.js dashboard to triage them. Notifications fire on new or escalating issues. The AI explanation is opt-in and runs only when you click the button.

---

## What you get

| Feature | Notes |
|---|---|
| **Multi-project ingest** | Each app gets a DSN — `http://host/api/ingest/<public_key>` |
| **Error grouping** | Fingerprint = error type + topmost in-app stack frame |
| **Stack traces** | Full frame list with filename, line, function, in-app flag |
| **Breadcrumbs** | The N events leading up to the crash (navigation, console, fetch, custom) |
| **Tags & context** | Free-form tags + runtime info (OS, browser, release, env) |
| **Issue lifecycle** | `unresolved` / `resolved` / `ignored`; auto-reopens on regression |
| **Notifications** | Email (SMTP), Slack webhook, Telegram bot — fires on new issue or 10x burst |
| **AI explanation** | Optional. Click "Explain" → Anthropic Claude returns a plain-English diagnosis and fix idea |
| **JavaScript SDK** | Browser + Node, < 10 KB, zero dependencies |

---

## Stack

| Layer | Technology |
|---|---|
| **Backend** | Go 1.22+ · Gin · [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) (pure Go, no CGO) · JWT + bcrypt |
| **Frontend** | Next.js 14 · TypeScript · Tailwind CSS · Recharts |
| **AI** | [Anthropic Claude](https://www.anthropic.com) (Haiku for cost, Sonnet for depth) — optional via `ANTHROPIC_API_KEY` |
| **SDK** | TypeScript · zero deps · browser + Node 18+ |

---

## Project layout

```
Sentinel-SelfHosted Error Monitor/
├── backend/                       # Go service
│   ├── cmd/server/main.go
│   └── internal/
│       ├── api/                   # HTTP handlers (Gin)
│       ├── auth/                  # JWT + bcrypt
│       ├── config/                # env loader
│       ├── db/                    # SQLite + migrations
│       ├── models/                # Domain types
│       ├── ingest/                # Fingerprinting + grouping
│       ├── notifier/              # Email / Slack / Telegram
│       └── ai/                    # Anthropic Claude client
│
├── frontend/                      # Next.js panel
│   ├── app/                       # App Router pages
│   ├── components/                # React components
│   └── lib/                       # API client, auth, types
│
├── sdk/javascript/                # SDK installed by your apps
│   ├── src/                       # Browser + Node entry points
│   └── examples/                  # Sample integrations
│
├── docker-compose.yml             # One-command stack
└── README.md
```

---

## Quick start

### 1. Backend

```bash
cd backend
cp .env.example .env
# (Optional) put ANTHROPIC_API_KEY in .env if you want AI explanations
go mod download
go run ./cmd/server
```

Server starts on `http://localhost:9000`.

### 2. Frontend

```bash
cd frontend
cp .env.local.example .env.local
npm install
npm run dev
```

Open `http://localhost:3000`. Register the first user (becomes admin). Create a project — you'll get a **DSN** and a **public key**.

### 3. Add the SDK to your app

```html
<!-- Browser -->
<script src="http://localhost:9000/static/sdk/sentinel.js"></script>
<script>
  Sentinel.init({ dsn: 'http://localhost:9000/api/ingest/<your-public-key>' });
</script>
```

```js
// Node
import { init, captureException } from 'sentinel-sdk';
init({ dsn: 'http://localhost:9000/api/ingest/<your-public-key>' });

try { riskyOperation(); }
catch (err) { captureException(err); }
```

Trigger an exception and it'll appear in the dashboard within seconds.

---

## Fingerprinting

Two errors go into the same Issue when they share:

```
sha256(error_type + "|" + first_in_app_frame.function + "@" + first_in_app_frame.file)
```

- `error_type` is the exception class name (e.g. `TypeError`, `KeyError`).
- The "first in-app frame" is the topmost stack frame that's not in `node_modules`, browser bundles, or the SDK itself.

This catches the typical "same bug, many users" case without lumping unrelated errors together.

---

## API reference

### Public (no auth) — for SDKs
- `POST /api/ingest/:publicKey`     — submit an event

### Auth
- `POST /api/auth/register`         — first user becomes admin
- `POST /api/auth/login`
- `GET  /api/me`

### Projects
- `GET    /api/projects`
- `POST   /api/projects`
- `GET    /api/projects/:id`
- `PATCH  /api/projects/:id`
- `DELETE /api/projects/:id`
- `POST   /api/projects/:id/rotate-key`  — invalidate the old DSN, issue a new one

### Issues
- `GET   /api/issues?project=&status=&q=&limit=`
- `GET   /api/issues/:id`
- `GET   /api/issues/:id/events?limit=`
- `PATCH /api/issues/:id`           — set status: unresolved | resolved | ignored
- `POST  /api/issues/:id/explain`   — AI explanation (requires ANTHROPIC_API_KEY)

### Channels (notification targets)
- `GET    /api/channels`
- `POST   /api/channels`
- `PATCH  /api/channels/:id`
- `DELETE /api/channels/:id`

### Dashboard
- `GET /api/dashboard/stats`
- `GET /api/dashboard/timeline?days=`

---

## Sample event payload

The SDK sends this to `POST /api/ingest/:publicKey`:

```json
{
  "platform": "javascript",
  "release": "myapp@1.4.2",
  "environment": "production",
  "level": "error",
  "timestamp": "2026-05-20T14:32:11Z",
  "exception": {
    "type": "TypeError",
    "value": "Cannot read properties of null (reading 'name')"
  },
  "stacktrace": [
    {
      "function": "renderUser",
      "filename": "src/components/User.tsx",
      "lineno": 42,
      "colno": 11,
      "in_app": true,
      "context_line": "  return <h1>{user.name}</h1>;"
    }
  ],
  "breadcrumbs": [
    { "type": "navigation", "category": "navigation", "data": { "to": "/users/123" }, "timestamp": "..." },
    { "type": "fetch",      "category": "http",       "data": { "method": "GET", "url": "/api/users/123", "status": 404 }, "timestamp": "..." }
  ],
  "tags": { "browser": "Chrome", "browser_version": "127" },
  "user": { "id": "u_42", "email": "alice@example.com" }
}
```

---

## Configuration (backend `.env`)

```env
PORT=9000
DATABASE_PATH=./sentinel.db
JWT_SECRET=replace-with-a-long-random-string
JWT_TTL_HOURS=168
ALLOWED_ORIGINS=http://localhost:3000
ALLOW_REGISTRATION=true

# Notifications
SMTP_HOST=
SMTP_PORT=587
SMTP_USER=
SMTP_PASS=
SMTP_FROM=Sentinel <noreply@sentinel.local>

# AI (optional)
ANTHROPIC_API_KEY=
ANTHROPIC_MODEL=claude-haiku-4-5-20251001

# Tuning
EVENT_RETENTION_DAYS=30
NEW_ISSUE_NOTIFY=true
BURST_THRESHOLD=10
BURST_WINDOW_MINUTES=10
```

---

## License

MIT — copy, fork, run.
