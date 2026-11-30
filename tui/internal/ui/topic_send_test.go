package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/dlawregiets/beetty/tui/internal/config"
)

// editTopic opens the setup screen and the editor for the first topic.
func editTopic(t *testing.T, cfg config.Config) (Model, *config.Config) {
	t.Helper()
	m, applied := setupModel(t, cfg)
	m = focusTopics(m, t)
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.editingTopic {
		t.Fatal("enter should open the topic editor")
	}
	return m, applied
}

func focusTopicField(t *testing.T, m Model, field int) Model {
	t.Helper()
	for m.topicFocus != field {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	return m
}

func TestTopicEditorShowsSendSettings(t *testing.T) {
	cfg := sendConfig()
	cfg.Topics[0].PublishTopic = "beetty/share/tui"
	m, _ := editTopic(t, cfg)
	view := plain(m.View())
	for _, want := range []string{"Send (y/n)", "Publish topic", "beetty/share/tui"} {
		if !strings.Contains(view, want) {
			t.Errorf("topic editor missing %q\n%s", want, view)
		}
	}
}

func TestTopicEditorEnablesSending(t *testing.T) {
	m, applied := editTopic(t, testConfig()) // "Shared links", beetty/share, sending off
	m = focusTopicField(t, m, topicSend)
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")})
	m = focusTopicField(t, m, topicPublish)
	m = typeText(m, t, "beetty/share")
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.editingTopic {
		t.Fatalf("topic should save: %s", m.topicErr)
	}
	if !strings.Contains(plain(m.View()), "send") {
		t.Errorf("topic list should mark send-enabled topics\n%s", plain(m.View()))
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.setup {
		t.Fatalf("setup should save: %s", m.setupErr)
	}
	got := applied.Topics[0]
	if !got.PublishEnabled || got.PublishTopic != "beetty/share" {
		t.Errorf("saved topic = enabled %v, publish %q", got.PublishEnabled, got.PublishTopic)
	}
	// Existing behaviour is kept for the untouched fields.
	if got.Filter != "beetty/share" || got.QoS != 1 || !got.Notify {
		t.Errorf("other settings changed: %+v", got)
	}
}

func TestTopicEditorValidatesThePublishTopic(t *testing.T) {
	cases := []struct {
		name, filter, publish, want string
	}{
		{"wildcard filter needs a publish topic", "opencode/#", "", "Publish topic must be concrete (no + or #)"},
		{"wildcard publish topic", "opencode/#", "opencode/+", "Publish topic must be concrete (no + or #)"},
		{"publish topic outside the filter", "opencode/#", "home/x", "Publish topic must match the subscription filter"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := editTopic(t, testConfig())
			m = focusTopicField(t, m, topicFilter)
			m = clearFocusedField(m, t)
			m = typeText(m, t, tc.filter)
			m = focusTopicField(t, m, topicSend)
			m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")})
			m = focusTopicField(t, m, topicPublish)
			m = typeText(m, t, tc.publish)
			m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
			if !m.editingTopic || m.topicErr != tc.want {
				t.Errorf("error = %q, want %q", m.topicErr, tc.want)
			}
		})
	}
}

func TestTopicEditorIgnoresPublishTopicWhenSendingIsOff(t *testing.T) {
	m, _ := editTopic(t, testConfig())
	m = focusTopicField(t, m, topicPublish)
	m = typeText(m, t, "elsewhere/+")
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.editingTopic {
		t.Fatalf("a publish topic is only checked when sending is on: %s", m.topicErr)
	}
	if got := m.topicsDraft[0]; got.PublishEnabled || got.PublishTopic != "elsewhere/+" {
		t.Errorf("draft = enabled %v, publish %q", got.PublishEnabled, got.PublishTopic)
	}
}

func TestTopicEditorEnterOnLastFieldSaves(t *testing.T) {
	m, _ := editTopic(t, testConfig())
	for i := 0; i < topicFieldCount; i++ {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	}
	if m.editingTopic {
		t.Errorf("enter through every field should save: %s", m.topicErr)
	}
}
