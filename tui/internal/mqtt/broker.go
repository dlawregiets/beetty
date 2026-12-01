// Package mqtt connects the TUI to the broker using the shared client config.
package mqtt

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// Endpoint is the parsed broker address.
type Endpoint struct {
	Host string
	Port int
	TLS  bool
	// URL is what paho dials: tcp://, ssl://, ws:// or wss://.
	URL string
}

// ParseBroker accepts every scheme the graphical clients use: MQTT over TCP
// (mqtt://, mqtts://) and MQTT over WebSockets (ws://, wss://).
func ParseBroker(raw string) (Endpoint, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Endpoint{}, fmt.Errorf("broker URL is required")
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return Endpoint{}, fmt.Errorf("invalid broker URL %q: %w", raw, err)
	}
	var tls, websocket bool
	var defaultPort int
	switch scheme := strings.ToLower(parsed.Scheme); scheme {
	case "mqtt", "tcp":
		defaultPort = 1883
	case "mqtts", "ssl", "tls":
		tls = true
		defaultPort = 8883
	case "ws":
		websocket = true
		defaultPort = 80
	case "wss":
		websocket = true
		tls = true
		defaultPort = 443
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
	address := net.JoinHostPort(host, strconv.Itoa(port))
	scheme := "tcp"
	switch {
	case websocket && tls:
		// The WebSocket path is the broker's MQTT endpoint, so it is kept.
		scheme = "wss"
	case websocket:
		scheme = "ws"
	case tls:
		scheme = "ssl"
	}
	path := ""
	if websocket {
		path = parsed.EscapedPath()
		if parsed.RawQuery != "" {
			path += "?" + parsed.RawQuery
		}
	}
	return Endpoint{
		Host: host,
		Port: port,
		TLS:  tls,
		URL:  fmt.Sprintf("%s://%s%s", scheme, address, path),
	}, nil
}
