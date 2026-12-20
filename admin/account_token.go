package admin

import "net/http"

// handleAccountToken returns one pool account's full credential for the
// explicit "copy token" action. The regular account list stays masked; callers
// must already hold an authenticated admin session to fetch the plaintext.
//
// GET /admin/api/accounts/token?id=<account-id>
func (a *Admin) handleAccountToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, 405, "方法不允许")
		return
	}
	id := r.URL.Query().Get("id")
	acc, ok := a.store.GetAccount(id)
	if !ok || acc.PAT == "" {
		writeJSONError(w, 404, "账号不存在或没有可复制的令牌")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]string{
		"id":        acc.ID,
		"token":     acc.PAT,
		"auth_mode": accountAuthMode(acc),
	})
}
