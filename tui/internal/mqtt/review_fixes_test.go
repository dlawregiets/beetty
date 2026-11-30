package mqtt_test

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
	"github.com/dlawregiets/beetty/tui/internal/server"
)

func TestClosedClientReportsNoState(t *testing.T) {
	var closed, late atomic.Bool
	client, err := mqtt.New(
		config.Broker{URL: "mqtt://127.0.0.1:1", CleanSession: true},
		"closed-test", []config.Topic{{ID: "t", Filter: "x"}}, nil,
		func(state mqtt.State, _ error) {
			if closed.Load() {
				late.Store(true)
			}
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	closed.Store(true)
	client.Close()
	time.Sleep(1500 * time.Millisecond)
	if late.Load() {
		t.Error("a closed client reported a state")
	}
}

func TestRefusedSubscriptionIsReported(t *testing.T) {
	manager, err := server.NewManager(t.TempDir()+"/server.json", server.Config{
		TCP: server.Listener{Address: "127.0.0.1:0"},
		Authentication: server.Auth{Users: []server.User{{
			Username: "u", Password: "p",
			ACL: []server.ACLRule{{Filter: "other/#", Access: server.AccessReadWrite}},
		}}},
		LogLevel: "error",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	addresses, _ := manager.Summary()

	errs := make(chan error, 8)
	client, err := mqtt.New(
		config.Broker{URL: "mqtt://" + strings.TrimPrefix(addresses[0], "tcp://"), Username: "u", Password: "p", CleanSession: true},
		"refused-test", []config.Topic{{ID: "t", Filter: "beetty/#", QoS: 1}}, nil,
		func(state mqtt.State, err error) {
			if err != nil {
				errs <- err
			}
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	select {
	case err := <-errs:
		if !strings.Contains(err.Error(), "beetty/#") {
			t.Errorf("error = %v, want it to name the refused filter", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("refused subscription was never reported")
	}
}

func TestValidateRejectsAnActiveBrokerWithoutHost(t *testing.T) {
	cfg := config.Config{
		Brokers: []config.Broker{{ID: "b", Name: "Home", URL: "mqtt://"}, {ID: "idle", URL: "mqtt://"}},
		Topics:  []config.Topic{{ID: "t", Broker: "b", Filter: "x"}},
	}
	if err := mqtt.Validate(cfg); err == nil || !strings.HasPrefix(err.Error(), "Broker 1 (Home): ") {
		t.Errorf("Validate = %v, want a Broker 1 (Home) error", err)
	}
	cfg.Brokers[0].URL = "mqtt://localhost"
	if err := mqtt.Validate(cfg); err != nil {
		t.Errorf("an inactive broker should not be checked: %v", err)
	}
}
