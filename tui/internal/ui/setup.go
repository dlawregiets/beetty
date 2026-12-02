package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/feed"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
)

// setupField is one editable row of a form.
type setupField struct {
	label  string
	value  string
	secret bool
}

// broker field indexes inside the broker editor.
const (
	entryName = iota
	entryURL
	entryUsername
	entryPassword
	entryKeepAlive
	entryClean
	entryFieldCount
)

// topic field indexes inside the topic editor.
const (
	topicName = iota
	topicFilter
	topicTitleTemplate
	topicBodyTemplate
	topicBroker
	topicQoS
	topicNotify
	topicSend
	topicPublish
	topicFieldCount
)

// OpenSetupWithError opens the configuration screen showing why the saved
// config could not be used.
func (m *Model) OpenSetupWithError(message string) {
	m.OpenSetup()
	m.setupErr = message
}

// OpenSetup switches the model into the configuration screen, prefilled from
// the current settings. It is public so the binary can open it on startup when
// no usable config exists.
func (m *Model) OpenSetup() {
	m.brokersDraft = append([]config.Broker(nil), m.cfg.Brokers...)
	if len(m.brokersDraft) == 0 {
		m.brokersDraft = config.Default().Brokers
	}
	m.topicsDraft = append([]config.Topic(nil), m.cfg.Topics...)
	if len(m.topicsDraft) == 0 {
		topic := defaultTopic()
		topic.Broker = m.brokersDraft[0].ID
		m.topicsDraft = []config.Topic{topic}
	}
	m.brokerCursor = 0
	m.topicsFocused = false
	m.topicCursor = 0
	m.setupErr = ""
	m.setup = true
	m.editingTopic = false
	m.editingBrokerEntry = false
	m.detail = false
	m.filtering = false
	m.help = false
}

func defaultTopic() config.Topic {
	return config.Topic{
		ID:               fmt.Sprintf("topic-%d", time.Now().UnixNano()),
		Name:             "Beetty",
		Filter:           "beetty/#",
		QoS:              1,
		Notify:           true,
		DedupeIDPath:     "id",
		DedupeWindowSecs: 5,
	}
}

// handleSetupKey processes input while the configuration screen is open. The
// broker list and the topic list share their keys; tab moves between them.
func (m Model) handleSetupKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.editingTopic {
		return m.handleTopicKey(msg)
	}
	if m.editingBrokerEntry {
		return m.handleBrokerEntryKey(msg)
	}

	key := msg.String()
	switch key {
	case "esc":
		if m.configured {
			m.setup = false
			return m, nil
		}
		m.quitting = true
		return m, tea.Quit
	case "ctrl+s":
		return m.applySetup()
	case "tab", "shift+tab":
		m.topicsFocused = !m.topicsFocused
		return m, nil
	}

	if m.topicsFocused {
		switch key {
		case "up", "k":
			if m.topicCursor == 0 {
				m.topicsFocused = false
				m.brokerCursor = max(0, len(m.brokersDraft)-1)
			} else {
				m.topicCursor--
			}
		case "down", "j":
			if m.topicCursor < len(m.topicsDraft)-1 {
				m.topicCursor++
			}
		case "a":
			m.openTopicEditor(-1)
		case "enter", "e":
			if len(m.topicsDraft) > 0 {
				m.openTopicEditor(m.topicCursor)
			}
		case "x", "delete":
			if len(m.topicsDraft) > 0 {
				m.topicsDraft = append(m.topicsDraft[:m.topicCursor], m.topicsDraft[m.topicCursor+1:]...)
				if m.topicCursor >= len(m.topicsDraft) && m.topicCursor > 0 {
					m.topicCursor--
				}
			}
		}
		return m, nil
	}

	switch key {
	case "up", "k":
		if m.brokerCursor > 0 {
			m.brokerCursor--
		}
	case "down", "j":
		if m.brokerCursor < len(m.brokersDraft)-1 {
			m.brokerCursor++
		} else {
			m.topicsFocused = true
			m.topicCursor = 0
		}
	case "a":
		m.openBrokerEntry(-1)
	case "enter", "e":
		if len(m.brokersDraft) > 0 {
			m.openBrokerEntry(m.brokerCursor)
		}
	case "x", "delete":
		m.removeBroker()
	}
	return m, nil
}

