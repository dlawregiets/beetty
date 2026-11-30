package ui

import (
	"fmt"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
)

// brokerState is a broker's last reported state; a broker that has not
// reported yet is connecting.
func (m Model) brokerState(brokerID string) connState {
	if state, ok := m.conns[brokerID]; ok {
		return state
	}
	return connState{state: mqtt.StateConnecting}
}

// brokerName is a broker's display name, or its id when it is unknown.
func (m Model) brokerName(brokerID string) string {
	if broker, ok := m.cfg.BrokerByID(brokerID); ok {
		return broker.DisplayName()
	}
	return brokerID
}

// stateRank orders states from best to worst for the aggregate.
func stateRank(state mqtt.State) int {
	switch state {
	case mqtt.StateConnected:
		return 0
	case mqtt.StateConnecting:
		return 1
	case mqtt.StateReconnecting:
		return 2
	case mqtt.StateDisconnected:
		return 3
	default: // StateFailed and anything unknown
		return 4
	}
}

// connSummary is the header's connection state. With one active broker it is
// that broker's state, as before. With several it is Connected when all are
// up, otherwise "<k>/<n> connected", with the worst state for the dot and the
// worst broker (and its error) as a short detail.
func (m Model) connSummary() (label string, worst mqtt.State, detail string) {
	active := m.cfg.ActiveBrokers()
	switch len(active) {
	case 0:
		return string(mqtt.StateConnecting), mqtt.StateConnecting, ""
	case 1:
		state := m.brokerState(active[0].ID)
		if state.err != nil {
			detail = state.err.Error()
		}
		return string(state.state), state.state, detail
	}
	connected := 0
	worst = mqtt.StateConnected
	var worstBroker config.Broker
	for _, broker := range active {
		state := m.brokerState(broker.ID).state
		if state == mqtt.StateConnected {
			connected++
		}
		if stateRank(state) > stateRank(worst) {
			worst, worstBroker = state, broker
		}
	}
	if connected == len(active) {
		// All up, but a connected broker can still report an error, such
		// as a refused subscription.
		for _, broker := range active {
			if err := m.brokerState(broker.ID).err; err != nil {
				return string(mqtt.StateConnected), mqtt.StateConnected, broker.DisplayName() + ": " + err.Error()
			}
		}
		return string(mqtt.StateConnected), mqtt.StateConnected, ""
	}
	detail = worstBroker.DisplayName() + ": " + string(worst)
	if err := m.brokerState(worstBroker.ID).err; err != nil {
		detail = worstBroker.DisplayName() + ": " + err.Error()
	}
	return fmt.Sprintf("%d/%d connected", connected, len(active)), worst, detail
}
