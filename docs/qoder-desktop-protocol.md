# Qoder 桌面协议与 Qoder-2API-Go 适配报告（0.6.7 → 0.6.11）

分析日期：2026-12-21（Asia/Shanghai）  
本报告起于 Qoder.app **0.6.7**，并在后续 **0.6.11** 更新后补充对比与实测。最初版本：构建号 `99684241`，SDK `1.0.62-alpha.30`，worker `1.1.107-hotfix.5`。当前版本：构建号 `103925002`，提交 `129ce44bd8d15f038b50eeb23099e0a98e9921db`，SDK `1.0.63-alpha.8`，worker `1.1.112-hotfix.6`。Qoder CLI 仍为 `1.1.47`。CLI 只用于 Web 样本和已有登录状态；协议结论以请求与 app 内置 WASM 的结果为准。

> 本报告只记录接口、字段和脱敏样本。访问令牌、刷新令牌、完整 machine token、Cookie 和 API Key 不在仓库中。抓包文件在 `probe/`（已被 `.gitignore` 忽略）。

## 0. 版本更新复核（2026-12-21）

用户随后把本机 Qoder.app 从 0.6.7 更新到 **0.6.11**（构建 `103925002`，提交 `129ce44bd8d15f038b50eeb23099e0a98e9921db`，内置 SDK `1.0.63-alpha.8`）；Qoder CLI 仍为 1.1.47。复核结果：

- 登录接口仍存在：`/device/selectAccounts`、`/api/v1/deviceToken/poll`、`/api/v1/me/jobToken`、`/api/v1/jobToken/exchange`；生产设备登录 client_id 仍为 `e883ade2-e6e3-4d6d-adf7-f92ceff5fdcb`。
- 内置 worker 版本从 `1.1.107-hotfix.5` 升到 `1.1.112-hotfix.6`，SDK 从 `1.0.62-alpha.30` 升到 `1.0.63-alpha.8`；其引用的 auth WASM 与 0.6.7 **完全相同**（SHA-256 `f266b9d218cf549a411910dd7939ea224bdf874dc9d0536c542889ce7de9bf96`，298,161 字节）。
- 0.6.11 worker 已移除直接拼接旧 `/algo` 聊天请求的代码，改用 `withWasmSigning`/`withWasmInferSigningMeta`；但 `prepareInferRequest` 最终生成的路径仍是 `/algo/api/v2/service/pro/sse/agent_chat_generation`，实际调用域名为 `api.qoder.sh`（global）或 `gateway.qoder.com.cn`（cn），不是 `/qsvr`。global 需要 `X-Qoder-Region: 2`。`/qsvr` 仍出现在 SDK 的区域/Provider 配置里，但当前 Agent worker 的推理请求不走它。
- app 在请求前用 WASM 的 `generate_runtime_auth_fields` 从 `{uid, security_oauth_token, organization_id, organization_tags, data_policy_agreed}` 生成 `encrypt_user_info`（280 字符）和 `key`（172 字符）；这两个值直接成为 COSY 的 `info` 与 `Cosy-Key`，MD5 签名公式与旧版一致。请求头使用 `Cosy-ClientType: 5`、`Cosy-Version: 1.1.112-hotfix.6`、`Cosy-Business-Product: cli`、`Cosy-Business-Type: agent`、`Cosy-Scene: assistant`、`Cosy-Organization-Id`、`Cosy-Data-Policy: agree`、`X-Model-Key/X-Model-Source`。
- 代理新增 app 传输层：desktop 和 PAT 账号都使用 app 网关域名 + app 头，并由 Go 原生生成 `encrypt_user_info/key`。算法与 app 内置 auth WASM 的 `generate_runtime_auth_fields` 一致，不依赖 Node、Qoder.app 或外部 WASM 文件。两者 `/v1/models` 与聊天均已实测成功。
- app 更新后当前账号仍可列出 82 个模型并正常聊天；完整模型矩阵在 app 传输下重新实测通过。

