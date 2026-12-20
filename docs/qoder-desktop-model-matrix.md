# Qoder 桌面账号全模型测试矩阵

测试时间：2026-12-21T02:23:08+0800（Asia/Shanghai）。

测试对象：用户提供的 **PAT 账号**（Teams / Alibaba），通过 PAT 换出的 jobToken + Qoder auth WASM 生成的 runtime auth 字段，再走 **app 传输**（`api.qoder.sh` + `X-Qoder-Region: 2` + app Cosy 头）访问。此前同一账号使用 Qoder 浏览器登录的 desktop app 传输也完成了同样的全量测试；本文件记录最终一轮 PAT app 传输结果。

测试条件：
- 模型来源：测试时 `/v1/models` 返回的完整目录；模型目录请求也走 app 传输。
- 每个模型分别发一次流式、一次非流式请求；相同提示 “Reply with OK only.”，`reasoning_effort=none`，有限输出，无额外重试。
- 成功条件：HTTP 200、至少一段正文内容、存在 `finish_reason`。
- 账号池并发上限为 1，全部请求串行执行。
- 测试记录中所有模型 `credits` 均为 0。

## 汇总

- 目录模型数：82（企业专属 18 + 团队 BYOK 64）。
- 流式通过：82/82；非流式通过：82/82；失败 0。
- 流式延迟：min 412ms / median 581ms / max 6084ms。
- 非流式延迟：min 427ms / median 560ms / max 2993ms。
- 所有成功响应均为 `finish_reason=stop`，正文为 `OK`。

## 全量明细

