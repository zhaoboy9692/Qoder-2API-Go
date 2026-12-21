# Qoder 桌面账号全模型测试矩阵

测试时间：2026-12-21T10:37:33+0800（Asia/Shanghai）。

测试对象：用户提供的 **PAT 账号**（Teams / Alibaba）。PAT 换取 jobToken 后，由 Go 原生 `auth.GenerateAppRuntimeFields` 生成 app 运行时 `encrypt_user_info/key`，再走 **app 传输**（`api.qoder.sh` + `X-Qoder-Region: 2` + app Cosy 头）。不依赖 Node、Qoder.app 或外部 WASM 文件。

测试条件：
- 模型来源：测试时 `/v1/models` 返回的完整目录；模型目录请求也走 app 传输。
- 每个模型分别发一次流式、一次非流式请求；相同提示 “Reply with OK only.”，`reasoning_effort=none`，有限输出，无额外重试。
- 成功条件：HTTP 200、至少一段正文内容、存在 `finish_reason`。
- 账号池并发上限为 1，全部请求串行执行。
- 测试记录中所有模型 `credits` 均为 0。

## 汇总

- 目录模型数：82（企业专属 18 + 团队 BYOK 64）。
- 流式通过：82/82；非流式通过：82/82；失败 0。
- 流式延迟：min 562ms / median 949ms / max 24221ms。
- 非流式延迟：min 588ms / median 871ms / max 3213ms。
- 所有成功响应均为 `finish_reason=stop`，正文为 `OK`。

## 全量明细

