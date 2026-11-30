package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// CurrentVersion is the config format version this client writes: a list of
// brokers, with every topic naming its broker.
const CurrentVersion = 2

// DefaultBrokerID and DefaultBrokerName identify the broker a version-1 config
// migrates to, and the one a brand-new config starts with.
const (
	DefaultBrokerID   = "default"
	DefaultBrokerName = "Default"
)

const defaultBrokerURL = "mqtt://localhost:1883"

// BackupName is the file a version-1 config is copied to, next to the config,
// before it is first rewritten in the current format.
const BackupName = "config.v1.json"

func applyBrokerDefaults(b *Broker) {
	if b.URL == "" {
		b.URL = defaultBrokerURL
	}
	if b.KeepAliveSecs == 0 {
		b.KeepAliveSecs = 60
	}
}

// DisplayName is the broker name, falling back to the URL host, then the id.
func (b Broker) DisplayName() string {
	if name := strings.TrimSpace(b.Name); name != "" {
		return name
	}
	if parsed, err := url.Parse(strings.TrimSpace(b.URL)); err == nil && parsed.Hostname() != "" {
		return parsed.Hostname()
	}
	return b.ID
}

// legacyDoc holds the keys that tell a version-1 config apart.
type legacyDoc struct {
	Version int             `json:"version"`
	Broker  json.RawMessage `json:"broker"`
}

// needsMigration reports whether raw is a version-1 config (or still carries
// the version-1 broker key) and so must be rewritten in the current format.
func needsMigration(raw []byte) bool {
	var doc legacyDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return false
	}
	return doc.Version < CurrentVersion || len(doc.Broker) > 0
}

// Parse decodes a config, migrating a version-1 document (one "broker" object,
// topics without "broker") to the current format and applying defaults:
// the old broker becomes broker "default"/"Default", and every topic without
// a broker is assigned to the first broker. When both "brokers" (non-empty)
// and "broker" are present, "brokers" wins.
func Parse(raw []byte) (Config, error) {
	var c Config
	if err := json.Unmarshal(raw, &c); err != nil {
		return Config{}, err
	}
	var legacy struct {
		Broker *Broker `json:"broker"`
	}
	// The document already decoded; a malformed legacy key is just ignored.
	_ = json.Unmarshal(raw, &legacy)
	if len(c.Brokers) == 0 && (c.Version < CurrentVersion || legacy.Broker != nil) {
		broker := Broker{}
		if legacy.Broker != nil {
			broker = *legacy.Broker
		}
		broker.ID = DefaultBrokerID
		broker.Name = DefaultBrokerName
		c.Brokers = []Broker{broker}
	}
	applyDefaults(&c)
	return c, nil
}

// BackupPath is where MigrateFile keeps the original of the config at path.
func BackupPath(path string) string {
	return filepath.Join(filepath.Dir(path), BackupName)
}

// WriteBackup copies the original config bytes to BackupPath (mode 0600). An
// existing backup is never overwritten. It returns the backup path.
func WriteBackup(path string, raw []byte) (string, error) {
	backup := BackupPath(path)
	file, err := os.OpenFile(backup, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return backup, nil
	}
	if err != nil {
		return "", fmt.Errorf("write config backup %s: %w", backup, err)
	}
	if _, err := file.Write(raw); err != nil {
		_ = file.Close()
		return "", fmt.Errorf("write config backup %s: %w", backup, err)
	}
	if err := file.Close(); err != nil {
		return "", fmt.Errorf("write config backup %s: %w", backup, err)
	}
	return backup, nil
}

// migrateDoc rewrites a decoded version-1 document in place from its parsed
// config, keeping keys this client does not know (the graphical clients may
// write more) and dropping the version-1 broker key.
func migrateDoc(doc map[string]any, cfg Config) {
	delete(doc, "broker")
	doc["version"] = cfg.Version
	doc["brokers"] = cfg.Brokers
	rawTopics, ok := doc["topics"].([]any)
	if !ok || len(rawTopics) != len(cfg.Topics) {
		doc["topics"] = cfg.Topics
		return
	}
	for i, item := range rawTopics {
		topic, ok := item.(map[string]any)
		if !ok {
			doc["topics"] = cfg.Topics
			return
		}
		topic["broker"] = cfg.Topics[i].Broker
	}
}

// MigrateFile rewrites a version-1 config at path in the current format,
// first copying the original to BackupPath (never overwriting an existing
// backup). A missing file or a current-format file is left alone. It reports
// the backup path and whether the file was migrated.
func MigrateFile(path string) (backup string, migrated bool, err error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read config %s: %w", path, err)
	}
	if !needsMigration(raw) {
		return "", false, nil
	}
	cfg, err := Parse(raw)
	if err != nil {
		return "", false, fmt.Errorf("parse config %s: %w", path, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return "", false, fmt.Errorf("parse config %s: %w", path, err)
	}
	backup, err = WriteBackup(path, raw)
	if err != nil {
		return "", false, err
	}
	migrateDoc(doc, cfg)
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return backup, false, err
	}
	if err := os.WriteFile(path, append(out, '\n'), 0o600); err != nil {
		return backup, false, fmt.Errorf("write config %s: %w", path, err)
	}
	return backup, true, nil
}

// slug lowercases a name and joins its ASCII letters and digits with dashes.
func slug(name string) string {
	var out strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if dash && out.Len() > 0 {
				out.WriteByte('-')
			}
			out.WriteRune(r)
			dash = false
			continue
		}
		dash = true
	}
	return out.String()
}

// UniqueBrokerID makes an id for a new broker from its name: a slug, made
// unique among existing with -2, -3, … ("broker" when the name has no
// letters or digits).
func UniqueBrokerID(name string, existing []Broker) string {
	base := slug(name)
	if base == "" {
		base = "broker"
	}
	taken := map[string]bool{}
	for _, b := range existing {
		taken[b.ID] = true
	}
	id := base
	for n := 2; taken[id]; n++ {
		id = base + "-" + strconv.Itoa(n)
	}
	return id
}

// BrokerByID returns the broker with the given id.
func (c Config) BrokerByID(id string) (Broker, bool) {
	for _, b := range c.Brokers {
		if b.ID == id {
			return b, true
		}
	}
	return Broker{}, false
}

// TopicsFor returns the topics assigned to a broker, in config order.
func (c Config) TopicsFor(brokerID string) []Topic {
	var topics []Topic
	for _, t := range c.Topics {
		if t.Broker == brokerID {
			topics = append(topics, t)
		}
	}
	return topics
}

// ActiveBrokers are the brokers with at least one topic, in config order;
// only these are connected.
func (c Config) ActiveBrokers() []Broker {
	var active []Broker
	for _, b := range c.Brokers {
		if len(c.TopicsFor(b.ID)) > 0 {
			active = append(active, b)
		}
	}
	return active
}
