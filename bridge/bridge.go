// Package bridge implements the OpenAI-compatible API bridge with session
// management and streaming/sync forwarding for a single Qoder PAT.
package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"qoder2api/auth"
	"qoder2api/models"

	"github.com/google/uuid"
)

// chatMaxBodyBytes caps the /v1/chat/completions request body to bound memory
// use against oversized payloads (DoS hardening).
const chatMaxBodyBytes = 10 << 20 // 10 MiB

// marshalNoEscape serializes v to compact JSON without HTML escaping.
func marshalNoEscape(v interface{}) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// --- OpenAiBridge ---

// OpenAiBridge manages a single PAT's session and forwards chat requests.
type OpenAiBridge struct {
	Region *auth.RegionConfig
	pat    string

	// authMode is "pat" (the historical flow) or "desktop". Desktop accounts
	// already hold a Qoder access token (dt-…); it is used directly as the
	// COSY security token, so there is no PAT→jobToken exchange.
	authMode           string
	desktopUID         string
	desktopName        string
	desktopUserType    string
	desktopExpireMs    int64
	desktopEmail       string
	desktopOrgID       string
	desktopOrgName     string
	desktopRefreshHook func(accessToken, refreshToken string, expiresAtMs, refreshExpiresAtMs int64)

	// label identifies the owning pooled account for log lines ("备注(区域)" or
	// a masked PAT). Stored atomically because SetLabel may run again when the
	// account is renamed while chat goroutines are reading it.
	label atomic.Value // string

	machineID    string
	machineToken string
	machineType  string

	mu            sync.Mutex // guards sess/identity/tokens/expiry/template
	refreshMu     sync.Mutex // serializes renewal network calls
	sess          *auth.SessionContext
	identity      *auth.AuthIdentity
	refreshToken  string
	securityOauth string
	expireTimeMs  int64
	refreshedAtMs int64
	bootstrapped  atomic.Bool
	appAuthReady  atomic.Bool

	catalogMu    sync.Mutex
	catalog      *models.ModelCatalog
	catalogTs    float64
	catalogInflt bool // single-flight: a fetch is already in progress

	// account caches the /user/status result: the real subscription tier
	// (which jobToken does not report) and the billing-cycle boundary.
	accountMu sync.Mutex
	account   *auth.AccountStatus
	accountTs float64

	// OpenAPI bearer cache, used only for regions that reject the COSY token
	// on the quota endpoint (global). Guarded by openAPIMu.
	openAPIMu      sync.Mutex
	openAPIToken   string
	openAPIRefresh string
	openAPIExpMs   int64

	// chatSlots bounds concurrent upstream chat requests per PAT. Exceeding
	// the gateway's per-account admission window yields business code 10605
	// ("gateway busy") over HTTP 401/403, so we queue locally instead.
	chatSlots chan struct{}
	// inFlight counts chat requests currently holding a chatSlots token. The
	// router reads it to spread load (least-inflight / saturation avoidance).
	inFlight atomic.Int32
}

// InFlight returns the number of chat requests currently occupying an upstream
// slot on this account.
func (b *OpenAiBridge) InFlight() int {
	if b == nil {
		return 0
	}
	return int(b.inFlight.Load())
}

// Capacity returns the per-account upstream concurrency limit.
func (b *OpenAiBridge) Capacity() int {
	if b == nil {
		return 0
	}
	return cap(b.chatSlots)
}

// NewOpenAiBridge creates a new bridge for the given PAT.
func NewOpenAiBridge(pat string, region *auth.RegionConfig) *OpenAiBridge {
	if region == nil {
		region = auth.CN
	}
	machineID := uuid.New().String()
	rawToken := (uuid.New().String() + uuid.New().String())
	if len(rawToken) > 50 {
		rawToken = rawToken[:50]
	}
	machineToken := rawToken
	machineType := uuid.New().String()
	if len(machineType) > 18 {
		machineType = machineType[:18]
	}
	b := &OpenAiBridge{
		Region:       region,
		pat:          pat,
		machineID:    machineID,
		machineToken: machineToken,
		machineType:  machineType,
		chatSlots:    make(chan struct{}, maxUpstreamConcurrency()),
	}
	b.label.Store("pt-****(" + region.Name + ")")
	return b
}

