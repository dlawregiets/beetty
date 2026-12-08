package ui

import (
	"io"
	"maps"
	"os"
	"runtime/debug"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/feed"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
	"github.com/dlawregiets/beetty/tui/internal/server"
)

// Version is stamped by the release build (.github/workflows/release.yml).
var Version = "dev"

func init() {
	// A release build keeps the version its ldflags set; a plain local build
	// reports its vcs state instead, so it cannot pass for a release.
	info, _ := debug.ReadBuildInfo()
	Version = buildVersion(Version, info)
}

// buildVersion returns the version to report. A build that stamped one keeps
// it; otherwise a module version (`go install ...@v1.2.3`) wins, and a build
// from a checkout names its commit, marked dirty with uncommitted changes.
func buildVersion(stamped string, info *debug.BuildInfo) string {
	if (stamped != "dev" && stamped != "") || info == nil {
		return stamped
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return strings.TrimPrefix(v, "v")
	}
	var revision, modified string
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			modified = setting.Value
		}
	}
	version := "dev"
	if len(revision) > 7 {
		revision = revision[:7]
	}
	if revision != "" {
		version += "-" + revision
	}
	if modified == "true" {
		version += "-dirty"
	}
	return version
}

// StateMsg carries a connection state change of one broker (by id) from the
// MQTT layer.
type StateMsg struct {
	Broker string
	State  mqtt.State
	Err    error
}

// connState is one broker's last reported connection state.
type connState struct {
	state mqtt.State
	err   error
}

// EventMsg carries a received publish.
type EventMsg struct {
	Event mqtt.Event
}

type tickMsg time.Time

// undoTimeoutMsg clears the undo prompt once its window expires.
type undoTimeoutMsg struct{ ids []string }

// undoWindow matches the graphical clients' dismiss snackbar. It is a var so
// tests can shorten it.
var undoWindow = 5 * time.Second

// Model is the Bubble Tea model for the feed.
type Model struct {
	cfg    config.Config
	topics []config.Topic
	store  *feed.Store

	Events <-chan mqtt.Event
	States <-chan StateMsg
	Bell   io.Writer
	Now    func() time.Time

	// Notify shows a desktop notification; provided by the binary. It may
	// block, so the model only calls it from a command.
	Notify func(title, body string)

	width, height int
	// conns holds each broker's state by id; a broker not reported yet is
	// connecting. It is replaced, never mutated, so model copies stay apart.
	conns map[string]connState

	cursor    int
	detail    bool
	filter    string
	filtering bool
	// topicView narrows the feed to one topic label; empty shows every topic.
	topicView   string
	showPayload bool
	help        bool

	undoIDs   []string
	undoLabel string

	// Setup screen (opened on startup when no usable config exists, or with c).
	setup         bool
	setupErr      string
	configured    bool
	brokersDraft  []config.Broker
	brokerCursor  int
	topicsDraft   []config.Topic
	topicsFocused bool // false: the broker list has focus
	topicCursor   int

	// Broker editor (one MQTT broker of the client config), opened from the
	// setup screen.
	editingBrokerEntry bool
	brokerEntryIndex   int
	brokerEntryFocus   int
	brokerEntryFields  []setupField
	brokerEntryErr     string

	// Topic editor, opened from the setup screen.
	editingTopic bool
	topicIndex   int
	topicFocus   int
	topicFields  []setupField
	topicErr     string
	// topicBrokerIndex is the broker picked in the topic editor, an index
	// into brokersDraft.
	topicBrokerIndex int

	// Broker is the embedded broker, nil when beetty runs without --server.
	Broker BrokerBridge

	// Broker screens.
	brokerScreen       bool
	brokerLogs         bool
	brokerEditing      bool
	brokerDraft        server.Config
	brokerFields       []setupField
	brokerFocus        int
	brokerUsers        []server.User
	brokerUsersFocused bool
	brokerUserCursor   int
	brokerUserEditing  bool
	brokerUserIndex    int
	brokerUserFocus    int
	brokerUserFields   []setupField
	// ACL rules of the user being edited; brokerUserFocus == brokerUserFocusACL
	// selects the rule list.
	brokerUserACL    []server.ACLRule
	brokerACLCursor  int
	brokerACLEditing bool
	brokerACLIndex   int
	brokerACLFocus   int
	brokerACLFilter  string
	brokerACLAccess  string
	brokerErr        string

	// Send screen and the status-bar notice it leaves behind.
	composing    bool
	composeTopic int
	composeText  string
	composeErr   string
	sending      bool
	notice       string
	noticeSeq    int

	// Publish sends a payload to a topic through the broker with the given
	// id; provided by the binary. It blocks, so the model only calls it from a
	// command.
	Publish func(brokerID, topic, payload string, qos int) error

	// ConfigPath is shown on the setup screen and never written by the model.
	ConfigPath string
	// OnApply persists the config and reconnects; provided by the binary.
	OnApply func(config.Config) error

	quitting bool
}

