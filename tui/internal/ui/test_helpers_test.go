package ui

import (
	"errors"

	"github.com/dlawregiets/beetty/tui/internal/mqtt"
)

var errTest = errors.New("cannot write config")

// mqttEventForTest builds an event stamped with the model's clock.
func mqttEventForTest(m Model, topic, body string) mqtt.Event {
	return mqtt.Event{Broker: "default", Topic: topic, Payload: envPayload("beetty-other", body), At: m.Now()}
}
