package server

import (
	"net"
	"strings"
	"testing"
)

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	return addr
}

func testUsers() Auth { return Auth{Users: []User{{Username: "u", Password: "p"}}} }

func TestValidateRejectsDuplicateUsernames(t *testing.T) {
	cfg := Config{
		TCP: Listener{Address: ":1883"},
		Authentication: Auth{Users: []User{
			{Username: "sensor", Password: "a", ACL: []ACLRule{{Filter: "x/#", Access: AccessRead}}},
			{Username: "sensor", Password: "b"},
		}},
	}
	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "duplicate username") {
		t.Fatalf("Validate = %v, want a duplicate username error", err)
	}
}

func TestNewFailsWhenWebSocketAddressIsBusy(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = busy.Close() }()
	broker, err := New(Config{
		WebSocket:      Listener{Address: busy.Addr().String()},
		Authentication: testUsers(),
		LogLevel:       "error",
	})
	if err == nil {
		_ = broker.Close()
		t.Fatal("New succeeded with a WebSocket address already in use")
	}
}

func TestNewReleasesTCPPortWhenALaterStepFails(t *testing.T) {
	tcp := freePort(t)
	_, err := New(Config{
		TCP:            Listener{Address: tcp},
		WebSocket:      Listener{Address: freePort(t), TLS: &TLSConfig{CertFile: "/nonexistent.crt", KeyFile: "/nonexistent.key"}},
		Authentication: testUsers(),
		LogLevel:       "error",
	})
	if err == nil {
		t.Fatal("New should fail on a missing WebSocket certificate")
	}
	l, err := net.Listen("tcp", tcp)
	if err != nil {
		t.Fatalf("TCP port still bound after the failure: %v", err)
	}
	_ = l.Close()
}