## 1. 结论摘要

**可以适配，但不是把 App 的 token 粘贴进 PAT 字段就能用。** 当前 Qoder-2API-Go 只有 PAT → jobToken 一条登录路径；Qoder 0.6.7 桌面登录返回的是设备访问令牌（`dt-…`）。不过，实测表明这个 `dt-…` 令牌可以直接作为 COSY 的 `security_oauth_token` 使用，现有 `/algo/api/v2/...` 网关接口仍然接受它。

因此实际落地选择是：

- **保留 PAT 模式不动**，新增一个独立的 `desktop` 认证模式。
- 桌面模式下把 `dt-…` 访问令牌直接放进现有 COSY 会话，不再调用 PAT 的 jobToken 交换。
- 现有模型目录、OpenAI 请求转换、SSE 转换、账号池和 failover 都可以复用。
- **desktop/app 账号**优先走 app 传输：Qoder app 实际调用的网关域名（global `api.qoder.sh`）和 app 特有的 COSY 头；模型目录和聊天均已实测通过。app 的 WASM 签名实际仍指向旧 `/algo` 路径，不是 qsvr。
- **PAT 账号**也优先走 app 传输：PAT 的 `jt-` 在 app 端点不能直接用旧式 COSY 身份（会返回 `403 Signature invalid`），因此桥接层用 Go 原生实现生成 `encrypt_user_info`/`key`；desktop 账号也使用同一套实现。
- 第 7 节记录了 app 0.6.11 的真实 WASM 结果与两条链路的差异；之前的“qsvr 是当前推理 base”说法已按实测修正。

完整验证结果：

- 真实账号（Teams/Alibaba）分别用 **desktop 访问令牌** 和 **PAT → jobToken + Go 原生运行时字段** 两条 app 传输完成模型列表、流式与非流式对话；最终 82 模型矩阵记录的是 PAT app 传输，desktop app 传输同样全量通过。
- 目录中 **82 个可寻址模型全部通过**：18 个 `byok_enterprise`（企业专属，`mode-*`）+ 64 个 `byok_teams`（团队 BYOK，使用 `团队/` 前缀暴露）。详见 `docs/qoder-desktop-model-matrix.md`。
- 图片输入（`image_url` data URL）已在 PAT app 传输上实测识别成功；普通文件不是 OpenAI Chat 的原生附件类型，需放进文本消息或作为图片输入。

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

旧 PAT 链路只发送基础头、`cosy-version=0.1.43`。desktop app 传输层现在会发送上表中的 app 头：
`Cosy-ClientType=5`、`Cosy-Version=1.1.112-hotfix.6`、`Cosy-Business-Product=cli`、`Cosy-Business-Type=agent`、`Cosy-Scene=assistant`、`Cosy-Organization-Id`、`Cosy-Data-Policy=agree`、`X-Qoder-Region=2`（global）以及 `X-Model-Key/X-Model-Source`。实测 app 网关（`api.qoder.sh`）需要 `X-Qoder-Region: 2`，否则返回 `Region Not Found`。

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
- 本仓库聊天链路复用了 CLI 的 machine_id 和设备字段，模型列表、聊天、账号状态查询均成功；签到等对设备头更敏感的接口使用 `auth/umid_pure.go` 的纯 Go UMID 协议。
- 桌面登录的 `machine_id` 由本地生成并随账号持久化，后续聊天使用同一个 ID。没有把随机值伪装成 SGSDK 的 machineToken。

## 7. App 0.6.11 工作进程：真实 WASM 协议与 qsvr 的区别

这一节以 0.6.11 的 worker `1.1.112-hotfix.6` 为准，使用安装包内 auth WASM 的实际调用结果验证。该 WASM 与 0.6.7 完全相同。

### 7.1 真实推理请求

