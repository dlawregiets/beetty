package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type helpGroup struct {
	title string
	keys  [][2]string
}

// renderHelp draws the key reference as a panel, two or three columns wide
// depending on the terminal.
func (m Model) renderHelp(width int) string {
	groups := []helpGroup{
		{"Feed", [][2]string{
			{"↑ ↓", "move between messages"},
			{"tab", "next topic view"},
			{"enter", "open the message"},
			{"esc", "back · clear filter"},
			{"/", "filter messages"},
			{"d / D", "dismiss one · all"},
			{"u", "undo dismissal"},
			{"p", "raw payload"},
		}},
		{"Screens", [][2]string{
			{"c", "brokers + topics"},
			{"b", "broker status"},
			{"s", "send a message"},
			{"?", "close help"},
			{"q", "quit"},
		}},
		{"Configuration", [][2]string{
			{"tab", "brokers · topics"},
			{"a e x", "add · edit · delete"},
			{"space", "toggle · pick broker"},
			{"K / J", "move an ACL rule"},
			{"ctrl+s", "save · restart"},
			{"esc", "cancel"},
		}},
	}

	render := func(group helpGroup) string {
		rows := []string{st.panelLabel.Render(strings.ToUpper(group.title))}
		for _, kv := range group.keys {
			rows = append(rows, " "+st.panelHelpKey.Render(fmt.Sprintf("%-8s", kv[0]))+" "+st.panelMuted.Render(kv[1]))
		}
		return strings.Join(rows, "\n")
	}

	var body string
	if width >= 110 {
		columns := make([]string, 0, len(groups))
		for _, group := range groups {
			columns = append(columns, render(group))
		}
		body = lipgloss.JoinHorizontal(lipgloss.Top, columns[0], "   ", columns[1], "   ", columns[2])
	} else {
		var blocks []string
		for _, group := range groups {
			if len(blocks) > 0 {
				blocks = append(blocks, "")
			}
			blocks = append(blocks, render(group))
		}
		body = strings.Join(blocks, "\n")
	}

	// Top-aligned and centred, like the other panels.
	panel := panelStyle(width).Render(st.panelTitle.Render("Keys") + "\n\n" + body)
	return lipgloss.Place(width, 0, lipgloss.Center, lipgloss.Top, panel)
}
