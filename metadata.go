// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

const kind = "Scoop"

func bucketName(s Site) string { return path.Base(s.Repository) }

func setup(s Site) string {
	return "scoop bucket add " + quotePS(bucketName(s)) + " " + quotePS(s.Clone)
}

func textValue(v json.RawMessage) string {
	var s string
	if json.Unmarshal(v, &s) == nil {
		return s
	}
	return string(v)
}

func addManifest(p *Package, prefix string, m map[string]json.RawMessage) {
	for _, key := range []string{"license", "url", "hash", "bin", "shortcuts", "depends", "suggest", "extract_dir", "extract_to", "persist", "notes", "checkver", "autoupdate"} {
		if v, ok := m[key]; ok {
			add(p, prefix+key, textValue(v))
		}
	}
	var urls []string
	var single string
	if json.Unmarshal(m["url"], &single) == nil {
		urls = append(urls, single)
	} else {
		_ = json.Unmarshal(m["url"], &urls)
	}
	for _, u := range urls {
		if p.Source == "" {
			p.Source = upstream(u)
		}
	}
}

func load(root, _ fs.FS, s Site) ([]Package, error) {
	dir := "bucket"
	entries, err := fs.ReadDir(root, dir)
	if errors.Is(err, fs.ErrNotExist) {
		dir = "."
		entries, err = fs.ReadDir(root, dir)
	}
	if err != nil {
		return nil, err
	}
	var out []Package
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.EqualFold(path.Ext(entry.Name()), ".json") {
			continue
		}
		recipe := path.Join(dir, entry.Name())
		b, err := fs.ReadFile(root, recipe)
		if err != nil {
			return nil, err
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, fmt.Errorf("%s: %w", recipe, err)
		}
		str := func(key string) string {
			var v string
			_ = json.Unmarshal(m[key], &v)
			return v
		}
		if dir == "." && str("version") == "" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), path.Ext(entry.Name()))
		p := Package{Name: name, Version: str("version"), Description: str("description"), Homepage: str("homepage"), Recipe: recipe, Directory: dir}
		if p.Version == "" {
			return nil, fmt.Errorf("%s: missing version", recipe)
		}
		qualified := bucketName(s) + "/" + name
		p.Install = setup(s) + "\nscoop install " + quotePS(qualified)
		p.Update = "scoop update\nscoop update " + quotePS(name)
		p.Remove = "scoop uninstall " + quotePS(name)
		addManifest(&p, "", m)
		if v, ok := m["architecture"]; ok {
			var arches map[string]map[string]json.RawMessage
			if err := json.Unmarshal(v, &arches); err != nil {
				return nil, fmt.Errorf("%s: architecture: %w", recipe, err)
			}
			names := make([]string, 0, len(arches))
			for a := range arches {
				names = append(names, a)
			}
			sort.Strings(names)
			p.Platforms = strings.Join(names, ", ")
			for _, a := range names {
				addManifest(&p, a+": ", arches[a])
			}
		}
		out = append(out, p)
	}
	return out, nil
}
