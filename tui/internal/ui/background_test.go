package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// withTrueColor forces a colour-capable profile so background escapes are
// emitted, restoring the previous profile afterwards.
func withTrueColor(t *testing.T) {
	t.Helper()
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })
}

func TestPaintBackgroundSurvivesNestedResets(t *testing.T) {
	withTrueColor(t)

	m := newTestModel(t)
	m = mustUpdate(t, m, key("c")) // configuration screen

	view := m.View()
	probe := lipgloss.NewStyle().Background(palette.Card).Render("x")
	prefix := probe[:strings.Index(probe, "x")]
	if prefix == "" {
		t.Fatal("no background escape produced")
	}

	var panelLines int
	for _, line := range strings.Split(view, "\n") {
		if !strings.Contains(line, prefix) {
			continue
		}
		panelLines++
		resets := strings.Count(line, "\x1b[0m")
		bgs := strings.Count(line, prefix)
		if bgs < resets {
			t.Errorf("panel line loses its background after a reset (bg=%d resets=%d): %q", bgs, resets, line)
		}
	}
	if panelLines == 0 {
		t.Fatal("no panel lines rendered")
	}
}

func TestPaintBackgroundFillsLineWidth(t *testing.T) {
	withTrueColor(t)
	block := "ab\nlonger line"
	painted := paintBackground(block, palette.Card)
	lines := strings.Split(painted, "\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %d", len(lines))
	}
	// Every line is padded to the widest line.
	if lipgloss.Width(lines[0]) != lipgloss.Width(lines[1]) {
		t.Errorf("lines not padded equally: %d vs %d", lipgloss.Width(lines[0]), lipgloss.Width(lines[1]))
	}
}

func TestPaintBackgroundIsNoOpWithoutColour(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	const block = "plain text"
	if got := paintBackground(block, palette.Card); got != block {
		t.Errorf("ascii profile should leave the block untouched, got %q", got)
	}
}