// New builds a model from a validated config.
func New(cfg config.Config, store *feed.Store) Model {
	if store == nil {
		store = feed.NewStore(cfg.Retention.MaxMessages)
	}
	return Model{
		cfg:    cfg,
		topics: cfg.Topics,
		store:  store,
		Bell:   os.Stdout,
		Now:    time.Now,
		// A model created with topics already has something to show, so the
		// setup screen is cancellable.
		configured: len(cfg.Topics) > 0,
	}
}

// Init starts waiting for MQTT events and a dedupe cleanup tick.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tickCmd()}
	if m.States != nil {
		cmds = append(cmds, waitStateCmd(m.States))
	}
	if m.Events != nil {
		cmds = append(cmds, waitEventCmd(m.Events))
	}
	return tea.Batch(cmds...)
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Minute, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func waitStateCmd(ch <-chan StateMsg) tea.Cmd {
	return func() tea.Msg { return <-ch }
}

func waitEventCmd(ch <-chan mqtt.Event) tea.Cmd {
	return func() tea.Msg { return EventMsg{Event: <-ch} }
}

// Update handles terminal input, MQTT events and connection changes.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

	case tea.KeyPressMsg:
		switch {
		case m.composing:
			return m.handleComposeKey(msg)
		case m.brokerEditing:
			return m.handleBrokerKey(msg)
		case m.brokerScreen:
			return m.handleBrokerStatusKey(msg)
		case m.setup:
			return m.handleSetupKey(msg)
		}
		return m.handleKey(msg)

	case tea.PasteMsg:
		// Bracketed paste is its own message in bubbletea v2; the text screens
		// take it as typed input.
		return m.Update(tea.KeyPressMsg{Code: tea.KeyExtended, Text: msg.Content})

	case StateMsg:
		conns := make(map[string]connState, len(m.conns)+1)
		maps.Copy(conns, m.conns)
		conns[msg.Broker] = connState{state: msg.State, err: msg.Err}
		m.conns = conns
		if m.States != nil {
			return m, waitStateCmd(m.States)
		}

	case EventMsg:
		cmd := m.receive(msg.Event)
		if m.Events != nil {
			return m, tea.Batch(cmd, waitEventCmd(m.Events))
		}
		return m, cmd

	case tickMsg:
		m.store.ForgetExpiredDedupe(m.Now())
		return m, tickCmd()

	case publishResultMsg:
		return m.published(msg)

	case noticeTimeoutMsg:
		if msg.seq == m.noticeSeq {
			m.notice = ""
		}
		return m, nil

	case undoTimeoutMsg:
		// Only clear the prompt this timeout belongs to; a newer dismissal may
		// have replaced it.
		if sameIDs(msg.ids, m.undoIDs) {
			m.undoIDs = nil
			m.undoLabel = ""
		}
		return m, nil
	}
	return m, nil
}

