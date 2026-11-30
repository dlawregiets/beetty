package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dlawregiets/beetty/tui/internal/server"
)

// BrokerBridge is the embedded broker as the UI sees it. It is nil when beetty
// runs without --server.
type BrokerBridge interface {
	Config() server.Config
	Summary() (addresses, users []string)
	Logs() []string
	Restart(next server.Config) error
}

const (
	brokerFieldTCP = iota
	brokerFieldWS
	brokerFieldLog
	brokerFieldCount
)

const (
	brokerUserFieldName = iota
	brokerUserFieldPassword
	brokerUserFieldCount
	// brokerUserFocusACL is the focus position after the fields: the user's
	// ACL rule list.
	brokerUserFocusACL = brokerUserFieldCount
)

// openBrokerScreen shows the embedded broker status.
func (m *Model) openBrokerScreen() {
	m.setup = false
	m.editingTopic = false
	m.brokerScreen = true
	m.brokerEditing = false
	m.brokerLogs = false
	m.brokerErr = ""
}

// openBrokerEditor prefills the broker form from the running configuration.
func (m *Model) openBrokerEditor() {
	if m.Broker == nil {
		m.brokerErr = "No embedded broker is running; start beetty with --server"
		return
	}
	cfg := m.Broker.Config()
	m.brokerDraft = cfg
	m.brokerFields = []setupField{
		{label: "TCP listen", value: cfg.TCP.Address},
		{label: "WebSocket listen", value: cfg.WebSocket.Address},
		{label: "Log level", value: cfg.LogLevel},
	}
	m.brokerUsers = append([]server.User(nil), cfg.Authentication.Users...)
	m.brokerUserCursor = 0
	m.brokerFocus = 0
	m.brokerUsersFocused = false
	m.brokerEditing = true
	m.brokerErr = ""
}

// handleBrokerStatusKey drives the status screen.
func (m Model) handleBrokerStatusKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.brokerLogs {
		switch msg.String() {
		case "esc", "l":
			m.brokerLogs = false
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}
		return m, nil
	}

	switch msg.String() {
	case "esc", "b":
		m.brokerScreen = false
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "e":
		m.openBrokerEditor()
	case "l":
		if m.Broker != nil {
			m.brokerLogs = true
		}
	}
	return m, nil
}

// handleBrokerKey drives the broker configuration form.
func (m Model) handleBrokerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.brokerUserEditing {
		return m.handleBrokerUserKey(msg)
	}

	key := msg.String()
	switch key {
	case "esc":
		m.brokerEditing = false
		return m, nil
	case "ctrl+s":
		return m.saveBroker()
	case "tab":
		if m.brokerUsersFocused {
			m.brokerUsersFocused = false
			m.brokerFocus = 0
		} else if m.brokerFocus == brokerFieldCount-1 {
			m.brokerUsersFocused = true
			m.brokerUserCursor = 0
		} else {
			m.brokerFocus++
		}
		return m, nil
	case "shift+tab":
		if m.brokerUsersFocused {
			m.brokerUsersFocused = false
			m.brokerFocus = brokerFieldCount - 1
		} else if m.brokerFocus == 0 {
			m.brokerUsersFocused = true
			if n := len(m.brokerUsers); n > 0 {
				m.brokerUserCursor = n - 1
			}
		} else {
			m.brokerFocus--
		}
		return m, nil
	}

	if m.brokerUsersFocused {
		switch key {
		case "up":
			if m.brokerUserCursor > 0 {
				m.brokerUserCursor--
			}
		case "down":
			if m.brokerUserCursor < len(m.brokerUsers)-1 {
				m.brokerUserCursor++
			}
		case "a":
			m.openBrokerUserEditor(-1)
		case "enter", "e":
			if len(m.brokerUsers) > 0 {
				m.openBrokerUserEditor(m.brokerUserCursor)
			}
		case "x", "delete":
			if len(m.brokerUsers) > 0 {
				m.brokerUsers = append(m.brokerUsers[:m.brokerUserCursor], m.brokerUsers[m.brokerUserCursor+1:]...)
				if m.brokerUserCursor >= len(m.brokerUsers) && m.brokerUserCursor > 0 {
					m.brokerUserCursor--
				}
			}
		}
		return m, nil
	}

	switch key {
	case "up":
		if m.brokerFocus > 0 {
			m.brokerFocus--
		}
	case "down":
		if m.brokerFocus == brokerFieldCount-1 {
			m.brokerUsersFocused = true
			m.brokerUserCursor = 0
		} else {
			m.brokerFocus++
		}
	case "backspace":
		value := m.brokerFields[m.brokerFocus].value
		if value != "" {
			_, size := utf8.DecodeLastRuneInString(value)
			m.brokerFields[m.brokerFocus].value = value[:len(value)-size]
		}
	default:
		if msg.Type == tea.KeyRunes {
			m.brokerFields[m.brokerFocus].value += string(msg.Runes)
		}
	}
	return m, nil
}

