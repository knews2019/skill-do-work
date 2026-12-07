//go:build unix

package lifecycletiming

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
)

// The gate signals the wrapper after writing its child's PID. Running the
// wrapper in a separate process also tests the status its caller receives.
func TestTimedCommandInterruptStopsDescendantAndRecordsFailure(t *testing.T) {
	if root := os.Getenv("DO_WORK_TEST_INTERRUPTED_TIMER_ROOT"); root != "" {
		runtime := commandruntime.NewRuntime(io.Discard, Handlers(os.Stderr))
		os.Exit(runtime.Run([]string{"--repo-root", root, CommandRunTimedCommand, "--request", "REQ-845", "--run", "interrupt", "--category", "verification-gate", "--", "sh", "-c",
			"sleep 15 & child=$!; echo $child > child.pid; kill -TERM $PPID; wait"}))
	}
	root := newTimingRepository(t)
	wrapper := exec.Command(os.Args[0], "-test.run=^TestTimedCommandInterruptStopsDescendantAndRecordsFailure$")
	wrapper.Env = append(os.Environ(), "DO_WORK_TEST_INTERRUPTED_TIMER_ROOT="+root)
	err := wrapper.Run()
	rawPID, readErr := os.ReadFile(filepath.Join(root, "child.pid"))
	if readErr != nil {
		t.Fatal(readErr)
	}
	pid, parseErr := strconv.Atoi(strings.TrimSpace(string(rawPID)))
	if parseErr != nil || pid <= 0 {
		t.Fatalf("invalid fixture PID %q", rawPID)
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		_ = syscall.Kill(pid, syscall.SIGKILL)
		t.Errorf("gate descendant %d survived wrapper exit: %v", pid, err)
	}
	if wrapper.ProcessState.ExitCode() != 143 {
		t.Fatalf("wrapper exit = %v, want 143; %v", wrapper.ProcessState, err)
	}
	streamPath, pathErr := streamPathFor(root, "interrupt", "REQ-845")
	if pathErr != nil {
		t.Fatal(pathErr)
	}
	events := readTimingStream(t, streamPath)
	if len(events) != 1 || events[0].Outcome != "failure" || events[0].ExitStatus == nil || *events[0].ExitStatus != 143 {
		t.Fatalf("interrupted run recorded %#v", events)
	}
}