func (m *Model) receive(event mqtt.Event) tea.Cmd {
	// Only the topics of the broker the message arrived on can match it.
	topic, ok := matchTopic(m.cfg.TopicsFor(event.Broker), event.Topic)
	if !ok {
		return nil
	}
	message := feed.Build(topic, event.Topic, event.Payload, event.Retained, m.cfg.ClientID, event.At)
	stored, isNew := m.store.Add(message, time.Duration(topic.DedupeWindowSecs)*time.Second)
	if !isNew {
		return nil
	}
	if !feed.ShouldNotify(topic, stored.Retained, stored.Own) {
		return nil
	}
	if m.Bell != nil {
		_, _ = io.WriteString(m.Bell, "\a")
	}
	if m.Notify == nil {
		return nil
	}
	title, body := stored.Title, stored.Body
	notify := m.Notify
	return func() tea.Msg {
		notify(title, body)
		return nil
	}
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if m.help && (key == "esc" || key == "?") {
		m.help = false
		return m, nil
	}

	if m.filtering {
		switch key {
		case "esc":
			m.filtering = false
			m.filter = ""
			m.cursor = 0
		case "enter":
			m.filtering = false
		case "backspace":
			if m.filter != "" {
				_, size := utf8.DecodeLastRuneInString(m.filter)
				m.filter = m.filter[:len(m.filter)-size]
				m.cursor = 0
			}
		default:
			if text := msg.Key().Text; text != "" {
				m.filter += text
				m.cursor = 0
			}
		}
		return m, nil
	}

	switch key {
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "up", "k":
		m.move(-1)
	case "down", "j":
		m.move(1)
	case "g", "home":
		m.markReadAt(m.cursor)
		m.cursor = 0
	case "G", "end":
		m.markReadAt(m.cursor)
		m.cursor = len(m.visible()) - 1
	case "enter", "right", "l":
		m.detail = true
		// Opening a message is what marks it read; the wide layout's preview
		// pane does not, so a new arrival keeps its filled circle.
		if message, ok := m.Selected(); ok {
			m.store.MarkRead(message.ID)
		}
	case "esc", "left", "h":
		if m.detail {
			m.detail = false
		} else if m.filter != "" {
			m.filter = ""
			m.cursor = 0
		}
	case "/":
		m.filtering = true
		m.detail = false
	case "d":
		if cmd := m.dismissSelected(); cmd != nil {
			return m, cmd
		}
	case "tab":
		m.cycleTopic(1)
	case "shift+tab":
		m.cycleTopic(-1)
	case "D":
		m.undoIDs = m.store.DismissAll(m.topicView)
		m.undoLabel = plural(len(m.undoIDs), "message", "messages") + " dismissed"
		m.cursor = 0
		m.detail = false
		if len(m.undoIDs) > 0 {
			return m, undoTimeoutCmd(m.undoIDs)
		}
	case "u":
		if len(m.undoIDs) > 0 {
			m.store.RestoreAll(m.undoIDs)
			m.undoIDs = nil
			m.undoLabel = ""
		}
	case "c":
		m.OpenSetup()
	case "b":
		m.openBrokerScreen()
	case "s":
		m.openCompose()
	case "p":
		m.showPayload = !m.showPayload
	case "?":
		m.help = !m.help
	}
	return m, nil
}

// cycleTopic moves the feed's topic view through all topics, then each
// configured topic in order.
func (m *Model) cycleTopic(delta int) {
	views := m.topicViews()
	index := 0
	for i, view := range views {
		if view == m.topicView {
			index = i
		}
	}
	index = (index + delta + len(views)) % len(views)
	m.topicView = views[index]
	m.cursor = 0
}

// topicViews is the feed's topic filter order: all topics, then each
// configured topic label once, in config order.
func (m Model) topicViews() []string {
	views := []string{""}
	for _, topic := range m.topics {
		label := topic.DisplayName()
		if label == "" {
			continue
		}
		seen := false
		for _, view := range views {
			seen = seen || view == label
		}
		if !seen {
			views = append(views, label)
		}
	}
	return views
}

func (m *Model) move(delta int) {
	visible := m.visible()
	if len(visible) == 0 {
		m.cursor = 0
		return
	}
	before := m.cursor
	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(visible) {
		m.cursor = len(visible) - 1
	}
	if m.cursor != before {
		// Moving off a message counts as reading it.
		m.markReadAt(before)
	}
}

// markReadAt flags the visible message at an index as read.
func (m *Model) markReadAt(index int) {
	visible := m.visible()
	if index >= 0 && index < len(visible) {
		m.store.MarkRead(visible[index].ID)
	}
}

func (m Model) visible() []feed.Message {
	return m.store.Filter(m.filter, m.topicView)
}

// Selected returns the message under the cursor.
func (m Model) Selected() (feed.Message, bool) {
	visible := m.visible()
	if m.cursor < 0 || m.cursor >= len(visible) {
		return feed.Message{}, false
	}
	return visible[m.cursor], true
}

func (m *Model) dismissSelected() tea.Cmd {
	selected, ok := m.Selected()
	if !ok {
		return nil
	}
	if !m.store.Dismiss(selected.ID) {
		return nil
	}
	m.undoIDs = []string{selected.ID}
	m.undoLabel = "Message dismissed"
	if m.cursor >= len(m.visible()) {
		m.cursor = max(0, len(m.visible())-1)
	}
	if len(m.visible()) == 0 {
		m.detail = false
	}
	return undoTimeoutCmd(m.undoIDs)
}

