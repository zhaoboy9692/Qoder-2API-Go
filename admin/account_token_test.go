package admin

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAccountTokenEndpointReturnsFullCredentialOnlyOnRequest(t *testing.T) {
	a, s := newAdmin(t)
	acc, err := s.AddAccount("pt-secret-token-1234", "test")
	if err != nil {
		t.Fatal(err)
	}
	// The pool listing stays masked.
	list := doRequest(t, a.handleAccounts, "GET", "/admin/api/accounts", nil)
	if strings.Contains(list.Body.String(), "pt-secret-token-1234") {
		t.Fatal("account listing must stay masked")
	}
	w := doRequest(t, a.handleAccountToken, "GET", "/admin/api/accounts/token?id="+acc.ID, nil)
	if w.Code != 200 {
		t.Fatalf("token endpoint status = %d: %s", w.Code, w.Body.String())
	}
	var got map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["token"] != "pt-secret-token-1234" {
		t.Fatalf("token = %q, want the full PAT", got["token"])
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", w.Header().Get("Cache-Control"))
	}
	// Unknown id and wrong method.
	if got := doRequest(t, a.handleAccountToken, "GET", "/admin/api/accounts/token?id=missing", nil); got.Code != 404 {
		t.Errorf("unknown id status = %d, want 404", got.Code)
	}
	if got := doRequest(t, a.handleAccountToken, "POST", "/admin/api/accounts/token?id="+acc.ID, nil); got.Code != 405 {
		t.Errorf("POST status = %d, want 405", got.Code)
	}
}
