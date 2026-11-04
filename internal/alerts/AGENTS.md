# `internal/alerts` AGENTS.md

**Purpose**: Decides when something is worth telling the user about, remembers what they've been told, and delivers notifications reliably.

**Notes**:
- `Engine.set` is the single state transition. Notify on a new episode, on escalation (level above anything notified this episode), or after `alerts.repeat`. Text-only changes stay in memory, so a disk alert doesn't write to the DB every 5 s.
- Disk (`disk.go`) runs on every collected snapshot, so it must stay cheap. CPU (`cpu.go`) samples per-process CPU time every 30 s. It only tracks processes above the threshold and looks names up only for those.
- CPU hysteresis: fires after `duration` above `percent`, clears below `percent/2`. After a restart or a missed-sample gap (sleep), a process of an already-active alert is picked up as still firing instead of resolving and re-notifying.
- Delivery (`delivery.go`) is an outbox: one row per channel, retried with `retryBackoff`, then `failed`. The worker sleeps until the next due attempt or a kick; with nothing pending it never wakes.
- The command channel passes data via env/stdin only, never interpolated into the command.
- `alerts.enabled` (dashboard or menu bar) is a master switch. Off: rules aren't evaluated and the CPU sampler drops its samples, but alert state is kept, so turning it back on behaves like a restart (ongoing alerts are picked up, not re-sent). Queued notifications that come due while off are marked `cancelled` rather than sent late.
- Settings are read from `config.Store` on every evaluation, so `UpdateSettings` needs no hooks. The ignore list has its own methods because ignoring also resolves active alerts.
- `SendTest` calls the channels directly (no queue, no history) and works while alerts are off. The command sees `MM_ALERT_KIND=test`.
- Tests (`engine_test.go`) use a real SQLite DB with a fake clock and fake process sampler.

**Key Files**:
- `engine.go`: `Engine`, alert state machine, `Status` for the API.
- `settings.go`: `Settings`/`SettingsPatch` (the dashboard's view of the config), `UpdateSettings`, `Enabled`/`SetEnabled` (menu bar), ignore list.
- `disk.go`, `cpu.go`: the rules.
- `delivery.go`: delivery worker, retry policy, shell command channel, `SendTest`.

**Relationships**: Uses `internal/storage` (state + queue), `internal/config` (`Store`, for the live ignore list), and `internal/collector` (process sampling). The native channel is injected by `cmd/mac-monitor` (from `internal/notify`). Exposed over HTTP by `internal/server`; the master switch is also in `internal/tray`'s menu.
