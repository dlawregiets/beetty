package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// fixture reads a shared config fixture used by both clients.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "config", name))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return raw
}

// writeConfig puts raw config bytes at dir/config.json.
func writeConfig(t *testing.T, dir string, raw []byte) string {
	t.Helper()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// semantic decodes JSON into generic values so key order and spacing do not
// matter.
func semantic(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode: %v\n%s", err, raw)
	}
	return doc
}

// subset reports whether every key in want has the same value in got, so the
// TUI may write extra keys (theme, sound, dedupe defaults) the fixture omits.
func subset(want, got any) bool {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return false
		}
		for k, v := range w {
			if !subset(v, g[k]) {
				return false
			}
		}
		return true
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			return false
		}
		for i := range w {
			if !subset(w[i], g[i]) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(want, got)
	}
}

func TestLoadMigratesV1FixtureToV1MigratedFixture(t *testing.T) {
	path := writeConfig(t, t.TempDir(), fixture(t, "v1.json"))
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want, err := Parse(fixture(t, "v1-migrated.json"))
	if err != nil {
		t.Fatalf("Parse migrated fixture: %v", err)
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("migrated v1 =\n%+v\nwant\n%+v", cfg, want)
	}

	out, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	doc := semantic(t, out)
	if _, ok := doc["broker"]; ok {
		t.Error("the legacy broker key must not be written")
	}
	if !subset(semantic(t, fixture(t, "v1-migrated.json")), doc) {
		t.Errorf("written config does not contain the migrated fixture:\n%s", out)
	}
}

