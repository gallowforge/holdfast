package fact

import (
	"strings"
	"testing"
)

// Each test in this file holds a line that a mutation run showed could be
// changed without any test noticing. docs/mutation-testing.md has the run.

// A range is tested at its two ends: the last value that is taken, and the
// first that is not.
func TestTheEndsOfEveryRangeInACheck(t *testing.T) {
	for _, in := range []string{
		"http 100 http://localhost/",
		"http 599 http://localhost/",
		"port localhost:1",
		"port localhost:65535",
		"unchanged LICENSE " + strings.Repeat("0", 64),
		"unchanged LICENSE " + strings.Repeat("9", 64),
		"unchanged LICENSE " + strings.Repeat("a", 64),
		"unchanged LICENSE " + strings.Repeat("f", 64),
	} {
		c, err := ParseCheck(in)
		if err != nil {
			t.Errorf("ParseCheck(%q): %v", in, err)
			continue
		}
		if got := c.String(); got != in {
			t.Errorf("ParseCheck(%q) reads back as %q", in, got)
		}
	}
	for in, want := range map[string]string{
		"http 99 http://localhost/":                         "99 is not a status code",
		"http 600 http://localhost/":                        "600 is not a status code",
		"port localhost:0":                                  `"0" is not a port number`,
		"port localhost:65536":                              `"65536" is not a port number`,
		"unchanged LICENSE " + strings.Repeat("/", 64):      "not a sha256",
		"unchanged LICENSE " + strings.Repeat(":", 64):      "not a sha256",
		"unchanged LICENSE " + strings.Repeat("`", 64):      "not a sha256",
		"unchanged LICENSE " + strings.Repeat("g", 64):      "not a sha256",
		"unchanged LICENSE " + strings.Repeat("\u00e9", 32): "not a sha256",
	} {
		if c, err := ParseCheck(in); err == nil || c != nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ParseCheck(%q) = %v, %v; want an error containing %q", in, c, err, want)
		}
	}
}

// A tag may use every lower-case letter and every digit, the first and the
// last of each included.
func TestATagMayUseTheWholeAlphabetAndEveryDigit(t *testing.T) {
	in := []string{"abcdefghijklmnopqrstuvwxyz", "0123456789", "a-z_0.9/z"}
	got, err := CleanTags(in)
	if err != nil || strings.Join(got, " ") != strings.Join(in, " ") {
		t.Errorf("CleanTags(%q) = %q, %v", in, got, err)
	}
	// The characters that sit just outside those ranges are not letters.
	for _, bad := range []string{"a`", "a{", "a:", "a@"} {
		if got, err := CleanTags([]string{bad}); err == nil {
			t.Errorf("CleanTags(%q) = %q, want it refused", bad, got)
		}
	}
}

// The limit on a compiled pattern is the largest program that still runs.
func TestAPatternOfExactlyTheLargestProgramIsTaken(t *testing.T) {
	const at, over = `[a-z]{998}`, `[a-z]{999}`
	if n := steps("(?m)" + at); n != maxProgram {
		t.Fatalf("%s compiles to %d steps; the test needs exactly %d", at, n, maxProgram)
	}
	if n := steps("(?m)" + over); n != maxProgram+1 {
		t.Fatalf("%s compiles to %d steps; the test needs %d", over, n, maxProgram+1)
	}
	if _, err := Pattern(at); err != nil {
		t.Errorf("Pattern(%s): %v", at, err)
	}
	if _, err := Pattern(over); err == nil || err.Error() != costly {
		t.Errorf("Pattern(%s) = %v, want it refused as too complicated", over, err)
	}
}
