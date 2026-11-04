# `internal/config` AGENTS.md

**Purpose**: Loads user settings from `config.json` in the app's data directory (next to the database).

**Notes**:
- JSON (stdlib only). A missing file is written out with defaults so users can discover the settings; missing keys keep their defaults.
- On a malformed file `Load` returns defaults *and* an error — the caller logs it and keeps running rather than refusing to start.
- `Duration` accepts Go duration strings plus a `d` (days) suffix.
- `Web` is edited from the menu bar at runtime (via `Store.Update`), not just at startup. `remote` without a `password_hash` is ignored.
- `Alerts` is edited at runtime from the dashboard and (`alerts.enabled`) the menu bar. Consumers read `Store.Get()` each time rather than caching.
- `Store.Update` validates the result and refuses invalid changes with an error wrapping `ErrInvalid` (the server maps it to 400).

**Key Files**:
- `config.go`: `Config`, `Load`, `Duration`.

**Relationships**: Used by `cmd/mac-monitor`, which passes individual values on to `storage` and `server` (`Web` → `server.Settings`), and by `internal/alerts`, which holds the `Store`.