- 从 worker 中提取 `qoder_auth_wasm_bg.wasm`（298,161 字节），与 0.6.7 的 SHA-256 完全一致。
- `generate_runtime_auth_fields` 的输入是：

  ```json
  {"uid":"…","security_oauth_token":"…","organization_id":"…","organization_tags":[],"data_policy_agreed":true}
  ```

  输出为 `encrypt_user_info`（本次 280 字符）和 `key`（172 字符）。
- `QoderContext.prepareInferRequest("inference", bodyJson, modelKey, modelSource)` 返回：
  - URL：`inference/algo/api/v2/service/pro/sse/agent_chat_generation?FetchKeys=llm_model_result&AgentId=agent_common&Encode=1`，即旧聊天路径加端点类型前缀；
  - body：仍是旧的 Qoder 自定义 Base64 编码请求体；
  - headers：实际的 COSY 头，其中 `info=encrypt_user_info`、`Cosy-Key=key`，`Authorization` 的 MD5 公式与旧 Go 实现完全一致（实测 `md5(payloadB64 + "\n" + key + "\n" + date + "\n" + body + "\n" + pathWithoutAlgo)` 与 WASM 输出逐字符相等）。
- SDK 的端点映射 `api.qoder.sh`（global）/`gateway.qoder.com.cn`（cn）与 `X-Qoder-Region: 2` 一起，组成最终请求：
  `https://api.qoder.sh/algo/api/v2/service/pro/sse/agent_chat_generation?...`。
- 响应 SSE 是包裹格式：`data:{"headers":{...},"body":"<OpenAI chunk string>","statusCodeValue":200,"statusCode":"OK"}`；现有 `transform.ExtractDelta` 已支持解包，因此不需要改 SSE 转换层。
- 端点映射中的 `gatewayBaseUrl` 确实是 `https://api.qoder.sh/qsvr` / `https://gateway.qoder.com.cn/qsvr`，但 0.6.11 worker 的推理调用走 `inference` 端点映射，即 `api.qoder.sh`，并未发往 `/qsvr`。

### 7.2 与旧 CLI / PAT 链路的差异

| 项目 | 旧 CLI 1.1.47 / PAT 传输 | App 0.6.11 / desktop 传输 |
| --- | --- | --- |
| 推理 host | `api2.qoder.sh` / `api3.qoder.sh` / `gateway.qoder.com.cn` | `api.qoder.sh`（global）/ `gateway.qoder.com.cn`（cn） |
| 路由头 | 旧接口不需要 | `X-Qoder-Region: 2`（global） |
| COSY 身份 | 旧 `authPayloadStruct`（name/aid/uid/org/user_type/security_oauth_token/refresh_token） | WASM `encrypt_user_info` + `key` |
| 请求头 | clienttype=5，cosy-version=0.1.43，基础头 | clienttype=5，cosy-version=1.1.112-hotfix.6，business/scene/org/model 头 |
| App 参数 | 无 | `X-Model-Key`、`X-Model-Source`、`Cosy-Organization-Id`、`Cosy-Scene` |
| 响应 | OpenAI style SSE | 外层 `{headers,body,statusCode}` 包裹 SSE（旧转换层已兼容） |
| 登录与 token | PAT → `/api/v1/jobToken/exchange`；device token 直接使用 | 设备访问 `dt-…`、device poll 与之前相同 |

实测：
- 使用 desktop 的 `dt-…` 时，app 端点接受旧式 COSY 身份与 app 头（`api.qoder.sh` + `X-Qoder-Region: 2`）；当前实现还会用 Go 生成与 app 相同的 runtime 字段，生成失败才使用旧式身份。
- 使用 PAT 换出的 `jt-…` 时，app 端点拒绝旧式 COSY 身份（`HTTP 401 403 Signature invalid`）；需要先用 `generate_runtime_auth_fields` 对 `jt-…` 生成 `encrypt_user_info`/`key`。代理现在用 Go 原生实现复现该算法（`auth/app_runtime.go`），在 PAT bootstrap/refresh 时生成这组字段，再走 app 传输；不需要 Node、Qoder.app 或外部 WASM 文件。
- 图片输入已用 `image_url`（data URL）在 PAT app 传输上实测，返回正常；模型需要支持视觉。普通文件没有通用 OpenAI `file` 附件字段，需把文件内容放入文本消息（图片作为 `image_url`）。

