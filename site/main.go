// Command site writes Orrery's website into a folder, dist/site unless another
// is given: one page for each language. With "pictures" it draws the README's
// diagrams into docs/images instead. Run it from the repository's root.
package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/yulunwang/orrery/core/words"
)

const (
	address    = "https://yulunwang.github.io/orrery/"
	repository = "https://github.com/yulunwang/orrery"
)

//go:embed page.html style.css images words pictures
var files embed.FS

// page is what the template knows about one language's page.
type page struct {
	Language words.Language
	// Root leads from the page to the start of the site.
	Root  string
	words map[string]string
}

func newPage(l words.Language) (page, error) {
	p := page{Language: l}
	if l.Code == words.English {
		return p, nil
	}
	p.Root = "../"
	data, err := files.ReadFile("words/" + l.Code + ".json")
	if err != nil {
		return p, err
	}
	return p, json.Unmarshal(data, &p.words)
}

// T translates text. The app's own texts are the same here as there.
func (p page) T(text string) (string, error) {
	if p.Language.Code == words.English {
		return text, nil
	}
	for _, known := range []map[string]string{p.words, words.All[p.Language.Code]} {
		if known[text] != "" {
			return known[text], nil
		}
	}
	return "", fmt.Errorf("words/%s.json has no %q", p.Language.Code, text)
}

var bracketed = regexp.MustCompile(`\[(.+?)\]`)

// Link translates text and turns its part in brackets into a link to file in
// the repository.
func (p page) Link(text, file string) (template.HTML, error) {
	text, err := p.T(text)
	if err != nil {
		return "", err
	}
	if len(bracketed.FindAllString(text, -1)) != 1 {
		return "", fmt.Errorf("%s: %q needs one part in brackets", p.Language.Code, text)
	}
	link := `<a href="` + template.HTMLEscapeString(repository+"/blob/main/"+file) + `">$1</a>`
	return template.HTML(bracketed.ReplaceAllString(template.HTMLEscapeString(text), link)), nil
}

// Picture draws a diagram with its texts in the page's language. The page's
// style sheet colours it.
func (p page) Picture(name string) (template.HTML, error) {
	t, err := template.New(name+".svg").ParseFS(files, "pictures/"+name+".svg")
	if err != nil {
		return "", err
	}
	var svg strings.Builder
	err = t.Execute(&svg, p)
	return template.HTML(svg.String()), err
}

// pictures are the diagrams, which the README shows too.
var pictures = []string{"screens", "parts"}

// standalone is a diagram as a file of its own, with its colours in it.
func (p page) standalone(name string) ([]byte, error) {
	svg, err := p.Picture(name)
	if err != nil {
		return nil, err
	}
	style, err := files.ReadFile("pictures/pictures.css")
	if err != nil {
		return nil, err
	}
	head, body, ok := strings.Cut(string(svg), ">")
	if !ok {
		return nil, fmt.Errorf("pictures/%s.svg is empty", name)
	}
	return []byte(head + ">\n<style>\n" + string(style) + "</style>\n<rect class=\"card\" width=\"100%\" height=\"100%\" rx=\"20\"/>" + body), nil
}

// pictureName is a diagram's file in docs/images.
func pictureName(name, language string) string {
	if language == words.English {
		return name + ".svg"
	}
	return name + "." + language + ".svg"
}

// drawPictures writes the README's diagrams.
func drawPictures(out string) error {
	for _, l := range words.Languages() {
		p, err := newPage(l)
		if err != nil {
			return err
		}
		for _, name := range pictures {
			svg, err := p.standalone(name)
			if err != nil {
				return err
			}
			if err := write(out, pictureName(name, l.Code), svg); err != nil {
				return err
			}
		}
	}
	return nil
}

func (page) Languages() []words.Language { return words.Languages() }
func (page) Repository() string          { return repository }
func (page) Address() string             { return address }

// Path is where a language's page is, from the start of the site.
func (page) Path(code string) string {
	if code == words.English {
		return ""
	}
	return code + "/"
}

// Tag is a language's code as browsers and search engines write it.
func (page) Tag(code string) string {
	switch code {
	case "zh":
		return "zh-Hans"
	case "zh-tw":
		return "zh-Hant"
	}
	return code
}

func main() {
	log.SetFlags(0)
	if len(os.Args) == 2 && os.Args[1] == "pictures" {
		if err := drawPictures(filepath.Join("docs", "images")); err != nil {
			log.Fatal(err)
		}
		return
	}
	out := filepath.Join("dist", "site")
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	if err := build(out, os.DirFS(".")); err != nil {
		log.Fatal(err)
	}
}

// build writes the site into out. The pictures it shares with the README come
// from repo.
func build(out string, repo fs.FS) error {
	t, err := template.ParseFS(files, "page.html")
	if err != nil {
		return err
	}
	for _, l := range words.Languages() {
		p, err := newPage(l)
		if err != nil {
			return err
		}
		var html strings.Builder
		if err := t.Execute(&html, p); err != nil {
			return err
		}
		if err := write(out, p.Path(l.Code)+"index.html", []byte(html.String())); err != nil {
			return err
		}
	}
	copies := []struct {
		from fs.FS
		glob string
		to   string
	}{
		{files, "style.css", ""}, {files, "images/*", "images"},
		{repo, "docs/images/*", "images"}, {repo, "core/server/icon.png", "images"}, {repo, "core/server/sky-*.webp", "images"},
	}
	for _, c := range copies {
		names, err := fs.Glob(c.from, c.glob)
		if err != nil || len(names) == 0 {
			return fmt.Errorf("no files match %s: %w", c.glob, err)
		}
		for _, name := range names {
			data, err := fs.ReadFile(c.from, name)
			if err != nil {
				return err
			}
			if err := write(out, path.Join(c.to, path.Base(name)), data); err != nil {
				return err
			}
		}
	}
	return nil
}

func write(out, name string, data []byte) error {
	file := filepath.Join(out, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o644)
}
