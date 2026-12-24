package bundle

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// repo is the repository these tests are part of.
const repo = "../.."

// copyRepo makes a folder with the files a bundle is built from, taken from
// the repository, and a dist folder with a stand-in for every binary.
func copyRepo(t *testing.T) (root, dist string) {
	t.Helper()
	root = t.TempDir()
	for _, name := range []string{"CHANGELOG.md", "server.json", "LICENSE", "mcpb/manifest.json", "mcpb/server/holdfast"} {
		data, err := os.ReadFile(filepath.Join(repo, name))
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(root, name), string(data))
	}
	dist = filepath.Join(root, "dist")
	for _, target := range Targets {
		write(t, filepath.Join(dist, "holdfast-"+target), "a binary for "+target+"\n")
	}
	return root, dist
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// edit replaces one piece of text in a file, which has to be there.
func edit(t *testing.T, path, old, new string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("%s does not contain %q", path, old)
	}
	write(t, path, strings.Replace(string(data), old, new, 1))
}

// The files in the repository agree with each other, and server.json keeps
// the limits the registry sets. A release starts from these files, so a
// version bumped in one of them and forgotten in another fails here, on the
// push, and not when the tag is already out.
func TestTheRepositoryNamesOneVersion(t *testing.T) {
	version, err := Version(repo)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(version) {
		t.Errorf("the version is %q, want three numbers", version)
	}
	s, err := ReadServer(repo)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(s.Description); n == 0 || n > 100 {
		t.Errorf("the description is %d characters; the registry takes 1 to 100", n)
	}
	if !strings.HasSuffix(s.Schema, "/server.schema.json") || !strings.HasPrefix(s.Schema, "https://static.modelcontextprotocol.io/schemas/") {
		t.Errorf("server.json names the schema %q", s.Schema)
	}
	if s.Repository.URL != "https://github.com/gallowforge/holdfast" || s.Repository.Source != "github" {
		t.Errorf("server.json names the repository %+v", s.Repository)
	}
	if s.Packages[0].Transport.Type != "stdio" {
		t.Errorf("the package speaks %q, want stdio", s.Packages[0].Transport.Type)
	}
	// The registry takes a bundle only from a release, and only when the
	// address has "mcp" in it.
	if !regexp.MustCompile(`^https://github\.com/gallowforge/holdfast/releases/download/v[^/]+/[^/]*mcp[^/]*$`).MatchString(URL(version)) {
		t.Errorf("the registry would not take a bundle from %s", URL(version))
	}
}

func TestAVersionNamedTwoWaysIsRefused(t *testing.T) {
	for _, c := range []struct {
		name, file, old, new, want string
	}{
		{"server.json", "server.json", `"version": "`, `"version": "9.`, "but server.json says 9."},
		{"the package in server.json", "server.json", "holdfast.mcpb\",\n      \"version\": \"", "holdfast.mcpb\",\n      \"version\": \"9.", "the package in server.json says 9."},
		{"the manifest", "mcpb/manifest.json", `"version": "`, `"version": "9.`, "mcpb/manifest.json says"},
		{"the changelog", "CHANGELOG.md", "## ", "## 9.9.9\n\n## ", "CHANGELOG.md begins with 9.9.9"},
		{"the name", "server.json", ServerName, "io.github.example/holdfast", "is named"},
		{"the address of the bundle", "server.json", "/releases/download/v", "/releases/download/v9", "points at"},
		{"another kind of package", "server.json", `"registryType": "mcpb"`, `"registryType": "npm"`, "want mcpb"},
		{"a checksum in the repository", "server.json", `"transport"`, `"fileSha256": "` + strings.Repeat("0", 64) + `", "transport"`, "gives a checksum"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, dist := copyRepo(t)
			edit(t, filepath.Join(root, c.file), c.old, c.new)
			_, err := Version(root)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("Version gave %v, want an error that says %q", err, c.want)
			}
			if _, err := Pack(root, dist); err == nil {
				t.Error("a bundle was built all the same")
			}
			if _, err := os.Stat(filepath.Join(dist, File)); err == nil {
				t.Error("a bundle was written all the same")
			}
		})
	}
}

