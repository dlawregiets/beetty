package ui

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// flutterTheme is the Flutter client's palette, relative to this package.
var flutterTheme = filepath.Join("..", "..", "..", "flutter_app", "lib", "theme", "beetty_theme.dart")

// TestPaletteMatchesFlutter keeps the two clients on one colour scheme: every
// TUI palette role has a Dart constant beetty<Role> with the same colour.
func TestPaletteMatchesFlutter(t *testing.T) {
	source, err := os.ReadFile(flutterTheme)
	if err != nil {
		t.Skipf("Flutter client not checked out next to the TUI: %v", err)
	}
	dart := map[string]string{}
	for _, match := range regexp.MustCompile(`const (beetty\w+) = Color\(0x[fF]{2}([0-9A-Fa-f]{6})\);`).FindAllStringSubmatch(string(source), -1) {
		dart[match[1]] = "#" + strings.ToUpper(match[2])
	}

	value := reflect.ValueOf(palette)
	for i := 0; i < value.NumField(); i++ {
		role := value.Type().Field(i).Name
		want := strings.ToUpper(string(value.Field(i).Interface().(lipgloss.Color)))
		name := "beetty" + role
		got, ok := dart[name]
		if !ok {
			t.Errorf("beetty_theme.dart has no %s (TUI %s = %s)", name, role, want)
			continue
		}
		if got != want {
			t.Errorf("%s = %s in Flutter, %s in the TUI", name, got, want)
		}
	}
	// The TUI draws on the terminal's own background; Flutter paints the one
	// the contrast tests assume.
	if got := dart["beettyBackground"]; got != string(onTerminal) {
		t.Errorf("beettyBackground = %s, want %s", got, onTerminal)
	}
}
