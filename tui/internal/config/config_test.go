package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadAppliesDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	body := `{
      "clientId": "beetty-test",
      "broker": {"url": "mqtt://broker.local:1883"},
      "topics": [{"id": "t1", "filter": "beetty/#"}]
    }`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Brokers[0].KeepAliveSecs != 60 {
		t.Errorf("keepalive = %d, want 60", cfg.Brokers[0].KeepAliveSecs)
	}
	if cfg.Retention.MaxMessages != 1000 || cfg.Retention.MaxAgeDays != 14 {
		t.Errorf("retention defaults = %+v", cfg.Retention)
	}
	if cfg.Topics[0].QoS != 1 || cfg.Topics[0].DedupeIDPath != "id" {
		t.Errorf("topic defaults = %+v", cfg.Topics[0])
	}
	if got := cfg.Topics[0].DisplayName(); got != "beetty/#" {
		t.Errorf("display name = %q, want the filter when unnamed", got)
	}
}

func TestLoadRejectsMissingFileAndBadJSON(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Error("expected an error for a missing file")
	}
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bad); err == nil {
		t.Error("expected an error for malformed JSON")
	}
}

func TestValidate(t *testing.T) {
	ok := Config{
		Brokers: []Broker{{ID: "default", URL: "mqtt://localhost:1883"}},
		Topics:  []Topic{{ID: "a", Broker: "default", Filter: "beetty/#"}},
	}
	if err := ok.Validate(); err != nil {
		t.Errorf("valid config rejected: %v", err)
	}

	noTopics := ok
	noTopics.Topics = nil
	if err := noTopics.Validate(); err == nil {
		t.Error("expected an error for no topics")
	}

	noFilter := ok
	noFilter.Topics = []Topic{{ID: "a", Broker: "default"}}
	if err := noFilter.Validate(); err == nil {
		t.Error("expected an error for a missing filter")
	}

	dupe := ok
	dupe.Topics = []Topic{{ID: "a", Broker: "default", Filter: "x"}, {ID: "a", Broker: "default", Filter: "y"}}
	if err := dupe.Validate(); err == nil {
		t.Error("expected an error for duplicate ids")
	}
}

func TestDefaultPathHonoursXDGConfigHomeNotDataHome(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg-config-test")
	t.Setenv("XDG_DATA_HOME", "/tmp/xdg-data-test")
	want := filepath.Join("/tmp/xdg-config-test", "beetty", "config.json")
	if got := DefaultPath(); got != want {
		t.Errorf("DefaultPath = %q, want %q", got, want)
	}
	// The data directory is only the old location, read once to migrate.
	if got, want := LegacyPath(), filepath.Join("/tmp/xdg-data-test", "beetty", "config.json"); got != want {
		t.Errorf("LegacyPath = %q, want %q", got, want)
	}
}

func TestEnsureClientIDFillsAndPersists(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	body := `{"broker":{"url":"mqtt://localhost:1883"},"topics":[{"id":"a","filter":"x/#"}],"custom":"keep me"}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ClientID != "" {
		t.Fatalf("expected an empty client id, got %q", cfg.ClientID)
	}

	if err := EnsureClientID(path, &cfg); err != nil {
		t.Fatalf("EnsureClientID: %v", err)
	}
	if !strings.HasPrefix(cfg.ClientID, "beetty-") {
		t.Errorf("generated id = %q", cfg.ClientID)
	}

	reloaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.ClientID != cfg.ClientID {
		t.Errorf("persisted id = %q, want %q", reloaded.ClientID, cfg.ClientID)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"custom": "keep me"`) {
		t.Errorf("unrelated keys should survive the rewrite:\n%s", raw)
	}

	// A second call must not replace an existing id.
	before := cfg.ClientID
	if err := EnsureClientID(path, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.ClientID != before {
		t.Error("existing client id should be kept")
	}
}

func TestDefaultIsUsable(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Default() should validate: %v", err)
	}
	if cfg.Brokers[0].URL != "mqtt://localhost:1883" {
		t.Errorf("broker = %q", cfg.Brokers[0].URL)
	}
	if len(cfg.Topics) != 1 || cfg.Topics[0].Filter != "beetty/#" || !cfg.Topics[0].Notify {
		t.Errorf("topics = %+v", cfg.Topics)
	}
	if cfg.Topics[0].QoS != 1 || cfg.Topics[0].DedupeIDPath != "id" {
		t.Errorf("topic defaults = %+v", cfg.Topics[0])
	}
}

func TestSaveRoundTripCreatesDirectories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "dir", "config.json")
	cfg := Default()
	cfg.ClientID = "beetty-saved"
	cfg.Brokers[0].URL = "mqtt://saved:1883"
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", info.Mode().Perm())
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.ClientID != "beetty-saved" || loaded.Brokers[0].URL != "mqtt://saved:1883" {
		t.Errorf("round trip = %+v", loaded)
	}
}

func TestThemeDefaultsAndOverrides(t *testing.T) {
	if got := Default().Theme; got != "beetty" {
		t.Errorf("default theme = %q", got)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	body := `{"theme":"dracula","broker":{"url":"mqtt://localhost:1883"},"topics":[{"id":"a","filter":"x/#"}]}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Theme != "dracula" {
		t.Errorf("loaded theme = %q", cfg.Theme)
	}
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	reloaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Theme != "dracula" {
		t.Errorf("saved theme = %q", reloaded.Theme)
	}
}

func TestLoadKeepsExplicitQoSZero(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	body := `{"broker": {"url": "mqtt://broker.local:1883"},
      "topics": [{"id": "zero", "filter": "a", "qos": 0}, {"id": "unset", "filter": "b"}, {"id": "two", "filter": "c", "qos": 2}]}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for i, want := range []int{0, 1, 2} {
		if got := cfg.Topics[i].QoS; got != want {
			t.Errorf("topic %s qos = %d, want %d", cfg.Topics[i].ID, got, want)
		}
	}

	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	again, err := Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if again.Topics[0].QoS != 0 {
		t.Errorf("qos 0 should survive a save, got %d", again.Topics[0].QoS)
	}
}

func TestTopicPublishSettingsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	body := `{"broker": {"url": "mqtt://b:1883"}, "topics": [
      {"id": "a", "filter": "beetty/share", "publishEnabled": true},
      {"id": "b", "filter": "opencode/#", "publishEnabled": true, "publishTopic": "opencode/tui"},
      {"id": "c", "filter": "home/#"}]}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.Topics[0].PublishEnabled || cfg.Topics[2].PublishEnabled {
		t.Errorf("publishEnabled = %v %v %v", cfg.Topics[0].PublishEnabled, cfg.Topics[1].PublishEnabled, cfg.Topics[2].PublishEnabled)
	}
	if got := cfg.Topics[0].EffectivePublishTopic(); got != "beetty/share" {
		t.Errorf("blank publish topic should fall back to the filter, got %q", got)
	}
	if got := cfg.Topics[1].EffectivePublishTopic(); got != "opencode/tui" {
		t.Errorf("publish topic = %q", got)
	}

	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	raw, _ := os.ReadFile(path)
	for _, want := range []string{`"publishEnabled": true`, `"publishTopic": "opencode/tui"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("saved config missing %s", want)
		}
	}
}
