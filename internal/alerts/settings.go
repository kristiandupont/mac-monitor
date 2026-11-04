package alerts

import (
	"slices"
	"strings"
	"time"

	"mac-monitor/internal/config"
)

// Settings is the alert config as the dashboard shows it. The ignore list is
// changed through Ignore and Unignore, everything else through UpdateSettings.
type Settings struct {
	Enabled    bool `json:"enabled"`
	Native     bool `json:"native"`
	HasCommand bool `json:"has_command"`
	// Only filled in when asked for (see Status): the server may be reachable
	// from other devices, and the command may contain secrets.
	Command             string   `json:"command,omitempty"`
	RepeatSeconds       int64    `json:"repeat_seconds"`
	CPUPercent          float64  `json:"cpu_percent"`
	CPUDurationSeconds  int64    `json:"cpu_duration_seconds"`
	CPUIgnore           []string `json:"cpu_ignore"`
	DiskWarnPercent     float64  `json:"disk_warn_percent"`
	DiskCriticalPercent float64  `json:"disk_critical_percent"`
}

// SettingsPatch changes the fields that are set.
type SettingsPatch struct {
	Enabled             *bool    `json:"enabled"`
	Native              *bool    `json:"native"`
	Command             *string  `json:"command"`
	RepeatSeconds       *int64   `json:"repeat_seconds"`
	CPUPercent          *float64 `json:"cpu_percent"`
	CPUDurationSeconds  *int64   `json:"cpu_duration_seconds"`
	DiskWarnPercent     *float64 `json:"disk_warn_percent"`
	DiskCriticalPercent *float64 `json:"disk_critical_percent"`
}

func settingsFrom(cfg config.Alerts, withCommand bool) Settings {
	s := Settings{
		Enabled:             cfg.Enabled,
		Native:              cfg.Native,
		HasCommand:          strings.TrimSpace(cfg.Command) != "",
		RepeatSeconds:       int64(time.Duration(cfg.Repeat) / time.Second),
		CPUPercent:          cfg.CPU.Percent,
		CPUDurationSeconds:  int64(time.Duration(cfg.CPU.Duration) / time.Second),
		CPUIgnore:           cfg.CPU.Ignore,
		DiskWarnPercent:     cfg.Disk.WarnPercent,
		DiskCriticalPercent: cfg.Disk.CriticalPercent,
	}
	if withCommand {
		s.Command = cfg.Command
	}
	return s
}

// UpdateSettings saves the fields set in p. Invalid values are refused with
// an error wrapping config.ErrInvalid. Rules read the config on every
// evaluation, so changes apply from the next sample on.
func (e *Engine) UpdateSettings(p SettingsPatch) error {
	return e.cfg.Update(func(c *config.Config) {
		a := &c.Alerts
		set(&a.Enabled, p.Enabled)
		set(&a.Native, p.Native)
		set(&a.Command, p.Command)
		setSeconds(&a.Repeat, p.RepeatSeconds)
		set(&a.CPU.Percent, p.CPUPercent)
		setSeconds(&a.CPU.Duration, p.CPUDurationSeconds)
		set(&a.Disk.WarnPercent, p.DiskWarnPercent)
		set(&a.Disk.CriticalPercent, p.DiskCriticalPercent)
	})
}

func set[T any](dst, v *T) {
	if v != nil {
		*dst = *v
	}
}

func setSeconds(dst *config.Duration, secs *int64) {
	if secs != nil {
		*dst = config.Duration(time.Duration(*secs) * time.Second)
	}
}

// Enabled and SetEnabled are the master switch, for the menu bar.
func (e *Engine) Enabled() bool { return e.cfg.Get().Alerts.Enabled }

func (e *Engine) SetEnabled(on bool) error {
	return e.UpdateSettings(SettingsPatch{Enabled: &on})
}

// Ignore stops CPU alerts for a process name and resolves any active one.
func (e *Engine) Ignore(name string) error {
	name = strings.TrimSpace(name)
	err := e.cfg.Update(func(c *config.Config) {
		if !isIgnored(c.Alerts.CPU.Ignore, name) {
			c.Alerts.CPU.Ignore = append(c.Alerts.CPU.Ignore, name)
		}
	})
	if err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for key, a := range e.alerts {
		if a.Kind == KindCPU && strings.EqualFold(a.Subject, name) {
			e.set(key, a.Kind, a.Subject, LevelResolved, a.Title, a.Body)
		}
	}
	return nil
}

func (e *Engine) Unignore(name string) error {
	return e.cfg.Update(func(c *config.Config) {
		c.Alerts.CPU.Ignore = slices.DeleteFunc(c.Alerts.CPU.Ignore, func(s string) bool {
			return strings.EqualFold(s, name)
		})
	})
}

func isIgnored(list []string, name string) bool {
	return slices.ContainsFunc(list, func(s string) bool { return strings.EqualFold(s, name) })
}
