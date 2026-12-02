package ui

import (
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/feed"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
)

// publishResultMsg reports the outcome of a send started by the compose screen.
type publishResultMsg struct {
	topic string
	err   error
}

// noticeTimeoutMsg clears the footer notice it was scheduled for.
type noticeTimeoutMsg struct{ seq int }

// noticeWindow is how long a footer notice such as "Sent to …" stays up.
var noticeWindow = 4 * time.Second

// sendTopics lists the topics configured to allow sending.
func (m Model) sendTopics() []config.Topic {
	var topics []config.Topic
	for _, topic := range m.topics {
		if topic.PublishEnabled {
			topics = append(topics, topic)
		}
	}
	return topics
}

// openCompose starts a fresh draft on the send screen.
func (m *Model) openCompose() {
	m.composing = true
	m.composeTopic = 0
	m.composeText = ""
	m.composeErr = ""
	m.sending = false
	m.detail = false
}

func (m Model) handleComposeKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.sending {
		return m, nil // wait for the publish to finish
	}
	topics := m.sendTopics()
	switch msg.String() {
	case "esc":
		m.composing = false
		return m, nil
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "enter":
		return m.send()
	case "tab", "down":
		if len(topics) > 0 {
			m.composeTopic = (m.composeTopic + 1) % len(topics)
			m.composeErr = ""
		}
		return m, nil
	case "shift+tab", "up":
		if len(topics) > 0 {
			m.composeTopic = (m.composeTopic + len(topics) - 1) % len(topics)
			m.composeErr = ""
		}
		return m, nil
	case "backspace":
		if m.composeText != "" {
			_, size := utf8.DecodeLastRuneInString(m.composeText)
			m.composeText = m.composeText[:len(m.composeText)-size]
		}
		return m, nil
	}
	switch msg.Type {
	case tea.KeyRunes:
		m.composeText += string(msg.Runes)
	case tea.KeySpace:
		m.composeText += " "
	}
	return m, nil
}

// send validates the draft with the Flutter client's rules and messages, then
// publishes it off the UI goroutine.
func (m Model) send() (tea.Model, tea.Cmd) {
	topics := m.sendTopics()
	if len(topics) == 0 {
		return m, nil
	}
	topic := topics[m.composeTopic%len(topics)]
	target := topic.EffectivePublishTopic()

	switch {
	case !topic.PublishEnabled:
		m.composeErr = "Sending is not enabled for " + topic.DisplayName()
	case strings.TrimSpace(m.composeText) == "":
		m.composeErr = "Message is empty"
	case strings.ContainsAny(target, "+#"):
		m.composeErr = "Publish topic must be concrete (no + or #)"
	case !topicMatches(topic.Filter, target):
		m.composeErr = "Publish topic does not match the subscription filter"
	case m.brokerState(topic.Broker).state != mqtt.StateConnected || m.Publish == nil:
		m.composeErr = "Not connected to " + m.brokerName(topic.Broker)
	default:
		m.composeErr = ""
		m.sending = true
		publish := m.Publish
		payload := feed.EncodeEnvelope(m.cfg.ClientID, m.composeText)
		qos := topic.QoS
		broker := topic.Broker
		return m, func() tea.Msg {
			return publishResultMsg{topic: target, err: publish(broker, target, payload, qos)}
		}
	}
	return m, nil
}

// published handles the result of a send.
func (m Model) published(msg publishResultMsg) (tea.Model, tea.Cmd) {
	m.sending = false
	if msg.err != nil {
		m.composeErr = "Could not publish message: " + msg.err.Error()
		return m, nil
	}
	m.composing = false
	m.composeText = ""
	return m, m.showNotice("Sent to " + msg.topic)
}

// showNotice puts a short message in the status bar and schedules its removal.
func (m *Model) showNotice(text string) tea.Cmd {
	m.notice = text
	m.noticeSeq++
	seq := m.noticeSeq
	return tea.Tick(noticeWindow, func(time.Time) tea.Msg { return noticeTimeoutMsg{seq: seq} })
}

// renderCompose draws the send screen as a purple card: topic chips like the
// example's dialog buttons, the target topic, and the message field.
func (m Model) renderCompose(width int) string {
	box := panelStyle(width)
	available := contentWidth(width)
	topics := m.sendTopics()

	sections := []string{st.panelTitle.Render("Send message"), ""}
	if len(topics) == 0 {
		sections = append(sections,
			st.panelMuted.Render("No topics allow sending."),
			st.panelMuted.Render(`Set "publishEnabled": true on a topic in config.json, or`),
			st.panelMuted.Render("enable sending for it in the graphical client."),
		)
	} else {
		selected := topics[m.composeTopic%len(topics)]
		chips := make([]string, 0, len(topics))
		for index, topic := range topics {
			style := st.chip
			if index == m.composeTopic%len(topics) {
				style = st.chipActive
			}
			chips = append(chips, style.Render(topic.DisplayName()))
		}
		field := m.composeText
		if !m.sending {
			field += "█"
		}
		sections = append(sections,
			st.panelLabel.Render("TOPIC"),
			wrapChips(chips, available, st.panelText.Render(" ")),
			st.panelMuted.Render("Publishes to: "+selected.EffectivePublishTopic()+m.viaBroker(selected)),
			"",
			st.panelLabel.Render("MESSAGE"),
			st.input.Width(available).Render(wrapText(field, available-2)),
		)
		if m.sending {
			sections = append(sections, "", st.panelMuted.Render("Sending…"))
		}
	}
	if m.composeErr != "" {
		sections = append(sections, "", st.panelError.Render(m.composeErr))
	}

	content := box.Render(lipgloss.JoinVertical(lipgloss.Left, sections...))
	if width <= 0 {
		return content
	}
	return lipgloss.Place(width, 0, lipgloss.Center, lipgloss.Top, content)
}

// viaBroker names the topic's broker when there are several to choose from.
func (m Model) viaBroker(topic config.Topic) string {
	if len(m.cfg.Brokers) < 2 {
		return ""
	}
	return " on " + m.brokerName(topic.Broker)
}

// wrapChips lays chips out in rows that fit the width, one space apart.
func wrapChips(chips []string, width int, gap string) string {
	var rows []string
	row := ""
	for _, chip := range chips {
		switch {
		case row == "":
			row = chip
		case lipgloss.Width(row)+1+lipgloss.Width(chip) > width:
			rows = append(rows, row)
			row = chip
		default:
			row += gap + chip
		}
	}
	return strings.Join(append(rows, row), "\n")
}
