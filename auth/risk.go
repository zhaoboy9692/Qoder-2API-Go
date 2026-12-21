package auth

// Real device risk fingerprint for the Qoder campaign (check-in) API.
//
// The campaign service only returns the claimable "每天领 100 Credits" activity
// to clients that present the SAME machine fingerprint the Qoder desktop app
// generates. A PAT-derived or random fingerprint is treated as an unofficial
// client and the daily-credit campaign is silently dropped from the response
// (only promo activities remain). The genuine fingerprint comes from the
// `umid/runtime-info` helper shipped inside the desktop app, which prints a
// JSON object with machineToken/machineType/machineCode.
//
// We therefore locate that helper in the installed app and run it. When it is
// unavailable (headless server, different OS, etc.) no machine headers are sent
// at all: a full set of DERIVED (non-native) values marks the caller as an
// unofficial client and the daily-credit campaign is silently dropped, while
// sending none keeps the generic daily activity visible.

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"time"
)

// RiskIdentity is the desktop device fingerprint the campaign service expects.
type RiskIdentity struct {
	MachineToken string
	MachineType  string
	MachineCode  string
}

// Valid reports whether all three fingerprint fields are present. A partial
// identity is treated as an unofficial client, so callers must check this.
func (r *RiskIdentity) Valid() bool {
	return r != nil && r.MachineToken != "" && r.MachineType != "" && r.MachineCode != ""
}

// runtimeInfoOverride returns an explicitly configured helper path, if any.
// The server no longer depends on Qoder.app: the platform helper is embedded in
// runtime_embed.go and materialized to the user cache on demand.
func runtimeInfoOverride() string {
	p := strings.TrimSpace(os.Getenv("QODER_RUNTIME_INFO"))
	if p == "" {
		return ""
	}
	if info, err := os.Stat(p); err == nil && !info.IsDir() {
		return p
	}
	return ""
}

// riskIdentityTimeout bounds the helper invocation so a hung binary cannot
// stall a check-in.
var riskIdentityTimeout = 5 * time.Second

// readRiskIdentityExec runs the helper and parses its JSON. Split out so tests
// can substitute a fake executable.
func readRiskIdentityExec(ctx context.Context, exe string) *RiskIdentity {
	runCtx, cancel := context.WithTimeout(ctx, riskIdentityTimeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, exe)
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	line := out
	if i := strings.IndexByte(string(out), '\n'); i >= 0 {
		line = out[:i]
	}
	var payload struct {
		MachineToken string `json:"machineToken"`
		MachineType  string `json:"machineType"`
		MachineCode  string `json:"machineCode"`
	}
	if err := json.Unmarshal(line, &payload); err != nil {
		return nil
	}
	id := &RiskIdentity{
		MachineToken: strings.TrimSpace(payload.MachineToken),
		MachineType:  strings.TrimSpace(payload.MachineType),
		MachineCode:  strings.TrimSpace(payload.MachineCode),
	}
	if !id.Valid() {
		return nil
	}
	return id
}

// ReadRiskIdentity returns the genuine UMID device fingerprint. It first
// honors QODER_RUNTIME_INFO (custom helper), then falls back to the platform
// helper embedded in the Go binary. The embedded helper is the same native
// SGSDK bridge that Qoder's CLI/app ships; no Qoder.app installation is
// required on the server. Returns nil on unsupported platforms or if the
// helper cannot produce a valid payload.
func ReadRiskIdentity(ctx context.Context) *RiskIdentity {
	if exe := runtimeInfoOverride(); exe != "" {
		if id := readRiskIdentityExec(ctx, exe); id != nil {
			return id
		}
	}
	exe, err := materializeEmbeddedRuntimeInfo()
	if err != nil {
		return nil
	}
	return readRiskIdentityExec(ctx, exe)
}
