package feed

import (
	"testing"
	"time"
)

func TestRenderTemplateFilters(t *testing.T) {
	payload := map[string]any{"kind": "finished", "n": float64(3), "empty": ""}

	cases := []struct{ tmpl, want string }{
		{`{{kind}}`, "finished"},
		{`{{kind | upper}}`, "FINISHED"},
		{`{{kind | lower}}`, "finished"},
		{`{{kind | truncate(4)}}`, "fini…"},
		{`{{empty | default("none")}}`, "none"},
		{`{{kind}} ({{n}})`, "finished (3)"},
		{`no expressions`, "no expressions"},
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

func TestRenderTemplateErrors(t *testing.T) {
	if _, err := RenderTemplate("{{kind", map[string]any{}); err == nil {
		t.Error("expected an error for an unclosed expression")
	}
	if _, err := RenderTemplate("{{kind | nope}}", map[string]any{"kind": "x"}); err == nil {
		t.Error("expected an error for an unknown filter")
	}
	if _, err := RenderTemplate("{{kind | truncate(x)}}", map[string]any{"kind": "x"}); err == nil {
		t.Error("expected an error for a bad truncate length")
	}
}

func TestRenderTemplateJSONFilter(t *testing.T) {
	got, err := RenderTemplate(`{{detail | json}}`, map[string]any{
		"detail": map[string]any{"reason": "user"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != `{"reason":"user"}` {
		t.Errorf("json filter = %q", got)
	}
}

func TestStoreOrderingDedupeAndLimit(t *testing.T) {
	store := NewStore(2)
	now := time.Now()
	window := 5 * time.Second

	if _, ok := store.Add(Message{ID: "a", ReceivedAt: now}, window); !ok {
		t.Fatal("first add should be new")
	}
	if _, ok := store.Add(Message{ID: "a", ReceivedAt: now}, window); ok {
		t.Error("duplicate id should be ignored")
	}
	store.Add(Message{ID: "b", ReceivedAt: now.Add(time.Second)}, window)
	store.Add(Message{ID: "c", ReceivedAt: now.Add(2 * time.Second)}, window)

	visible := store.Visible()
	if len(visible) != 2 {
		t.Fatalf("visible = %d, want limit 2", len(visible))
	}
	if visible[0].ID != "c" {
		t.Errorf("newest first, got %q", visible[0].ID)
	}
}

func TestStoreDismissRestoreAndFilter(t *testing.T) {
	store := NewStore(10)
	now := time.Now()
	store.Add(Message{ID: "a", Title: "Alpha", Body: "one", Topic: "beetty/share", TopicLabel: "Share", ReceivedAt: now}, 0)
	store.Add(Message{ID: "b", Title: "Beta", Body: "two", Topic: "opencode/x", TopicLabel: "Ops", ReceivedAt: now}, 0)

	if got := store.Filter("alpha", ""); len(got) != 1 || got[0].ID != "a" {
		t.Errorf("text filter = %v", got)
	}
	if got := store.Filter("", "Ops"); len(got) != 1 || got[0].ID != "b" {
		t.Errorf("topic filter = %v", got)
	}

	if !store.MarkRead("a") {
		t.Error("markRead should change the message")
	}
	if store.MarkRead("a") {
		t.Error("marking read twice should report no change")
	}
	if got, _ := store.Find("a"); !got.Read {
		t.Error("message should be read")
	}
	if store.UnreadIn("Share") {
		t.Error("a read message should leave no unread flag")
	}
	if !store.UnreadIn("Ops") {
		t.Error("the other topic should still be flagged")
	}

	if !store.Dismiss("a") {
		t.Error("dismiss should change the message")
	}
	if store.Dismiss("a") {
		t.Error("dismissing twice should report no change")
	}
	if len(store.Visible()) != 1 {
		t.Error("dismissed message should be hidden")
	}
	if !store.Restore("a") {
		t.Error("restore should change the message")
	}
	if len(store.Visible()) != 2 {
		t.Error("restored message should be visible")
	}

	ids := store.DismissAll("")
	if len(ids) != 2 {
		t.Errorf("dismissAll ids = %v", ids)
	}
	if len(store.Visible()) != 0 {
		t.Error("dismissAll should hide everything")
	}
	store.RestoreAll(ids)
	if len(store.Visible()) != 2 {
		t.Error("restoreAll should bring everything back")
	}

	if got := store.DismissAll("Ops"); len(got) != 1 || got[0] != "b" {
		t.Errorf("topic-scoped dismissAll ids = %v", got)
	}
	if visible := store.Visible(); len(visible) != 1 || visible[0].ID != "a" {
		t.Errorf("topic-scoped dismissAll should keep the other topic, got %v", visible)
	}
}

func TestStoreForgetsExpiredDedupe(t *testing.T) {
	store := NewStore(10)
	now := time.Now()
	store.Add(Message{ID: "a", ReceivedAt: now}, time.Second)

	store.ForgetExpiredDedupe(now.Add(2 * time.Second))
	if _, ok := store.Add(Message{ID: "a", ReceivedAt: now.Add(2 * time.Second)}, time.Second); !ok {
		t.Error("id should be accepted again once its window expired")
	}
}
