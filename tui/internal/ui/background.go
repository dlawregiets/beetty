package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// paintBackground repaints a rendered block with a solid background.
//
// Lip Gloss styles reset all attributes (SGR 0) at the end of every styled
// span, so a background applied to a container only survives until the first
// nested style — after that the line falls back to the terminal's background
// and looks striped. This re-applies the background prefix after every reset
// and pads each line to the block width so the whole panel is filled.
func paintBackground(block string, background hexColor) string {
	if background == "" || block == "" {
		return block
	}

	probe := lipgloss.NewStyle().Background(background).Render("x")
	index := strings.Index(probe, "x")
	if index <= 0 {
		// No colour support (tests, dumb terminals): leave the text alone.
		return block
	}
	prefix := probe[:index]
	suffix := probe[index+1:]
	if suffix == "" {
		suffix = ansi.ResetStyle
	}

	lines := strings.Split(block, "\n")
	width := 0
	for _, line := range lines {
		if w := lipgloss.Width(line); w > width {
			width = w
		}
	}

	for i, line := range lines {
		if w := lipgloss.Width(line); w < width {
			line += strings.Repeat(" ", width-w)
		}
		// Lip Gloss v2 ends spans with ansi.ResetStyle ("\x1b[m"); v1 and
		// glamour still emit "\x1b[0m". Both cut the background.
		line = strings.ReplaceAll(line, ansi.ResetStyle, ansi.ResetStyle+prefix)
		line = strings.ReplaceAll(line, "\x1b[0m", "\x1b[0m"+prefix)
		lines[i] = prefix + line + suffix
	}
	return strings.Join(lines, "\n")
}

// panelBox renders content on a solid background: the purple card unless
// another colour is set.
type panelBox struct {
	style      lipgloss.Style
	background hexColor
}

// Render draws the content inside the panel, background included.
func (p panelBox) Render(content string) string {
	background := p.background
	if background == "" {
		background = palette.Card
	}
	return paintBackground(p.style.Render(content), background)
}

// consoleStyle is a panel on the dark console colour, for log windows.
func consoleStyle(width int) panelBox {
	style := st.console
	if width > 0 {
		style = style.MaxWidth(width)
	}
	return panelBox{style: style, background: palette.Console}
}

// consoleInset draws text as a console-coloured block inside a card, wrapped
// to width.
func consoleInset(text string, width int) string {
	block := st.input.Width(width).Render(wrapText(text, max(10, width-2)))
	return paintBackground(block, palette.Console)
}
