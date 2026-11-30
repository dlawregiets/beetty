package ui

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dlawregiets/beetty/tui/internal/server"
)

const (
	aclFieldFilter = iota
	aclFieldAccess
	aclFieldCount
)

// handleACLListKey drives the rule list inside the user editor.
func (m Model) handleACLListKey(key string) (tea.Model, tea.Cmd) {
	rules := m.brokerUserACL
	switch key {
	case "up":
		if m.brokerACLCursor > 0 {
			m.brokerACLCursor--
		} else {
			m.brokerUserFocus = brokerUserFieldCount - 1
		}
	case "down":
		if m.brokerACLCursor < len(rules)-1 {
			m.brokerACLCursor++
		}
	case "a":
		m.openACLRuleEditor(-1)
	case "enter", "e":
		if len(rules) > 0 {
			m.openACLRuleEditor(m.brokerACLCursor)
		}
	case "x", "delete":
		if len(rules) > 0 {
			m.brokerUserACL = append(append([]server.ACLRule(nil), rules[:m.brokerACLCursor]...), rules[m.brokerACLCursor+1:]...)
			if m.brokerACLCursor >= len(m.brokerUserACL) && m.brokerACLCursor > 0 {
				m.brokerACLCursor--
			}
		}
	case "K", "shift+up":
		if i := m.brokerACLCursor; i > 0 && i < len(rules) {
			m.brokerUserACL = swapRules(rules, i, i-1)
			m.brokerACLCursor--
		}
	case "J", "shift+down":
		if i := m.brokerACLCursor; i < len(rules)-1 {
			m.brokerUserACL = swapRules(rules, i, i+1)
			m.brokerACLCursor++
		}
	}
	return m, nil
}

// swapRules returns a copy with two rules exchanged, so the running config's
// slice is never modified in place.
func swapRules(rules []server.ACLRule, i, j int) []server.ACLRule {
	out := append([]server.ACLRule(nil), rules...)
	out[i], out[j] = out[j], out[i]
	return out
}

func (m *Model) openACLRuleEditor(index int) {
	rule := server.ACLRule{Access: server.AccessReadWrite}
	if index >= 0 && index < len(m.brokerUserACL) {
		rule = m.brokerUserACL[index]
	}
	m.brokerACLEditing = true
	m.brokerACLIndex = index
	m.brokerACLFocus = aclFieldFilter
	m.brokerACLFilter = rule.Filter
	m.brokerACLAccess = rule.Access
	m.brokerErr = ""
}

// handleACLRuleKey drives the add/edit rule form.
func (m Model) handleACLRuleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "esc":
		m.brokerACLEditing = false
		m.brokerErr = ""
		return m, nil
	case "ctrl+s":
		return m.saveACLRule()
	case "enter":
		if m.brokerACLFocus == aclFieldCount-1 {
			return m.saveACLRule()
		}
		m.brokerACLFocus++
		return m, nil
	case "tab", "down", "shift+tab", "up":
		m.brokerACLFocus = (m.brokerACLFocus + 1) % aclFieldCount
		return m, nil
	}

	if m.brokerACLFocus == aclFieldAccess {
		switch key {
		case " ", "right", "l":
			m.brokerACLAccess = cycleAccess(m.brokerACLAccess, 1)
		case "left", "h":
			m.brokerACLAccess = cycleAccess(m.brokerACLAccess, -1)
		}
		return m, nil
	}

	switch {
	case key == "backspace":
		if m.brokerACLFilter != "" {
			_, size := utf8.DecodeLastRuneInString(m.brokerACLFilter)
			m.brokerACLFilter = m.brokerACLFilter[:len(m.brokerACLFilter)-size]
		}
	case msg.Type == tea.KeyRunes:
		m.brokerACLFilter += string(msg.Runes)
	case msg.Type == tea.KeySpace:
		m.brokerACLFilter += " "
	}
	return m, nil
}

func cycleAccess(current string, step int) string {
	levels := server.AccessLevels
	index := 0
	for i, level := range levels {
		if level == current {
			index = i
			break
		}
	}
	return levels[(index+step+len(levels))%len(levels)]
}

