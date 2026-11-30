// Package server runs an embedded MQTT broker for Beetty, configured from
// server.json. It is optional: the TUI and the graphical clients can point at
// any broker.
package server

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dlawregiets/beetty/tui/internal/config"
)

// TLSConfig points at a certificate/key pair.
type TLSConfig struct {
	CertFile string `json:"cert_file"`
	KeyFile  string `json:"key_file"`
}

// Listener is one network listener.
type Listener struct {
	Address string     `json:"address"`
	TLS     *TLSConfig `json:"tls,omitempty"`
}

// User is an MQTT credential. Passwords are stored in plain text; keep
// server.json private (it is gitignored). ACL limits the topics the user may
// publish and subscribe to; without rules the user has full access.
type User struct {
	Username string    `json:"username"`
	Password string    `json:"password"`
	ACL      []ACLRule `json:"acl,omitempty"`
}

// Auth holds the credentials required to connect.
type Auth struct {
	Users []User `json:"users"`
}

// Config is the embedded broker configuration.
type Config struct {
	TCP            Listener `json:"tcp"`
	WebSocket      Listener `json:"websocket"`
	Authentication Auth     `json:"authentication"`
	LogLevel       string   `json:"log_level"`
}

// Defaults fills in the conventional TCP listener when none is configured.
func applyDefaults(c *Config) {
	if c.TCP.Address == "" && c.WebSocket.Address == "" {
		c.TCP.Address = ":1883"
	}
	if c.LogLevel == "" {
		c.LogLevel = "info"
	}
}

// Save writes the broker config, creating parent directories, with 0600
// permissions since it contains plain-text credentials.
func Save(path string, c Config) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("create config dir: %w", err)
		}
	}
	out, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(out, '\n'), 0o600); err != nil {
		return fmt.Errorf("write server config %s: %w", path, err)
	}
	return nil
}

// Load reads and validates a server.json.
func Load(path string) (Config, error) {
	var c Config
	raw, err := os.ReadFile(path)
	if err != nil {
		return c, fmt.Errorf("read server config %s: %w", path, err)
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return c, fmt.Errorf("parse server config %s: %w", path, err)
	}
	applyDefaults(&c)
	if err := c.Validate(); err != nil {
		return c, err
	}
	return c, nil
}

// Validate reports configuration the broker cannot start with.
func (c Config) Validate() error {
	if c.TCP.Address == "" && c.WebSocket.Address == "" {
		return fmt.Errorf("at least one listener (tcp or websocket) is required")
	}
	for name, listener := range map[string]Listener{"tcp": c.TCP, "websocket": c.WebSocket} {
		if listener.Address == "" {
			continue
		}
		if listener.TLS != nil {
			if listener.TLS.CertFile == "" || listener.TLS.KeyFile == "" {
				return fmt.Errorf("%s: tls needs cert_file and key_file", name)
			}
		}
	}
	if len(c.Authentication.Users) == 0 {
		return fmt.Errorf("authentication.users must contain at least one user")
	}
	seen := map[string]bool{}
	for i, user := range c.Authentication.Users {
		if strings.TrimSpace(user.Username) == "" {
			return fmt.Errorf("user %d: username is required", i+1)
		}
		// Credentials are looked up by username, so a later duplicate would
		// silently replace an earlier user's password and ACL.
		if seen[user.Username] {
			return fmt.Errorf("user %d (%s): duplicate username", i+1, user.Username)
		}
		seen[user.Username] = true
		if user.Password == "" {
			return fmt.Errorf("user %d (%s): password is required", i+1, user.Username)
		}
		for j, rule := range user.ACL {
			if err := rule.Validate(); err != nil {
				return fmt.Errorf("user %d (%s): acl rule %d: %w", i+1, user.Username, j+1, err)
			}
		}
	}
	return nil
}

// Usernames lists the configured users, for startup logging.
func (c Config) Usernames() []string {
	names := make([]string, 0, len(c.Authentication.Users))
	for _, user := range c.Authentication.Users {
		names = append(names, user.Username)
	}
	return names
}

// DefaultPath is server.json in the settings directory, next to the client's
// config.json: $XDG_CONFIG_HOME/beetty/server.json or ~/.config/beetty/server.json.
func DefaultPath() string {
	return filepath.Join(config.Dir(), "server.json")
}

// ResolvePath picks the server.json used when --server-config is not given:
// the one in the settings directory, else ./server.json (where older versions
// looked), else the settings-directory path, which errors then name.
func ResolvePath() string {
	configured := DefaultPath()
	if _, err := os.Stat(configured); err == nil {
		return configured
	}
	if _, err := os.Stat("server.json"); err == nil {
		return "server.json"
	}
	return configured
}
