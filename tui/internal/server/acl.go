package server

import (
	"crypto/subtle"
	"fmt"
	"strings"

	mqtt "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/packets"
)

// Access values for an ACL rule.
const (
	AccessRead      = "read"      // subscribe and receive
	AccessWrite     = "write"     // publish
	AccessReadWrite = "readwrite" // both
	AccessDeny      = "deny"      // neither
)

// AccessLevels lists the access values in the order the editor cycles them.
var AccessLevels = []string{AccessReadWrite, AccessRead, AccessWrite, AccessDeny}

// ACLRule grants or denies access to the topics matching an MQTT filter.
type ACLRule struct {
	Filter string `json:"filter"`
	Access string `json:"access"`
}

func (r ACLRule) grants(write bool) bool {
	if write {
		return r.Access == AccessWrite || r.Access == AccessReadWrite
	}
	return r.Access == AccessRead || r.Access == AccessReadWrite
}

// Validate reports a problem with one rule, without the user prefix.
func (r ACLRule) Validate() error {
	if strings.TrimSpace(r.Filter) == "" {
		return fmt.Errorf("filter is required")
	}
	if !validFilter(r.Filter) {
		return fmt.Errorf("invalid filter %q", r.Filter)
	}
	switch r.Access {
	case AccessRead, AccessWrite, AccessReadWrite, AccessDeny:
		return nil
	}
	return fmt.Errorf("access must be read, write, readwrite or deny")
}

// AccessSummary describes a user's rules for the status screen.
func (u User) AccessSummary() string {
	switch len(u.ACL) {
	case 0:
		return "full access"
	case 1:
		return "1 ACL rule"
	}
	return fmt.Sprintf("%d ACL rules", len(u.ACL))
}

// Allowed reports whether rules let a client publish to a topic (write) or
// subscribe to a filter / receive a message on a topic (read).
//
// No rules means full access. Otherwise rules are read in order: the first
// rule whose filter covers the whole topic or filter decides. For a
// subscription that only part of a rule overlaps, an earlier overlapping rule
// that grants read accepts it; every delivered message is checked again, so a
// later deny still filters what the client receives. Nothing matching is
// denied.
func Allowed(rules []ACLRule, topic string, write bool) bool {
	if len(rules) == 0 {
		return true
	}
	if !write {
		topic = stripShared(topic)
	}
	target := strings.Split(topic, "/")
	for _, rule := range rules {
		filter := strings.Split(rule.Filter, "/")
		if covers(filter, target) {
			return rule.grants(write)
		}
		if !write && rule.grants(false) && overlaps(filter, target) {
			return true
		}
	}
	return false
}

// stripShared turns "$share/<group>/<filter>" into "<filter>".
func stripShared(filter string) string {
	if !strings.HasPrefix(filter, "$share/") {
		return filter
	}
	parts := strings.SplitN(filter, "/", 3)
	if len(parts) < 3 {
		return filter
	}
	return parts[2]
}

func isWildcard(level string) bool { return level == "#" || level == "+" }

// dollarBlocked applies MQTT's rule that a wildcard first level does not match
// topics starting with "$" (such as $SYS).
func dollarBlocked(filter, target []string) bool {
	return len(filter) > 0 && len(target) > 0 &&
		isWildcard(filter[0]) && strings.HasPrefix(target[0], "$")
}

// covers reports whether every topic matched by target is matched by filter.
// A concrete target is covered exactly when filter matches it.
func covers(filter, target []string) bool {
	if dollarBlocked(filter, target) {
		return false
	}
	for i, level := range filter {
		if level == "#" {
			return true // also matches the parent level
		}
		if i >= len(target) {
			return false
		}
		switch {
		case target[i] == "#":
			return false
		case level == "+":
			continue
		case target[i] == "+":
			return false
		case level != target[i]:
			return false
		}
	}
	return len(filter) == len(target)
}

// overlaps reports whether some topic is matched by both filters.
func overlaps(a, b []string) bool {
	if dollarBlocked(a, b) || dollarBlocked(b, a) {
		return false
	}
	for i := 0; ; i++ {
		switch {
		case i == len(a) && i == len(b):
			return true
		case i == len(a):
			return b[i] == "#"
		case i == len(b):
			return a[i] == "#"
		case a[i] == "#" || b[i] == "#":
			return true
		case a[i] == "+" || b[i] == "+":
			continue
		case a[i] != b[i]:
			return false
		}
	}
}

// validFilter checks MQTT filter syntax: "#" only as the whole last level,
// "+" only as a whole level.
func validFilter(filter string) bool {
	levels := strings.Split(filter, "/")
	for i, level := range levels {
		if strings.Contains(level, "#") && (level != "#" || i != len(levels)-1) {
			return false
		}
		if strings.Contains(level, "+") && level != "+" {
			return false
		}
	}
	return true
}

// accessHook authenticates against the configured users and enforces their
// ACL rules. It replaces mochi's auth hook, whose ledger evaluates ACL filters
// in map order; mochi also allows an action when any hook allows it, so this
// must be the only hook providing these checks.
type accessHook struct {
	mqtt.HookBase
	users map[string]User
}

func newAccessHook(users []User) *accessHook {
	byName := make(map[string]User, len(users))
	for _, user := range users {
		byName[user.Username] = user
	}
	return &accessHook{users: byName}
}

func (h *accessHook) ID() string { return "beetty-access" }

func (h *accessHook) Provides(b byte) bool {
	return b == mqtt.OnConnectAuthenticate || b == mqtt.OnACLCheck
}

func (h *accessHook) OnConnectAuthenticate(cl *mqtt.Client, pk packets.Packet) bool {
	user, ok := h.users[string(pk.Connect.Username)]
	if ok && user.Password != "" &&
		subtle.ConstantTimeCompare([]byte(user.Password), pk.Connect.Password) == 1 {
		// mochi publishes a Will (last-will message) without an ACL check, so
		// a Will the user may not publish refuses the connection.
		if pk.Connect.WillFlag && !Allowed(user.ACL, pk.Connect.WillTopic, true) {
			h.Log.Info("client denied by acl",
				"client", cl.ID,
				"username", user.Username,
				"action", "will",
				"topic", pk.Connect.WillTopic)
			return false
		}
		return true
	}
	h.Log.Info("client failed authentication check",
		"username", string(pk.Connect.Username),
		"remote", cl.Net.Remote)
	return false
}

func (h *accessHook) OnACLCheck(cl *mqtt.Client, topic string, write bool) bool {
	user, ok := h.users[string(cl.Properties.Username)]
	if ok && Allowed(user.ACL, topic, write) {
		return true
	}
	// Refused publishes and subscriptions are worth seeing; a message filtered
	// on delivery would repeat for every publish, so it only logs at debug.
	log := h.Log.Info
	action := "subscribe"
	switch {
	case write:
		action = "publish"
	case !strings.ContainsAny(topic, "+#"):
		action = "subscribe or receive"
		log = h.Log.Debug
	}
	log("client denied by acl",
		"client", cl.ID,
		"username", string(cl.Properties.Username),
		"action", action,
		"topic", topic)
	return false
}
