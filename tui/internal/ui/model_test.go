package ui

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
)

var ansiRE = regexp.MustCompile("\x1b\\[[0-9;]*m")

func plain(s string) string { return ansiRE.ReplaceAllString(s, "") }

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

func key(s string) tea.KeyPressMsg {
	return tea.KeyPressMsg{Text: s}
}

// special builds a key press of a named key, such as enter or tab. Space
// carries its text, as the terminal decoder sends it.
func special(code rune) tea.KeyPressMsg {
	key := tea.KeyPressMsg{Code: code}
	if code == tea.KeySpace {
		key.Text = " "
	}
	return key
}

// ctrl builds a control-key press, such as ctrl+s.
func ctrl(key rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: key, Mod: tea.ModCtrl}
}

func envPayload(clientID, text string) string {
	return `{"clientId":"` + clientID + `","message":"` + text + `"}`
}

func TestIncomingMessagesRender(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("beetty-other", "hello from bob"), At: m.Now()})

	view := plain(m.view())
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
	if !strings.Contains(plain(m.view()), "my own message") {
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
	m = mustUpdate(t, m, special(tea.KeyEnter))
	if !m.detail {
		t.Error("enter should open the detail view")
	}
	m = mustUpdate(t, m, special(tea.KeyEsc))
	if m.detail {
		t.Error("esc should leave the detail view")
	}
}

func TestListScrollsToKeepTheSelectedRowVisible(t *testing.T) {
	m := mustUpdate(t, newTestModel(t), tea.WindowSizeMsg{Width: 80, Height: 12})
	for i := range 30 {
		m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("beetty-other", fmt.Sprintf("message %02d", i)), At: m.Now()})
	}

	m = mustUpdate(t, m, key("G"))
	selected, ok := m.Selected()
	if !ok {
		t.Fatal("G should select the last message")
	}
	title, _ := rowText(selected)
	view := plain(m.view())
	if !strings.Contains(view, title) {
		t.Errorf("the selected row %q must stay on screen:\n%s", title, view)
	}
	first, _ := rowText(m.visible()[0])
	if strings.Contains(view, first) {
		t.Errorf("the list should have scrolled the first row %q off screen:\n%s", first, view)
	}
}

func TestDismissAndUndo(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("beetty-other", "dismiss me"), At: m.Now()})

	m = mustUpdate(t, m, key("d"))
	if len(m.visible()) != 0 {
		t.Fatal("d should dismiss the selected message")
	}
	if !strings.Contains(plain(m.view()), "Message dismissed") {
		t.Error("footer should offer the undo")
	}

	m = mustUpdate(t, m, key("u"))
	if len(m.visible()) != 1 {
		t.Error("u should restore the dismissed message")
	}
	if strings.Contains(plain(m.view()), "Message dismissed") {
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
	if !strings.Contains(plain(m.view()), "Message dismissed") {
		t.Fatal("prompt should appear immediately")
	}

	// The timeout carrying the same ids clears the prompt.
	m = mustUpdate(t, m, undoTimeoutMsg{ids: []string{dismissed.ID}})
	if strings.Contains(plain(m.view()), "Message dismissed") {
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
	if !strings.Contains(plain(m.view()), "Message dismissed") {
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
	if !strings.Contains(plain(m.view()), "2 messages dismissed") {
		t.Errorf("footer should report the count:\n%s", plain(m.view()))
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
	m = mustUpdate(t, m, special(tea.KeyEsc))
	if m.filter != "" || m.filtering {
		t.Error("esc should clear and leave the filter")
	}
}

func TestFilterAcceptsPastedText(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "alpha"), At: m.Now()})
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "opencode/finished", Payload: `{"title":"beta"}`, At: m.Now()})

	m = mustUpdate(t, m, key("/"))
	next, _ := m.Update(key("beta"))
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
	view := plain(m.view())
	for _, want := range []string{"Keys", "FEED", "SCREENS", "CONFIGURATION", "dismiss", "restart", "quit"} {
		if !strings.Contains(view, want) {
			t.Errorf("help panel missing %q\n%s", want, view)
		}
	}
	m = mustUpdate(t, m, special(tea.KeyEsc))
	if m.help {
		t.Error("esc should close the help panel")
	}
}

