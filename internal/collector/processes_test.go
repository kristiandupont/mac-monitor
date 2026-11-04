package collector

import (
	"os"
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
		procs, err := CollectProcesses()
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

func findProcess(t *testing.T, procs []ProcessStat, pid int) ProcessStat {
	t.Helper()
	for _, p := range procs {
		if p.PID == int32(pid) {
			return p
		}
	}
	t.Fatalf("pid %d not listed", pid)
	return ProcessStat{}
}

func TestCollectProcessesMeasuresCPUOnFirstCall(t *testing.T) {
	cmd := exec.Command("/usr/bin/yes") // a busy loop, output to /dev/null
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })

	procCache.Lock()
	procCache.at = time.Time{} // as if the Processes tab was just opened
	procCache.Unlock()
	procs, err := CollectProcesses()
	if err != nil {
		t.Fatal(err)
	}
	yes := findProcess(t, procs, cmd.Process.Pid)
	if yes.CPUPercent < 30 || yes.Name != "yes" || !yes.System {
		t.Errorf("busy child: %+v", yes)
	}
	if self := findProcess(t, procs, os.Getpid()); self.System {
		t.Errorf("the test binary isn't part of macOS: %+v", self)
	}
}

func TestIsSystemPath(t *testing.T) {
	for path, want := range map[string]bool{
		"/System/Library/CoreServices/Finder.app/Contents/MacOS/Finder":                                          true,
		"/System/Applications/Utilities/Terminal.app/Contents/MacOS/Terminal":                                    true,
		"/System/Volumes/Preboot/Cryptexes/App/System/Applications/Safari.app/Contents/MacOS/Safari":             true,
		"/System/Volumes/Preboot/Cryptexes/OS/System/Library/Frameworks/WebKit.framework/Versions/A/XPCServices": true,
		"/usr/libexec/trustd":                          true,
		"/usr/sbin/cfprefsd":                           true,
		"/bin/zsh":                                     true,
		"/sbin/launchd":                                true,
		"/Library/Apple/System/Library/x":              true,
		"/usr/local/bin/fish":                          false,
		"/usr/local/go/bin/go":                         false,
		"/opt/homebrew/bin/node":                       false,
		"/Applications/Xcode.app/Contents/MacOS/Xcode": false,
		"/Applications/Visual Studio Code.app/Contents/MacOS/Code":         false,
		"/Users/me/.nvm/versions/node/v24.12.0/bin/node":                   false,
		"/System/Volumes/Data/Users/me/bin/tool":                           false,
		"/System/Volumes/Data/Applications/Slack.app/Contents/MacOS/Slack": false,
		"/private/var/folders/sg/T/go-build1/b001/collector.test":          false,
		"/Library/Application Support/Vendor/agent":                        false,
		"": false,
	} {
		if got := isSystemPath(path); got != want {
			t.Errorf("isSystemPath(%q) = %v, want %v", path, got, want)
		}
	}
}
