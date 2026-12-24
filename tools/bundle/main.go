// Command bundle builds the MCP bundle of a release and the server.json that
// names it. The Makefile and the release workflow run it:
//
//	go run ./tools/bundle             dist/holdfast.mcpb from the binaries in dist, then dist/server.json
//	go run ./tools/bundle -stamp      dist/server.json for the bundle that is already in dist
//	go run ./tools/bundle -validate   ask the MCP Registry whether it would accept server.json and dist/server.json
//	go run ./tools/bundle -tag v1.2.3 only check that this is the version the repository names
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/gallowforge/holdfast/internal/bundle"
)

func main() {
	root := flag.String("root", ".", "the repository `folder`")
	dist := flag.String("dist", "dist", "the `folder` the release binaries are in, and where the bundle is written")
	stamp := flag.Bool("stamp", false, "write server.json for the bundle already in dist, and build nothing")
	validate := flag.Bool("validate", false, "ask the registry whether it would accept server.json, and build nothing")
	registry := flag.String("registry", bundle.Registry, "the registry to ask, as a `URL`")
	tag := flag.String("tag", "", "check that the release `tag` is the version the repository names, and build nothing")
	flag.Parse()
	if flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	var err error
	switch {
	case *tag != "":
		err = checkTag(os.Stdout, *root, *tag)
	case *validate:
		err = ask(os.Stdout, *registry, *root, *dist, os.Getenv("GITHUB_ACTIONS") == "true")
	default:
		err = build(os.Stdout, *root, *dist, *stamp)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "bundle:", err)
		os.Exit(1)
	}
}

func checkTag(out io.Writer, root, tag string) error {
	if err := bundle.CheckTag(root, tag); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s is the version the changelog, server.json and the bundle's manifest name\n", tag)
	return nil
}

func build(out io.Writer, root, dist string, stampOnly bool) error {
	if !stampOnly {
		if _, err := bundle.Pack(root, dist); err != nil {
			return err
		}
	}
	sum, err := bundle.Stamp(root, dist)
	if err != nil {
		return err
	}
	path := filepath.Join(dist, bundle.File)
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s  %.1f MB  sha256 %s\n", path, float64(info.Size())/1e6, sum)
	fmt.Fprintf(out, "%s names it for the MCP Registry as %s\n", filepath.Join(dist, "server.json"), bundle.ServerName)
	return nil
}

// ask has the registry validate the repository's server.json, and the copy in
// dist when a bundle has been built. A file the registry objects to is an
// error. A registry that cannot be reached is not: the files are no worse for
// it, so the run goes on and says plainly that nothing was validated.
func ask(out io.Writer, registry, root, dist string, actions bool) error {
	files := []string{filepath.Join(root, "server.json")}
	if built := filepath.Join(dist, "server.json"); exists(built) {
		files = append(files, built)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		objections, err := bundle.Validate(context.Background(), registry, data)
		if errors.Is(err, bundle.ErrUnreachable) {
			note := fmt.Sprintf("%s was not validated: %v", file, err)
			if actions {
				note = "::warning::" + note
			}
			fmt.Fprintln(out, note)
			return nil
		}
		if err != nil {
			return err
		}
		if len(objections) > 0 {
			for _, o := range objections {
				fmt.Fprintf(out, "%s: %s\n", file, o)
			}
			return fmt.Errorf("%s would not accept %s", registry, file)
		}
		fmt.Fprintf(out, "%s: %s would accept it\n", file, registry)
	}
	return nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
