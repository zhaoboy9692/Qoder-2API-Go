package admin

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"qoder2api/auth"
	"qoder2api/store"

	"github.com/google/uuid"
)

// pendingDesktopLogin is one in-flight official Qoder device-login attempt.
// The access token never reaches the browser: the poll endpoint stores it and
// returns only the account view.
type pendingDesktopLogin struct {
	region    string
	machineID string
	nonce     string
	verifier  string
	expiresAt time.Time
}

func accountAuthMode(acc store.Account) string {
	if acc.AuthMode == store.AuthModeDesktop {
		return store.AuthModeDesktop
	}
	return store.AuthModePAT
}

// handleDesktopLoginStart begins the official Qoder device flow. POST
// {region:"global"|"cn"}. The caller opens auth_url in a browser and then polls
// /admin/api/accounts/login/poll?id=… until authorized.
func (a *Admin) handleDesktopLoginStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, 405, "方法不允许")
		return
	}
	var body struct {
		Region string `json:"region"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeJSONError(w, 400, "请求格式错误")
		return
	}
	regionName := strings.ToLower(strings.TrimSpace(body.Region))
	if regionName != "global" {
		regionName = "cn"
	}
	region := auth.RegionByName(regionName)
	machineID := uuid.NewString()
	start, err := auth.BeginDeviceLogin(region, machineID)
	if err != nil {
		writeJSONError(w, 502, "无法创建 Qoder 登录")
		return
	}
	idBytes := make([]byte, 16)
	_, _ = rand.Read(idBytes)
	id := hex.EncodeToString(idBytes)
	attempt := &pendingDesktopLogin{region: regionName, machineID: machineID, nonce: start.Nonce, verifier: start.Verifier, expiresAt: time.Now().Add(5 * time.Minute)}
	a.desktopMu.Lock()
	// Expire abandoned attempts so an admin tab tab left open cannot grow the
	// map without bound.
	for k, old := range a.desktopLogins {
		if time.Now().After(old.expiresAt) {
			delete(a.desktopLogins, k)
		}
	}
	a.desktopLogins[id] = attempt
	a.desktopMu.Unlock()
	writeJSON(w, 200, map[string]interface{}{
		"id":         id,
		"auth_url":   start.AuthURL,
		"region":     regionName,
		"expires_in": 300,
	})
}

// handleDesktopLoginPoll polls one pending flow. It returns pending until the
// user completes the official browser page. On success it verifies the
// identity, stores the account, and returns the redacted account view.
func (a *Admin) handleDesktopLoginPoll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, 405, "方法不允许")
		return
	}
	id := r.URL.Query().Get("id")
	a.desktopMu.Lock()
	attempt := a.desktopLogins[id]
	a.desktopMu.Unlock()
	if attempt == nil {
		writeJSON(w, 200, map[string]string{"status": "expired"})
		return
	}
	if time.Now().After(attempt.expiresAt) {
		a.forgetDesktopLogin(id)
		writeJSON(w, 200, map[string]string{"status": "expired"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	region := auth.RegionByName(attempt.region)
	tok, err := auth.PollDeviceLogin(ctx, region, attempt.nonce, attempt.verifier)
	if err != nil {
		writeJSON(w, 502, map[string]string{"status": "error", "error": "登录服务暂时不可用"})
		return
	}
	if tok == nil {
		writeJSON(w, 200, map[string]string{"status": "pending"})
		return
	}
	info, err := auth.FetchDesktopUserInfo(ctx, region, tok.AccessToken)
	if err != nil {
		writeJSON(w, 502, map[string]string{"status": "error", "error": "无法读取 Qoder 用户信息"})
		return
	}
	uid := firstString(info["id"], tok.UID)
	name := firstString(info["name"], tok.UserName)
	nickName := firstString(info["nick_name"], firstString(info["nickname"], ""))
	if uid == "" {
		writeJSON(w, 502, map[string]string{"status": "error", "error": "Qoder 登录未返回用户 ID"})
		return
	}
	userType := "personal_standard"
	orgName, orgID, email := firstString(info["organization_name"], ""), firstString(info["organization_id"], ""), firstString(info["email"], "")
	if st, err := auth.FetchDesktopStatus(ctx, region, tok.AccessToken); err == nil {
		userType = firstString(st["userType"], userType)
		orgName = firstString(st["orgName"], orgName)
		orgID = firstString(st["orgId"], orgID)
	}
	acc, err := a.store.UpsertDesktopAccount(store.DesktopAccountInput{
		AccessToken: tok.AccessToken, RefreshToken: tok.RefreshToken,
		UID: uid, UserName: name, NickName: nickName, UserType: userType, Email: email,
		OrgID: orgID, OrgName: orgName, MachineID: attempt.machineID,
		TokenExpiresAtMs: tok.ExpiresAtMs, RefreshExpiresAtMs: tok.RefreshAtMs,
		Region: attempt.region,
	})
	if err != nil {
		writeJSON(w, 500, map[string]string{"status": "error", "error": err.Error()})
		return
	}
	a.forgetDesktopLogin(id)
	views := accountViews([]store.Account{*acc}, a.store.GetActiveAccountID(), a.accountRuntime)
	writeJSON(w, 200, map[string]interface{}{"status": "authorized", "account": views[0]})
}

func (a *Admin) handleDesktopLoginCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, 405, "方法不允许")
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeJSONError(w, 400, "请求格式错误")
		return
	}
	a.forgetDesktopLogin(body.ID)
	writeJSON(w, 200, map[string]string{"status": "cancelled"})
}

func (a *Admin) forgetDesktopLogin(id string) {
	a.desktopMu.Lock()
	delete(a.desktopLogins, id)
	a.desktopMu.Unlock()
}

func firstString(v interface{}, fallback string) string {
	if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
		return s
	}
	return fallback
}

// importDesktopAccount is the server-side equivalent of importing an existing
// Qoder device access token (useful for recovery and non-interactive setups).
// It fills UID/userType through the official userinfo/status endpoints when the
// caller did not provide them. handleAccounts uses it; the browser login path
// remains the default.
func (a *Admin) importDesktopAccount(ctx context.Context, accessToken, refreshToken, uid, userName, nickName, userType, email, orgID, orgName, machineID, regionName, note string, expiresAtMs int64) (*store.Account, error) {
	region := auth.RegionByName(regionName)
	if uid == "" || userType == "" || nickName == "" || email == "" {
		if info, err := auth.FetchDesktopUserInfo(ctx, region, accessToken); err == nil {
			uid = firstString(info["id"], uid)
			userName = firstString(info["name"], userName)
			nickName = firstString(info["nick_name"], firstString(info["nickname"], nickName))
			email = firstString(info["email"], email)
			orgID = firstString(info["organization_id"], orgID)
			orgName = firstString(info["organization_name"], orgName)
		}
		if userType == "" {
			if st, err := auth.FetchDesktopStatus(ctx, region, accessToken); err == nil {
				userType = firstString(st["userType"], userType)
			}
		}
	}
	if machineID == "" {
		machineID = uuid.NewString()
	}
	return a.store.UpsertDesktopAccount(store.DesktopAccountInput{
		AccessToken: accessToken, RefreshToken: refreshToken, UID: uid, UserName: userName, NickName: nickName,
		UserType: userType, Email: email, OrgID: orgID, OrgName: orgName, MachineID: machineID,
		Region: regionName, Note: note, TokenExpiresAtMs: expiresAtMs,
	})
}

// handleAccountProfile refreshes the display-only Qoder profile fields (nickname,
// email, organization) from the official userinfo endpoint. It is used by the
// panel to backfill accounts created before nickname/email were stored.
//
// POST /admin/api/accounts/profile {"id":"<account-id>"}
func (a *Admin) handleAccountProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, 405, "方法不允许")
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := readJSON(w, r, &body); err != nil {
		writeJSONError(w, 400, "请求格式错误")
		return
	}
	acc, ok := a.store.GetAccount(body.ID)
	if !ok {
		writeJSONError(w, 404, "账号不存在")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	region := auth.RegionByName(acc.Region)
	// A desktop access token (dt-…) is accepted directly by userinfo. A PAT
	// must first be exchanged for a job token (jt-…); that bearer returns the
	// same userinfo payload, including the Qoder nickname.
	bearer := acc.PAT
	if acc.AuthMode != store.AuthModeDesktop {
		machineID := acc.MachineID
		if machineID == "" {
			machineID = uuid.NewString()
		}
		jt, err := auth.ExchangeJobToken(ctx, acc.PAT, machineID, machineID, "5", region)
		if err != nil {
			writeJSONError(w, 502, "无法读取 Qoder 用户资料")
			return
		}
		bearer, _ = jt["securityOauthToken"].(string)
		if bearer == "" {
			writeJSONError(w, 502, "Qoder 未返回可用的用户令牌")
			return
		}
	}
	info, err := auth.FetchDesktopUserInfo(ctx, region, bearer)
	if err != nil {
		writeJSONError(w, 502, "无法读取 Qoder 用户资料")
		return
	}
	if err := a.store.UpdateAccountProfile(
		acc.ID,
		firstString(info["id"], acc.UID),
		firstString(info["name"], acc.UserName),
		firstString(info["nick_name"], firstString(info["nickname"], acc.NickName)),
		firstString(info["email"], acc.Email),
		firstString(info["organization_id"], acc.OrgID),
		firstString(info["organization_name"], acc.OrgName),
	); err != nil {
		writeJSONError(w, 500, err.Error())
		return
	}
	updated, ok := a.store.GetAccount(acc.ID)
	if !ok {
		writeJSONError(w, 404, "账号不存在")
		return
	}
	views := accountViews([]store.Account{updated}, a.store.GetActiveAccountID(), a.accountRuntime)
	writeJSON(w, 200, views[0])
}
