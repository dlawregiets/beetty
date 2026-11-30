package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/dlawregiets/beetty/tui/internal/config"
)

func setupModel(t *testing.T, cfg config.Config) (Model, *config.Config) {
	t.Helper()
	applied := &config.Config{}
	m := New(cfg, nil)
	m.Bell = nil
	m.Now = newTestModel(t).Now
	m = mustUpdate(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m.OnApply = func(next config.Config) error {
		*applied = next
		return nil
	}
	m.OpenSetup()
	return m, applied
}

func typeText(m Model, t *testing.T, text string) Model {
	t.Helper()
	for _, r := range text {
		m = mustUpdate(t, m, key(string(r)))
	}
	return m
}

// clearFocusedField removes every rune from the focused input.
func clearFocusedField(m Model, t *testing.T) Model {
	t.Helper()
	count := 0
	switch {
	case m.editingTopic:
		count = len(m.topicFields[m.topicFocus].value)
	case m.editingBrokerEntry:
		count = len(m.brokerEntryFields[m.brokerEntryFocus].value)
	}
	for i := 0; i < count; i++ {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyBackspace})
	}
	return m
}

func focusTopics(m Model, t *testing.T) Model {
	t.Helper()
	for !m.topicsFocused {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	return m
}

func TestSetupListsEveryConfiguredTopic(t *testing.T) {
	cfg := config.Default()
	cfg.Topics = []config.Topic{
		{ID: "a", Name: "Shared", Filter: "beetty/share", QoS: 1, Notify: true},
		{ID: "b", Name: "Ops", Filter: "opencode/#", QoS: 2},
	}
	m, _ := setupModel(t, cfg)

	view := plain(m.View())
	for _, want := range []string{"Topics (2)", "beetty/share", "opencode/#", "Shared", "Ops", "qos 2"} {
		if !strings.Contains(view, want) {
			t.Errorf("setup view missing %q\n%s", want, view)
		}
	}
}

func TestSetupStartsFromDefaults(t *testing.T) {
	m, _ := setupModel(t, config.Default())
	view := plain(m.View())
	for _, want := range []string{"Brokers and topics", "Brokers (1)", "Default", "mqtt://localhost:1883", "Topics (1)", "beetty/#", "ctrl+s save"} {
		if !strings.Contains(view, want) {
			t.Errorf("setup view missing %q\n%s", want, view)
		}
	}
}

func TestSetupAppliesBrokerAndEditedTopic(t *testing.T) {
	m, applied := setupModel(t, config.Default())

	// The broker list has focus first; enter edits the default broker.
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.editingBrokerEntry {
		t.Fatal("enter on a broker should open the broker editor")
	}
	m = focusBrokerField(t, m, entryURL)
	m = clearFocusedField(m, t)
	m = typeText(m, t, "mqtt://broker.local:1883")
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	m = typeText(m, t, "doug")
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	m = typeText(m, t, "hunter2")
	if strings.Contains(plain(m.View()), "hunter2") {
		t.Error("password should be masked")
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS}) // save broker
	if m.editingBrokerEntry {
		t.Fatalf("broker editor should close: %v", m.brokerEntryErr)
	}

	// Edit the single topic.
	m = focusTopics(m, t)
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.editingTopic {
		t.Fatal("enter on a topic should open the editor")
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab}) // filter field
	m = clearFocusedField(m, t)
	m = typeText(m, t, "opencode/#")
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS}) // save topic
	m = next.(Model)
	if m.editingTopic {
		t.Fatalf("topic editor should close: %v", m.topicErr)
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlS}) // save config
	m = next.(Model)
	if m.setup {
		t.Fatalf("setup should close: %v", m.setupErr)
	}

	if len(applied.Brokers) != 1 || applied.Brokers[0].ID != "default" || applied.Brokers[0].URL != "mqtt://broker.local:1883" {
		t.Errorf("brokers = %+v", applied.Brokers)
	}
	if applied.Brokers[0].Username != "doug" || applied.Brokers[0].Password != "hunter2" {
		t.Errorf("credentials = %q/%q", applied.Brokers[0].Username, applied.Brokers[0].Password)
	}
	if applied.Version != config.CurrentVersion || applied.Topics[0].Broker != "default" {
		t.Errorf("version %d, topic broker %q", applied.Version, applied.Topics[0].Broker)
	}
	if len(applied.Topics) != 1 || applied.Topics[0].Filter != "opencode/#" {
		t.Errorf("topics = %+v", applied.Topics)
	}
}

func TestSetupAddsAndDeletesTopics(t *testing.T) {
	m, applied := setupModel(t, config.Default())

	m = focusTopics(m, t)
	m = mustUpdate(t, m, key("a"))
	if !m.editingTopic {
		t.Fatal("a should open the add-topic editor")
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab}) // filter
	m = clearFocusedField(m, t)
	m = typeText(m, t, "opencode/#")
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if len(m.topicsDraft) != 2 {
		t.Fatalf("expected two topics, got %d", len(m.topicsDraft))
	}

	// Delete the new one (cursor sits on it).
	m = mustUpdate(t, m, key("x"))
	if len(m.topicsDraft) != 1 {
		t.Fatalf("expected one topic after delete, got %d", len(m.topicsDraft))
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if len(applied.Topics) != 1 || applied.Topics[0].Filter != "beetty/#" {
		t.Errorf("applied topics = %+v", applied.Topics)
	}
}