func (m *Model) openBrokerUserEditor(index int) {
	user := server.User{}
	if index >= 0 && index < len(m.brokerUsers) {
		user = m.brokerUsers[index]
	}
	m.brokerUserEditing = true
	m.brokerUserIndex = index
	m.brokerUserFocus = 0
	m.brokerUserFields = []setupField{
		{label: "Username", value: user.Username},
		{label: "Password", value: user.Password, secret: true},
	}
	m.brokerUserACL = append([]server.ACLRule(nil), user.ACL...)
	m.brokerACLCursor = 0
	m.brokerACLEditing = false
	m.brokerErr = ""
}

func (m Model) handleBrokerUserKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.brokerACLEditing {
		return m.handleACLRuleKey(msg)
	}
	key := msg.String()
	const positions = brokerUserFocusACL + 1
	switch key {
	case "esc":
		m.brokerUserEditing = false
		return m, nil
	case "ctrl+s":
		return m.saveBrokerUser()
	case "tab":
		m.brokerUserFocus = (m.brokerUserFocus + 1) % positions
		return m, nil
	case "shift+tab":
		m.brokerUserFocus = (m.brokerUserFocus + positions - 1) % positions
		return m, nil
	}
	if m.brokerUserFocus == brokerUserFocusACL {
		return m.handleACLListKey(key)
	}
	switch key {
	case "enter":
		if m.brokerUserFocus == brokerUserFieldCount-1 {
			return m.saveBrokerUser()
		}
		m.brokerUserFocus++
		return m, nil
	case "down":
		m.brokerUserFocus = (m.brokerUserFocus + 1) % positions
		return m, nil
	case "up":
		m.brokerUserFocus = (m.brokerUserFocus + positions - 1) % positions
		return m, nil
	case "backspace":
		value := m.brokerUserFields[m.brokerUserFocus].value
		if value != "" {
			_, size := utf8.DecodeLastRuneInString(value)
			m.brokerUserFields[m.brokerUserFocus].value = value[:len(value)-size]
		}
		return m, nil
	}
	if msg.Type == tea.KeyRunes {
		m.brokerUserFields[m.brokerUserFocus].value += string(msg.Runes)
	}
	return m, nil
}

func (m Model) saveBrokerUser() (tea.Model, tea.Cmd) {
	username := strings.TrimSpace(m.brokerUserFields[brokerUserFieldName].value)
	password := m.brokerUserFields[brokerUserFieldPassword].value
	switch {
	case username == "":
		m.brokerErr = "Username is required"
		return m, nil
	case password == "":
		m.brokerErr = "Password is required"
		return m, nil
	}
	for index, existing := range m.brokerUsers {
		if index != m.brokerUserIndex && existing.Username == username {
			m.brokerErr = "Another user already has this name"
			return m, nil
		}
	}
	user := server.User{Username: username, Password: password}
	if len(m.brokerUserACL) > 0 {
		user.ACL = append([]server.ACLRule(nil), m.brokerUserACL...)
	}
	if m.brokerUserIndex >= 0 && m.brokerUserIndex < len(m.brokerUsers) {
		m.brokerUsers[m.brokerUserIndex] = user
	} else {
		m.brokerUsers = append(m.brokerUsers, user)
		m.brokerUserCursor = len(m.brokerUsers) - 1
	}
	m.brokerUserEditing = false
	m.brokerErr = ""
	return m, nil
}