### 7.3 Go 原生复现（服务端部署不再依赖 Qoder.app/Node）

`auth/app_runtime.go` 的 `GenerateAppRuntimeFields` 复现了 `generate_runtime_auth_fields`：

- 身份 JSON：`data_policy_agreed`、`organization_id`、`organization_tags`、`security_oauth_token`、`uid`，按字母序序列化；
- 随机生成 8 字节，转为 16 个 ASCII hex 字符作为 AES-128 key；
- `AES-128-CBC + PKCS#7`（IV=key）加密身份 JSON，Base64 得到 `encrypt_user_info`；
- 用 Qoder 网关 RSA 公钥对 key 做 PKCS#1 v1.5 加密，Base64 得到 `key`；
- COSY 的 MD5 签名公式不变。

该 Go 实现已在 PAT app 传输上实测通过（与之前 WASM 生成字段的请求行为一致），因此服务端只需要 Go 二进制，不需要 Node、Qoder.app 或外部 WASM。desktop 和 PAT 都用这组字段，只有本地生成返回错误时才保留防御性旧身份回退。

签到所需的 UMID 机器指纹由 `auth/umid_pure.go` 的纯 Go 协议生成，不执行任何 helper、不扫描 `/Applications/Qoder.app`、不需要 Node/Qoder.app/Qoder CLI。协议按账号 UID 生成稳定虚拟设备 profile，POST 到 Alibaba `repPc.json` 获取 `eeid`（`machineToken`），再用 XXH64 派生 `machineType/machineCode`（类型标记 91、代码标记 00），缓存 12 小时。`QODER_RUNTIME_INFO` 仍可作为可选外部 helper 覆盖。取票端点不可达时签到退化为不带机器头，不影响登录/模型/聊天。

### 7.4 纯 Go UMID 设备指纹（无 helper / 无客户端）

`auth/umid_pure.go` 直接实现官方 macOS arm64 `runtime-info 1.1.2` 的 Alibaba SecurityGuard UMID 协议：

- 按账号 UID 确定性派生稳定的高仿真 Apple Silicon Mac 硬件画像（Apple OUI 带冒号 MAC、`*.local` 主机名、10 位 Apple 序列号、大写硬件 UUID、机型/分辨率/磁盘与内存字节数、`arm64`、持久化时间戳，共 44 项 `0x1b` 字段）；
- 完整实现 `0x1a`（支持首次 `[""]` 与续期 `[prevToken, 32B nonce]` 7 块动态编码）、`0x1b`、`0x1c`（5 空槽位）、`0x1d`（macOS `["", "{}", ""]`）四套块编解码器，每次请求随机生成 AES `keyIdx`（0..9）与 4 段 `mask`；
- 以 `zlib + AES-128-CBC`（官方 10 组 AES key）POST 到 `https://pum.m.alibaba.com/repPc.json?e=1002&pn=runtime-info&os=7&sv=1.1.2&pv=NA&pt=1`（代理/海外不可达时自动回退至 `http://us-pum.alibabachengdun.com/repPc.json?...`）；
- 解密返回的 `dt` 得到 `eeid`（即 `machineToken`，`P1gA…` 88 字符）；
- 用标准 XXH64 派生 `machineType`（8hex + `91` + 8hex）和 `machineCode`（8hex + `00` + 8hex）；
- 按 UID 缓存 12 小时。已用真实 helper 向量及线上主备端点换票验证通过。

该路径不调用 `/Applications/Qoder.app`、不执行 `runtime-info`、不需要 Node/Qoder CLI。唯一网络依赖是 Alibaba UMID 收集端点；不可达时签到省略机器头。`QODER_RUNTIME_INFO` 仍可作为可选的外部 helper 覆盖。

