//go:build unix

package bundle

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The launcher is the one file in the bundle that is not built from Go. It
// is run here as a client would run it, on a machine that answers uname the
// way each supported system does.
func TestTheLauncherStartsTheBinaryForTheMachine(t *testing.T) {
	launcher, err := os.ReadFile(filepath.Join(repo, "mcpb", "server", "holdfast"))
	if err != nil {
		t.Fatal(err)
	}
	// The folder has a space in it, as a folder a client unpacks into may.
	server := filepath.Join(t.TempDir(), "an install", "server")
	tools := filepath.Join(t.TempDir(), "bin")
	script := func(path, text string) {
		t.Helper()
		write(t, path, text)
		if err := os.Chmod(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script(filepath.Join(server, "holdfast"), string(launcher))
	for _, target := range Targets {
		script(filepath.Join(server, "holdfast-"+target), "#!/bin/sh\necho \"$(basename \"$0\")\"\nfor a in \"$@\"; do echo \"[$a]\"; done\n")
	}
	script(filepath.Join(tools, "uname"), "#!/bin/sh\ncase \"$1\" in -s) echo \"$FAKE_SYSTEM\" ;; -m) echo \"$FAKE_CPU\" ;; esac\n")

	run := func(system, cpu string) (string, error) {
		cmd := exec.Command(filepath.Join(server, "holdfast"), "mcp", "--dir", "/tmp/a project")
		cmd.Dir = t.TempDir() // a client starts a server wherever it likes
		cmd.Env = []string{"PATH=" + tools + ":/usr/bin:/bin", "FAKE_SYSTEM=" + system, "FAKE_CPU=" + cpu}
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	for _, c := range []struct{ system, cpu, want string }{
		{"Linux", "x86_64", "holdfast-linux-amd64"},
		{"Linux", "aarch64", "holdfast-linux-arm64"},
		{"Linux", "arm64", "holdfast-linux-arm64"},
		{"Darwin", "arm64", "holdfast-darwin-arm64"},
		{"Darwin", "x86_64", "holdfast-darwin-amd64"},
	} {
		out, err := run(c.system, c.cpu)
		if err != nil {
			t.Errorf("on %s %s the launcher failed: %v\n%s", c.system, c.cpu, err, out)
			continue
		}
		// The binary gets every argument as it was given, spaces and all.
		if want := c.want + "\n[mcp]\n[--dir]\n[/tmp/a project]\n"; out != want {
			t.Errorf("on %s %s the launcher ran:\n%s\nwant:\n%s", c.system, c.cpu, out, want)
		}
	}

	for _, c := range []struct{ system, cpu, want string }{
		{"FreeBSD", "x86_64", "no binary for FreeBSD"},
		{"Linux", "riscv64", "no binary for riscv64"},
	} {
		out, err := run(c.system, c.cpu)
		if err == nil || !strings.Contains(out, c.want) {
			t.Errorf("on %s %s the launcher gave %v:\n%s\nwant it to stop and say %q", c.system, c.cpu, err, out, c.want)
		}
	}
}