func TestTheTagHasToBeTheVersion(t *testing.T) {
	version, err := Version(repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckTag(repo, "v"+version); err != nil {
		t.Errorf("the tag of this version was refused: %v", err)
	}
	for _, tag := range []string{version, "v" + version + "-rc1", "v9.9.9", ""} {
		if err := CheckTag(repo, tag); err == nil {
			t.Errorf("the tag %q was taken for version %s", tag, version)
		}
	}
}

// What is in the bundle, and that a client can start it: a zip keeps the
// right to run a file in the same place Unix tools keep it.
func TestTheBundleHoldsTheLauncherAndEveryBinary(t *testing.T) {
	root, dist := copyRepo(t)
	path, err := Pack(root, dist)
	if err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	want := map[string]os.FileMode{
		"manifest.json":                0o644,
		"LICENSE":                      0o644,
		"server/holdfast":              0o755,
		"server/holdfast-linux-amd64":  0o755,
		"server/holdfast-linux-arm64":  0o755,
		"server/holdfast-darwin-arm64": 0o755,
		"server/holdfast-darwin-amd64": 0o755,
	}
	for _, f := range r.File {
		mode, ok := want[f.Name]
		if !ok {
			t.Errorf("the bundle holds %s, which nothing asked for", f.Name)
			continue
		}
		delete(want, f.Name)
		if f.Mode().Perm() != mode {
			t.Errorf("%s has mode %o, want %o", f.Name, f.Mode().Perm(), mode)
		}
		if f.CreatorVersion>>8 != 3 {
			t.Errorf("%s is not marked as written on Unix, so its mode would be ignored", f.Name)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		from := filepath.Join(root, "mcpb", f.Name)
		switch {
		case f.Name == "LICENSE":
			from = filepath.Join(root, "LICENSE")
		case strings.HasPrefix(f.Name, "server/holdfast-"):
			from = filepath.Join(dist, strings.TrimPrefix(f.Name, "server/"))
		}
		source, err := os.ReadFile(from)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, source) {
			t.Errorf("%s in the bundle is not %s", f.Name, from)
		}
	}
	for name := range want {
		t.Errorf("the bundle has no %s", name)
	}
}

// The checksum of the bundle is published, so the same files must give the
// same bundle whenever and wherever it is built.
func TestTheSameFilesGiveTheSameBundle(t *testing.T) {
	root, dist := copyRepo(t)
	path, err := Pack(root, dist)
	if err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// Another folder, and files written at another moment.
	root2, dist2 := copyRepo(t)
	path2, err := Pack(root2, dist2)
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(path2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("two builds from the same files differ")
	}
	write(t, filepath.Join(dist2, "holdfast-linux-arm64"), "another binary\n")
	if _, err := Pack(root2, dist2); err != nil {
		t.Fatal(err)
	}
	third, err := os.ReadFile(path2)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first, third) {
		t.Fatal("a changed binary gave the same bundle")
	}
}

func TestABinaryThatIsNotBuiltIsNamed(t *testing.T) {
	root, dist := copyRepo(t)
	if err := os.Remove(filepath.Join(dist, "holdfast-darwin-amd64")); err != nil {
		t.Fatal(err)
	}
	_, err := Pack(root, dist)
	if err == nil || !strings.Contains(err.Error(), "holdfast-darwin-amd64 is not built") {
		t.Fatalf("Pack gave %v, want it to name the binary that is missing", err)
	}
	write(t, filepath.Join(dist, "holdfast-darwin-amd64"), "")
	if _, err := Pack(root, dist); err == nil || !strings.Contains(err.Error(), "is empty") {
		t.Fatalf("Pack gave %v for an empty binary", err)
	}
}

// dist/server.json is the repository's file and one thing more: the checksum
// of the bundle beside it.
func TestThePublishedFileCarriesTheChecksumOfTheBundle(t *testing.T) {
	root, dist := copyRepo(t)
	path, err := Pack(root, dist)
	if err != nil {
		t.Fatal(err)
	}
	sum, err := Stamp(root, dist)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	real := sha256.Sum256(data)
	if sum != hex.EncodeToString(real[:]) {
		t.Fatalf("Stamp gave %s, and the bundle is %s", sum, hex.EncodeToString(real[:]))
	}

	var source, published map[string]any
	for file, into := range map[string]*map[string]any{
		filepath.Join(root, "server.json"): &source,
		filepath.Join(dist, "server.json"): &published,
	} {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(text, into); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}
	pkg := published["packages"].([]any)[0].(map[string]any)
	if pkg["fileSha256"] != sum {
		t.Errorf("the published file gives the checksum %v, want %s", pkg["fileSha256"], sum)
	}
	delete(pkg, "fileSha256")
	a, _ := json.Marshal(source)
	b, _ := json.Marshal(published)
	if !bytes.Equal(a, b) {
		t.Errorf("the published file differs from the repository's in more than the checksum:\n%s\n%s", a, b)
	}
}

// A field the code does not know would be left out of the published file
// without a word. It is refused when the file is read.
func TestAFieldThatWouldBeDroppedIsRefused(t *testing.T) {
	root, dist := copyRepo(t)
	edit(t, filepath.Join(root, "server.json"), `"title"`, `"icons": [], "title"`)
	if _, err := Pack(root, dist); err == nil || !strings.Contains(err.Error(), "icons") {
		t.Fatalf("Pack gave %v, want it to refuse the field it does not know", err)
	}
}

