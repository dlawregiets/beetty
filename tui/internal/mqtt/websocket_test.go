package mqtt_test

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
	"github.com/dlawregiets/beetty/tui/internal/server"
)

// freePort reserves a port and closes it, so the broker can bind the number
// the test dials (mochi reports the configured websocket address, not the one
// it bound).
func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	return address
}

// TestWebsocketBrokerURLConnects proves a ws:// broker URL works end to end:
// the client dials the embedded broker's WebSocket listener, subscribes and
// receives a publish.
func TestWebsocketBrokerURLConnects(t *testing.T) {
	manager, err := server.NewManager(t.TempDir()+"/server.json", server.Config{
		TCP:            server.Listener{Address: "127.0.0.1:0"},
		WebSocket:      server.Listener{Address: freePort(t)},
		Authentication: server.Auth{Users: []server.User{{Username: "u", Password: "p"}}},
		LogLevel:       "error",
	})
	if err != nil {
		t.Fatalf("broker: %v", err)
	}
	defer manager.Close()

	addresses, _ := manager.Summary()
	var wsURL string
	for _, address := range addresses {
		if trimmed, ok := strings.CutPrefix(address, "ws://"); ok {
			wsURL = "ws://" + trimmed
		}
	}
	if wsURL == "" {
		t.Fatalf("no websocket listener in %v", addresses)
	}

	events := make(chan mqtt.Event, 4)
	connected := make(chan struct{}, 1)
	client, err := mqtt.New(
		config.Broker{URL: wsURL, Username: "u", Password: "p", CleanSession: true},
		"websocket-test",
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
	case state := <-time.After(5 * time.Second):
		t.Fatal("client never connected over ws:", state)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		if err := client.Publish("beetty/share", `{"clientId":"x","message":"hi"}`, 1); err != nil {
			t.Fatalf("Publish: %v", err)
		}
		select {
		case event := <-events:
			if event.Topic != "beetty/share" {
				t.Errorf("event = %+v", event)
			}
			return
		case <-time.After(200 * time.Millisecond):
			if time.Now().After(deadline) {
				t.Fatal("published message never arrived over ws")
			}
		}
	}
}