func TestV2FixtureRoundTrips(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Parse(fixture(t, "v2.json"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(cfg.Brokers) != 2 || cfg.Brokers[1].ID != "work" || !cfg.Brokers[1].CleanSession {
		t.Fatalf("brokers = %+v", cfg.Brokers)
	}
	if cfg.Topics[1].Broker != "work" || cfg.Topics[0].Broker != "home" {
		t.Fatalf("topic brokers = %q, %q", cfg.Topics[0].Broker, cfg.Topics[1].Broker)
	}
	path := filepath.Join(dir, "config.json")
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	again, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg, again) {
		t.Errorf("round trip changed the config:\n%+v\n%+v", cfg, again)
	}
	written, _ := os.ReadFile(path)
	if !subset(semantic(t, fixture(t, "v2.json")), semantic(t, written)) {
		t.Errorf("saved config does not contain the fixture:\n%s", written)
	}
	if _, ok := semantic(t, written)["broker"]; ok {
		t.Error("the legacy broker key must not be written")
	}
}

func TestParseAssignsTopicsWithoutBrokerToTheFirstBroker(t *testing.T) {
	cfg, err := Parse([]byte(`{"version":2,"brokers":[{"id":"a","url":"mqtt://a"},{"id":"b","url":"mqtt://b"}],
		"topics":[{"id":"t1","filter":"x/#"},{"id":"t2","filter":"y/#","broker":""},{"id":"t3","filter":"z/#","broker":"b"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	got := []string{cfg.Topics[0].Broker, cfg.Topics[1].Broker, cfg.Topics[2].Broker}
	if !reflect.DeepEqual(got, []string{"a", "a", "b"}) {
		t.Errorf("topic brokers = %v", got)
	}
}

func TestParsePrefersBrokersOverLegacyBroker(t *testing.T) {
	cfg, err := Parse([]byte(`{"version":2,"broker":{"url":"mqtt://old"},
		"brokers":[{"id":"new","url":"mqtt://new:1883"}],"topics":[{"id":"t","filter":"x"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Brokers) != 1 || cfg.Brokers[0].ID != "new" || cfg.Brokers[0].URL != "mqtt://new:1883" {
		t.Errorf("brokers = %+v", cfg.Brokers)
	}
}

func TestParseMigratesLegacyBrokerWithDefaults(t *testing.T) {
	cfg, err := Parse([]byte(`{"broker":{"url":"mqtt://h:1883"},"topics":[{"id":"t","filter":"x"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	want := Broker{ID: "default", Name: "Default", URL: "mqtt://h:1883", KeepAliveSecs: 60}
	if len(cfg.Brokers) != 1 || cfg.Brokers[0] != want {
		t.Errorf("brokers = %+v, want %+v", cfg.Brokers, want)
	}
	if cfg.Version != 2 || cfg.Topics[0].Broker != "default" {
		t.Errorf("version %d, topic broker %q", cfg.Version, cfg.Topics[0].Broker)
	}
}

func TestMigrateFileWritesBackupOnceAndSavesV2(t *testing.T) {
	dir := t.TempDir()
	original := fixture(t, "v1.json")
	path := writeConfig(t, dir, original)

	backup, migrated, err := MigrateFile(path)
	if err != nil {
		t.Fatalf("MigrateFile: %v", err)
	}
	if !migrated {
		t.Fatal("a version-1 config should be migrated")
	}
	if want := filepath.Join(dir, "config.v1.json"); backup != want {
		t.Errorf("backup = %q, want %q", backup, want)
	}
	saved, _ := os.ReadFile(backup)
	if string(saved) != string(original) {
		t.Error("backup should hold the original bytes")
	}
	if info, err := os.Stat(backup); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("backup mode = %v (%v), want 0600", info.Mode().Perm(), err)
	}
	written, _ := os.ReadFile(path)
	doc := semantic(t, written)
	if _, ok := doc["broker"]; ok || doc["version"] != float64(2) {
		t.Errorf("config was not rewritten as version 2:\n%s", written)
	}

	// A second run finds a version-2 file and does nothing.
	if _, migrated, err := MigrateFile(path); err != nil || migrated {
		t.Errorf("second MigrateFile: migrated=%v err=%v", migrated, err)
	}

	// An existing backup is never overwritten.
	if err := os.WriteFile(path, []byte(`{"version":1,"broker":{"url":"mqtt://other"},"topics":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, migrated, err := MigrateFile(path); err != nil || !migrated {
		t.Fatalf("third MigrateFile: migrated=%v err=%v", migrated, err)
	}
	if again, _ := os.ReadFile(backup); string(again) != string(original) {
		t.Errorf("backup was overwritten:\n%s", again)
	}
}

func TestMigrateFileIgnoresMissingFile(t *testing.T) {
	if _, migrated, err := MigrateFile(filepath.Join(t.TempDir(), "config.json")); err != nil || migrated {
		t.Errorf("missing file: migrated=%v err=%v", migrated, err)
	}
}

func TestEnsureClientIDDoesNotResurrectTheLegacyBroker(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, []byte(`{"broker":{"url":"mqtt://h:1883"},"topics":[{"id":"a","filter":"x/#"}]}`))
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := EnsureClientID(path, &cfg); err != nil {
		t.Fatal(err)
	}
	written, _ := os.ReadFile(path)
	doc := semantic(t, written)
	if _, ok := doc["broker"]; ok {
		t.Errorf("legacy broker key written back:\n%s", written)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.v1.json")); err != nil {
		t.Errorf("rewriting a version-1 file should keep a backup: %v", err)
	}
	reloaded, err := Load(path)
	if err != nil || reloaded.Brokers[0].URL != "mqtt://h:1883" || reloaded.ClientID != cfg.ClientID {
		t.Errorf("reloaded = %+v (%v)", reloaded, err)
	}
}

func TestDefaultHasOneDefaultBroker(t *testing.T) {
	cfg := Default()
	if cfg.Version != 2 || len(cfg.Brokers) != 1 {
		t.Fatalf("default = %+v", cfg)
	}
	b := cfg.Brokers[0]
	if b.ID != "default" || b.Name != "Default" || b.URL != "mqtt://localhost:1883" {
		t.Errorf("default broker = %+v", b)
	}
	if cfg.Topics[0].Broker != "default" {
		t.Errorf("default topic broker = %q", cfg.Topics[0].Broker)
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("default config invalid: %v", err)
	}
}

func TestValidateBrokers(t *testing.T) {
	base := func() Config {
		return Config{
			Brokers: []Broker{{ID: "home", Name: "Home", URL: "mqtt://h:1883"}, {ID: "work", URL: "mqtts://w.example.com:8883"}},
			Topics:  []Topic{{ID: "a", Broker: "home", Filter: "x"}, {ID: "b", Broker: "work", Filter: "x"}},
		}
	}
	if err := base().Validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	cases := []struct {
		name   string
		change func(*Config)
		want   string
	}{
		{"no brokers", func(c *Config) { c.Brokers = nil }, "At least one broker is required"},
		{"empty id", func(c *Config) { c.Brokers[1].ID = "" }, "Broker 2 (w.example.com): missing id"},
		{"duplicate id", func(c *Config) { c.Brokers[1].ID = "home" }, `Broker 2 (w.example.com): duplicate id "home"`},
		{"empty url", func(c *Config) { c.Brokers[0].URL = "" }, "Broker 1 (Home): broker URL is required"},
		{"unknown broker", func(c *Config) { c.Topics[1].Broker = "gone" }, `Topic 2: unknown broker "gone"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := base()
			tc.change(&cfg)
			err := cfg.Validate()
			if err == nil || err.Error() != tc.want {
				t.Errorf("Validate = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestBrokerDisplayName(t *testing.T) {
	cases := []struct {
		broker Broker
		want   string
	}{
		{Broker{ID: "home", Name: "Home", URL: "mqtt://h:1883"}, "Home"},
		{Broker{ID: "home", URL: "mqtt://broker.local:1883"}, "broker.local"},
		{Broker{ID: "home", URL: ""}, "home"},
	}
	for _, tc := range cases {
		if got := tc.broker.DisplayName(); got != tc.want {
			t.Errorf("DisplayName(%+v) = %q, want %q", tc.broker, got, tc.want)
		}
	}
}

func TestUniqueBrokerID(t *testing.T) {
	existing := []Broker{{ID: "home"}, {ID: "home-2"}, {ID: "broker"}}
	cases := map[string]string{
		"Work Lab!":   "work-lab",
		"Home":        "home-3",
		"  ":          "broker-2",
		"Ünïcode Box": "n-code-box",
	}
	for name, want := range cases {
		if got := UniqueBrokerID(name, existing); got != want {
			t.Errorf("UniqueBrokerID(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestActiveBrokersSkipBrokersWithoutTopics(t *testing.T) {
	cfg := Config{
		Brokers: []Broker{{ID: "a"}, {ID: "idle"}, {ID: "b"}},
		Topics:  []Topic{{ID: "1", Broker: "b", Filter: "x"}, {ID: "2", Broker: "a", Filter: "y"}, {ID: "3", Broker: "b", Filter: "z"}},
	}
	var ids []string
	for _, b := range cfg.ActiveBrokers() {
		ids = append(ids, b.ID)
	}
	if strings.Join(ids, ",") != "a,b" {
		t.Errorf("active = %v", ids)
	}
	if got := cfg.TopicsFor("b"); len(got) != 2 || got[0].ID != "1" || got[1].ID != "3" {
		t.Errorf("TopicsFor(b) = %+v", got)
	}
}

func TestMigrateFileKeepsKeysThisClientDoesNotKnow(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, []byte(`{"version":1,"broker":{"url":"mqtt://h:1883"},"flutterOnly":{"x":1},
		"topics":[{"id":"a","filter":"x/#","color":"#ff00ff"}]}`))
	if _, migrated, err := MigrateFile(path); err != nil || !migrated {
		t.Fatalf("MigrateFile: migrated=%v err=%v", migrated, err)
	}
	written, _ := os.ReadFile(path)
	doc := semantic(t, written)
	if doc["flutterOnly"] == nil {
		t.Errorf("unknown top-level key dropped:\n%s", written)
	}
	topic := doc["topics"].([]any)[0].(map[string]any)
	if topic["color"] != "#ff00ff" || topic["broker"] != "default" {
		t.Errorf("topic = %v", topic)
	}
}