// removeBroker deletes the broker under the cursor unless topics still use it.
func (m *Model) removeBroker() {
	if len(m.brokersDraft) == 0 {
		return
	}
	id := m.brokersDraft[m.brokerCursor].ID
	users := 0
	for _, topic := range m.topicsDraft {
		if topic.Broker == id {
			users++
		}
	}
	if users > 0 {
		m.setupErr = fmt.Sprintf("%d topic(s) still use this broker", users)
		return
	}
	if len(m.brokersDraft) == 1 {
		m.setupErr = "At least one broker is required"
		return
	}
	m.brokersDraft = append(m.brokersDraft[:m.brokerCursor], m.brokersDraft[m.brokerCursor+1:]...)
	if m.brokerCursor >= len(m.brokersDraft) && m.brokerCursor > 0 {
		m.brokerCursor--
	}
	m.setupErr = ""
}

// openBrokerEntry starts editing the broker at index, or a new one when index
// is negative.
func (m *Model) openBrokerEntry(index int) {
	broker := config.Broker{URL: "mqtt://localhost:1883", KeepAliveSecs: 60}
	if index >= 0 && index < len(m.brokersDraft) {
		broker = m.brokersDraft[index]
	}
	m.editingBrokerEntry = true
	m.brokerEntryIndex = index
	m.brokerEntryFocus = 0
	m.brokerEntryErr = ""
	m.brokerEntryFields = []setupField{
		{label: "Name (optional)", value: broker.Name},
		{label: "Broker URL", value: broker.URL},
		{label: "Username (optional)", value: broker.Username},
		{label: "Password (optional)", value: broker.Password, secret: true},
		{label: "Keepalive (seconds)", value: strconv.Itoa(broker.KeepAliveSecs)},
		{label: "Clean session (y/n)", value: yesNo(broker.CleanSession)},
	}
}

func (m Model) handleBrokerEntryKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "esc":
		m.editingBrokerEntry = false
		return m, nil
	case "ctrl+s":
		return m.saveBrokerEntry()
	case "enter":
		if m.brokerEntryFocus == entryFieldCount-1 {
			return m.saveBrokerEntry()
		}
		m.brokerEntryFocus++
		return m, nil
	case "tab", "down":
		m.brokerEntryFocus = (m.brokerEntryFocus + 1) % entryFieldCount
		return m, nil
	case "shift+tab", "up":
		m.brokerEntryFocus = (m.brokerEntryFocus + entryFieldCount - 1) % entryFieldCount
		return m, nil
	case " ":
		if m.brokerEntryFocus == entryClean {
			m.brokerEntryFields[entryClean].value = yesNo(m.brokerEntryFields[entryClean].value != "y")
			return m, nil
		}
		m.brokerEntryFields[m.brokerEntryFocus].value += " "
		return m, nil
	case "backspace":
		value := m.brokerEntryFields[m.brokerEntryFocus].value
		if value != "" {
			_, size := utf8.DecodeLastRuneInString(value)
			m.brokerEntryFields[m.brokerEntryFocus].value = value[:len(value)-size]
		}
		return m, nil
	}

	// Bubble Tea batches fast typing and pastes into one KeyMsg, so accept
	// every rune rather than only single-character messages.
	if msg.Type == tea.KeyRunes {
		m.brokerEntryFields[m.brokerEntryFocus].value += string(msg.Runes)
	}
	return m, nil
}

// saveBrokerEntry validates the broker editor and writes it into the draft
// list. A new broker's id is a slug of its name; an existing id never changes.
func (m Model) saveBrokerEntry() (tea.Model, tea.Cmd) {
	name := strings.TrimSpace(m.brokerEntryFields[entryName].value)
	brokerURL := strings.TrimSpace(m.brokerEntryFields[entryURL].value)
	keepAlive, err := strconv.Atoi(strings.TrimSpace(m.brokerEntryFields[entryKeepAlive].value))
	// The same rule the connection uses, so a URL accepted here connects.
	_, urlErr := mqtt.ParseBroker(brokerURL)
	switch {
	case brokerURL == "":
		m.brokerEntryErr = "Broker URL is required"
		return m, nil
	case urlErr != nil:
		m.brokerEntryErr = "Invalid broker URL: " + urlErr.Error()
		return m, nil
	case err != nil || keepAlive < 0:
		m.brokerEntryErr = "Keepalive must be a whole number of seconds"
		return m, nil
	}

	editing := m.brokerEntryIndex >= 0 && m.brokerEntryIndex < len(m.brokersDraft)
	var broker config.Broker
	if editing {
		broker = m.brokersDraft[m.brokerEntryIndex]
	} else {
		broker.ID = config.UniqueBrokerID(config.Broker{Name: name, URL: brokerURL}.DisplayName(), m.brokersDraft)
	}
	broker.Name = name
	broker.URL = brokerURL
	broker.Username = m.brokerEntryFields[entryUsername].value
	broker.Password = m.brokerEntryFields[entryPassword].value
	broker.KeepAliveSecs = keepAlive
	broker.CleanSession = strings.EqualFold(strings.TrimSpace(m.brokerEntryFields[entryClean].value), "y")

	if editing {
		m.brokersDraft[m.brokerEntryIndex] = broker
	} else {
		m.brokersDraft = append(m.brokersDraft, broker)
		m.brokerCursor = len(m.brokersDraft) - 1
	}
	m.editingBrokerEntry = false
	m.brokerEntryErr = ""
	m.setupErr = ""
	return m, nil
}

