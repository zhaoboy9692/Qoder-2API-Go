package auth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// appRuntimeIdentity is the plaintext the Qoder app encrypts into the COSY
// info field. Keys are in sorted order because the reference implementation
// (the app's auth WASM / the Qoder/QwenWork COSY protocol) serializes the JSON
// alphabetically. The server parses it as JSON, but keeping the exact byte
// layout avoids any accidental protocol drift.
type appRuntimeIdentity struct {
	DataPolicyAgreed   bool     `json:"data_policy_agreed"`
	OrganizationID     string   `json:"organization_id"`
	OrganizationTags   []string `json:"organization_tags"`
	SecurityOauthToken string   `json:"security_oauth_token"`
	UID                string   `json:"uid"`
}

// GenerateAppRuntimeFields builds the two runtime auth fields the Qoder
// desktop app uses in COSY (encrypt_user_info and key). This is the same
// algorithm as the app's generate_runtime_auth_fields WASM function:
//
//	key  = 16 random ASCII hex chars
//	info = AES-128-CBC(PKCS#7) of the sorted identity JSON, IV = key
//	rsa  = RSA PKCS#1 v1.5(key) with the Qoder gateway public key
//
// The server accepts this for both a desktop access token and a PAT-issued
// job token. Implementing it locally removes the need for Node or an installed
// Qoder.app on the server.
func GenerateAppRuntimeFields(uid, securityOAuthToken, organizationID string, organizationTags []string, dataPolicyAgreed bool) (string, string, error) {
	if strings.TrimSpace(uid) == "" || strings.TrimSpace(securityOAuthToken) == "" {
		return "", "", fmt.Errorf("runtime auth fields require uid and security token")
	}
	if organizationTags == nil {
		organizationTags = []string{}
	}
	plain, err := json.Marshal(appRuntimeIdentity{
		DataPolicyAgreed:   dataPolicyAgreed,
		OrganizationID:     organizationID,
		OrganizationTags:   organizationTags,
		SecurityOauthToken: securityOAuthToken,
		UID:                uid,
	})
	if err != nil {
		return "", "", err
	}
	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return "", "", err
	}
	key := []byte(hex.EncodeToString(random)) // 16 ASCII bytes
	encrypted, err := aesEncrypt(plain, key)
	if err != nil {
		return "", "", err
	}
	rsaKey, err := rsaEncrypt(key)
	if err != nil {
		return "", "", err
	}
	return base64.StdEncoding.EncodeToString(encrypted), base64.StdEncoding.EncodeToString(rsaKey), nil
}