// saveACLRule validates the form with the broker's own rule check.
func (m Model) saveACLRule() (tea.Model, tea.Cmd) {
	rule := server.ACLRule{Filter: strings.TrimSpace(m.brokerACLFilter), Access: m.brokerACLAccess}
	if err := rule.Validate(); err != nil {
		m.brokerErr = capitalize(err.Error())
		return m, nil
	}
	rules := append([]server.ACLRule(nil), m.brokerUserACL...)
	if m.brokerACLIndex >= 0 && m.brokerACLIndex < len(rules) {
		rules[m.brokerACLIndex] = rule
	} else {
		rules = append(rules, rule)
		m.brokerACLCursor = len(rules) - 1
	}
	m.brokerUserACL = rules
	m.brokerACLEditing = false
	m.brokerErr = ""
	return m, nil
}

func capitalize(text string) string {
	r, size := utf8.DecodeRuneInString(text)
	if r == utf8.RuneError {
		return text
	}
	return string(unicode.ToUpper(r)) + text[size:]
}

// renderACLList draws the user's rules inside the user editor.
func (m Model) renderACLList(width int) string {
	focused := m.brokerUserFocus == brokerUserFocusACL
	label := st.panelLabel
	marker := "  "
	if focused {
		label = label.Foreground(palette.CardFocus)
		marker = st.panelAccent.Render("▸ ")
	}
	rows := []string{marker + label.Render(fmt.Sprintf("ACL rules (%d)", len(m.brokerUserACL))) +
		st.panelMuted.Render(" · first match wins · no match is denied")}
	if len(m.brokerUserACL) == 0 {
		empty := "  none: full access"
		if focused {
			empty += " · a adds a rule"
		}
		rows = append(rows, st.panelMuted.Render(empty))
	}
	available := contentWidth(width) - 14
	for index, rule := range m.brokerUserACL {
		prefix := "  "
		style := st.panelText
		if focused && index == m.brokerACLCursor {
			prefix = st.panelAccent.Render("› ")
			style = style.Foreground(palette.CardFocus)
		}
		rows = append(rows, prefix+st.panelMuted.Width(11).Render(rule.Access)+" "+style.Render(wrapText(rule.Filter, available)))
	}
	return strings.Join(rows, "\n")
}

// renderACLRuleEditor draws the add/edit rule form.
func (m Model) renderACLRuleEditor(width int) string {
	title := "Add ACL rule"
	if m.brokerACLIndex >= 0 {
		title = "Edit ACL rule"
	}
	labelStyle := st.panelMuted.Width(10)
	row := func(index int, labelText, value string) string {
		marker := "  "
		label := labelStyle
		if index == m.brokerACLFocus {
			marker = st.panelAccent.Render("▸ ")
			label = label.Foreground(palette.CardFocus).Bold(true)
		}
		return marker + label.Render(labelText) + " " + st.panelText.Render(value)
	}
	filter := m.brokerACLFilter
	if m.brokerACLFocus == aclFieldFilter {
		filter += "█"
	}
	access := m.brokerACLAccess
	if m.brokerACLFocus == aclFieldAccess {
		access = "◂ " + access + " ▸"
	}

	sections := []string{
		st.panelTitle.Render(title),
		"",
		row(aclFieldFilter, "Filter", wrapText(filter, contentWidth(width)-14)),
		row(aclFieldAccess, "Access", access),
		"",
		st.panelMuted.Render(wrapText("readwrite publish and receive · read subscribe and receive · write publish only · deny neither. Wildcards + and # work as in subscriptions.", contentWidth(width))),
		"",
		st.panelMuted.Render("space/←→ change access · enter next/save · esc cancel"),
	}
	if m.brokerErr != "" {
		sections = append(sections, "", st.panelError.Render(m.brokerErr))
	}

	content := panelStyle(width).Render(lipgloss.JoinVertical(lipgloss.Left, sections...))
	if width <= 0 {
		return content
	}
	return lipgloss.Place(width, 0, lipgloss.Center, lipgloss.Top, content)
}

// userAccessLines lists the users with their access, for the status screen.
func userAccessLines(cfg server.Config, fallback []string) []string {
	if len(cfg.Authentication.Users) == 0 {
		return fallback
	}
	lines := make([]string, 0, len(cfg.Authentication.Users))
	for _, user := range cfg.Authentication.Users {
		lines = append(lines, user.Username+" · "+user.AccessSummary())
	}
	return lines
}
