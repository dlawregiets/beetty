package ui

import (
	"sync"

	"github.com/dlawregiets/beetty/tui/internal/mqtt"
)

// NewStateRelay returns a state callback for the MQTT manager and the channel
// that delivers its reports to the model. The callback never blocks and never
// drops a broker's latest state: while the UI is busy, reports for the same
// broker are merged so only the newest is delivered.
func NewStateRelay() (report func(brokerID string, state mqtt.State, err error), states <-chan StateMsg) {
	var (
		mu      sync.Mutex
		pending = map[string]StateMsg{}
		order   []string
	)
	wake := make(chan struct{}, 1)
	out := make(chan StateMsg)

	report = func(brokerID string, state mqtt.State, err error) {
		mu.Lock()
		if _, queued := pending[brokerID]; !queued {
			order = append(order, brokerID)
		}
		pending[brokerID] = StateMsg{Broker: brokerID, State: state, Err: err}
		mu.Unlock()
		select {
		case wake <- struct{}{}:
		default:
		}
	}

	go func() {
		for range wake {
			for {
				mu.Lock()
				if len(order) == 0 {
					mu.Unlock()
					break
				}
				id := order[0]
				order = order[1:]
				msg := pending[id]
				delete(pending, id)
				mu.Unlock()
				out <- msg
			}
		}
	}()
	return report, out
}
