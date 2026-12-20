# Qoder 0.6.7 桌面协议与 Qoder-2API-Go 适配报告

分析日期：2026-12-21（Asia/Shanghai）  
本机应用：`/Applications/Qoder.app`，`CFBundleShortVersionString = 0.6.7`，构建号 `99684241`，提交 `d35d3dde3267a4dd6b197142e2131d2f022e4c6c`。  
分析对象还包括应用安装包内置的 `@qoder-ai/qoder-agent-sdk`（包版本 `1.0.62-alpha.30`）与其 worker 常量 `1.1.107-hotfix.5`，以及本机已登录的 Qoder CLI `qodercli 1.1.47`。CLI 只用于取得真实网络样本和已有登录状态；协议结论以实际请求为准。

> 本报告只记录接口、字段和脱敏样本。访问令牌、刷新令牌、完整 machine token、Cookie 和 API Key 不在仓库中。抓包文件在 `probe/`（已被 `.gitignore` 忽略）。

## 0. 版本更新复核（2026-12-21）

用户随后把本机 Qoder.app 从 0.6.7 更新到 **0.6.11**（构建 `103925002`，提交 `129ce44bd8d15f038b50eeb23099e0a98e9921db`，内置 SDK `1.0.63-alpha.8`）；Qoder CLI 仍为 1.1.47。复核结果：

- 桌面登录相关的 `/device/selectAccounts`、`/api/v1/deviceToken/poll`、`/api/v1/me/jobToken`、`/api/v1/jobToken/exchange` 仍存在。
- 内置 worker 仍使用 `api.qoder.sh/qsvr` / `gateway.qoder.com.cn/qsvr`、`withWasmSigning` 和 `/api/v1/deviceToken/poll`。
- 代理不依赖 Qoder.app 的可执行文件或版本号；它只调用上游 HTTP API。更新后当前账号仍可列出 82 个模型并正常聊天，PAT 账号也仍可用。
- 因此本次不需要改代理协议代码。若后续上游关闭旧 `/algo` 接口或更改设备登录 client_id，再按第 7 节的 qsvr/更新流程跟进。

## 1. 结论摘要

**可以适配，但不是把 App 的 token 粘贴进 PAT 字段就能用。** 当前 Qoder-2API-Go 只有 PAT → jobToken 一条登录路径；Qoder 0.6.7 桌面登录返回的是设备访问令牌（`dt-…`）。不过，实测表明这个 `dt-…` 令牌可以直接作为 COSY 的 `security_oauth_token` 使用，现有 `/algo/api/v2/...` 网关接口仍然接受它。

因此实际落地选择是：

- **保留 PAT 模式不动**，新增一个独立的 `desktop` 认证模式。
- 桌面模式下把 `dt-…` 访问令牌直接放进现有 COSY 会话，不再调用 PAT 的 jobToken 交换。
- 现有模型目录、OpenAI 请求转换、SSE 转换、账号池和 failover 都可以复用。
- 当前聊天走的是旧式 `/algo/api/v2/service/pro/sse/agent_chat_generation`，**没有**使用 SDK worker 的 qsvr 接口，也不需要实现 qsvr 的 WASM 请求签名/解密。
- App 0.6.7 的 SDK worker 确实存在一条更新的 qsvr + WASM 签名链路；它记录在第 7 节，作为上游未来迁移时的参考，不是当前可用链路的必要条件。

完整验证结果：

- 真实账号（Teams/Alibaba）通过桌面访问令牌完成模型列表、流式与非流式对话。
- 目录中 **82 个可寻址模型全部通过**：18 个 `byok_enterprise`（企业专属，`mode-*`）+ 64 个 `byok_teams`（团队 BYOK，使用 `团队/` 前缀暴露）。详见 `docs/qoder-desktop-model-matrix.md`。
- 测试没有使用 PAT，账号余额/额度接口也使用同一访问令牌查询成功。

## 2. 登录协议

### 2.1 官方设备登录

Qoder CLI `qoder login` 实际打印的授权 URL 形态：

