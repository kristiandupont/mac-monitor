package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"mac-monitor/internal/collector"
	"mac-monitor/internal/procctl"
)

func (s *Server) handleProcesses(w http.ResponseWriter, r *http.Request) {
	procs, cpuReady, err := collector.CollectProcesses()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		CPUReady   bool                    `json:"cpu_ready"`
		CanControl bool                    `json:"can_control"`
		Processes  []collector.ProcessStat `json:"processes"`
	}{CPUReady: cpuReady, CanControl: procctl.Supported(), Processes: procs})
}

// handleSignal takes {"pid": 123, "start": <ProcessStat.Start>, "action": "pause"}.
func (s *Server) handleSignal(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PID    int32          `json:"pid"`
		Start  int64          `json:"start"`
		Action procctl.Action `json:"action"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	err := procctl.Signal(body.PID, body.Start, body.Action)
	code := http.StatusInternalServerError
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
		return
	case errors.Is(err, procctl.ErrUnknownAction):
		code = http.StatusBadRequest
	case errors.Is(err, procctl.ErrGone):
		code = http.StatusGone
	case errors.Is(err, procctl.ErrUnsupported), errors.Is(err, procctl.ErrNotPermitted), errors.Is(err, procctl.ErrSelf):
		code = http.StatusForbidden
	}
	http.Error(w, err.Error(), code)
}