// saveBroker builds the config from the form and restarts the broker.
func (m Model) saveBroker() (tea.Model, tea.Cmd) {
	next := m.brokerDraft
	next.TCP.Address = strings.TrimSpace(m.brokerFields[brokerFieldTCP].value)
	next.WebSocket.Address = strings.TrimSpace(m.brokerFields[brokerFieldWS].value)
	next.LogLevel = strings.TrimSpace(m.brokerFields[brokerFieldLog].value)
	if next.LogLevel == "" {
		next.LogLevel = "info"
	}
	next.Authentication.Users = append([]server.User(nil), m.brokerUsers...)

	if m.Broker == nil {
		m.brokerErr = "No embedded broker is running"
		return m, nil
	}
	if err := m.Broker.Restart(next); err != nil {
		m.brokerErr = err.Error()
		return m, nil
	}
	m.brokerDraft = next
	m.brokerEditing = false
	m.brokerScreen = false
	m.brokerErr = ""
	return m, nil
}

// renderBrokerStatus draws the embedded broker screen.
func (m Model) renderBrokerStatus(width int) string {
	box := panelStyle(width)

	title := st.panelTitle.Render("Embedded broker")
	var lines []string
	if m.Broker == nil {
		lines = append(lines,
			st.panelMuted.Render("Not running."),
			"",
			st.panelMuted.Render("Start beetty with --server to embed a broker."),
		)
	} else {
		addresses, users := m.Broker.Summary()
		cfg := m.Broker.Config()
		logs := m.Broker.Logs()
		recent := tail(logs, 3)
		available := contentWidth(width)
		logText := "(none yet)"
		if len(recent) > 0 {
			logText = strings.Join(recent, "\n")
		}
		// Logs sit in a dark console inset, set apart from the purple card.
		logSection := consoleInset(logText, available)
		lines = append(lines,
			st.panelLabel.Render("LISTENERS")+"\n"+st.panelMuted.Render(wrapText(strings.Join(addresses, "\n"), available)),
			"",
			st.panelLabel.Render("USERS")+"\n"+st.panelMuted.Render(wrapText(strings.Join(userAccessLines(cfg, users), "\n"), available)),
			"",
			st.panelLabel.Render("LOG LEVEL")+"\n"+st.panelMuted.Render(cfg.LogLevel),
			"",
			st.panelLabel.Render("RECENT LOGS")+"\n"+logSection,
		)
	}
	// Key hints live in the footer.
	content := box.Render(lipgloss.JoinVertical(lipgloss.Left, append([]string{title, ""}, lines...)...))
	if width <= 0 {
		return content
	}
	return lipgloss.Place(width, 0, lipgloss.Center, lipgloss.Top, content)
}

// renderBrokerLogs draws the captured broker log.
func (m Model) renderBrokerLogs(width int) string {
	box := consoleStyle(width)

	var lines []string
	if m.Broker == nil {
		lines = []string{st.consoleText.Render("No embedded broker is running.")}
	} else {
		logs := tail(m.Broker.Logs(), 18)
		if len(logs) == 0 {
			lines = []string{st.consoleText.Render("No log lines yet.")}
		} else {
			available := contentWidth(width)
			for _, line := range logs {
				for _, wrapped := range strings.Split(wrapText(line, available), "\n") {
					lines = append(lines, st.consoleText.Render(wrapped))
				}
			}
		}
	}

	content := box.Render(lipgloss.JoinVertical(lipgloss.Left,
		st.consoleTitle.Render("Broker logs"),
		"",
		strings.Join(lines, "\n"),
	))
	if width <= 0 {
		return content
	}
	return lipgloss.Place(width, 0, lipgloss.Center, lipgloss.Top, content)
}

