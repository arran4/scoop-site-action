// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"embed"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

//go:embed site.html
var templates embed.FS

func run(args []string, stderr io.Writer) error {
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("repo", ".", "recipe checkout")
	meta := flags.String("metadata", "", "native metadata directory")
	out := flags.String("output", "public", "empty output directory")
	repo := flags.String("repository", "", "repository URL")
	ref := flags.String("ref", "main", "recipe commit or ref")
	base := flags.String("base-url", "", "public site URL")
	title := flags.String("title", "", "site title override")
	if err := flags.Parse(args); err != nil {
		return err
	}
	files, err := generate(os.DirFS(*root), os.DirFS(*meta), templates, Site{
		Title: *title, Repository: *repo, Ref: *ref, BaseURL: *base, Kind: kind,
	})
	if err != nil {
		return err
	}
	// The action checks the output directory is empty. Keep the same contract
	// when running this internal helper directly.
	if err := os.MkdirAll(*out, 0755); err != nil {
		return err
	}
	entries, err := os.ReadDir(*out)
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		return fmt.Errorf("output directory must be empty")
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if !fs.ValidPath(name) {
			return fmt.Errorf("invalid output path %q", name)
		}
		dest := filepath.Join(*out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, files[name], 0644); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