| 模型 | 组 | 流式 HTTP | 流式 finish | 流式延迟 | 非流式 HTTP | 非流式 finish | 非流式延迟 |
| --- | --- | ---: | --- | ---: | ---: | --- | ---: |
| `DeepSeek-Flash` | 企业专属 | 200 | stop | 3832ms | 200 | stop | 651ms |
| `DeepSeek-V4-Pro` | 企业专属 | 200 | stop | 1497ms | 200 | stop | 1401ms |
| `Deepseek-V4.1-Flash-1017` | 企业专属 | 200 | stop | 855ms | 200 | stop | 1008ms |
| `Deepseek-V4.1-Flash-1214` | 企业专属 | 200 | stop | 1755ms | 200 | stop | 1129ms |
| `GLM-5.3-Flash` | 企业专属 | 200 | stop | 1837ms | 200 | stop | 2583ms |
| `GLM-5.4` | 企业专属 | 200 | stop | 2057ms | 200 | stop | 3213ms |
| `Kimi-K3.1-Pro` | 企业专属 | 200 | stop | 3181ms | 200 | stop | 2068ms |
| `Ling-3.1-flash` | 企业专属 | 200 | stop | 1499ms | 200 | stop | 1315ms |
| `Ling-3.2-air` | 企业专属 | 200 | stop | 1046ms | 200 | stop | 1106ms |
| `MiniMax-M3.1-Flash` | 企业专属 | 200 | stop | 2503ms | 200 | stop | 1208ms |
| `MiniMax-M4` | 企业专属 | 200 | stop | 1197ms | 200 | stop | 1596ms |
| `Qwen3.8-Flash` | 企业专属 | 200 | stop | 1071ms | 200 | stop | 1402ms |
| `Qwen4-Max` | 企业专属 | 200 | stop | 24221ms | 200 | stop | 1732ms |
| `Step-5` | 企业专属 | 200 | stop | 1099ms | 200 | stop | 918ms |
| `团队/Aria` | 团队 BYOK | 200 | stop | 749ms | 200 | stop | 611ms |
| `团队/Auto` | 团队 BYOK | 200 | stop | 655ms | 200 | stop | 894ms |
| `团队/Auto #4de254` | 团队 BYOK | 200 | stop | 1548ms | 200 | stop | 680ms |
| `团队/Auto-预发-演练` | 团队 BYOK | 200 | stop | 1549ms | 200 | stop | 2093ms |
| `团队/Auto-预发测试-1130` | 团队 BYOK | 200 | stop | 1212ms | 200 | stop | 808ms |
| `团队/DeepSeek-Flash` | 团队 BYOK | 200 | stop | 625ms | 200 | stop | 813ms |
| `团队/DeepSeek-V4-Pro` | 团队 BYOK | 200 | stop | 686ms | 200 | stop | 1123ms |
| `团队/DeepSeek-V4-Pro（采供线专属）` | 团队 BYOK | 200 | stop | 838ms | 200 | stop | 640ms |
| `团队/Deepseek-V4.1-Flash-1017` | 团队 BYOK | 200 | stop | 1940ms | 200 | stop | 1030ms |
| `团队/Deepseek-V4.1-Flash-1214` | 团队 BYOK | 200 | stop | 1611ms | 200 | stop | 878ms |
| `团队/Dogfooding` | 团队 BYOK | 200 | stop | 856ms | 200 | stop | 1734ms |
| `团队/GLM 5.2（采供线专属）` | 团队 BYOK | 200 | stop | 1019ms | 200 | stop | 813ms |
| `团队/GLM-5.3-Flash` | 团队 BYOK | 200 | stop | 833ms | 200 | stop | 1044ms |
| `团队/GLM-5.4` | 团队 BYOK | 200 | stop | 759ms | 200 | stop | 818ms |
| `团队/Kimi 2.6（采供线专属）` | 团队 BYOK | 200 | stop | 631ms | 200 | stop | 670ms |
| `团队/Kimi-K3.1-Pro` | 团队 BYOK | 200 | stop | 808ms | 200 | stop | 1550ms |
| `团队/Ling-3.1-flash` | 团队 BYOK | 200 | stop | 703ms | 200 | stop | 691ms |
| `团队/Ling-3.2-air` | 团队 BYOK | 200 | stop | 1681ms | 200 | stop | 1169ms |
| `团队/MiniMax-M3.1-Flash` | 团队 BYOK | 200 | stop | 564ms | 200 | stop | 2288ms |
| `团队/MiniMax-M4` | 团队 BYOK | 200 | stop | 708ms | 200 | stop | 1090ms |
| `团队/Qwen3.8-Flash` | 团队 BYOK | 200 | stop | 1642ms | 200 | stop | 873ms |
| `团队/Qwen3.8-Flash（采供线专属）` | 团队 BYOK | 200 | stop | 4652ms | 200 | stop | 1249ms |
| `团队/Qwen3.8-Max-DogFooding` | 团队 BYOK | 200 | stop | 3021ms | 200 | stop | 675ms |
| `团队/Qwen3.8-Max-DogFooding #794841` | 团队 BYOK | 200 | stop | 890ms | 200 | stop | 1058ms |
| `团队/Qwen3.8-Max-测试` | 团队 BYOK | 200 | stop | 1157ms | 200 | stop | 972ms |
| `团队/Qwen3.8-Max（采供线专属）` | 团队 BYOK | 200 | stop | 723ms | 200 | stop | 645ms |
| `团队/Qwen4-Max` | 团队 BYOK | 200 | stop | 947ms | 200 | stop | 695ms |
| `团队/Qwen4-Max-DogFooding-1123` | 团队 BYOK | 200 | stop | 2105ms | 200 | stop | 940ms |
| `团队/Qwen4-max` | 团队 BYOK | 200 | stop | 955ms | 200 | stop | 610ms |
| `团队/Step-5` | 团队 BYOK | 200 | stop | 806ms | 200 | stop | 639ms |
| `团队/gpt-6.3-astra-测试` | 团队 BYOK | 200 | stop | 781ms | 200 | stop | 2872ms |
| `团队/tingmu专属模式` | 团队 BYOK | 200 | stop | 952ms | 200 | stop | 1431ms |
| `团队/tokenswitch测试模式` | 团队 BYOK | 200 | stop | 1423ms | 200 | stop | 594ms |
| `团队/ziliu测试2` | 团队 BYOK | 200 | stop | 919ms | 200 | stop | 618ms |
| `团队/千问办公测试-gemini-3.8-flash` | 团队 BYOK | 200 | stop | 699ms | 200 | stop | 866ms |
| `团队/基础` | 团队 BYOK | 200 | stop | 699ms | 200 | stop | 710ms |
| `团队/基础-claude-opus-4-7` | 团队 BYOK | 200 | stop | 860ms | 200 | stop | 935ms |
| `团队/基础-claude-opus-5` | 团队 BYOK | 200 | stop | 697ms | 200 | stop | 806ms |
| `团队/基础-gpt-5.6-sol` | 团队 BYOK | 200 | stop | 739ms | 200 | stop | 793ms |
| `团队/基础-gpt-6-astra` | 团队 BYOK | 200 | stop | 1062ms | 200 | stop | 1040ms |
| `团队/基础-qwen3.8-max` | 团队 BYOK | 200 | stop | 711ms | 200 | stop | 650ms |
| `团队/基础（Standard）` | 团队 BYOK | 200 | stop | 833ms | 200 | stop | 870ms |
| `团队/旗舰` | 团队 BYOK | 200 | stop | 628ms | 200 | stop | 660ms |
| `团队/旗舰（Ultra）` | 团队 BYOK | 200 | stop | 710ms | 200 | stop | 638ms |
| `团队/机密（Confidential）` | 团队 BYOK | 200 | stop | 1773ms | 200 | stop | 743ms |
| `团队/模数预发验证-37594610-多应用模式` | 团队 BYOK | 200 | stop | 699ms | 200 | stop | 851ms |
| `团队/模数预发验证-37594610-模式` | 团队 BYOK | 200 | stop | 928ms | 200 | stop | 1280ms |
| `团队/线上化基础-claude-opus-4-7` | 团队 BYOK | 200 | stop | 763ms | 200 | stop | 1213ms |
| `团队/线上化基础-gpt-5.6-sol` | 团队 BYOK | 200 | stop | 639ms | 200 | stop | 844ms |
| `团队/线上化基础-gpt-5.6-sol #f2b820` | 团队 BYOK | 200 | stop | 830ms | 200 | stop | 625ms |
| `团队/线上化基础-qwen3.8-max` | 团队 BYOK | 200 | stop | 586ms | 200 | stop | 722ms |
| `团队/预发-Cantus` | 团队 BYOK | 200 | stop | 981ms | 200 | stop | 791ms |
| `团队/预发-Qwen3.7-Plus` | 团队 BYOK | 200 | stop | 1538ms | 200 | stop | 634ms |
| `团队/预发-Qwen3.8-Flash1` | 团队 BYOK | 200 | stop | 1304ms | 200 | stop | 716ms |
| `团队/预发-Qwen3.8-Max` | 团队 BYOK | 200 | stop | 1136ms | 200 | stop | 774ms |
| `团队/预发-Qwen3.8-Max-DogFooding-演练` | 团队 BYOK | 200 | stop | 1378ms | 200 | stop | 1415ms |
| `团队/预发-Sonus` | 团队 BYOK | 200 | stop | 1262ms | 200 | stop | 588ms |
| `团队/预发-基础` | 团队 BYOK | 200 | stop | 582ms | 200 | stop | 1327ms |
| `团队/预发-旗舰` | 团队 BYOK | 200 | stop | 732ms | 200 | stop | 670ms |
| `团队/预发-旗舰-TS` | 团队 BYOK | 200 | stop | 641ms | 200 | stop | 752ms |
| `团队/预发-高级` | 团队 BYOK | 200 | stop | 1050ms | 200 | stop | 733ms |
| `团队/预发测试模式` | 团队 BYOK | 200 | stop | 789ms | 200 | stop | 610ms |
| `团队/高级` | 团队 BYOK | 200 | stop | 562ms | 200 | stop | 713ms |
| `团队/高级（Pro）` | 团队 BYOK | 200 | stop | 855ms | 200 | stop | 607ms |
| `基础（Standard）` | 企业专属 | 200 | stop | 1124ms | 200 | stop | 1149ms |
| `旗舰（Ultra）` | 企业专属 | 200 | stop | 1580ms | 200 | stop | 1564ms |
| `机密（Confidential）` | 企业专属 | 200 | stop | 1635ms | 200 | stop | 1705ms |
| `高级（Pro）` | 企业专属 | 200 | stop | 1266ms | 200 | stop | 916ms |

