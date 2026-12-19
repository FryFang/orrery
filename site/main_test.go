package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yulunwang/orrery/core/words"
)

// TestSite builds every page, which fails when a translation is missing, and
// follows the links between the site's own files.
func TestSite(t *testing.T) {
	out := t.TempDir()
	if err := build(out, os.DirFS("..")); err != nil {
		t.Fatal(err)
	}
	reference := regexp.MustCompile(`(?:href|src|srcset)="([^"#][^"]*)"`)
	for _, l := range words.Languages() {
		dir := filepath.Join(out, page{}.Path(l.Code))
		html, err := os.ReadFile(filepath.Join(dir, "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range reference.FindAllStringSubmatch(string(html), -1) {
			if strings.HasPrefix(m[1], "https://") {
				continue
			}
			target := filepath.Join(dir, filepath.FromSlash(m[1]))
			if strings.HasSuffix(m[1], "/") {
				target = filepath.Join(target, "index.html")
			}
			if _, err := os.Stat(target); err != nil {
				t.Errorf("%s links to %s: %v", l.Code, m[1], err)
			}
		}
	}
}

// TestNoUnusedWords finds translations that no page shows any more.
func TestNoUnusedWords(t *testing.T) {
	source, err := files.ReadFile("page.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range words.Languages() {
		p, err := newPage(l)
		if err != nil {
			t.Fatal(err)
		}
		for text := range p.words {
			if !strings.Contains(string(source), `"`+text+`"`) {
				t.Errorf("words/%s.json: no page uses %q", l.Code, text)
			}
		}
	}
}
