package tracker

import (
	"encoding/base64"
	"testing"
)

func TestParseWrappedProject(t *testing.T) {
	jpeg := base64.StdEncoding.EncodeToString([]byte("\xff\xd8\xff\xe0picture"))
	tests := []struct {
		name   string
		body   string
		poster bool
		valid  bool
	}{
		{"with poster", `{"type":"campfire-wrapped","project":{"version":1},"poster":"data:image/jpeg;base64,` + jpeg + `"}`, true, true},
		{"without poster", `{"type":"campfire-wrapped","project":{"version":1}}`, false, true},
		{"other type", `{"type":"other","project":{"version":1}}`, false, false},
		{"no project", `{"type":"campfire-wrapped"}`, false, false},
		{"not JSON", `hello`, false, false},
		{"SVG poster", `{"type":"campfire-wrapped","project":{"version":1},"poster":"data:image/svg+xml;base64,PHN2Zz4="}`, false, false},
		{"poster that only claims to be a JPEG", `{"type":"campfire-wrapped","project":{"version":1},"poster":"data:image/jpeg;base64,PHN2Zz4="}`, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			poster, err := parseWrappedProject([]byte(tt.body))
			if (err == nil) != tt.valid {
				t.Fatalf("err = %v, want valid = %v", err, tt.valid)
			}
			if (poster != nil) != tt.poster {
				t.Errorf("poster = %q, want one = %v", poster, tt.poster)
			}
		})
	}
}
