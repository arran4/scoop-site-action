// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"
)

type Field struct {
	Label string
	Value string
}

type Package struct {
	Name, Version, Description, Homepage, Source, Recipe, Directory string
	ID, Install, Update, Remove, Platforms                          string
	Fields                                                          []Field
}

type Group struct {
	Name, ID string
	Versions []Package
}

type Site struct {
	Title, Repository, Ref, BaseURL, Docs, Clone, Kind, Root string
	Setup                                                    string
	Packages                                                 []Package
	Groups                                                   []Group
	Group                                                    *Group
	Package                                                  *Package
}

var slugPattern = regexp.MustCompile("[^A-Za-z0-9._+-]")

func safeURL(s string) string {
	u, err := url.Parse(s)
	if err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.User == nil {
		return s
	}
	return ""
}

func upstream(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.Host != "github.com" {
		return ""
	}
	p := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(p) >= 4 && p[2] == "releases" && p[3] == "download" {
		return "https://github.com/" + p[0] + "/" + p[1]
	}
	return ""
}

func add(p *Package, k, v string) {
	if v != "" {
		p.Fields = append(p.Fields, Field{k, v})
	}
}

func slug(s string) string {
	return strings.ToLower(slugPattern.ReplaceAllString(s, "-"))
}

func link(s Site, p string) string {
	parts := strings.Split(p, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return s.Repository + "/blob/" + url.PathEscape(s.Ref) + "/" + strings.Join(parts, "/")
}

func readmeTitle(root fs.FS) string {
	b, _ := fs.ReadFile(root, "README.md")
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "# ") {
			return strings.TrimSpace(l[2:])
		}
	}
	return ""
}

func walk(root fs.FS, match func(string) bool, fn func(string) error) error {
	return fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == ".github" || d.Name() == "node_modules" || d.Name() == "public") {
			return fs.SkipDir
		}
		if !d.IsDir() && d.Type().IsRegular() && match(d.Name()) {
			return fn(p)
		}
		return nil
	})
}

func quoteShell(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
func quotePS(s string) string    { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func groupPackages(pkgs []Package) ([]Group, error) {
	sort.Slice(pkgs, func(i, j int) bool {
		if pkgs[i].Name == pkgs[j].Name {
			return pkgs[i].Version < pkgs[j].Version
		}
		return pkgs[i].Name < pkgs[j].Name
	})
	var groups []Group
	seen := map[string]string{}
	for i := range pkgs {
		p := &pkgs[i]
		id, ver := slug(p.Name), slug(p.Version)
		if p.Name == "" || p.Version == "" || id == "." || id == ".." || ver == "." || ver == ".." {
			return nil, fmt.Errorf("invalid package identity %q %q", p.Name, p.Version)
		}
		if old, ok := seen[id]; ok && old != p.Name {
			return nil, fmt.Errorf("package slug collision: %q and %q", old, p.Name)
		}
		seen[id] = p.Name
		p.ID = id + "/" + ver
		if len(groups) == 0 || groups[len(groups)-1].ID != id {
			groups = append(groups, Group{Name: p.Name, ID: id})
		}
		g := &groups[len(groups)-1]
		for _, old := range g.Versions {
			if old.ID == p.ID {
				return nil, fmt.Errorf("duplicate package version %q", p.ID)
			}
		}
		g.Versions = append(g.Versions, *p)
	}
	return groups, nil
}

// generate returns a complete static site without touching the host filesystem.
func generate(root, meta, templates fs.FS, s Site) (map[string][]byte, error) {
	if safeURL(s.Repository) == "" || safeURL(s.BaseURL) == "" || s.Ref == "" {
		return nil, fmt.Errorf("repository, base-url and ref required")
	}
	s.Repository = strings.TrimRight(s.Repository, "/")
	s.BaseURL = strings.TrimRight(s.BaseURL, "/") + "/"
	if s.Title == "" {
		s.Title = readmeTitle(root)
		if s.Title == "" {
			s.Title = s.Kind + " packages"
		}
	}
	s.Docs = link(s, "README.md")
	s.Clone = s.Repository + ".git"
	s.Setup = setup(s)
	pkgs, err := load(root, meta, s)
	if err != nil {
		return nil, err
	}
	if pkgs == nil {
		pkgs = []Package{}
	}
	for i := range pkgs {
		p := &pkgs[i]
		p.Recipe = link(s, p.Recipe)
		p.Homepage = safeURL(p.Homepage)
		p.Source = safeURL(p.Source)
	}
	groups, err := groupPackages(pkgs)
	if err != nil {
		return nil, err
	}
	s.Packages, s.Groups, s.Root = pkgs, groups, "./"
	t, err := template.ParseFS(templates, "site.html")
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	render := func(name string, v Site) error {
		var buf bytes.Buffer
		if err := t.Execute(&buf, v); err != nil {
			return err
		}
		files[name] = buf.Bytes()
		return nil
	}
	if err := render("index.html", s); err != nil {
		return nil, err
	}
	type Loc struct {
		URL string `xml:"loc"`
	}
	type Sitemap struct {
		XMLName xml.Name `xml:"urlset"`
		NS      string   `xml:"xmlns,attr"`
		URLs    []Loc    `xml:"url"`
	}
	sm := Sitemap{NS: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: []Loc{{s.BaseURL}}}
	for i := range groups {
		g := &groups[i]
		v := s
		v.Group, v.Root = g, "../../"
		prefix := path.Join("packages", g.ID)
		if err := render(prefix+"/index.html", v); err != nil {
			return nil, err
		}
		sm.URLs = append(sm.URLs, Loc{s.BaseURL + prefix + "/"})
		for j := range g.Versions {
			p := &g.Versions[j]
			v.Package, v.Root = p, "../../../"
			versionPath := path.Join("packages", p.ID)
			if err := render(versionPath+"/index.html", v); err != nil {
				return nil, err
			}
			sm.URLs = append(sm.URLs, Loc{s.BaseURL + versionPath + "/"})
		}
	}
	b, err := json.MarshalIndent(pkgs, "", "  ")
	if err != nil {
		return nil, err
	}
	files["packages.json"] = b
	b, err = xml.MarshalIndent(sm, "", "  ")
	if err != nil {
		return nil, err
	}
	files["sitemap.xml"] = append([]byte(xml.Header), b...)
	files[".nojekyll"] = nil
	return files, nil
}
