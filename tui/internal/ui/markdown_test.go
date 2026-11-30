package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/dlawregiets/beetty/tui/internal/mqtt"
)

func TestMarkdownToTextFlattensFormatting(t *testing.T) {
	cases := map[string]string{
		"# Heading":                   "Heading",
		"**bold** and *italic*":       "bold and italic",
		"`code` here":                 "code here",
		"- one\n- two":                "one two",
		"[docs](https://example.com)": "docs",
		"![alt](https://x/y.png)":     "alt",
		"> quoted":                    "quoted",
		"a\n\nb":                      "a b",
	}
	for in, want := range cases {
		if got := markdownToText(in); got != want {
			t.Errorf("markdownToText(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMarkdownToTextLeavesPlainTextAlone(t *testing.T) {
	const plain = "https://example.com/shared-link"
	if got := markdownToText(plain); got != plain {
		t.Errorf("plain text changed: %q", got)
	}
}

func TestRenderMarkdownStylesBody(t *testing.T) {
	// glamour styles each word separately, so compare the plain text.
	out := plain(renderMarkdown("# Deploy finished\n\nThe **deploy** succeeded:\n\n- one\n- two", 60))
	if strings.Contains(out, "**") || strings.Contains(out, "# Deploy") {
		t.Errorf("markdown syntax leaked into the render:\n%s", out)
	}
	if !strings.Contains(out, "Deploy finished") || !strings.Contains(out, "one") {
		t.Errorf("render lost content:\n%s", out)
	}
}

func TestDetailRendersMarkdownBody(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{
		Broker:  "default",
		Topic:   "beetty/share",
		Payload: envPayload("beetty-other", "# Ship it\n\n**done** with `tests`"),
		At:      m.Now(),
	})

	// Wide layout shows the detail pane next to the list.
	view := plain(m.View())
	if strings.Contains(view, "**done**") || strings.Contains(view, "`tests`") {
		t.Errorf("raw markdown in the detail pane:\n%s", view)
	}
	if !strings.Contains(view, "Ship it") {
		t.Errorf("rendered heading missing:\n%s", view)
	}

	// Narrow layout: open the message explicitly.
	narrow := mustUpdate(t, m, tea.WindowSizeMsg{Width: 70, Height: 24})
	narrow = mustUpdate(t, narrow, tea.KeyMsg{Type: tea.KeyEnter})
	view = plain(narrow.View())
	if strings.Contains(view, "**done**") {
		t.Errorf("raw markdown in the narrow detail view:\n%s", view)
	}
	if !strings.Contains(view, "done") {
		t.Errorf("body missing in the narrow detail view:\n%s", view)
	}
}

func TestWideLayoutIsSplitAndNarrowIsNot(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "wide body"), At: m.Now()})

	wide := plain(m.View())
	listAt := strings.Index(wide, "TODAY")
	detailAt := strings.Index(wide, "TOPIC")
	if listAt < 0 || detailAt < 0 || detailAt < listAt {
		t.Fatalf("wide view should show list then detail:\n%s", wide)
	}
	// The panes are separated by a vertical rule.
	if !strings.Contains(wide, " │ ") {
		t.Errorf("wide view should separate list and detail:\n%s", wide)
	}

	narrow := mustUpdate(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if strings.Contains(plain(narrow.View()), "TOPIC") {
		t.Error("narrow view should not show the detail pane unopened")
	}
}

func TestWideThreshold(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "body"), At: m.Now()})

	for _, c := range []struct {
		width int
		split bool
	}{{99, false}, {100, true}, {160, true}} {
		sized := mustUpdate(t, m, tea.WindowSizeMsg{Width: c.width, Height: 40})
		view := plain(sized.View())
		if got := strings.Contains(view, "TOPIC"); got != c.split {
			t.Errorf("width %d: split = %v, want %v", c.width, got, c.split)
		}
	}
}

func TestRenderMarkdownKeepsAngleBracketText(t *testing.T) {
	cases := []struct{ name, body, want, notWant string }{
		{"tag-like text", "Deploy finished <ok> & tagged", "Deploy finished <ok> & tagged", ""},
		{"comparison", "a <b and c> d", "a <b and c> d", ""},
		{"inline code", "run `x <y>` now", "x <y>", `\<`},
		{"fenced code", "```\n<div>hi</div>\n```", "<div>hi</div>", `\<`},
		{"autolink", "see <https://example.com/a>", "https://example.com/a", "<https"},
		{"indented code", "text\n\n    <x> = 1", "<x> = 1", `\<`},
		{"existing escape", `already \<escaped>`, "already <escaped>", `\<`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := plain(renderMarkdown(tc.body, 80))
			if !strings.Contains(out, tc.want) {
				t.Errorf("want %q in %q", tc.want, out)
			}
			if tc.notWant != "" && strings.Contains(out, tc.notWant) {
				t.Errorf("did not want %q in %q", tc.notWant, out)
			}
		})
	}
}
