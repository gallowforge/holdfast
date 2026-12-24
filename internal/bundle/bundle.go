// Package bundle builds what a release hands to the MCP Registry: the MCP
// bundle, a zip an MCP client installs the server from, and the server.json
// that names the bundle and its checksum.
//
// The registry keeps no files. It keeps server.json, which points at a file in
// a GitHub release and gives that file's SHA-256, and a client checks the
// download against it. So the bundle is built first, and its checksum is
// written into a copy of server.json afterwards. The server.json in the
// repository has every field but that one.
//
// Nothing here is part of the holdfast binary. The package is used by
// tools/bundle and by the end-to-end tests.
package bundle

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// File is the name of the bundle, in dist and in a release.
	File = "holdfast.mcpb"
	// ServerName is the server's name in the MCP Registry. The registry gives
	// the io.github.gallowforge namespace to that GitHub account, and to
	// workflows that run in its repositories.
	ServerName = "io.github.gallowforge/holdfast"
	// Launcher is the file in the bundle a client starts. It is a shell
	// script that starts the binary built for the machine it is on.
	Launcher = "server/holdfast"

	releases = "https://github.com/gallowforge/holdfast/releases/download/"
)

// Targets are the systems a release has a binary for, as they appear in the
// names of the binaries: dist/holdfast-linux-amd64 and so on.
var Targets = []string{"linux-amd64", "linux-arm64", "darwin-arm64", "darwin-amd64"}

// Server is the server.json the registry takes, with the fields this project
// uses. A field that is not listed here is refused when the file is read, so
// one cannot be added to server.json and then quietly dropped from the copy
// that is published.
type Server struct {
	Schema      string `json:"$schema"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Repository  struct {
		URL    string `json:"url"`
		Source string `json:"source"`
	} `json:"repository"`
	WebsiteURL string    `json:"websiteUrl"`
	Version    string    `json:"version"`
	Packages   []Package `json:"packages"`
}

// Package is one way to install the server. Holdfast has one: the bundle.
type Package struct {
	RegistryType string `json:"registryType"`
	Identifier   string `json:"identifier"`
	Version      string `json:"version"`
	FileSHA256   string `json:"fileSha256,omitempty"`
	Transport    struct {
		Type string `json:"type"`
	} `json:"transport"`
}

// Manifest is the part of the bundle's manifest.json that is checked here.
type Manifest struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Server  struct {
		Type       string `json:"type"`
		EntryPoint string `json:"entry_point"`
		Config     struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcp_config"`
	} `json:"server"`
	Tools []struct {
		Name string `json:"name"`
	} `json:"tools"`
}

// URL is where a release serves the bundle for a version such as 0.2.2.
func URL(version string) string {
	return releases + "v" + version + "/" + File
}

// ReadServer reads the server.json in the repository at root.
func ReadServer(root string) (Server, error) {
	var s Server
	data, err := os.ReadFile(filepath.Join(root, "server.json"))
	if err != nil {
		return s, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return s, fmt.Errorf("server.json: %w", err)
	}
	return s, nil
}

// Version is the version the repository at root is about to release. Three
// files name it, and they have to agree: the newest heading of CHANGELOG.md,
// server.json, and the bundle's manifest. server.json also has to point at the
// bundle of that version and no other.
func Version(root string) (string, error) {
	log, err := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if err != nil {
		return "", err
	}
	version := ""
	for _, line := range strings.Split(string(log), "\n") {
		if rest, ok := strings.CutPrefix(line, "## "); ok {
			version = strings.TrimSpace(rest)
			break
		}
	}
	if version == "" {
		return "", errors.New("CHANGELOG.md has no version heading")
	}

	s, err := ReadServer(root)
	if err != nil {
		return "", err
	}
	if s.Name != ServerName {
		return "", fmt.Errorf("server.json is named %q, want %q", s.Name, ServerName)
	}
	if s.Version != version {
		return "", fmt.Errorf("CHANGELOG.md begins with %s, but server.json says %s", version, s.Version)
	}
	if len(s.Packages) != 1 {
		return "", fmt.Errorf("server.json has %d packages, want the bundle and nothing else", len(s.Packages))
	}
	p := s.Packages[0]
	switch {
	case p.RegistryType != "mcpb":
		return "", fmt.Errorf("the package in server.json is of type %q, want mcpb", p.RegistryType)
	case p.Version != version:
		return "", fmt.Errorf("CHANGELOG.md begins with %s, but the package in server.json says %s", version, p.Version)
	case p.Identifier != URL(version):
		return "", fmt.Errorf("the package in server.json points at %s, want %s", p.Identifier, URL(version))
	case p.FileSHA256 != "":
		return "", errors.New("server.json gives a checksum; it is written into dist/server.json when the bundle is built, and never into the repository's file")
	}

	data, err := os.ReadFile(filepath.Join(root, "mcpb", "manifest.json"))
	if err != nil {
		return "", err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return "", fmt.Errorf("mcpb/manifest.json: %w", err)
	}
	if m.Version != version {
		return "", fmt.Errorf("CHANGELOG.md begins with %s, but mcpb/manifest.json says %s", version, m.Version)
	}
	return version, nil
}

