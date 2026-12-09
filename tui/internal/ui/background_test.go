package ui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestPaintBackgroundSurvivesNestedResets(t *testing.T) {
	m := newTestModel(t)
	m = mustUpdate(t, m, key("c")) // configuration screen

	view := m.view()
	probe := lipgloss.NewStyle().Background(palette.Card).Render("x")
	prefix := probe[:strings.Index(probe, "x")]
	if prefix == "" {
		t.Fatal("no background escape produced")
	}

	var panelLines int
	for line := range strings.SplitSeq(view, "\n") {
		if !strings.Contains(line, prefix) {
			continue
		}
		panelLines++
		resets := strings.Count(line, ansi.ResetStyle) + strings.Count(line, "\x1b[0m")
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
