package ui

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
)

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m")

func plain(s string) string { return ansi.ReplaceAllString(s, "") }

func testConfig() config.Config {
	return config.Config{
		ClientID: "beetty-me",
		Brokers:  []config.Broker{{ID: "default", Name: "Default", URL: "mqtt://localhost:1883", KeepAliveSecs: 60}},
		Topics: []config.Topic{
			{ID: "share", Name: "Shared links", Broker: "default", Filter: "beetty/share", Notify: true, QoS: 1},
			{ID: "ops", Name: "Ops", Broker: "default", Filter: "opencode/#", QoS: 1},
		},
	}
}

func newTestModel(t *testing.T) Model {
	t.Helper()
	m := New(testConfig(), nil)
	m.Bell = &bytes.Buffer{}
	now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.Local)
	m.Now = func() time.Time { return now }
	m = mustUpdate(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m = mustUpdate(t, m, StateMsg{Broker: "default", State: mqtt.StateConnected})
	return m
}

func mustUpdate(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	next, _ := m.Update(msg)
	return next.(Model)
}

func send(t *testing.T, m Model, event mqtt.Event) Model {
	t.Helper()
	return mustUpdate(t, m, EventMsg{Event: event})
}

func key(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func envPayload(clientID, text string) string {
	return `{"clientId":"` + clientID + `","message":"` + text + `"}`
}

func TestIncomingMessagesRender(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("beetty-other", "hello from bob"), At: m.Now()})

	view := plain(m.View())
	for _, want := range []string{"beetty", "Connected", "Shared links", "TODAY", "hello from bob", "TOPIC"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q\n%s", want, view)
		}
	}
}

func TestAlertOnlyForNotifyTopicsFromOthers(t *testing.T) {
	cases := []struct {
		name     string
		event    mqtt.Event
		wantBell bool
	}{
		{
			name:     "other client on notify topic",
			event:    mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("beetty-other", "hi")},
			wantBell: true,
		},
		{
			name:     "own loopback",
			event:    mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("beetty-me", "hi")},
			wantBell: false,
		},
		{
			name:     "topic without notify",
			event:    mqtt.Event{Broker: "default", Topic: "opencode/finished", Payload: `{"kind":"finished"}`},
			wantBell: false,
		},
		{
			name:     "retained message",
			event:    mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("beetty-other", "hi"), Retained: true},
			wantBell: false,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := newTestModel(t)
			buf := m.Bell.(*bytes.Buffer)
			var notifications []string
			m.Notify = func(title, body string) {
				notifications = append(notifications, title+"|"+body)
			}
			c.event.At = m.Now()
			next, cmd := m.Update(EventMsg{Event: c.event})
			m = next.(Model)
			if cmd != nil {
				cmd()
			}
			gotBell := buf.Len() > 0
			if gotBell != c.wantBell {
				t.Errorf("bell = %v, want %v", gotBell, c.wantBell)
			}
			gotNotify := len(notifications) > 0
			if gotNotify != c.wantBell {
				t.Errorf("notification = %v, want %v", gotNotify, c.wantBell)
			}
			if c.wantBell && notifications[0] != "Shared links|hi" {
				t.Errorf("notification = %q, want %q", notifications[0], "Shared links|hi")
			}
		})
	}
}

func TestOwnLoopbackIsStoredButSilent(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("beetty-me", "my own message"), At: m.Now()})

	if len(m.visible()) != 1 {
		t.Fatalf("own message should still be listed, have %d", len(m.visible()))
	}
	message, _ := m.Selected()
	if !message.Own {
		t.Error("own flag should be set")
	}
	if !strings.Contains(plain(m.View()), "my own message") {
		t.Error("own message body should be visible")
	}
}

