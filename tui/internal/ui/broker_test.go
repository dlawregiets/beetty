package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/charmbracelet/lipgloss"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/server"
)

type fakeBroker struct {
	cfg       server.Config
	addresses []string
	users     []string
	logs      []string
	restarted *server.Config
	err       error
}

func (f *fakeBroker) Config() server.Config { return f.cfg }

func (f *fakeBroker) Summary() ([]string, []string) { return f.addresses, f.users }

func (f *fakeBroker) Logs() []string { return f.logs }

func (f *fakeBroker) Restart(next server.Config) error {
	if f.err != nil {
		return f.err
	}
	f.cfg = next
	f.restarted = &next
	return nil
}

func brokerModel(t *testing.T, bridge BrokerBridge) Model {
	t.Helper()
	m := newTestModel(t)
	m.Broker = bridge
	return m
}

func newFakeBroker() *fakeBroker {
	return &fakeBroker{
		cfg: server.Config{
			TCP:            server.Listener{Address: ":1883"},
			WebSocket:      server.Listener{Address: ":9001"},
			LogLevel:       "info",
			Authentication: server.Auth{Users: []server.User{{Username: "beetty", Password: "secret"}}},
		},
		addresses: []string{"tcp://:1883", "ws://:9001"},
		users:     []string{"beetty"},
		logs:      []string{"level=INFO msg=\"mochi mqtt starting\"", "level=WARN msg=\"client failed authentication\""},
	}
}

func TestBrokerStatusScreen(t *testing.T) {
	m := brokerModel(t, newFakeBroker())
	m = mustUpdate(t, m, key("b"))
	if !m.brokerScreen {
		t.Fatal("b should open the broker screen")
	}
	view := plain(m.View())
	for _, want := range []string{"Embedded broker", "tcp://:1883", "ws://:9001", "beetty", "LOG LEVEL", "e configure"} {
		if !strings.Contains(view, want) {
			t.Errorf("broker screen missing %q\n%s", want, view)
		}
	}

	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.brokerScreen {
		t.Error("esc should leave the broker screen")
	}
}

func TestBrokerLogsScreen(t *testing.T) {
	m := brokerModel(t, newFakeBroker())
	m = mustUpdate(t, m, key("b"))
	status := plain(m.View())
	if !strings.Contains(status, "RECENT LOGS") || !strings.Contains(status, "mochi mqtt starting") {
		t.Errorf("status should preview recent logs:\n%s", status)
	}
	if !strings.Contains(status, "l logs") {
		t.Error("status should advertise the logs screen")
	}

	m = mustUpdate(t, m, key("l"))
	if !m.brokerLogs {
		t.Fatal("l should open the logs screen")
	}
	logs := plain(m.View())
	if !strings.Contains(logs, "Broker logs") || !strings.Contains(logs, "client failed authentication") {
		t.Errorf("logs screen missing lines:\n%s", logs)
	}

	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.brokerLogs {
		t.Error("esc should return to the status screen")
	}
	if !m.brokerScreen {
		t.Error("esc from logs should keep the broker screen open")
	}
}

func TestBrokerWindowsWrapLongLines(t *testing.T) {
	bridge := newFakeBroker()
	bridge.logs = []string{
		"level=INFO msg=\"client connected\" remote=192.168.1.10:51234 clientid=beetty-a-very-long-client-identifier topic=beetty/share qos=1 retained=false",
	}
	m := brokerModel(t, bridge)
	narrow := mustUpdate(t, m, tea.WindowSizeMsg{Width: 80, Height: 30})

	narrow = mustUpdate(t, narrow, key("b"))
	for _, line := range strings.Split(plain(narrow.View()), "\n") {
		if lipgloss.Width(line) > 80 {
			t.Errorf("status line wider than the terminal (%d): %q", lipgloss.Width(line), line)
		}
	}

	narrow = mustUpdate(t, narrow, key("l"))
	logs := plain(narrow.View())
	if !strings.Contains(logs, "client connected") {
		t.Error("wrapped log lost its text")
	}
	for _, line := range strings.Split(logs, "\n") {
		if lipgloss.Width(line) > 80 {
			t.Errorf("log line wider than the terminal (%d): %q", lipgloss.Width(line), line)
		}
	}
}

func TestBrokerScreenWithoutEmbeddedBroker(t *testing.T) {
	m := brokerModel(t, nil)
	m = mustUpdate(t, m, key("b"))
	view := plain(m.View())
	if !strings.Contains(view, "Not running") || !strings.Contains(view, "--server") {
		t.Errorf("expected an explanatory screen:\n%s", view)
	}
	m = mustUpdate(t, m, key("e"))
	if m.brokerEditing {
		t.Error("there is nothing to configure without a broker")
	}
}

