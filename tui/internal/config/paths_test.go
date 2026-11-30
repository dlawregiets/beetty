package config

import (
	"os"
	"path/filepath"
	"testing"
)

// isolateHome points HOME and the XDG variables at temporary directories.
func isolateHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	return home
}

func TestDefaultPathIsInTheConfigDirectory(t *testing.T) {
	home := isolateHome(t)
	if got, want := DefaultPath(), filepath.Join(home, ".config", "beetty", "config.json"); got != want {
		t.Errorf("DefaultPath() = %q, want %q", got, want)
	}
	custom := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", custom)
	if got, want := DefaultPath(), filepath.Join(custom, "beetty", "config.json"); got != want {
		t.Errorf("with XDG_CONFIG_HOME, DefaultPath() = %q, want %q", got, want)
	}
	if got, want := Dir(), filepath.Join(custom, "beetty"); got != want {
		t.Errorf("Dir() = %q, want %q", got, want)
	}
}

func TestMigrateLegacyCopiesTheOldConfig(t *testing.T) {
	home := isolateHome(t)
	legacy := filepath.Join(home, ".local", "share", "beetty", "config.json")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o700); err != nil {
		t.Fatal(err)
	}
	body := []byte(`{"clientId":"beetty-old","broker":{"url":"mqtt://b:1883"},"topics":[{"id":"t","filter":"a"}]}`)
	if err := os.WriteFile(legacy, body, 0o600); err != nil {
		t.Fatal(err)
	}

	from, moved, err := MigrateLegacy()
	if err != nil || !moved || from != legacy {
		t.Fatalf("MigrateLegacy() = %q, %v, %v; want %q, true, nil", from, moved, err, legacy)
	}
	copied, err := os.ReadFile(DefaultPath())
	if err != nil || string(copied) != string(body) {
		t.Errorf("new config = %q, %v; want the old contents", copied, err)
	}
	if info, err := os.Stat(DefaultPath()); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("new config mode = %v, %v; want 0600", info.Mode().Perm(), err)
	}
	if _, err := os.Stat(legacy); err != nil {
		t.Errorf("the old file should be left in place: %v", err)
	}

	// A second run does nothing: the new file wins.
	if _, moved, err := MigrateLegacy(); moved || err != nil {
		t.Errorf("second MigrateLegacy() moved=%v err=%v; want no-op", moved, err)
	}
}

func TestMigrateLegacyRespectsXDGDataHome(t *testing.T) {
	isolateHome(t)
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	legacy := filepath.Join(data, "beetty", "config.json")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if from, moved, err := MigrateLegacy(); !moved || err != nil || from != legacy {
		t.Errorf("MigrateLegacy() = %q, %v, %v", from, moved, err)
	}
}

func TestMigrateLegacyWithNothingToMove(t *testing.T) {
	isolateHome(t)
	if _, moved, err := MigrateLegacy(); moved || err != nil {
		t.Errorf("MigrateLegacy() moved=%v err=%v; want no-op", moved, err)
	}
	if _, err := os.Stat(DefaultPath()); !os.IsNotExist(err) {
		t.Errorf("no config should be created: %v", err)
	}
}
