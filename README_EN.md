# Qoder-2API-Go

[简体中文](./README.md) | English

> A Go implementation of Qoder2API — bridging Qoder AI services into an OpenAI-compatible API.

Inspired by [fengyinxia/qoder2api](https://github.com/fengyinxia/qoder2api), this project rewrites the original Python bridge in pure Go, preserving all core capabilities while improving performance and deployment simplicity.

## Features

- **OpenAI API Compatible** — Supports `/v1/chat/completions` and `/v1/models` as a drop-in replacement for OpenAI clients.
- **Streaming Responses** — Full SSE streaming; appends a trailing usage chunk when `stream_options.include_usage: true` (including prompt, completion, cached, reasoning tokens, and actual billed credits).
- **Verbatim Parameter Passthrough** — Forwards `reasoning_effort`, `max_tokens`, `temperature`, etc. verbatim to the gateway without local clamping or remapping; upstream rejections are returned with their real status code and message.
- **Accurate Usage Accounting** — `/v1/chat/completions` returns real gateway token counts (`usage.prompt_tokens`, `completion_tokens`, `total_tokens`, `prompt_tokens_details.cached_tokens`, `completion_tokens_details.reasoning_tokens`) along with Qoder extension fields `credits` and `original_credits`.
- **Multimodal Input** — Supports image inputs.
- **Tool Calls** — Supports OpenAI-compatible function calling.
- **Dynamic Model Loading** — Automatically fetches available models from the upstream gateway.
- **Multi-Account Pool & Load Balancing** — Manages multiple Qoder accounts (China & Global regions configurable per account) with sticky rotation, round-robin, and least-in-flight strategies. Accounts below the remaining-credit threshold (default `20`, configurable in the panel) stop receiving new requests; exhausted accounts cool down until the next reset; upstream `401/403` responses trigger cooldown and automatic failover to other accounts. Supports `cn/`, `gl/`, and `auto/` model prefixes, and automatically migrates legacy single-PAT configs.
- **Web Admin Panel** — Clean UI with light/dark mode, password authentication, API key management, account pool (PAT import, batch parallel Qoder browser login, quota checks, weights, daily check-in, load-balancing rules), model browser, and request analytics (totals, success/error counts, token usage, actual billed credits & averages, billing-cycle tracking, UID+region merged quota stats, per-model breakdown, and 24-hour trends).
- **Request Logs** — Records request metadata only (timestamp, model, API key, streaming flag, token usage, credits, latency, status code, and truncated error summary — **never** conversation content). Supports filtering by account, model, key, and status with pagination and configurable retention.
- **Billing-Cycle Aware** — Reads subscription details from `/algo/api/v3/user/status` and OpenAPI quota endpoints (`expiresAt`, `nextResetAt`, `isQuotaExceeded`) so usage reflects the real billing cycle.
- **Single-Binary Deployment** — Compiles into a standalone binary with zero external runtime dependencies.

## Supported Models

| Display Name | Internal Key |
| ----------------- | -------------- |
| Qwen3.8-Max | `qmodel_38max` |
| Qwen3.8-Flash | `qfmodel` |
| Qwen3.7-Max | `qmodel_latest` |
| Qwen3.7-Plus | `qmodel` |
| Qwen3.7-Flash | `q37fmodel` |
| DeepSeek-V4-Pro | `dmodel` |
| DeepSeek-Flash | `dfmodel` |
| GLM-5.3 | `gmodel` |
| GLM-5.3-Flash | `gfmodel` |
| GLM-5.2 | `gm51model` |
| Kimi-K3 | `kmodel_latest` |
| Kimi-K2.8-Preview | `kmodel` |
| MiniMax-M3.1-Flash | `m31model` |
| Qwen4-Max-Preview (New) | Dynamically served by catalog |
| MiniMax-M2.7 | `mmodel` |

> The table above is the built-in fallback catalog (`catalog-v7`, 2026-10-07). Actual availability follows the live gateway catalog, which merges `chat`, `app`, and (for organization accounts) `byok_enterprise` / `byok_teams` scenes.
>
> **Enterprise / Team Models**: Organization models (`byok_enterprise`) are merged without overwriting active system models. Conflicting names are exposed with the `企业/` prefix (e.g. `企业/Qwen4-Max`), and team BYOK models (`byok_teams`) with `团队/`. In multi-account pools, `/v1/models` aggregates all visible models and routes chat requests to an account that owns the requested model, preserving `model_config.source` and `x-model-source`.
>
> **Image Input**: Some non-native multimodal models receive gateway-assisted vision handling, so vision support is not hardcoded in the table.

## Quick Start

### Option 1: Build & Run Directly

```bash
# Build
go build -o qoder2api .

# Run (listens on 0.0.0.0:10081 by default)
./qoder2api
```

> `SIGINT` (Ctrl+C) and `SIGTERM` trigger graceful shutdown: stops accepting new connections, drains in-flight requests, and flushes stats/logs to disk.

### Option 2: Docker

```bash
# Using docker-compose
docker-compose up -d

# Or build manually (optional VERSION build-arg is displayed on the login page)
docker build --build-arg VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo dev) -t qoder2api .
docker run -d -p 10081:10081 -v qoder2api-data:/app/data -e QODER_DATA_PATH=/app/data/data.json qoder2api
```

> Server deployment requires **no** Node.js, Qoder Desktop app, Qoder CLI, or external helpers: login, model listing, app-protocol chat, runtime auth fields, and check-in device info are all implemented natively in Go.

### Option 3: Prebuilt Binaries

Download the binary for your platform from [Releases](https://github.com/EchoPing07/Qoder-2API-Go/releases) and run it directly.

### Option 4: macOS Background Service (`launchd`)

`scripts/service.sh` registers a login-autostart `launchd` agent under `~/Library/LaunchAgents`:

```bash
scripts/service.sh install    # Write plist; builds binary from source if missing
scripts/service.sh start      # Start service and wait for /health
scripts/service.sh status     # Service status + health check
scripts/service.sh restart    # Reload plist and restart
scripts/service.sh stop       # Stop service (remains enabled on next login)
scripts/service.sh off        # Stop and disable autostart; `on` re-enables
scripts/service.sh logs       # Follow stderr logs
scripts/service.sh logs --out # Follow stdout logs
scripts/service.sh update     # Rebuild binary and restart
```

Override defaults with environment variables:

| Variable | Default | Description |
| ------- | -------- | ------ |
| `QODER_BIN` | `~/.local/bin/qoder2api` | Installed binary path |
| `QODER_DATA_DIR` | `~/.local/share/qoder2api` | Runtime directory (`data.json` & logs) |
| `QODER_LABEL` | `com.qoder2api.service` | `launchd` label |

> macOS only (`launchctl` / `codesign`). The default data path avoids macOS TCC-protected folders such as `~/Documents`.

## Configuration

### Environment Variables

| Variable | Default | Description |
| ------- | -------- | ------ |
| `QODER_HOST` | `0.0.0.0` | Listen host |
| `QODER_PORT` | `10081` | Listen port (overrides `data.json`) |
| `QODER_DATA_PATH` | `data.json` | Path to persistent data file |
| `QODER_ADMIN_PASSWORD` | `password` | Admin panel password (overrides `data.json`) |
| `QODER_SIGNATURE_SECRET` | built-in | Request signing secret |
| `QODER_CHAT_TIMEOUT_SECONDS` | `120` | Max seconds waiting for upstream response headers (`1–3600`); locks panel setting when set |
| `QODER_IDLE_TIMEOUT_SECONDS` | `300` | Max idle seconds during streaming (`1–3600`); locks panel setting when set |
| `QODER_MAX_CONCURRENCY` | `1` | Max concurrent upstream chat requests per account (excess queued locally) |
| `QODER_LOG_RETENTION_DAYS` | `90` | Request log retention in days (`1–3650`); locks panel setting when set |
| `QODER_LOG_MAX_ENTRIES` | `2000` | Max retained request log entries (`100–100000`); locks panel setting when set |
| `QODER_RUNTIME_INFO` | empty | Optional path to an external helper for check-in device info (defaults to built-in Go implementation) |
| `QODER_CORS_ORIGINS` | empty (panel setting) | Allowed CORS origins for `/v1/*` and `/health`: `*` or comma-separated exact origins (`http(s)://host[:port]`). Overrides and locks the panel CORS setting when set. Admin endpoints are excluded from CORS. |
| `QODER_PROTOCOL` | auto | Set `legacy` to force `/algo` transport for desktop accounts (requires restart) |

### Configuration File (`data.json`)

Auto-generated on first run and editable via the Web Admin Panel:

```json
{
  "host": "0.0.0.0",
  "port": 10081,
  "pat": "pt-xxxxxxxx",
  "password": "password",
  "chat_timeout_seconds": 120,
  "idle_timeout_seconds": 300,
  "log_retention_days": 90,
  "log_max_entries": 2000,
  "cors_enabled": false,
  "cors_origins": "",
  "api_keys": [
    {
      "id": "xxxxxxxx",
      "key": "sk-xxxxxxxxxxxxxxxx",
      "note": "default",
      "created_at": 1234567890
    }
  ]
}
```

Stats and logs are flushed to `data.json` every 30 seconds and on graceful shutdown.

## Health Check

`GET /health` (unauthenticated, suitable for container probes and load balancers):

```json
{
  "status": "ok",
  "has_pat": true,
  "chat_timeout_seconds": 120,
  "idle_timeout_seconds": 300
}
```

## Usage

### 1. Add Accounts (PAT or Qoder Browser Login)

Open `http://localhost:10081/admin` and sign in with the default password `password`.

> **Change the default password immediately** under Settings. Failed logins are rate-limited per client IP with exponential backoff; always put the service behind HTTPS when exposed publicly.

- **PAT Login**: Add one or more Qoder PATs under the **Accounts** tab and select the matching region (`cn` for `qoder.com.cn` or `global` for `qoder.sh`).
- **Qoder Browser Login (Desktop Accounts)**:
  1. Click **Qoder Login** on the Accounts page.
  2. Choose the region (`global` / `cn`) and number of links (`1–10` for parallel authorization), then open the generated link(s) in your browser. Batch mode supports copying all pending links at once and cancelling individual items.
  3. Once authorized, tokens are stored server-side only (never returned to the browser) and refreshed automatically in the background.

### 2. Create an API Key

Create a client API key under the **API Keys** tab.

### 3. Call the API

```bash
curl http://localhost:10081/v1/chat/completions \
  -H "Authorization: Bearer sk-xxxxxxxxxxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "Qwen3.8-Flash",
    "messages": [{"role": "user", "content": "Hello"}],
    "stream": true
  }'
```

### 4. List Models

```bash
curl http://localhost:10081/v1/models \
  -H "Authorization: Bearer sk-xxxxxxxxxxxxxxxx"
```

### 4.1 Load Balancing & Region Prefixes

Configure load balancing in **Accounts → Load Balancing**:

| Strategy | Behavior |
| ------ | ------ |
| **Sticky Rotation** (default) | Reuses the same account up to the sticky count (default `30`), then rotates to the next account. |
| **Round Robin** | Rotates to the next account on every request. |
| **Least In-Flight** | Picks the account with the fewest active requests. |

Optional model prefixes for explicit region routing (stripped before forwarding; stats aggregate by bare model name):

| Prefix | Target Region |
| ------ | ------ |
| `cn/<model>` | China accounts only (`qoder.com.cn`) |
| `gl/<model>` or `global/<model>` | Global accounts only (`qoder.sh`) |
| `auto/<model>` | Automatic selection across China & Global |
| *(no prefix)* | China first, falls back across regions if none available |

### 4.2 Daily Check-in

Enable per-account auto check-in and schedule times on the Accounts page (global default `10:15`, server local time; Docker image defaults to `TZ=Asia/Shanghai`), or trigger check-in manually.

- **Result States**: `success` (credits claimed), `already` (already checked in today), `skipped` (no active check-in campaign today), or `error` (retried after 30 minutes within the same day).
- **Device Info & Network**: Check-in device info is handled natively in Go (cached 12 hours per account, overridable via `QODER_RUNTIME_INFO`) without requiring Qoder Desktop or Node. If the upstream endpoint is unreachable, check-in degrades gracefully and still runs the standard flow.

### 5. Reasoning Effort & Verbatim Passthrough

Parameters are forwarded verbatim to the upstream gateway:

- `reasoning_effort` / `reasoning.effort`: written verbatim to `parameters.reasoning_effort`. Passing `"none"` also sets `parameters.max_thinking_tokens = 0` (unless explicitly provided) and `is_reasoning = false`.
- `max_tokens` / `max_completion_tokens`: forwarded as-is; catalog defaults apply only when omitted.
- `temperature`, `top_p`, `stop`, `seed`, `response_format`, `logit_bias`, `presence_penalty`, `frequency_penalty`, `n=1`: forwarded verbatim (`n != 1` or invalid types return local `400`).
- `stream_options.include_usage`: sends the trailing usage chunk in SSE streams only when explicitly `true`.

## API Endpoints

| Endpoint | Method | Description |
| ------ | ------ | ------ |
| `/v1/chat/completions` | POST | OpenAI-compatible chat completions |
| `/v1/models` | GET | List available models |
| `/health` | GET | Health check (no auth) |
| `/admin` | GET | Web Admin Panel |
| `/admin/api/login` | POST | Admin login |
| `/admin/api/keys` | GET/POST/DELETE | Manage API keys |
| `/admin/api/pat` | GET/POST | Legacy PAT management (synced with account pool) |
| `/admin/api/accounts` | GET/POST/DELETE | Manage account pool (PAT or desktop credentials) |
| `/admin/api/accounts/login/start` | POST | Start Qoder browser device login |
| `/admin/api/accounts/login/poll` | GET | Poll login status |
| `/admin/api/accounts/login/cancel` | POST | Cancel pending login |
| `/admin/api/accounts/switch` | POST | Switch active account |
| `/admin/api/accounts/note` | POST | Update account note |
| `/admin/api/accounts/weight` | POST | Set account weight (`1–100`) |
| `/admin/api/accounts/checkin` | POST | Trigger immediate check-in |
| `/admin/api/accounts/checkin-setting` | POST | Configure auto check-in toggle and time |
| `/admin/api/accounts/check` | POST | Probe real account quota |
| `/admin/api/accounts/auto` | GET/POST | Configure load balancing & failover |
| `/admin/api/models` | GET | List models for admin panel |
| `/admin/api/stats` | GET | Usage statistics & billing-cycle info |
| `/admin/api/logs` | GET | Filtered & paginated request logs |
| `/admin/api/config` | GET/POST | Server configuration |
| `/admin/api/password` | POST | Change admin password |

## Quota & Billing Cycle

The admin panel reads authoritative account-level quota from Qoder's OpenAPI quota endpoint (`userQuota`, `addOnQuota`, `orgResourcePackage`, `expiresAt`, `isQuotaExceeded`) and combines it with service-local billed credit tracking (`credits`, `cycle_credits`, `billed_requests`, `avg_credits`) so you can distinguish total account usage from usage generated by this bridge.

## Security & Privacy

Designed for private/LAN use. **Change the default password and deploy behind HTTPS before exposing publicly.**

- **Privacy by Default**: Conversation prompts and responses are **never** written to request logs or `data.json`; only request metadata and truncated error summaries (max 500 chars) are stored. Account tokens remain server-side and are never sent to the browser.
- **HTTP Timeouts & Body Limits**: `ReadHeaderTimeout=10s`, `IdleTimeout=120s`, streaming idle timeout (default 5 min), 10 MiB limit on `/v1/chat/completions`, and 64 KiB limit on admin APIs.
- **Rate Limiting & Constant-Time Auth**: Per-IP exponential backoff (`429` + `Retry-After`) on failed admin logins; `crypto/subtle` constant-time checks for API keys and admin passwords.
- **Cookie & XSS Hardening**: `HttpOnly` + `SameSite=Lax` cookies with automatic `Secure` under HTTPS / `X-Forwarded-Proto: https`; safe DOM rendering without inline event injection.
- **Graceful Shutdown**: Drains active requests (up to 15s) and persists state cleanly on `SIGINT`/`SIGTERM`.

## Project Structure

```text
Qoder-2API-Go/
├── main.go              # Entry point
├── auth/                # Authentication & token management
├── bridge/              # Upstream API bridge & check-in
├── models/              # Dynamic model catalog
├── store/               # Thread-safe JSON persistence
├── transform/           # OpenAI <-> Qoder payload/SSE transform
├── admin/               # Admin HTTP APIs
├── web/                 # Embedded Web Admin UI
├── logs/                # Request metadata logging
├── stats/               # Usage & billing-cycle statistics
├── scripts/             # Operations scripts (macOS launchd)
├── docs/                # Protocol & model matrix docs
├── Dockerfile
├── docker-compose.yaml
└── .github/workflows/
```

## Development

```bash
git clone https://github.com/EchoPing07/Qoder-2API-Go.git
cd Qoder-2API-Go

# Run tests
go test ./...

# Build
go build -o qoder2api .

# Cross-compile
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o qoder2api-linux-arm64 .
```

## Contributing

Pull requests are welcome. Please keep each PR focused on a single change, ensure `go build ./...`, `go vet ./...`, `go test ./...`, and `gofmt -l .` pass, avoid committing secrets or local data files (`data.json`, `probe/`, logs), and clearly state what was verified versus unverified.

## License

Released under the [MIT License](./LICENSE).

## Disclaimer

This project is intended for educational and research purposes only.

1. This project is **not affiliated with Qoder** or its affiliates. All trademarks belong to their respective owners.
2. Do not use this project for commercial or unlawful purposes; comply with applicable local laws and regulations.
3. The maintainers are not responsible for any direct or indirect damages, including data loss, service interruption, or account suspension.
4. You assume all risks associated with using this software.
5. Please respect the service provider's terms of service and do not use this project to bypass billing, rate limits, or abuse upstream services.