// tail returns the last n entries.
func tail(lines []string, n int) []string {
	if n <= 0 || len(lines) == 0 {
		return nil
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}

// renderBrokerEditor draws the broker configuration form.
func (m Model) renderBrokerEditor(width int) string {
	if m.brokerUserEditing {
		return m.renderBrokerUserEditor(width)
	}

	labelStyle := st.panelMuted.Width(24)
	valueStyle := st.panelText
	var rows []string
	for index, field := range m.brokerFields {
		marker := "  "
		label := labelStyle
		if !m.brokerUsersFocused && index == m.brokerFocus {
			marker = st.panelAccent.Render("▸ ")
			label = label.Foreground(palette.CardFocus).Bold(true)
		}
		value := field.value
		if !m.brokerUsersFocused && index == m.brokerFocus {
			value += "█"
		}
		rows = append(rows, marker+label.Render(field.label)+" "+valueStyle.Render(wrapText(value, contentWidth(width)-26)))
	}

	userRows := []string{st.panelLabel.Render(fmt.Sprintf("Users (%d)", len(m.brokerUsers)))}
	if len(m.brokerUsers) == 0 {
		userRows = append(userRows, st.panelMuted.Render("  none yet — press a to add one"))
	}
	for index, user := range m.brokerUsers {
		marker := "  "
		style := st.panelText
		if m.brokerUsersFocused && index == m.brokerUserCursor {
			marker = st.panelAccent.Render("▸ ")
			style = style.Foreground(palette.CardFocus)
		}
		userRows = append(userRows, marker+style.Render(user.Username))
	}

	sections := []string{
		st.panelTitle.Render("Broker configuration"),
		"",
		strings.Join(rows, "\n"),
		"",
		strings.Join(userRows, "\n"),
		"",
		st.panelMuted.Render("a add user · enter edit · x delete · ctrl+s save & restart · esc cancel"),
	}
	if m.brokerErr != "" {
		sections = append(sections, "", st.panelError.Render(m.brokerErr))
	}

	box := panelStyle(width)
	content := box.Render(lipgloss.JoinVertical(lipgloss.Left, sections...))
	if width <= 0 {
		return content
	}
	return lipgloss.Place(width, 0, lipgloss.Center, lipgloss.Top, content)
}

// renderBrokerUserEditor draws the add/edit user form.
func (m Model) renderBrokerUserEditor(width int) string {
	if m.brokerACLEditing {
		return m.renderACLRuleEditor(width)
	}
	labelStyle := st.panelMuted.Width(14)
	valueStyle := st.panelText

	title := "Add user"
	if m.brokerUserIndex >= 0 {
		title = "Edit user"
	}
	var rows []string
	for index, field := range m.brokerUserFields {
		marker := "  "
		label := labelStyle
		if index == m.brokerUserFocus {
			marker = st.panelAccent.Render("▸ ")
			label = label.Foreground(palette.CardFocus).Bold(true)
		}
		value := field.value
		if field.secret && value != "" {
			value = strings.Repeat("•", utf8.RuneCountInString(value))
		}
		if index == m.brokerUserFocus {
			value += "█"
		}
		rows = append(rows, marker+label.Render(field.label)+" "+valueStyle.Render(value))
	}

	sections := []string{st.panelTitle.Render(title), "", strings.Join(rows, "\n"), "",
		m.renderACLList(width), ""}
	if m.brokerUserFocus == brokerUserFocusACL {
		sections = append(sections, st.panelMuted.Render("a add rule · enter edit · x delete · K/J move · ctrl+s save · esc cancel"))
	} else {
		sections = append(sections, st.panelMuted.Render("enter next/save · tab ACL rules · ctrl+s save · esc cancel"))
	}
	if m.brokerErr != "" {
		sections = append(sections, "", st.panelError.Render(m.brokerErr))
	}

	box := panelStyle(width)
	content := box.Render(lipgloss.JoinVertical(lipgloss.Left, sections...))
	if width <= 0 {
		return content
	}
	return lipgloss.Place(width, 0, lipgloss.Center, lipgloss.Top, content)
}
