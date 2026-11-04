package collector

import (
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"
)

// ProcessCPUTimes returns cumulative CPU time for every process whose stats
// are readable. It makes one sysctl plus one proc_pidinfo call per process and
// no name lookups, so it is cheap enough to run periodically in the background.
func ProcessCPUTimes() (map[int32]time.Duration, error) {
	procs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, err
	}
	times := make(map[int32]time.Duration, len(procs))
	for i := range procs {
		pid := procs[i].Proc.P_pid
		if cpu, _, ok := taskInfo(pid); ok {
			times[pid] = cpu
		}
	}
	return times, nil
}

// ProcessName returns the executable name of pid, or "" if unavailable.
func ProcessName(pid int32) string {
	if path := executablePath(pid); path != "" {
		return filepath.Base(path)
	}
	return ""
}
