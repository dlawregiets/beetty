package server

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"
)

func TestAllowedWithoutRulesIsFullAccess(t *testing.T) {
	for _, rules := range [][]ACLRule{nil, {}} {
		if !Allowed(rules, "anything/at/all", true) || !Allowed(rules, "#", false) {
			t.Errorf("rules %v should allow everything", rules)
		}
	}
}

func TestAllowedFirstMatchingRuleDecides(t *testing.T) {
	rules := []ACLRule{
		{Filter: "beetty/secret/#", Access: AccessDeny},
		{Filter: "beetty/#", Access: AccessReadWrite},
		{Filter: "opencode/#", Access: AccessRead},
		{Filter: "inbox/+", Access: AccessWrite},
	}
	cases := []struct {
		topic string
		write bool
		want  bool
	}{
		// Publishing.
		{"beetty/share", true, true},
		{"beetty/secret/key", true, false},
		{"beetty/secret", true, false}, // "#" also matches the parent level
		{"opencode/done", true, false},
		{"inbox/doug", true, true},
		{"inbox/doug/extra", true, false},
		{"elsewhere", true, false}, // no rule matches: denied
		// Receiving one message.
		{"beetty/share", false, true},
		{"beetty/secret/key", false, false},
		{"opencode/done", false, true},
		{"inbox/doug", false, false},
		// Subscribing.
		{"beetty/#", false, true},         // covered by beetty/#; secret messages are filtered on delivery
		{"beetty/secret/#", false, false}, // covered by the deny rule first
		{"beetty/secret/+", false, false},
		{"beetty/+/x", false, true},
		{"opencode/+", false, true},
		{"#", false, true}, // overlaps rules that grant read
		{"inbox/#", false, false},
		{"other/#", false, false},
		{"$share/group/opencode/#", false, true},
		{"$share/group/inbox/#", false, false},
	}
	for _, tc := range cases {
		if got := Allowed(rules, tc.topic, tc.write); got != tc.want {
			t.Errorf("Allowed(%q, write=%v) = %v, want %v", tc.topic, tc.write, got, tc.want)
		}
	}
}

func TestAllowedWildcardsSkipDollarTopics(t *testing.T) {
	rules := []ACLRule{{Filter: "#", Access: AccessReadWrite}}
	if Allowed(rules, "$SYS/broker/uptime", false) {
		t.Error(`"#" must not grant $SYS topics`)
	}
	if Allowed(rules, "$SYS/#", false) {
		t.Error(`"#" must not grant a $SYS subscription`)
	}
	sys := []ACLRule{{Filter: "$SYS/#", Access: AccessRead}}
	if !Allowed(sys, "$SYS/broker/uptime", false) {
		t.Error("an explicit $SYS rule should grant it")
	}
	plus := []ACLRule{{Filter: "+/broker/uptime", Access: AccessRead}}
	if Allowed(plus, "$SYS/broker/uptime", false) {
		t.Error(`"+" at the first level must not match $SYS`)
	}
}

func TestValidateACL(t *testing.T) {
	cases := []struct {
		rule ACLRule
		want string
	}{
		{ACLRule{Filter: "", Access: AccessRead}, "user 1 (beetty): acl rule 1: filter is required"},
		{ACLRule{Filter: "a/#/b", Access: AccessRead}, `user 1 (beetty): acl rule 1: invalid filter "a/#/b"`},
		{ACLRule{Filter: "a/b+", Access: AccessRead}, `user 1 (beetty): acl rule 1: invalid filter "a/b+"`},
		{ACLRule{Filter: "a/#", Access: "all"}, `user 1 (beetty): acl rule 1: access must be read, write, readwrite or deny`},
	}
	for _, tc := range cases {
		cfg := validConfig()
		cfg.Authentication.Users[0].ACL = []ACLRule{tc.rule}
		err := cfg.Validate()
		if err == nil || err.Error() != tc.want {
			t.Errorf("rule %+v: err = %v, want %q", tc.rule, err, tc.want)
		}
	}
	ok := validConfig()
	ok.Authentication.Users[0].ACL = []ACLRule{{Filter: "beetty/#", Access: AccessReadWrite}, {Filter: "+/status", Access: AccessDeny}}
	if err := ok.Validate(); err != nil {
		t.Errorf("valid rules rejected: %v", err)
	}
}

