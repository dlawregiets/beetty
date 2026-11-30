package ui

import "strings"

// wrapText soft-wraps plain text to width columns, preferring spaces. Styled
// strings must be wrapped before styling; this helper does not parse ANSI.
func wrapText(text string, width int) string {
	if width <= 0 {
		return text
	}
	var out []string
	for _, line := range strings.Split(text, "\n") {
		out = append(out, wrapLine(line, width)...)
	}
	return strings.Join(out, "\n")
}

func wrapLine(line string, width int) []string {
	runes := []rune(line)
	if len(runes) <= width {
		return []string{line}
	}
	var chunks []string
	for len(runes) > width {
		cut := width
		for i := width - 1; i > width/2; i-- {
			if runes[i] == ' ' {
				cut = i
				break
			}
		}
		chunks = append(chunks, strings.TrimRight(string(runes[:cut]), " "))
		runes = []rune(strings.TrimLeft(string(runes[cut:]), " "))
	}
	if len(runes) > 0 {
		chunks = append(chunks, string(runes))
	}
	return chunks
}

// contentWidth is the usable width inside a themed panel (border + padding).
func contentWidth(width int) int {
	w := width - 8
	if w < 24 {
		w = 24
	}
	return w
}