// openTopicEditor starts editing the topic at index, or a new one when index
// is negative. A new topic goes to the first broker.
func (m *Model) openTopicEditor(index int) {
	topic := defaultTopic()
	if index >= 0 && index < len(m.topicsDraft) {
		topic = m.topicsDraft[index]
	}
	m.topicBrokerIndex = 0
	for i, broker := range m.brokersDraft {
		if broker.ID == topic.Broker {
			m.topicBrokerIndex = i
		}
	}
	m.editingTopic = true
	m.topicIndex = index
	m.topicFocus = 0
	m.topicErr = ""
	m.topicFields = []setupField{
		{label: "Name (optional)", value: topic.Name},
		{label: "Topic filter", value: topic.Filter},
		{label: "Title template", value: derefString(topic.TemplateTitle)},
		{label: "Body template", value: derefString(topic.TemplateBody)},
		{label: "Broker", value: m.topicBrokerLabel()},
		{label: "QoS (0-2)", value: strconv.Itoa(topic.QoS)},
		{label: "Notify (y/n)", value: yesNo(topic.Notify)},
		{label: "Send (y/n)", value: yesNo(topic.PublishEnabled)},
		{label: "Publish topic", value: topic.PublishTopic},
	}
}

// topicBrokerLabel is the display name of the broker picked in the editor.
func (m Model) topicBrokerLabel() string {
	if m.topicBrokerIndex < 0 || m.topicBrokerIndex >= len(m.brokersDraft) {
		return ""
	}
	return m.brokersDraft[m.topicBrokerIndex].DisplayName()
}

// cycleTopicBroker moves the editor's broker pick by delta, wrapping around.
func (m *Model) cycleTopicBroker(delta int) {
	if n := len(m.brokersDraft); n > 0 {
		m.topicBrokerIndex = ((m.topicBrokerIndex+delta)%n + n) % n
	}
	m.topicFields[topicBroker].value = m.topicBrokerLabel()
}

func yesNo(v bool) string {
	if v {
		return "y"
	}
	return "n"
}

// derefString shows an optional config string in the editor.
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// optionalString writes an empty editor field back as an absent setting.
func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func (m Model) handleTopicKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "esc":
		m.editingTopic = false
		return m, nil
	case "ctrl+s":
		return m.saveTopic()
	case "enter":
		if m.topicFocus == topicFieldCount-1 {
			return m.saveTopic()
		}
		m.topicFocus++
		return m, nil
	case "tab", "down":
		m.topicFocus = (m.topicFocus + 1) % topicFieldCount
		return m, nil
	case "shift+tab", "up":
		m.topicFocus = (m.topicFocus + topicFieldCount - 1) % topicFieldCount
		return m, nil
	}

	// The broker field is a picker, not text.
	if m.topicFocus == topicBroker {
		switch key {
		case " ", "right":
			m.cycleTopicBroker(1)
		case "left":
			m.cycleTopicBroker(-1)
		}
		return m, nil
	}

	switch key {
	case " ":
		if m.topicFocus == topicNotify || m.topicFocus == topicSend {
			m.topicFields[m.topicFocus].value = yesNo(m.topicFields[m.topicFocus].value != "y")
			return m, nil
		}
		m.topicFields[m.topicFocus].value += " "
		return m, nil
	case "backspace":
		value := m.topicFields[m.topicFocus].value
		if value != "" {
			_, size := utf8.DecodeLastRuneInString(value)
			m.topicFields[m.topicFocus].value = value[:len(value)-size]
		}
		return m, nil
	}

	if msg.Type == tea.KeyRunes {
		m.topicFields[m.topicFocus].value += string(msg.Runes)
	}
	return m, nil
}

