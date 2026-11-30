package feed

import (
	"testing"
	"time"
)

// This suite mirrors flutter_app/test/template_engine_test.dart: a config
// written in one client has to render the same in the other.
func TestRenderTemplateMatchesFlutterClient(t *testing.T) {
	payload := map[string]any{
		"title":      "Finished",
		"body":       "Done",
		"project":    "beetty",
		"durationMs": float64(48321),
		"timestamp":  "2026-11-09T09:19:00Z",
		"detail": map[string]any{
			"error":     map[string]any{"message": "overloaded"},
			"resources": []any{"a", "b"},
		},
	}
	instant, err := time.Parse(time.RFC3339, "2026-11-09T09:19:00Z")
	if err != nil {
		t.Fatal(err)
	}
	local := instant.Local()

	cases := []struct{ tmpl, want string }{
		{`{{title}} · {{project}} · {{durationMs | duration}}`, "Finished · beetty · 48s"},
		{`{{detail.error.message}} / {{detail.resources | join(", ")}}`, "overloaded / a, b"},
		{`{{detail.resources | join}}`, "a, b"},
		{`{{sessionTitle | default("—")}}`, "—"},
		{`{{title | upper | truncate(3)}}`, "FIN…"},
		{`{{title | lower}}`, "finished"},
		{`{{detail | json}}`, `{"error":{"message":"overloaded"},"resources":["a","b"]}`},
		{`{{durationMs | number(1)}}`, "48321.0"},
		{`{{durationMs | number(0)}}`, "48321"},
		{`{{detail.resources | upper}}`, `["A","B"]`},
		{
			`{{timestamp | date("yyyy-MM-dd HH:mm")}}`,
			local.Format("2006-01-02 15:04"),
		},
		{`{{missing | default(none)}}`, "none"},
	}
	for _, c := range cases {
		got, err := RenderTemplate(c.tmpl, payload)
		if err != nil {
			t.Errorf("RenderTemplate(%q): %v", c.tmpl, err)
			continue
		}
		if got != c.want {
			t.Errorf("RenderTemplate(%q) = %q, want %q", c.tmpl, got, c.want)
		}
	}
}

func TestRenderTemplateTimeAgo(t *testing.T) {
	justNow, err := RenderTemplate(`{{t | timeago}}`, map[string]any{
		"t": float64(time.Now().Add(-5 * time.Second).UnixMilli()),
	})
	if err != nil || justNow != "just now" {
		t.Fatalf("timeago = %q, %v", justNow, err)
	}
	minutes, err := RenderTemplate(`{{t | timeago}}`, map[string]any{
		"t": float64(time.Now().Add(-5 * time.Minute).UnixMilli()),
	})
	if err != nil || minutes != "5m ago" {
		t.Fatalf("timeago = %q, %v", minutes, err)
	}
}

func TestRenderTemplateRejectsBrokenTemplates(t *testing.T) {
	payload := map[string]any{"kind": "x"}
	broken := []string{
		`{{kind`,
		`{{}}`,
		`{{kind[}}`,
		`{{kind | nope}}`,
		`{{kind | truncate}}`,
		`{{kind | truncate(x)}}`,
		`{{kind | upper(1)}}`,
		`{{kind | join(", "}}`,
	}
	for _, source := range broken {
		if got, err := RenderTemplate(source, payload); err == nil {
			t.Errorf("RenderTemplate(%q) = %q, want an error", source, got)
		}
	}
}
