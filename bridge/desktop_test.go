package bridge

import (
	"context"
	"testing"

	"qoder2api/auth"
)

func TestDesktopBridgeBootstrapsWithoutJobTokenExchange(t *testing.T) {
	b := NewOpenAiBridgeWithDesktopToken("dt-test", "drt-test", "uid-1", "tester", "teams", "machine-1", "", "", "", 0, auth.Global, 1)
	if err := b.EnsureFreshSession(context.Background()); err != nil {
		t.Fatalf("desktop bootstrap failed: %v", err)
	}
	if !b.bootstrapped.Load() {
		t.Fatal("bridge not marked bootstrapped")
	}
	id := b.currentIdentity()
	if id == nil || id.UID != "uid-1" || id.UserType != "teams" {
		t.Fatalf("unexpected identity: %+v", id)
	}
	if got := b.currentSecurityOauth(); got != "dt-test" {
		t.Fatalf("security token = %q", got)
	}
	sess := b.currentSess()
	if sess.Identity.UID != "uid-1" || sess.Identity.SecurityOauthToken != "dt-test" {
		t.Fatalf("unexpected session identity: %+v", sess.Identity)
	}
	if sess.MachineID != "machine-1" || sess.MachineToken != "machine-1" || sess.MachineType != "5" {
		t.Fatalf("unexpected machine identity: id=%q token=%q type=%q", sess.MachineID, sess.MachineToken, sess.MachineType)
	}
}

func TestDesktopBridgeSelectsAppProtocol(t *testing.T) {
	b := NewOpenAiBridgeWithDesktopToken("dt-test", "drt-test", "uid-1", "tester", "teams", "machine-1", "", "org-1", "", 0, auth.Global, 1)
	if !b.useAppProtocol() {
		t.Fatal("desktop bridge should use the app protocol")
	}
	h := b.appProtocolHeaders()
	want := map[string]string{
		"cosy-clienttype":       "5",
		"cosy-version":          appProtocolVersion,
		"cosy-business-product": "cli",
		"cosy-business-type":    "agent",
		"cosy-scene":            "assistant",
		"cosy-data-policy":      "agree",
		"x-qoder-region":        "2",
		"cosy-organization-id":  "org-1",
	}
	for k, v := range want {
		if h[k] != v {
			t.Errorf("header %s = %q, want %q", k, h[k], v)
		}
	}
	pat := NewOpenAiBridge("pt-test", auth.Global)
	if pat.useAppProtocol() {
		t.Fatal("legacy PAT bridge must not use the desktop app protocol")
	}
}

func TestAppProtocolCanBeForcedOff(t *testing.T) {
	t.Setenv("QODER_PROTOCOL", "legacy")
	b := NewOpenAiBridgeWithDesktopToken("dt-test", "drt-test", "uid-1", "tester", "teams", "machine-1", "", "org-1", "", 0, auth.Global, 1)
	if b.useAppProtocol() {
		t.Fatal("QODER_PROTOCOL=legacy should force the legacy transport")
	}
}
