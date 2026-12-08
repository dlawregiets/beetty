package ui

import (
	"charm.land/lipgloss/v2"
)

// hexColor is a palette colour, held as the "#RRGGBB" string it is written as.
// It implements color.Color for Lip Gloss, and string(c) gives the hex form
// that glamour's style sheet and the contrast tests read.
type hexColor string

func (c hexColor) RGBA() (r, g, b, a uint32) {
	return lipgloss.Color(string(c)).RGBA()
}

// Theme is the TUI's palette, modelled on the bee mascot: navy outlines, honey
// and orange accents, pale sky-blue wings, teal and cream. Cards are navy-teal
// panels; the status bar carries bright honey, sky and teal segments with navy
// text.
type Theme struct {
	// On the terminal background.
	Text     hexColor
	Muted    hexColor
	Subtle   hexColor // hairlines and separators
	Border   hexColor // honey rules and dialog borders
	Pink     hexColor
	Special  hexColor // teal: links, ticks, notify
	Cyan     hexColor
	Yellow   hexColor
	Orange   hexColor
	Lavender hexColor
	Error    hexColor
	Code     hexColor // background of inline code in message bodies

	// Navy-teal cards: panels and the selected message.
	Card      hexColor
	CardText  hexColor
	CardMuted hexColor
	CardFocus hexColor // the focused field or highlighted item
	CardKey   hexColor // key names in shortcut lists
	CardError hexColor

	// Console: logs and text fields, a dark inset that sets them apart from
	// the cards.
	Console     hexColor
	ConsoleText hexColor

	// Choice chips, like the example dialog's Yes / Maybe buttons.
	Chip     hexColor
	ChipText hexColor

	// Status bar and its coloured segments.
	Bar     hexColor
	BarText hexColor
	Nugget  hexColor // navy text on bright segments
	Hot     hexColor // honey segment: the logo and the screen name
	Violet  hexColor
	Indigo  hexColor
}

// palette is the one colour scheme. Text on cards and the bar meets WCAG AA
// (4.5:1); bold text on the coloured segments meets the 3:1 large-text bar.
var palette = Theme{
	Text: "#FFFDF5", Muted: "#A7B7BE", Subtle: "#3A4F59", Border: "#FFB13B",
	Pink: "#FFB13B", Special: "#58B0A3", Cyan: "#9ADCEF", Yellow: "#FFCA3A",
	Orange: "#F7941D", Lavender: "#CBEFF7", Error: "#FF7A6B", Code: "#20343D",

	Card: "#244653", CardText: "#FFFDF5", CardMuted: "#C2D6DC",
	CardFocus: "#FFCA3A", CardKey: "#9ADCEF", CardError: "#FFC2B8",

	Console: "#1B2C34", ConsoleText: "#D7E7EC",
	Chip: "#3A5360", ChipText: "#FFF3D6",

	Bar: "#24343C", BarText: "#C3D4DA", Nugget: "#1E3542",
	Hot: "#FFCA3A", Violet: "#9ADCEF", Indigo: "#58B0A3",
}

// Styles holds the Lip Gloss styles built from the palette.
type Styles struct {
	title    lipgloss.Style
	muted    lipgloss.Style
	label    lipgloss.Style
	card     lipgloss.Style
	selected lipgloss.Style
	error    lipgloss.Style
	accent   lipgloss.Style
	panel    lipgloss.Style
	dialog   lipgloss.Style

	// Variants that carry the card/bar background, so nested styled spans do
	// not reset it back to the terminal default.
	panelTitle   lipgloss.Style
	panelText    lipgloss.Style
	panelMuted   lipgloss.Style
	panelLabel   lipgloss.Style
	panelAccent  lipgloss.Style
	panelAccent2 lipgloss.Style
	panelError   lipgloss.Style
	panelHelpKey lipgloss.Style
	barText      lipgloss.Style
	barAccent    lipgloss.Style
	barNotice    lipgloss.Style

	// Status bar segments.
	nuggetHot    lipgloss.Style
	nuggetViolet lipgloss.Style
	nuggetIndigo lipgloss.Style

	// Console-coloured logs and text fields, and choice chips.
	console      lipgloss.Style
	consoleTitle lipgloss.Style
	consoleText  lipgloss.Style
	input        lipgloss.Style
	chip         lipgloss.Style
	chipActive   lipgloss.Style
}

