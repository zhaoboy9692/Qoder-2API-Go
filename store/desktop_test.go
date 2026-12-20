package store

import "testing"

func TestUpsertDesktopAccountDeduplicatesByUIDAndRotatesTokens(t *testing.T) {
	s := tempStore(t)
	in := DesktopAccountInput{
		AccessToken: "dt-first", RefreshToken: "drt-first", UID: "uid-1",
		UserName: "tester", NickName: "测试昵称", UserType: "teams", Region: "global",
		MachineID: "machine-1", TokenExpiresAtMs: 1234,
	}
	a, err := s.UpsertDesktopAccount(in)
	if err != nil {
		t.Fatalf("first upsert: %v", err)
	}
	if a.AuthMode != AuthModeDesktop || a.PAT != "dt-first" || a.MachineID != "machine-1" || a.NickName != "测试昵称" {
		t.Fatalf("unexpected account: %+v", a)
	}
	in.AccessToken, in.RefreshToken, in.TokenExpiresAtMs = "dt-second", "drt-second", 5678
	b, err := s.UpsertDesktopAccount(in)
	if err != nil {
		t.Fatalf("second upsert: %v", err)
	}
	if a.ID != b.ID {
		t.Fatalf("duplicate desktop accounts: %q != %q", a.ID, b.ID)
	}
	if b.PAT != "dt-second" || b.RefreshToken != "drt-second" || b.TokenExpiresAtMs != 5678 {
		t.Fatalf("tokens not rotated: %+v", b)
	}
	if got := len(s.ListAccounts()); got != 1 {
		t.Fatalf("account count = %d, want 1", got)
	}
	if err := s.UpdateDesktopCredentials(b.ID, "dt-third", "drt-third", 9999, 11111); err != nil {
		t.Fatalf("update credentials: %v", err)
	}
	if err := s.UpdateAccountProfile(b.ID, "uid-1", "tester", "逢福（逢福）", "new@example.com", "", ""); err != nil {
		t.Fatalf("update profile: %v", err)
	}
	got, ok := s.GetAccount(b.ID)
	if !ok || got.PAT != "dt-third" || got.RefreshToken != "drt-third" || got.TokenExpiresAtMs != 9999 || got.RefreshExpiresAtMs != 11111 || got.NickName != "逢福（逢福）" || got.Email != "new@example.com" {
		t.Fatalf("credential update not applied: %+v ok=%v", got, ok)
	}
}

func TestUpdateAccountProfileSupportsPATAccounts(t *testing.T) {
	s := tempStore(t)
	acc, err := s.AddAccountWithRegion("pt-profile-test", "测试", "global")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateAccountProfile(acc.ID, "uid-pat", "485880", "逢福（逢福）", "user@example.com", "org-1", "Alibaba"); err != nil {
		t.Fatalf("update PAT profile: %v", err)
	}
	got, _ := s.GetAccount(acc.ID)
	if got.UID != "uid-pat" || got.NickName != "逢福（逢福）" || got.Email != "user@example.com" {
		t.Fatalf("PAT profile not updated: %+v", got)
	}
}