// saveTopic validates the topic editor and writes it into the draft list.
func (m Model) saveTopic() (tea.Model, tea.Cmd) {
	filter := strings.TrimSpace(m.topicFields[topicFilter].value)
	name := strings.TrimSpace(m.topicFields[topicName].value)
	qos, err := strconv.Atoi(strings.TrimSpace(m.topicFields[topicQoS].value))
	switch {
	case filter == "":
		m.topicErr = "Topic filter is required"
		return m, nil
	case strings.ContainsAny(filter, " \n\t"):
		m.topicErr = "Topic filters cannot contain spaces"
		return m, nil
	case len(m.brokersDraft) == 0:
		m.topicErr = "Add a broker first"
		return m, nil
	case err != nil || qos < 0 || qos > 2:
		m.topicErr = "QoS must be 0, 1 or 2"
		return m, nil
	}
	broker := m.brokersDraft[m.topicBrokerIndex%len(m.brokersDraft)].ID

	titleTemplate := strings.TrimSpace(m.topicFields[topicTitleTemplate].value)
	bodyTemplate := strings.TrimSpace(m.topicFields[topicBodyTemplate].value)
	// A template that cannot compile would silently show raw payloads, so the
	// editor refuses it here instead.
	for _, template := range []struct{ label, source string }{
		{"Title template", titleTemplate},
		{"Body template", bodyTemplate},
	} {
		if template.source == "" {
			continue
		}
		if _, err := feed.RenderTemplate(template.source, nil); err != nil {
			m.topicErr = template.label + ": " + err.Error()
			return m, nil
		}
	}

	notify := strings.EqualFold(strings.TrimSpace(m.topicFields[topicNotify].value), "y")
	send := strings.EqualFold(strings.TrimSpace(m.topicFields[topicSend].value), "y")
	publishTopic := strings.TrimSpace(m.topicFields[topicPublish].value)
	if send {
		// The Flutter client's rules: a concrete topic inside the filter.
		target := config.Topic{Filter: filter, PublishTopic: publishTopic}.EffectivePublishTopic()
		switch {
		case strings.ContainsAny(target, "+#"):
			m.topicErr = "Publish topic must be concrete (no + or #)"
			return m, nil
		case !topicMatches(filter, target):
			m.topicErr = "Publish topic must match the subscription filter"
			return m, nil
		}
	}
	// The same filter on two brokers is two independent topics.
	for index, existing := range m.topicsDraft {
		if index != m.topicIndex && existing.Filter == filter && existing.Broker == broker {
			m.topicErr = "Another topic already uses this filter"
			return m, nil
		}
	}

	topic := defaultTopic()
	if m.topicIndex >= 0 && m.topicIndex < len(m.topicsDraft) {
		// Preserve templates, dedupe settings and ids when editing.
		topic = m.topicsDraft[m.topicIndex]
	}
	topic.Filter = filter
	topic.Name = name
	if topic.Name == "" {
		topic.Name = filter
	}
	topic.Broker = broker
	topic.QoS = qos
	topic.TemplateTitle = optionalString(titleTemplate)
	topic.TemplateBody = optionalString(bodyTemplate)
	topic.Notify = notify
	topic.PublishEnabled = send
	topic.PublishTopic = publishTopic

	if m.topicIndex >= 0 && m.topicIndex < len(m.topicsDraft) {
		m.topicsDraft[m.topicIndex] = topic
	} else {
		m.topicsDraft = append(m.topicsDraft, topic)
		m.topicCursor = len(m.topicsDraft) - 1
	}
	m.editingTopic = false
	m.topicErr = ""
	m.setupErr = ""
	return m, nil
}

// applySetup validates the whole form and hands the config to the caller,
// which persists it and reconnects.
func (m Model) applySetup() (tea.Model, tea.Cmd) {
	switch {
	case len(m.brokersDraft) == 0:
		m.setupErr = "At least one broker is required"
		return m, nil
	case len(m.topicsDraft) == 0:
		m.setupErr = "Add at least one topic"
		return m, nil
	}

	next := m.cfg
	next.Version = config.CurrentVersion
	next.Brokers = append([]config.Broker(nil), m.brokersDraft...)
	for i := range next.Brokers {
		if next.Brokers[i].KeepAliveSecs < 5 {
			next.Brokers[i].KeepAliveSecs = 60
		}
	}
	next.Topics = append([]config.Topic(nil), m.topicsDraft...)
	// Keep one client id from the first save on: the persistent session and
	// own-message marking depend on it.
	if strings.TrimSpace(next.ClientID) == "" {
		next.ClientID = config.GenerateClientID()
	}
	if err := next.Validate(); err != nil {
		m.setupErr = err.Error()
		return m, nil
	}

	if m.OnApply != nil {
		if err := m.OnApply(next); err != nil {
			m.setupErr = err.Error()
			return m, nil
		}
	}

	m.cfg = next
	m.topics = next.Topics
	m.topicView = "" // a renamed or removed topic must not hide the feed
	m.conns = nil    // every broker reconnects
	m.setup = false
	m.configured = true
	m.setupErr = ""
	return m, nil
}

