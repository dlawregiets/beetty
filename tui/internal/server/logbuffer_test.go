package server

import (
	"strings"
	"testing"
)

func TestLogBufferKeepsRecentLines(t *testing.T) {
	buffer := NewLogBuffer(3)
	for _, line := range []string{"one", "two", "three", "four"} {
		if _, err := buffer.Write([]byte(line + "\n")); err != nil {
			t.Fatal(err)
		}
	}
	lines := buffer.Lines()
	if len(lines) != 3 {
		t.Fatalf("lines = %v", lines)
	}
	if strings.Join(lines, ",") != "two,three,four" {
		t.Errorf("kept %v, want the last three", lines)
	}
}

func TestLogBufferIgnoresBlankLinesAndHandlesMultiLineWrites(t *testing.T) {
	buffer := NewLogBuffer(10)
	_, _ = buffer.Write([]byte("a\n\nb\n"))
	lines := buffer.Lines()
	if len(lines) != 2 || lines[0] != "a" || lines[1] != "b" {
		t.Errorf("lines = %v", lines)
	}
}

func TestManagerCapturesBrokerLogs(t *testing.T) {
	cfg := managerConfig(User{Username: "beetty", Password: "secret"})
	cfg.LogLevel = "info"
	manager, err := NewManagerCapturing(t.TempDir()+"/server.json", cfg, 50)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	if got := manager.Logs(); len(got) == 0 {
		t.Fatalf("expected captured broker logs, got none")
	} else if !strings.Contains(strings.Join(got, "\n"), "level=") {
		t.Errorf("logs do not look like broker logs: %v", got)
	}
}

func TestManagerWithoutCaptureHasNoLogs(t *testing.T) {
	manager, err := NewManager(t.TempDir()+"/server.json",
		managerConfig(User{Username: "beetty", Password: "secret"}))
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	if lines := manager.Logs(); lines != nil {
		t.Errorf("stderr-mode manager should not buffer logs, got %v", lines)
	}
}
