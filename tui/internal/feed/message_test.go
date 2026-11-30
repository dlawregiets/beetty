package feed

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/dlawregiets/beetty/tui/internal/config"
)

func strPtr(s string) *string { return &s }

func TestParseEnvelope(t *testing.T) {
	env, ok := ParseEnvelope(`{"clientId":"beetty-a","message":"https://example.com"}`)
	if !ok || env.ClientID != "beetty-a" || env.Message != "https://example.com" {
		t.Fatalf("env = %+v ok=%v", env, ok)
	}

	for _, payload := range []string{
		`just text`,
		`{"message":"hi"}`,
		`{"clientId":"","message":"hi"}`,
		`{"clientId":"beetty-a"}`,
		`{"clientId":"beetty-a","message":42}`,
		`[1,2]`,
	} {
		if _, ok := ParseEnvelope(payload); ok {
			t.Errorf("ParseEnvelope(%q) accepted a non-envelope", payload)
		}
	}
}

func TestIsOwn(t *testing.T) {
	if !IsOwn("beetty-a", "beetty-a") {
		t.Error("same id should be own")
	}
	if IsOwn("beetty-a", "beetty-b") || IsOwn("", "beetty-a") || IsOwn("  ", "beetty-a") || IsOwn("beetty-a", "") {
		t.Error("mismatched or blank ids must not count as own")
	}
}

func TestValueAndValueString(t *testing.T) {
	var payload any
	if err := json.Unmarshal([]byte(`{"detail":{"fields":[{"key":"runner"}],"n":7,"ok":true}}`), &payload); err != nil {
		t.Fatal(err)
	}
	if got, _ := ValueString(payload, "detail.fields[0].key"); got != "runner" {
		t.Errorf("path lookup = %q", got)
	}
	if got, _ := ValueString(payload, "detail.n"); got != "7" {
		t.Errorf("number = %q", got)
	}
	if got, _ := ValueString(payload, "detail.ok"); got != "true" {
		t.Errorf("bool = %q", got)
	}
	if _, ok := ValueString(payload, "detail.missing"); ok {
		t.Error("missing path should not resolve")
	}
}

func TestDedupeKeyUsesIDThenHashWindow(t *testing.T) {
	topic := config.Topic{DedupeIDPath: "id", DedupeWindowSecs: 5}
	now := time.Unix(1_700_000_000, 0)
	content := map[string]any{"id": "evt_1"}

	if got := DedupeKey(topic, "beetty/share", "payload", content, now); got != "id:beetty/share:evt_1" {
		t.Errorf("id key = %q", got)
	}

	noID := DedupeKey(config.Topic{DedupeIDPath: "id", DedupeWindowSecs: 5}, "t", "same", map[string]any{}, now)
	again := DedupeKey(config.Topic{DedupeIDPath: "id", DedupeWindowSecs: 5}, "t", "same", map[string]any{}, now.Add(time.Second))
	if noID != again {
		t.Error("same payload inside the window should share a key")
	}
	later := DedupeKey(config.Topic{DedupeIDPath: "id", DedupeWindowSecs: 5}, "t", "same", map[string]any{}, now.Add(10*time.Second))
	if noID == later {
		t.Error("same payload in a later bucket should get a new key")
	}
}

func TestBuildUnwrapsEnvelopesAndMarksOwn(t *testing.T) {
	topic := config.Topic{Name: "Shared links", Filter: "beetty/share"}
	now := time.Unix(1_700_000_000, 0)
	payload := `{"clientId":"beetty-me","message":"hello from another device"}`

	message := Build(topic, "beetty/share", payload, false, "beetty-me", now)
	if message.Body != "hello from another device" {
		t.Errorf("body = %q, want the envelope text", message.Body)
	}
	if message.TopicLabel != "Shared links" {
		t.Errorf("label = %q", message.TopicLabel)
	}
	if !message.Own {
		t.Error("envelope from our own client id should be marked own")
	}
	if message.RawPayload != payload {
		t.Error("raw payload should be preserved")
	}

	other := Build(topic, "beetty/share", payload, false, "beetty-other", now)
	if other.Own {
		t.Error("another client's envelope must not be marked own")
	}
}

