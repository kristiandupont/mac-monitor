package collector

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"mac-monitor/internal/procctl"

	"golang.org/x/sys/unix"
)

type ProcessStat struct {
	PID        int32   `json:"pid"`
	Name       string  `json:"name"`
	CPUPercent float64 `json:"cpu_percent"`
	MemRSS     uint64  `json:"mem_rss"`
	// "running", "sleeping", "stopped" (paused), "zombie" or "idle".
	State string `json:"state"`
	// Owned by the current user, so it can be signalled.
	Own bool `json:"own"`
	// Part of macOS rather than something the user installed or runs; see
	// isSystemPath.
	System bool `json:"system"`
	// Microseconds since the epoch; see procctl.StartTime.
	Start int64 `json:"start"`
}

// p_stat values from <sys/proc.h>.
var procStates = map[int8]string{1: "idle", 2: "running", 3: "sleeping", 4: "stopped", 5: "zombie"}

const (
	// A previous sample older than this would average CPU over too long a
	// time to show what is busy now.
	staleThreshold = 15 * time.Second
	// How long the first call measures CPU over: enough to sort by, short
	// enough that the list still appears right away.
	primeDelay = 500 * time.Millisecond
)

// The previous call's CPU times, which CPU% is measured against.
var procCache struct {
	sync.Mutex
	times map[int32]time.Duration
	at    time.Time
}

// CollectProcesses lists the processes whose stats are readable, which are
// nearly all the current user's. CPU% is measured since the previous call. If
// there wasn't a recent one, it takes a baseline and waits primeDelay first,
// so the list can be sorted by CPU from the first request.
func CollectProcesses() ([]ProcessStat, error) {
	procCache.Lock()
	defer procCache.Unlock()
	if time.Since(procCache.at) > staleThreshold {
		times, err := ProcessCPUTimes()
		if err != nil {
			return nil, err
		}
		procCache.times, procCache.at = times, time.Now()
		time.Sleep(primeDelay)
	}

	// One sysctl for every process's state, owner and start time. (gopsutil's
	// Status() runs ps once per process.)
	kprocs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, err
	}
	uid := uint32(os.Getuid())
	now := time.Now()
	elapsed := now.Sub(procCache.at)
	times := make(map[int32]time.Duration, len(kprocs))
	stats := make([]ProcessStat, 0, len(kprocs))

	for i := range kprocs {
		kp := &kprocs[i]
		pid := kp.Proc.P_pid
		cpu, rss, ok := taskInfo(pid)
		if !ok {
			continue
		}
		times[pid] = cpu
		var pct float64
		if last, ok := procCache.times[pid]; ok && cpu > last {
			pct = float64(cpu-last) / float64(elapsed) * 100
		}
		// The path's base name isn't truncated to 16 bytes like p_comm.
		path := executablePath(pid)
		name := filepath.Base(path)
		if path == "" {
			name = unix.ByteSliceToString(kp.Proc.P_comm[:])
		}
		stats = append(stats, ProcessStat{
			PID:        pid,
			Name:       name,
			CPUPercent: pct,
			MemRSS:     rss,
			State:      procStates[kp.Proc.P_stat],
			Own:        kp.Eproc.Pcred.P_ruid == uid,
			System:     isSystemPath(path),
			Start:      procctl.StartTime(kp),
		})
	}

	procCache.times, procCache.at = times, now
	return stats, nil
}

// Where macOS itself lives: the sealed system volume, Apple's cryptexes
// (under /System/Volumes/Preboot; Safari and WebKit are there) and
// /Library/Apple. Apple's own apps (Safari, Mail, Terminal) count as macOS
// too; apps from /Applications, including Apple's App Store ones, don't.
var systemPrefixes = []string{"/System/", "/usr/", "/bin/", "/sbin/", "/Library/Apple/"}

// isSystemPath reports whether an executable is part of macOS. An unknown
// path ("") is not.
func isSystemPath(path string) bool {
	// The user's data volume is also reachable under /System/Volumes/Data.
	if rest, ok := strings.CutPrefix(path, "/System/Volumes/Data/"); ok {
		path = "/" + rest
	}
	if strings.HasPrefix(path, "/usr/local/") {
		return false // Homebrew and other installers
	}
	for _, p := range systemPrefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}
