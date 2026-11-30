package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
)

type published struct {
	broker         string
	topic, payload string
	qos            int
}

func sendConfig() config.Config {
	cfg := testConfig()
	cfg.Topics[0].PublishEnabled = true // beetty/share, publishes to its filter
	cfg.Topics[1].PublishEnabled = true
	cfg.Topics[1].PublishTopic = "opencode/tui"
	cfg.Topics = append(cfg.Topics, config.Topic{ID: "home", Name: "Home", Broker: "default", Filter: "home/#", QoS: 0})
	return cfg
}

// sendModel builds a connected model whose Publish hook records what it sends.
func sendModel(t *testing.T, cfg config.Config, fail error) (Model, *[]published) {
	t.Helper()
	previous := noticeWindow
	noticeWindow = time.Millisecond
	t.Cleanup(func() { noticeWindow = previous })
	sent := &[]published{}
	m := New(cfg, nil)
	m.Bell = nil
	m.Now = newTestModel(t).Now
	m = mustUpdate(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m = mustUpdate(t, m, StateMsg{Broker: "default", State: mqtt.StateConnected})
	m.Publish = func(broker, topic, payload string, qos int) error {
		*sent = append(*sent, published{broker, topic, payload, qos})
		return fail
	}
	return m, sent
}

// run executes a command chain the way Bubble Tea would, feeding each message
// back into the model, and skips timers.
func run(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	for cmd != nil {
		msg := cmd()
		if _, timer := msg.(noticeTimeoutMsg); timer || msg == nil {
			return m
		}
		next, nextCmd := m.Update(msg)
		m, cmd = next.(Model), nextCmd
	}
	return m
}

func press(t *testing.T, m Model, msg tea.KeyMsg) Model {
	t.Helper()
	next, cmd := m.Update(msg)
	return run(t, next.(Model), cmd)
}

func typeInto(t *testing.T, m Model, text string) Model {
	t.Helper()
	return mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})
}

var enter = tea.KeyMsg{Type: tea.KeyEnter}

func TestSendKeyOpensComposeWithSendEnabledTopics(t *testing.T) {
	m, _ := sendModel(t, sendConfig(), nil)
	m = mustUpdate(t, m, key("s"))
	if !m.composing {
		t.Fatal("s should open the send screen")
	}
	view := plain(m.View())
	for _, want := range []string{"Send message", "Shared links", "Ops", "Publishes to: beetty/share"} {
		if !strings.Contains(view, want) {
			t.Errorf("send screen missing %q\n%s", want, view)
		}
	}
	if strings.Contains(view, "Home") {
		t.Errorf("topics without sending enabled should not be offered\n%s", view)
	}
	lines := viewLines(m)
	if !strings.HasPrefix(strings.TrimSpace(lines[len(lines)-1]), "SEND") {
		t.Errorf("status bar should name the send screen: %q", lines[len(lines)-1])
	}
}

func TestSendPublishesAnEnvelopeToTheEffectiveTopic(t *testing.T) {
	m, sent := sendModel(t, sendConfig(), nil)
	m = mustUpdate(t, m, key("s"))
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab}) // second topic: Ops
	if !strings.Contains(plain(m.View()), "Publishes to: opencode/tui") {
		t.Fatalf("tab should select the next topic\n%s", plain(m.View()))
	}
	m = typeInto(t, m, "deploy")
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")})
	m = typeInto(t, m, "done")
	m = press(t, m, enter)

	if len(*sent) != 1 {
		t.Fatalf("published %d messages, want 1", len(*sent))
	}
	got := (*sent)[0]
	want := published{"default", "opencode/tui", `{"clientId":"beetty-me","message":"deploy done"}`, 1}
	if got != want {
		t.Errorf("published %+v, want %+v", got, want)
	}
	if m.composing {
		t.Error("a successful send should close the send screen")
	}
	if footer := viewLines(m)[39]; !strings.Contains(footer, "Sent to opencode/tui") {
		t.Errorf("footer should confirm the send: %q", footer)
	}
}

func TestSendNoticeClearsAfterTimeout(t *testing.T) {
	m, _ := sendModel(t, sendConfig(), nil)
	m = mustUpdate(t, m, key("s"))
	m = typeInto(t, m, "hi")
	m = press(t, m, enter)
	m = mustUpdate(t, m, noticeTimeoutMsg{seq: m.noticeSeq})
	if m.notice != "" {
		t.Errorf("notice should clear, got %q", m.notice)
	}
}