## 8. 适配改动

本次在 Qoder-2API-Go 中新增：

- `auth/desktop.go`：设备登录 URL/PKCE、轮询、刷新、userinfo/status 查询。
- `auth/app_runtime.go`：Go 原生生成 app 运行时 `encrypt_user_info`/`key`（AES-128-CBC/PKCS7 + RSA PKCS#1 v1.5）；desktop 和 PAT 的 bootstrap/refresh 都使用它。生成失败时 desktop 保留旧式 COSY 身份，PAT 回退旧传输。
- `bridge/bridge.go`、`bridge/session.go`：`desktop` 认证模式；直接用 `dt-…` 构建 COSY 会话，新增刷新令牌 hook、持久化接口，以及 desktop/PAT 账号的 app 传输层（`AppChatBase`、app 请求头、app 模型列表）。
- `store/store.go`：账号的 `auth_mode`、UID、用户名、user_type、refresh token、machine_id、令牌过期时间；按 UID/区域 upsert 和 token 轮换更新。
- `admin/admin.go`、`admin/desktop.go`：登录 start/poll/cancel；管理面板“Qoder 登录”入口；账号视图展示登录方式/用户/令牌过期时间；保留 PAT 添加。
- `models/models.go`：`byok_teams` 场景的解析和 `团队/` 前缀；同名模型用 key 后缀区分。
- 文档和回归测试：`docs/qoder-desktop-protocol.md`、`docs/qoder-desktop-model-matrix.md`、`models/team_test.go`、`store/desktop_test.go`、`auth/desktop_test.go`、`bridge/desktop_test.go`。

兼容性边界：

- 旧 PAT 账号不做数据迁移，`auth_mode` 缺省按 PAT 处理。
- 旧聊天传输、模型映射、OpenAI 参数透传、SSE 转换、账号池、日志脱敏全部复用；SSE 转换层本来就支持 app 的 `{headers,body,statusCode}` 包裹。
- desktop 和 PAT 账号都优先 app transport，并由 Go 原生生成 runtime 字段（无需 Node/Qoder.app）；生成失败时 desktop 退回旧式 COSY 身份、PAT 退回旧传输。app transport 使用 `api.qoder.sh`/`gateway.qoder.com.cn` 和 app 头，不使用 `/qsvr`。
- 桌面模式的账号检测、令牌刷新和完整浏览器登录均已实测成功：浏览器授权 → `/api/v1/deviceToken/poll` → 账号池更新 → 82 个模型可用。刷新通过强制过期触发，轮换后的令牌已写回账号池。
- desktop 和 PAT 的 app 传输都使用 Go 原生生成的运行时字段；desktop 仍保留旧式 COSY 身份作为本地密码学异常时的防御性回退。服务端部署只需要 Go 二进制，不再需要 Node、Qoder.app 或外部 WASM。
- 应用更新后 `client_id`、头字段或网关端点可能变化；`AppChatBase` 在 `auth/auth.go`，app 头与版本常量集中在 `bridge/bridge.go`，便于对照新版本更新。

## 9. 复现方法（脱敏）

1. `qoder --list-models` 观察 CLI 当前模型选择列表。
2. 通过本机抓包或代理记录 `qoder -p ... --no-session-persistence --max-output-tokens 16` 的请求；确认 COSY 头与 `/agent_chat_generation` 路径。
3. 将桌面访问令牌仅写入本地 `probe/data-test.json` 的测试账号，启动服务后调用 `/v1/models` 和 `/v1/chat/completions`。
4. 全量模型测试脚本见 `probe/run_models.py` / `probe/run_models_nonstream.py`；结果保存在 `probe/model_matrix*.json`（均不入库）。

抓包中的 `Authorization`、`Cosy-Key`、machine token、Cookie 和 API Key 均应继续视为敏感数据。
