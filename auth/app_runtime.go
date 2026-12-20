package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// appRuntimeFieldsRequest is the input accepted by the app's
// generate_runtime_auth_fields WASM function. The output is written into the
// app COSY payload as info/key; it is needed when a PAT-issued job token is
// used against the desktop app gateway.
type appRuntimeFieldsRequest struct {
	UID                string   `json:"uid"`
	SecurityOauthToken string   `json:"security_oauth_token"`
	OrganizationID     string   `json:"organization_id"`
	OrganizationTags   []string `json:"organization_tags"`
	DataPolicyAgreed   bool     `json:"data_policy_agreed"`
}

// GenerateAppRuntimeFields asks the Qoder auth WASM (through the small Node
// helper in scripts/) to produce the app's encrypt_user_info/key pair from a
// job token. The helper reads the WASM from the installed Qoder.app unless
// QODER_AUTH_WASM is set. It is only called once per PAT bootstrap/renew.
func GenerateAppRuntimeFields(ctx context.Context, uid, securityOAuthToken, organizationID string, organizationTags []string, dataPolicyAgreed bool) (string, string, error) {
	if strings.TrimSpace(uid) == "" || strings.TrimSpace(securityOAuthToken) == "" {
		return "", "", fmt.Errorf("runtime auth fields require uid and security token")
	}
	helper, err := findRuntimeFieldsHelper()
	if err != nil {
		return "", "", err
	}
	node, err := exec.LookPath("node")
	if err != nil {
		return "", "", fmt.Errorf("node is required for Qoder app PAT signing: %w", err)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	input, err := json.Marshal(appRuntimeFieldsRequest{
		UID: uid, SecurityOauthToken: securityOAuthToken, OrganizationID: organizationID,
		OrganizationTags: organizationTags, DataPolicyAgreed: dataPolicyAgreed,
	})
	if err != nil {
		return "", "", err
	}
	cmd := exec.CommandContext(ctx, node, helper)
	cmd.Stdin = bytes.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if len(detail) > 300 {
			detail = detail[:300]
		}
		return "", "", fmt.Errorf("Qoder app runtime auth helper failed: %v %s", err, detail)
	}
	var out struct {
		EncryptUserInfo string `json:"encrypt_user_info"`
		Key             string `json:"key"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		return "", "", fmt.Errorf("Qoder app runtime auth helper returned invalid JSON: %w", err)
	}
	if out.EncryptUserInfo == "" || out.Key == "" {
		return "", "", fmt.Errorf("Qoder app runtime auth helper returned empty fields")
	}
	return out.EncryptUserInfo, out.Key, nil
}

// findRuntimeFieldsHelper locates the Node helper next to the binary (or in
// the repository checkout when running via `go run`/tests).
func findRuntimeFieldsHelper() (string, error) {
	if p := strings.TrimSpace(os.Getenv("QODER_RUNTIME_FIELDS_HELPER")); p != "" {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
		return "", fmt.Errorf("QODER_RUNTIME_FIELDS_HELPER does not exist: %s", p)
	}
	candidates := []string{"scripts/qoder_runtime_fields.mjs"}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "scripts", "qoder_runtime_fields.mjs"),
			filepath.Join(dir, "..", "scripts", "qoder_runtime_fields.mjs"),
		)
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("Qoder app runtime helper not found (expected scripts/qoder_runtime_fields.mjs)")
}
