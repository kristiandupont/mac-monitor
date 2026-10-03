package procctl

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// startSleep starts a child process and returns it with its start time.
func startSleep(t *testing.T) (*exec.Cmd, int64) {
	t.Helper()
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill() })
	kp, err := unix.SysctlKinfoProc("kern.proc.pid", cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	return cmd, StartTime(kp)
}

// waitForStat waits for pid's kinfo_proc p_stat to become (or stop being) want.
func waitForStat(t *testing.T, pid int, want int8, equal bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		kp, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
		if err == nil && (kp.Proc.P_stat == want) == equal {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("pid %d: p_stat never became %v %d", pid, equal, want)
}

const sstop = 4 // SSTOP in <sys/proc.h>

func TestPauseResumeTerminate(t *testing.T) {
	cmd, start := startSleep(t)
	pid := int32(cmd.Process.Pid)

	if err := Signal(pid, start, Pause); err != nil {
		t.Fatalf("pause: %v", err)
	}
	waitForStat(t, cmd.Process.Pid, sstop, true)

	if err := Signal(pid, start, Resume); err != nil {
		t.Fatalf("resume: %v", err)
	}
	waitForStat(t, cmd.Process.Pid, sstop, false)

	if err := Signal(pid, start, Terminate); err != nil {
		t.Fatalf("terminate: %v", err)
	}
	err := cmd.Wait()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGTERM {
		t.Fatalf("wait: got %v, want SIGTERM", err)
	}

	if err := Signal(pid, start, Terminate); !errors.Is(err, ErrGone) {
		t.Errorf("signal after exit: got %v, want ErrGone", err)
	}
}

func TestSignalRefusals(t *testing.T) {
	cmd, start := startSleep(t)
	pid := int32(cmd.Process.Pid)

	if err := Signal(pid, start+1, Kill); !errors.Is(err, ErrGone) {
		t.Errorf("mismatched start time (reused pid): got %v, want ErrGone", err)
	}
	if err := Signal(pid, start, "hup"); !errors.Is(err, ErrUnknownAction) {
		t.Errorf("unknown action: got %v", err)
	}
	if err := Signal(int32(os.Getpid()), 0, Pause); !errors.Is(err, ErrSelf) {
		t.Errorf("self: got %v", err)
	}
	if os.Getuid() != 0 {
		kp, err := unix.SysctlKinfoProc("kern.proc.pid", 1)
		if err != nil {
			t.Fatal(err)
		}
		if err := Signal(1, StartTime(kp), Resume); !errors.Is(err, ErrNotPermitted) {
			t.Errorf("launchd: got %v, want ErrNotPermitted", err)
		}
	}

	t.Setenv("APP_SANDBOX_CONTAINER_ID", "test")
	if err := Signal(pid, start, Kill); !errors.Is(err, ErrUnsupported) {
		t.Errorf("sandboxed: got %v, want ErrUnsupported", err)
	}
}