func TestDetailFooterMentionsBack(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "hello"), At: m.Now()})
	narrow := mustUpdate(t, m, tea.WindowSizeMsg{Width: 70, Height: 24})
	narrow = mustUpdate(t, narrow, special(tea.KeyEnter))
	view := plain(narrow.view())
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

	wide := plain(m.view())
	if !strings.Contains(wide, "TOPIC") {
		t.Error("wide terminals should show the detail pane next to the list")
	}

	narrow := mustUpdate(t, m, tea.WindowSizeMsg{Width: 70, Height: 24})
	if strings.Contains(plain(narrow.view()), "TOPIC") {
		t.Error("narrow terminals should show only the list until a message is opened")
	}

	for line := range strings.SplitSeq(plain(narrow.view()), "\n") {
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
	if !strings.Contains(plain(m.view()), "RAW PAYLOAD") {
		t.Error("p should reveal the raw payload when the topic opts in")
	}
}

func TestTabCyclesTopicViews(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "one"), At: m.Now()})
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "opencode/finished", Payload: envPayload("b", "two"), At: m.Now()})

	tab := special(tea.KeyTab)
	backTab := tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}

	m = mustUpdate(t, m, tab)
	if m.topicView != "Shared links" || len(m.visible()) != 1 {
		t.Fatalf("first tab = %q with %d messages", m.topicView, len(m.visible()))
	}
	m = mustUpdate(t, m, tab)
	if m.topicView != "Ops" || len(m.visible()) != 1 {
		t.Fatalf("second tab = %q with %d messages", m.topicView, len(m.visible()))
	}
	view := plain(m.view())
	// The topic bar sits above the list, with the viewed chip highlighted.
	if !strings.Contains(view, "All") || !strings.Contains(view, "Ops") {
		t.Errorf("topic bar should list every view:\n%s", view)
	}
	if strings.Index(view, "All") > strings.Index(view, "TODAY") {
		t.Errorf("topic bar should be above the message list:\n%s", view)
	}
	m = mustUpdate(t, m, tab)
	if m.topicView != "" || len(m.visible()) != 2 {
		t.Fatalf("third tab should show all topics, got %q with %d", m.topicView, len(m.visible()))
	}
	m = mustUpdate(t, m, backTab)
	if m.topicView != "Ops" {
		t.Errorf("shift+tab should step back, got %q", m.topicView)
	}
}

func TestDismissAllInTopicViewKeepsOtherTopics(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "one"), At: m.Now()})
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "opencode/finished", Payload: envPayload("b", "two"), At: m.Now()})

	m = mustUpdate(t, m, special(tea.KeyTab))
	m = mustUpdate(t, m, key("D"))
	if len(m.visible()) != 0 {
		t.Fatalf("D should dismiss the viewed topic, %d left", len(m.visible()))
	}
	m = mustUpdate(t, m, special(tea.KeyTab))
	// Back at "all topics": the other topic's message is still there.
	if m.topicView != "Ops" {
		t.Fatalf("topic view = %q", m.topicView)
	}
	m = mustUpdate(t, m, special(tea.KeyTab))
	if len(m.visible()) != 1 {
		t.Fatalf("other topic should survive, %d messages", len(m.visible()))
	}
}

func TestTopicBarShowsWithEmptyViewAndSingleTopic(t *testing.T) {
	m := newTestModel(t)
	// Nothing received yet: the bar still names the topics.
	view := plain(m.view())
	if !strings.Contains(view, "All") || !strings.Contains(view, "Shared links") || !strings.Contains(view, "Ops") {
		t.Errorf("topic bar should always be visible:\n%s", view)
	}

	// A viewed topic with no messages keeps the bar too.
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "one"), At: m.Now()})
	m = mustUpdate(t, m, special(tea.KeyTab))
	m = mustUpdate(t, m, special(tea.KeyTab))
	if m.topicView != "Ops" {
		t.Fatalf("topic view = %q", m.topicView)
	}
	view = plain(m.view())
	if !strings.Contains(view, "No messages in Ops") || !strings.Contains(view, "Shared links") {
		t.Errorf("empty view should keep the topic bar:\n%s", view)
	}

	// One topic is enough to show the bar.
	single := New(config.Config{Topics: []config.Topic{{ID: "ops", Name: "Ops", Filter: "opencode/#"}}}, nil)
	single.Now = time.Now
	single = mustUpdate(t, single, tea.WindowSizeMsg{Width: 100, Height: 30})
	if !strings.Contains(plain(single.view()), "Ops") {
		t.Errorf("single topic should still show the bar:\n%s", plain(single.view()))
	}
}