func TestLoadReadsACLAndExampleIsValid(t *testing.T) {
	cfg, err := Load("../../server.example.json")
	if err != nil {
		t.Fatalf("example config: %v", err)
	}
	restricted := 0
	for _, user := range cfg.Authentication.Users {
		if len(user.ACL) > 0 {
			restricted++
		}
	}
	if restricted == 0 || len(cfg.Authentication.Users) < 2 {
		t.Errorf("example should show a full-access and a restricted user: %+v", cfg.Authentication.Users)
	}
}

func TestSaveOmitsEmptyACL(t *testing.T) {
	path := t.TempDir() + "/server.json"
	cfg := validConfig()
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), `"acl"`) {
		t.Errorf("a user without rules should not get an acl key:\n%s", raw)
	}
	cfg.Authentication.Users[0].ACL = []ACLRule{{Filter: "beetty/#", Access: AccessRead}}
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Authentication struct {
			Users []struct {
				ACL []map[string]string `json:"acl"`
			} `json:"users"`
		} `json:"authentication"`
	}
	raw, _ = os.ReadFile(path)
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	got := doc.Authentication.Users[0].ACL
	if len(got) != 1 || got[0]["filter"] != "beetty/#" || got[0]["access"] != "read" {
		t.Errorf("saved acl = %v", got)
	}
}

// startACLBroker runs a broker with a full-access user and a restricted one.
func startACLBroker(t *testing.T) string {
	t.Helper()
	cfg := Config{
		TCP: Listener{Address: "127.0.0.1:0"},
		Authentication: Auth{Users: []User{
			{Username: "admin", Password: "secret"},
			{Username: "phone", Password: "secret", ACL: []ACLRule{
				{Filter: "beetty/secret/#", Access: AccessDeny},
				{Filter: "beetty/#", Access: AccessReadWrite},
				{Filter: "opencode/#", Access: AccessRead},
			}},
		}},
		LogLevel: "error",
	}
	broker, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := broker.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() { _ = broker.Close() })
	return broker.Addresses()[0][len("tcp://"):]
}

func subscribe(t *testing.T, client paho.Client, filter string) (<-chan string, byte) {
	t.Helper()
	received := make(chan string, 8)
	token := client.Subscribe(filter, 1, func(_ paho.Client, msg paho.Message) {
		received <- msg.Topic() + "=" + string(msg.Payload())
	})
	if !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		t.Fatalf("subscribe %s: %v", filter, token.Error())
	}
	return received, token.(*paho.SubscribeToken).Result()[filter]
}

func publish(t *testing.T, client paho.Client, topic, payload string) {
	t.Helper()
	publishQoS(t, client, topic, payload, 1)
}

func publishQoS(t *testing.T, client paho.Client, topic, payload string, qos byte) {
	t.Helper()
	token := client.Publish(topic, qos, false, payload)
	if !token.WaitTimeout(5 * time.Second) {
		t.Fatalf("publish %s timed out", topic)
	}
}

func expectOnly(t *testing.T, ch <-chan string, want ...string) {
	t.Helper()
	var got []string
	deadline := time.After(700 * time.Millisecond)
	for {
		select {
		case message := <-ch:
			got = append(got, message)
		case <-deadline:
			if strings.Join(got, ",") != strings.Join(want, ",") {
				t.Errorf("received %v, want %v", got, want)
			}
			return
		}
	}
}

