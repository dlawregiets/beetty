// Package feed turns MQTT payloads into displayable messages, mirroring the
// Flutter client's envelope, template and dedupe behaviour.
package feed

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/dlawregiets/beetty/tui/internal/config"
)

// Envelope is the JSON wrapper Beetty clients publish around composed text.
type Envelope struct {
	ClientID string `json:"clientId"`
	Message  string `json:"message"`
}

// EncodeEnvelope wraps composed text the way the other Beetty clients do. HTML
// characters are left unescaped to match Dart's jsonEncode.
func EncodeEnvelope(clientID, message string) string {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(Envelope{ClientID: clientID, Message: message})
	return strings.TrimSuffix(out.String(), "\n")
}

// ParseEnvelope returns the envelope when the payload is one.
func ParseEnvelope(payload string) (Envelope, bool) {
	var raw struct {
		ClientID *string `json:"clientId"`
		Message  *string `json:"message"`
	}
	if err := json.Unmarshal([]byte(payload), &raw); err != nil {
		return Envelope{}, false
	}
	if raw.ClientID == nil || raw.Message == nil {
		return Envelope{}, false
	}
	if strings.TrimSpace(*raw.ClientID) == "" {
		return Envelope{}, false
	}
	return Envelope{ClientID: *raw.ClientID, Message: *raw.Message}, true
}

// IsOwn reports whether the envelope came from this client. Blank ids never
// match, so an unknown sender still rings the bell.
func IsOwn(sender, own string) bool {
	sender = strings.TrimSpace(sender)
	own = strings.TrimSpace(own)
	return sender != "" && own != "" && sender == own
}

// Message is a message ready for display.
type Message struct {
	ID          string
	Topic       string
	TopicLabel  string
	Title       string
	Body        string
	RawPayload  string
	ReceivedAt  time.Time
	Retained    bool
	Own         bool
	Dismissed   bool
	Read        bool
	ShowPayload bool
}

// Value extracts a dotted JSON path, supporting array indexes (a.b[0].c).
func Value(root any, path string) any {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return root
	}
	current := root
	for _, token := range tokenizePath(trimmed) {
		switch t := token.(type) {
		case string:
			obj, ok := current.(map[string]any)
			if !ok {
				return nil
			}
			current = obj[t]
		case int:
			list, ok := current.([]any)
			if !ok || t < 0 || t >= len(list) {
				return nil
			}
			current = list[t]
		}
		if current == nil {
			return nil
		}
	}
	return current
}

func tokenizePath(path string) []any {
	var tokens []any
	for i := 0; i < len(path); {
		switch path[i] {
		case '.':
			i++
		case '[':
			end := strings.IndexByte(path[i:], ']')
			if end < 0 {
				return nil
			}
			n, err := strconv.Atoi(strings.TrimSpace(path[i+1 : i+end]))
			if err != nil || n < 0 {
				return nil
			}
			tokens = append(tokens, n)
			i += end + 1
		default:
			start := i
			for i < len(path) && path[i] != '.' && path[i] != '[' {
				i++
			}
			if start == i {
				return nil
			}
			tokens = append(tokens, path[start:i])
		}
	}
	return tokens
}

// ValueString renders a JSON value as the Flutter client does: strings as-is,
// numbers and booleans as text, everything else as nil.
func ValueString(root any, path string) (string, bool) {
	switch v := Value(root, path).(type) {
	case string:
		return v, true
	case float64:
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10), true
		}
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case bool:
		return strconv.FormatBool(v), true
	default:
		return "", false
	}
}

// DedupeKey mirrors the Flutter client's rule: an explicit id when the topic
// configures one, otherwise a hash bucketed by the dedupe window.
func DedupeKey(topic config.Topic, mqttTopic, payload string, content any, now time.Time) string {
	if strings.TrimSpace(topic.DedupeIDPath) != "" {
		if id, ok := ValueString(content, topic.DedupeIDPath); ok && strings.TrimSpace(id) != "" {
			return "id:" + mqttTopic + ":" + id
		}
	}
	window := time.Duration(topic.DedupeWindowSecs) * time.Second
	if window <= 0 {
		window = 5 * time.Second
	}
	sum := sha256.Sum256([]byte(payload))
	bucket := now.UnixNano() / int64(window)
	return fmt.Sprintf("hash:%s:%s:%d", mqttTopic, hex.EncodeToString(sum[:]), bucket)
}

// Build creates a display message from a payload, unwrapping a Beetty envelope
// and applying the topic's templates. Its ID (the in-memory dedupe key) is the
// client's DedupeKey prefixed with the topic's broker, so the same message on
// two brokers is kept twice.
func Build(
	topic config.Topic,
	mqttTopic, payload string,
	retained bool,
	ownClientID string,
	now time.Time,
) Message {
	contentText := payload
	var content any
	if env, ok := ParseEnvelope(payload); ok {
		contentText = env.Message
		_ = json.Unmarshal([]byte(env.Message), &content)
	} else {
		_ = json.Unmarshal([]byte(payload), &content)
	}

	title := ""
	body := ""
	if tmpl := deref(topic.TemplateTitle); tmpl != "" && content != nil {
		if rendered, err := RenderTemplate(tmpl, content); err == nil {
			title = strings.TrimSpace(rendered)
		}
	}
	if tmpl := deref(topic.TemplateBody); tmpl != "" && content != nil {
		if rendered, err := RenderTemplate(tmpl, content); err == nil {
			body = strings.TrimSpace(rendered)
		}
	}
	if title == "" {
		if value, ok := ValueString(content, "title"); ok && strings.TrimSpace(value) != "" {
			title = strings.TrimSpace(value)
		}
	}
	if body == "" {
		if value, ok := ValueString(content, "body"); ok && strings.TrimSpace(value) != "" {
			body = strings.TrimSpace(value)
		}
	}
	if title == "" {
		title = topic.DisplayName()
	}
	if body == "" {
		body = pretty(contentText, content)
	}

	env, isEnvelope := ParseEnvelope(payload)
	owns := isEnvelope && IsOwn(env.ClientID, ownClientID)

	return Message{
		ID:          "b:" + topic.Broker + ":" + DedupeKey(topic, mqttTopic, payload, content, now),
		Topic:       mqttTopic,
		TopicLabel:  topic.DisplayName(),
		Title:       title,
		Body:        body,
		RawPayload:  payload,
		ReceivedAt:  now,
		Retained:    retained,
		Own:         owns,
		ShowPayload: topic.ShowRawPayload,
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func pretty(raw string, parsed any) string {
	if parsed == nil {
		return raw
	}
	out, err := json.MarshalIndent(parsed, "", "  ")
	if err != nil {
		return raw
	}
	return string(out)
}

// ShouldNotify reports whether an incoming message should ring the bell: the
// topic opted in, the message was not retained, and it did not come from this
// client.
func ShouldNotify(topic config.Topic, retained, own bool) bool {
	return topic.Notify && !retained && !own
}

// DayLabel is the list heading for a message, in the client's wording.
func DayLabel(now, at time.Time) string {
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	startOfDay := time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, now.Location())
	switch days := int(startOfToday.Sub(startOfDay).Hours() / 24); days {
	case 0:
		return "TODAY"
	case 1:
		return "YESTERDAY"
	default:
		label := at.Format("Jan 2")
		if at.Year() != now.Year() {
			label = at.Format("Jan 2, 2006")
		}
		return strings.ToUpper(label)
	}
}
