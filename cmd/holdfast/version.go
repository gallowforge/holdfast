package main

import "runtime/debug"

// version is set by the build: the Makefile and the release workflow pass it
// with -ldflags. A binary built with "go install" gets no such flag, so it
// reports the module version the go command recorded in it instead.
var version = "dev"

func init() {
	if version != "dev" {
		return
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		version = moduleVersion(info.Main.Version)
	}
}

// moduleVersion is the version to report for what the go command recorded: a
// tag such as v0.2.0 for "go install ...@v0.2.0", and "dev" when it recorded
// nothing, as under "go test" or "go run".
func moduleVersion(recorded string) string {
	if recorded == "" || recorded == "(devel)" {
		return "dev"
	}
	return recorded
}