func TestNavigationAndDetail(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("beetty-other", "first"), At: m.Now()})
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "opencode/finished", Payload: `{"kind":"finished","title":"Second"}`, At: m.Now().Add(time.Second)})

	if len(m.visible()) != 2 {
		t.Fatalf("messages = %d", len(m.visible()))
	}
	if got, _ := m.Selected(); got.Title != "Second" {
		t.Errorf("newest should be selected first, got %q", got.Title)
	}

	m = mustUpdate(t, m, key("j"))
	if got, _ := m.Selected(); got.Title != "Shared links" && got.Title != "first" {
		t.Errorf("cursor did not move: %q", got.Title)
	}
	m = mustUpdate(t, m, key("j"))
	if m.cursor != 1 {
		t.Errorf("cursor should clamp at the end, got %d", m.cursor)
	}

	m = mustUpdate(t, m, key("k"))
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.detail {
		t.Error("enter should open the detail view")
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.detail {
		t.Error("esc should leave the detail view")
	}
}

func TestDismissAndUndo(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("beetty-other", "dismiss me"), At: m.Now()})

	m = mustUpdate(t, m, key("d"))
	if len(m.visible()) != 0 {
		t.Fatal("d should dismiss the selected message")
	}
	if !strings.Contains(plain(m.View()), "Message dismissed") {
		t.Error("footer should offer the undo")
	}

	m = mustUpdate(t, m, key("u"))
	if len(m.visible()) != 1 {
		t.Error("u should restore the dismissed message")
	}
	if strings.Contains(plain(m.View()), "Message dismissed") {
		t.Error("undo prompt should clear after undoing")
	}
}

func TestUndoPromptClearsAfterTimeout(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "timed"), At: m.Now()})
	dismissed, _ := m.Selected()

	next, cmd := m.Update(key("d"))
	m = next.(Model)
	if cmd == nil {
		t.Fatal("dismiss should schedule the undo timeout")
	}
	if !strings.Contains(plain(m.View()), "Message dismissed") {
		t.Fatal("prompt should appear immediately")
	}

	// The timeout carrying the same ids clears the prompt.
	m = mustUpdate(t, m, undoTimeoutMsg{ids: []string{dismissed.ID}})
	if strings.Contains(plain(m.View()), "Message dismissed") {
		t.Error("prompt should disappear after the window")
	}
	if len(m.undoIDs) != 0 {
		t.Error("undo ids should be cleared")
	}
	// The message stays dismissed; only u restores it, and it can no longer.
	if len(m.visible()) != 0 {
		t.Error("message should remain dismissed")
	}
	m = mustUpdate(t, m, key("u"))
	if len(m.visible()) != 0 {
		t.Error("undo after the window should do nothing")
	}
}

func TestUndoTimeoutCmdActuallyFires(t *testing.T) {
	previous := undoWindow
	undoWindow = 10 * time.Millisecond
	t.Cleanup(func() { undoWindow = previous })

	msg := undoTimeoutCmd([]string{"a", "b"})()
	timeout, ok := msg.(undoTimeoutMsg)
	if !ok {
		t.Fatalf("command returned %T", msg)
	}
	if len(timeout.ids) != 2 || timeout.ids[0] != "a" {
		t.Errorf("ids = %v", timeout.ids)
	}
}

func TestStaleTimeoutKeepsNewerPrompt(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "first"), At: m.Now()})
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("b", "second"), At: m.Now()})

	next, _ := m.Update(key("d"))
	m = next.(Model)
	stale := m.undoIDs[0]

	next, _ = m.Update(key("d"))
	m = next.(Model)
	if m.undoIDs[0] == stale {
		t.Fatal("expected a different message to be dismissed")
	}

	// The first dismissal's timeout must not clear the newer prompt.
	m = mustUpdate(t, m, undoTimeoutMsg{ids: []string{stale}})
	if !strings.Contains(plain(m.View()), "Message dismissed") {
		t.Error("stale timeout cleared the current prompt")
	}
}