## 说明

- 这次刷测走的是 PAT 账号的 app 传输：PAT 换 jobToken 后，由纯 Go 生成 `encrypt_user_info/key`，请求域名为 `api.qoder.sh`，带 `X-Qoder-Region: 2`、`Cosy-ClientType: 5`、`Cosy-Version=1.1.112-hotfix.6` 与 app 的 business/scene/org 头；不是旧 `api3.qoder.sh` 传输。
- 图片输入已额外用 `image_url`（data URL）在 PAT app 传输上实测通过；普通文件需把内容放进文本消息，或作为图片输入。
- 企业专属模型即官方 CLI `qoder --list-models` 展示的 18 个 `mode-…` 模型。
- 团队 BYOK 模型位于 `byok_teams` scene，CLI 常规模型选择器不展示；网关接受其 `source=byokTeams` 并正常对话，因此纳入本次全量测试。
- 三个同名团队模型（`Qwen3.8-Max-DogFooding`、`Auto`、`线上化基础-gpt-5.6-sol`）通过 key 后 6 位后缀区分，全部通过。
- 每个请求都真实发送到上游网关；未使用离线 mock 或缓存回答。

原始结果：`probe/model_matrix.json`（流式）、`probe/model_matrix_nonstream.json`（非流式）；含令牌的数据文件均在忽略目录中。
