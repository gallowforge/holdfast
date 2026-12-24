//go:build unix

package e2e

import (
	"archive/zip"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/gallowforge/holdfast/internal/bundle"
)

// builtBundle is the bundle under test: the one HOLDFAST_BUNDLE names, or one
// packed here around the binary under test. The packer wants a binary for
// every target, and only the one for this machine is ever started, so the
// same binary stands in for all of them.
func builtBundle(t *testing.T) string {
	t.Helper()
	if named := os.Getenv("HOLDFAST_BUNDLE"); named != "" {
		abs, err := filepath.Abs(named)
		if err != nil {
			t.Fatal(err)
		}
		return abs
	}
	binary, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	dist := t.TempDir()
	for _, target := range bundle.Targets {
		if err := os.WriteFile(filepath.Join(dist, "holdfast-"+target), binary, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	path, err := bundle.Pack("..", dist)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// install unpacks a bundle into a folder, as a client does: every file, with
// the mode the zip records for it.
func install(t *testing.T, path, into string) {
	t.Helper()
	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for _, f := range r.File {
		to := filepath.Join(into, filepath.FromSlash(f.Name))
		if !strings.HasPrefix(to, into+string(filepath.Separator)) {
			t.Fatalf("the bundle holds %q, which would land outside the folder", f.Name)
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			t.Fatal(err)
		}
		from, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		file, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_EXCL, f.Mode().Perm())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.Copy(file, from); err != nil {
			t.Fatal(err)
		}
		from.Close()
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// An MCP client that installs bundles: it unpacks the file, reads the
// manifest, asks the person for the project folder the manifest wants, fills
// that and its own install folder into the command, and starts it. The client
// is this test. No released client is run here.
func TestAClientInstallsTheBundle(t *testing.T) {
	p := newProject(t)
	installed := filepath.Join(t.TempDir(), "Claude Extensions", "holdfast")
	install(t, builtBundle(t), installed)

	data, err := os.ReadFile(filepath.Join(installed, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		ManifestVersion string `json:"manifest_version"`
		Name            string `json:"name"`
		Version         string `json:"version"`
		Description     string `json:"description"`
		Author          struct {
			Name string `json:"name"`
		} `json:"author"`
		Server struct {
			Type       string `json:"type"`
			EntryPoint string `json:"entry_point"`
			Config     struct {
				Command string            `json:"command"`
				Args    []string          `json:"args"`
				Env     map[string]string `json:"env"`
			} `json:"mcp_config"`
		} `json:"server"`
		Tools []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"tools"`
		Compatibility struct {
			Platforms []string `json:"platforms"`
		} `json:"compatibility"`
		UserConfig map[string]struct {
			Type     string `json:"type"`
			Title    string `json:"title"`
			Required bool   `json:"required"`
		} `json:"user_config"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	// The fields the bundle format requires of every manifest.
	if manifest.ManifestVersion == "" || manifest.Name != "holdfast" || manifest.Version == "" ||
		manifest.Description == "" || manifest.Author.Name == "" || manifest.Server.Type != "binary" {
		t.Fatalf("the manifest lacks a field every bundle must have:\n%s", data)
	}
	if got := strings.Join(manifest.Compatibility.Platforms, " "); got != "darwin linux" {
		t.Errorf("the manifest allows the platforms %q, want the two a release is built for", got)
	}
	if _, err := os.Stat(filepath.Join(installed, manifest.Server.EntryPoint)); err != nil {
		t.Fatalf("the manifest's entry point is not in the bundle: %v", err)
	}
	asked := manifest.UserConfig["project"]
	if len(manifest.UserConfig) != 1 || asked.Type != "directory" || !asked.Required || asked.Title == "" {
		t.Fatalf("the manifest asks the person for %+v, want one required folder", manifest.UserConfig)
	}

	fill := strings.NewReplacer("${__dirname}", installed, "${user_config.project}", p.dir)
	var args []string
	for _, arg := range manifest.Server.Config.Args {
		args = append(args, fill.Replace(arg))
	}
	command := fill.Replace(manifest.Server.Config.Command)
	if strings.Contains(command+strings.Join(args, " "), "${") {
		t.Fatalf("the command still has a variable in it: %s %q", command, args)
	}
	cmd := exec.Command(command, args...)
	cmd.Dir = t.TempDir() // a client starts a server in a folder of its own, not in the project
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + p.home, "HOLDFAST_STATE=" + filepath.Join(p.home, "state")}
	a := startAgent(t, cmd)

	rep := a.ask("initialize", map[string]any{
		"protocolVersion": "2025-11-25",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "bundle-client", "version": "1"},
	})
	if rep.Error != nil {
		t.Fatalf("initialize was refused: %s", rep.Error.Message)
	}
	var hello struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	if err := json.Unmarshal(rep.Result, &hello); err != nil {
		t.Fatal(err)
	}
	if hello.ProtocolVersion != "2025-11-25" || hello.ServerInfo.Name != "holdfast" || hello.ServerInfo.Version == "" {
		t.Fatalf("the server introduced itself as %+v", hello)
	}
	a.send(map[string]any{"method": "notifications/initialized"})

	// The manifest tells a client which tools to expect before it starts
	// anything. It has to be the list the server gives.
	rep = a.ask("tools/list", nil)
	var listed struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(rep.Result, &listed); err != nil {
		t.Fatal(err)
	}
	var served, promised []string
	for _, tool := range listed.Tools {
		served = append(served, tool.Name)
	}
	for _, tool := range manifest.Tools {
		promised = append(promised, tool.Name)
		if tool.Description == "" {
			t.Errorf("the manifest lists %s without a description", tool.Name)
		}
	}
	sort.Strings(served)
	sort.Strings(promised)
	if strings.Join(served, " ") != strings.Join(promised, " ") || len(served) != 4 {
		t.Fatalf("the server has the tools %q, and the manifest lists %q", served, promised)
	}

	// The facts land in the project the person chose, wherever the server was started.
	stored := a.call(nil, "remember", map[string]any{
		"claim": "The API listens on port 8080",
		"check": `contains .env "PORT=8080"`,
	})
	if stored.Failed || stored.Fact.Status != "holds" || stored.Fact.By != "bundle-client" {
		t.Fatalf("remember gave %+v\n%s", stored.Fact, stored.Text)
	}
	p.write(".env", "PORT=9090\n")
	again := a.call(nil, "recall", map[string]any{"query": "api port"})
	if len(again.Facts) != 1 || again.Facts[0].Status != "broken" {
		t.Fatalf("recall gave %+v, want the port fact, broken\n%s", again.Facts, again.Text)
	}
	a.bye()
	has(t, p.run(1, "check"), "1 broken", stored.Fact.ID)
	if left, err := os.ReadDir(cmd.Dir); err != nil || len(left) != 0 {
		t.Errorf("the server wrote into the folder it was started in: %v %v", left, err)
	}
}