func TestDismissAllAndUndo(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "one"), At: m.Now()})
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("b", "two"), At: m.Now()})

	m = mustUpdate(t, m, key("D"))
	if len(m.visible()) != 0 {
		t.Fatal("D should dismiss everything")
	}
	if !strings.Contains(plain(m.View()), "2 messages dismissed") {
		t.Errorf("footer should report the count:\n%s", plain(m.View()))
	}
	m = mustUpdate(t, m, key("u"))
	if len(m.visible()) != 2 {
		t.Error("u should restore both")
	}
}

func TestFilterInput(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "alpha"), At: m.Now()})
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "opencode/finished", Payload: `{"title":"beta"}`, At: m.Now()})

	m = mustUpdate(t, m, key("/"))
	if !m.filtering {
		t.Fatal("/ should start filtering")
	}
	for _, r := range "beta" {
		m = mustUpdate(t, m, key(string(r)))
	}
	if got := m.visible(); len(got) != 1 {
		t.Errorf("filter should narrow to one message, got %d", len(got))
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.filter != "" || m.filtering {
		t.Error("esc should clear and leave the filter")
	}
}

func TestFilterAcceptsPastedText(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "alpha"), At: m.Now()})
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "opencode/finished", Payload: `{"title":"beta"}`, At: m.Now()})

	m = mustUpdate(t, m, key("/"))
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("beta")})
	m = next.(Model)
	if m.filter != "beta" {
		t.Errorf("pasted filter = %q", m.filter)
	}
	if len(m.visible()) != 1 {
		t.Errorf("filter should narrow to one message, got %d", len(m.visible()))
	}
}

func TestHelpPanelShowsGroupedKeys(t *testing.T) {
	m := newTestModel(t)
	m = mustUpdate(t, m, key("?"))
	if !m.help {
		t.Fatal("? should open the key panel")
	}
	view := plain(m.View())
	for _, want := range []string{"Keys", "FEED", "SCREENS", "CONFIGURATION", "dismiss", "restart", "quit"} {
		if !strings.Contains(view, want) {
			t.Errorf("help panel missing %q\n%s", want, view)
		}
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.help {
		t.Error("esc should close the help panel")
	}
}

func TestDetailFooterMentionsBack(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "hello"), At: m.Now()})
	narrow := mustUpdate(t, m, tea.WindowSizeMsg{Width: 70, Height: 24})
	narrow = mustUpdate(t, narrow, tea.KeyMsg{Type: tea.KeyEnter})
	view := plain(narrow.View())
	if !strings.Contains(view, "esc back") {
		t.Errorf("detail footer should offer esc back:\n%s", view)
	}
}

func TestQuit(t *testing.T) {
	m := newTestModel(t)
	_, cmd := m.Update(key("q"))
	if cmd == nil {
		t.Fatal("q should quit")
	}
	if msg := cmd(); msg == nil {
		t.Error("quit command should produce a message")
	}
}

func TestTwoPaneLayoutWideAndNarrow(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "wide layout body"), At: m.Now()})

	wide := plain(m.View())
	if !strings.Contains(wide, "TOPIC") {
		t.Error("wide terminals should show the detail pane next to the list")
	}

	narrow := mustUpdate(t, m, tea.WindowSizeMsg{Width: 70, Height: 24})
	if strings.Contains(plain(narrow.View()), "TOPIC") {
		t.Error("narrow terminals should show only the list until a message is opened")
	}

	for _, line := range strings.Split(plain(narrow.View()), "\n") {
		if lipgloss.Width(line) > 70 {
			t.Errorf("line wider than the terminal (%d): %q", lipgloss.Width(line), line)
		}
	}
}

func TestPayloadPanelOnlyWhenTopicOptsIn(t *testing.T) {
	optIn := testConfig()
	optIn.Topics[0].ShowRawPayload = true
	m := New(optIn, nil)
	m.Now = func() time.Time { return time.Date(2026, 11, 14, 12, 0, 0, 0, time.Local) }
	m = mustUpdate(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "payload body"), At: m.Now()})
	m = mustUpdate(t, m, key("p"))
	if !strings.Contains(plain(m.View()), "RAW PAYLOAD") {
		t.Error("p should reveal the raw payload when the topic opts in")
	}
}
