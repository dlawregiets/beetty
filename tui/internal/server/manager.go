package server

import (
	"fmt"
	"log/slog"
	"sync"
)

// Manager owns the running broker: it can report status and restart the broker
// with a new configuration, writing the accepted config to disk.
type Manager struct {
	mu     sync.Mutex
	path   string
	cfg    Config
	broker *Broker
	logs   *LogBuffer
}

// NewManager starts a broker that logs to stderr.
func NewManager(path string, cfg Config) (*Manager, error) {
	return newManager(path, cfg, nil)
}

// NewManagerCapturing starts a broker that collects its logs in memory instead
// of writing to stderr, for display inside the TUI.
func NewManagerCapturing(path string, cfg Config, bufferSize int) (*Manager, error) {
	return newManager(path, cfg, NewLogBuffer(bufferSize))
}

func newManager(path string, cfg Config, logs *LogBuffer) (*Manager, error) {
	m := &Manager{path: path, cfg: cfg, logs: logs}
	if err := m.startLocked(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Manager) startLocked() error {
	var broker *Broker
	var err error
	if m.logs != nil {
		logger := slog.New(slog.NewTextHandler(m.logs, &slog.HandlerOptions{
			Level: level(m.cfg.LogLevel),
		}))
		broker, err = NewWithLogger(m.cfg, logger)
	} else {
		broker, err = New(m.cfg)
	}
	if err != nil {
		return err
	}
	if err := broker.Start(); err != nil {
		_ = broker.Close()
		return err
	}
	m.broker = broker
	return nil
}

// Config returns the running configuration.
func (m *Manager) Config() Config {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg
}

// Logs returns the captured broker log lines, oldest first. Empty when the
// manager logs to stderr.
func (m *Manager) Logs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.logs == nil {
		return nil
	}
	return m.logs.Lines()
}

// Summary reports the listener addresses and usernames, for the status screen.
func (m *Manager) Summary() (addresses, users []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.broker == nil {
		return nil, nil
	}
	return m.broker.Addresses(), m.broker.Users()
}

// TCPAddress is a loopback dial address for the running broker's TCP
// listener; see Broker.TCPAddress.
func (m *Manager) TCPAddress() (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.broker == nil {
		return "", false
	}
	return m.broker.TCPAddress()
}

// Restart applies next: it validates, stops the current broker, starts the new
// one and saves the file. A failing start rolls back to the previous config, so
// a typo cannot leave you without a broker.
func (m *Manager) Restart(next Config) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := next.Validate(); err != nil {
		return err
	}

	previous := m.cfg
	if m.broker != nil {
		_ = m.broker.Close()
		m.broker = nil
	}

	m.cfg = next
	if err := m.startLocked(); err != nil {
		m.cfg = previous
		rollbackErr := m.startLocked()
		if rollbackErr != nil {
			return fmt.Errorf("%v (and the previous broker could not be restored: %v)", err, rollbackErr)
		}
		return fmt.Errorf("%v (previous broker restored)", err)
	}

	if err := Save(m.path, next); err != nil {
		return err
	}
	return nil
}

// Close stops the broker.
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.broker != nil {
		_ = m.broker.Close()
		m.broker = nil
	}
}
