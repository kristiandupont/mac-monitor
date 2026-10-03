# `internal/server` AGENTS.md

**Purpose**: HTTP + WebSocket server exposing live and historical metrics to the web UI.

**Notes**:
- `New` doesn't listen; `Apply(Settings)` (`listen.go`) starts, stops or rebinds at runtime (driven by the menu bar). Without `Remote` it listens on `127.0.0.1` and `::1` only. `http.Server.Shutdown` ignores hijacked connections, so WebSocket handlers end via a base context that shutdown cancels — otherwise revoking access would leave remote streams open.
- Auth (`auth.go`): requests from loopback *addressed to a loopback Host* skip auth; the Host check blocks DNS rebinding. Everything else under `/api/` needs the session cookie (see `internal/auth`). Static files are public so the login page loads. Logins are serialized with a 1 s penalty per failure.
- The WebSocket upgrader uses gorilla's default same-origin check, since local requests are unauthenticated.
- POST bodies go through `decodeJSON`, which requires `Content-Type: application/json` so cross-origin pages can't POST without a (refused) preflight.
- `Hub` uses a buffered channel (`cap=16`) per client with a drop-on-full policy so slow or stalled clients never block `Broadcast`.
- Static files are served from an `fs.FS` passed at construction time (an embedded FS in production; `os.DirFS` in tests).

**Key Files**:
- `server.go`: `Hub`, `Server`, routes, WebSocket, history/latest/config/alerts handlers. `/api/config` exposes the retention so the UI can bound zooming.
- `listen.go`: `Settings` and `Apply`.
- `auth.go`: `requireAuth` middleware, `GET`/`POST /api/session` (check / log in).
- `processes.go`: `/api/processes` (with `can_control`, false under App Sandbox) and `POST /api/processes/signal`.

**Notes**:
- `/api/processes` calls `collector.CollectProcesses()` on each request — no background goroutine; CPU cost is zero when the tab is not open.

- `/api/alerts` (GET status, POST/DELETE `/api/alerts/ignore`) goes through the `AlertService` interface. The POST requires `Content-Type: application/json` so cross-origin pages can't change it without a (refused) preflight. Alert status never includes the shell command, since it may hold secrets and the server listens on all interfaces.

**Relationships**: Depends on `internal/storage` for history queries and `internal/collector.Snapshot` as the broadcast payload. `/api/processes` calls `collector.CollectProcesses()` directly; signals go through `internal/procctl`; passwords and session tokens come from `internal/auth`.