// SetLabel sets the human-facing account label used in log lines. Safe to call
// after the bridge started serving (a note edit re-labels it in place).
func (b *OpenAiBridge) SetLabel(label string) {
	if b == nil || label == "" {
		return
	}
	b.label.Store(label)
}

// Label returns the account label for logging.
func (b *OpenAiBridge) Label() string {
	if b == nil {
		return ""
	}
	if s, _ := b.label.Load().(string); s != "" {
		return s
	}
	return "pt-****(" + b.Region.Name + ")"
}

// NewOpenAiBridgeWithConcurrency behaves like NewOpenAiBridge but sizes the
// per-account upstream concurrency window from n (panel value). n < 1 falls
// back to the env/default. The swap happens before the bridge is published,
// so it is race-free.
func NewOpenAiBridgeWithConcurrency(pat string, region *auth.RegionConfig, n int) *OpenAiBridge {
	b := NewOpenAiBridge(pat, region)
	if n >= 1 {
		b.chatSlots = make(chan struct{}, n)
	}
	return b
}

// NewOpenAiBridgeWithDesktopToken creates a bridge for a Qoder desktop/CLI
// login. accessToken is a dt-… access token returned by the official device
// flow; it is used directly as the COSY security_oauth_token. No PAT→jobToken
// exchange is involved. machineID must be the stable device id that was used
// for the login; the CLI's COSY requests use that id as the machine token with
// machine type "5".
func NewOpenAiBridgeWithDesktopToken(accessToken, refreshToken, uid, name, userType, machineID, email, orgID, orgName string, expiresAtMs int64, region *auth.RegionConfig, n int) *OpenAiBridge {
	b := NewOpenAiBridge(accessToken, region)
	if n >= 1 {
		b.chatSlots = make(chan struct{}, n)
	}
	b.authMode = "desktop"
	b.desktopUID = uid
	b.desktopName = name
	b.desktopExpireMs = expiresAtMs
	if name == "" {
		name = uid
	}
	b.desktopUserType = userType
	b.refreshToken = refreshToken
	if email != "" || orgID != "" || orgName != "" {
		b.desktopEmail = email
		b.desktopOrgID = orgID
		b.desktopOrgName = orgName
	}
	if machineID != "" {
		b.machineID = machineID
		b.machineToken = machineID
		b.machineType = "5"
	}
	b.label.Store(name + "(" + region.Name + ")")
	return b
}

// SetDesktopRefreshHook installs a persistence callback invoked after a
// successful device-token refresh. The account store uses it to persist the
// rotated access/refresh pair; a failure to persist must not break the
// in-memory session.
func (b *OpenAiBridge) SetDesktopRefreshHook(fn func(accessToken, refreshToken string, expiresAtMs, refreshExpiresAtMs int64)) {
	b.mu.Lock()
	b.desktopRefreshHook = fn
	b.mu.Unlock()
}

// App protocol constants observed in Qoder.app 0.6.11 (worker
// 1.1.112-hotfix.6). The auth WASM and signer are unchanged from 0.6.7; the
// desktop worker uses api.qoder.sh with these Cosy headers and an X-Qoder-Region
// routing header. Keep this in one place for the next app update.
const appProtocolVersion = "1.1.112-hotfix.6"

// useAppProtocol reports whether this bridge should use the desktop app
// transport. Desktop accounts use it by default; PAT accounts keep the legacy
// transport because their job token needs the app runtime-auth fields rather
// than the legacy COSY identity.
func (b *OpenAiBridge) useAppProtocol() bool {
	if b.Region == nil || b.Region.AppChatBase == "" || strings.EqualFold(strings.TrimSpace(os.Getenv("QODER_PROTOCOL")), "legacy") {
		return false
	}
	return b.authMode == "desktop" || b.appAuthReady.Load()
}

// SetOrganizationID supplies the Qoder organization id used by the app
// transport's Cosy-Organization-Id header. Desktop accounts set it in the
// constructor; PAT accounts get it from the store after login/profile lookup.
func (b *OpenAiBridge) SetOrganizationID(id string) {
	if b == nil {
		return
	}
	b.desktopOrgID = strings.TrimSpace(id)
}

