package mqtt_test

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
	"github.com/dlawregiets/beetty/tui/internal/server"
)

// startBroker runs an embedded broker on a free port and returns its URL.
func startBroker(t *testing.T) string {
	t.Helper()
	manager, err := server.NewManager(t.TempDir()+"/server.json", server.Config{
		TCP:            server.Listener{Address: "127.0.0.1:0"},
		Authentication: server.Auth{Users: []server.User{{Username: "u", Password: "p"}}},
		LogLevel:       "error",
	})
	if err != nil {
		t.Fatalf("broker: %v", err)
	}
	t.Cleanup(manager.Close)
	addresses, _ := manager.Summary()
	return "mqtt://" + strings.TrimPrefix(addresses[0], "tcp://")
}

type recorder struct {
	mu     sync.Mutex
	events chan mqtt.Event
	states map[string]mqtt.State
}

func newRecorder() *recorder {
	return &recorder{events: make(chan mqtt.Event, 16), states: map[string]mqtt.State{}}
}

func (r *recorder) state(brokerID string, state mqtt.State, _ error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.states[brokerID] = state
}

func (r *recorder) get(brokerID string) (mqtt.State, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[brokerID]
	return state, ok
}

func waitConnected(t *testing.T, r *recorder, ids ...string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for _, id := range ids {
		for {
			if state, _ := r.get(id); state == mqtt.StateConnected {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("broker %s never connected", id)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
}

func TestManagerConnectsEveryActiveBrokerAndTagsEvents(t *testing.T) {
	cfg := config.Config{
		ClientID: "manager-test",
		Brokers: []config.Broker{
			{ID: "home", URL: startBroker(t), Username: "u", Password: "p", CleanSession: true},
			{ID: "work", URL: startBroker(t), Username: "u", Password: "p", CleanSession: true},
			{ID: "idle", URL: "mqtt://127.0.0.1:1", CleanSession: true},
		},
		Topics: []config.Topic{
			{ID: "h", Broker: "home", Filter: "alerts/#", QoS: 1},
			{ID: "w", Broker: "work", Filter: "alerts/#", QoS: 1},
		},
	}
	r := newRecorder()
	manager := mqtt.NewManager(func(e mqtt.Event) { r.events <- e }, r.state)
	defer manager.Close()
	if err := manager.Apply(cfg); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	waitConnected(t, r, "home", "work")
	if _, ok := r.get("idle"); ok {
		t.Error("a broker without topics must not be connected")
	}

	// Publishing through one broker reaches only that broker's subscription,
	// and the event names the broker it came from.
	deadline := time.Now().Add(5 * time.Second)
	for {
		if err := manager.Publish("work", "alerts/x", "hi", 1); err != nil {
			t.Fatalf("Publish: %v", err)
		}
		select {
		case event := <-r.events:
			if event.Broker != "work" || event.Topic != "alerts/x" {
				t.Fatalf("event = %+v, want one from work", event)
			}
			select {
			case extra := <-r.events:
				t.Fatalf("unexpected second event %+v", extra)
			case <-time.After(300 * time.Millisecond):
			}
			if err := manager.Publish("idle", "alerts/x", "hi", 1); err == nil {
				t.Error("publishing through an unconnected broker should fail")
			}
			return
		case <-time.After(200 * time.Millisecond):
			if time.Now().After(deadline) {
				t.Fatal("published message never arrived")
			}
		}
	}
}

func TestManagerApplyReportsTheFailingBroker(t *testing.T) {
	manager := mqtt.NewManager(nil, nil)
	defer manager.Close()
	err := manager.Apply(config.Config{
		Brokers: []config.Broker{{ID: "bad", Name: "Web", URL: "ftp://h:8080"}},
		Topics:  []config.Topic{{ID: "t", Broker: "bad", Filter: "x"}},
	})
	if err == nil || !strings.HasPrefix(err.Error(), "Broker 1 (Web): ") {
		t.Errorf("Apply error = %v, want a Broker 1 (Web) prefix", err)
	}
}
