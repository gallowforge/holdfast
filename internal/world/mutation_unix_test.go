//go:build unix

package world

import (
	"errors"
	"syscall"
	"testing"
)

// Each test in this file holds a line that a mutation run showed could be
// changed without any test noticing. docs/mutation-testing.md has the run.

// "Leads outside the folders the policy allows" is said of a path that does.
// A path that cannot be followed for another reason, such as one that goes
// through a file as if it were a folder, keeps the reason the system gave.
func TestAPathThroughAFileIsNotCalledALinkOutOfTheFolder(t *testing.T) {
	o, _ := machine(t)
	roots := []string{"."}
	_, err := o.Stat(roots, "a.txt/inside")
	if err == nil || blocked(err) != nil || !errors.Is(err, syscall.ENOTDIR) {
		t.Errorf("Stat through a file = %v, want the system's own \"not a directory\"", err)
	}
	if got, err := readAll(t, o, roots, "a.txt/inside"); err == nil || blocked(err) != nil || !errors.Is(err, syscall.ENOTDIR) {
		t.Errorf("Open through a file = %q, %v, want the system's own \"not a directory\"", got, err)
	}
}
