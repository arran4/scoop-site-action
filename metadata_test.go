// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestManifest(t *testing.T) {
	root := fstest.MapFS{"bucket/example.json": {Data: []byte(`{"version":"1.2","description":"<script>alert(1)</script>","architecture":{"64bit":{"url":"https://github.com/example/tool/releases/download/v1/tool.zip","hash":"abc"}},"bin":["tool.exe"]}`)}}
	files, err := generate(root, fstest.MapFS{}, templates, testSite())
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if !strings.HasSuffix(name, ".html") {
			continue
		}
		for _, want := range []string{
			`href="https://github.com/arran4/scoop-site-action"`,
			`href="https://github.com/arran4/scoop-site-action#quick-start"`,
			`href="https://github.com/example/packages/tree/abc"`,
		} {
			if !strings.Contains(string(content), want) {
				t.Errorf("%s: missing footer link %s", name, want)
			}
		}
	}
	page := string(files["packages/example/1.2/index.html"])
	for _, want := range []string{"scoop bucket add", "64bit: hash", "abc", "tool.exe", "https://github.com/example/tool"} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(page, "<script>alert(1)</script>") {
		t.Fatal("unsafe HTML")
	}
}

func TestMalformed(t *testing.T) {
	if _, err := generate(fstest.MapFS{"bucket/bad.json": {Data: []byte("{")}}, fstest.MapFS{}, templates, testSite()); err == nil {
		t.Fatal("invalid manifest accepted")
	}
}
