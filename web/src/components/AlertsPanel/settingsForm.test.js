import {describe, it, expect} from "vitest";
import {formValues, mergeDraft, isDirty, toPatch} from "./settingsForm.js";

const settings = {
  enabled: true,
  native: true,
  has_command: true,
  command: "curl ntfy.sh/x",
  repeat_seconds: 86400,
  cpu_percent: 80,
  cpu_duration_seconds: 90,
  cpu_ignore: [],
  disk_warn_percent: 90,
  disk_critical_percent: 95,
};

describe("formValues", () => {
  it("shows durations in minutes and hours", () => {
    const v = formValues(settings, true);
    expect(v.cpu_minutes).toBe("1.5");
    expect(v.repeat_hours).toBe("24");
    expect(v.command).toBe("curl ntfy.sh/x");
  });

  it("leaves the command out when it can't be edited", () => {
    expect("command" in formValues(settings, false)).toBe(false);
  });
});

describe("mergeDraft", () => {
  it("keeps the user's edits and takes everything else from the poll", () => {
    const oldBase = formValues(settings, true);
    const draft = {...oldBase, cpu_percent: "50"};
    const newBase = formValues({...settings, cpu_percent: 70, disk_warn_percent: 85}, true);
    const merged = mergeDraft(draft, oldBase, newBase);
    expect(merged.cpu_percent).toBe("50");
    expect(merged.disk_warn_percent).toBe("85");
  });

  it("fills an empty draft", () => {
    const base = formValues(settings, true);
    expect(mergeDraft({}, {}, base)).toEqual(base);
  });
});

describe("toPatch", () => {
  const base = formValues(settings, true);

  it("sends only changed fields, converted back to seconds", () => {
    const draft = {...base, cpu_minutes: "5", repeat_hours: "0.5", native: false};
    expect(isDirty(draft, base)).toBe(true);
    expect(toPatch(draft, base)).toEqual({cpu_duration_seconds: 300, repeat_seconds: 1800, native: false});
  });

  it("is empty when nothing changed", () => {
    expect(isDirty({...base}, base)).toBe(false);
    expect(toPatch({...base}, base)).toEqual({});
  });

  it("allows 0 to turn a threshold off", () => {
    expect(toPatch({...base, disk_warn_percent: "0"}, base)).toEqual({disk_warn_percent: 0});
  });

  it("rejects blanks, junk and durations that would be 0", () => {
    expect(() => toPatch({...base, cpu_percent: ""}, base)).toThrow("must be a number");
    expect(() => toPatch({...base, cpu_percent: "-1"}, base)).toThrow("can't be negative");
    expect(() => toPatch({...base, cpu_minutes: "0"}, base)).toThrow("more than 0");
    expect(() => toPatch({...base, repeat_hours: "x"}, base)).toThrow("must be a number");
  });
});
