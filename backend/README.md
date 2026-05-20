# Sentinel Backend

Go 1.22+ HTTP API that ingests events from SDKs, groups them into issues, fires notifications, and (optionally) hands them to Anthropic Claude for explanation.

## Run locally

```bash
cp .env.example .env
# Optional: set ANTHROPIC_API_KEY to enable AI explanations
go mod download
go run ./cmd/server
```

Listens on `http://localhost:9000`.

## How ingestion works

```
POST /api/ingest/:publicKey
        │
        ▼
processor.Ingest(event)
   ├── 1. Compute fingerprint (error_type + topmost in-app frame)
   ├── 2. BEGIN TX (under per-project mutex)
   ├── 3. Find existing Issue by (project_id, fingerprint)
   │       └── if missing → INSERT a fresh Issue
   │       └── if found AND was 'resolved' → reopen + mark as "new" for alerts
   ├── 4. Count recent events in burst window
   │       └── if crossing threshold → mark as "burst" for alerts
   ├── 5. INSERT the Event with its JSON-encoded stack/breadcrumbs/tags
   ├── 6. UPDATE Issue.event_count, last_seen
   └── 7. COMMIT
        │
        ▼
On commit: fire NotifyHook in a goroutine if new_issue or burst.
The hook is wired in main.go to the notifier package, which fans out to
every channel attached to the project — each in its own goroutine.
```

This keeps writes serialised per project (so the find-or-create race is safe)
while letting different projects ingest in parallel.

## Endpoints

### Public (SDK)
- `POST /api/ingest/:publicKey` — submit an event

### Auth
- `POST /api/auth/register`
- `POST /api/auth/login`
- `GET  /api/me`

### Projects
- `GET    /api/projects`
- `POST   /api/projects`
- `GET    /api/projects/:id`
- `PATCH  /api/projects/:id`
- `DELETE /api/projects/:id`
- `POST   /api/projects/:id/rotate-key`

### Issues
- `GET   /api/issues?project=&status=&q=&limit=`
- `GET   /api/issues/:id`
- `GET   /api/issues/:id/events?limit=`
- `PATCH /api/issues/:id`         — body: `{ "status": "resolved" }`
- `POST  /api/issues/:id/explain` — AI explanation (cached on first call; `?force=true` to regenerate)

### Channels
- `GET    /api/channels`
- `POST   /api/channels`
- `PATCH  /api/channels/:id`
- `DELETE /api/channels/:id`

### Dashboard
- `GET /api/dashboard/stats`
- `GET /api/dashboard/timeline?days=14`

## AI integration

When `ANTHROPIC_API_KEY` is set, `POST /api/issues/:id/explain` builds a prompt from:
- issue title + culprit
- the latest event's exception type + value
- top 12 stack frames (with in-app markers and context lines)
- the last 8 breadcrumbs

…and asks the configured Claude model for a three-section answer: **Summary**, **Diagnosis**, **Suggested fix**. The response is stored on the Issue row so subsequent loads are instant and don't burn tokens.

Defaults to `claude-haiku-4-5-20251001` (cheap and fast). Bump to `claude-sonnet-4-6` via `ANTHROPIC_MODEL` for deeper analysis on big stack traces.

## Build & test

```bash
go build -o sentinel ./cmd/server
go test ./...
```
