package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"mac-monitor/internal/alerts"
	"mac-monitor/internal/collector"
	"mac-monitor/internal/config"
	"mac-monitor/internal/storage"
)

func newTestServer(t *testing.T) (*Server, *storage.DB) {
	t.Helper()
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return New(db, NewHub(), os.DirFS("."), 24*time.Hour, &fakeAlerts{}), db
}

func emptySnap(ts int64) *collector.Snapshot {
	return &collector.Snapshot{
		Timestamp:   ts,
		CPUPerCore:  []float64{},
		NetStats:    []collector.NetStat{},
		GPUStats:    []collector.GPUStat{},
		DiskStats:   []collector.DiskStat{},
		DiskIOStats: []collector.DiskIOStat{},
	}
}

func TestHandleHistory_Empty(t *testing.T) {
	srv, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/history", nil)
	w := httptest.NewRecorder()
	srv.handleHistory(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", w.Code)
	}
	var snaps []*collector.Snapshot
	if err := json.NewDecoder(w.Body).Decode(&snaps); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(snaps) != 0 {
		t.Errorf("expected empty slice, got %d items", len(snaps))
	}
}

func TestHandleHistory_WithData(t *testing.T) {
	srv, db := newTestServer(t)

	now := time.Now().Unix()
	snap := emptySnap(now)
	snap.CPUPercent = 55.0
	if err := db.Insert(snap); err != nil {
		t.Fatalf("Insert: %v", err)
	}

	url := fmt.Sprintf("/api/history?from=%d&to=%d", now-1, now+1)
	req := httptest.NewRequest(http.MethodGet, url, nil)
	w := httptest.NewRecorder()
	srv.handleHistory(w, req)

	var snaps []*collector.Snapshot
	if err := json.NewDecoder(w.Body).Decode(&snaps); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(snaps) != 1 {
		t.Fatalf("expected 1 snapshot, got %d", len(snaps))
	}
	if snaps[0].CPUPercent != 55.0 {
		t.Errorf("CPUPercent: got %v, want 55", snaps[0].CPUPercent)
	}
}

func TestHandleLatest_Empty(t *testing.T) {
	srv, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/latest", nil)
	w := httptest.NewRecorder()
	srv.handleLatest(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", w.Code)
	}
}