| 模型 | 组 | 流式 HTTP | 流式 finish | 流式延迟 | 非流式 HTTP | 非流式 finish | 非流式延迟 |
| --- | --- | ---: | --- | ---: | ---: | --- | ---: |
| `DeepSeek-Flash` | 企业专属 | 200 | stop | 6084ms | 200 | stop | 2310ms |
| `DeepSeek-V4-Pro` | 企业专属 | 200 | stop | 1582ms | 200 | stop | 1692ms |
| `Deepseek-V4.1-Flash-1017` | 企业专属 | 200 | stop | 801ms | 200 | stop | 815ms |
| `Deepseek-V4.1-Flash-1214` | 企业专属 | 200 | stop | 741ms | 200 | stop | 789ms |
| `GLM-5.3-Flash` | 企业专属 | 200 | stop | 1576ms | 200 | stop | 1627ms |
| `GLM-5.4` | 企业专属 | 200 | stop | 1007ms | 200 | stop | 1554ms |
| `Kimi-K3.1-Pro` | 企业专属 | 200 | stop | 2332ms | 200 | stop | 2993ms |
| `Ling-3.1-flash` | 企业专属 | 200 | stop | 1656ms | 200 | stop | 1360ms |
| `Ling-3.2-air` | 企业专属 | 200 | stop | 1033ms | 200 | stop | 851ms |
| `MiniMax-M3.1-Flash` | 企业专属 | 200 | stop | 1198ms | 200 | stop | 1459ms |
| `MiniMax-M4` | 企业专属 | 200 | stop | 1134ms | 200 | stop | 1090ms |
| `Qwen3.8-Flash` | 企业专属 | 200 | stop | 1048ms | 200 | stop | 1089ms |
| `Qwen4-Max` | 企业专属 | 200 | stop | 1614ms | 200 | stop | 1529ms |
| `Step-5` | 企业专属 | 200 | stop | 955ms | 200 | stop | 963ms |
| `团队/Aria` | 团队 BYOK | 200 | stop | 656ms | 200 | stop | 482ms |
| `团队/Auto` | 团队 BYOK | 200 | stop | 654ms | 200 | stop | 577ms |
| `团队/Auto #4de254` | 团队 BYOK | 200 | stop | 545ms | 200 | stop | 472ms |
| `团队/Auto-预发-演练` | 团队 BYOK | 200 | stop | 516ms | 200 | stop | 619ms |
| `团队/Auto-预发测试-1130` | 团队 BYOK | 200 | stop | 668ms | 200 | stop | 485ms |
| `团队/DeepSeek-Flash` | 团队 BYOK | 200 | stop | 725ms | 200 | stop | 531ms |
| `团队/DeepSeek-V4-Pro` | 团队 BYOK | 200 | stop | 684ms | 200 | stop | 615ms |
| `团队/DeepSeek-V4-Pro（采供线专属）` | 团队 BYOK | 200 | stop | 641ms | 200 | stop | 608ms |
| `团队/Deepseek-V4.1-Flash-1017` | 团队 BYOK | 200 | stop | 506ms | 200 | stop | 584ms |
| `团队/Deepseek-V4.1-Flash-1214` | 团队 BYOK | 200 | stop | 618ms | 200 | stop | 518ms |
| `团队/Dogfooding` | 团队 BYOK | 200 | stop | 495ms | 200 | stop | 610ms |
| `团队/GLM 5.2（采供线专属）` | 团队 BYOK | 200 | stop | 689ms | 200 | stop | 541ms |
| `团队/GLM-5.3-Flash` | 团队 BYOK | 200 | stop | 464ms | 200 | stop | 608ms |
| `团队/GLM-5.4` | 团队 BYOK | 200 | stop | 605ms | 200 | stop | 477ms |
| `团队/Kimi 2.6（采供线专属）` | 团队 BYOK | 200 | stop | 683ms | 200 | stop | 584ms |
| `团队/Kimi-K3.1-Pro` | 团队 BYOK | 200 | stop | 524ms | 200 | stop | 605ms |
| `团队/Ling-3.1-flash` | 团队 BYOK | 200 | stop | 597ms | 200 | stop | 460ms |
| `团队/Ling-3.2-air` | 团队 BYOK | 200 | stop | 498ms | 200 | stop | 627ms |
| `团队/MiniMax-M3.1-Flash` | 团队 BYOK | 200 | stop | 529ms | 200 | stop | 487ms |
| `团队/MiniMax-M4` | 团队 BYOK | 200 | stop | 540ms | 200 | stop | 584ms |
| `团队/Qwen3.8-Flash` | 团队 BYOK | 200 | stop | 653ms | 200 | stop | 517ms |
| `团队/Qwen3.8-Flash（采供线专属）` | 团队 BYOK | 200 | stop | 512ms | 200 | stop | 609ms |
| `团队/Qwen3.8-Max-DogFooding` | 团队 BYOK | 200 | stop | 527ms | 200 | stop | 553ms |
| `团队/Qwen3.8-Max-DogFooding #794841` | 团队 BYOK | 200 | stop | 613ms | 200 | stop | 445ms |
| `团队/Qwen3.8-Max-测试` | 团队 BYOK | 200 | stop | 530ms | 200 | stop | 489ms |
| `团队/Qwen3.8-Max（采供线专属）` | 团队 BYOK | 200 | stop | 578ms | 200 | stop | 497ms |
| `团队/Qwen4-Max` | 团队 BYOK | 200 | stop | 446ms | 200 | stop | 553ms |
| `团队/Qwen4-Max-DogFooding-1123` | 团队 BYOK | 200 | stop | 648ms | 200 | stop | 516ms |
| `团队/Qwen4-max` | 团队 BYOK | 200 | stop | 460ms | 200 | stop | 521ms |
| `团队/Step-5` | 团队 BYOK | 200 | stop | 510ms | 200 | stop | 542ms |
| `团队/gpt-6.3-astra-测试` | 团队 BYOK | 200 | stop | 533ms | 200 | stop | 513ms |
| `团队/tingmu专属模式` | 团队 BYOK | 200 | stop | 474ms | 200 | stop | 553ms |
| `团队/tokenswitch测试模式` | 团队 BYOK | 200 | stop | 481ms | 200 | stop | 727ms |
| `团队/ziliu测试2` | 团队 BYOK | 200 | stop | 699ms | 200 | stop | 519ms |
| `团队/千问办公测试-gemini-3.8-flash` | 团队 BYOK | 200 | stop | 669ms | 200 | stop | 522ms |
| `团队/基础` | 团队 BYOK | 200 | stop | 471ms | 200 | stop | 568ms |
| `团队/基础-claude-opus-4-7` | 团队 BYOK | 200 | stop | 516ms | 200 | stop | 478ms |
| `团队/基础-claude-opus-5` | 团队 BYOK | 200 | stop | 522ms | 200 | stop | 522ms |
| `团队/基础-gpt-5.6-sol` | 团队 BYOK | 200 | stop | 705ms | 200 | stop | 521ms |
| `团队/基础-gpt-6-astra` | 团队 BYOK | 200 | stop | 489ms | 200 | stop | 521ms |
| `团队/基础-qwen3.8-max` | 团队 BYOK | 200 | stop | 527ms | 200 | stop | 522ms |
| `团队/基础（Standard）` | 团队 BYOK | 200 | stop | 598ms | 200 | stop | 563ms |
| `团队/旗舰` | 团队 BYOK | 200 | stop | 482ms | 200 | stop | 584ms |
| `团队/旗舰（Ultra）` | 团队 BYOK | 200 | stop | 472ms | 200 | stop | 537ms |
| `团队/机密（Confidential）` | 团队 BYOK | 200 | stop | 757ms | 200 | stop | 511ms |
| `团队/模数预发验证-37594610-多应用模式` | 团队 BYOK | 200 | stop | 670ms | 200 | stop | 604ms |
| `团队/模数预发验证-37594610-模式` | 团队 BYOK | 200 | stop | 522ms | 200 | stop | 516ms |
| `团队/线上化基础-claude-opus-4-7` | 团队 BYOK | 200 | stop | 523ms | 200 | stop | 510ms |
| `团队/线上化基础-gpt-5.6-sol` | 团队 BYOK | 200 | stop | 521ms | 200 | stop | 618ms |
| `团队/线上化基础-gpt-5.6-sol #f2b820` | 团队 BYOK | 200 | stop | 521ms | 200 | stop | 502ms |
| `团队/线上化基础-qwen3.8-max` | 团队 BYOK | 200 | stop | 524ms | 200 | stop | 469ms |
| `团队/预发-Cantus` | 团队 BYOK | 200 | stop | 616ms | 200 | stop | 427ms |
| `团队/预发-Qwen3.7-Plus` | 团队 BYOK | 200 | stop | 679ms | 200 | stop | 550ms |
| `团队/预发-Qwen3.8-Flash1` | 团队 BYOK | 200 | stop | 564ms | 200 | stop | 556ms |
| `团队/预发-Qwen3.8-Max` | 团队 BYOK | 200 | stop | 491ms | 200 | stop | 479ms |
| `团队/预发-Qwen3.8-Max-DogFooding-演练` | 团队 BYOK | 200 | stop | 487ms | 200 | stop | 517ms |
| `团队/预发-Sonus` | 团队 BYOK | 200 | stop | 502ms | 200 | stop | 480ms |
| `团队/预发-基础` | 团队 BYOK | 200 | stop | 468ms | 200 | stop | 692ms |
| `团队/预发-旗舰` | 团队 BYOK | 200 | stop | 516ms | 200 | stop | 612ms |
| `团队/预发-旗舰-TS` | 团队 BYOK | 200 | stop | 584ms | 200 | stop | 561ms |
| `团队/预发-高级` | 团队 BYOK | 200 | stop | 516ms | 200 | stop | 560ms |
| `团队/预发测试模式` | 团队 BYOK | 200 | stop | 412ms | 200 | stop | 645ms |
| `团队/高级` | 团队 BYOK | 200 | stop | 459ms | 200 | stop | 577ms |
| `团队/高级（Pro）` | 团队 BYOK | 200 | stop | 570ms | 200 | stop | 514ms |
| `基础（Standard）` | 企业专属 | 200 | stop | 1209ms | 200 | stop | 1054ms |
| `旗舰（Ultra）` | 企业专属 | 200 | stop | 1840ms | 200 | stop | 2281ms |
| `机密（Confidential）` | 企业专属 | 200 | stop | 1569ms | 200 | stop | 1825ms |
| `高级（Pro）` | 企业专属 | 200 | stop | 1343ms | 200 | stop | 1174ms |