func TestSetupRequiresAtLeastOneTopic(t *testing.T) {
	m, _ := setupModel(t, config.Default())
	m = focusTopics(m, t)
	m = mustUpdate(t, m, key("x"))
	if len(m.topicsDraft) != 0 {
		t.Fatalf("expected the topic to be deleted, got %d", len(m.topicsDraft))
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if !m.setup || !strings.Contains(m.setupErr, "at least one topic") {
		t.Errorf("empty topic list should block saving, got %q", m.setupErr)
	}
}

func TestTopicEditorRejectsDuplicatesAndBadQoS(t *testing.T) {
	cfg := config.Default()
	cfg.Topics = append(cfg.Topics, config.Topic{ID: "b", Broker: "default", Filter: "other/#", QoS: 1})
	m, _ := setupModel(t, cfg)

	m = focusTopics(m, t)
	m = mustUpdate(t, m, key("a"))
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab}) // filter
	m = clearFocusedField(m, t)
	m = typeText(m, t, "other/#") // duplicate of the second topic
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if !strings.Contains(m.topicErr, "already uses") {
		t.Errorf("duplicate filter should be rejected, got %q", m.topicErr)
	}

	m = clearFocusedField(m, t)
	m = typeText(m, t, "unique/#")
	m = focusTopicField(t, m, topicQoS)
	m = clearFocusedField(m, t)
	m = typeText(m, t, "9")
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if !strings.Contains(m.topicErr, "QoS") {
		t.Errorf("qos 9 should be rejected, got %q", m.topicErr)
	}
}

func TestEditingTopicKeepsTemplates(t *testing.T) {
	tmpl := "{{title}}"
	cfg := config.Default()
	cfg.Topics[0].TemplateTitle = &tmpl

	m, _ := setupModel(t, cfg)
	m = focusTopics(m, t)
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	m = clearFocusedField(m, t)
	m = typeText(m, t, "renamed/#")
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)

	if m.topicsDraft[0].TemplateTitle == nil || *m.topicsDraft[0].TemplateTitle != tmpl {
		t.Errorf("template lost while editing: %+v", m.topicsDraft[0])
	}
	if m.topicsDraft[0].Filter != "renamed/#" {
		t.Errorf("filter = %q", m.topicsDraft[0].Filter)
	}
}

func TestSetupAcceptsPastedText(t *testing.T) {
	m, _ := setupModel(t, config.Default())
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = focusBrokerField(t, m, entryURL)
	m = clearFocusedField(m, t)
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("mqtt://pasted.local:1883")})
	m = next.(Model)
	if m.brokerEntryFields[entryURL].value != "mqtt://pasted.local:1883" {
		t.Errorf("pasted broker = %q", m.brokerEntryFields[entryURL].value)
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEsc})

	// Same for the topic editor's filter field.
	m = focusTopics(m, t)
	m = mustUpdate(t, m, key("a"))
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	m = clearFocusedField(m, t)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("pasted/#")})
	m = next.(Model)
	if m.topicFields[topicFilter].value != "pasted/#" {
		t.Errorf("pasted filter = %q", m.topicFields[topicFilter].value)
	}
}

func TestSetupValidatesBroker(t *testing.T) {
	m, _ := setupModel(t, config.Default())
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = focusBrokerField(t, m, entryURL)
	m = clearFocusedField(m, t)
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if m.brokerEntryErr != "Broker URL is required" {
		t.Errorf("empty broker should be rejected, got %q", m.brokerEntryErr)
	}

	m = typeText(m, t, "http://nope")
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if !strings.Contains(m.brokerEntryErr, "unsupported broker scheme") {
		t.Errorf("non-mqtt scheme should be rejected, got %q", m.brokerEntryErr)
	}
	if !strings.Contains(plain(m.View()), "unsupported broker scheme") {
		t.Error("the broker editor should show its error")
	}
}

func TestSetupReportsApplyFailure(t *testing.T) {
	m, _ := setupModel(t, config.Default())
	m.OnApply = func(config.Config) error { return errTest }
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if !m.setup || !strings.Contains(m.setupErr, "cannot write") {
		t.Errorf("apply error should keep the screen open with a message, got %q", m.setupErr)
	}
}

func TestConfigureKeyOpensPrefilledSetup(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqttEventForTest(m, "beetty/share", "hi"))

	m = mustUpdate(t, m, key("c"))
	if !m.setup {
		t.Fatal("c should open the configuration screen")
	}
	if len(m.brokersDraft) != 1 || m.brokersDraft[0].URL == "" {
		t.Errorf("brokers should be prefilled: %+v", m.brokersDraft)
	}
	if len(m.topicsDraft) != len(m.cfg.Topics) {
		t.Errorf("topics draft = %d, want %d", len(m.topicsDraft), len(m.cfg.Topics))
	}

	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.setup {
		t.Error("esc should return to the feed when configured")
	}
}
