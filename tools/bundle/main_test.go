package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repo is the repository this command is part of.
const repo = "../.."

// A registry that answers every question the same way, and counts them.
func registry(t *testing.T, status int, body string) (url string, asked *int) {
	t.Helper()
	asked = new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*asked++
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, asked
}

// distWith makes a dist folder that holds a server.json, as after a build.
func distWith(t *testing.T) string {
	t.Helper()
	dist := t.TempDir()
	data, err := os.ReadFile(filepath.Join(repo, "server.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "server.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	return dist
}

func TestAFileTheRegistryAcceptsPasses(t *testing.T) {
	url, asked := registry(t, 200, `{"valid":true,"issues":[]}`)
	var out bytes.Buffer
	if err := ask(&out, url, repo, distWith(t), false); err != nil {
		t.Fatalf("%v\n%s", err, &out)
	}
	if *asked != 2 || strings.Count(out.String(), "would accept it") != 2 {
		t.Errorf("the registry was asked %d times, want once for each of the two files:\n%s", *asked, &out)
	}
	// Before a build there is one file, and one question.
	out.Reset()
	if err := ask(&out, url, repo, t.TempDir(), false); err != nil || *asked != 3 {
		t.Errorf("with no build: %v, asked %d times\n%s", err, *asked, &out)
	}
}

func TestAFileTheRegistryRefusesFailsWithItsReasons(t *testing.T) {
	url, _ := registry(t, 422, `{"detail":"validation failed","errors":[{"message":"expected length <= 100","location":"body.description"}]}`)
	var out bytes.Buffer
	err := ask(&out, url, repo, t.TempDir(), false)
	if err == nil || !strings.Contains(out.String(), "description: expected length <= 100") {
		t.Fatalf("ask gave %v and printed:\n%s", err, &out)
	}
}

// A registry that is down says nothing about the file. The run goes on, and
// says in plain words, and as a warning where GitHub shows one, that nothing
// was validated.
func TestARegistryThatIsDownFailsNothingAndSaysSo(t *testing.T) {
	url, asked := registry(t, 503, "down")
	for _, actions := range []bool{false, true} {
		var out bytes.Buffer
		if err := ask(&out, url, repo, distWith(t), actions); err != nil {
			t.Fatalf("a registry that is down failed the run: %v", err)
		}
		if !strings.Contains(out.String(), "was not validated") || strings.Contains(out.String(), "would accept") {
			t.Errorf("the run does not say that nothing was validated:\n%s", &out)
		}
		if strings.HasPrefix(out.String(), "::warning::") != actions {
			t.Errorf("in GitHub Actions: %v, and the run printed:\n%s", actions, &out)
		}
	}
	if *asked != 2 {
		t.Errorf("a registry that was down was asked %d times in two runs, want once a run", *asked)
	}
}

func TestBuildNeedsTheBinaries(t *testing.T) {
	var out bytes.Buffer
	err := build(&out, repo, t.TempDir(), false)
	if err == nil || !strings.Contains(err.Error(), "is not built: run make release") {
		t.Fatalf("build gave %v with no binaries there", err)
	}
	if err := build(&out, repo, t.TempDir(), true); err == nil {
		t.Error("a checksum was written with no bundle there")
	}
}

func TestBuildWritesTheBundleAndTheFileToPublish(t *testing.T) {
	dist := t.TempDir()
	for _, target := range []string{"linux-amd64", "linux-arm64", "darwin-arm64", "darwin-amd64"} {
		if err := os.WriteFile(filepath.Join(dist, "holdfast-"+target), []byte("binary\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	if err := build(&out, repo, dist, false); err != nil {
		t.Fatal(err)
	}
	first := out.String()
	if !strings.Contains(first, "holdfast.mcpb") || !strings.Contains(first, "sha256 ") || !strings.Contains(first, "io.github.gallowforge/holdfast") {
		t.Errorf("build printed:\n%s", first)
	}
	// Stamping the bundle that is there gives the same checksum again.
	out.Reset()
	if err := build(&out, repo, dist, true); err != nil || out.String() != first {
		t.Errorf("stamping again gave %v and printed:\n%s\nwant:\n%s", err, &out, first)
	}
	var tagged bytes.Buffer
	if err := checkTag(&tagged, repo, "v0.0.0"); err == nil {
		t.Error("the tag v0.0.0 was taken for this version")
	}
}
