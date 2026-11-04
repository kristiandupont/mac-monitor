# `internal/server` AGENTS.md

**Purpose**: HTTP + WebSocket server exposing live and historical metrics to the web UI.

**Notes**:
- `New` doesn't listen; `Apply(Settings)` (`listen.go`) starts, stops or rebinds at runtime (driven by the menu bar). Without `Remote` it listens on `127.0.0.1` and `::1` only. `http.Server.Shutdown` ignores hijacked connections, so WebSocket handlers end via a base context that shutdown cancels — otherwise revoking access would leave remote streams open.
- Auth (`auth.go`): requests from loopback *addressed to a loopback Host* skip auth; the Host check blocks DNS rebinding. Everything else under `/api/` needs the session cookie (see `internal/auth`). Static files are public so the login page loads. Logins are serialized with a 1 s penalty per failure.
- The WebSocket upgrader uses gorilla's default same-origin check, since local requests are unauthenticated.
- POST bodies go through `decodeJSON`, which requires `Content-Type: application/json` so cross-origin pages can't POST without a (refused) preflight.
- `Hub` uses a buffered channel (`cap=16`) per client with a drop-on-full policy so slow or stalled clients never block `Broadcast`. It keeps the last snapshot and sends it to each new client, so the dashboard doesn't wait up to 5 s for its first data.
- Static files are served from an `fs.FS` passed at construction time (an embedded FS in production; `os.DirFS` in tests).

**Key Files**:
- `server.go`: `Hub`, `Server`, routes, WebSocket, history/latest/config handlers. `/api/config` exposes the retention so the UI can bound zooming.
- `alerts.go`: `AlertService` and the `/api/alerts*` handlers.
- `listen.go`: `Settings` and `Apply`.
- `auth.go`: `requireAuth` middleware, `GET`/`POST /api/session` (check / log in).
- `processes.go`: `/api/processes` (with `can_control`, false under App Sandbox) and `POST /api/processes/signal`.

**Notes**:
- `/api/processes` calls `collector.CollectProcesses()` on each request — no background goroutine; CPU cost is zero when the tab is not open. The first request after a pause takes ~0.5 s (see `internal/collector`).

- `/api/alerts` (GET status, `PATCH /api/alerts/settings`, `POST /api/alerts/test`, POST/DELETE `/api/alerts/ignore`) goes through the `AlertService` interface. The shell command is only returned to, and only accepted from, requests from this Mac (`isLocal`): it may hold secrets, and letting another device set it would let anyone with the dashboard password run code here. Other devices get `has_command` and `command_editable: false`. `POST /api/alerts/test` takes `{}` only so it goes through `decodeJSON`'s content-type check.

**Relationships**: Depends on `internal/storage` for history queries and `internal/collector.Snapshot` as the broadcast payload. `/api/processes` calls `collector.CollectProcesses()` directly; signals go through `internal/procctl`; passwords and session tokens come from `internal/auth`.
