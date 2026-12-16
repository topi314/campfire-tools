package server

import (
	"bytes"
	"encoding/json"
	"html/template"
	"regexp"
	"testing"
)

func TestWrappedTemplateEmbedsData(t *testing.T) {
	root := template.New("templates").Funcs(templateFuncs).Option("missingkey=error")
	template.Must(root.New("live_reload_script").Parse(""))
	tpl := template.Must(root.ParseFS(
		templates,
		"web/templates/*.gohtml",
		"web/tracker/templates/*.gohtml",
		"web/rewards/templates/*.gohtml",
	))

	type club struct {
		Name string `json:"name"`
	}
	data := struct {
		Club club `json:"club"`
		Year int  `json:"year"`
	}{Club: club{Name: `Raiders </script><script>alert(1)</script> & "Friends"`}, Year: 2026}

	var buf bytes.Buffer
	if err := tpl.ExecuteTemplate(&buf, "tracker_club_wrapped.gohtml", map[string]any{
		"Name":                         "Raiders",
		"URL":                          "/tracker/club/1",
		"AvatarURL":                    "/images/a",
		"CreatedByCommunityAmbassador": true,
		"Year":                         2026,
		"Years":                        []int{2026, 2025},
		"Data":                         data,
	}); err != nil {
		t.Fatal(err)
	}

	match := regexp.MustCompile(`(?s)<script type="application/json" id="wrapped-data">(.*?)</script>`).FindSubmatch(buf.Bytes())
	if match == nil {
		t.Fatal("wrapped data script not found")
	}
	var got struct {
		Club club `json:"club"`
		Year int  `json:"year"`
	}
	if err := json.Unmarshal(match[1], &got); err != nil {
		t.Fatalf("embedded data is not JSON: %v\n%s", err, match[1])
	}
	if got.Club.Name != data.Club.Name || got.Year != 2026 {
		t.Errorf("embedded data = %+v, want %+v", got, data)
	}
}
