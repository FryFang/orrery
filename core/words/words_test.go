package words

import (
	"maps"
	"regexp"
	"slices"
	"testing"
)

// TestLanguagesAreComplete holds every language to the same texts, and every
// translation to its placeholders.
func TestLanguagesAreComplete(t *testing.T) {
	texts := map[string]bool{}
	for _, words := range All {
		for text := range words {
			texts[text] = true
		}
	}
	placeholder := regexp.MustCompile(`\{\w+\}`)
	for code, words := range All {
		for text := range texts {
			translated := words[text]
			if translated == "" {
				t.Errorf("%s.json has no %q", code, text)
				continue
			}
			want, got := placeholder.FindAllString(text, -1), placeholder.FindAllString(translated, -1)
			slices.Sort(want)
			slices.Sort(got)
			if !slices.Equal(want, got) {
				t.Errorf("%s.json: %q has the placeholders %v, want %v", code, text, got, want)
			}
		}
	}
	if len(Languages()) != len(slices.Collect(maps.Keys(All)))+1 {
		t.Error("a language is missing from the list")
	}
}

func TestMatch(t *testing.T) {
	for locale, want := range map[string]string{"zh-CN": "zh", "zh-Hans-HK": "zh", "zh_Hant_TW": "zh-tw", "zh-HK": "zh-tw", "ZH": "zh", "zh-SG": "zh", "pt-PT": "pt", "de-AT": "de", "en-GB": "en", "tlh": "en", "": "en"} {
		if got := Match(locale); got != want {
			t.Errorf("%q: got %q, want %q", locale, got, want)
		}
	}
}
