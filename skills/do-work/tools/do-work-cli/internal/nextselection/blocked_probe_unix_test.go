//go:build unix

package nextselection

import (
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// A probe can end before the runner asks for its process group. macOS then
// answers ESRCH, and a finished probe was reported as "could not be started"
// (status 125) on a busy machine.
func TestProbeThatAlreadyEndedStillOwnsItsProcessGroup(t *testing.T) {
	command := exec.Command("sh", "-c", "exit 3")
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = command.Wait() }()
	processID := command.Process.Pid
	for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if _, err := syscall.Getpgid(processID); err != nil {
			break
		}
	}
	processGroup, err := isolatedProbeGroup(processID)
	if err != nil || processGroup != processID {
		t.Fatalf("group=%d err=%v, want the probe's own group %d", processGroup, err, processID)
	}
}
