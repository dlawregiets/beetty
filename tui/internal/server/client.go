package server

import (
	"fmt"

	"github.com/dlawregiets/beetty/tui/internal/config"
)

// EmbeddedBrokerID is the broker a derived client config (no config.json)
// connects to.
const EmbeddedBrokerID = "embedded"

// ClientConfig builds the config the TUI uses when it starts alongside the
// embedded broker.
//
// When the user has a client config, it is used as-is: the broker URL and
// credentials in config.json are never overridden, even though an embedded
// broker happens to be running. Without a client config, a minimal one is
// derived from the server so `beetty --server` works out of the box.
func ClientConfig(cfg Config, dial string, base *config.Config) (config.Config, error) {
	if base != nil {
		client := *base
		if len(client.Topics) == 0 {
			return config.Config{}, fmt.Errorf("client config has no topics")
		}
		if client.ClientID == "" {
			client.ClientID = config.GenerateClientID()
		}
		return client, nil
	}

	if dial == "" {
		return config.Config{}, fmt.Errorf("embedded broker has no tcp listener; pass --no-tui to run it websocket-only")
	}
	if len(cfg.Authentication.Users) == 0 {
		return config.Config{}, fmt.Errorf("authentication.users is empty")
	}

	user := cfg.Authentication.Users[0]
	client := config.Config{
		Version:  config.CurrentVersion,
		ClientID: config.GenerateClientID(),
		Brokers: []config.Broker{{
			ID:            EmbeddedBrokerID,
			Name:          "Embedded",
			URL:           "mqtt://" + dial,
			Username:      user.Username,
			Password:      user.Password,
			KeepAliveSecs: 60,
			CleanSession:  false,
		}},
		Retention: config.Retention{MaxMessages: 1000, MaxAgeDays: 14},
		Topics: []config.Topic{{
			ID:     "beetty",
			Name:   "Beetty",
			Broker: EmbeddedBrokerID,
			Filter: "beetty/#",
			QoS:    1,
			Notify: true,
		}},
	}
	return client, nil
}
