package server

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolvePathPrefersTheConfigDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	work := t.TempDir()
	t.Chdir(work)
	configured := filepath.Join(home, ".config", "beetty", "server.json")

	// Nothing anywhere: the config directory, where the error message points.
	if got := ResolvePath(); got != configured {
		t.Errorf("no files: ResolvePath() = %q, want %q", got, configured)
	}
	if got := DefaultPath(); got != configured {
		t.Errorf("DefaultPath() = %q, want %q", got, configured)
	}

	// Only ./server.json: still found, as before.
	if err := os.WriteFile(filepath.Join(work, "server.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := ResolvePath(); got != "server.json" {
		t.Errorf("local file only: ResolvePath() = %q, want server.json", got)
	}

	// Both: the config directory wins.
	if err := os.MkdirAll(filepath.Dir(configured), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configured, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := ResolvePath(); got != configured {
		t.Errorf("both files: ResolvePath() = %q, want %q", got, configured)
	}
}
