package main

import (
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"regexp"
	"strings"
)

// The questions and answers are one Markdown file for each language, in
// questions/. They use a small part of Markdown: headings, paragraphs, lists,
// tables, bold text and links.

// questions is such a file as the page shows it.
type questions struct {
	Title, Lead string
	Groups      []group
}

type group struct {
	Title string
	Items []question
}

type question struct {
	ID, Title string
	Answer    template.HTML
}

var (
	bold = regexp.MustCompile(`\*\*(.+?)\*\*`)
	link = regexp.MustCompile(`\[(.+?)\]\((https://[^\s)]+)\)`)
	tags = regexp.MustCompile(`<[^>]*>`)
	item = regexp.MustCompile(`^(\d+\.|-) `)
)

// inline turns a line of Markdown into HTML.
func inline(text string) string {
	text = html.EscapeString(text)
	text = bold.ReplaceAllString(text, "<b>$1</b>")
	return link.ReplaceAllString(text, `<a href="$2">$1</a>`)
}

// parseQuestions reads a file. Its questions are numbered, so that a link to
// one is the same in every language.
func parseQuestions(text string) (questions, error) {
	var q questions
	n := 0
	for block := range strings.SplitSeq(strings.ReplaceAll(strings.TrimSpace(text), "\r\n", "\n"), "\n\n") {
		block = strings.TrimSpace(block)
		switch {
		case strings.HasPrefix(block, "### "):
			if len(q.Groups) == 0 {
				return q, fmt.Errorf("%q comes before the first group", block)
			}
			n++
			g := &q.Groups[len(q.Groups)-1]
			g.Items = append(g.Items, question{ID: fmt.Sprintf("q%d", n), Title: block[4:]})
		case strings.HasPrefix(block, "## "):
			q.Groups = append(q.Groups, group{Title: block[3:]})
		case strings.HasPrefix(block, "# "):
			q.Title = block[2:]
		case len(q.Groups) == 0:
			q.Lead = block
		case len(q.Groups[len(q.Groups)-1].Items) == 0:
			return q, fmt.Errorf("%q belongs to no question", block)
		default:
			items := q.Groups[len(q.Groups)-1].Items
			items[len(items)-1].Answer += template.HTML(render(block))
		}
	}
	if q.Title == "" || q.Lead == "" || n == 0 {
		return q, fmt.Errorf("the title, the lead or the questions are missing")
	}
	return q, nil
}

// render turns a paragraph, list or table into HTML.
func render(block string) string {
	lines := strings.Split(block, "\n")
	var b strings.Builder
	switch {
	case strings.HasPrefix(block, "|"):
		b.WriteString(`<div class="scroll"><table>`)
		for i, line := range lines {
			if i == 1 {
				continue // the line under the head
			}
			cell := "td"
			if i == 0 {
				cell = "th"
			}
			b.WriteString("<tr>")
			for j, text := range strings.Split(strings.Trim(line, "|"), "|") {
				tag := cell
				if j == 0 {
					tag = "th"
				}
				b.WriteString("<" + tag + ">" + inline(strings.TrimSpace(text)) + "</" + tag + ">")
			}
			b.WriteString("</tr>")
		}
		b.WriteString("</table></div>")
	case item.MatchString(block):
		tag := "ol"
		if block[0] == '-' {
			tag = "ul"
		}
		b.WriteString("<" + tag + ">")
		for _, line := range lines {
			b.WriteString("<li>" + inline(item.ReplaceAllString(line, "")) + "</li>")
		}
		b.WriteString("</" + tag + ">")
	default:
		b.WriteString("<p>" + inline(strings.Join(lines, " ")) + "</p>")
	}
	return b.String()
}

// hasQuestions reports whether a language has its questions and answers.
func hasQuestions(code string) bool {
	_, err := files.ReadFile("questions/" + code + ".md")
	return err == nil
}

// Questions are the questions and answers in the page's language.
func (p page) Questions() (questions, error) {
	data, err := files.ReadFile("questions/" + p.Language.Code + ".md")
	if err != nil {
		return questions{}, err
	}
	q, err := parseQuestions(string(data))
	if err != nil {
		return q, fmt.Errorf("questions/%s.md: %w", p.Language.Code, err)
	}
	return q, nil
}

// Data describes the questions to search engines, in the words of schema.org.
func (q questions) Data() (template.JS, error) {
	type answer struct {
		Type string `json:"@type"`
		Text string `json:"text"`
	}
	type entity struct {
		Type   string `json:"@type"`
		Name   string `json:"name"`
		Answer answer `json:"acceptedAnswer"`
	}
	page := struct {
		Context  string   `json:"@context"`
		Type     string   `json:"@type"`
		Entities []entity `json:"mainEntity"`
	}{Context: "https://schema.org", Type: "FAQPage"}
	for _, g := range q.Groups {
		for _, i := range g.Items {
			text := strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(string(i.Answer), " "))), " ")
			page.Entities = append(page.Entities, entity{"Question", i.Title, answer{"Answer", text}})
		}
	}
	data, err := json.Marshal(page)
	return template.JS(data), err
}
