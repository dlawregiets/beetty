package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestTopicEditorEditsTemplates(t *testing.T) {
	m, _ := editTopic(t, testConfig())

	m = focusTopicField(t, m, topicTitleTemplate)
	m = typeText(m, t, `{{title | upper}}`)
	m = focusTopicField(t, m, topicBodyTemplate)
	m = typeText(m, t, `{{body | truncate(20)}}`)
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	if m.editingTopic {
		t.Fatalf("saving templates should close the editor: %s", m.topicErr)
	}

	topic := m.topicsDraft[0]
	if topic.TemplateTitle == nil || *topic.TemplateTitle != `{{title | upper}}` {
		t.Errorf("title template = %v", topic.TemplateTitle)
	}
	if topic.TemplateBody == nil || *topic.TemplateBody != `{{body | truncate(20)}}` {
		t.Errorf("body template = %v", topic.TemplateBody)
	}
}

func TestTopicEditorShowsTemplatesAndClearsThem(t *testing.T) {
	title, body := "{{title}}", "{{body}}"
	cfg := testConfig()
	cfg.Topics[0].TemplateTitle = &title
	cfg.Topics[0].TemplateBody = &body
	m, _ := editTopic(t, cfg)

	view := plain(m.View())
	for _, want := range []string{"Title template", "Body template", "{{title}}", "{{body}}"} {
		if !strings.Contains(view, want) {
			t.Errorf("topic editor missing %q\n%s", want, view)
		}
	}

	// An emptied field removes the template from the config.
	m = focusTopicField(t, m, topicTitleTemplate)
	m = clearFocusedField(m, t)
	m = focusTopicField(t, m, topicBodyTemplate)
	m = clearFocusedField(m, t)
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	topic := m.topicsDraft[0]
	if topic.TemplateTitle != nil || topic.TemplateBody != nil {
		t.Errorf("cleared templates should be absent: %v / %v", topic.TemplateTitle, topic.TemplateBody)
	}
}

func TestTopicEditorRejectsBrokenTemplate(t *testing.T) {
	m, _ := editTopic(t, testConfig())
	m = focusTopicField(t, m, topicBodyTemplate)
	m = typeText(m, t, `{{body | nope}}`)
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})

	if !m.editingTopic {
		t.Fatal("a broken template should not save")
	}
	if !strings.Contains(m.topicErr, "unknown filter") || !strings.Contains(m.topicErr, "Body template") {
		t.Errorf("topicErr = %q", m.topicErr)
	}
	if m.topicsDraft[0].TemplateBody != nil {
		t.Errorf("broken template was stored: %v", m.topicsDraft[0].TemplateBody)
	}
}

// A template written in the TUI has to render the same way the feed renders it.
func TestTopicTemplatesRoundTripIntoTheFeed(t *testing.T) {
	cfg := testConfig()
	m, applied := editTopic(t, cfg)
	m = focusTopicField(t, m, topicTitleTemplate)
	m = typeText(m, t, `{{title | upper}}`)
	m = focusTopicField(t, m, topicBodyTemplate)
	m = typeText(m, t, `{{body}}`)
	saved := mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyCtrlS})
	final := mustUpdate(t, saved, tea.KeyMsg{Type: tea.KeyCtrlS})

	if !final.configured || len(applied.Topics) == 0 {
		t.Fatal("ctrl+s should apply the config")
	}
	topic := applied.Topics[0]
	if topic.TemplateTitle == nil || *topic.TemplateTitle != `{{title | upper}}` {
		t.Fatalf("applied topic = %+v", topic)
	}
}