func TestHandleLatest_WithData(t *testing.T) {
	srv, db := newTestServer(t)

	snap := emptySnap(time.Now().Unix())
	snap.MemPercent = 77.0
	if err := db.Insert(snap); err != nil {
		t.Fatalf("Insert: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/latest", nil)
	w := httptest.NewRecorder()
	srv.handleLatest(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want 200", w.Code)
	}
	var got collector.Snapshot
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.MemPercent != 77.0 {
		t.Errorf("MemPercent: got %v, want 77", got.MemPercent)
	}
}

func TestHandleConfig(t *testing.T) {
	srv, _ := newTestServer(t)
	w := httptest.NewRecorder()
	srv.handleConfig(w, httptest.NewRequest(http.MethodGet, "/api/config", nil))

	var cfg struct {
		RetentionSeconds int64 `json:"retention_seconds"`
	}
	if err := json.NewDecoder(w.Body).Decode(&cfg); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if cfg.RetentionSeconds != 86400 {
		t.Errorf("retention_seconds: got %d, want 86400", cfg.RetentionSeconds)
	}
}

type fakeAlerts struct {
	ignored []string
	command string
	patches []alerts.SettingsPatch
	// patchErr, when set, is returned by UpdateSettings.
	patchErr error
}

func (f *fakeAlerts) Status(withCommand bool) (alerts.Status, error) {
	st := alerts.Status{Settings: alerts.Settings{CPUIgnore: f.ignored, HasCommand: f.command != ""}}
	if withCommand {
		st.Settings.Command = f.command
	}
	return st, nil
}
func (f *fakeAlerts) UpdateSettings(p alerts.SettingsPatch) error {
	if f.patchErr != nil {
		return f.patchErr
	}
	f.patches = append(f.patches, p)
	return nil
}
func (f *fakeAlerts) SendTest(context.Context) []alerts.TestResult {
	return []alerts.TestResult{{Channel: alerts.ChannelNative}}
}
func (f *fakeAlerts) Ignore(p string) error { f.ignored = append(f.ignored, p); return nil }
func (f *fakeAlerts) Unignore(p string) error {
	f.ignored = slices.DeleteFunc(f.ignored, func(s string) bool { return s == p })
	return nil
}

func TestIgnoreEndpoints(t *testing.T) {
	srv, _ := newTestServer(t)
	fake := srv.alerts.(*fakeAlerts)
	do := func(method, url, contentType, body string) int {
		req := httptest.NewRequest(method, url, strings.NewReader(body))
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		w := httptest.NewRecorder()
		srv.mux.ServeHTTP(w, req)
		return w.Code
	}

	if code := do("POST", "/api/alerts/ignore", "text/plain", `{"process":"x"}`); code != http.StatusUnsupportedMediaType {
		t.Errorf("non-JSON POST: got %d", code)
	}
	if code := do("POST", "/api/alerts/ignore", "application/json", `{"process":" "}`); code != http.StatusBadRequest {
		t.Errorf("blank process: got %d", code)
	}
	if code := do("POST", "/api/alerts/ignore", "application/json", `{"process":"ffmpeg"}`); code != http.StatusNoContent {
		t.Errorf("ignore: got %d", code)
	}
	if code := do("GET", "/api/alerts", "", ""); code != http.StatusOK || !slices.Equal(fake.ignored, []string{"ffmpeg"}) {
		t.Errorf("status: got %d, ignored %v", code, fake.ignored)
	}
	if code := do("DELETE", "/api/alerts/ignore?process=ffmpeg", "", ""); code != http.StatusNoContent || len(fake.ignored) != 0 {
		t.Errorf("unignore: got %d, ignored %v", code, fake.ignored)
	}
}

func TestSignalEndpointErrors(t *testing.T) {
	srv, _ := newTestServer(t)
	post := func(contentType, body string) int {
		req := local(httptest.NewRequest("POST", "/api/processes/signal", strings.NewReader(body)))
		req.Header.Set("Content-Type", contentType)
		return serve(srv, req).Code
	}
	if code := post("text/plain", `{"pid":1,"start":0,"action":"kill"}`); code != http.StatusUnsupportedMediaType {
		t.Errorf("non-JSON: got %d", code)
	}
	if code := post("application/json", fmt.Sprintf(`{"pid":%d,"start":0,"action":"hup"}`, os.Getpid())); code != http.StatusBadRequest {
		t.Errorf("unknown action: got %d", code)
	}
	if code := post("application/json", `{"pid":99999999,"start":0,"action":"kill"}`); code != http.StatusGone {
		t.Errorf("missing process: got %d", code)
	}
	if code := post("application/json", fmt.Sprintf(`{"pid":%d,"start":0,"action":"pause"}`, os.Getpid())); code != http.StatusForbidden {
		t.Errorf("self: got %d", code)
	}
}

func TestAlertSettingsEndpoint(t *testing.T) {
	srv, _ := newTestServer(t)
	fake := srv.alerts.(*fakeAlerts)
	fake.command = "curl -d secret ntfy.sh/x"
	// srv.mux skips auth, so a plain httptest request is a logged-in device.
	do := func(req *http.Request) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		srv.mux.ServeHTTP(w, req)
		return w
	}
	patch := func(body string) *http.Request {
		req := httptest.NewRequest("PATCH", "/api/alerts/settings", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		return req
	}

	if w := do(patch(`{"enabled":false,"cpu_percent":50}`)); w.Code != http.StatusNoContent ||
		len(fake.patches) != 1 || *fake.patches[0].Enabled || *fake.patches[0].CPUPercent != 50 || fake.patches[0].Native != nil {
		t.Errorf("patch: got %d, %+v", w.Code, fake.patches)
	}
	if w := do(patch(`{"command":"rm -rf ~"}`)); w.Code != http.StatusForbidden || len(fake.patches) != 1 {
		t.Errorf("command from another device: got %d", w.Code)
	}
	if w := do(local(patch(`{"command":"say hi"}`))); w.Code != http.StatusNoContent || *fake.patches[1].Command != "say hi" {
		t.Errorf("command from this Mac: got %d", w.Code)
	}
	fake.patchErr = fmt.Errorf("%w: too low", config.ErrInvalid)
	if w := do(patch(`{"repeat_seconds":0}`)); w.Code != http.StatusBadRequest {
		t.Errorf("invalid: got %d", w.Code)
	}

	get := func(req *http.Request) (st struct {
		Settings        alerts.Settings `json:"settings"`
		CommandEditable bool            `json:"command_editable"`
	}) {
		w := do(req)
		if err := json.NewDecoder(w.Body).Decode(&st); err != nil {
			t.Fatal(err)
		}
		return st
	}
	if st := get(httptest.NewRequest("GET", "/api/alerts", nil)); st.Settings.Command != "" || !st.Settings.HasCommand || st.CommandEditable {
		t.Errorf("status for another device: %+v", st)
	}
	if st := get(local(httptest.NewRequest("GET", "/api/alerts", nil))); st.Settings.Command != fake.command || !st.CommandEditable {
		t.Errorf("status for this Mac: %+v", st)
	}
}

func TestAlertTestEndpointNeedsJSON(t *testing.T) {
	srv, _ := newTestServer(t)
	post := func(contentType string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/alerts/test", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", contentType)
		w := httptest.NewRecorder()
		srv.mux.ServeHTTP(w, req)
		return w
	}
	if w := post("text/plain"); w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("non-JSON: got %d", w.Code)
	}
	w := post("application/json")
	var results []alerts.TestResult
	if err := json.NewDecoder(w.Body).Decode(&results); err != nil || len(results) != 1 {
		t.Errorf("got %d %v %v", w.Code, results, err)
	}
}

func TestHubSendsLatestOnConnect(t *testing.T) {
	hub := NewHub()
	early := &wsClient{send: make(chan *collector.Snapshot, 16)}
	hub.add(early)
	if len(early.send) != 0 {
		t.Fatal("nothing collected yet, nothing to send")
	}
	hub.Broadcast(emptySnap(1))
	hub.Broadcast(emptySnap(2))
	late := &wsClient{send: make(chan *collector.Snapshot, 16)}
	hub.add(late)
	if got := <-late.send; got.Timestamp != 2 || len(late.send) != 0 {
		t.Errorf("got ts %d (+%d queued), want only the latest", got.Timestamp, len(late.send))
	}
}
