//go:build unix

package nextselection

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

// runOwnedProbe reports the facts it observes first-hand: Launched becomes true
// only once command.Start succeeds, and TimedOut only in the timer branch. Every
// path before the launch keeps Launched false, so no caller has to rebuild either
// fact from the exit status.
func runOwnedProbe(repositoryRoot string, probeBytes []byte, timeout time.Duration, diagnosticWriter io.Writer) (BlockedProbeEvidence, error) {
	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signalChannel)
	diagnosticReader, diagnosticPipe, pipeError := os.Pipe()
	if pipeError != nil {
		return BlockedProbeEvidence{ExitStatus: BlockedProbeLaunchStatus}, pipeError
	}
	diagnosticDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(diagnosticWriter, diagnosticReader)
		_ = diagnosticReader.Close()
		close(diagnosticDone)
	}()
	finishDiagnostics := func() {
		_ = diagnosticPipe.Close()
		<-diagnosticDone
	}
	command := exec.Command("sh", "-c", string(probeBytes))
	command.Dir = repositoryRoot
	command.Stdout = diagnosticPipe
	command.Stderr = diagnosticPipe
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		finishDiagnostics()
		return BlockedProbeEvidence{ExitStatus: BlockedProbeLaunchStatus}, err
	}
	_ = diagnosticPipe.Close()
	processGroup, err := isolatedProbeGroup(command.Process.Pid)
	if err != nil {
		_ = command.Process.Kill()
		_ = command.Wait()
		_ = diagnosticReader.Close()
		<-diagnosticDone
		// The child did start, so Launched stays true; the returned error is what
		// tells a caller this execution was cut short before it decided anything.
		return BlockedProbeEvidence{ExitStatus: BlockedProbeLaunchStatus, Launched: true}, err
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case waitError := <-done:
		status := probeExitStatus(waitError)
		cleanupReapedProcessGroup(processGroup)
		<-diagnosticDone
		return BlockedProbeEvidence{ExitStatus: status, Launched: true}, nil
	case <-timer.C:
		terminateOwnedProcessGroup(processGroup, syscall.SIGTERM, done)
		<-diagnosticDone
		return BlockedProbeEvidence{ExitStatus: BlockedProbeTimeoutStatus, Launched: true, TimedOut: true}, nil
	case received := <-signalChannel:
		forwarded, ok := received.(syscall.Signal)
		if !ok {
			forwarded = syscall.SIGTERM
		}
		terminateOwnedProcessGroup(processGroup, forwarded, done)
		<-diagnosticDone
		status := 128 + int(forwarded)
		return BlockedProbeEvidence{ExitStatus: status, Launched: true}, BlockedProbeInterruption{ExitStatus: status}
	}
}

// isolatedProbeGroup proves that the probe leads its own process group, so a
// later group signal cannot reach the caller. Start with Setpgid only succeeds
// after the child has moved into its own group, so a probe that has already
// ended (ESRCH on macOS, before anyone reaped it) still owned its group.
func isolatedProbeGroup(processID int) (int, error) {
	processGroup, err := syscall.Getpgid(processID)
	if errors.Is(err, syscall.ESRCH) {
		return processID, nil
	}
	if err != nil {
		return 0, err
	}
	if processGroup != processID {
		return 0, errors.New("probe process group was not isolated")
	}
	return processGroup, nil
}

func cleanupReapedProcessGroup(processGroup int) {
	if syscall.Kill(-processGroup, 0) != nil {
		return
	}
	_ = syscall.Kill(-processGroup, syscall.SIGTERM)
	time.Sleep(100 * time.Millisecond)
	if syscall.Kill(-processGroup, 0) == nil {
		_ = syscall.Kill(-processGroup, syscall.SIGKILL)
	}
}

func terminateOwnedProcessGroup(processGroup int, initialSignal syscall.Signal, done <-chan error) {
	_ = syscall.Kill(-processGroup, initialSignal)
	grace := time.NewTimer(500 * time.Millisecond)
	defer grace.Stop()
	leaderReaped := false
	select {
	case <-done:
		leaderReaped = true
	case <-grace.C:
	}
	if leaderReaped {
		select {
		case <-grace.C:
		default:
			time.Sleep(500 * time.Millisecond)
		}
	}
	if syscall.Kill(-processGroup, 0) == nil {
		_ = syscall.Kill(-processGroup, syscall.SIGKILL)
	}
	if !leaderReaped {
		<-done
	}
}

func probeExitStatus(err error) int {
	if err == nil {
		return 0
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		if status, ok := exitError.Sys().(syscall.WaitStatus); ok {
			if status.Signaled() {
				return 128 + int(status.Signal())
			}
			return status.ExitStatus()
		}
	}
	return BlockedProbeLaunchStatus
}