func TestBrokerEditorSavesAndRestartsWithNewConfig(t *testing.T) {
	bridge := newFakeBroker()
	m := brokerModel(t, bridge)
	m = mustUpdate(t, m, key("b"))
	m = mustUpdate(t, m, key("e"))
	if !m.brokerEditing {
		t.Fatal("e should open the broker editor")
	}

	view := plain(m.View())
	for _, want := range []string{"Broker configuration", "TCP listen", "WebSocket listen", "Log level", "Users (1)", "beetty"} {
		if !strings.Contains(view, want) {
			t.Errorf("editor missing %q\n%s", want, view)
		}
	}

	// Change the TCP address (focus starts on it).
	m = clearBrokerField(m, t)
	m = typeText(m, t, "127.0.0.1:18830")
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)

	if bridge.restarted == nil {
		t.Fatal("ctrl+s should restart the broker")
	}
	if bridge.restarted.TCP.Address != "127.0.0.1:18830" {
		t.Errorf("restarted with TCP %q", bridge.restarted.TCP.Address)
	}
	if bridge.restarted.WebSocket.Address != ":9001" {
		t.Errorf("websocket address lost: %q", bridge.restarted.WebSocket.Address)
	}
	if len(bridge.restarted.Authentication.Users) != 1 ||
		bridge.restarted.Authentication.Users[0].Username != "beetty" {
		t.Errorf("users lost: %+v", bridge.restarted.Authentication.Users)
	}
	if m.brokerEditing || m.brokerScreen {
		t.Error("saving should return to the feed")
	}
}

func TestBrokerEditorShowsRestartFailure(t *testing.T) {
	bridge := newFakeBroker()
	bridge.err = errors.New("listen tcp :1883: bind: address already in use")
	m := brokerModel(t, bridge)
	m = mustUpdate(t, m, key("b"))
	m = mustUpdate(t, m, key("e"))

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if !m.brokerEditing {
		t.Fatal("editor should stay open when the restart fails")
	}
	if !strings.Contains(m.brokerErr, "address already in use") {
		t.Errorf("error = %q", m.brokerErr)
	}
}

func TestBrokerUsersAddEditAndDelete(t *testing.T) {
	bridge := newFakeBroker()
	m := brokerModel(t, bridge)
	m = mustUpdate(t, m, key("b"))
	m = mustUpdate(t, m, key("e"))

	// Focus the user list and add a user.
	for !m.brokerUsersFocused {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	m = mustUpdate(t, m, key("a"))
	if !m.brokerUserEditing {
		t.Fatal("a should open the user editor")
	}
	m = typeText(m, t, "reader")
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	m = typeText(m, t, "secret2")
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)

	if len(m.brokerUsers) != 2 {
		t.Fatalf("users = %+v", m.brokerUsers)
	}
	if !strings.Contains(plain(m.View()), "reader") {
		t.Error("new user should appear in the list")
	}
	if strings.Contains(plain(m.View()), "secret2") {
		t.Error("passwords must not be rendered")
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlS}) // save broker
	m = next.(Model)
	if bridge.restarted == nil || len(bridge.restarted.Authentication.Users) != 2 {
		t.Fatalf("restart config = %+v", bridge.restarted)
	}

	// Delete the added user.
	m = mustUpdate(t, m, key("b"))
	m = mustUpdate(t, m, key("e"))
	for !m.brokerUsersFocused {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	m = mustUpdate(t, m, key("x"))
	if len(m.brokerUsers) != 1 {
		t.Errorf("users after delete = %+v", m.brokerUsers)
	}
}

func TestBrokerUserValidation(t *testing.T) {
	bridge := newFakeBroker()
	m := brokerModel(t, bridge)
	m = mustUpdate(t, m, key("b"))
	m = mustUpdate(t, m, key("e"))
	for !m.brokerUsersFocused {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}

	// Duplicate username.
	m = mustUpdate(t, m, key("a"))
	m = typeText(m, t, "beetty")
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	m = typeText(m, t, "x")
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if !strings.Contains(m.brokerErr, "already has this name") {
		t.Errorf("duplicate user should be rejected, got %q", m.brokerErr)
	}

	// Empty password.
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	m = clearBrokerFieldByName(m, t, brokerUserFieldPassword)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if !strings.Contains(m.brokerErr, "Password is required") {
		t.Errorf("empty password should be rejected, got %q", m.brokerErr)
	}
}

func clearBrokerField(m Model, t *testing.T) Model {
	t.Helper()
	count := len(m.brokerFields[m.brokerFocus].value)
	for i := 0; i < count; i++ {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyBackspace})
	}
	return m
}

func clearBrokerFieldByName(m Model, t *testing.T, field int) Model {
	t.Helper()
	for m.brokerUserFocus != field {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	count := len(m.brokerUserFields[field].value)
	for i := 0; i < count; i++ {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyBackspace})
	}
	return m
}

func TestSetupShowsKeyShortcuts(t *testing.T) {
	m, _ := setupModel(t, config.Default())
	view := plain(m.View())
	for _, want := range []string{"KEYS", "add broker", "edit broker", "delete broker", "save and connect", "cancel"} {
		if !strings.Contains(view, want) {
			t.Errorf("setup key list missing %q\n%s", want, view)
		}
	}
	view = plain(focusTopics(m, t).View())
	for _, want := range []string{"add topic", "edit topic", "delete topic"} {
		if !strings.Contains(view, want) {
			t.Errorf("setup key list missing %q with the topics focused\n%s", want, view)
		}
	}

	// The topic editor documents its own keys.
	m = focusTopics(m, t)
	m = mustUpdate(t, m, key("a"))
	view = plain(m.View())
	for _, want := range []string{"KEYS", "save topic", "toggle notify"} {
		if !strings.Contains(view, want) {
			t.Errorf("topic editor key list missing %q\n%s", want, view)
		}
	}
}
