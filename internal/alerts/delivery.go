package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"mac-monitor/internal/storage"
)

const sendTimeout = 30 * time.Second

// Delays before each retry; a notification that still fails after the last
// one is marked failed.
var retryBackoff = []time.Duration{
	time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour, 3 * time.Hour,
}

// runDelivery sleeps until a notification is due or a new one is queued —
// with nothing pending it doesn't wake up at all.
func (e *Engine) runDelivery(ctx context.Context) {
	for {
		e.deliverDue(ctx)

		var timer <-chan time.Time
		if at, ok, err := e.store.NextAttemptAt(); err != nil {
			log.Printf("alerts: next attempt: %v", err)
			timer = time.After(time.Minute)
		} else if ok {
			timer = time.After(max(0, time.Until(time.Unix(at, 0))))
		}
		select {
		case <-ctx.Done():
			return
		case <-e.kick:
		case <-timer:
		}
	}
}

func (e *Engine) deliverDue(ctx context.Context) {
	due, err := e.store.DueNotifications(e.now().Unix())
	if err != nil {
		log.Printf("alerts: due notifications: %v", err)
		return
	}
	for _, n := range due {
		if ctx.Err() != nil {
			return
		}
		if e.cfg.Get().Alerts.Enabled {
			e.attempt(ctx, &n)
		} else {
			// Turned off after this was queued. Sending it once alerts are
			// back on would be stale news.
			n.Status, n.LastError = storage.StatusCancelled, "alerts were turned off"
		}
		if err := e.store.UpdateNotification(n); err != nil {
			log.Printf("alerts: update notification: %v", err)
		}
	}
}

// attempt delivers n once and records the outcome in it.
func (e *Engine) attempt(ctx context.Context, n *storage.Notification) {
	err := e.deliver(ctx, *n)
	n.Attempts++
	now := e.now()
	switch {
	case err == nil:
		n.Status, n.SentAt, n.LastError = storage.StatusSent, now.Unix(), ""
	case n.Attempts > len(retryBackoff):
		n.Status, n.LastError = storage.StatusFailed, err.Error()
	default:
		n.NextAttemptAt, n.LastError = now.Add(retryBackoff[n.Attempts-1]).Unix(), err.Error()
	}
	if err != nil {
		log.Printf("alerts: deliver %s via %s (attempt %d): %v", n.AlertKey, n.Channel, n.Attempts, err)
	}
}

func (e *Engine) deliver(ctx context.Context, n storage.Notification) error {
	if !slices.Contains(enabledChannels(e.cfg.Get().Alerts), n.Channel) {
		return fmt.Errorf("%s notifications have been turned off", n.Channel)
	}
	return e.send(ctx, n.Channel, n)
}

func (e *Engine) send(ctx context.Context, channel string, n storage.Notification) error {
	send, ok := e.channels[channel]
	if !ok {
		return fmt.Errorf("%s notifications are not available", channel)
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	return send(ctx, n)
}

// TestResult is how a test notification went on one channel.
type TestResult struct {
	Channel string `json:"channel"`
	Error   string `json:"error,omitempty"`
}

// SendTest sends a notification through each configured channel right away,
// bypassing the queue (no retries, no history), so the user can check their
// setup. It works while alerts are off.
func (e *Engine) SendTest(ctx context.Context) []TestResult {
	n := storage.Notification{
		AlertKey: KindTest, Kind: KindTest, Subject: "Mac Monitor", Level: LevelWarning,
		Title: "Test notification", Body: "Mac Monitor alerts will arrive like this.",
		CreatedAt: e.now().Unix(),
	}
	results := []TestResult{}
	for _, ch := range enabledChannels(e.cfg.Get().Alerts) {
		r := TestResult{Channel: ch}
		if err := e.send(ctx, ch, n); err != nil {
			r.Error = err.Error()
		}
		results = append(results, r)
	}
	return results
}

func levelName(level int) string {
	switch level {
	case LevelCritical:
		return "critical"
	case LevelWarning:
		return "warning"
	}
	return "resolved"
}

// runCommand runs the configured shell command. Alert details go in the
// environment and on stdin, never into the command string, so process names
// can't inject shell syntax.
func (e *Engine) runCommand(ctx context.Context, n storage.Notification) error {
	command := e.cfg.Get().Alerts.Command
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", command)
	cmd.Env = append(os.Environ(),
		"MM_ALERT_KEY="+n.AlertKey,
		"MM_ALERT_KIND="+n.Kind,
		"MM_ALERT_SUBJECT="+n.Subject,
		"MM_ALERT_LEVEL="+levelName(n.Level),
		"MM_ALERT_TITLE="+n.Title,
		"MM_ALERT_BODY="+n.Body,
		"MM_ALERT_ATTEMPT="+strconv.Itoa(n.Attempts+1),
	)
	payload, err := json.Marshal(map[string]any{
		"key": n.AlertKey, "kind": n.Kind, "subject": n.Subject,
		"level": levelName(n.Level), "title": n.Title, "body": n.Body,
		"created_at": n.CreatedAt,
	})
	if err != nil {
		return err
	}
	cmd.Stdin = bytes.NewReader(payload)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("command timed out after %v", sendTimeout)
		}
		msg := strings.TrimSpace(out.String())
		if len(msg) > 300 {
			msg = msg[:300] + "…"
		}
		if msg != "" {
			return fmt.Errorf("%v: %s", err, msg)
		}
		return err
	}
	return nil
}
