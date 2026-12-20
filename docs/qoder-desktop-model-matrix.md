# Qoder 桌面账号全模型测试矩阵

测试时间：2026-12-21T02:02:20+0800（Asia/Shanghai）。

测试对象：Qoder 生产环境官方设备登录账号（Teams / Alibaba），通过本仓库的 **app 传输层**（`api.qoder.sh` + `X-Qoder-Region: 2` + app Cosy 头）访问。令牌由管理员面板发起登录、浏览器点击授权、服务端轮询 `/api/v1/deviceToken/poll` 取得，没有使用手工 PAT。

测试条件：
- 模型来源：测试时 `/v1/models` 返回的完整目录；模型目录请求也走 app 传输。
- 每个模型分别发一次流式、一次非流式请求；相同提示 “Reply with OK only.”，`reasoning_effort=none`，有限输出，无额外重试。
- 成功条件：HTTP 200、至少一段正文内容、存在 `finish_reason`。
- 账号池并发上限为 1，全部请求串行执行。
- 测试记录中所有模型 `credits` 均为 0。

## 汇总

- 目录模型数：82（企业专属 18 + 团队 BYOK 64）。
- 流式通过：82/82；非流式通过：82/82；失败 0。
- 流式延迟：min 404ms / median 523ms / max 3026ms。
- 非流式延迟：min 426ms / median 538ms / max 3148ms。
- 所有成功响应均为 `finish_reason=stop`，正文为 `OK`。

## 全量明细

