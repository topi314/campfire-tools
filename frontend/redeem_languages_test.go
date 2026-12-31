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
	redeemTextRegex     = regexp.MustCompile(`(?m)^  (\w+): "(.*)",$`)
	redeemLanguageRegex = regexp.MustCompile(`(?m)^  "([\w-]+)": \{ label:`)
)

// TestRedeemLanguages checks that every language of the pages behind the QR codes of rewards has all texts, with the
// same placeholders, and that the list of languages and the files match.
func TestRedeemLanguages(t *testing.T) {
	const dir = "app/lang/redeem/"
	read := func(name string) map[string][]string {
		content, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		texts := make(map[string][]string)
		for _, match := range redeemTextRegex.FindAllStringSubmatch(string(content), -1) {
			placeholders := wrappedPlaceholderRegex.FindAllString(match[2], -1)
			slices.Sort(placeholders)
			texts[match[1]] = slices.Compact(placeholders)
		}
		return texts
	}

	list, err := os.ReadFile(dir + "languages.ts")
	if err != nil {
		t.Fatal(err)
	}
	var codes []string
	for _, match := range redeemLanguageRegex.FindAllStringSubmatch(string(list), -1) {
		codes = append(codes, match[1])
	}

	files, err := filepath.Glob(dir + "*.ts")
	if err != nil {
		t.Fatal(err)
	}
	var fileCodes []string
	for _, file := range files {
		if code := strings.TrimSuffix(filepath.Base(file), ".ts"); code != "languages" {
			fileCodes = append(fileCodes, code)
		}
	}
	slices.Sort(codes)
	slices.Sort(fileCodes)
	if !slices.Equal(codes, fileCodes) {
		t.Fatalf("languages.ts lists %v, the files are %v", codes, fileCodes)
	}

	english := read("en.ts")
	if len(english) < 10 {
		t.Fatalf("en.ts has only %d texts", len(english))
	}
	for _, code := range fileCodes {
		texts := read(code + ".ts")
		for key, placeholders := range english {
			got, ok := texts[key]
			if !ok {
				t.Errorf("%s: %s is missing", code, key)
			} else if !slices.Equal(got, placeholders) {
				t.Errorf("%s: %s has placeholders %v, want %v", code, key, got, placeholders)
			}
		}
		if len(texts) != len(english) {
			t.Errorf("%s has %d texts, want %d", code, len(texts), len(english))
		}
	}
}
