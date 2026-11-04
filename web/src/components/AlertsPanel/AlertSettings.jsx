import {formValues, mergeDraft, isDirty, toPatch} from "./settingsForm.js";
import {h3, muted, errorText, button, primaryButton, field} from "./styles.js";

const CHANNEL_NAMES = {native: "macOS notification", command: "Shell command"};

const grid = "display: grid; grid-template-columns: 90px 1fr; gap: 10px 12px; align-items: baseline;";
const label = "color: #8b949e; font-size: 12px;";
const numberField = `${field} width: 64px; text-align: right;`;

// Rules and delivery. The form keeps its own draft, so the panel's 10 s poll
// doesn't overwrite what the user is typing; Save sends only changed fields.
// onSave(patch) and onTest() return promises (see ./api.js).
export function* AlertSettings({settings, commandEditable, onSave, onTest}) {
  let base = {}; // formValues of the latest settings
  let draft = {};
  let saving = false;
  let testing = false;
  let error = null;
  let testResults = null;
  let mounted = true;
  const refresh = () => mounted && this.refresh();

  const edit = (key) => (ev) => {
    draft = {...draft, [key]: ev.target.type === "checkbox" ? ev.target.checked : ev.target.value};
    refresh();
  };

  const save = (ev) => {
    ev.preventDefault();
    let patch;
    try {
      patch = toPatch(draft, base);
    } catch (e) {
      error = e.message;
      return refresh();
    }
    saving = true;
    error = testResults = null;
    refresh();
    onSave(patch)
      .catch((e) => (error = e.message))
      .finally(() => {
        saving = false;
        refresh();
      });
  };

  const test = () => {
    testing = true;
    error = testResults = null;
    refresh();
    onTest()
      .then((results) => (testResults = results))
      .catch((e) => (error = e.message))
      .finally(() => {
        testing = false;
        refresh();
      });
  };

  const number = (key, unit, name) => (
    <span style="white-space: nowrap;">
      <input type="number" min="0" step="any" aria-label={name} value={draft[key]} oninput={edit(key)} style={numberField} />
      {` ${unit}`}
    </span>
  );

  try {
    for ({settings, commandEditable, onSave, onTest} of this) {
      const next = formValues(settings, commandEditable);
      draft = mergeDraft(draft, base, next);
      base = next;
      const dirty = isDirty(draft, base);

      yield (
        <form onsubmit={save}>
          <h3 style={h3}>Rules</h3>
          <div style={grid}>
            <span style={label}>CPU</span>
            <span>
              Alert when a process uses more than {number("cpu_percent", "%", "CPU threshold")} of a core
              for {number("cpu_minutes", "min", "CPU duration in minutes")}
            </span>
            <span style={label}>Disk</span>
            <span>
              Warn when a volume is {number("disk_warn_percent", "%", "Disk warning level")} full, critical
              at {number("disk_critical_percent", "%", "Critical disk level")}
            </span>
            <span style={label}>Reminders</span>
            <span>
              Remind every {number("repeat_hours", "h", "Reminder interval in hours")} while an alert is still active
            </span>
          </div>
          <p style={`${muted} margin-top: 8px;`}>Set a percentage to 0 to turn that check off.</p>

          <h3 style={h3}>Delivery</h3>
          <div style={grid}>
            <span style={label}>macOS</span>
            <label style="cursor: pointer;">
              <input type="checkbox" checked={draft.native} onchange={edit("native")} style="margin-right: 6px;" />
              Show notifications on this Mac
            </label>
            <span style={`${label} align-self: start; padding-top: 4px;`}>Command</span>
            {commandEditable ? (
              <div>
                <textarea
                  rows="2"
                  aria-label="Shell command"
                  value={draft.command}
                  oninput={edit("command")}
                  placeholder={'e.g. curl -fsS -d "$MM_ALERT_BODY" ntfy.sh/my-topic'}
                  style={`${field} width: 100%; font-family: "SF Mono", Menlo, monospace; font-size: 12px; resize: vertical;`}
                />
                <p style={muted}>
                  Run with /bin/sh -c for each notification. Details are in MM_ALERT_* environment
                  variables and as JSON on stdin; exit status 0 means delivered. Leave empty for none.
                </p>
              </div>
            ) : (
              <span style={muted}>
                {settings.has_command ? "A command is set. " : "None. "}
                It can only be seen and changed on the Mac itself.
              </span>
            )}
          </div>

          <div style="display: flex; gap: 6px; align-items: center; margin-top: 16px;">
            <button type="submit" disabled={!dirty || saving} style={primaryButton}>
              {saving ? "Saving…" : "Save"}
            </button>
            {dirty && !saving && (
              <button type="button" style={button} onclick={() => { draft = {...base}; error = null; refresh(); }}>
                Revert
              </button>
            )}
            <button
              type="button"
              disabled={dirty || testing}
              title={dirty ? "Save your changes first" : "Send a notification through each delivery method now"}
              onclick={test}
              style={`${button} margin-left: auto;`}
            >
              {testing ? "Sending…" : "Send Test Notification"}
            </button>
          </div>
          {error && <p style={`${errorText} margin-top: 8px;`}>{error}</p>}
          {testResults && (
            <div style="margin-top: 8px; font-size: 12px;">
              {testResults.length === 0 && <p style={muted}>No delivery method is on.</p>}
              {testResults.map((r) => (
                <p key={r.channel} style={`color: ${r.error ? "#f85149" : "#3fb950"};`}>
                  {CHANNEL_NAMES[r.channel] ?? r.channel}: {r.error || "sent"}
                </p>
              ))}
            </div>
          )}
        </form>
      );
    }
  } finally {
    mounted = false;
  }
}