// Before a checksum is published, the file it belongs to is opened: it has to
// be this version's bundle, whole, with files that may be run.
func TestOnlyAWholeBundleOfThisVersionIsStamped(t *testing.T) {
	root, dist := copyRepo(t)
	version, err := Version(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Stamp(root, dist); err == nil {
		t.Error("a checksum was written with no bundle there")
	}

	manifest, err := os.ReadFile(filepath.Join(root, "mcpb", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	type file struct {
		name string
		text string
		mode os.FileMode
	}
	whole := []file{{"manifest.json", string(manifest), 0o644}, {Launcher, "#!/bin/sh\n", 0o755}}
	for _, target := range Targets {
		whole = append(whole, file{"server/holdfast-" + target, "binary\n", 0o755})
	}
	build := func(change func([]file) []file) {
		var buf bytes.Buffer
		w := zip.NewWriter(&buf)
		for _, f := range change(append([]file(nil), whole...)) {
			h := &zip.FileHeader{Name: f.name}
			h.SetMode(f.mode)
			fw, err := w.CreateHeader(h)
			if err != nil {
				t.Fatal(err)
			}
			io.WriteString(fw, f.text)
		}
		w.Close()
		if err := os.WriteFile(filepath.Join(dist, File), buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	build(func(f []file) []file { return f })
	if _, err := Stamp(root, dist); err != nil {
		t.Fatalf("a whole bundle was refused: %v", err)
	}
	for _, c := range []struct {
		name   string
		change func([]file) []file
		want   string
	}{
		{"no manifest", func(f []file) []file { return f[1:] }, "no manifest.json"},
		{"another version", func(f []file) []file {
			f[0].text = strings.Replace(f[0].text, `"version": "`+version, `"version": "0.0.1`, 1)
			return f
		}, "want holdfast " + version},
		{"a binary left out", func(f []file) []file { return f[:len(f)-1] }, "has no server/holdfast-"},
		{"a launcher that may not be run", func(f []file) []file { f[1].mode = 0o644; return f }, "may not be run"},
		{"a binary that may not be run", func(f []file) []file { f[2].mode = 0o644; return f }, "may not be run"},
		{"another entry point", func(f []file) []file {
			f[0].text = strings.Replace(f[0].text, `"entry_point": "server/holdfast"`, `"entry_point": "server/other"`, 1)
			return f
		}, "want a binary one"},
	} {
		t.Run(c.name, func(t *testing.T) {
			build(c.change)
			os.Remove(filepath.Join(dist, "server.json"))
			_, err := Stamp(root, dist)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("Stamp gave %v, want an error that says %q", err, c.want)
			}
			if _, err := os.Stat(filepath.Join(dist, "server.json")); err == nil {
				t.Error("a file to publish was written all the same")
			}
		})
	}
	if err := os.WriteFile(filepath.Join(dist, File), []byte("not a zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Stamp(root, dist); err == nil {
		t.Error("a file that is not a zip was stamped")
	}
}

// The registry's verdict has three shapes, and a fourth case in which there
// is none. Only a verdict may fail a build.
func TestTheRegistrysVerdict(t *testing.T) {
	for _, c := range []struct {
		name   string
		status int
		body   string
		want   []string
		none   bool
	}{
		{"valid", 200, `{"valid":true,"issues":[]}`, nil, false},
		{"valid, with advice", 200, `{"valid":true,"issues":[{"type":"linter","path":"title","message":"could be shorter","severity":"warning","reference":""}]}`, nil, false},
		{"a rule is broken", 200, `{"valid":false,"issues":[{"type":"semantic","path":"packages[0].identifier","message":"must contain 'mcp'","severity":"error","reference":""}]}`,
			[]string{"packages[0].identifier: must contain 'mcp'"}, false},
		{"invalid without a reason", 200, `{"valid":false,"issues":null}`, []string{"the registry calls the file invalid and gives no reason"}, false},
		{"the schema is broken", 422, `{"title":"Unprocessable Entity","status":422,"detail":"validation failed","errors":[{"message":"expected length <= 100","location":"body.description","value":"x"}]}`,
			[]string{"description: expected length <= 100"}, false},
		{"refused without a list", 400, `{"title":"Bad Request","status":400,"detail":"unexpected end of JSON"}`, []string{"the registry answered 400: unexpected end of JSON"}, false},
		{"down", 503, `upstream connect error`, nil, true},
		{"limited", 429, `{"detail":"slow down"}`, nil, true},
		{"a page, not a verdict", 200, `<html>maintenance</html>`, nil, true},
		{"a verdict with no verdict in it", 200, `{}`, nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			var sent []byte
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/v0/validate" {
					t.Errorf("asked with %s %s", r.Method, r.URL.Path)
				}
				sent, _ = io.ReadAll(r.Body)
				w.WriteHeader(c.status)
				io.WriteString(w, c.body)
			}))
			defer srv.Close()

			got, err := Validate(context.Background(), srv.URL+"/", []byte(`{"name":"x"}`))
			if string(sent) != `{"name":"x"}` {
				t.Errorf("the registry was sent %q", sent)
			}
			if c.none {
				if !errors.Is(err, ErrUnreachable) {
					t.Fatalf("Validate gave %v, %v, want no verdict", got, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(got, "|") != strings.Join(c.want, "|") {
				t.Errorf("the objections are %q, want %q", got, c.want)
			}
		})
	}

	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	if _, err := Validate(context.Background(), srv.URL, []byte(`{}`)); !errors.Is(err, ErrUnreachable) {
		t.Errorf("a registry that is not there gave %v", err)
	}
}
