package mqtt

import (
	"fmt"
	"sync/atomic"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"

	"github.com/dlawregiets/beetty/tui/internal/config"
)

// State is the connection state shown in the header.
type State string

const (
	StateConnecting   State = "Connecting…"
	StateConnected    State = "Connected"
	StateDisconnected State = "Disconnected"
	StateReconnecting State = "Reconnecting"
	StateFailed       State = "Error"
)

// Event is one received publish. Broker is the id of the broker it arrived on.
type Event struct {
	Broker   string
	Topic    string
	Payload  string
	Retained bool
	At       time.Time
}

// Client wraps a paho client with the settings the graphical clients use.
type Client struct {
	broker  string
	client  paho.Client
	topics  []config.Topic
	onEvent func(Event)
	onState func(State, error)
	closing atomic.Bool
}

// New connects using a persistent session (cleanSession is honoured from the
// config, defaulting to false) and subscribes to the given filters. Events
// carry the broker's id.
func New(
	broker config.Broker,
	clientID string,
	topics []config.Topic,
	onEvent func(Event),
	onState func(State, error),
) (*Client, error) {
	endpoint, err := ParseBroker(broker.URL)
	if err != nil {
		return nil, err
	}

	c := &Client{broker: broker.ID, topics: topics, onEvent: onEvent, onState: onState}
	opts := paho.NewClientOptions().
		AddBroker(endpoint.URL).
		SetClientID(clientID).
		SetCleanSession(broker.CleanSession).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(2 * time.Second).
		SetKeepAlive(time.Duration(defaultKeepAlive(broker.KeepAliveSecs)) * time.Second).
		SetConnectTimeout(10 * time.Second).
		SetConnectRetry(false).
		SetOrderMatters(false).
		SetOnConnectHandler(c.handleConnect).
		SetConnectionLostHandler(func(_ paho.Client, err error) {
			c.setState(StateDisconnected, err)
		})

	if broker.Username != "" {
		opts.SetUsername(broker.Username)
	}
	if broker.Password != "" {
		opts.SetPassword(broker.Password)
	}

	c.client = paho.NewClient(opts)
	c.setState(StateConnecting, nil)
	go c.connectLoop()

	return c, nil
}

// connectLoop retries with backoff, reporting the broker's rejection instead of
// looping silently. paho's own ConnectRetry hides the error, which showed up as
// a permanent "Connecting…" on a rejected client id.
func (c *Client) connectLoop() {
	delay := time.Second
	for attempt := 1; ; attempt++ {
		if c.closed() {
			return
		}
		token := c.client.Connect()
		if token.WaitTimeout(12 * time.Second) {
			if token.Error() == nil {
				return // handleConnect reports Connected
			}
			c.setState(StateFailed, token.Error())
		} else {
			c.setState(StateFailed, fmt.Errorf("connection timed out"))
			c.client.Disconnect(0)
		}
		if c.closed() {
			return
		}
		c.setState(StateReconnecting, nil)
		time.Sleep(delay)
		if delay < 30*time.Second {
			delay *= 2
		}
	}
}

func (c *Client) closed() bool { return c.closing.Load() }

func defaultKeepAlive(seconds int) int {
	if seconds < 5 {
		return 60
	}
	return seconds
}

func (c *Client) handleConnect(client paho.Client) {
	c.setState(StateConnected, nil)
	for _, topic := range c.topics {
		qos := byte(topic.QoS)
		if qos > 2 {
			qos = 1
		}
		filter := topic.Filter
		token := client.Subscribe(filter, qos, c.handlePublish)
		go c.checkSubscription(filter, token)
	}
}

// checkSubscription reports a subscription the broker refused (for example by
// an ACL). The connection stays up, so the state stays Connected with an error
// naming the filter.
func (c *Client) checkSubscription(filter string, token paho.Token) {
	if !token.WaitTimeout(publishTimeout) {
		c.setState(StateConnected, fmt.Errorf("subscription to %s timed out", filter))
		return
	}
	if err := token.Error(); err != nil {
		c.setState(StateConnected, fmt.Errorf("subscription to %s failed: %w", filter, err))
		return
	}
	sub, ok := token.(*paho.SubscribeToken)
	if !ok {
		return
	}
	for _, code := range sub.Result() {
		if code >= 0x80 {
			c.setState(StateConnected, fmt.Errorf("subscription to %s refused by the broker", filter))
			return
		}
	}
}

func (c *Client) handlePublish(_ paho.Client, message paho.Message) {
	if c.onEvent == nil {
		return
	}
	c.onEvent(Event{
		Broker:   c.broker,
		Topic:    message.Topic(),
		Payload:  string(message.Payload()),
		Retained: message.Retained(),
		At:       time.Now(),
	})
}

// publishTimeout bounds how long Publish waits for the broker.
const publishTimeout = 10 * time.Second

// Publish sends a payload and waits for the broker to accept it (for QoS 0,
// for it to be written). It blocks, so call it off the UI goroutine.
func (c *Client) Publish(topic, payload string, qos int) error {
	if qos < 0 || qos > 2 {
		qos = 1
	}
	token := c.client.Publish(topic, byte(qos), false, payload)
	if !token.WaitTimeout(publishTimeout) {
		return fmt.Errorf("timed out after %s", publishTimeout)
	}
	return token.Error()
}

// setState reports a state change. A closed client reports nothing: its
// replacement shares the broker id, and a late report would overwrite it.
func (c *Client) setState(state State, err error) {
	if c.closed() {
		return
	}
	if c.onState != nil {
		c.onState(state, err)
	}
}

// Close disconnects, letting the broker keep the session.
func (c *Client) Close() {
	c.closing.Store(true)
	if c.client == nil {
		return
	}
	c.client.Disconnect(250)
}

// String is for logging the endpoint without credentials.
func (c *Client) String() string {
	if c.client == nil {
		return "mqtt: unconnected"
	}
	return fmt.Sprintf("mqtt: %d subscriptions", len(c.topics))
}
