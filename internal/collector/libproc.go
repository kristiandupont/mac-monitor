package collector

/*
#include <libproc.h>
#include <sys/proc_info.h>
#include <mach/mach_time.h>

// Cumulative user+system CPU time (ns) and resident memory of pid. Returns -1
// if unavailable, which is the case for other users' processes.
static int mm_proc_task(int pid, long long *cpu_ns, unsigned long long *rss) {
	struct proc_taskinfo ti;
	if (proc_pidinfo(pid, PROC_PIDTASKINFO, 0, &ti, sizeof(ti)) != sizeof(ti)) {
		return -1;
	}
	static mach_timebase_info_data_t tb;
	if (tb.denom == 0) mach_timebase_info(&tb);
	*cpu_ns = (long long)((ti.pti_total_user + ti.pti_total_system) * tb.numer / tb.denom);
	*rss = ti.pti_resident_size;
	return 0;
}
*/
import "C"

import (
	"time"
	"unsafe"
)

// taskInfo returns pid's cumulative CPU time and resident memory; ok is false
// for processes we may not inspect (other users').
func taskInfo(pid int32) (cpu time.Duration, rss uint64, ok bool) {
	var ns C.longlong
	var r C.ulonglong
	if C.mm_proc_task(C.int(pid), &ns, &r) != 0 {
		return 0, 0, false
	}
	return time.Duration(ns), uint64(r), true
}

// executablePath returns pid's executable path, or "" if unavailable.
func executablePath(pid int32) string {
	var buf [C.PROC_PIDPATHINFO_MAXSIZE]C.char
	if C.proc_pidpath(C.int(pid), unsafe.Pointer(&buf[0]), C.uint32_t(len(buf))) <= 0 {
		return ""
	}
	return C.GoString(&buf[0])
}
