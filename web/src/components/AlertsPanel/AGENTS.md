# `web/src/components/AlertsPanel` AGENTS.md

**Purpose**: The Alerts tab: on/off switch, recent alerts and deliveries, rule and delivery settings, test notification, CPU ignore list.

**Notes**:
- Unlike the other components, `AlertsPanel` fetches its own data: it polls `GET /api/alerts` every 10 s while mounted (i.e. while the tab is open) and saves changes itself. Guard `this.refresh()` with the `mounted` flag; Crank logs an error when refreshing an unmounted component.
- Crank sets `value` on every render when it differs from the DOM, so a form fed straight from props would lose typing on every poll. `AlertSettings` keeps a draft: polled values only replace fields the user hasn't changed (`mergeDraft`), and Save sends only changed fields (`toPatch`).
- The shell command is only in the response for requests from the Mac itself (`command_editable`). Elsewhere the form shows whether one is set, and `formValues` leaves it out so it's never sent.
- The on/off switch and ignore list apply immediately; rules and delivery need Save. "Send Test Notification" is disabled while there are unsaved changes, since it uses the saved settings.

**Key Files**:
- `AlertsPanel.jsx`: Loads status, renders the sections, applies immediate changes.
- `AlertSettings.jsx`: Rules/delivery form with its own draft, Save/Revert, test results.
- `settingsForm.js`: Pure draft helpers (units, validation messages, patch building); unit-tested.
- `api.js`: `/api/alerts*` calls; rejections carry the server's message.
- `styles.js`: Inline style strings shared by both components.

**Relationships**: Uses `../../utils.js` (`fmtDateTime`). Server side: `internal/server/alerts.go`, `internal/alerts/settings.go`.
