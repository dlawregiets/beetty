package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
)

// twoBrokerConfig subscribes to the same filter on two brokers.
func twoBrokerConfig() config.Config {
	return config.Config{
		ClientID: "beetty-me",
		Brokers: []config.Broker{
			{ID: "home", Name: "Home", URL: "mqtt://home.local:1883", KeepAliveSecs: 60},
			{ID: "work", Name: "Work", URL: "mqtts://work.example.com:8883", KeepAliveSecs: 60},
		},
		Topics: []config.Topic{
			{ID: "home-alerts", Name: "Home alerts", Broker: "home", Filter: "alerts/#", QoS: 1},
			{ID: "work-alerts", Name: "Work alerts", Broker: "work", Filter: "alerts/#", QoS: 1, PublishEnabled: true, PublishTopic: "alerts/beetty"},
		},
	}
}

func twoBrokerModel(t *testing.T) Model {
	t.Helper()
	m := New(twoBrokerConfig(), nil)
	m.Bell = nil
	m.Now = newTestModel(t).Now
	return mustUpdate(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
}

func focusBrokerField(t *testing.T, m Model, field int) Model {
	t.Helper()
	for m.brokerEntryFocus != field {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	return m
}

func headerLine(m Model) string {
	return strings.SplitN(plain(m.View()), "\n", 2)[0]
}

func TestMessagesMatchOnlyTopicsOfTheirBroker(t *testing.T) {
	m := twoBrokerModel(t)
	m = send(t, m, mqtt.Event{Broker: "work", Topic: "alerts/door", Payload: `{"title":"Door"}`, At: m.Now()})
	visible := m.visible()
	if len(visible) != 1 || visible[0].TopicLabel != "Work alerts" {
		t.Fatalf("visible = %+v, want one Work alerts message", visible)
	}
	m = send(t, m, mqtt.Event{Broker: "elsewhere", Topic: "alerts/door", Payload: `{"title":"Door"}`, At: m.Now()})
	if len(m.visible()) != 1 {
		t.Error("a message from a broker with no topics should be ignored")
	}
}

func TestSameMessageOnTwoBrokersIsKeptTwice(t *testing.T) {
	m := twoBrokerModel(t)
	payload := `{"id":"evt_1","title":"Door"}`
	m = send(t, m, mqtt.Event{Broker: "home", Topic: "alerts/door", Payload: payload, At: m.Now()})
	m = send(t, m, mqtt.Event{Broker: "work", Topic: "alerts/door", Payload: payload, At: m.Now()})
	m = send(t, m, mqtt.Event{Broker: "work", Topic: "alerts/door", Payload: payload, At: m.Now()})
	if got := len(m.visible()); got != 2 {
		t.Errorf("visible = %d, want one per broker", got)
	}
}

func TestHeaderAggregatesBrokerStates(t *testing.T) {
	m := twoBrokerModel(t)
	m = mustUpdate(t, m, StateMsg{Broker: "home", State: mqtt.StateConnected})
	m = mustUpdate(t, m, StateMsg{Broker: "work", State: mqtt.StateFailed, Err: errTest})
	header := headerLine(m)
	if !strings.Contains(header, "1/2 connected") {
		t.Errorf("header = %q, want 1/2 connected", header)
	}
	if !strings.Contains(header, "Work") {
		t.Errorf("header should name the failing broker: %q", header)
	}

	m = mustUpdate(t, m, StateMsg{Broker: "work", State: mqtt.StateConnected})
	header = headerLine(m)
	if !strings.Contains(header, "Connected") || strings.Contains(header, "/2") {
		t.Errorf("header = %q, want Connected once every broker is up", header)
	}
}

func TestSingleBrokerHeaderStillReadsConnected(t *testing.T) {
	m := newTestModel(t)
	header := headerLine(m)
	if !strings.Contains(header, "Connected") || strings.Contains(header, "1/1") {
		t.Errorf("header = %q, want Connected as before", header)
	}
	// A broker without topics does not count.
	cfg := testConfig()
	cfg.Brokers = append(cfg.Brokers, config.Broker{ID: "idle", URL: "mqtt://idle:1883"})
	m = New(cfg, nil)
	m = mustUpdate(t, m, StateMsg{Broker: "default", State: mqtt.StateConnected})
	if header := headerLine(m); strings.Contains(header, "/2") || !strings.Contains(header, "Connected") {
		t.Errorf("header = %q, an idle broker should not count", header)
	}
}

func TestSendUsesTheTopicsBroker(t *testing.T) {
	m, sent := sendModel(t, twoBrokerConfig(), nil)
	m = mustUpdate(t, m, StateMsg{Broker: "home", State: mqtt.StateConnected})
	m = mustUpdate(t, m, key("s"))
	m = typeInto(t, m, "hi")
	m = press(t, m, enter)
	if len(*sent) != 0 || !strings.Contains(plain(m.View()), "Not connected to Work") {
		t.Fatalf("send through a disconnected broker: sent %+v\n%s", *sent, plain(m.View()))
	}

	m = mustUpdate(t, m, StateMsg{Broker: "work", State: mqtt.StateConnected})
	m = press(t, m, enter)
	if len(*sent) != 1 || (*sent)[0].broker != "work" || (*sent)[0].topic != "alerts/beetty" {
		t.Errorf("sent = %+v, want one publish through work", *sent)
	}
}

func TestBrokerListShowsEveryBrokerWithItsState(t *testing.T) {
	m, _ := setupModel(t, twoBrokerConfig())
	m = mustUpdate(t, m, StateMsg{Broker: "work", State: mqtt.StateFailed, Err: errTest})
	view := plain(m.View())
	for _, want := range []string{"Brokers (2)", "Home", "mqtt://home.local:1883", "Work", "mqtts://work.example.com:8883", "Error"} {
		if !strings.Contains(view, want) {
			t.Errorf("setup view missing %q\n%s", want, view)
		}
	}
}

func TestBrokerListAddsEditsAndRemovesBrokers(t *testing.T) {
	m, applied := setupModel(t, twoBrokerConfig())

	// Removing a broker that topics use is refused.
	m = mustUpdate(t, m, key("x"))
	if len(m.brokersDraft) != 2 || m.setupErr != "1 topic(s) still use this broker" {
		t.Fatalf("remove used broker: %d brokers, err %q", len(m.brokersDraft), m.setupErr)
	}
	if !strings.Contains(plain(m.View()), "1 topic(s) still use this broker") {
		t.Error("the refusal should be shown")
	}

	// Add one; its id is a slug of the name, unique among the others.
	m = mustUpdate(t, m, key("a"))
	if !m.editingBrokerEntry {
		t.Fatal("a should open the add-broker editor")
	}
	m = typeText(m, t, "Home")
	m = focusBrokerField(t, m, entryURL)
	m = clearFocusedField(m, t)
	m = typeText(m, t, "mqtt://lab.local:1883")
	m = focusBrokerField(t, m, entryKeepAlive)
	m = clearFocusedField(m, t)
	m = typeText(m, t, "30")
	m = focusBrokerField(t, m, entryClean)
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")})
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.editingBrokerEntry {
		t.Fatalf("broker should save: %s", m.brokerEntryErr)
	}
	if len(m.brokersDraft) != 3 {
		t.Fatalf("brokers = %+v", m.brokersDraft)
	}
	added := m.brokersDraft[2]
	want := config.Broker{ID: "home-2", Name: "Home", URL: "mqtt://lab.local:1883", KeepAliveSecs: 30, CleanSession: true}
	if added != want {
		t.Errorf("added = %+v, want %+v", added, want)
	}

	// Editing keeps the id even when the name changes.
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = clearFocusedField(m, t)
	m = typeText(m, t, "Lab")
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	if got := m.brokersDraft[2]; got.ID != "home-2" || got.Name != "Lab" {
		t.Errorf("edited = %+v", got)
	}

	// An unused broker can be removed.
	m = mustUpdate(t, m, key("x"))
	if len(m.brokersDraft) != 2 || m.setupErr != "" {
		t.Fatalf("remove unused broker: %d brokers, err %q", len(m.brokersDraft), m.setupErr)
	}

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if m.setup {
		t.Fatalf("setup should save: %s", m.setupErr)
	}
	if len(applied.Brokers) != 2 || applied.Brokers[1].ID != "work" {
		t.Errorf("applied brokers = %+v", applied.Brokers)
	}
}

func TestTopicEditorPicksTheBroker(t *testing.T) {
	m, applied := setupModel(t, twoBrokerConfig())
	m = focusTopics(m, t)
	m = mustUpdate(t, m, key("a"))
	if got := m.topicFields[topicBroker].value; got != "Home" {
		t.Errorf("new topic broker = %q, want the first broker", got)
	}
	m = focusTopicField(t, m, topicFilter)
	m = clearFocusedField(m, t)
	m = typeText(m, t, "other/#")
	m = focusTopicField(t, m, topicBroker)
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")})
	if got := m.topicFields[topicBroker].value; got != "Work" {
		t.Errorf("space should pick the next broker, got %q", got)
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyRight})
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyLeft})
	if got := m.topicFields[topicBroker].value; got != "Work" {
		t.Errorf("→ then ← should come back to Work, got %q", got)
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.editingTopic {
		t.Fatalf("topic should save: %s", m.topicErr)
	}
	if got := m.topicsDraft[2]; got.Broker != "work" || got.Filter != "other/#" {
		t.Errorf("saved topic = %+v", got)
	}

	// The same filter is allowed on another broker, not twice on one.
	m = mustUpdate(t, m, key("a"))
	m = focusTopicField(t, m, topicFilter)
	m = clearFocusedField(m, t)
	m = typeText(m, t, "other/#")
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.editingTopic {
		t.Fatalf("same filter on another broker should save: %s", m.topicErr)
	}
	m = mustUpdate(t, m, key("a"))
	m = focusTopicField(t, m, topicFilter)
	m = clearFocusedField(m, t)
	m = typeText(m, t, "other/#")
	m = focusTopicField(t, m, topicBroker)
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyRight})
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	if !strings.Contains(m.topicErr, "already uses") {
		t.Errorf("duplicate filter on one broker should be refused, got %q", m.topicErr)
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEsc})

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if m.setup {
		t.Fatalf("setup should save: %s", m.setupErr)
	}
	if len(applied.Topics) != 4 || applied.Topics[2].Broker != "work" || applied.Topics[3].Broker != "home" {
		t.Errorf("applied topics = %+v", applied.Topics)
	}
}

func TestEditingATopicKeepsItsBroker(t *testing.T) {
	m, _ := setupModel(t, twoBrokerConfig())
	m = focusTopics(m, t)
	m = mustUpdate(t, m, key("j"))
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if got := m.topicFields[topicBroker].value; got != "Work" {
		t.Errorf("editor broker = %q, want Work", got)
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	if got := m.topicsDraft[1]; got.Broker != "work" || got.Name != "Work alerts" || got.QoS != 1 {
		t.Errorf("topic = %+v", got)
	}
}

func TestRemovingTheLastBrokerIsRefused(t *testing.T) {
	cfg := config.Default()
	m, _ := setupModel(t, cfg)
	m = focusTopics(m, t)
	m = mustUpdate(t, m, key("x")) // drop the only topic
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	m = mustUpdate(t, m, key("x"))
	if len(m.brokersDraft) != 1 || m.setupErr != "At least one broker is required" {
		t.Errorf("remove last broker: %d brokers, err %q", len(m.brokersDraft), m.setupErr)
	}
}
