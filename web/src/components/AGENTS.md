# `web/src/components` AGENTS.md

**Purpose**: Presentational Crank.js components for rendering individual metric panels and charts.

**Notes**:
- Components are stateless — they receive data as props and yield JSX — except `AlertsPanel/`, which loads its own data and holds a form draft (see its AGENTS.md).
- `LineChart.jsx` wraps Chart.js; it manages the Chart.js instance lifecycle across Crank re-renders using a `finally` block to destroy the chart on unmount. The x-axis is linear in ms; data is `{x, y}` points with `y: null` marking gaps. Zoom/pan gestures are reported via `onView` — the range itself is owned by `App.jsx` so all charts stay in sync.

**Key Files**:
- `LineChart.jsx`: Reusable multi-dataset line chart via Chart.js.
- `MetricGauge.jsx`: Single-value progress bar with label and formatted value.
- `CpuChart.jsx`, `GpuCard.jsx`, `DiskCard.jsx`, `LoadAvg.jsx`: Domain-specific panels.
- `AlertsPanel/`: Alerts tab — status, settings form, test notification, ignore list.
- `Footer.jsx`: Link to the landing page (GitHub Pages URL from `landing/vite.config.js` `base`); rendered by both `../App.jsx` and `../Login.jsx`.
- `ProcessTable.jsx`: Process list (paused first, then CPU desc via `sortProcesses` in `../utils.js`); stateless — actions go through `onSignal(process, action)`. Row buttons show on hover via the `.proc-row`/`.proc-actions` rules in `web/index.html`, and only for the user's own processes when `canControl`. Names of processes that are part of macOS (`system`) are dimmed.

**Relationships**: Data flows down from `../App.jsx`, except for `AlertsPanel/`. No inter-component dependencies.