func TestSendValidation(t *testing.T) {
	wildcard := sendConfig()
	wildcard.Topics[1].PublishTopic = "opencode/+"
	mismatch := sendConfig()
	mismatch.Topics[1].PublishTopic = "elsewhere/tui"

	cases := []struct {
		name    string
		cfg     config.Config
		tabs    int
		text    string
		state   mqtt.State
		wantErr string
	}{
		{"empty", sendConfig(), 0, "  ", mqtt.StateConnected, "Message is empty"},
		{"wildcard", wildcard, 1, "x", mqtt.StateConnected, "Publish topic must be concrete (no + or #)"},
		{"mismatch", mismatch, 1, "x", mqtt.StateConnected, "Publish topic does not match the subscription filter"},
		{"offline", sendConfig(), 0, "x", mqtt.StateReconnecting, "Not connected to Default"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, sent := sendModel(t, tc.cfg, nil)
			m = mustUpdate(t, m, StateMsg{Broker: "default", State: tc.state})
			m = mustUpdate(t, m, key("s"))
			for i := 0; i < tc.tabs; i++ {
				m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
			}
			m = typeInto(t, m, tc.text)
			m = press(t, m, enter)
			if len(*sent) != 0 {
				t.Errorf("nothing should be published, got %+v", *sent)
			}
			if !m.composing {
				t.Error("the send screen should stay open")
			}
			if !strings.Contains(plain(m.View()), tc.wantErr) {
				t.Errorf("want error %q\n%s", tc.wantErr, plain(m.View()))
			}
		})
	}
}

func TestSendFailureKeepsTheDraft(t *testing.T) {
	m, sent := sendModel(t, sendConfig(), errors.New("timeout"))
	m = mustUpdate(t, m, key("s"))
	m = typeInto(t, m, "keep me")
	m = press(t, m, enter)
	if len(*sent) != 1 {
		t.Fatalf("publish should be attempted, got %d", len(*sent))
	}
	view := plain(m.View())
	if !m.composing || !strings.Contains(view, "Could not publish message: timeout") || !strings.Contains(view, "keep me") {
		t.Errorf("a failed send should keep the draft and show the error\n%s", view)
	}
}

func TestSendScreenEditingAndCancel(t *testing.T) {
	m, sent := sendModel(t, sendConfig(), nil)
	m = mustUpdate(t, m, key("s"))
	m = typeInto(t, m, "abc")
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyBackspace})
	if m.composeText != "ab" {
		t.Errorf("backspace: text = %q", m.composeText)
	}
	// q types into the message rather than quitting.
	m = typeInto(t, m, "q")
	if m.quitting || m.composeText != "abq" {
		t.Errorf("q should be typed, text = %q quitting = %v", m.composeText, m.quitting)
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.composing || len(*sent) != 0 {
		t.Error("esc should close without sending")
	}
	// Reopening starts a fresh draft.
	m = mustUpdate(t, m, key("s"))
	if m.composeText != "" {
		t.Errorf("draft should reset, got %q", m.composeText)
	}
}

func TestSendScreenWithoutSendEnabledTopics(t *testing.T) {
	m, sent := sendModel(t, testConfig(), nil)
	m = mustUpdate(t, m, key("s"))
	view := plain(m.View())
	if !strings.Contains(view, "No topics allow sending") || !strings.Contains(view, `"publishEnabled": true`) {
		t.Errorf("send screen should explain how to enable sending\n%s", view)
	}
	m = typeInto(t, m, "x")
	m = press(t, m, enter)
	if len(*sent) != 0 {
		t.Error("nothing can be sent without a topic")
	}
}

func TestHelpListsTheSendKey(t *testing.T) {
	m := mustUpdate(t, newTestModel(t), key("?"))
	if !strings.Contains(plain(m.View()), "send a message") {
		t.Error("help should list s")
	}
}

// consoleLines returns the rendered lines that carry the console background.
func consoleLines(t *testing.T, view string) []string {
	t.Helper()
	probe := lipgloss.NewStyle().Background(palette.Console).Render("x")
	prefix := probe[:strings.Index(probe, "x")]
	var lines []string
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, prefix) {
			lines = append(lines, plain(line))
		}
	}
	return lines
}

func TestBrokerLogsUseTheConsoleBackground(t *testing.T) {
	withTrueColor(t)
	if palette.Console == palette.Card {
		t.Fatal("the console background must differ from the card")
	}
	if ratio := contrast(palette.ConsoleText, palette.Console); ratio < 4.5 {
		t.Errorf("console text contrast %.2f < 4.5", ratio)
	}

	m := brokerModel(t, newFakeBroker())
	m = mustUpdate(t, m, key("b"))
	status := consoleLines(t, m.View())
	if len(status) == 0 || !strings.Contains(strings.Join(status, "\n"), "mochi mqtt starting") {
		t.Errorf("recent logs on the broker screen should sit on the console background: %q", status)
	}
	if strings.Contains(strings.Join(status, "\n"), "LISTENERS") {
		t.Error("only the logs, not the whole broker card, use the console background")
	}

	m = mustUpdate(t, m, key("l"))
	logs := consoleLines(t, m.View())
	joined := strings.Join(logs, "\n")
	if !strings.Contains(joined, "Broker logs") || !strings.Contains(joined, "client failed authentication") {
		t.Errorf("the logs window should be on the console background: %q", logs)
	}
}