```text
https://qoder.com/device/selectAccounts
  ?challenge=<PKCE S256 challenge>
  &challenge_method=S256
  &nonce=<随机 nonce>
  &machine_id=<稳定设备 ID>
  &client_id=e883ade2-e6e3-4d6d-adf7-f92ceff5fdcb
```

- 全局（`qoder.sh`）网页入口是 `https://qoder.com`；国内入口是 `https://qoder.cn`。
- 生产环境客户端 ID（从应用 0.6.7 的 SDK/CLI 常量得到，属于公开 OAuth client id，不是 secret）：`e883ade2-e6e3-4d6d-adf7-f92ceff5fdcb`。SDK 在 `env == "prod"` 时无论区域都选择它，区域由网页域名区分。SDK 里另一个值 `e93fe488-5778-4c35-a6fc-0f54ed7b3139` 用于非生产环境（test/daily），不要当 CN 生产 client。
- 本地生成 43–85 字节 PKCE verifier，对其做 SHA-256 后 Base64URL（无 padding）得到 challenge；随机 UUID 作为 nonce。
- 设备 ID 来自稳定的 machine_id 文件；如果把该 URL 展示给用户，登录页面负责账号选择/SSO 授权，服务端不接触密码。
- CLI 的 `sourceType` 参数在本次 URL 中未出现；Qoder 桌面 App 的登录代码还会附带 `sourceType=Qoder`。保留 `client_id`/`machine_id`/PKCE 参数是兼容性关键。

轮询接口（OpenAPI 域名）：

```text
GET /api/v1/deviceToken/poll?nonce=...&verifier=...&challenge_method=S256
```

- 尚未授权时常见响应是 404 或 pending；Qoder CLI 会间隔重试，最长 5 分钟。
- 授权完成后返回 `token`（access token）和 `refresh_token`。本机 CLI 的实际令牌前缀分别是 `dt-`、`drt-`。
- 我们的实现见 `auth/desktop.go`：`BeginDeviceLogin` 生成授权 URL，`PollDeviceLogin` 轮询，`RefreshDesktopToken` 刷新；管理面板通过 `/admin/api/accounts/login/start|poll|cancel` 驱动，令牌只在服务端保存。

**实机状态**：完整流程已实测。通过管理接口创建登录，浏览器打开 Qoder 授权页并由用户点击允许，后台轮询成功取到新的 `dt-…` 令牌，账号池按 UID 更新，没有产生重复账号；随后 `/v1/models` 和聊天均正常。`qoder login` 的授权 URL 此前也已单独捕获过。

### 2.2 访问令牌的用途

用现有桌面访问令牌实测：

| 接口 | 结果 |
| --- | --- |
| `GET /api/v1/userinfo`（OpenAPI，`Authorization: Bearer dt-…`） | 返回 id/name/nick_name/email/org 等身份字段；账号池展示 `nick_name` 与 email |
| 同一个 userinfo，Bearer 换成 PAT 换出的 `jt-…` | 同样能返回 `nick_name` 与 email；PAT 账号的昵称/资料补全走这条路径（PAT 本身直接当 Bearer 会 401） |
| `GET /api/v3/user/status`（`Authorization: Bearer dt-…`） | 返回 `userType=teams`、`plan=PLAN_TIER_TEAM`、`orgName=Alibaba` 等 |
| `GET /algo/api/v2/model/list?Encode=1`（COSY） | 200，返回 13 个 scene |
| `POST /algo/api/v2/service/pro/sse/agent_chat_generation?...`（COSY） | 200，正常 SSE 输出 |

全局区域实测 `/api/v1/me/jobToken` 返回 404；访问令牌本身就能进入 COSY。Qoder CLI 1.1.47 的凭据 JSON 里 `security_oauth_token` 与 `access_token` 也是同一个 `dt-…` 值。于是桌面模式不需要额外换取 jobToken。

**刷新**：`POST /api/v1/deviceToken/refresh`，body `{"refresh_token":"drt-…"}`，返回新的 access/refresh token。测试时把账号的 `token_expires_at_ms` 强制置为已过期，下一次对话成功触发刷新，`probe/data-test.json` 中写入了新的 `dt-…`/`drt-…` 和新的过期时间；随后把同一对令牌同步回 Qoder CLI 的凭据库，`qoder --list-models` 仍可正常登录。说明刷新端点、单飞刷新和持久化路径均已实机验证。两次测试令牌的原始值未写入仓库。

