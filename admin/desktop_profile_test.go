package admin

import (
	"strings"
	"testing"

	"qoder2api/store"
)

func TestAccountViewExposesQoderProfile(t *testing.T) {
	a, s := newAdmin(t)
	acc, err := s.UpsertDesktopAccount(store.DesktopAccountInput{
		AccessToken: "dt-test", UID: "uid-1", UserName: "485880",
		NickName: "逢福（逢福）", Email: "user@example.com", UserType: "teams",
		Region: "global", MachineID: "machine-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	views := accountViews([]store.Account{*acc}, s.GetActiveAccountID(), a.accountRuntime)
	if len(views) != 1 {
		t.Fatalf("views = %d", len(views))
	}
	if views[0].NickName != "逢福（逢福）" || views[0].Email != "user@example.com" {
		t.Fatalf("profile fields missing from view: %+v", views[0])
	}
}

func TestAccountProfileEndpointGuards(t *testing.T) {
	a, _ := newAdmin(t)
	if got := doRequest(t, a.handleAccountProfile, "GET", "/admin/api/accounts/profile", nil); got.Code != 405 {
		t.Errorf("GET status = %d, want 405", got.Code)
	}
	if got := doRequest(t, a.handleAccountProfile, "POST", "/admin/api/accounts/profile", map[string]string{"id": "missing"}); got.Code != 404 {
		t.Errorf("unknown id status = %d, want 404", got.Code)
	}
	if _, err := a.store.AddAccount("pt-test", ""); err != nil {
		t.Fatal(err)
	}
	acc := a.store.ListAccounts()[0]
	got := doRequest(t, a.handleAccountProfile, "POST", "/admin/api/accounts/profile", map[string]string{"id": acc.ID})
	if got.Code != 400 || !strings.Contains(got.Body.String(), "Qoder 登录") {
		t.Errorf("PAT account status = %d body=%s, want 400", got.Code, got.Body.String())
	}
}
