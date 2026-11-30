package ui

import (
	"fmt"
	"hash/fnv"

	"github.com/charmbracelet/lipgloss"
)

// topicColor gives each topic a bright accent: well-known prefixes get fixed
// colours and the rest hash into the palette.
func topicColor(topic string) lipgloss.Color {
	switch {
	case hasPrefix(topic, "opencode"):
		return palette.Pink
	case hasPrefix(topic, "beetty/share"):
		return palette.Cyan
	case hasPrefix(topic, "home/"):
		return palette.Special
	}
	colors := []lipgloss.Color{palette.Pink, palette.Cyan, palette.Special, palette.Yellow, palette.Lavender, palette.Orange}
	h := fnv.New32a()
	_, _ = h.Write([]byte(topic))
	return colors[int(h.Sum32())%len(colors)]
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func connectionColor(state string) lipgloss.Color {
	switch state {
	case "Connected":
		return palette.Special
	case "Connecting…", "Reconnecting":
		return palette.Yellow
	case "Error":
		return palette.Error
	default:
		return palette.Muted
	}
}

// dot renders the connection indicator.
func dot(state string) string {
	return lipgloss.NewStyle().Foreground(connectionColor(state)).Render("●")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}
