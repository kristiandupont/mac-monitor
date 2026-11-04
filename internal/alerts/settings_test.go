package alerts

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"mac-monitor/internal/config"
	"mac-monitor/internal/storage"
)

func TestUpdateSettings(t *testing.T) {
	h := newHarness(t, nil)
	e := h.engine()
	pct, secs := 50.0, int64(90)
	if err := e.UpdateSettings(SettingsPatch{CPUPercent: &pct, CPUDurationSeconds: &secs}); err != nil {
		t.Fatal(err)
	}
	st, _ := e.Status(false)
	if s := st.Settings; s.CPUPercent != 50 || s.CPUDurationSeconds != 90 || s.RepeatSeconds != 86400 || !s.Native || !s.Enabled {
		t.Errorf("only the patched fields should change: %+v", s)
	}
	zero := int64(0)
	if err := e.UpdateSettings(SettingsPatch{RepeatSeconds: &zero}); !errors.Is(err, config.ErrInvalid) {
		t.Errorf("zero repeat: got %v, want ErrInvalid", err)
	}
}

func TestStatusHidesCommandUnlessAsked(t *testing.T) {
	h := newHarness(t, func(c *config.Config) { c.Alerts.Command = "curl -u me:secret …" })
	e := h.engine()
	hidden, _ := e.Status(false)
	shown, _ := e.Status(true)
	if hidden.Settings.Command != "" || !hidden.Settings.HasCommand || shown.Settings.Command != "curl -u me:secret …" {
		t.Errorf("hidden %+v, shown %+v", hidden.Settings, shown.Settings)
	}
}

func TestAlertsOff(t *testing.T) {
	h := newHarness(t, nil)
	h.names = map[int32]string{1: "render"}
	h.cpu = map[int32]time.Duration{1: 0}
	e := h.engine()

	// One alert already reported, and one whose delivery is waiting for a retry.
	e.sampleCPUOnce()
	for i := 0; i < 11; i++ {
		h.cpuStep(e, map[int32]float64{1: 100})
	}
	expectTitles(t, "before", h.deliver(e), "High CPU: render")
	h.nativeErr = errors.New("busy")
	e.ObserveSnapshot(disk(91))
	h.deliver(e)
	h.nativeErr = nil

	if err := e.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	e.ObserveSnapshot(disk(99))
	for i := 0; i < 20; i++ {
		h.cpuStep(e, map[int32]float64{1: 100})
	}
	h.advance(retryBackoff[0])
	expectTitles(t, "while off", h.deliver(e))
	if ns, _ := h.db.RecentNotifications(1); ns[0].Status != storage.StatusCancelled {
		t.Errorf("retry due while off: %+v", ns[0])
	}
	if n := activeCount(e); n != 2 {
		t.Errorf("active while off = %d, want 2 (kept, not resolved)", n)
	}

	if err := e.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	e.ObserveSnapshot(disk(99))
	e.sampleCPUOnce()
	for i := 0; i < 3; i++ {
		h.cpuStep(e, map[int32]float64{1: 100})
	}
	// The ongoing CPU alert is old news; the disk filling up while off isn't.
	expectTitles(t, "back on", h.deliver(e), "Disk almost full")
	if n := activeCount(e); n != 2 {
		t.Errorf("active after turning back on = %d, want 2", n)
	}
}

func TestSendTest(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out")
	h := newHarness(t, func(c *config.Config) {
		c.Alerts.Enabled = false // testing works while alerts are off
		c.Alerts.Command = `echo "$MM_ALERT_KIND" > ` + out + `; echo nope; exit 4`
	})
	e := h.engine()
	got := e.SendTest(context.Background())
	if len(got) != 2 || got[0] != (TestResult{Channel: ChannelNative}) ||
		got[1] != (TestResult{Channel: ChannelCommand, Error: "exit status 4: nope"}) {
		t.Errorf("results: %+v", got)
	}
	if len(h.native) != 1 || readFile(t, out) != "test\n" {
		t.Errorf("native %v, command saw %q", h.native, readFile(t, out))
	}
	if ns, _ := h.db.RecentNotifications(10); len(ns) != 0 {
		t.Errorf("test notifications must not be queued: %+v", ns)
	}
}
