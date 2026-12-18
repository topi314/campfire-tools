package frontend

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	wrappedTextRegex        = regexp.MustCompile(`(?m)^    (\w+): (.+),$`)
	wrappedPlaceholderRegex = regexp.MustCompile(`\{\w+}`)
)

// TestWrappedLanguages checks that every language has all texts of the Wrapped slides, with the same placeholders.
func TestWrappedLanguages(t *testing.T) {
	const dir = "app/wrapped/engine/"
	read := func(name string) map[string][]string {
		content, err := os.ReadFile(dir + "lang/" + name)
		if err != nil {
			t.Fatal(err)
		}
		texts := make(map[string][]string)
		for _, match := range wrappedTextRegex.FindAllStringSubmatch(string(content), -1) {
			placeholders := wrappedPlaceholderRegex.FindAllString(match[2], -1)
			slices.Sort(placeholders)
			texts[match[1]] = slices.Compact(placeholders)
		}
		return texts
	}

	languages, err := os.ReadFile(dir + "i18n.js")
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(dir + "lang/*.js")
	if err != nil || len(files) < 2 {
		t.Fatalf("no languages found: %v", err)
	}
	english := read("en.js")
	for _, file := range files {
		name := filepath.Base(file)
		if code := strings.TrimSuffix(name, ".js"); !strings.Contains(string(languages), `"`+code+`": {label`) {
			t.Errorf("%s is not in LANGUAGES", name)
		}
		texts := read(name)
		for key, placeholders := range english {
			got, ok := texts[key]
			if !ok {
				t.Errorf("%s: %s is missing", name, key)
			} else if !slices.Equal(got, placeholders) {
				t.Errorf("%s: %s has placeholders %v, want %v", name, key, got, placeholders)
			}
		}
		if len(texts) != len(english) {
			t.Errorf("%s has %d texts, want %d", name, len(texts), len(english))
		}
	}
}
