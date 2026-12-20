package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DesktopClientID... are the public OAuth client ids used by the official
// Qoder CLI/desktop device-login flow. They are not secrets: the login page
// receives them in the PKCE authorization URL.
const (
	// Production CLI/desktop client. The SDK chooses this when env == "prod"
	// regardless of the deployment region; the web host selects CN vs global.
	desktopClientIDGlobal = "e883ade2-e6e3-4d6d-adf7-f92ceff5fdcb"
	desktopClientIDCN     = desktopClientIDGlobal
	// Non-production client observed in the SDK for test/daily environments.
	desktopClientIDNonProd = "e93fe488-5778-4c35-a6fc-0f54ed7b3139"
)

// DesktopToken is the credential pair returned by the Qoder device flow.
type DesktopToken struct {
	AccessToken  string
	RefreshToken string
	ExpiresAtMs  int64
	RefreshAtMs  int64
	UID          string
	UserName     string
}

// DeviceLoginStart is the browser authorization request created locally.
type DeviceLoginStart struct {
	AuthURL  string
	Verifier string
	Nonce    string
	Region   string
}

// DesktopLoginBases returns the public web origin and OpenAPI origin used by
// the device flow for a region.
func DesktopLoginBases(region *RegionConfig) (web, openAPI, clientID string) {
	if region != nil && region.Name == "global" {
		return "https://qoder.com", "https://openapi.qoder.sh", desktopClientIDGlobal
	}
	return "https://qoder.cn", "https://openapi.qoder.com.cn", desktopClientIDCN
}

// BeginDeviceLogin creates a PKCE authorization URL for the official Qoder
// device flow. The caller opens AuthURL in a browser, then polls
// PollDeviceLogin with the returned nonce/verifier.
func BeginDeviceLogin(region *RegionConfig, machineID string) (*DeviceLoginStart, error) {
	web, _, clientID := DesktopLoginBases(region)
	nonce := randBase64URL(32)
	verifier := randBase64URL(64)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	q := url.Values{}
	q.Set("challenge", challenge)
	q.Set("challenge_method", "S256")
	q.Set("nonce", nonce)
	q.Set("machine_id", machineID)
	q.Set("client_id", clientID)
	name := "cn"
	if region != nil && region.Name == "global" {
		name = "global"
	}
	return &DeviceLoginStart{AuthURL: web + "/device/selectAccounts?" + q.Encode(), Verifier: verifier, Nonce: nonce, Region: name}, nil
}

func randBase64URL(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// PollDeviceLogin performs one poll. It returns (nil, nil) while the browser
// authorization has not completed yet. A non-nil, non-2xx response is an error.
func PollDeviceLogin(ctx context.Context, region *RegionConfig, nonce, verifier string) (*DesktopToken, error) {
	_, openAPI, _ := DesktopLoginBases(region)
	q := url.Values{}
	q.Set("nonce", nonce)
	q.Set("verifier", verifier)
	q.Set("challenge_method", "S256")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, openAPI+"/api/v1/deviceToken/poll?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Go-http-client/2.0")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusAccepted {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("device poll HTTP %d", resp.StatusCode)
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	tok := strings.TrimSpace(str(raw["token"]))
	if tok == "" {
		tok = strings.TrimSpace(str(raw["device_token"]))
	}
	if tok == "" {
		return nil, nil
	}
	return &DesktopToken{
		AccessToken:  tok,
		RefreshToken: str(raw["refresh_token"]),
		ExpiresAtMs:  parseExpiryMs(raw["expires_at"], raw["expire_time"], raw["expires_in"]),
		RefreshAtMs:  parseExpiryMs(raw["refresh_token_expires_at"], raw["refresh_token_expire_time"], raw["refresh_token_expires_in"]),
		UID:          str(raw["user_id"]),
		UserName:     str(raw["user_name"]),
	}, nil
}

// RefreshDesktopToken rotates the access token. Device refresh tokens are
// independent of the COSY bearer and are valid across access-token rotations.
func RefreshDesktopToken(ctx context.Context, region *RegionConfig, refreshToken string) (*DesktopToken, error) {
	_, openAPI, _ := DesktopLoginBases(region)
	payload, _ := json.Marshal(map[string]string{"refresh_token": refreshToken})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, openAPI+"/api/v1/deviceToken/refresh", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Go-http-client/2.0")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, &AuthError{StatusCode: resp.StatusCode, Detail: string(body)}
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	tok := str(raw["token"])
	if tok == "" {
		tok = str(raw["device_token"])
	}
	if tok == "" {
		tok = str(raw["access_token"])
	}
	if tok == "" {
		return nil, fmt.Errorf("device refresh returned no token")
	}
	return &DesktopToken{
		AccessToken:  tok,
		RefreshToken: str(raw["refresh_token"]),
		ExpiresAtMs:  parseExpiryMs(raw["expires_at"], raw["expire_time"], raw["expires_in"]),
		RefreshAtMs:  parseExpiryMs(raw["refresh_token_expires_at"], raw["refresh_token_expire_time"], raw["refresh_token_expires_in"]),
	}, nil
}

// FetchDesktopUserInfo reads the identity behind an access token.
func FetchDesktopUserInfo(ctx context.Context, region *RegionConfig, accessToken string) (map[string]interface{}, error) {
	_, openAPI, _ := DesktopLoginBases(region)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, openAPI+"/api/v1/userinfo", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("User-Agent", "Go-http-client/2.0")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, &AuthError{StatusCode: resp.StatusCode, Detail: string(body)}
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// FetchDesktopStatus reads the authoritative userType (teams/personal/etc.).
// The gateway accepts the access token directly on this GET endpoint.
func FetchDesktopStatus(ctx context.Context, region *RegionConfig, accessToken string) (map[string]interface{}, error) {
	if region == nil {
		region = CN
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, region.AuthBase+"/api/v3/user/status", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("User-Agent", "Go-http-client/2.0")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, &AuthError{StatusCode: resp.StatusCode, Detail: string(body)}
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

func str(v interface{}) string { s, _ := v.(string); return s }

// parseExpiryMs maps the several expiry shapes used by Qoder's auth APIs to
// epoch milliseconds. "expires_in" is relative, the others are absolute.
func parseExpiryMs(abs1, abs2, rel interface{}) int64 {
	for _, v := range []interface{}{abs1, abs2} {
		switch x := v.(type) {
		case float64:
			if x > 0 {
				if x < 1e12 {
					return int64(x * 1000)
				}
				return int64(x)
			}
		case string:
			if x != "" {
				if n, err := time.Parse(time.RFC3339, x); err == nil {
					return n.UnixMilli()
				}
			}
		}
	}
	switch x := rel.(type) {
	case float64:
		if x > 0 {
			return time.Now().UnixMilli() + int64(x)*1000
		}
	}
	return 0
}
