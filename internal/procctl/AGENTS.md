# `internal/procctl` AGENTS.md

**Purpose**: Sends quit / force quit / pause / resume signals to processes on behalf of the dashboard.

**Notes**:
- Unavailable in the App Store build: App Sandbox only allows signalling processes in the same sandbox (`(allow signal (target same-sandbox))` in the system's `application.sb`). `Supported()` detects the sandbox via `APP_SANDBOX_CONTAINER_ID`.
- A process is identified by pid + start time (`StartTime`), so a stale dashboard can't signal a newer process that reused the pid.
- Only the current user's processes can be signalled; the kernel's `EPERM` is reported as `ErrNotPermitted` rather than checked up front.
- Signalling Mac Monitor itself is refused: a paused server couldn't be resumed from the dashboard.

**Key Files**:
- `procctl.go`: `Signal`, `Supported`, `StartTime`, and the errors the server maps to HTTP statuses.

**Relationships**: Used by `internal/server` (`POST /api/processes/signal`). `StartTime` is also used by `internal/collector` so the process list and `Signal` agree on identity.
