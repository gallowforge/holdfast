package world

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A killed Holdfast must not leave the command of a check running. The test
// binary plays Holdfast: it starts a long command through Run, the test kills
// it with a signal it cannot catch, and the command has to end as well.
func TestRunEndsWithAKilledParent(t *testing.T) {
	if os.Getenv("HOLDFAST_TEST_PARENT") == "1" {
		o := &OS{Root: t.TempDir()}
		o.Run(context.Background(), []string{"/bin/sh", "-c", "echo $$ > " + os.Getenv("HOLDFAST_TEST_PID") + "; exec sleep 60"}, 100)
		return
	}
	pidFile := t.TempDir() + "/pid"
	cmd := exec.Command(os.Args[0], "-test.run=^TestRunEndsWithAKilledParent$")
	cmd.Env = append(os.Environ(), "HOLDFAST_TEST_PARENT=1", "HOLDFAST_TEST_PID="+pidFile)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := 0
	for end := time.Now().Add(10 * time.Second); pid == 0 && time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		b, _ := os.ReadFile(pidFile)
		if s := string(b); strings.HasSuffix(s, "\n") {
			pid, _ = strconv.Atoi(strings.TrimSpace(s))
		}
	}
	if pid == 0 {
		cmd.Process.Kill()
		cmd.Wait()
		t.Fatal("the command never started")
	}
	defer syscall.Kill(pid, syscall.SIGKILL)
	if !running(pid) {
		t.Fatal("the command ended before its parent was killed")
	}
	cmd.Process.Kill()
	cmd.Wait()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if !running(pid) {
			return
		}
	}
	t.Error("the command was still running 5 s after its parent was killed")
}

// running tells a live process from one that has ended and only waits to be
// collected, which a container without an init process may never do.
func running(pid int) bool {
	f, err := os.Open("/proc/" + strconv.Itoa(pid) + "/status")
	if err != nil {
		return false
	}
	defer f.Close()
	for s := bufio.NewScanner(f); s.Scan(); {
		if state, ok := strings.CutPrefix(s.Text(), "State:"); ok {
			return !strings.HasPrefix(strings.TrimSpace(state), "Z")
		}
	}
	return false
}
