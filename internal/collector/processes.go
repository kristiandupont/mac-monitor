package collector

import (
	"os"
	"sync"
	"time"

	"mac-monitor/internal/procctl"

	"github.com/shirou/gopsutil/v3/process"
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
	// Microseconds since the epoch; see procctl.StartTime.
	Start int64 `json:"start"`
}

// p_stat values from <sys/proc.h>.
var procStates = map[int8]string{1: "idle", 2: "running", 3: "sleeping", 4: "stopped", 5: "zombie"}

type procTimes struct {
	user   float64
	system float64
	at     time.Time
}

// staleThreshold is how long without a call before the cached CPU times are
// considered too old to produce meaningful deltas.
const staleThreshold = 15 * time.Second

var procCache struct {
	mu       sync.Mutex
	times    map[int32]procTimes
	lastCall time.Time
}

func init() {
	procCache.times = make(map[int32]procTimes)
}

func CollectProcesses() ([]ProcessStat, bool, error) {
	// One sysctl for every process's state, owner and start time. (gopsutil's
	// Status() runs ps once per process.)
	kprocs, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, false, err
	}
	uid := uint32(os.Getuid())

	now := time.Now()
	newTimes := make(map[int32]procTimes, len(kprocs))
	stats := make([]ProcessStat, 0, len(kprocs))

	procCache.mu.Lock()
	prev := procCache.times
	ready := !procCache.lastCall.IsZero() && now.Sub(procCache.lastCall) <= staleThreshold
	procCache.mu.Unlock()

	for i := range kprocs {
		kp := &kprocs[i]
		p := &process.Process{Pid: kp.Proc.P_pid}
		name, err := p.Name()
		if err != nil {
			name = "?"
		}

		t, err := p.Times()
		if err != nil {
			continue
		}

		user := t.User
		sys := t.System
		newTimes[p.Pid] = procTimes{user: user, system: sys, at: now}

		var cpuPct float64
		if last, ok := prev[p.Pid]; ok {
			elapsed := now.Sub(last.at).Seconds()
			if elapsed > 0 {
				cpuPct = ((user - last.user) + (sys - last.system)) / elapsed * 100
				if cpuPct < 0 {
					cpuPct = 0
				}
			}
		}

		mem, err := p.MemoryInfo()
		var rss uint64
		if err == nil && mem != nil {
			rss = mem.RSS
		}

		stats = append(stats, ProcessStat{
			PID:        p.Pid,
			Name:       name,
			CPUPercent: cpuPct,
			MemRSS:     rss,
			State:      procStates[kp.Proc.P_stat],
			Own:        kp.Eproc.Pcred.P_ruid == uid,
			Start:      procctl.StartTime(kp),
		})
	}

	procCache.mu.Lock()
	procCache.times = newTimes
	procCache.lastCall = now
	procCache.mu.Unlock()

	return stats, ready, nil
}
