package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
)

func TestSetupRejectsBrokerURLWithoutHost(t *testing.T) {
	m, _ := setupModel(t, config.Default())
	m = mustUpdate(t, m, special(tea.KeyEnter))
	m = focusBrokerField(t, m, entryURL)
	m = clearFocusedField(m, t)
	m = typeText(m, t, "mqtt://")
	m = mustUpdate(t, m, ctrl('s'))
	if !strings.Contains(m.brokerEntryErr, "no host") {
		t.Errorf("mqtt:// should be rejected for its missing host, got %q", m.brokerEntryErr)
	}
}

func TestSetupKeepsTheGeneratedClientID(t *testing.T) {
	m, applied := setupModel(t, config.Default())
	m = mustUpdate(t, m, ctrl('s'))
	if applied.ClientID == "" || m.cfg.ClientID != applied.ClientID {
		t.Fatalf("client id applied %q, model %q: want the same non-empty id", applied.ClientID, m.cfg.ClientID)
	}
	first := applied.ClientID
	m = mustUpdate(t, m, key("c"))
	m = mustUpdate(t, m, ctrl('s'))
	if applied.ClientID != first {
		t.Errorf("second save changed the client id from %q to %q", first, applied.ClientID)
	}
}

func TestHeaderShowsTheErrorOfAConnectedBroker(t *testing.T) {
	m := newTestModel(t)
	id := m.cfg.ActiveBrokers()[0].ID
	m = mustUpdate(t, m, StateMsg{Broker: id, State: mqtt.StateConnected, Err: errors.New("subscription to beetty/# refused by the broker")})
	_, _, detail := m.connSummary()
	if !strings.Contains(detail, "refused") {
		t.Errorf("detail = %q, want the subscription error", detail)
	}
}

func TestStateRelayKeepsTheLatestStatePerBroker(t *testing.T) {
	report, states := NewStateRelay()
	for range 200 {
		report("a", mqtt.StateReconnecting, nil)
		report("b", mqtt.StateFailed, nil)
	}
	report("a", mqtt.StateConnected, nil)
	report("b", mqtt.StateConnected, nil)
	last := map[string]mqtt.State{}
	for len(last) < 2 || last["a"] != mqtt.StateConnected || last["b"] != mqtt.StateConnected {
		msg := <-states
		last[msg.Broker] = msg.State
	}
}