func undoTimeoutCmd(ids []string) tea.Cmd {
	// Copy so later mutations of the model's slice cannot change what this
	// timeout compares against.
	snapshot := append([]string(nil), ids...)
	return tea.Tick(undoWindow, func(time.Time) tea.Msg {
		return undoTimeoutMsg{ids: snapshot}
	})
}

func sameIDs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// View implements tea.Model; the screen is drawn full-window.
func (m Model) View() tea.View {
	view := tea.NewView(m.view())
	view.AltScreen = true
	return view
}

// view renders the whole screen.
func (m Model) view() string {
	if m.quitting {
		return ""
	}
	width := m.width
	if width <= 0 {
		width = 100
	}
	header := m.renderHeader(width)
	rule := m.rule(width)
	footer := m.renderFooter(width)

	// Header, rule, spacer and footer take four lines; the body fills the rest
	// so the footer always sits on the terminal's last line.
	bodyHeight := m.height - 4
	if bodyHeight < 5 {
		bodyHeight = 15
	}
	var body string
	switch {
	case m.help:
		body = m.renderHelp(width)
	case m.composing:
		body = m.renderCompose(width)
	case m.brokerEditing:
		body = m.renderBrokerEditor(width)
	case m.brokerScreen && m.brokerLogs:
		body = m.renderBrokerLogs(width)
	case m.brokerScreen:
		body = m.renderBrokerStatus(width)
	case m.setup:
		body = m.renderSetup(width)
	default:
		body = m.renderBody(width, bodyHeight)
	}
	if m.height > 0 {
		body = fitHeight(body, bodyHeight)
	}
	return strings.Join([]string{header, rule, "", body, footer}, "\n")
}