// renderSetup draws the configuration screen.
func (m Model) renderSetup(width int) string {
	if m.editingTopic || m.editingBrokerEntry {
		var content string
		if m.editingTopic {
			title := "Add topic"
			if m.topicIndex >= 0 {
				title = "Edit topic"
			}
			content = m.renderEditor(width, title, m.topicFields, m.topicFocus, m.topicErr)
		} else {
			title := "Add broker"
			if m.brokerEntryIndex >= 0 {
				title = "Edit broker"
			}
			content = m.renderEditor(width, title, m.brokerEntryFields, m.brokerEntryFocus, m.brokerEntryErr)
		}
		if width <= 0 {
			return content
		}
		return lipgloss.Place(width, 0, lipgloss.Center, lipgloss.Top, content)
	}

	box := panelStyle(width)

	intro := st.panelTitle.Render("Brokers and topics")
	if m.ConfigPath != "" {
		intro += "\n" + st.panelMuted.Render("Saved to "+m.ConfigPath)
	}

	sections := []string{intro, "", m.renderBrokerList(width), "", m.renderTopicList(), "", m.renderSetupKeys()}

	if m.setupErr != "" {
		sections = append(sections, "", st.panelError.Render(m.setupErr))
	}
	if m.configured {
		sections = append(sections, "", st.panelMuted.Render("esc returns to the feed"))
	}

	content := box.Render(lipgloss.JoinVertical(lipgloss.Left, sections...))
	if width <= 0 {
		return content
	}
	return lipgloss.Place(width, 0, lipgloss.Center, lipgloss.Top, content)
}

// renderSetupKeys lists the shortcuts available on the configuration screen.
func (m Model) renderSetupKeys() string {
	switch {
	case m.editingTopic:
		return strings.Join([]string{
			st.panelLabel.Render("KEYS"),
			st.panelMuted.Render("  tab / ↑↓   move between fields"),
			st.panelMuted.Render("  enter      next field, save on the last"),
			st.panelMuted.Render("  space      toggle notify / send"),
			st.panelMuted.Render("  space ←→   pick the broker"),
			st.panelMuted.Render("  ctrl+s     save topic"),
			st.panelMuted.Render("  esc        cancel"),
		}, "\n")
	case m.editingBrokerEntry:
		return strings.Join([]string{
			st.panelLabel.Render("KEYS"),
			st.panelMuted.Render("  tab / ↑↓   move between fields"),
			st.panelMuted.Render("  enter      next field, save on the last"),
			st.panelMuted.Render("  space      toggle clean session"),
			st.panelMuted.Render("  ctrl+s     save broker"),
			st.panelMuted.Render("  esc        cancel"),
		}, "\n")
	}
	item := "broker"
	if m.topicsFocused {
		item = "topic"
	}
	return strings.Join([]string{
		st.panelLabel.Render("KEYS"),
		st.panelMuted.Render("  tab        brokers ⇄ topics"),
		st.panelMuted.Render("  ↑↓         move"),
		st.panelMuted.Render("  a          add " + item),
		st.panelMuted.Render("  enter / e  edit " + item),
		st.panelMuted.Render("  x          delete " + item),
		st.panelMuted.Render("  ctrl+s     save and connect"),
		st.panelMuted.Render("  esc        cancel"),
	}, "\n")
}