// appProtocolHeaders are the app-only headers from Qoder 0.6.11 that are not
// emitted by the legacy Go COSY client. They override the legacy defaults in
// OpenStreamLines/CallGetWithHeaders.
func (b *OpenAiBridge) appProtocolHeaders() map[string]string {
	h := map[string]string{
		"cosy-clienttype":       "5",
		"cosy-version":          appProtocolVersion,
		"cosy-business-product": "cli",
		"cosy-business-type":    "agent",
		"cosy-scene":            "assistant",
		"cosy-data-policy":      "agree",
		"login-version":         "v2",
	}
	if b.desktopOrgID != "" {
		h["cosy-organization-id"] = b.desktopOrgID
	}
	// api.qoder.sh serves multiple regions; the app maps global to 2. The CN
	// gateway.qoder.com.cn origin selects its region without this header.
	if b.Region.Name == "global" {
		h["x-qoder-region"] = "2"
	}
	return h
}

// maxUpstreamConcurrency returns the per-PAT limit on concurrent upstream
// chat requests. The Qoder gateway enforces a strict per-account admission
// window per model and rejects excess requests with business code 10605
// (delivered over HTTP 401/403), so requests are queued locally by default
// instead of tripping the gateway limiter. Override via QODER_MAX_CONCURRENCY.
// MaxConcurrencyFromEnv reports the QODER_MAX_CONCURRENCY override (1 when
// unset or invalid). The panel's per-account concurrency value takes
// precedence when set; this is the fallback.
func MaxConcurrencyFromEnv() int {
	return maxUpstreamConcurrency()
}

func maxUpstreamConcurrency() int {
	if v := os.Getenv("QODER_MAX_CONCURRENCY"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 32 {
			return n
		}
		log.Printf("[bridge] WARN invalid QODER_MAX_CONCURRENCY=%q; using 1", v)
	}
	return 1
}

// busyFallbackBackoff is used when a 10605 rejection carries no usable
// retryAfterSeconds (or an implausible one). A package var so tests can
// shorten the wait.
var busyFallbackBackoff = 2 * time.Second

// openStreamAsync opens the SSE stream with auth retry (refresh once on 401
// before any content is produced) and busy back-off (gateway queue/
// concurrency rejections, code 10605, are retried once after the server-
// suggested delay instead of triggering a pointless token refresh).
func (b *OpenAiBridge) openStreamAsync(ctx context.Context, url string, jsonBody []byte, extraHeaders map[string]string, callback func(line string) error) error {
	for attempt := 1; ; attempt++ {
		sess := b.currentSess()
		produced := false
		err := auth.OpenStreamLines(ctx, sess, url, jsonBody, extraHeaders, func(line string) error {
			produced = true
			return callback(line)
		})
		if err == nil {
			return nil
		}
		var authErr *auth.AuthError
		if errors.As(err, &authErr) {
			if produced || attempt >= 2 {
				return err
			}
			log.Printf("[bridge] auth error before any content (%v); refreshing and retrying once", err)
			if refreshErr := b.forceRefresh(ctx); refreshErr != nil {
				log.Printf("[bridge] reactive refresh failed: %v", refreshErr)
				return err
			}
			continue
		}
		var busyErr *auth.BusyError
		if errors.As(err, &busyErr) {
			if produced || attempt >= 2 {
				return err
			}
			wait := busyErr.RetryAfter
			if wait <= 0 || wait > 10*time.Second {
				wait = busyFallbackBackoff
			}
			log.Printf("[bridge] gateway busy (%s); backing off %s then retrying once", busyErr.Code, wait)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
			continue
		}
		return err
	}
}

func sortStrings(s []string) {
	sort.Strings(s)
}

// truncateRunes caps s to at most n runes, never splitting a multi-byte
// UTF-8 sequence (a byte slice like prompt[:30] can produce invalid UTF-8
// for CJK input, which the gateway sees as U+FFFD replacement characters).
func truncateRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
