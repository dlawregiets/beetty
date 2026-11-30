package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/dlawregiets/beetty/tui/internal/server"
)

func aclFakeBroker() *fakeBroker {
	bridge := newFakeBroker()
	bridge.cfg.Authentication.Users = append(bridge.cfg.Authentication.Users, server.User{
		Username: "phone",
		Password: "secret",
		ACL: []server.ACLRule{
			{Filter: "beetty/#", Access: server.AccessReadWrite},
			{Filter: "opencode/#", Access: server.AccessRead},
		},
	})
	return bridge
}

// openUser opens the broker editor and the user at index.
func openUser(t *testing.T, bridge *fakeBroker, index int) Model {
	t.Helper()
	m := brokerModel(t, bridge)
	m = mustUpdate(t, m, key("b"))
	m = mustUpdate(t, m, key("e"))
	for !m.brokerUsersFocused {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	for m.brokerUserCursor != index {
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyDown})
	}
	m = mustUpdate(t, m, key("e"))
	if !m.brokerUserEditing {
		t.Fatal("e should open the user editor")
	}
	return m
}

// focusRules tabs from the user fields into the rule list.
func focusRules(t *testing.T, m Model) Model {
	t.Helper()
	for i := 0; m.brokerUserFocus != brokerUserFocusACL; i++ {
		if i > 5 {
			t.Fatal("tab never reached the ACL rules")
		}
		m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	}
	return m
}

func ctrlS(t *testing.T, m Model) Model {
	t.Helper()
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	return next.(Model)
}

func TestUserEditorListsACLRules(t *testing.T) {
	m := openUser(t, aclFakeBroker(), 1)
	view := plain(m.View())
	for _, want := range []string{"ACL rules (2)", "readwrite", "beetty/#", "read", "opencode/#", "first match wins"} {
		if !strings.Contains(view, want) {
			t.Errorf("user editor should show %q:\n%s", want, view)
		}
	}

	full := openUser(t, aclFakeBroker(), 0)
	if !strings.Contains(plain(full.View()), "full access") {
		t.Errorf("a user without rules should read as full access:\n%s", plain(full.View()))
	}
}

func TestAddACLRuleAndSaveBroker(t *testing.T) {
	bridge := aclFakeBroker()
	m := focusRules(t, openUser(t, bridge, 0))
	m = mustUpdate(t, m, key("a"))
	if !m.brokerACLEditing {
		t.Fatal("a should open the rule editor")
	}
	m = typeText(m, t, "alerts/+")
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	if m.brokerACLAccess != server.AccessReadWrite {
		t.Errorf("a new rule should default to readwrite, got %q", m.brokerACLAccess)
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyRight})
	if m.brokerACLAccess != server.AccessRead {
		t.Errorf("→ should cycle to read, got %q", m.brokerACLAccess)
	}
	if !strings.Contains(plain(m.View()), "read") {
		t.Error("rule editor should show the access value")
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter}) // enter on access saves the rule
	if m.brokerACLEditing {
		t.Fatalf("enter on access should save the rule, err %q", m.brokerErr)
	}
	m = ctrlS(t, m) // save the user
	if m.brokerUserEditing {
		t.Fatalf("ctrl+s should save the user, err %q", m.brokerErr)
	}
	m = ctrlS(t, m) // save the broker
	if bridge.restarted == nil {
		t.Fatalf("broker was not restarted, err %q", m.brokerErr)
	}
	got := bridge.restarted.Authentication.Users[0].ACL
	if len(got) != 1 || got[0] != (server.ACLRule{Filter: "alerts/+", Access: server.AccessRead}) {
		t.Errorf("saved rules = %+v", got)
	}
}