## 3. COSY 签名

### 3.1 Bearer 结构

实际请求头：

```text
Authorization: Bearer COSY.<payloadBase64>.<md5Signature>
Cosy-User: <uid>
Cosy-Key: <base64 RSA-encrypted 16-byte key>
Cosy-Date: <unix seconds>
Cosy-ClientType: 5
Cosy-Version: <client version>
Cosy-MachineID / Cosy-MachineToken / Cosy-MachineType: <设备字段>
Login-Version: v2
```

`payloadBase64` 解码后的外层字段：

```json
{"version":"v1","requestId":"…","info":"<AES-128-CBC ciphertext base64>","cosyVersion":"0.1.43","ideVersion":""}
```

`info` 解密后是账号身份 JSON。本仓库的字段为：

```json
{"name":"…","aid":"…","uid":"…","yx_uid":"","organization_id":"…","organization_name":"…","user_type":"…","security_oauth_token":"dt-…","refresh_token":"drt-…"}
```

Qoder 应用壳层使用另一组字段（`uid/aid/name/email/security_oauth_token`，`cosyVersion=1.0.0`）；实测两种形状都能被网关接受。`security_oauth_token` 在桌面模式下就是 `dt-…`。

加密与签名步骤（`auth/auth.go`、`auth/desktop.go` 已复用）：

1. 生成随机 16 字节临时 key（实现中取 UUID 前 16 个 ASCII 字节）。
2. 用网关 RSA 公钥 PKCS#1 v1.5 加密临时 key，Base64 后作为 `Cosy-Key`。
3. 用临时 key 对身份 JSON 做 AES-128-CBC 加密（实现采用 PKCS#7 padding，IV 等于 key），Base64 后作为 `info`。
4. 构造 payload JSON，Base64 为标准 Base64，得到 `payloadB64`。
5. `signature = MD5(payloadB64 + "\n" + Cosy-Key + "\n" + Cosy-Date + "\n" + body + "\n" + pathWithoutAlgo)`，小写 hex。
6. `Authorization = "Bearer COSY." + payloadB64 + "." + signature`。

`pathWithoutAlgo` 是 URL path 去掉 `/algo` 前缀；query 不参与签名。`body` 是实际发送的（`Encode=1` 时已经编码后的）字符串。

### 3.2 旧式签名头

PAT 登录、jobToken 交换、用户状态等接口还使用过：

```text
date: <HTTP-date>
signature: md5("cosy&" + secret + "&" + date)
appcode: cosy
cosy-version: … / cosy-clienttype: …
```

本次桌面聊天没有用到这条旧签名链，但该实现与现有 PAT 模式兼容，保持不变。

### 3.3 实测头差异

CLI 1.1.47 的模型列表/聊天请求还带有：

- `Cosy-Organization-Id`
- `Cosy-Organization-Tags`
- `Cosy-Scene: assistant`
- `Cosy-Business-Product: cli`
- `Cosy-Business-Type: agent`
- `Cosy-ClientIp`
- `Cosy-Data-Policy`
- `Cosy-MachineOS`

本仓库当前实现只发送其中较基础的字段，且 `cosy-version` 仍是 `0.1.43`（CLI 为 `1.1.47`，桌面应用壳层为 `1.0.0`）。用真实 `dt-…` 令牌实测，这个精简头集合 + COSY Bearer 已经能成功访问模型列表和聊天。也就是说这些额外头不是当前旧网关路径的硬性门槛。

### 3.4 角色与来源字段

模型目录中每个模型都带有 `source`，聊天时 `model_config.source` 必须和目录一致，否则网关可能不报错而用默认系统模型回答：

- 企业专属模型：`source=organization`，key 形如 `mode-…`。
- 团队 BYOK 模型：`source=byokTeams`，key 是 UUID。

`models` 包已修正：

