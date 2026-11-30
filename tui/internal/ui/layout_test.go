package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dlawregiets/beetty/tui/internal/feed"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
)

func viewLines(m Model) []string {
	return strings.Split(plain(m.View()), "\n")
}

func TestFooterIsPinnedToTheBottom(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "hello"), At: m.Now()})

	screens := map[string]Model{
		"feed":  m,
		"help":  mustUpdate(t, m, key("?")),
		"setup": mustUpdate(t, m, key("c")),
		"broker": func() Model {
			b := m
			b.Broker = newFakeBroker()
			return mustUpdate(t, b, key("b"))
		}(),
	}
	for name, screen := range screens {
		lines := viewLines(screen)
		if len(lines) != 40 {
			t.Errorf("%s: view has %d lines, want the terminal height 40", name, len(lines))
			continue
		}
		if !strings.Contains(lines[39], "q quit") {
			t.Errorf("%s: last line should be the footer, got %q", name, lines[39])
		}
	}
}

func TestHelpPanelStartsBelowTheHeader(t *testing.T) {
	m := mustUpdate(t, newTestModel(t), key("?"))
	lines := viewLines(m)
	// Header, rule, spacer, then the card's top padding and its title.
	if !strings.Contains(lines[4], "Keys") {
		t.Errorf("help panel should start on line 4 like the other panels:\n%s", strings.Join(lines[:6], "\n"))
	}
	setup := viewLines(mustUpdate(t, newTestModel(t), key("c")))
	if !strings.Contains(setup[4], "Brokers and topics") {
		t.Errorf("setup panel should start on line 4:\n%s", strings.Join(setup[:6], "\n"))
	}
}

func TestUntitledMessageDoesNotRepeatTheTopic(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "opencode/x", Payload: envPayload("a", "Disk usage at 91%"), At: m.Now()})
	message, _ := m.Selected()

	row := plain(m.renderRow(message, false, 50))
	if strings.Count(row, "Ops") != 1 || !strings.Contains(row, "Disk usage at 91%") {
		t.Errorf("row should name the topic once and show the body:\n%s", row)
	}
	detail := plain(m.renderDetail(70, 30))
	if strings.Count(detail, "Ops") != 1 {
		t.Errorf("detail should name the topic once:\n%s", detail)
	}
}

func TestDetailShowsTheTopicPathOnce(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "opencode/x", Payload: `{"title":"Build finished","body":"ok"}`, At: m.Now()})
	detail := plain(m.renderDetail(70, 30))
	if strings.Count(detail, "opencode/x") != 1 {
		t.Errorf("detail should show the topic path once:\n%s", detail)
	}
	if !strings.Contains(detail, "Ops") {
		t.Errorf("detail should show the topic name:\n%s", detail)
	}
}

func TestInlineCodeIsNotPadded(t *testing.T) {
	out := plain(renderMarkdown("run `go test` now.", 60))
	if !strings.Contains(out, "run go test now.") {
		t.Errorf("inline code should sit flush with its text, got %q", out)
	}
}

func TestSetupTopicColumnsLineUp(t *testing.T) {
	cfg := testConfig()
	cfg.Topics[0].Filter = "a"
	cfg.Topics[1].Filter = "a/much/longer/filter/#"
	m := New(cfg, nil)
	m = mustUpdate(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m = mustUpdate(t, m, key("c"))
	column := -1
	for _, line := range viewLines(m) {
		index := strings.Index(line, "qos ")
		if index < 0 {
			continue
		}
		width := lipgloss.Width(line[:index])
		if column >= 0 && width != column {
			t.Errorf("qos column at %d, want %d: %q", width, column, line)
		}
		column = width
	}
	if column < 0 {
		t.Fatal("setup should list topics with their qos")
	}
}

func TestBrokerScreensShowKeyHintsOnce(t *testing.T) {
	m := brokerModel(t, newFakeBroker())
	m = mustUpdate(t, m, key("b"))
	if got := strings.Count(plain(m.View()), "l logs"); got != 1 {
		t.Errorf("broker status shows its hints %d times, want once", got)
	}
	m = mustUpdate(t, m, key("l"))
	if got := strings.Count(plain(m.View()), "esc back"); got != 1 {
		t.Errorf("broker logs shows its hints %d times, want once", got)
	}
}

func TestRowsAreCompactAndSelectionIsMarkedOnEveryLine(t *testing.T) {
	m := newTestModel(t)
	message := feed.Message{Topic: "opencode/x", TopicLabel: "Ops", Title: "Build finished", Body: "All tests passed", ReceivedAt: m.Now()}

	row := plain(m.renderRow(message, true, 50))
	lines := strings.Split(row, "\n")
	if len(lines) != 2 {
		t.Fatalf("row should take two lines, got %d:\n%s", len(lines), row)
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, "▌") {
			t.Errorf("selected row line should carry the marker: %q", line)
		}
	}
	for _, want := range []string{"Build finished", "Ops", "All tests passed", "12:00"} {
		if !strings.Contains(row, want) {
			t.Errorf("row missing %q:\n%s", want, row)
		}
	}
}

