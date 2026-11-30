package server

import (
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"os"

	mqtt "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/listeners"
)

// Broker is a running embedded MQTT server.
type Broker struct {
	srv       *mqtt.Server
	listeners []listeners.Listener
	logger    *slog.Logger
	users     []string
}

// New builds a broker that logs to stderr.
func New(cfg Config) (*Broker, error) {
	return NewWithLogger(cfg, stderrLogger(cfg.LogLevel))
}

// NewWithLogger builds a broker whose logs go to the given logger, so a TUI can
// capture them instead of writing over the screen.
func NewWithLogger(cfg Config, logger *slog.Logger) (_ *Broker, err error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if logger == nil {
		logger = stderrLogger(cfg.LogLevel)
	}
	srv := mqtt.New(&mqtt.Options{Logger: logger})
	// A listener added before a later step fails is already bound; close the
	// server so a rollback can bind the same port again.
	defer func() {
		if err != nil {
			_ = srv.Close()
		}
	}()

	// One hook both authenticates and enforces each user's ACL rules.
	if err := srv.AddHook(newAccessHook(cfg.Authentication.Users), nil); err != nil {
		return nil, fmt.Errorf("add auth hook: %w", err)
	}

	broker := &Broker{srv: srv, logger: logger, users: cfg.Usernames()}

	if cfg.TCP.Address != "" {
		tlsConfig, err := loadTLS(cfg.TCP.TLS)
		if err != nil {
			return nil, fmt.Errorf("tcp: %w", err)
		}
		tcp := listeners.NewTCP(listeners.Config{
			ID:        "tcp",
			Address:   cfg.TCP.Address,
			TLSConfig: tlsConfig,
		})
		if err := srv.AddListener(tcp); err != nil {
			return nil, fmt.Errorf("add tcp listener: %w", err)
		}
		broker.listeners = append(broker.listeners, tcp)
	}

	if cfg.WebSocket.Address != "" {
		tlsConfig, err := loadTLS(cfg.WebSocket.TLS)
		if err != nil {
			return nil, fmt.Errorf("websocket: %w", err)
		}
		// mochi binds the WebSocket listener only inside Serve, where a
		// failure is just logged. Check the address can be bound now, so a
		// busy or invalid address fails here and Restart rolls back.
		if err := probeListen(cfg.WebSocket.Address); err != nil {
			return nil, fmt.Errorf("websocket: %w", err)
		}
		ws := listeners.NewWebsocket(listeners.Config{
			ID:        "ws",
			Address:   cfg.WebSocket.Address,
			TLSConfig: tlsConfig,
		})
		if err := srv.AddListener(ws); err != nil {
			return nil, fmt.Errorf("add websocket listener: %w", err)
		}
		broker.listeners = append(broker.listeners, ws)
	}

	return broker, nil
}

// probeListen reports whether address can be bound right now.
func probeListen(address string) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	return listener.Close()
}

func loadTLS(cfg *TLSConfig) (*tls.Config, error) {
	if cfg == nil {
		return nil, nil
	}
	cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("load tls keypair: %w", err)
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}, nil
}

// Start begins serving in the background; Serve blocks until Close.
func (b *Broker) Start() error {
	go func() {
		if err := b.srv.Serve(); err != nil {
			b.logger.Error("mqtt server stopped", "error", err)
		}
	}()
	return nil
}

// Addresses lists the listener addresses, resolved (useful with ":0" in tests).
func (b *Broker) Addresses() []string {
	out := make([]string, 0, len(b.listeners))
	for _, listener := range b.listeners {
		out = append(out, listener.Protocol()+"://"+listener.Address())
	}
	return out
}

// TCPAddress returns a loopback dial address for the TCP listener, suitable
// for the TUI when it runs alongside the embedded broker.
func (b *Broker) TCPAddress() (string, bool) {
	for _, listener := range b.listeners {
		if listener.Protocol() != "tcp" {
			continue
		}
		address := normaliseTCPAddress(listener.Address())
		if address == "" {
			return "", false
		}
		return address, true
	}
	return "", false
}

// normaliseTCPAddress turns a wildcard bind address into one a local client can
// dial. It returns "" when the address cannot be split.
func normaliseTCPAddress(address string) string {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return ""
	}
	switch host {
	case "", "0.0.0.0", "::", "[::]":
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}

// Users lists the configured usernames (never passwords).
func (b *Broker) Users() []string { return b.users }

// Close stops the broker and disconnects clients.
func (b *Broker) Close() error { return b.srv.Close() }

func stderrLogger(name string) *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: level(name),
	}))
}

func level(name string) slog.Level {
	switch name {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
