# `internal/collector` AGENTS.md

**Purpose**: Collects a point-in-time snapshot of system metrics (CPU, memory, network, disk, GPU).

**Notes**:
- GPU stats (`gpu.go`) read `IOAccelerator` → `PerformanceStatistics` from the IORegistry via cgo (what `ioreg -rc IOAccelerator` prints, ~500× cheaper than spawning it). The utilization figures appear to cover the time since the previous read by *any* client, so back-to-back reads return 0.
- Collection runs every 5 s for the life of the app: never spawn processes or do per-process work here. Background cost is a core constraint (see root README).
- Network interfaces with zero bytes in both directions are dropped (`netStatsFrom`).
- Disk filtering (`disk.go`) excludes APFS synthetic mounts (`/System/Volumes/*`) to avoid double-counting space shared with `/`.
- `Snapshot` is the shared data model consumed by both `storage` and `server`.

**Key Files**:
- `collector.go`: `Snapshot` type definition and `Collect()` entry point.
- `disk.go`: Disk usage and I/O stats; `isUserFacingMount` filtering logic.
- `gpu.go`: GPU utilization via IOKit (cgo).
- `libproc.go`: cgo wrappers for `proc_pidinfo` (CPU time + RSS in one call) and `proc_pidpath`. Only the current user's processes are readable.
- `proccpu.go`: `ProcessCPUTimes()` (one sysctl + one `proc_pidinfo` per process, ~1 ms) and `ProcessName()` for the alert engine's background sampling.
- `processes.go`: `ProcessStat` and `CollectProcesses()`, the on-demand list for the Processes tab (~2 ms). CPU% is the delta since the previous call (package-level cache). With no call in the last 15 s it takes a baseline and sleeps 500 ms first, so the first response is already sortable by CPU. State, owner and start time come from one `kern.proc.all` sysctl; per process it's one `proc_pidinfo` and one `proc_pidpath`, no gopsutil (its `Name()`/`Times()`/`MemoryInfo()` cost ~4× as much, and `Status()` runs `ps`). Processes whose stats can't be read (other users') are skipped, so nearly every listed process is the user's own.

**Notes (process list)**:
- Because of that, "system process" can't mean "owned by root". `System` means part of macOS, judged by executable path (`isSystemPath`): the sealed system volume, Apple's cryptexes and `/Library/Apple`, but not `/usr/local`. Apple's built-in apps (Safari, Mail, Terminal) count as macOS; App Store apps in `/Applications` don't.

**Relationships**: Uses `internal/procctl.StartTime` so listed start times match what `Signal` checks; no other internal dependencies. `Snapshot` type is imported by `internal/storage` and `internal/server`.
