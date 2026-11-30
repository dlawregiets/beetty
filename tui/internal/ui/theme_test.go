package ui

import (
	"math"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dlawregiets/beetty/tui/internal/config"
)

func luminance(color lipgloss.Color) float64 {
	hex := strings.TrimPrefix(string(color), "#")
	if len(hex) != 6 {
		return 0
	}
	channel := func(i int) float64 {
		v, err := strconv.ParseUint(hex[i:i+2], 16, 8)
		if err != nil {
			return 0
		}
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(0) + 0.7152*channel(2) + 0.0722*channel(4)
}

func contrast(a, b lipgloss.Color) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// onTerminal stands in for a typical dark terminal background.
const onTerminal = lipgloss.Color("#14232B")

func TestPaletteContrast(t *testing.T) {
	checks := []struct {
		name   string
		fg, bg lipgloss.Color
		min    float64
	}{
		// WCAG AA for normal text on cards and the status bar.
		{"card text", palette.CardText, palette.Card, 4.5},
		{"card muted", palette.CardMuted, palette.Card, 4.5},
		{"card focus", palette.CardFocus, palette.Card, 4.5},
		{"card key", palette.CardKey, palette.Card, 4.5},
		{"card error", palette.CardError, palette.Card, 4.5},
		{"bar text", palette.BarText, palette.Bar, 4.5},
		{"bar accent", palette.Yellow, palette.Bar, 4.5},
		// Bold labels on the coloured segments: the large-text bar.
		{"hot segment", palette.Nugget, palette.Hot, 3},
		{"violet segment", palette.Nugget, palette.Violet, 3},
		{"indigo segment", palette.Nugget, palette.Indigo, 3},
		// Text and accents on a dark terminal.
		{"text", palette.Text, onTerminal, 4.5},
		{"muted", palette.Muted, onTerminal, 4.5},
		{"error", palette.Error, onTerminal, 4.5},
	}
	for _, color := range []lipgloss.Color{palette.Pink, palette.Cyan, palette.Special, palette.Yellow, palette.Lavender, palette.Orange} {
		checks = append(checks, struct {
			name   string
			fg, bg lipgloss.Color
			min    float64
		}{"topic " + string(color), color, onTerminal, 4.5})
	}
	for _, check := range checks {
		if ratio := contrast(check.fg, check.bg); ratio < check.min {
			t.Errorf("%s: contrast %.2f < %.1f", check.name, ratio, check.min)
		}
	}
}

func TestPanelsArePurpleCards(t *testing.T) {
	if got := st.panel.GetBackground(); got != palette.Card {
		t.Errorf("panel background = %v, want %v", got, palette.Card)
	}
	if got := st.panel.GetForeground(); got != palette.CardText {
		t.Errorf("panel foreground = %v, want %v", got, palette.CardText)
	}
	if st.panel.GetBorderStyle() != (lipgloss.Border{}) {
		t.Error("cards are solid blocks without a border")
	}
}

func TestPanelAndBarStylesCarryTheirBackground(t *testing.T) {
	panelStyles := map[string]lipgloss.Style{
		"title": st.panelTitle, "text": st.panelText, "muted": st.panelMuted,
		"label": st.panelLabel, "accent": st.panelAccent, "accent2": st.panelAccent2,
		"error": st.panelError, "helpKey": st.panelHelpKey,
	}
	for name, style := range panelStyles {
		if got := style.GetBackground(); got != palette.Card {
			t.Errorf("panel %s background = %v, want %v", name, got, palette.Card)
		}
	}
	barStyles := map[string]lipgloss.Style{"text": st.barText, "accent": st.barAccent}
	for name, style := range barStyles {
		if got := style.GetBackground(); got != palette.Bar {
			t.Errorf("bar %s background = %v, want %v", name, got, palette.Bar)
		}
	}
}

func TestSetupKeepsTheConfigThemeField(t *testing.T) {
	// The TUI has one palette, but the field round-trips so saving from the
	// setup screen does not drop it from config.json.
	cfg := config.Default()
	cfg.Theme = "gruvbox"
	m, applied := setupModel(t, cfg)
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if m.setup {
		t.Fatalf("setup did not save: %v", m.setupErr)
	}
	if applied.Theme != "gruvbox" {
		t.Errorf("saved theme = %q, want gruvbox", applied.Theme)
	}
}

func TestThemeKeyNoLongerDoesAnything(t *testing.T) {
	m := newTestModel(t)
	before := m.View()
	if after := mustUpdate(t, m, key("t")).View(); after != before {
		t.Error("t should not change the view")
	}
}
