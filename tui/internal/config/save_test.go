package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveKeepsUnknownTopLevelKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"version":2,"clientId":"old","flutterOnly":{"x":1},"brokers":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := Default()
	cfg.ClientID = "new"
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["flutterOnly"]; !ok {
		t.Error("Save dropped a key this client does not know")
	}
	if doc["clientId"] != "new" {
		t.Errorf("clientId = %v, want new", doc["clientId"])
	}
	loaded, err := Load(path)
	if err != nil || len(loaded.Brokers) != len(cfg.Brokers) {
		t.Errorf("reload = %+v, %v", loaded.Brokers, err)
	}
}

func TestSaveWritesANewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.json")
	if err := Save(path, Default()); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
}
