// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

func testSite() Site {
	return Site{Repository: "https://github.com/example/packages", Ref: "abc", BaseURL: "https://example.github.io/packages/", Kind: kind}
}

func TestEmpty(t *testing.T) {
	files, err := generate(fstest.MapFS{}, fstest.MapFS{}, templates, testSite())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index.html", "packages.json", "sitemap.xml", ".nojekyll"} {
		if _, ok := files[name]; !ok {
			t.Errorf("missing %s", name)
		}
	}
	if !strings.Contains(string(files["index.html"]), "No package recipes") {
		t.Fatal("missing empty state")
	}
	if string(files["packages.json"]) != "[]" {
		t.Fatal("empty catalogue should be an array")
	}
}

func TestURL(t *testing.T) {
	if safeURL("javascript:alert(1)") != "" {
		t.Fatal("unsafe URL")
	}
}

func TestPackageIdentity(t *testing.T) {
	for _, pkgs := range [][]Package{
		{{Name: "..", Version: "1"}},
		{{Name: "test", Version: "1"}, {Name: "test", Version: "1"}},
		{{Name: "TEST", Version: "1"}, {Name: "test", Version: "2"}},
	} {
		if _, err := groupPackages(pkgs); err == nil {
			t.Errorf("accepted invalid identities: %+v", pkgs)
		}
	}
}
