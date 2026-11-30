package server

import (
	"strings"
	"testing"

	"github.com/dlawregiets/beetty/tui/internal/config"
)

func twoUserServer() Config {
	return Config{
		TCP: Listener{Address: ":1883"},
		Authentication: Auth{Users: []User{
			{Username: "beetty", Password: "first"},
			{Username: "reader", Password: "second"},
		}},
	}
}

func TestClientConfigDefaultsWithoutClientConfig(t *testing.T) {
	got, err := ClientConfig(twoUserServer(), "127.0.0.1:1883", nil)
	if err != nil {
		t.Fatalf("ClientConfig: %v", err)
	}
	if len(got.Brokers) != 1 || got.Brokers[0].ID != "embedded" || got.Brokers[0].Name != "Embedded" {
		t.Fatalf("brokers = %+v", got.Brokers)
	}
	if got.Brokers[0].URL != "mqtt://127.0.0.1:1883" {
		t.Errorf("url = %q", got.Brokers[0].URL)
	}
	if got.Brokers[0].Username != "beetty" || got.Brokers[0].Password != "first" {
		t.Errorf("credentials = %q/%q", got.Brokers[0].Username, got.Brokers[0].Password)
	}
	if len(got.Topics) != 1 || got.Topics[0].Filter != "beetty/#" || !got.Topics[0].Notify || got.Topics[0].Broker != "embedded" {
		t.Errorf("topics = %+v", got.Topics)
	}
	if err := got.Validate(); err != nil || got.Version != config.CurrentVersion {
		t.Errorf("derived config: version %d, %v", got.Version, err)
	}
	if !strings.HasPrefix(got.ClientID, "beetty-") {
		t.Errorf("client id = %q", got.ClientID)
	}
}

func TestClientConfigLeavesExistingConfigAlone(t *testing.T) {
	base := &config.Config{
		ClientID: "beetty-existing",
		Brokers:  []config.Broker{{ID: "default", URL: "mqtt://elsewhere:1883", Username: "reader", Password: "stale"}},
		Topics: []config.Topic{
			{ID: "ops", Name: "Ops", Filter: "opencode/#", QoS: 1, Notify: true},
			{ID: "share", Name: "Share", Filter: "beetty/share", QoS: 2},
		},
		Notifications: config.Notifications{Sound: "chime"},
	}

	got, err := ClientConfig(twoUserServer(), "127.0.0.1:1883", base)
	if err != nil {
		t.Fatalf("ClientConfig: %v", err)
	}
	if got.ClientID != "beetty-existing" {
		t.Errorf("client id changed: %q", got.ClientID)
	}
	if len(got.Topics) != 2 || got.Topics[1].Filter != "beetty/share" || got.Topics[1].QoS != 2 {
		t.Errorf("topics not preserved: %+v", got.Topics)
	}
	if got.Notifications.Sound != "chime" {
		t.Errorf("notifications not preserved: %+v", got.Notifications)
	}
	// config.json is authoritative, even with an embedded broker running.
	if len(got.Brokers) != 1 || got.Brokers[0].URL != "mqtt://elsewhere:1883" {
		t.Errorf("broker url was overridden: %+v", got.Brokers)
	}
	if got.Brokers[0].Username != "reader" || got.Brokers[0].Password != "stale" {
		t.Errorf("credentials were overridden: %q/%q", got.Brokers[0].Username, got.Brokers[0].Password)
	}
}

func TestClientConfigNeedsTCPOnlyWithoutClientConfig(t *testing.T) {
	if _, err := ClientConfig(twoUserServer(), "", nil); err == nil {
		t.Error("expected an error without a tcp listener and no client config")
	}
	base := &config.Config{
		Brokers: []config.Broker{{ID: "default", URL: "mqtt://elsewhere:1883"}},
		Topics:  []config.Topic{{ID: "a", Broker: "default", Filter: "x/#"}},
	}
	if _, err := ClientConfig(twoUserServer(), "", base); err != nil {
		t.Errorf("an existing client config should work without a tcp listener: %v", err)
	}
}

func TestClientConfigRejectsEmptyTopics(t *testing.T) {
	empty := &config.Config{Topics: nil}
	if _, err := ClientConfig(twoUserServer(), "127.0.0.1:1883", empty); err == nil {
		t.Error("expected an error with no topics")
	}
}

func TestTCPAddressNormalisesWildcardHosts(t *testing.T) {
	cases := map[string]string{
		":1883":         "127.0.0.1:1883",
		"0.0.0.0:1883":  "127.0.0.1:1883",
		"[::]:1883":     "127.0.0.1:1883",
		"10.0.0.5:1883": "10.0.0.5:1883",
	}
	for addr, want := range cases {
		got := normaliseTCPAddress(addr)
		if got != want {
			t.Errorf("normalise(%q) = %q, want %q", addr, got, want)
		}
	}
}
