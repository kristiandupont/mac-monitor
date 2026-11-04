package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"mac-monitor/internal/alerts"
	"mac-monitor/internal/config"
)

// AlertService is the part of *alerts.Engine the API exposes.
type AlertService interface {
	Status(withCommand bool) (alerts.Status, error)
	UpdateSettings(alerts.SettingsPatch) error
	SendTest(context.Context) []alerts.TestResult
	Ignore(process string) error
	Unignore(process string) error
}

// handleAlerts includes the shell command only for requests from this Mac:
// it may hold secrets, and other devices log in over plain HTTP.
func (s *Server) handleAlerts(w http.ResponseWriter, r *http.Request) {
	local := isLocal(r)
	st, err := s.alerts.Status(local)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		alerts.Status
		CommandEditable bool `json:"command_editable"`
	}{st, local})
}

// handleAlertSettings takes an alerts.SettingsPatch. Only this Mac may change
// the command: from another device, that would mean anyone with the
// dashboard password could run code here.
func (s *Server) handleAlertSettings(w http.ResponseWriter, r *http.Request) {
	var patch alerts.SettingsPatch
	if !decodeJSON(w, r, &patch) {
		return
	}
	if patch.Command != nil && !isLocal(r) {
		http.Error(w, "the shell command can only be changed on the Mac itself", http.StatusForbidden)
		return
	}
	if err := s.alerts.UpdateSettings(patch); err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, config.ErrInvalid) {
			code = http.StatusBadRequest
		}
		http.Error(w, err.Error(), code)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleAlertTest takes {} (JSON, so other web pages can't trigger it) and
// returns []alerts.TestResult once every channel has answered.
func (s *Server) handleAlertTest(w http.ResponseWriter, r *http.Request) {
	if !decodeJSON(w, r, &struct{}{}) {
		return
	}
	results := s.alerts.SendTest(r.Context())
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

// handleIgnore takes {"process": "name"}.
func (s *Server) handleIgnore(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Process string `json:"process"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if strings.TrimSpace(body.Process) == "" {
		http.Error(w, "expected {\"process\": \"name\"}", http.StatusBadRequest)
		return
	}
	if err := s.alerts.Ignore(body.Process); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleUnignore(w http.ResponseWriter, r *http.Request) {
	process := r.URL.Query().Get("process")
	if process == "" {
		http.Error(w, "missing process", http.StatusBadRequest)
		return
	}
	if err := s.alerts.Unignore(process); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
