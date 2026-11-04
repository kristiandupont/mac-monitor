# `internal/tray` AGENTS.md

**Purpose**: macOS menu bar icon — an animated spinning fan that heat-maps to red with CPU load — plus the status-bar menu (Open Dashboard, Web Dashboard / Accessible from Other Devices / Change Password…, Alerts, Animate Icon, Launch at Login, Quit).

**Notes**:
- Requires CGO and Cocoa/QuartzCore/ServiceManagement frameworks. Not unit-testable.
- The fan SVG is embedded at build time and rendered to a PNG; Cocoa's `CALayer` tints it at runtime so only one base image is needed for both light and dark mode.
- `animate()` uses exponential smoothing (tau constants) for velocity and color so the animation feels physical rather than snappy.
- `exports.go` exports a C-callable Go function (`onMenuItemClicked`) that bridges the Objective-C menu callback into a Go channel.
- "Animate Icon" preference is persisted in `NSUserDefaults`; "Launch at Login" state is owned by `SMAppService` and re-read after each toggle to reflect whether registration succeeded.
- The web server is controlled through the `Dashboard` interface (implemented in `cmd/mac-monitor`) and the alert switch through `Alerts` (`*alerts.Engine`), keeping this package free of internal imports.
- Alerts can also be switched from the dashboard, so the menu's `menuWillOpen:` delegate calls back into Go (`onMenuWillOpen`) to refresh that checkbox. The `setMenuItem*` helpers run inline when already on the main thread (`onMain`) so the refresh lands before the menu draws. The dashboard items are indented checkboxes rather than a submenu, because an item with a submenu can't be toggled.
- Dialogs (`promptForPassword`, `showAlert`) block the calling goroutine and run on the main thread via `performSelectorOnMainThread`, not `dispatch_sync`: a modal loop inside a main-queue block would freeze the fan animation's main-queue updates.
- `SMAppService` (Launch at Login) only works when the process is running inside a signed `.app` bundle — it silently no-ops with the bare binary during development.

**Key Files**:
- `tray.go`: Animation loop, color interpolation, CGO bridge to Cocoa.
- `exports.go`: `//export onMenuItemClicked` / `onMenuWillOpen` — the Obj-C → Go callback bridges.
- `statusbar.h` / `statusbar.m`: Objective-C NSStatusItem, NSMenu, CALayer, NSUserDefaults, and SMAppService setup.

**Relationships**: Depends on nothing from `internal/`. Receives a `cancel` func, a `Dashboard` and an `Alerts` from `cmd/mac-monitor/main.go`.