func TestBuildAppliesTemplatesAndJSONFallbacks(t *testing.T) {
	topic := config.Topic{
		Name:          "OpenCode",
		TemplateTitle: strPtr(`{{kind | upper}}: {{sessionTitle}}`),
		TemplateBody:  strPtr(`{{detail.message | default("no detail")}}`),
	}
	payload := `{"kind":"finished","sessionTitle":"Refactor auth","detail":{"message":"All done"}}`
	message := Build(topic, "opencode/finished", payload, false, "", time.Now())

	if message.Title != "FINISHED: Refactor auth" {
		t.Errorf("title = %q", message.Title)
	}
	if message.Body != "All done" {
		t.Errorf("body = %q", message.Body)
	}

	fallback := Build(config.Topic{Name: "X"}, "t", `{"title":"Hi","body":"There"}`, false, "", time.Now())
	if fallback.Title != "Hi" || fallback.Body != "There" {
		t.Errorf("json fallback = %q / %q", fallback.Title, fallback.Body)
	}

	plain := Build(config.Topic{Name: "X"}, "t", "just text", false, "", time.Now())
	if plain.Body != "just text" {
		t.Errorf("plain body = %q", plain.Body)
	}
}

func TestShouldNotify(t *testing.T) {
	notify := config.Topic{Notify: true}
	if !ShouldNotify(notify, false, false) {
		t.Error("opted-in live message from another client should ring")
	}
	if ShouldNotify(notify, true, false) {
		t.Error("retained messages must stay silent")
	}
	if ShouldNotify(notify, false, true) {
		t.Error("our own loopback must stay silent")
	}
	if ShouldNotify(config.Topic{Notify: false}, false, false) {
		t.Error("topics without notify must stay silent")
	}
}

func TestDayLabel(t *testing.T) {
	now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.Local)
	cases := []struct {
		at   time.Time
		want string
	}{
		{time.Date(2026, 11, 14, 1, 0, 0, 0, time.Local), "TODAY"},
		{time.Date(2026, 11, 13, 23, 0, 0, 0, time.Local), "YESTERDAY"},
		{time.Date(2026, 11, 9, 0, 0, 0, 0, time.Local), "NOV 9"},
		{time.Date(2025, 11, 9, 0, 0, 0, 0, time.Local), "NOV 9, 2025"},
	}
	for _, c := range cases {
		if got := DayLabel(now, c.at); got != c.want {
			t.Errorf("DayLabel(%s) = %q, want %q", c.at, got, c.want)
		}
	}
}

func TestEncodeEnvelopeRoundTrips(t *testing.T) {
	payload := EncodeEnvelope("beetty-me", "hello \"world\"\nline two")
	if payload != `{"clientId":"beetty-me","message":"hello \"world\"\nline two"}` {
		t.Errorf("payload = %s", payload)
	}
	env, ok := ParseEnvelope(payload)
	if !ok || env.ClientID != "beetty-me" || env.Message != "hello \"world\"\nline two" {
		t.Errorf("round trip = %+v %v", env, ok)
	}
}

func TestBuildDedupesPerBroker(t *testing.T) {
	now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	home := config.Topic{ID: "h", Broker: "home", Filter: "alerts/#", DedupeIDPath: "id", DedupeWindowSecs: 5}
	work := home
	work.ID, work.Broker = "w", "work"
	payload := `{"id":"evt_1","title":"Door"}`

	a := Build(home, "alerts/door", payload, false, "me", now)
	b := Build(work, "alerts/door", payload, false, "me", now)
	if a.ID == b.ID {
		t.Fatalf("the same message on two brokers shares a dedupe key %q", a.ID)
	}
	if !strings.Contains(a.ID, "home") || !strings.HasSuffix(a.ID, DedupeKey(home, "alerts/door", payload, map[string]any{"id": "evt_1"}, now)) {
		t.Errorf("key %q should name the broker and keep the client's dedupe key", a.ID)
	}

	store := NewStore(10)
	if _, isNew := store.Add(a, 5*time.Second); !isNew {
		t.Fatal("first message should be new")
	}
	if _, isNew := store.Add(b, 5*time.Second); !isNew {
		t.Error("the same message from another broker should not be deduped")
	}
	if _, isNew := store.Add(Build(home, "alerts/door", payload, false, "me", now), 5*time.Second); isNew {
		t.Error("a repeat on the same broker should still be deduped")
	}
}
