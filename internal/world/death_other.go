//go:build !linux

package world

import "os/exec"

// dieWithUs does nothing here: only Linux offers a signal at the parent's death.
func dieWithUs(*exec.Cmd) (release func()) { return func() {} }
