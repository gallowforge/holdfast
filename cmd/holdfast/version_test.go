package main

import "testing"

func TestABuildWithoutAVersionFlagReportsWhatTheGoCommandRecorded(t *testing.T) {
	for recorded, want := range map[string]string{
		"":                                     "dev", // go test, or a build with no module information
		"(devel)":                              "dev", // go run, go build outside version control
		"v0.2.0":                               "v0.2.0",
		"v0.2.1-0.20270101000000-0123456789ab": "v0.2.1-0.20270101000000-0123456789ab",
	} {
		if got := moduleVersion(recorded); got != want {
			t.Errorf("the go command recorded %q: reported %q, want %q", recorded, got, want)
		}
	}
}