// renderBrokerList draws the brokers with their URL and connection state.
func (m Model) renderBrokerList(width int) string {
	header := st.panelLabel.Render(fmt.Sprintf("Brokers (%d)", len(m.brokersDraft)))

	urlWidth := 0
	for _, broker := range m.brokersDraft {
		urlWidth = max(urlWidth, lipgloss.Width(broker.URL))
	}
	urlWidth = min(urlWidth, 40)

	var rows []string
	if len(m.brokersDraft) == 0 {
		rows = append(rows, st.panelMuted.Render("  none yet — press a to add one"))
	}
	for index, broker := range m.brokersDraft {
		marker := "  "
		style := st.panelText
		if !m.topicsFocused && index == m.brokerCursor {
			marker = st.panelAccent.Render("▸ ")
			style = style.Foreground(palette.CardFocus)
		}
		brokerURL := truncate(broker.URL, urlWidth)
		brokerURL += strings.Repeat(" ", urlWidth-lipgloss.Width(brokerURL))
		row := fmt.Sprintf("%s%-20s %s  %s", marker, truncate(broker.DisplayName(), 20), style.Render(brokerURL), m.renderBrokerState(broker.ID))
		rows = append(rows, truncateANSI(row, contentWidth(width)))
	}
	return strings.Join(append([]string{header}, rows...), "\n")
}

// renderBrokerState is a broker's connection state for the broker list: the
// running connection's state and error, or idle when it has no topics.
func (m Model) renderBrokerState(id string) string {
	if len(m.cfg.TopicsFor(id)) == 0 {
		return st.panelMuted.Render("idle (no topics)")
	}
	state := m.brokerState(id)
	text := dot(string(state.state)) + " " + st.panelText.Render(string(state.state))
	if state.err != nil {
		text += st.panelMuted.Render(" · " + state.err.Error())
	}
	return text
}

func (m Model) renderTopicList() string {
	header := st.panelLabel.Render(fmt.Sprintf("Topics (%d)", len(m.topicsDraft)))

	// Pad the filter column to the longest filter so qos and notify line up.
	filterWidth := 0
	for _, topic := range m.topicsDraft {
		filterWidth = max(filterWidth, lipgloss.Width(topic.Filter))
	}
	filterWidth = min(filterWidth, 40)

	var rows []string
	if len(m.topicsDraft) == 0 {
		rows = append(rows, st.panelMuted.Render("  none yet — press a to add one"))
	}
	for index, topic := range m.topicsDraft {
		marker := "  "
		style := st.panelText
		if m.topicsFocused && index == m.topicCursor {
			marker = st.panelAccent.Render("▸ ")
			style = style.Foreground(palette.CardFocus)
		}
		// Fixed-width tags so "send" lines up whether or not notify is on.
		notify := st.panelText.Render("        ")
		if topic.Notify {
			notify = "  " + st.panelAccent2.Render("notify")
		}
		if topic.PublishEnabled {
			notify += "  " + st.panelAccent.Render("send")
		}
		// Name the broker once there is more than one to tell apart.
		if len(m.brokersDraft) > 1 {
			notify += "  " + st.panelMuted.Render("on "+m.draftBrokerName(topic.Broker))
		}
		filter := truncate(topic.Filter, filterWidth)
		filter += strings.Repeat(" ", filterWidth-lipgloss.Width(filter))
		rows = append(rows,
			fmt.Sprintf("%s%-20s %s  qos %d%s",
				marker, truncate(topic.DisplayName(), 20), style.Render(filter), topic.QoS, notify))
	}
	return strings.Join(append([]string{header}, rows...), "\n")
}

// draftBrokerName is the display name of a broker in the setup draft.
func (m Model) draftBrokerName(id string) string {
	for _, broker := range m.brokersDraft {
		if broker.ID == id {
			return broker.DisplayName()
		}
	}
	return id
}

// renderEditor draws the add/edit form shared by topics and brokers. Secret
// fields are masked.
func (m Model) renderEditor(width int, title string, fields []setupField, focus int, errText string) string {
	labelStyle := st.panelMuted.Width(20)
	valueStyle := st.panelText

	rows := make([]string, 0, len(fields))
	for index, field := range fields {
		marker := "  "
		label := labelStyle
		if index == focus {
			marker = st.panelAccent.Render("▸ ")
			label = label.Foreground(palette.CardFocus).Bold(true)
		}
		value := field.value
		if field.secret && value != "" {
			value = strings.Repeat("•", utf8.RuneCountInString(value))
		}
		if index == focus {
			value += "█"
		}
		rows = append(rows, marker+label.Render(field.label)+" "+valueStyle.Render(wrapText(value, contentWidth(width)-26)))
	}

	box := panelStyle(width)

	sections := []string{st.panelTitle.Render(title), "", strings.Join(rows, "\n"), "", m.renderSetupKeys()}
	if errText != "" {
		sections = append(sections, "", st.panelError.Render(errText))
	}
	return box.Render(lipgloss.JoinVertical(lipgloss.Left, sections...))
}
