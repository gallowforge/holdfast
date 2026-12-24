package bundle

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Each test in this file holds a line that a mutation run showed could be
// changed without any test noticing. docs/mutation-testing.md has the run.

// "Run make release" is the answer to a binary that is not there, and to
// nothing else: a missing licence or a binary that cannot be read is a
// different fault, and is reported as what it is.
func TestOnlyAMissingBinaryIsBlamedOnTheBuild(t *testing.T) {
	root, dist := copyRepo(t)
	if err := os.Remove(filepath.Join(root, "LICENSE")); err != nil {
		t.Fatal(err)
	}
	if _, err := Pack(root, dist); !errors.Is(err, os.ErrNotExist) || strings.Contains(err.Error(), "make release") {
		t.Errorf("without a LICENSE Pack gave %v, want the file named as missing and no advice to build", err)
	}

	root, dist = copyRepo(t)
	binary := filepath.Join(dist, "holdfast-linux-amd64")
	if err := os.Remove(binary); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(binary, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Pack(root, dist); err == nil || strings.Contains(err.Error(), "is not built") {
		t.Errorf("with a folder where a binary should be Pack gave %v, want the fault itself", err)
	}
}

// What the registry objects to is every issue of a file it calls invalid,
// whatever the issue is called, and every error even in a file it calls valid.
func TestTheRegistrysIssuesThatCountAsObjections(t *testing.T) {
	for _, c := range []struct {
		name, body, want string
	}{
		{"invalid, with an issue that is only a warning",
			`{"valid":false,"issues":[{"path":"description","message":"is too vague","severity":"warning"}]}`,
			"description: is too vague"},
		{"valid, with an issue that is an error",
			`{"valid":true,"issues":[{"path":"packages[0].identifier","message":"must contain 'mcp'","severity":"error"}]}`,
			"packages[0].identifier: must contain 'mcp'"},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, c.body)
			}))
			defer srv.Close()
			got, err := Validate(context.Background(), srv.URL+"/", []byte(`{"name":"x"}`))
			if err != nil || strings.Join(got, "|") != c.want {
				t.Errorf("the objections are %q, %v; want %q", got, err, c.want)
			}
		})
	}
}