func TestFooterStaysPinnedWhenFiltering(t *testing.T) {
	m := newTestModel(t)
	m = mustUpdate(t, m, key("/"))
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	lines := viewLines(m)
	if len(lines) != 40 || !strings.Contains(lines[39], "q quit") {
		t.Errorf("filtering should keep the footer on the last line (%d lines)", len(lines))
	}
}

func TestBrokerFooterWithoutEmbeddedBrokerOnlyOffersBack(t *testing.T) {
	m := mustUpdate(t, brokerModel(t, nil), key("b"))
	lines := viewLines(m)
	footer := lines[len(lines)-1]
	if !strings.Contains(footer, "esc back") || strings.Contains(footer, "l logs") {
		t.Errorf("footer without a broker = %q", footer)
	}
}

func TestStatusBarNamesTheScreen(t *testing.T) {
	m := newTestModel(t)
	m = send(t, m, mqtt.Event{Broker: "default", Topic: "beetty/share", Payload: envPayload("a", "hello"), At: m.Now()})
	screens := map[string]Model{
		"FEED":  m,
		"KEYS":  mustUpdate(t, m, key("?")),
		"SETUP": mustUpdate(t, m, key("c")),
	}
	for want, screen := range screens {
		lines := viewLines(screen)
		footer := lines[len(lines)-1]
		if !strings.HasPrefix(strings.TrimSpace(footer), want) {
			t.Errorf("status bar should start with %s: %q", want, footer)
		}
		if !strings.Contains(footer, "12:00") || !strings.Contains(footer, "q quit") {
			t.Errorf("status bar should end with the clock and quit key: %q", footer)
		}
	}
}

func TestHeaderShowsLogoAndConnection(t *testing.T) {
	header := viewLines(newTestModel(t))[0]
	for _, want := range []string{"beetty", "v" + Version, "Connected", "2 topics", "0 messages"} {
		if !strings.Contains(header, want) {
			t.Errorf("header missing %q: %q", want, header)
		}
	}
}

func TestStatusBarFitsNarrowTerminals(t *testing.T) {
	m := mustUpdate(t, newTestModel(t), tea.WindowSizeMsg{Width: 40, Height: 20})
	for _, line := range viewLines(m) {
		if lipgloss.Width(line) > 40 {
			t.Errorf("line wider than the terminal (%d): %q", lipgloss.Width(line), line)
		}
	}
}

func TestEmptyFeedIsOneCentredDialog(t *testing.T) {
	view := plain(newTestModel(t).View())
	if !strings.Contains(view, "Listening for messages") {
		t.Fatalf("empty feed should say it is listening:\n%s", view)
	}
	if strings.Contains(view, "Select a message") {
		t.Errorf("empty feed should not show the detail placeholder:\n%s", view)
	}
}

func TestMarkdownUsesPaletteForCodeAndLinks(t *testing.T) {
	style := markdownStyle()
	if style.Code.Color == nil || *style.Code.Color != string(palette.Pink) {
		t.Error("inline code should be pink")
	}
	if style.Link.Color == nil || *style.Link.Color != string(palette.Special) {
		t.Error("links should be green")
	}
}