func TestBrokerEnforcesACL(t *testing.T) {
	addr := startACLBroker(t)

	admin, err := connect(t, addr, "admin", "admin", "secret")
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Disconnect(100)
	phone, err := connect(t, addr, "phone", "phone", "secret")
	if err != nil {
		t.Fatal(err)
	}
	defer phone.Disconnect(100)

	// A subscription no rule grants is refused (SUBACK 0x80 on MQTT 3.1.1).
	if _, code := subscribe(t, phone, "other/#"); code != 0x80 {
		t.Errorf("subscribe other/# granted with code %#x", code)
	}

	// Allowed subscription; denied topics are filtered on delivery.
	phoneGot, code := subscribe(t, phone, "beetty/#")
	if code > 2 {
		t.Fatalf("subscribe beetty/# refused with %#x", code)
	}
	opencodeGot, _ := subscribe(t, phone, "opencode/#")
	adminGot, _ := subscribe(t, admin, "#")

	publish(t, admin, "beetty/share", "a")
	publish(t, admin, "beetty/secret/key", "b")
	publish(t, admin, "opencode/done", "c")
	expectOnly(t, phoneGot, "beetty/share=a")
	expectOnly(t, opencodeGot, "opencode/done=c")

	// The restricted user may publish where it has write access only. Refused
	// QoS 0 publishes are dropped and the connection stays up.
	publish(t, phone, "beetty/reply", "d")
	publishQoS(t, phone, "opencode/fake", "e", 0)
	publishQoS(t, phone, "beetty/secret/key", "f", 0)
	expectOnly(t, adminGot, "beetty/share=a", "beetty/secret/key=b", "opencode/done=c", "beetty/reply=d")
	if !phone.IsConnectionOpen() {
		t.Error("a refused QoS 0 publish should not disconnect the client")
	}

	// MQTT 3.1.1 has no negative PUBACK, so a refused QoS 1 publish ends the
	// connection (mochi's behaviour; MQTT 5 clients get a not-authorized ack).
	publishQoS(t, phone, "opencode/fake", "g", 1)
	deadline := time.Now().Add(3 * time.Second)
	for phone.IsConnectionOpen() && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if phone.IsConnectionOpen() {
		t.Error("a refused QoS 1 publish should disconnect an MQTT 3.1.1 client")
	}
	expectOnly(t, adminGot)
}

func connectWithWill(t *testing.T, addr, clientID, username, willTopic string) (paho.Client, error) {
	t.Helper()
	opts := paho.NewClientOptions().
		AddBroker("tcp://"+addr).
		SetClientID(clientID).
		SetCleanSession(true).
		SetConnectTimeout(5*time.Second).
		SetConnectRetry(false).
		SetAutoReconnect(false).
		SetUsername(username).
		SetPassword("secret").
		SetWill(willTopic, "gone", 1, true)
	client := paho.NewClient(opts)
	token := client.Connect()
	if !token.WaitTimeout(5*time.Second) || token.Error() != nil {
		return client, token.Error()
	}
	return client, nil
}

// mochi publishes a Will without an ACL check, so its topic is checked when
// the client connects.
func TestBrokerChecksWillTopicAtConnect(t *testing.T) {
	addr := startACLBroker(t)

	for _, denied := range []string{"beetty/secret/key", "opencode/done", "other"} {
		if client, err := connectWithWill(t, addr, "will-"+denied, "phone", denied); err == nil {
			client.Disconnect(0)
			t.Errorf("a Will on %q, which phone may not publish to, was accepted", denied)
		}
	}
	client, err := connectWithWill(t, addr, "will-ok", "phone", "beetty/status/phone")
	if err != nil {
		t.Errorf("a Will on a writable topic was refused: %v", err)
	} else {
		client.Disconnect(100)
	}
	admin, err := connectWithWill(t, addr, "will-admin", "admin", "anything/at/all")
	if err != nil {
		t.Errorf("a full-access user's Will was refused: %v", err)
	} else {
		admin.Disconnect(100)
	}
}
