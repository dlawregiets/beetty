package ui

import (
	"regexp"
	"strings"
	"sync"

	"github.com/charmbracelet/glamour"
	glamouransi "github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"
)

// renderers caches glamour renderers per wrap width; building one parses the
// style sheet, which is too expensive to repeat on every frame.
var (
	rendererMu sync.Mutex
	renderers  = map[int]*glamour.TermRenderer{}
)

func markdownRenderer(width int) *glamour.TermRenderer {
	rendererMu.Lock()
	defer rendererMu.Unlock()
	if renderer, ok := renderers[width]; ok {
		return renderer
	}
	renderer, err := glamour.NewTermRenderer(
		glamour.WithStyles(markdownStyle()),
		glamour.WithWordWrap(max(20, width)),
	)
	if err != nil {
		renderers[width] = nil
		return nil
	}
	renderers[width] = renderer
	return renderer
}

// markdownStyle is glamour's dark style without the spaces it pads inline
// code with, which otherwise leave a gap before trailing punctuation.
func markdownStyle() glamouransi.StyleConfig {
	style := styles.DarkStyleConfig
	style.Code.Prefix = ""
	style.Code.Suffix = ""
	// Match the palette: pink code on a dark chip, green links.
	style.Code.Color = colorRef(palette.Pink)
	style.Code.BackgroundColor = colorRef(palette.Code)
	style.Link.Color = colorRef(palette.Special)
	style.LinkText.Color = colorRef(palette.Cyan)
	return style
}

func colorRef(color lipgloss.Color) *string {
	value := string(color)
	return &value
}

// renderMarkdown renders a message body as styled Markdown, falling back to the
// raw text when the renderer is unavailable.
func renderMarkdown(body string, width int) string {
	renderer := markdownRenderer(width)
	if renderer == nil {
		return body
	}
	out, err := renderer.Render(escapeHTML(body))
	if err != nil {
		return body
	}
	// glamour indents the document by two columns; align it with the pane. The
	// margin can sit before or after the leading colour escape.
	lines := strings.Split(strings.Trim(out, "\n"), "\n")
	for index, line := range lines {
		line = strings.TrimPrefix(line, "  ")
		line = leadingMargin.ReplaceAllString(line, "$1")
		lines[index] = strings.TrimRight(line, " ")
	}
	return strings.Join(lines, "\n")
}

var leadingMargin = regexp.MustCompile(`^((?:\x1b\[[0-9;]*m)+)  `)

var (
	fenceLine = regexp.MustCompile("^ {0,3}(```|~~~)")
	// autolink matches <scheme:...> and <user@host>, which stay links.
	autolink = regexp.MustCompile(`^<(?:[A-Za-z][A-Za-z0-9+.-]{1,31}:[^\s<>]*|[^\s@<>]+@[^\s@<>]+)>`)
)

// escapeHTML makes '<' literal so text such as "<ok>" is shown instead of
// being dropped as raw HTML, which glamour does not render. Code blocks, code
// spans and autolinks are left alone, since escapes would show there.
func escapeHTML(body string) string {
	lines := strings.Split(body, "\n")
	fence := ""
	indented := false
	for i, line := range lines {
		if match := fenceLine.FindStringSubmatch(line); match != nil {
			switch fence {
			case "":
				fence = match[1]
			case match[1]:
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		// An indented code block starts after a blank line (or at the top)
		// and runs while lines stay indented.
		isIndented := strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")
		if isIndented && (indented || i == 0 || strings.TrimSpace(lines[i-1]) == "") {
			indented = true
			continue
		}
		indented = false
		lines[i] = escapeLine(line)
	}
	return strings.Join(lines, "\n")
}

// escapeLine escapes '<' outside code spans, existing escapes and autolinks.
func escapeLine(line string) string {
	var out strings.Builder
	for i := 0; i < len(line); {
		switch line[i] {
		case '`':
			run := len(line[i:]) - len(strings.TrimLeft(line[i:], "`"))
			ticks := line[i : i+run]
			if end := strings.Index(line[i+run:], ticks); end >= 0 {
				stop := i + run + end + run
				out.WriteString(line[i:stop])
				i = stop
				continue
			}
			out.WriteString(ticks)
			i += run
		case '\\':
			end := min(i+2, len(line))
			out.WriteString(line[i:end])
			i = end
		case '<':
			if link := autolink.FindString(line[i:]); link != "" {
				out.WriteString(link)
				i += len(link)
				continue
			}
			out.WriteString(`\<`)
			i++
		default:
			out.WriteByte(line[i])
			i++
		}
	}
	return out.String()
}

var (
	imagePattern   = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	linkPattern    = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	headingPattern = regexp.MustCompile(`(?m)^\s{0,3}#{1,6}\s*`)
	listPattern    = regexp.MustCompile(`(?m)^\s*(?:[-*+]|\d+\.)\s+`)
	quotePattern   = regexp.MustCompile(`(?m)^\s*>\s?`)
	codeFence      = regexp.MustCompile("(?m)^\\s*```.*$")
	emphasis       = strings.NewReplacer("**", "", "__", "", "*", "", "_", "", "~~", "", "`", "")
)

// markdownToText flattens Markdown for the one-line list preview, mirroring how
// the Flutter list shows the body without formatting.
func markdownToText(body string) string {
	text := body
	text = codeFence.ReplaceAllString(text, "")
	text = imagePattern.ReplaceAllString(text, "$1")
	text = linkPattern.ReplaceAllString(text, "$1")
	text = headingPattern.ReplaceAllString(text, "")
	text = listPattern.ReplaceAllString(text, "")
	text = quotePattern.ReplaceAllString(text, "")
	text = emphasis.Replace(text)
	return strings.Join(strings.Fields(text), " ")
}
