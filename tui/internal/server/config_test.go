package server

import (
	"os"
	"path/filepath"
	"testing"
)

func validConfig() Config {
	return Config{
		TCP:            Listener{Address: ":1883"},
		Authentication: Auth{Users: []User{{Username: "beetty", Password: "secret"}}},
	}
}

func TestValidate(t *testing.T) {
	if err := validConfig().Validate(); err != nil {
		t.Errorf("valid config rejected: %v", err)
	}

	noListener := validConfig()
	noListener.TCP = Listener{}
	if err := noListener.Validate(); err == nil {
		t.Error("expected an error with no listeners")
	}

	noUsers := validConfig()
	noUsers.Authentication.Users = nil
	if err := noUsers.Validate(); err == nil {
		t.Error("expected an error with no users")
	}

	blankUser := validConfig()
	blankUser.Authentication.Users = []User{{Username: " ", Password: "x"}}
	if err := blankUser.Validate(); err == nil {
		t.Error("expected an error for a blank username")
	}

	blankPassword := validConfig()
	blankPassword.Authentication.Users = []User{{Username: "beetty"}}
	if err := blankPassword.Validate(); err == nil {
		t.Error("expected an error for a blank password")
	}

	brokenTLS := validConfig()
	brokenTLS.TCP.TLS = &TLSConfig{CertFile: "cert.pem"}
	if err := brokenTLS.Validate(); err == nil {
		t.Error("expected an error for half a TLS config")
	}
}

func TestLoadAppliesDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "server.json")
	body := `{"authentication":{"users":[{"username":"beetty","password":"secret"}]}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.TCP.Address != ":1883" {
		t.Errorf("default TCP address = %q", cfg.TCP.Address)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("default log level = %q", cfg.LogLevel)
	}
	if got := cfg.Usernames(); len(got) != 1 || got[0] != "beetty" {
		t.Errorf("usernames = %v", got)
	}
}

func TestLoadRejectsBadFiles(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("expected an error for a missing file")
	}
	dir := t.TempDir()
	bad := filepath.Join(dir, "server.json")
	if err := os.WriteFile(bad, []byte("{nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bad); err == nil {
		t.Error("expected an error for malformed JSON")
	}
}

func TestLevel(t *testing.T) {
	cases := map[string]string{
		"debug": "DEBUG", "warn": "WARN", "error": "ERROR", "info": "INFO", "": "INFO",
	}
	for in, want := range cases {
		if got := level(in).String(); got != want {
			t.Errorf("level(%q) = %s, want %s", in, got, want)
		}
	}
}
