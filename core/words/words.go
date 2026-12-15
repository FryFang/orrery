// Package words holds Orrery's texts in other languages. The texts are written
// in English where they are used; a language is one file, <code>.json, that
// maps each of them to its translation.
package words

import (
	"embed"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
)

//go:embed *.json
var files embed.FS

// nameKey is the key of a language's own name for itself.
const nameKey = "language"

// English is the code of the language the texts are written in.
const English = "en"

// All maps a language's code, such as "zh", to its words. English has none.
var All = load()

func load() map[string]map[string]string {
	all := map[string]map[string]string{}
	entries, err := files.ReadDir(".")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		data, err := files.ReadFile(e.Name())
		if err != nil {
			panic(err)
		}
		var words map[string]string
		if err := json.Unmarshal(data, &words); err != nil {
			panic(e.Name() + ": " + err.Error())
		}
		all[strings.TrimSuffix(e.Name(), ".json")] = words
	}
	return all
}

// Language is a language the owner can choose.
type Language struct {
	Code string `json:"code"`
	Name string `json:"name"` // in the language itself
}

// Languages lists every language, English first.
func Languages() []Language {
	list := []Language{{English, "English"}}
	for _, code := range slices.Sorted(maps.Keys(All)) {
		list = append(list, Language{code, All[code][nameKey]})
	}
	return list
}

// Known reports whether code is a language Orrery has.
func Known(code string) bool {
	_, ok := All[code]
	return ok || code == English
}

// traditional matches the Chinese locales that use traditional characters.
var traditional = regexp.MustCompile(`^zh-(hant|tw|hk|mo)\b`)

// Match returns the language that fits a locale such as "zh-CN", or English.
// The panel does the same for its browser.
func Match(locale string) string {
	locale = strings.ToLower(strings.ReplaceAll(locale, "_", "-"))
	if traditional.MatchString(locale) {
		return "zh-tw"
	}
	for locale != "" {
		if _, ok := All[locale]; ok {
			return locale
		}
		i := strings.LastIndex(locale, "-")
		if i < 0 {
			break
		}
		locale = locale[:i]
	}
	return English
}

// Translate returns text in a language, or text itself where a translation is
// missing.
func Translate(code, text string) string {
	if translated := All[code][text]; translated != "" {
		return translated
	}
	return text
}
