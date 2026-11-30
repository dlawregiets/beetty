package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func managerConfig(users ...User) Config {
	return Config{
		TCP:            Listener{Address: "127.0.0.1:0"},
		Authentication: Auth{Users: users},
		LogLevel:       "error",
	}
}

func dialAddress(t *testing.T, manager *Manager) string {
	t.Helper()
	addresses, _ := manager.Summary()
	if len(addresses) == 0 {
		t.Fatal("no listener addresses")
	}
	return addresses[0][len("tcp://"):]
}

func TestManagerRestartsWithNewCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.json")
	manager, err := NewManager(path, managerConfig(User{Username: "beetty", Password: "first"}))
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	defer manager.Close()

	address := dialAddress(t, manager)
	if client, err := connect(t, address, "before", "beetty", "first"); err != nil {
		t.Fatalf("original credentials should work: %v", err)
	} else {
		client.Disconnect(100)
	}

	next := managerConfig(User{Username: "beetty", Password: "second"})
	if err := manager.Restart(next); err != nil {
		t.Fatalf("Restart: %v", err)
	}

	address = dialAddress(t, manager)
	if client, err := connect(t, address, "after", "beetty", "second"); err != nil {
		t.Fatalf("new credentials should work after restart: %v", err)
	} else {
		client.Disconnect(100)
	}
	if client, err := connect(t, address, "stale", "beetty", "first"); err == nil {
		client.Disconnect(100)
		t.Error("old credentials should be rejected after restart")
	}

	// The accepted config is persisted for the next start.
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("server.json not written: %v", err)
	}
	if string(raw) == "" || !strings.Contains(string(raw), "second") {
		t.Errorf("server.json not updated:\n%s", raw)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", info.Mode().Perm())
	}
}

func TestManagerRollsBackOnInvalidRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.json")
	manager, err := NewManager(path, managerConfig(User{Username: "beetty", Password: "first"}))
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	broken := managerConfig() // no users
	if err := manager.Restart(broken); err == nil {
		t.Fatal("expected Restart to reject a config without users")
	}

	address := dialAddress(t, manager)
	if client, err := connect(t, address, "still", "beetty", "first"); err != nil {
		t.Fatalf("broker should still be running after a rejected restart: %v", err)
	} else {
		client.Disconnect(100)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("a rejected config must not be written to disk")
	}
}

func TestManagerReportsSummary(t *testing.T) {
	manager, err := NewManager(filepath.Join(t.TempDir(), "server.json"),
		managerConfig(User{Username: "a", Password: "1"}, User{Username: "b", Password: "2"}))
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()

	addresses, users := manager.Summary()
	if len(addresses) != 1 || len(users) != 2 {
		t.Errorf("summary = %v / %v", addresses, users)
	}
}
