package world

import (
	"os/exec"
	"runtime"
	"syscall"
)

// dieWithUs has the kernel kill the command when Holdfast ends without being
// able to do it itself, as after a SIGKILL. The kernel watches the thread that
// started the command, not the whole process, so the caller keeps that thread
// until the command has ended and then calls the function returned here.
// Only the command itself is covered, not what it started in turn.
func dieWithUs(cmd *exec.Cmd) (release func()) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Pdeathsig = syscall.SIGKILL
	runtime.LockOSThread()
	return runtime.UnlockOSThread
}