func stylesFor(theme Theme) Styles {
	nugget := lipgloss.NewStyle().Foreground(theme.Nugget).Bold(true).Padding(0, 1)
	return Styles{
		title:    lipgloss.NewStyle().Bold(true).Foreground(theme.Text),
		muted:    lipgloss.NewStyle().Foreground(theme.Muted),
		label:    lipgloss.NewStyle().Foreground(theme.Pink).Bold(true),
		card:     lipgloss.NewStyle(),
		selected: lipgloss.NewStyle().Background(theme.Card),
		error:    lipgloss.NewStyle().Foreground(theme.Error),
		accent:   lipgloss.NewStyle().Foreground(theme.Pink),
		// Panels are solid navy-teal cards, like the example's text blocks.
		panel: lipgloss.NewStyle().
			Background(theme.Card).
			Foreground(theme.CardText).
			Padding(1, 3),
		// Dialogs are outlined in honey on the terminal background.
		dialog: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Border).
			Padding(1, 4),

		panelTitle:   lipgloss.NewStyle().Bold(true).Foreground(theme.CardText).Background(theme.Card),
		panelText:    lipgloss.NewStyle().Foreground(theme.CardText).Background(theme.Card),
		panelMuted:   lipgloss.NewStyle().Foreground(theme.CardMuted).Background(theme.Card),
		panelLabel:   lipgloss.NewStyle().Foreground(theme.CardFocus).Bold(true).Background(theme.Card),
		panelAccent:  lipgloss.NewStyle().Foreground(theme.CardFocus).Background(theme.Card),
		panelAccent2: lipgloss.NewStyle().Foreground(theme.CardKey).Background(theme.Card),
		panelError:   lipgloss.NewStyle().Foreground(theme.CardError).Bold(true).Background(theme.Card),
		panelHelpKey: lipgloss.NewStyle().Foreground(theme.CardKey).Background(theme.Card),

		barText:   lipgloss.NewStyle().Foreground(theme.BarText).Background(theme.Bar),
		barAccent: lipgloss.NewStyle().Foreground(theme.Yellow).Background(theme.Bar),
		barNotice: lipgloss.NewStyle().Foreground(theme.Special).Background(theme.Bar),

		nuggetHot:    nugget.Background(theme.Hot),
		nuggetViolet: nugget.Background(theme.Violet),
		nuggetIndigo: nugget.Background(theme.Indigo),

		console: lipgloss.NewStyle().
			Background(theme.Console).
			Foreground(theme.ConsoleText).
			Padding(1, 3),
		consoleTitle: lipgloss.NewStyle().Bold(true).Foreground(theme.Text).Background(theme.Console),
		consoleText:  lipgloss.NewStyle().Foreground(theme.ConsoleText).Background(theme.Console),
		input:        lipgloss.NewStyle().Foreground(theme.ConsoleText).Background(theme.Console).Padding(0, 1),
		chip:         lipgloss.NewStyle().Foreground(theme.ChipText).Background(theme.Chip).Padding(0, 1),
		chipActive:   nugget.Background(theme.Hot).Underline(true),
	}
}

// st holds the styles. Rendering is single-threaded (Bubble Tea's
// Update/View), so a package-level value keeps the call sites readable.
var st = stylesFor(palette)

// panelStyle returns the panel style clipped to the terminal width, so a long
// line can never push the container off screen.
func panelStyle(width int) panelBox {
	style := st.panel
	if width > 0 {
		style = style.MaxWidth(width)
	}
	return panelBox{style: style}
}
