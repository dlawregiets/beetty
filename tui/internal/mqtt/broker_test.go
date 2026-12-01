package mqtt

import "testing"

func TestParseBroker(t *testing.T) {
	cases := []struct {
		raw     string
		wantURL string
		wantTLS bool
	}{
		{"mqtt://example.com", "tcp://example.com:1883", false},
		{"mqtt://example.com:1884", "tcp://example.com:1884", false},
		{"mqtts://example.com", "ssl://example.com:8883", true},
		{"mqtts://example.com:9001", "ssl://example.com:9001", true},
		{"tcp://10.0.0.5", "tcp://10.0.0.5:1883", false},
		{"ws://example.com", "ws://example.com:80", false},
		{"ws://example.com:9001/mqtt", "ws://example.com:9001/mqtt", false},
		{"wss://example.com/mqtt", "wss://example.com:443/mqtt", true},
		{"wss://example.com:8081/mqtt?x=1", "wss://example.com:8081/mqtt?x=1", true},
	}
	for _, c := range cases {
		got, err := ParseBroker(c.raw)
		if err != nil {
			t.Errorf("ParseBroker(%q): %v", c.raw, err)
			continue
		}
		if got.URL != c.wantURL || got.TLS != c.wantTLS {
			t.Errorf("ParseBroker(%q) = %+v, want %s tls=%v", c.raw, got, c.wantURL, c.wantTLS)
		}
	}
}

func TestParseBrokerRejects(t *testing.T) {
	for _, raw := range []string{
		"",
		"http://example.com",
		"ws://",
		"ws://example.com:notaport",
		"mqtt://",
		"mqtt://example.com:notaport",
	} {
		if _, err := ParseBroker(raw); err == nil {
			t.Errorf("ParseBroker(%q) should fail", raw)
		}
	}
}

func TestDefaultKeepAlive(t *testing.T) {
	if got := defaultKeepAlive(0); got != 60 {
		t.Errorf("default keepalive = %d", got)
	}
	if got := defaultKeepAlive(30); got != 30 {
		t.Errorf("explicit keepalive = %d", got)
	}
}
