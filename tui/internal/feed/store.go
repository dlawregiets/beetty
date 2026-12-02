package feed

import (
	"strings"
	"time"
)

// Store keeps messages in memory, newest first, with soft dismissal.
type Store struct {
	messages []Message
	limit    int
	seen     map[string]time.Time
}

// NewStore returns a store that keeps at most limit messages.
func NewStore(limit int) *Store {
	if limit <= 0 {
		limit = 1000
	}
	return &Store{limit: limit, seen: map[string]time.Time{}}
}

// Add inserts a message unless its dedupe key was seen recently. It returns
// the stored message and whether it was new.
func (s *Store) Add(message Message, dedupeWindow time.Duration) (Message, bool) {
	if _, ok := s.seen[message.ID]; ok {
		return message, false
	}
	if dedupeWindow <= 0 {
		dedupeWindow = 5 * time.Second
	}
	s.seen[message.ID] = message.ReceivedAt.Add(dedupeWindow)

	// Newest first: insert at the position its timestamp earns.
	at := message.ReceivedAt
	index := len(s.messages)
	for index > 0 && s.messages[index-1].ReceivedAt.Before(at) {
		index--
	}
	s.messages = append(s.messages, Message{})
	copy(s.messages[index+1:], s.messages[index:])
	s.messages[index] = message
	if len(s.messages) > s.limit {
		s.messages = s.messages[:s.limit]
	}
	return message, true
}

// ForgetExpiredDedupe drops dedupe keys whose window has passed.
func (s *Store) ForgetExpiredDedupe(now time.Time) {
	for key, until := range s.seen {
		if now.After(until) {
			delete(s.seen, key)
		}
	}
}

// Visible returns non-dismissed messages, newest first.
func (s *Store) Visible() []Message {
	out := make([]Message, 0, len(s.messages))
	for _, m := range s.messages {
		if !m.Dismissed {
			out = append(out, m)
		}
	}
	return out
}

// Filter returns visible messages matching a topic label/filter and a text
// query (case-insensitive over title, body, topic and label).
func (s *Store) Filter(query, topic string) []Message {
	query = strings.ToLower(strings.TrimSpace(query))
	out := make([]Message, 0, len(s.messages))
	for _, m := range s.Visible() {
		if topic != "" && m.TopicLabel != topic {
			continue
		}
		if query != "" {
			haystack := strings.ToLower(m.Title + " " + m.Body + " " + m.Topic + " " + m.TopicLabel)
			if !strings.Contains(haystack, query) {
				continue
			}
		}
		out = append(out, m)
	}
	return out
}

// Find returns the message with the given id.
func (s *Store) Find(id string) (Message, bool) {
	for _, m := range s.messages {
		if m.ID == id {
			return m, true
		}
	}
	return Message{}, false
}

// MarkRead flags a message as read and reports whether it changed.
func (s *Store) MarkRead(id string) bool {
	for i := range s.messages {
		if s.messages[i].ID != id || s.messages[i].Read {
			continue
		}
		s.messages[i].Read = true
		return true
	}
	return false
}

// UnreadIn reports whether a topic label still has unread visible messages.
func (s *Store) UnreadIn(topic string) bool {
	for _, message := range s.messages {
		if !message.Dismissed && !message.Read && message.TopicLabel == topic {
			return true
		}
	}
	return false
}

// Dismiss hides a message and reports whether it changed.
func (s *Store) Dismiss(id string) bool {
	for i := range s.messages {
		if s.messages[i].ID == id && !s.messages[i].Dismissed {
			s.messages[i].Dismissed = true
			return true
		}
	}
	return false
}

// Restore un-dismisses a message.
func (s *Store) Restore(id string) bool {
	for i := range s.messages {
		if s.messages[i].ID == id && s.messages[i].Dismissed {
			s.messages[i].Dismissed = false
			return true
		}
	}
	return false
}

// DismissAll hides every visible message of a topic label (empty: all topics)
// and returns the ids it hid.
func (s *Store) DismissAll(topic string) []string {
	var ids []string
	for i := range s.messages {
		if s.messages[i].Dismissed || (topic != "" && s.messages[i].TopicLabel != topic) {
			continue
		}
		s.messages[i].Dismissed = true
		ids = append(ids, s.messages[i].ID)
	}
	return ids
}

// RestoreAll un-dismisses the given ids.
func (s *Store) RestoreAll(ids []string) {
	for _, id := range ids {
		s.Restore(id)
	}
}

// Len reports how many messages are stored, dismissed included.
func (s *Store) Len() int { return len(s.messages) }
