package server

import (
	"fmt"
	"testing"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"
)

// startTestBroker runs an embedded broker on an ephemeral port.
func startTestBroker(t *testing.T) (*Broker, string) {
	t.Helper()
	cfg := Config{
		TCP:            Listener{Address: "127.0.0.1:0"},
		Authentication: Auth{Users: []User{{Username: "beetty", Password: "secret"}}},
		LogLevel:       "error",
	}
	broker, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := broker.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() { _ = broker.Close() })

	addresses := broker.Addresses()
	if len(addresses) == 0 {
		t.Fatal("no listener addresses")
	}
	// tcp://127.0.0.1:PORT -> 127.0.0.1:PORT
	return broker, addresses[0][len("tcp://"):]
}

func connect(t *testing.T, addr, clientID, username, password string) (paho.Client, error) {
	t.Helper()
	opts := paho.NewClientOptions().
		AddBroker("tcp://" + addr).
		SetClientID(clientID).
		SetCleanSession(true).
		SetConnectTimeout(5 * time.Second).
		SetConnectRetry(false).
		SetAutoReconnect(false) // tests observe disconnects directly
	if username != "" {
		opts.SetUsername(username)
		opts.SetPassword(password)
	}
	client := paho.NewClient(opts)
	token := client.Connect()
	if !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		err := token.Error()
		if err == nil {
			err = fmt.Errorf("connect timed out")
		}
		return client, err
	}
	return client, nil
}

func TestBrokerRequiresAuthentication(t *testing.T) {
	_, addr := startTestBroker(t)

	if client, err := connect(t, addr, "good", "beetty", "secret"); err != nil {
		t.Fatalf("valid credentials rejected: %v", err)
	} else {
		client.Disconnect(100)
	}

	if client, err := connect(t, addr, "bad-pass", "beetty", "wrong"); err == nil {
		client.Disconnect(100)
		t.Fatal("wrong password was accepted")
	}

	if client, err := connect(t, addr, "anon", "", ""); err == nil {
		client.Disconnect(100)
		t.Fatal("anonymous connection was accepted")
	}
}

func TestBrokerDeliversMessages(t *testing.T) {
	_, addr := startTestBroker(t)

	subscriber, err := connect(t, addr, "subscriber", "beetty", "secret")
	if err != nil {
		t.Fatal(err)
	}
	defer subscriber.Disconnect(100)

	received := make(chan string, 4)
	if token := subscriber.Subscribe("beetty/share", 1, func(_ paho.Client, msg paho.Message) {
		received <- string(msg.Payload())
	}); !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		t.Fatalf("subscribe: %v", token.Error())
	}

	publisher, err := connect(t, addr, "publisher", "beetty", "secret")
	if err != nil {
		t.Fatal(err)
	}
	defer publisher.Disconnect(100)

	if token := publisher.Publish("beetty/share", 1, false, "hello over the embedded broker"); !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		t.Fatalf("publish: %v", token.Error())
	}

	select {
	case payload := <-received:
		if payload != "hello over the embedded broker" {
			t.Errorf("payload = %q", payload)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("message was not delivered")
	}
}
