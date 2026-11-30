// Package mqtt connects the TUI to the broker using the shared client config.
package mqtt

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// Endpoint is the parsed broker address.
type Endpoint struct {
	Host string
	Port int
	TLS  bool
	URL  string
}

// ParseBroker accepts the schemes the graphical clients use for native builds
// (mqtt://, mqtts://) and rejects browser-only ones with a clear message.
func ParseBroker(raw string) (Endpoint, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Endpoint{}, fmt.Errorf("broker URL is required")
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return Endpoint{}, fmt.Errorf("invalid broker URL %q: %w", raw, err)
	}
	var tls bool
	var defaultPort int
	switch strings.ToLower(parsed.Scheme) {
	case "mqtt", "tcp":
		defaultPort = 1883
	case "mqtts", "ssl", "tls":
		tls = true
		defaultPort = 8883
	case "ws", "wss":
		return Endpoint{}, fmt.Errorf("the TUI speaks MQTT over TCP; use mqtt:// or mqtts:// (got %s)", parsed.Scheme)
	default:
		return Endpoint{}, fmt.Errorf("unsupported broker scheme %q", parsed.Scheme)
	}
	host := parsed.Hostname()
	if host == "" {
		return Endpoint{}, fmt.Errorf("broker URL %q has no host", raw)
	}
	port := defaultPort
	if p := parsed.Port(); p != "" {
		port, err = strconv.Atoi(p)
		if err != nil || port <= 0 || port > 65535 {
			return Endpoint{}, fmt.Errorf("broker URL %q has an invalid port", raw)
		}
	}
	scheme := "tcp"
	if tls {
		scheme = "ssl"
	}
	return Endpoint{
		Host: host,
		Port: port,
		TLS:  tls,
		URL:  fmt.Sprintf("%s://%s:%d", scheme, host, port),
	}, nil
}