// fitHeight pads or clips a block to exactly height lines.
func fitHeight(block string, height int) string {
	lines := strings.Split(block, "\n")
	if len(lines) > height {
		lines = lines[:height]
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

// renderHeader draws the logo and version as status-bar segments, then the
// connection state and counts, over a purple rule.
func (m Model) renderHeader(width int) string {
	label, worst, detail := m.connSummary()
	sep := st.muted.Render(" · ")
	left := st.nuggetHot.Render("beetty") + st.nuggetViolet.Render("v"+Version) + "  " +
		dot(string(worst)) + " " + st.title.Render(label)
	if detail != "" {
		left += " " + st.muted.Render("("+detail+")")
	}
	left += sep +
		st.muted.Render(plural(len(m.topics), "topic", "topics")) + sep +
		st.muted.Render(plural(len(m.visible()), "message", "messages"))
	if m.filter != "" {
		left += sep + st.muted.Render("filter ") + lipgloss.NewStyle().Foreground(palette.Yellow).Render(m.filter)
	}
	return truncateANSI(left, width)
}

// truncateANSI clips a styled line to width cells.
func truncateANSI(line string, width int) string {
	if width <= 0 || lipgloss.Width(line) <= width {
		return line
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(line)
}

func (m Model) rule(width int) string {
	return lipgloss.NewStyle().Foreground(palette.Border).Render(strings.Repeat("─", max(1, width)))
}

func (m Model) renderBody(width, height int) string {
	if m.filtering || m.filter != "" {
		prefix := st.accent.Render("/")
		query := m.filter
		if m.filtering {
			query += "█"
		}
		return lipgloss.JoinVertical(
			lipgloss.Left,
			prefix+query,
			m.renderPanes(width, height-1),
		)
	}
	return m.renderPanes(width, height)
}

func (m Model) renderPanes(width, height int) string {
	if len(m.visible()) == 0 {
		bar := m.renderTopicBar(width)
		if bar == "" {
			// Nothing to list or open: one dialog across the whole screen.
			return lipgloss.Place(width, max(12, height), lipgloss.Center, lipgloss.Center, m.renderEmpty())
		}
		// Keep the topic bar, so an empty view can still be switched away from.
		room := max(8, height-lipgloss.Height(bar)-2)
		return bar + "\n\n" + lipgloss.Place(width, room, lipgloss.Center, lipgloss.Center, m.renderEmpty())
	}
	wide := width >= 100
	if wide {
		listWidth := min(max(width*40/100, 36), 72)
		detailWidth := width - listWidth - 3
		list := lipgloss.NewStyle().Width(listWidth).MaxHeight(height).Render(m.renderListColumn(listWidth, height))
		separator := lipgloss.NewStyle().Foreground(palette.Subtle).Render(" │ ")
		detail := lipgloss.NewStyle().Width(detailWidth).MaxHeight(height).Render(m.renderDetail(detailWidth, height))
		return lipgloss.JoinHorizontal(lipgloss.Top, list, separator, detail)
	}
	if m.detail {
		return m.renderDetail(width, height)
	}
	return m.renderListColumn(width, height)
}

// renderListColumn draws the message list under the topic bar.
func (m Model) renderListColumn(width, height int) string {
	bar := m.renderTopicBar(width)
	if bar == "" {
		return m.renderList(width, height)
	}
	room := max(1, height-lipgloss.Height(bar)-2)
	return bar + "\n\n" + m.renderList(width, room)
}

// renderTopicBar draws the topic chips above the message list: "All" first,
// then each configured topic, the viewed one highlighted. A topic tab carries
// a dot while another topic has unread messages. It returns nothing when no
// topic is configured.
func (m Model) renderTopicBar(width int) string {
	views := m.topicViews()
	if len(views) < 2 {
		return ""
	}
	chips := make([]string, 0, len(views))
	for _, view := range views {
		label := view
		if label == "" {
			label = "All"
		}
		style := st.chip
		switch {
		case view == m.topicView:
			style = st.chipActive
		case m.store.UnreadIn(view):
			// Another topic has messages you have not opened yet.
			label = "• " + label
		}
		chips = append(chips, style.Render(label))
	}
	return wrapChips(chips, width, " ")
}

func (m Model) renderList(width, height int) string {
	visible := m.visible()
	if len(visible) == 0 {
		return m.renderEmpty()
	}

	var blocks []string
	cursorBlock := 0
	lastDay := ""
	for index, message := range visible {
		day := feed.DayLabel(m.Now(), message.ReceivedAt)
		if day != lastDay {
			if len(blocks) > 0 {
				blocks = append(blocks, "")
			}
			blocks = append(blocks, dayHeading(day, width))
			lastDay = day
		}
		if index == m.cursor {
			cursorBlock = len(blocks)
		}
		blocks = append(blocks, m.renderRow(message, index == m.cursor, width))
		blocks = append(blocks, "")
	}
	return visibleBlocks(blocks, cursorBlock, height)
}

// visibleBlocks joins the blocks and, when they are taller than height, starts
// the window at the block boundary that keeps the cursor block on screen. The
// list keeps no scroll offset of its own: the window follows the cursor.
func visibleBlocks(blocks []string, cursor, height int) string {
	starts := make([]int, len(blocks))
	lines := 0
	for index, block := range blocks {
		starts[index] = lines
		lines += strings.Count(block, "\n") + 1
	}
	if height <= 0 || lines <= height {
		return strings.Join(blocks, "\n")
	}

	// Anchor the cursor block at the bottom of the window, then drop the
	// block the window would cut in half.
	offset := starts[cursor] + strings.Count(blocks[cursor], "\n") + 1 - height
	first := 0
	for index, start := range starts {
		if start >= offset {
			first = index
			break
		}
	}

	rows := strings.Split(strings.Join(blocks, "\n"), "\n")[starts[first]:]
	if len(rows) > height {
		rows = rows[:height]
	}
	return strings.Join(rows, "\n")
}

// dayHeading draws the small-caps day label followed by a hairline.
func dayHeading(day string, width int) string {
	label := st.label.Render(day)
	fill := max(width-lipgloss.Width(label)-2, 0)
	return label + " " + lipgloss.NewStyle().Foreground(palette.Subtle).Render(strings.Repeat("─", fill))
}

// renderEmpty centres the empty-feed state.
func (m Model) renderEmpty() string {
	title := "Listening for messages"
	body, _, _ := m.connSummary()
	if len(m.topics) == 0 {
		title = "No topics configured"
		body = "press c to configure brokers and topics"
	} else if m.topicView != "" {
		title = "No messages in " + m.topicView
		body = "tab for another topic"
	} else if m.filter != "" {
		title = "No matching messages"
		body = "press esc to clear the filter"
	}
	content := st.dialog.Render(lipgloss.JoinVertical(lipgloss.Center,
		st.label.Render(title),
		"",
		st.muted.Render(body),
	))
	return content
}

// renderRow draws a message as two lines: the title and time, then the topic
// and a one-line preview of the body. The selected row carries the accent bar on
// both lines over the panel background.
func (m Model) renderRow(message feed.Message, selected bool, width int) string {
	accent := lipgloss.NewStyle().Foreground(topicColor(message.Topic))
	muted := st.muted

	marker := "  "
	titleStyle := st.title
	if selected {
		marker = st.accent.Render("▌") + " "
		titleStyle = st.title.Foreground(palette.CardText)
		accent = lipgloss.NewStyle().Foreground(palette.CardFocus)
		muted = lipgloss.NewStyle().Foreground(palette.CardMuted)
	}
	markerWidth := lipgloss.Width(marker)

	title, preview := rowText(message)

	time := muted.Render(message.ReceivedAt.Format("15:04"))
	titleWidth := max(10, width-markerWidth-lipgloss.Width(time)-2)
	titleText := titleStyle.Render(truncate(title, titleWidth))
	gap := max(width-markerWidth-lipgloss.Width(titleText)-lipgloss.Width(time)-1, 1)
	first := marker + titleText + strings.Repeat(" ", gap) + time

	label := accent.Render(readMark(message.Read) + " " + truncate(message.TopicLabel, max(8, width/3)))
	second := marker + label
	if preview != "" {
		room := width - markerWidth - lipgloss.Width(label) - 4
		if room >= 8 {
			second += muted.Render(" · " + truncate(preview, room))
		}
	}

	card := first + "\n" + second
	if selected {
		return paintBackground(st.selected.Width(width).Render(card), palette.Card)
	}
	return st.card.Width(width).Render(card)
}

// readMark is the row's read indicator: filled while unread, hollow once the
// message has been opened.
func readMark(read bool) string {
	if read {
		return "○"
	}
	return "●"
}

// rowText picks a row's title and preview. A message without a title of its
// own falls back to the topic name, which the row already shows, so its body
// is promoted to the title instead.
func rowText(message feed.Message) (title, preview string) {
	preview = collapse(markdownToText(message.Body))
	if untitled(message) && preview != "" {
		return preview, ""
	}
	return message.Title, preview
}

// untitled reports whether the title is only the topic-name fallback.
func untitled(message feed.Message) bool {
	return message.Title == "" || message.Title == message.TopicLabel
}

func (m Model) renderDetail(width, height int) string {
	message, ok := m.Selected()
	if !ok {
		content := lipgloss.JoinVertical(lipgloss.Center,
			st.title.Render("Select a message"),
			st.muted.Render("enter opens the highlighted item"),
		)
		return lipgloss.Place(width, max(8, height), lipgloss.Center, lipgloss.Center, content)
	}

	paneWidth := max(20, width-5)
	accent := lipgloss.NewStyle().Foreground(topicColor(message.Topic))

	meta := accent.Render(readMark(message.Read) + " " + message.TopicLabel)
	if message.Own {
		meta += "  " + st.muted.Render("· you")
	}
	when := st.muted.Render(message.ReceivedAt.Format("2006-01-02 15:04"))

	body := renderMarkdown(message.Body, paneWidth)

	sections := []string{meta, when, ""}
	if !untitled(message) {
		sections = append(sections, st.title.Render(message.Title), "")
	}
	sections = append(sections, body)

	if message.ShowPayload {
		if m.showPayload {
			sections = append(sections, "",
				st.label.Render("RAW PAYLOAD"),
				lipgloss.NewStyle().
					Border(lipgloss.NormalBorder(), false, false, false, true).
					BorderForeground(palette.Border).
					PaddingLeft(1).
					Foreground(palette.Muted).
					Render(message.RawPayload))
		} else {
			sections = append(sections, "", st.muted.Render("p  show raw payload"))
		}
	}

	// The full topic path, unless the header's topic name already says it.
	if message.Topic != message.TopicLabel {
		sections = append(sections, "",
			lipgloss.NewStyle().Foreground(palette.Subtle).Render(strings.Repeat("─", paneWidth)),
			st.label.Render("TOPIC")+"  "+st.muted.Render(message.Topic))
	}

	content := lipgloss.NewStyle().MaxHeight(max(5, height)).Render(
		lipgloss.JoinVertical(lipgloss.Left, sections...),
	)
	return lipgloss.NewStyle().Padding(0, 2).Width(width).Render(content)
}

// renderFooter draws the status bar: the screen name in a pink segment, the
// key hints, then the clock and quit key in violet segments.
func (m Model) renderFooter(width int) string {
	mode, hint := "FEED", "↑↓ move · tab topic · enter open · s send · / filter · d dismiss · ? keys"
	switch {
	case m.help:
		mode, hint = "KEYS", "esc close"
	case m.composing:
		mode, hint = "SEND", "tab topic · enter send · esc cancel"
	case m.brokerLogs:
		mode, hint = "LOGS", "esc back to status"
	case m.brokerACLEditing:
		mode, hint = "ACL", "space/←→ access · enter next/save · esc cancel"
	case m.brokerUserEditing && m.brokerUserFocus == brokerUserFocusACL:
		mode, hint = "USER", "a add · enter edit · x delete · K/J move · ctrl+s save · esc cancel"
	case m.brokerUserEditing:
		mode, hint = "USER", "enter next/save · tab ACL rules · ctrl+s save · esc cancel"
	case m.brokerEditing:
		mode, hint = "BROKER", "ctrl+s save & restart · tab sections · esc cancel"
	case m.brokerScreen && m.Broker == nil:
		mode, hint = "BROKER", "esc back"
	case m.brokerScreen:
		mode, hint = "BROKER", "l logs · e configure · esc back"
	case m.editingTopic:
		mode, hint = "TOPIC", "enter next/save · space toggle · esc cancel"
	case m.editingBrokerEntry:
		mode, hint = "BROKER", "enter next/save · space toggle · esc cancel"
	case m.setup:
		mode, hint = "SETUP", "tab sections · ctrl+s save · esc cancel"
	case m.filtering:
		mode, hint = "FILTER", "enter done · esc clear"
	case m.detail:
		mode, hint = "DETAIL", "esc back · tab topic · d dismiss · p payload"
	}

	left := st.nuggetHot.Render(mode) + st.barText.Render(" ")
	if m.undoLabel != "" {
		left += st.barAccent.Render(m.undoLabel+" — u to undo") + st.barText.Render("   ")
	}
	if m.notice != "" {
		left += st.barNotice.Render(m.notice) + st.barText.Render("   ")
	}
	left += st.barText.Render(hint)
	right := st.nuggetViolet.Render(m.Now().Format("15:04")) + st.nuggetIndigo.Render("q quit")

	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		// Too narrow for everything: drop the hints before the segments.
		left = truncateANSI(left, max(lipgloss.Width(st.nuggetHot.Render(mode)), width-lipgloss.Width(right)-1))
		gap = max(1, width-lipgloss.Width(left)-lipgloss.Width(right))
	}
	return paintBackground(left+st.barText.Render(strings.Repeat(" ", gap))+right, palette.Bar)
}

// collapse turns a multi-line body into one line for list rows.
func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// truncate shortens s to width runes, adding an ellipsis.
func truncate(s string, width int) string {
	if lipgloss.Width(s) <= width {
		return s
	}
	if width <= 1 {
		return "…"
	}
	runes := []rune(s)
	if len(runes) > width-1 {
		runes = runes[:width-1]
	}
	return string(runes) + "…"
}

// matchTopic picks the most specific configured topic for an MQTT topic,
// mirroring the client's best-match behaviour.
func matchTopic(topics []config.Topic, topic string) (config.Topic, bool) {
	best := -1
	var match config.Topic
	for _, candidate := range topics {
		if !topicMatches(candidate.Filter, topic) {
			continue
		}
		score := specificity(candidate.Filter)
		if score > best {
			best = score
			match = candidate
		}
	}
	return match, best >= 0
}

func specificity(filter string) int {
	score := 0
	for part := range strings.SplitSeq(filter, "/") {
		switch part {
		case "#":
			// Multi-level wildcard: matches, but is the least specific. It
			// must not subtract, or such filters would never win.
		case "+":
			score += 1
		default:
			score += 10
		}
	}
	return score
}

// topicMatches applies MQTT wildcard rules.
func topicMatches(filter, topic string) bool {
	f := strings.Split(filter, "/")
	t := strings.Split(topic, "/")
	for i, part := range f {
		if part == "#" {
			return true
		}
		if i >= len(t) {
			return false
		}
		if part != "+" && part != t[i] {
			return false
		}
	}
	return len(f) == len(t)
}