- 继续合并 `chat`、`app`、`byok_enterprise`。
- 新增 `byok_teams`，统一以 `团队/<display_name>` 暴露；同名条目用 key 后 6 位加 `#xxxxxx` 后缀消除歧义。
- 请求时原样回传目录中的 `source`。

## 4. 模型目录实测

`GET /algo/api/v2/model/list?Encode=1` 在测试账号下返回 13 个 scene，关键计数：

| scene | 数量 | 说明 |
| --- | ---: | --- |
| `chat` / `app` / `assistant` / `inline` / `quest` | 0 | 该账号当前系统模型为空 |
| `qwork` / `qwake` | 1 | `safety` / Enterprise |
| `byok_enterprise` | 18 | 企业专属 mode 模型 |
| `byok_teams` | 64 | 团队 BYOK 模型 |
| `byok_enterprise_multimodal` | 0 | — |

`qoder --list-models` 只展示 18 个企业专属 `mode-…` 模型；团队 BYOK 的 64 条在原始目录里存在且可以直接聊天，测试时通过 `团队/` 前缀全部暴露并验证。

## 5. 聊天请求与响应

实际端点：

```text
POST /algo/api/v2/service/pro/sse/agent_chat_generation
  ?FetchKeys=llm_model_result&AgentId=agent_common&Encode=1
```

`Encode=1` 时 body 是 Qoder 自定义 Base64：

- 字符表：`_doRTgHZBKcGVjlvpC,@aFSx#DPuNJme&i*MzLOEn)sUrthbf%Y^w.(kIQyXqWA!`
- 标准 Base64 结果的最后 1/3 移到最前，再按字符表替换；padding `=` 映射为 `$`。

解出后的关键字段（CLI 样本）：

```json
{
  "request_id": "…",
  "request_set_id": "…",
  "chat_record_id": "…",
  "session_id": "…",
  "stream": true,
  "chat_task": "FREE_INPUT",
  "chat_context": {"text": "…", "extra": {"modelConfig": {"key": "mode-…", "is_reasoning": false}}},
  "source": 1,
  "version": "3",
  "agent_id": "agent_common",
  "task_id": "common",
  "session_type": "qodercli",
  "aliyun_user_type": "teams",
  "model_config": {"key": "mode-…", "display_name": "Qwen3.8-Flash", "source": "organization", "is_vl": true, "is_reasoning": false},
  "messages": [...],
  "parameters": {"reasoning_effort": "none", "enable_thinking": false, "max_tokens": 32000},
  "business": {"product": "cli", "version": "1.1.47", "type": "agent", "stage": "start"}
}
```

现有 Go 请求模板虽然字段更少（没有 `display_name`、`model`、`format` 等），但实测兼容当前网关。响应是 SSE，`data: {...}` 帧中给出 reasoning/content delta，最终 usage 帧带 `credits`、`original_credits`；`[DONE]` 结束。

## 6. 设备指纹

本机 `umid/runtime-info` 输出示例：

```json
{"machineToken":"P1gA…","machineType":"e09010b691f43921cc","machineCode":"0f7a6c03000dc8f753","vmInfo":{"isVm":false,"brand":"None","percentage":0,"vmTypeCode":91}}
```

- `machineToken` 是原生 SGSDK 产生的真实设备令牌，`machineType` 由同一个 helper 返回，不能随意伪造。
- machine_id 会持久化，CLI 的登录 URL 和聊天 COSY 头都带同一个 ID。
- CLI 聊天请求中实际观察到 `Cosy-MachineId=<machine_id>`、`Cosy-MachineToken=<machine_id>`、`Cosy-MachineType=5`；用户状态接口则使用真实的 SGSDK `machineToken`/`machineType`。
- 本仓库聊天链路复用了 CLI 的 machine_id 和设备字段，模型列表、聊天、账号状态查询均成功；`runtime-info` 仍保留给签到等对设备头更敏感的接口。
- 桌面登录的 `machine_id` 由本地生成并随账号持久化，后续聊天使用同一个 ID。没有把随机值伪装成 SGSDK 的 machineToken。

## 7. App 0.6.7 工作进程中的 qsvr/WASM 链路