// CheckTag refuses a release tag that is not the version the repository
// names. A tag pushed on the wrong commit then publishes nothing.
func CheckTag(root, tag string) error {
	version, err := Version(root)
	if err != nil {
		return err
	}
	if tag != "v"+version {
		return fmt.Errorf("the tag is %s, but CHANGELOG.md, server.json and the bundle's manifest name %s", tag, version)
	}
	return nil
}

// stamp is the time every file in the bundle carries. A zip records one for
// each file, and with the build's own time the same files would give a
// different bundle, and a different checksum, on every run.
var stamp = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

// Pack writes dist/holdfast.mcpb from the repository at root and the release
// binaries in dist, and returns its path. The same files give the same bytes.
func Pack(root, dist string) (string, error) {
	if _, err := Version(root); err != nil {
		return "", err
	}
	type entry struct {
		name string
		from string
		mode os.FileMode
	}
	entries := []entry{
		{"manifest.json", filepath.Join(root, "mcpb", "manifest.json"), 0o644},
		{"LICENSE", filepath.Join(root, "LICENSE"), 0o644},
		{Launcher, filepath.Join(root, "mcpb", "server", "holdfast"), 0o755},
	}
	for _, t := range Targets {
		entries = append(entries, entry{"server/holdfast-" + t, filepath.Join(dist, "holdfast-"+t), 0o755})
	}

	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, e := range entries {
		data, err := os.ReadFile(e.from)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) && strings.HasPrefix(e.name, "server/holdfast-") {
				return "", fmt.Errorf("%s is not built: run make release", e.from)
			}
			return "", err
		}
		if len(data) == 0 {
			return "", fmt.Errorf("%s is empty", e.from)
		}
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate, Modified: stamp}
		h.SetMode(e.mode) // kept in the zip the way Unix tools keep it, so a client that unpacks the bundle can start the server
		f, err := w.CreateHeader(h)
		if err != nil {
			return "", err
		}
		if _, err := f.Write(data); err != nil {
			return "", err
		}
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	path := filepath.Join(dist, File)
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// Inspect opens a bundle and checks that it is the bundle of the given
// version: its manifest says so, the file the manifest starts is there with a
// binary for every target, and each of them may be run.
func Inspect(path, version string) (Manifest, error) {
	var m Manifest
	r, err := zip.OpenReader(path)
	if err != nil {
		return m, fmt.Errorf("%s: %w", path, err)
	}
	defer r.Close()

	modes := map[string]os.FileMode{}
	for _, f := range r.File {
		modes[f.Name] = f.Mode()
		if f.Name != "manifest.json" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return m, err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return m, err
		}
		if err := json.Unmarshal(data, &m); err != nil {
			return m, fmt.Errorf("the manifest in %s: %w", path, err)
		}
	}
	if _, ok := modes["manifest.json"]; !ok {
		return m, fmt.Errorf("%s has no manifest.json", path)
	}
	if m.Name != "holdfast" || m.Version != version {
		return m, fmt.Errorf("%s is the bundle of %s %s, want holdfast %s", path, m.Name, m.Version, version)
	}
	if m.Server.Type != "binary" || m.Server.EntryPoint != Launcher {
		return m, fmt.Errorf("the manifest in %s starts a %s server at %q, want a binary one at %q", path, m.Server.Type, m.Server.EntryPoint, Launcher)
	}
	need := []string{Launcher}
	for _, t := range Targets {
		need = append(need, "server/holdfast-"+t)
	}
	for _, name := range need {
		mode, ok := modes[name]
		if !ok {
			return m, fmt.Errorf("%s has no %s", path, name)
		}
		if mode&0o111 == 0 {
			return m, fmt.Errorf("%s in %s may not be run: its mode is %o", name, path, mode.Perm())
		}
	}
	return m, nil
}

// Stamp writes dist/server.json: the repository's server.json with the
// SHA-256 of the bundle in dist. It returns that checksum. This is the file
// that is published to the registry.
func Stamp(root, dist string) (string, error) {
	version, err := Version(root)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dist, File)
	if _, err := Inspect(path, version); err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)

	s, err := ReadServer(root)
	if err != nil {
		return "", err
	}
	s.Packages[0].FileSHA256 = hex.EncodeToString(sum[:])
	out, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dist, "server.json"), append(out, '\n'), 0o644); err != nil {
		return "", err
	}
	return s.Packages[0].FileSHA256, nil
}