## 说明

- 这次刷测走的是 PAT 账号的 app 传输：PAT 换 jobToken 后，用 Qoder auth WASM 生成 `encrypt_user_info/key`，请求域名为 `api.qoder.sh`，带 `X-Qoder-Region: 2`、`Cosy-ClientType: 5`、`Cosy-Version=1.1.112-hotfix.6` 与 app 的 business/scene/org 头；不是旧 `api3.qoder.sh` 传输。
- 图片输入已额外用 `image_url`（data URL）在 PAT app 传输上实测通过；普通文件需把内容放进文本消息，或作为图片输入。
- 企业专属模型即官方 CLI `qoder --list-models` 展示的 18 个 `mode-…` 模型。
- 团队 BYOK 模型位于 `byok_teams` scene，CLI 常规模型选择器不展示；网关接受其 `source=byokTeams` 并正常对话，因此纳入本次全量测试。
- 三个同名团队模型（`Qwen3.8-Max-DogFooding`、`Auto`、`线上化基础-gpt-5.6-sol`）通过 key 后 6 位后缀区分，全部通过。
- 每个请求都真实发送到上游网关；未使用离线 mock 或缓存回答。

原始结果：`probe/model_matrix.json`（流式）、`probe/model_matrix_nonstream.json`（非流式）；含令牌的数据文件均在忽略目录中。
