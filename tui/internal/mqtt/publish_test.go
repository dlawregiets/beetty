package mqtt_test

import (
	"testing"
	"time"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
	"github.com/dlawregiets/beetty/tui/internal/server"
)

func TestPublishReachesSubscribers(t *testing.T) {
	manager, err := server.NewManager(t.TempDir()+"/server.json", server.Config{
		TCP:            server.Listener{Address: "127.0.0.1:0"},
		Authentication: server.Auth{Users: []server.User{{Username: "u", Password: "p"}}},
		LogLevel:       "error",
	})
	if err != nil {
		t.Fatalf("broker: %v", err)
	}
	defer manager.Close()
	addresses, _ := manager.Summary()

	events := make(chan mqtt.Event, 4)
	connected := make(chan struct{}, 1)
	client, err := mqtt.New(
		config.Broker{URL: "mqtt://" + addresses[0][len("tcp://"):], Username: "u", Password: "p", CleanSession: true},
		"publish-test",
		[]config.Topic{{ID: "t", Filter: "beetty/#", QoS: 1}},
		func(event mqtt.Event) { events <- event },
		func(state mqtt.State, _ error) {
			if state == mqtt.StateConnected {
				select {
				case connected <- struct{}{}:
				default:
				}
			}
		},
	)
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	defer client.Close()

	select {
	case <-connected:
	case <-time.After(5 * time.Second):
		t.Fatal("client never connected")
	}
	// Subscriptions are made on connect; give the broker a moment to apply them.
	deadline := time.Now().Add(5 * time.Second)
	for {
		if err := client.Publish("beetty/share", `{"clientId":"x","message":"hi"}`, 1); err != nil {
			t.Fatalf("Publish: %v", err)
		}
		select {
		case event := <-events:
			if event.Topic != "beetty/share" || event.Payload != `{"clientId":"x","message":"hi"}` {
				t.Errorf("event = %+v", event)
			}
			return
		case <-time.After(200 * time.Millisecond):
			if time.Now().After(deadline) {
				t.Fatal("published message never arrived")
			}
		}
	}
}
