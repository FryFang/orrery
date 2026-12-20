package main

import (
	"strings"
	"testing"

	"github.com/connect-orrery/orrery/core/words"
)

// TestQuestions holds every language that has the questions to the same ones.
func TestQuestions(t *testing.T) {
	shape := func(code string) (groups []int) {
		p, err := newPage(words.Language{Code: code})
		if err != nil {
			t.Fatal(err)
		}
		q, err := p.Questions()
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range q.Groups {
			groups = append(groups, len(g.Items))
			for _, i := range g.Items {
				if i.Answer == "" || strings.Contains(string(i.Answer), "**") {
					t.Errorf("%s: %q has the answer %q", code, i.Title, i.Answer)
				}
			}
		}
		return groups
	}
	want := shape(words.English)
	for _, l := range words.Languages() {
		if !hasQuestions(l.Code) {
			continue
		}
		got := shape(l.Code)
		if len(got) != len(want) {
			t.Fatalf("%s has %d groups, want %d", l.Code, len(got), len(want))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s: group %d has %d questions, want %d", l.Code, i+1, got[i], want[i])
			}
		}
	}
}

func TestInlineIsSafe(t *testing.T) {
	got := inline(`a **b** <script> [c](https://example.com/?a=1&b=2) [d](javascript:x)`)
	if want := `a <b>b</b> &lt;script&gt; <a href="https://example.com/?a=1&amp;b=2">c</a> [d](javascript:x)`; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
