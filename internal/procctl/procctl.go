package procctl

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

type Action string

const (
	Terminate Action = "terminate" // SIGTERM: ask the process to quit
	Kill      Action = "kill"      // SIGKILL: force quit
	Pause     Action = "pause"     // SIGSTOP
	Resume    Action = "resume"    // SIGCONT
)

var signals = map[Action]unix.Signal{
	Terminate: unix.SIGTERM,
	Kill:      unix.SIGKILL,
	Pause:     unix.SIGSTOP,
	Resume:    unix.SIGCONT,
}

var (
	ErrUnsupported   = errors.New("controlling processes isn't possible in the App Store version")
	ErrUnknownAction = errors.New("unknown action")
	ErrSelf          = errors.New("use the menu bar to quit Mac Monitor")
	ErrGone          = errors.New("the process has exited")
	ErrNotPermitted  = errors.New("not permitted: the process belongs to another user")
)

// Supported reports whether processes can be signalled at all. App Sandbox
// only allows signalling processes inside the same sandbox.
func Supported() bool {
	return os.Getenv("APP_SANDBOX_CONTAINER_ID") == ""
}

// StartTime returns a process's start time in microseconds since the epoch.
// Together with the pid it identifies a process even after the pid is reused.
func StartTime(kp *unix.KinfoProc) int64 {
	t := kp.Proc.P_starttime
	return t.Sec*1e6 + int64(t.Usec)
}

// Signal performs action on pid, provided it is still the process that
// started at start (see StartTime).
func Signal(pid int32, start int64, action Action) error {
	if !Supported() {
		return ErrUnsupported
	}
	sig, ok := signals[action]
	if !ok {
		return ErrUnknownAction
	}
	// Pausing ourselves would leave nothing to resume us with.
	if int(pid) == os.Getpid() {
		return ErrSelf
	}
	kp, err := unix.SysctlKinfoProc("kern.proc.pid", int(pid))
	if err != nil || kp.Proc.P_pid != pid || StartTime(kp) != start {
		return ErrGone
	}
	switch err := unix.Kill(int(pid), sig); {
	case errors.Is(err, unix.ESRCH):
		return ErrGone
	case errors.Is(err, unix.EPERM):
		return ErrNotPermitted
	default:
		return err
	}
}
