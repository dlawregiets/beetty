// Package config reads the same config.json the Flutter client writes, so the
// TUI and the graphical clients share one broker/topic configuration.
package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Broker mirrors the Flutter client's broker settings. ID is what topics
// reference and never changes once created; Name is optional.
type Broker struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	URL           string `json:"url"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	KeepAliveSecs int    `json:"keepAliveSeconds"`
	CleanSession  bool   `json:"cleanSession"`
}

// Topic mirrors a configured topic, including the fields the TUI uses.
type Topic struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Broker           string  `json:"broker"`
	Filter           string  `json:"filter"`
	QoS              int     `json:"qos"`
	DedupeIDPath     string  `json:"dedupeIdPath"`
	DedupeWindowSecs int     `json:"dedupeWindowSeconds"`
	TemplateTitle    *string `json:"templateTitle"`
	TemplateBody     *string `json:"templateBody"`
	Notify           bool    `json:"notify"`
	ShowRawPayload   bool    `json:"showRawPayload"`
	PublishEnabled   bool    `json:"publishEnabled"`
	PublishTopic     string  `json:"publishTopic"`
}

// EffectivePublishTopic is where messages composed for this topic are sent:
// the publish topic, or the filter when none is set (as in the Flutter client).
func (t Topic) EffectivePublishTopic() string {
	if strings.TrimSpace(t.PublishTopic) == "" {
		return t.Filter
	}
	return t.PublishTopic
}

// UnmarshalJSON defaults a missing qos to 1, as the Flutter client does,
// while keeping an explicit 0.
func (t *Topic) UnmarshalJSON(data []byte) error {
	type plainTopic Topic
	decoded := plainTopic{QoS: 1}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*t = Topic(decoded)
	return nil
}

// DisplayName is the topic name, falling back to the filter.
func (t Topic) DisplayName() string {
	if t.Name != "" {
		return t.Name
	}
	return t.Filter
}

// Retention mirrors the Flutter retention settings (unused by the TUI, read so
// unknown-but-known keys round-trip).
type Retention struct {
	MaxMessages int `json:"maxMessages"`
	MaxAgeDays  int `json:"maxAgeDays"`
}

// Notifications carries the settings the TUI honours (per-topic notify is on
// Topic; the rest is informational here).
type Notifications struct {
	BurstWindowSeconds      int    `json:"burstWindowSeconds"`
	BurstMax                int    `json:"burstMax"`
	HideContentOnLockscreen bool   `json:"hideContentOnLockscreen"`
	Sound                   string `json:"sound"`
}

// Config is the shared client configuration (format version 2). The
// version-1 top-level "broker" object is read only to migrate it; see Parse.
type Config struct {
	Version       int           `json:"version"`
	Theme         string        `json:"theme"`
	ClientID      string        `json:"clientId"`
	Brokers       []Broker      `json:"brokers"`
	Topics        []Topic       `json:"topics"`
	Retention     Retention     `json:"retention"`
	Notifications Notifications `json:"notifications"`
}

// Dir is where beetty keeps its settings: $XDG_CONFIG_HOME/beetty, or
// ~/.config/beetty. Both config.json and the broker's server.json live here.
func Dir() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "beetty")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, ".config", "beetty")
}

// DefaultPath is the client config read when --config is not given.
func DefaultPath() string {
	return filepath.Join(Dir(), "config.json")
}

// LegacyPath is where older versions kept config.json:
// $XDG_DATA_HOME/beetty/config.json, or ~/.local/share/beetty/config.json.
func LegacyPath() string {
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, "beetty", "config.json")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "beetty", "config.json")
}

// MigrateLegacy copies a config from LegacyPath to DefaultPath when only the
// old one exists, so upgrading keeps the settings. The old file is left in
// place. It reports the path it copied from.
func MigrateLegacy() (from string, moved bool, err error) {
	target := DefaultPath()
	if _, err := os.Stat(target); err == nil {
		return "", false, nil
	}
	legacy := LegacyPath()
	if legacy == "" {
		return "", false, nil
	}
	raw, err := os.ReadFile(legacy)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read old config %s: %w", legacy, err)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return "", false, fmt.Errorf("create config dir: %w", err)
	}
	if err := os.WriteFile(target, raw, 0o600); err != nil {
		return "", false, fmt.Errorf("write config %s: %w", target, err)
	}
	return legacy, true, nil
}

// Defaults applies the same fallbacks the Flutter client uses when a config
// omits a value.
func applyDefaults(c *Config) {
	if c.Version < CurrentVersion {
		c.Version = CurrentVersion
	}
	if strings.TrimSpace(c.Theme) == "" {
		c.Theme = "beetty"
	}
	for i := range c.Brokers {
		applyBrokerDefaults(&c.Brokers[i])
	}
	if c.Retention.MaxMessages == 0 {
		c.Retention.MaxMessages = 1000
	}
	if c.Retention.MaxAgeDays == 0 {
		c.Retention.MaxAgeDays = 14
	}
	for i := range c.Topics {
		t := &c.Topics[i]
		if strings.TrimSpace(t.Broker) == "" && len(c.Brokers) > 0 {
			t.Broker = c.Brokers[0].ID
		}
		if t.QoS < 0 || t.QoS > 2 {
			t.QoS = 1
		}
		if t.DedupeIDPath == "" {
			t.DedupeIDPath = "id"
		}
		if t.DedupeWindowSecs == 0 {
			t.DedupeWindowSecs = 5
		}
	}
}

// Default returns the config used before one exists, so the TUI can start and
// ask for settings.
func Default() Config {
	c := Config{
		Version: CurrentVersion,
		Theme:   "beetty",
		Brokers: []Broker{{ID: DefaultBrokerID, Name: DefaultBrokerName, URL: defaultBrokerURL, KeepAliveSecs: 60}},
		Topics: []Topic{{
			ID:               "beetty",
			Name:             "Beetty",
			Broker:           DefaultBrokerID,
			Filter:           "beetty/#",
			QoS:              1,
			Notify:           true,
			DedupeIDPath:     "id",
			DedupeWindowSecs: 5,
		}},
		Retention: Retention{MaxMessages: 1000, MaxAgeDays: 14},
	}
	applyDefaults(&c)
	return c
}

// Save writes the config back, creating parent directories. Top-level keys
// of the previous file that this client does not know (the graphical clients
// may write more) are kept; the version-1 broker key is dropped.
func Save(path string, c Config) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("create config dir: %w", err)
		}
	}
	known, err := json.Marshal(c)
	if err != nil {
		return err
	}
	doc := map[string]any{}
	if raw, err := os.ReadFile(path); err == nil {
		// An unreadable previous file is simply replaced.
		if json.Unmarshal(raw, &doc) != nil || doc == nil {
			doc = map[string]any{}
		}
	}
	var fields map[string]any
	if err := json.Unmarshal(known, &fields); err != nil {
		return err
	}
	delete(doc, "broker")
	for key, value := range fields {
		doc[key] = value
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(out, '\n'), 0o600); err != nil {
		return fmt.Errorf("write config %s: %w", path, err)
	}
	return nil
}

// Load reads a config file, migrating a version-1 config in memory and
// applying defaults. It does not validate the broker URLs; the MQTT layer does
// that. MigrateFile rewrites a version-1 file on disk.
func Load(path string) (Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}
	c, err := Parse(raw)
	if err != nil {
		return c, fmt.Errorf("parse config %s: %w", path, err)
	}
	return c, nil
}

// GenerateClientID returns a stable-looking id in the same shape as the
// Flutter client's ("beetty-" plus 12 hex characters).
func GenerateClientID() string {
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return "beetty-tui"
	}
	return "beetty-" + hex.EncodeToString(buf)
}

// EnsureClientID fills in a client id when the config has none and writes it
// back, so the persistent MQTT session (and this client's own-message
// suppression) survives restarts.
//
// An empty id with cleanSession=false is rejected by most brokers: MQTT 3.1.1
// only allows an empty identifier for a clean session.
func EnsureClientID(path string, cfg *Config) error {
	if strings.TrimSpace(cfg.ClientID) != "" {
		return nil
	}
	id := GenerateClientID()

	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config %s: %w", path, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("parse config %s: %w", path, err)
	}
	if needsMigration(raw) {
		// Never write the version-1 broker key back: store the migrated
		// brokers and topics, keeping the original file as a backup first.
		if _, err := WriteBackup(path, raw); err != nil {
			return err
		}
		migrateDoc(doc, *cfg)
	}
	doc["clientId"] = id
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(out, '\n'), 0o600); err != nil {
		return fmt.Errorf("write config %s: %w", path, err)
	}
	cfg.ClientID = id
	return nil
}

// Validate reports the first problem the TUI cannot work around.
func (c Config) Validate() error {
	if len(c.Brokers) == 0 {
		//nolint:staticcheck // ST1005: user-facing message, shown as-is in the setup screen
		return fmt.Errorf("At least one broker is required")
	}
	brokers := map[string]bool{}
	for i, b := range c.Brokers {
		prefix := fmt.Sprintf("Broker %d (%s): ", i+1, b.DisplayName())
		switch {
		case strings.TrimSpace(b.ID) == "":
			return fmt.Errorf("%smissing id", prefix)
		case brokers[b.ID]:
			return fmt.Errorf("%sduplicate id %q", prefix, b.ID)
		case strings.TrimSpace(b.URL) == "":
			return fmt.Errorf("%sbroker URL is required", prefix)
		}
		brokers[b.ID] = true
	}
	if len(c.Topics) == 0 {
		return fmt.Errorf("no topics configured")
	}
	seen := map[string]bool{}
	for i, t := range c.Topics {
		if t.Filter == "" {
			return fmt.Errorf("topic %d: filter is required", i+1)
		}
		if seen[t.ID] {
			return fmt.Errorf("topic %d: duplicate id %q", i+1, t.ID)
		}
		if !brokers[t.Broker] {
			return fmt.Errorf("Topic %d: unknown broker %q", i+1, t.Broker)
		}
		seen[t.ID] = true
	}
	return nil
}