这一节来自安装包静态分析，当前 Go 适配没有使用；用于上游迁移时定位。

- SDK worker 的网关基准：
  - global：`https://api.qoder.sh/qsvr`
  - cn：`https://gateway.qoder.com.cn/qsvr`
  - OpenAPI：global `https://api.qoder.sh`，cn `https://gateway.qoder.com.cn`
- 模型目录与推理端点通过 `/jarv/api/v1/endpoints/public/encoded` 等发现接口获取；推理请求发往名为 `inference` 的端点，POST 根路径 `/`，使用 SSE。
- 请求会标记 `withWasmSigning` / `withWasmInferSigningMeta`，由 `qoder_auth_wasm_bg.wasm` 的 `QoderContext.prepareRequest` / `prepareInferRequest` 生成 URL、头部和请求体；响应可能由 `decrypt_server_response` 解密。
- 安装包内 worker 的运行时常量是 `1.1.107-hotfix.5`；它与本机 CLI 1.1.47 的 `/algo` 路径不同，但当前真实账号的 `/algo` 路径仍可用。
- WASM 模块可从 worker 的 `runtime.module.probe` 逐字节取出（本次提取的静态样本约为 298 KB），签名模块的导出包括 `qodercontext_prepareRequest`、`qodercontext_prepareInferRequest`、`decrypt_server_response` 等。

如果未来 Qoder 关闭 `/algo` 兼容接口，需要追加一个 qsvr bridge 并复用同一个签名/加密模块；在此之前，现有实现优先保证兼容和可维护性，不引入冗余的 WASM 依赖。

## 8. 适配改动

本次在 Qoder-2API-Go 中新增：

- `auth/desktop.go`：设备登录 URL/PKCE、轮询、刷新、userinfo/status 查询。
- `bridge/bridge.go`、`bridge/session.go`：`desktop` 认证模式；直接用 `dt-…` 构建 COSY 会话，新增刷新令牌 hook 和持久化接口。
- `store/store.go`：账号的 `auth_mode`、UID、用户名、user_type、refresh token、machine_id、令牌过期时间；按 UID/区域 upsert 和 token 轮换更新。
- `admin/admin.go`、`admin/desktop.go`：登录 start/poll/cancel；管理面板“Qoder 登录”入口；账号视图展示登录方式/用户/令牌过期时间；保留 PAT 添加。
- `models/models.go`：`byok_teams` 场景的解析和 `团队/` 前缀；同名模型用 key 后缀区分。
- 文档和回归测试：`docs/qoder-desktop-protocol.md`、`docs/qoder-desktop-model-matrix.md`、`models/team_test.go`、`store/desktop_test.go`、`auth/desktop_test.go`、`bridge/desktop_test.go`。

兼容性边界：

- 旧 PAT 账号不做数据迁移，`auth_mode` 缺省按 PAT 处理。
- 旧聊天传输、模型映射、OpenAI 参数透传、SSE 转换、账号池、日志脱敏全部复用。
- 桌面模式的账号检测、令牌刷新和完整浏览器登录均已实测成功：浏览器授权 → `/api/v1/deviceToken/poll` → 账号池更新 → 82 个模型可用。刷新通过强制过期触发，轮换后的令牌已写回账号池。
- 应用更新后 `client_id`、头字段或网关端点可能变化；相关常量集中在 `auth/desktop.go`，便于对照新版本更新。

## 9. 复现方法（脱敏）

1. `qoder --list-models` 观察 CLI 当前模型选择列表。
2. 通过本机抓包或代理记录 `qoder -p ... --no-session-persistence --max-output-tokens 16` 的请求；确认 COSY 头与 `/agent_chat_generation` 路径。
3. 将桌面访问令牌仅写入本地 `probe/data-test.json` 的测试账号，启动服务后调用 `/v1/models` 和 `/v1/chat/completions`。
4. 全量模型测试脚本见 `probe/run_models.py` / `probe/run_models_nonstream.py`；结果保存在 `probe/model_matrix*.json`（均不入库）。

抓包中的 `Authorization`、`Cosy-Key`、machine token、Cookie 和 API Key 均应继续视为敏感数据。
