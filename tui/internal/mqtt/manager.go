package mqtt

import (
	"fmt"
	"sync"

	"github.com/dlawregiets/beetty/tui/internal/config"
)

// Manager keeps one Client per active broker (a broker with at least one
// topic), all sharing the config's client id. Publishes run on command
// goroutines while Apply runs on the UI's, so access is locked.
type Manager struct {
	onEvent func(Event)
	onState func(brokerID string, state State, err error)

	mu      sync.Mutex
	clients map[string]*Client
}

// NewManager returns a manager with no connections; Apply starts them.
// onState receives the id of the broker whose state changed.
func NewManager(onEvent func(Event), onState func(brokerID string, state State, err error)) *Manager {
	return &Manager{onEvent: onEvent, onState: onState, clients: map[string]*Client{}}
}

// Apply replaces every connection with one per active broker of cfg, each
// subscribed only to its own topics. When a broker cannot be set up, the
// error names it ("Broker <n> (<name>): …") and the old connections stay.
// The old connections are closed before the new ones open.
func (m *Manager) Apply(cfg config.Config) error {
	// Check every active broker first, so a bad one leaves the old
	// connections alone.
	if err := Validate(cfg); err != nil {
		return err
	}

	// Close the old connections before opening new ones: they share the
	// MQTT client id, and the broker would let each take over the other.
	m.mu.Lock()
	previous := m.clients
	m.clients = map[string]*Client{}
	m.mu.Unlock()
	for _, c := range previous {
		c.Close()
	}

	next := map[string]*Client{}
	for index, broker := range cfg.Brokers {
		topics := cfg.TopicsFor(broker.ID)
		if len(topics) == 0 {
			continue
		}
		id := broker.ID
		onState := func(state State, err error) {
			if m.onState != nil {
				m.onState(id, state, err)
			}
		}
		client, err := New(broker, cfg.ClientID, topics, m.onEvent, onState)
		if err != nil {
			for _, c := range next {
				c.Close()
			}
			//nolint:staticcheck // ST1005: user-facing, matches the phrases config uses
			return fmt.Errorf("Broker %d (%s): %w", index+1, broker.DisplayName(), err)
		}
		next[id] = client
	}

	m.mu.Lock()
	m.clients = next
	m.mu.Unlock()
	return nil
}

// Validate reports the first active broker of cfg that cannot be connected
// to, in the same form as Apply.
func Validate(cfg config.Config) error {
	for index, broker := range cfg.Brokers {
		if len(cfg.TopicsFor(broker.ID)) == 0 {
			continue
		}
		if _, err := ParseBroker(broker.URL); err != nil {
			//nolint:staticcheck // ST1005: user-facing, matches the phrases config uses
			return fmt.Errorf("Broker %d (%s): %w", index+1, broker.DisplayName(), err)
		}
	}
	return nil
}

// Publish sends through the named broker's connection.
func (m *Manager) Publish(brokerID, topic, payload string, qos int) error {
	m.mu.Lock()
	client := m.clients[brokerID]
	m.mu.Unlock()
	if client == nil {
		return fmt.Errorf("not connected to broker %q", brokerID)
	}
	return client.Publish(topic, payload, qos)
}

// Close disconnects every broker.
func (m *Manager) Close() {
	m.mu.Lock()
	clients := m.clients
	m.clients = map[string]*Client{}
	m.mu.Unlock()
	for _, c := range clients {
		c.Close()
	}
}