func TestEditDeleteAndReorderACLRules(t *testing.T) {
	bridge := aclFakeBroker()
	m := focusRules(t, openUser(t, bridge, 1))

	// Edit the first rule's access: readwrite → read → write.
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.brokerACLEditing || m.brokerACLFilter != "beetty/#" {
		t.Fatalf("enter should edit the selected rule: %+v", m.brokerACLFilter)
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	m = mustUpdate(t, m, key(" "))
	m = mustUpdate(t, m, key(" "))
	m = ctrlS(t, m)
	if m.brokerACLEditing || m.brokerUserACL[0].Access != server.AccessWrite {
		t.Fatalf("edited rule = %+v (err %q)", m.brokerUserACL[0], m.brokerErr)
	}

	// Move the second rule up, with K and shift+up alike.
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyDown})
	m = mustUpdate(t, m, key("K"))
	if m.brokerUserACL[0].Filter != "opencode/#" || m.brokerACLCursor != 0 {
		t.Fatalf("K should move the rule up: %+v cursor %d", m.brokerUserACL, m.brokerACLCursor)
	}
	m = mustUpdate(t, m, key("J"))
	if m.brokerUserACL[1].Filter != "opencode/#" || m.brokerACLCursor != 1 {
		t.Fatalf("J should move the rule down: %+v cursor %d", m.brokerUserACL, m.brokerACLCursor)
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyShiftUp})
	if m.brokerUserACL[0].Filter != "opencode/#" {
		t.Fatalf("shift+up should move the rule up: %+v", m.brokerUserACL)
	}

	// Delete it.
	m = mustUpdate(t, m, key("x"))
	if len(m.brokerUserACL) != 1 || m.brokerUserACL[0].Filter != "beetty/#" {
		t.Fatalf("after delete = %+v", m.brokerUserACL)
	}

	// Saving keeps the user's password and the edited rules.
	m = ctrlS(t, m)
	m = ctrlS(t, m)
	user := bridge.restarted.Authentication.Users[1]
	if user.Password != "secret" || len(user.ACL) != 1 || user.ACL[0].Access != server.AccessWrite {
		t.Errorf("saved user = %+v", user)
	}
}

func TestACLRuleValidation(t *testing.T) {
	m := focusRules(t, openUser(t, aclFakeBroker(), 0))
	m = mustUpdate(t, m, key("a"))
	m = ctrlS(t, m)
	if !m.brokerACLEditing || m.brokerErr != "Filter is required" {
		t.Errorf("empty filter: editing=%v err=%q", m.brokerACLEditing, m.brokerErr)
	}
	m = typeText(m, t, "a/#/b")
	m = ctrlS(t, m)
	if !m.brokerACLEditing || m.brokerErr != `Invalid filter "a/#/b"` {
		t.Errorf("bad filter: editing=%v err=%q", m.brokerACLEditing, m.brokerErr)
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.brokerACLEditing || len(m.brokerUserACL) != 0 || !m.brokerUserEditing {
		t.Errorf("esc should drop the rule and stay in the user editor: %+v", m.brokerUserACL)
	}
}

func TestCancellingUserEditDiscardsRuleChanges(t *testing.T) {
	bridge := aclFakeBroker()
	m := focusRules(t, openUser(t, bridge, 1))
	m = mustUpdate(t, m, key("x"))
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEsc}) // cancel the user edit
	if got := len(m.brokerUsers[1].ACL); got != 2 {
		t.Errorf("cancelled edit changed the rules: %d left", got)
	}
	if got := len(bridge.cfg.Authentication.Users[1].ACL); got != 2 {
		t.Errorf("cancelled edit changed the running config: %d left", got)
	}
}

func TestBrokerStatusShowsUserAccess(t *testing.T) {
	m := brokerModel(t, aclFakeBroker())
	m = mustUpdate(t, m, key("b"))
	view := plain(m.View())
	for _, want := range []string{"beetty · full access", "phone · 2 ACL rules"} {
		if !strings.Contains(view, want) {
			t.Errorf("status should show %q:\n%s", want, view)
		}
	}
}

func TestUserFieldsStillCycleAndEnterSaves(t *testing.T) {
	m := openUser(t, aclFakeBroker(), 0)
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyTab})
	if m.brokerUserFocus != brokerUserFieldPassword {
		t.Fatalf("tab from username should reach the password, got %d", m.brokerUserFocus)
	}
	m = mustUpdate(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.brokerUserEditing {
		t.Errorf("enter on the password should still save the user, err %q", m.brokerErr)
	}
}

func TestBrokerFooterHintsFollowTheScreen(t *testing.T) {
	bridge := aclFakeBroker()
	status := mustUpdate(t, brokerModel(t, bridge), key("b"))
	if !strings.Contains(plain(status.View()), "l logs · e configure · esc back") {
		t.Errorf("status footer:\n%s", plain(status.View()))
	}
	editor := mustUpdate(t, status, key("e"))
	if !strings.Contains(plain(editor.View()), "ctrl+s save & restart") {
		t.Errorf("broker editor footer:\n%s", plain(editor.View()))
	}
	rules := focusRules(t, openUser(t, bridge, 1))
	if !strings.Contains(plain(rules.View()), "K/J move") {
		t.Errorf("rule list footer:\n%s", plain(rules.View()))
	}
	rule := mustUpdate(t, rules, key("a"))
	if !strings.Contains(plain(rule.View()), "space/←→ access") {
		t.Errorf("rule editor footer:\n%s", plain(rule.View()))
	}
}
