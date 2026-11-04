// Pure helpers behind AlertSettings: the form edits strings (what the inputs
// hold) and only changed fields are sent back as a patch.

const round = (n) => String(Math.round(n * 100) / 100);

// Form fields → how to show a settings value, and how to turn the edited
// value back into a patch field. Durations are edited in friendlier units.
const FIELDS = {
  cpu_percent: {
    show: (s) => round(s.cpu_percent),
    patch: (v) => ({cpu_percent: number(v, "The CPU threshold", 0)}),
  },
  cpu_minutes: {
    show: (s) => round(s.cpu_duration_seconds / 60),
    patch: (v) => ({cpu_duration_seconds: Math.round(number(v, "The CPU duration", 1 / 60) * 60)}),
  },
  disk_warn_percent: {
    show: (s) => round(s.disk_warn_percent),
    patch: (v) => ({disk_warn_percent: number(v, "The disk warning level", 0)}),
  },
  disk_critical_percent: {
    show: (s) => round(s.disk_critical_percent),
    patch: (v) => ({disk_critical_percent: number(v, "The critical disk level", 0)}),
  },
  repeat_hours: {
    show: (s) => round(s.repeat_seconds / 3600),
    patch: (v) => ({repeat_seconds: Math.round(number(v, "The reminder interval", 1 / 3600) * 3600)}),
  },
  native: {show: (s) => s.native, patch: (v) => ({native: v})},
  // Only present for requests from the Mac itself; see formValues.
  command: {show: (s) => s.command ?? "", patch: (v) => ({command: v})},
};

function number(v, what, min) {
  const n = Number(v);
  if (String(v).trim() === "" || !Number.isFinite(n)) throw new Error(`${what} must be a number.`);
  if (n < min) throw new Error(min > 0 ? `${what} must be more than 0.` : `${what} can't be negative.`);
  return n;
}

// The form's values for settings from GET /api/alerts. The command is left out
// unless it can be edited, so it's never part of a patch from other devices.
export function formValues(settings, commandEditable) {
  const values = {};
  for (const [key, field] of Object.entries(FIELDS)) {
    if (key !== "command" || commandEditable) values[key] = field.show(settings);
  }
  return values;
}

// Takes newly polled values into the draft, except where the user has
// changed a field (it differs from what the draft was based on).
export function mergeDraft(draft, oldBase, newBase) {
  const next = {};
  for (const key of Object.keys(newBase)) {
    next[key] = key in draft && draft[key] !== oldBase[key] ? draft[key] : newBase[key];
  }
  return next;
}

export function isDirty(draft, base) {
  return Object.keys(base).some((key) => draft[key] !== base[key]);
}

// The PATCH /api/alerts/settings body for the fields that changed. Throws an
// Error with a message for the user if a value is invalid.
export function toPatch(draft, base) {
  let patch = {};
  for (const key of Object.keys(base)) {
    if (draft[key] !== base[key]) patch = {...patch, ...FIELDS[key].patch(draft[key])};
  }
  return patch;
}
