package collector

import (
	"os/exec"
	"syscall"
	"testing"
	"time"

	"mac-monitor/internal/procctl"

	"golang.org/x/sys/unix"
)

func TestCollectProcessesReportsPausedChild(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill() })
	pid := int32(cmd.Process.Pid)
	kp, err := unix.SysctlKinfoProc("kern.proc.pid", int(pid))
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Process.Signal(syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		procs, _, err := CollectProcesses()
		if err != nil {
			t.Fatal(err)
		}
		var got *ProcessStat
		for i := range procs {
			if procs[i].PID == pid {
				got = &procs[i]
			}
		}
		if got == nil {
			t.Fatalf("pid %d not listed", pid)
		}
		if got.State == "stopped" {
			if !got.Own {
				t.Error("child should be owned by the current user")
			}
			if got.Start != procctl.StartTime(kp) {
				t.Errorf("start: got %d, want %d", got.Start, procctl.StartTime(kp))
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("state: got %q, want stopped", got.State)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
