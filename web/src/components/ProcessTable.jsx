import {fmtSize, sortProcesses} from "../utils.js";

const COL = {
  name:    {label: "Process",  flex: "1 1 auto",   align: "left"},
  cpu:     {label: "CPU %",    flex: "0 0 80px",   align: "right"},
  mem:     {label: "Memory",   flex: "0 0 90px",   align: "right"},
  pid:     {label: "PID",      flex: "0 0 60px",   align: "right"},
  actions: {label: "",         flex: "0 0 210px",  align: "right"},
};

const cellStyle = (col) =>
  `flex: ${col.flex}; text-align: ${col.align}; padding: 5px 8px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;`;

const headerStyle = (col) =>
  `${cellStyle(col)} font-size: 11px; color: #8b949e; text-transform: uppercase; letter-spacing: 0.06em;`;

const button = (color = "#8b949e") =>
  `padding: 1px 8px; margin-left: 4px; border-radius: 12px; border: 1px solid #30363d; background: transparent; color: ${color}; font-size: 11px; cursor: pointer;`;

const badge = "margin-left: 8px; padding: 0 6px; border-radius: 8px; border: 1px solid #d29922; color: #d29922; font-size: 11px;";

// Names of processes that are part of macOS are dimmed, so the user's own
// apps and tools stand out.
const SYSTEM_NAME = "#6e7681";

// processes: GET /api/processes `processes` (or null while loading)
// canControl: false in the App Store build, where processes can't be signalled
// onSignal(process, action): action is "terminate" | "kill" | "pause" | "resume"
export function ProcessTable({processes, canControl, error, onSignal}) {
  if (!processes) {
    return (
      <p style="color: #8b949e; text-align: center; padding: 40px 0;">
        Loading…
      </p>
    );
  }

  const sorted = sortProcesses(processes);
  const confirmed = (p, action) =>
    confirm(`${action} ${p.name} (PID ${p.pid})? Unsaved work may be lost.`);

  return (
    <div style="font-size: 13px; color: #e6edf3;">
      {error && <p style="color: #f85149; margin-bottom: 12px;">{error}</p>}
      <p style="font-size: 12px; color: #8b949e; margin-bottom: 8px;">
        <span style={`color: ${SYSTEM_NAME};`}>Dimmed names</span> are part of macOS.
      </p>

      {/* header */}
      <div style="display: flex; border-bottom: 1px solid #30363d; margin-bottom: 2px;">
        <span style={headerStyle(COL.name)}>{COL.name.label}</span>
        <span style={headerStyle(COL.cpu)}>{COL.cpu.label}</span>
        <span style={headerStyle(COL.mem)}>{COL.mem.label}</span>
        <span style={headerStyle(COL.pid)}>{COL.pid.label}</span>
        {canControl && <span style={headerStyle(COL.actions)} />}
      </div>

      {/* rows */}
      <div style="max-height: 70vh; overflow-y: auto; scrollbar-gutter: stable;">
        {sorted.map(p => {
          const paused = p.state === "stopped";
          return (
            <div key={p.pid} class="proc-row"
              style="display: flex; border-bottom: 1px solid #21262d; align-items: center;"
            >
              <span
                style={`${cellStyle(COL.name)}${p.system ? ` color: ${SYSTEM_NAME};` : ""}`}
                title={p.system ? `${p.name} (part of macOS)` : p.name}
              >
                {p.name}
                {paused && <span style={badge}>Paused</span>}
              </span>
              <span style={`${cellStyle(COL.cpu)}; color: ${cpuColor(p.cpu_percent)};`}>
                {p.cpu_percent.toFixed(1)}
              </span>
              <span style={cellStyle(COL.mem)}>{fmtSize(p.mem_rss)}</span>
              <span style={`${cellStyle(COL.pid)}; color: #8b949e;`}>{p.pid}</span>
              {canControl && (
                <span class="proc-actions" style={`${cellStyle(COL.actions)}; padding-top: 3px; padding-bottom: 3px;`}>
                  {p.own && (
                    <>
                      <button style={button()} onclick={() => onSignal(p, paused ? "resume" : "pause")}>
                        {paused ? "Resume" : "Pause"}
                      </button>
                      <button style={button()} onclick={() => confirmed(p, "Quit") && onSignal(p, "terminate")}>
                        Quit
                      </button>
                      <button style={button("#f85149")} onclick={() => confirmed(p, "Force quit") && onSignal(p, "kill")}>
                        Force Quit
                      </button>
                    </>
                  )}
                </span>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}

function cpuColor(pct) {
  if (pct >= 50) return "#f85149";
  if (pct >= 20) return "#d29922";
  if (pct >= 5)  return "#3fb950";
  return "#e6edf3";
}
