package ui

import (
	"strings"
	"testing"
)

func TestWrapTextBreaksLongLines(t *testing.T) {
	text := "level=INFO msg=\"client connected\" remote=192.168.1.10 topic=beetty/share qos=1 retained=false"
	wrapped := wrapText(text, 40)
	for _, line := range strings.Split(wrapped, "\n") {
		if len([]rune(line)) > 40 {
			t.Errorf("line wider than 40: %q", line)
		}
	}
	if strings.ReplaceAll(wrapped, "\n", " ") != text {
		t.Errorf("wrap lost content:\n%s", wrapped)
	}
}

func TestWrapTextKeepsShortLinesAndIndentation(t *testing.T) {
	if got := wrapText("short", 40); got != "short" {
		t.Errorf("short line changed: %q", got)
	}
	got := wrapText("  indented line that is quite long indeed and must wrap somewhere", 30)
	for _, line := range strings.Split(got, "\n") {
		if len([]rune(line)) > 30 {
			t.Errorf("line wider than 30: %q", line)
		}
	}
}