| 模型 | 组 | 流式 HTTP | 流式 finish | 流式延迟 | 非流式 HTTP | 非流式 finish | 非流式延迟 |
| --- | --- | ---: | --- | ---: | ---: | --- | ---: |
| `DeepSeek-Flash` | 企业专属 | 200 | stop | 3026ms | 200 | stop | 3148ms |
| `DeepSeek-V4-Pro` | 企业专属 | 200 | stop | 1851ms | 200 | stop | 1276ms |
| `Deepseek-V4.1-Flash-1017` | 企业专属 | 200 | stop | 854ms | 200 | stop | 925ms |
| `Deepseek-V4.1-Flash-1214` | 企业专属 | 200 | stop | 813ms | 200 | stop | 764ms |
| `GLM-5.3-Flash` | 企业专属 | 200 | stop | 1803ms | 200 | stop | 1693ms |
| `GLM-5.4` | 企业专属 | 200 | stop | 1180ms | 200 | stop | 2079ms |
| `Kimi-K3.1-Pro` | 企业专属 | 200 | stop | 2821ms | 200 | stop | 2517ms |
| `Ling-3.1-flash` | 企业专属 | 200 | stop | 1491ms | 200 | stop | 1307ms |
| `Ling-3.2-air` | 企业专属 | 200 | stop | 1020ms | 200 | stop | 986ms |
| `MiniMax-M3.1-Flash` | 企业专属 | 200 | stop | 1265ms | 200 | stop | 1188ms |
| `MiniMax-M4` | 企业专属 | 200 | stop | 985ms | 200 | stop | 1090ms |
| `Qwen3.8-Flash` | 企业专属 | 200 | stop | 882ms | 200 | stop | 1046ms |
| `Qwen4-Max` | 企业专属 | 200 | stop | 1574ms | 200 | stop | 1616ms |
| `Step-5` | 企业专属 | 200 | stop | 859ms | 200 | stop | 902ms |
| `团队/Aria` | 团队 BYOK | 200 | stop | 603ms | 200 | stop | 564ms |
| `团队/Auto` | 团队 BYOK | 200 | stop | 526ms | 200 | stop | 508ms |
| `团队/Auto #4de254` | 团队 BYOK | 200 | stop | 663ms | 200 | stop | 564ms |
| `团队/Auto-预发-演练` | 团队 BYOK | 200 | stop | 707ms | 200 | stop | 528ms |
| `团队/Auto-预发测试-1130` | 团队 BYOK | 200 | stop | 477ms | 200 | stop | 489ms |
| `团队/DeepSeek-Flash` | 团队 BYOK | 200 | stop | 487ms | 200 | stop | 633ms |
| `团队/DeepSeek-V4-Pro` | 团队 BYOK | 200 | stop | 524ms | 200 | stop | 599ms |
| `团队/DeepSeek-V4-Pro（采供线专属）` | 团队 BYOK | 200 | stop | 522ms | 200 | stop | 538ms |
| `团队/Deepseek-V4.1-Flash-1017` | 团队 BYOK | 200 | stop | 447ms | 200 | stop | 514ms |
| `团队/Deepseek-V4.1-Flash-1214` | 团队 BYOK | 200 | stop | 440ms | 200 | stop | 616ms |
| `团队/Dogfooding` | 团队 BYOK | 200 | stop | 536ms | 200 | stop | 485ms |
| `团队/GLM 5.2（采供线专属）` | 团队 BYOK | 200 | stop | 544ms | 200 | stop | 571ms |
| `团队/GLM-5.3-Flash` | 团队 BYOK | 200 | stop | 535ms | 200 | stop | 470ms |
| `团队/GLM-5.4` | 团队 BYOK | 200 | stop | 612ms | 200 | stop | 479ms |
| `团队/Kimi 2.6（采供线专属）` | 团队 BYOK | 200 | stop | 492ms | 200 | stop | 545ms |
| `团队/Kimi-K3.1-Pro` | 团队 BYOK | 200 | stop | 490ms | 200 | stop | 485ms |
| `团队/Ling-3.1-flash` | 团队 BYOK | 200 | stop | 558ms | 200 | stop | 522ms |
| `团队/Ling-3.2-air` | 团队 BYOK | 200 | stop | 520ms | 200 | stop | 431ms |
| `团队/MiniMax-M3.1-Flash` | 团队 BYOK | 200 | stop | 532ms | 200 | stop | 461ms |
| `团队/MiniMax-M4` | 团队 BYOK | 200 | stop | 521ms | 200 | stop | 440ms |
| `团队/Qwen3.8-Flash` | 团队 BYOK | 200 | stop | 465ms | 200 | stop | 426ms |
| `团队/Qwen3.8-Flash（采供线专属）` | 团队 BYOK | 200 | stop | 434ms | 200 | stop | 927ms |
| `团队/Qwen3.8-Max-DogFooding` | 团队 BYOK | 200 | stop | 507ms | 200 | stop | 450ms |
| `团队/Qwen3.8-Max-DogFooding #794841` | 团队 BYOK | 200 | stop | 482ms | 200 | stop | 522ms |
| `团队/Qwen3.8-Max-测试` | 团队 BYOK | 200 | stop | 520ms | 200 | stop | 524ms |
| `团队/Qwen3.8-Max（采供线专属）` | 团队 BYOK | 200 | stop | 525ms | 200 | stop | 538ms |
| `团队/Qwen4-Max` | 团队 BYOK | 200 | stop | 625ms | 200 | stop | 507ms |
| `团队/Qwen4-Max-DogFooding-1123` | 团队 BYOK | 200 | stop | 498ms | 200 | stop | 522ms |
| `团队/Qwen4-max` | 团队 BYOK | 200 | stop | 444ms | 200 | stop | 539ms |
| `团队/Step-5` | 团队 BYOK | 200 | stop | 520ms | 200 | stop | 619ms |
| `团队/gpt-6.3-astra-测试` | 团队 BYOK | 200 | stop | 609ms | 200 | stop | 597ms |
| `团队/tingmu专属模式` | 团队 BYOK | 200 | stop | 480ms | 200 | stop | 739ms |
| `团队/tokenswitch测试模式` | 团队 BYOK | 200 | stop | 485ms | 200 | stop | 559ms |
| `团队/ziliu测试2` | 团队 BYOK | 200 | stop | 723ms | 200 | stop | 507ms |
| `团队/千问办公测试-gemini-3.8-flash` | 团队 BYOK | 200 | stop | 458ms | 200 | stop | 517ms |
| `团队/基础` | 团队 BYOK | 200 | stop | 490ms | 200 | stop | 479ms |
| `团队/基础-claude-opus-4-7` | 团队 BYOK | 200 | stop | 479ms | 200 | stop | 666ms |
| `团队/基础-claude-opus-5` | 团队 BYOK | 200 | stop | 611ms | 200 | stop | 521ms |
| `团队/基础-gpt-5.6-sol` | 团队 BYOK | 200 | stop | 510ms | 200 | stop | 524ms |
| `团队/基础-gpt-6-astra` | 团队 BYOK | 200 | stop | 515ms | 200 | stop | 522ms |
| `团队/基础-qwen3.8-max` | 团队 BYOK | 200 | stop | 499ms | 200 | stop | 523ms |
| `团队/基础（Standard）` | 团队 BYOK | 200 | stop | 451ms | 200 | stop | 538ms |
| `团队/旗舰` | 团队 BYOK | 200 | stop | 491ms | 200 | stop | 510ms |
| `团队/旗舰（Ultra）` | 团队 BYOK | 200 | stop | 504ms | 200 | stop | 517ms |
| `团队/机密（Confidential）` | 团队 BYOK | 200 | stop | 523ms | 200 | stop | 438ms |
| `团队/模数预发验证-37594610-多应用模式` | 团队 BYOK | 200 | stop | 521ms | 200 | stop | 604ms |
| `团队/模数预发验证-37594610-模式` | 团队 BYOK | 200 | stop | 522ms | 200 | stop | 523ms |
| `团队/线上化基础-claude-opus-4-7` | 团队 BYOK | 200 | stop | 543ms | 200 | stop | 452ms |
| `团队/线上化基础-gpt-5.6-sol` | 团队 BYOK | 200 | stop | 584ms | 200 | stop | 590ms |
| `团队/线上化基础-gpt-5.6-sol #f2b820` | 团队 BYOK | 200 | stop | 480ms | 200 | stop | 523ms |
| `团队/线上化基础-qwen3.8-max` | 团队 BYOK | 200 | stop | 536ms | 200 | stop | 524ms |
| `团队/预发-Cantus` | 团队 BYOK | 200 | stop | 533ms | 200 | stop | 522ms |
| `团队/预发-Qwen3.7-Plus` | 团队 BYOK | 200 | stop | 494ms | 200 | stop | 519ms |
| `团队/预发-Qwen3.8-Flash1` | 团队 BYOK | 200 | stop | 521ms | 200 | stop | 522ms |
| `团队/预发-Qwen3.8-Max` | 团队 BYOK | 200 | stop | 508ms | 200 | stop | 448ms |
| `团队/预发-Qwen3.8-Max-DogFooding-演练` | 团队 BYOK | 200 | stop | 535ms | 200 | stop | 636ms |
| `团队/预发-Sonus` | 团队 BYOK | 200 | stop | 492ms | 200 | stop | 777ms |
| `团队/预发-基础` | 团队 BYOK | 200 | stop | 509ms | 200 | stop | 503ms |
| `团队/预发-旗舰` | 团队 BYOK | 200 | stop | 443ms | 200 | stop | 614ms |
| `团队/预发-旗舰-TS` | 团队 BYOK | 200 | stop | 404ms | 200 | stop | 766ms |
| `团队/预发-高级` | 团队 BYOK | 200 | stop | 463ms | 200 | stop | 487ms |
| `团队/预发测试模式` | 团队 BYOK | 200 | stop | 772ms | 200 | stop | 465ms |
| `团队/高级` | 团队 BYOK | 200 | stop | 523ms | 200 | stop | 521ms |
| `团队/高级（Pro）` | 团队 BYOK | 200 | stop | 521ms | 200 | stop | 563ms |
| `基础（Standard）` | 企业专属 | 200 | stop | 1128ms | 200 | stop | 1004ms |
| `旗舰（Ultra）` | 企业专属 | 200 | stop | 1890ms | 200 | stop | 1966ms |
| `机密（Confidential）` | 企业专属 | 200 | stop | 1689ms | 200 | stop | 1561ms |
| `高级（Pro）` | 企业专属 | 200 | stop | 1061ms | 200 | stop | 1183ms |

## 说明

- 这次刷测走的是 desktop 账号的 app 传输：请求域名为 `api.qoder.sh`，带 `X-Qoder-Region: 2`、`Cosy-ClientType: 5`、`Cosy-Version=1.1.112-hotfix.6` 与 app 的 business/scene/org 头；不是 PAT 的旧 `api3.qoder.sh` 传输。
- 企业专属模型即官方 CLI `qoder --list-models` 展示的 18 个 `mode-…` 模型。
- 团队 BYOK 模型位于 `byok_teams` scene，CLI 常规模型选择器不展示；网关接受其 `source=byokTeams` 并正常对话，因此纳入本次全量测试。
- 三个同名团队模型（`Qwen3.8-Max-DogFooding`、`Auto`、`线上化基础-gpt-5.6-sol`）通过 key 后 6 位后缀区分，全部通过。
- 每个请求都真实发送到上游网关；未使用离线 mock 或缓存回答。

原始结果：`probe/model_matrix.json`（流式）、`probe/model_matrix_nonstream.json`（非流式）；含令牌的数据文件均在忽略目录中。