func TestReadIndicatorFollowsOpening(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "one"), At: m.Now()})

	// A new message is unread, even with the wide layout's preview pane.
	if message, _ := m.Selected(); message.Read {
		t.Fatal("previewing should not mark a message read")
	}
	if !strings.Contains(plain(m.view()), "● Shared links") {
		t.Errorf("unread row should have a filled circle:\n%s", plain(m.view()))
	}

	m = mustUpdate(t, m, special(tea.KeyEnter))
	if message, _ := m.Selected(); !message.Read {
		t.Fatal("opening should mark the message read")
	}
	m = mustUpdate(t, m, special(tea.KeyEsc))
	view := plain(m.view())
	if !strings.Contains(view, "○ Shared links") {
		t.Errorf("read row should have a hollow circle:\n%s", view)
	}
	if strings.Contains(view, "● Shared links") {
		t.Errorf("read row kept the filled circle:\n%s", view)
	}

	// A newly arrived message stays unread until it is opened, and opening it
	// leaves the earlier one as it was.
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "opencode/finished", Payload: envPayload("b", "two"), At: m.Now().Add(time.Second)})
	read := 0
	for _, message := range m.visible() {
		if message.Read {
			read++
		}
	}
	if read != 1 {
		t.Errorf("read messages before opening = %d, want 1", read)
	}
	m = mustUpdate(t, m, special(tea.KeyEnter))
	read = 0
	for _, message := range m.visible() {
		if message.Read {
			read++
		}
	}
	if read != 2 {
		t.Errorf("read messages after opening = %d, want 2", read)
	}
}

func TestTopicBarMarksTopicsWithUnreadMessages(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "one"), At: m.Now()})
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "opencode/finished", Payload: envPayload("b", "two"), At: m.Now().Add(time.Second)})

	// Viewing one topic: the other one is flagged while it has unread messages.
	m = mustUpdate(t, m, special(tea.KeyTab))
	if m.topicView != "Shared links" {
		t.Fatalf("topic view = %q", m.topicView)
	}
	m = mustUpdate(t, m, special(tea.KeyEnter))
	m = mustUpdate(t, m, special(tea.KeyEsc))
	view := plain(m.view())
	if !strings.Contains(view, "• Ops") {
		t.Errorf("unread topic should be flagged:\n%s", view)
	}
	if strings.Contains(view, "• Shared links") {
		t.Errorf("the viewed topic should not be flagged:\n%s", view)
	}

	// Opening the messages clears the flag.
	m = mustUpdate(t, m, special(tea.KeyTab))
	m = mustUpdate(t, m, special(tea.KeyEnter))
	m = mustUpdate(t, m, special(tea.KeyEsc))
	if view := plain(m.view()); strings.Contains(view, "•") {
		t.Errorf("flags should clear once every message is read:\n%s", view)
	}

	// A dismissal does not leave a dangling flag.
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("c", "three"), At: m.Now().Add(2 * time.Second)})
	m = mustUpdate(t, m, special(tea.KeyTab))
	if view := plain(m.view()); !strings.Contains(view, "• Shared links") {
		t.Errorf("new message should flag its topic:\n%s", view)
	}
	m = mustUpdate(t, m, special(tea.KeyTab))
	m = mustUpdate(t, m, key("D"))
	if view := plain(m.view()); strings.Contains(view, "•") {
		t.Errorf("dismissed messages should not keep the flag:\n%s", view)
	}
}

func TestMovingFocusMarksTheLeftMessageRead(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "one"), At: m.Now()})
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("b", "two"), At: m.Now().Add(time.Second)})

	if got := m.visible(); got[0].Read || got[1].Read {
		t.Fatal("navigating nowhere should leave both unread")
	}
	m = mustUpdate(t, m, special(tea.KeyDown))
	if got := m.visible(); !got[0].Read || got[1].Read {
		t.Errorf("the message focus left should be read: %v %v", got[0].Read, got[1].Read)
	}

	// At the end of the list the cursor cannot move, so nothing is read.
	m = mustUpdate(t, m, special(tea.KeyDown))
	if got := m.visible(); got[1].Read {
		t.Error("a key that does not move focus should not mark anything read")
	}

	m = mustUpdate(t, m, special(tea.KeyUp))
	if got := m.visible(); !got[1].Read || !got[0].Read {
		t.Errorf("moving back up should read the second message: %v %v", got[0].Read, got[1].Read)
	}
	if view := plain(m.view()); strings.Contains(view, "● Shared links") {
		t.Errorf("both rows should be hollow now:\n%s", view)
	}
}
