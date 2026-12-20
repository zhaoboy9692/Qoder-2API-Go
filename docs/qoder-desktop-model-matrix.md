# Qoder 桌面账号全模型测试矩阵

测试时间：2026-12-21T00:35:40+0800（Asia/Shanghai）。

测试对象：Qoder 桌面/CLI 账号（Teams / Alibaba），通过本仓库的 `desktop` 认证模式与本地 OpenAI 兼容接口。未使用 PAT。

测试条件：
- 模型来源：测试时 `/v1/models` 返回的完整目录；不是仓库内置的静态模型表。
- 每个模型分别发一次流式、一次非流式请求；请求相同提示 “Reply with OK only.”，`reasoning_effort=none`，有限输出，无额外重试。
- 成功条件：HTTP 200、至少一段正文内容、存在 `finish_reason`。
- 账号池并发上限为 1，全部请求串行执行，避免触发上游并发限制。
- 账号属企业/团队，测试记录中所有模型 `credits` 均为 0。

## 汇总

- 目录模型数：82（企业专属 18 + 团队 BYOK 64）；同名团队模型通过 key 后 6 位区分。
- 流式：82/82 通过；非流式：82/82 通过；失败 0。
- 流式延迟：min 455ms / median 646ms / max 2372ms。
- 非流式延迟：min 469ms / median 628ms / max 4429ms。
- 所有成功响应均为 `finish_reason=stop`，正文为 `OK`。

## 全量明细

| 模型 | 组 | 流式 HTTP | 流式 finish | 流式延迟 | 非流式 HTTP | 非流式 finish | 非流式延迟 |
| --- | --- | ---: | --- | ---: | ---: | --- | ---: |
| `DeepSeek-Flash` | 企业专属 | 200 | stop | 801ms | 200 | stop | 4429ms |
| `DeepSeek-V4-Pro` | 企业专属 | 200 | stop | 1439ms | 200 | stop | 1572ms |
| `Deepseek-V4.1-Flash-1017` | 企业专属 | 200 | stop | 932ms | 200 | stop | 969ms |
| `Deepseek-V4.1-Flash-1214` | 企业专属 | 200 | stop | 929ms | 200 | stop | 725ms |
| `GLM-5.3-Flash` | 企业专属 | 200 | stop | 2015ms | 200 | stop | 1451ms |
| `GLM-5.4` | 企业专属 | 200 | stop | 1180ms | 200 | stop | 1568ms |
| `Kimi-K3.1-Pro` | 企业专属 | 200 | stop | 2372ms | 200 | stop | 2277ms |
| `Ling-3.1-flash` | 企业专属 | 200 | stop | 1664ms | 200 | stop | 1448ms |
| `Ling-3.2-air` | 企业专属 | 200 | stop | 999ms | 200 | stop | 1214ms |
| `MiniMax-M3.1-Flash` | 企业专属 | 200 | stop | 1199ms | 200 | stop | 1878ms |
| `MiniMax-M4` | 企业专属 | 200 | stop | 1191ms | 200 | stop | 1140ms |
| `Qwen3.8-Flash` | 企业专属 | 200 | stop | 1237ms | 200 | stop | 1067ms |
| `Qwen4-Max` | 企业专属 | 200 | stop | 1600ms | 200 | stop | 1452ms |
| `Step-5` | 企业专属 | 200 | stop | 1051ms | 200 | stop | 1047ms |
| `团队/Aria` | 团队 BYOK | 200 | stop | 679ms | 200 | stop | 654ms |
| `团队/Auto` | 团队 BYOK | 200 | stop | 664ms | 200 | stop | 587ms |
| `团队/Auto #4de254` | 团队 BYOK | 200 | stop | 586ms | 200 | stop | 753ms |
| `团队/Auto-预发-演练` | 团队 BYOK | 200 | stop | 455ms | 200 | stop | 808ms |
| `团队/Auto-预发测试-1130` | 团队 BYOK | 200 | stop | 487ms | 200 | stop | 545ms |
| `团队/DeepSeek-Flash` | 团队 BYOK | 200 | stop | 611ms | 200 | stop | 637ms |
| `团队/DeepSeek-V4-Pro` | 团队 BYOK | 200 | stop | 659ms | 200 | stop | 558ms |
| `团队/DeepSeek-V4-Pro（采供线专属）` | 团队 BYOK | 200 | stop | 618ms | 200 | stop | 594ms |
| `团队/Deepseek-V4.1-Flash-1017` | 团队 BYOK | 200 | stop | 662ms | 200 | stop | 620ms |
| `团队/Deepseek-V4.1-Flash-1214` | 团队 BYOK | 200 | stop | 557ms | 200 | stop | 619ms |
| `团队/Dogfooding` | 团队 BYOK | 200 | stop | 586ms | 200 | stop | 745ms |
| `团队/GLM 5.2（采供线专属）` | 团队 BYOK | 200 | stop | 539ms | 200 | stop | 521ms |
| `团队/GLM-5.3-Flash` | 团队 BYOK | 200 | stop | 696ms | 200 | stop | 728ms |
| `团队/GLM-5.4` | 团队 BYOK | 200 | stop | 603ms | 200 | stop | 519ms |
| `团队/Kimi 2.6（采供线专属）` | 团队 BYOK | 200 | stop | 837ms | 200 | stop | 584ms |
| `团队/Kimi-K3.1-Pro` | 团队 BYOK | 200 | stop | 649ms | 200 | stop | 537ms |
| `团队/Ling-3.1-flash` | 团队 BYOK | 200 | stop | 535ms | 200 | stop | 537ms |
| `团队/Ling-3.2-air` | 团队 BYOK | 200 | stop | 522ms | 200 | stop | 625ms |
| `团队/MiniMax-M3.1-Flash` | 团队 BYOK | 200 | stop | 589ms | 200 | stop | 565ms |
| `团队/MiniMax-M4` | 团队 BYOK | 200 | stop | 724ms | 200 | stop | 703ms |
| `团队/Qwen3.8-Flash` | 团队 BYOK | 200 | stop | 590ms | 200 | stop | 524ms |
| `团队/Qwen3.8-Flash（采供线专属）` | 团队 BYOK | 200 | stop | 517ms | 200 | stop | 625ms |
| `团队/Qwen3.8-Max-DogFooding` | 团队 BYOK | 200 | stop | 568ms | 200 | stop | 611ms |
| `团队/Qwen3.8-Max-DogFooding #794841` | 团队 BYOK | 200 | stop | 856ms | 200 | stop | 566ms |
| `团队/Qwen3.8-Max-测试` | 团队 BYOK | 200 | stop | 522ms | 200 | stop | 511ms |
| `团队/Qwen3.8-Max（采供线专属）` | 团队 BYOK | 200 | stop | 537ms | 200 | stop | 632ms |
| `团队/Qwen4-Max` | 团队 BYOK | 200 | stop | 588ms | 200 | stop | 1060ms |
| `团队/Qwen4-Max-DogFooding-1123` | 团队 BYOK | 200 | stop | 602ms | 200 | stop | 510ms |
| `团队/Qwen4-max` | 团队 BYOK | 200 | stop | 600ms | 200 | stop | 615ms |
| `团队/Step-5` | 团队 BYOK | 200 | stop | 606ms | 200 | stop | 615ms |
| `团队/gpt-6.3-astra-测试` | 团队 BYOK | 200 | stop | 597ms | 200 | stop | 698ms |
| `团队/tingmu专属模式` | 团队 BYOK | 200 | stop | 644ms | 200 | stop | 469ms |
| `团队/tokenswitch测试模式` | 团队 BYOK | 200 | stop | 847ms | 200 | stop | 506ms |
| `团队/ziliu测试2` | 团队 BYOK | 200 | stop | 721ms | 200 | stop | 756ms |
| `团队/千问办公测试-gemini-3.8-flash` | 团队 BYOK | 200 | stop | 558ms | 200 | stop | 644ms |
| `团队/基础` | 团队 BYOK | 200 | stop | 635ms | 200 | stop | 705ms |
| `团队/基础-claude-opus-4-7` | 团队 BYOK | 200 | stop | 612ms | 200 | stop | 833ms |
| `团队/基础-claude-opus-5` | 团队 BYOK | 200 | stop | 605ms | 200 | stop | 606ms |
| `团队/基础-gpt-5.6-sol` | 团队 BYOK | 200 | stop | 608ms | 200 | stop | 636ms |
| `团队/基础-gpt-6-astra` | 团队 BYOK | 200 | stop | 633ms | 200 | stop | 529ms |
| `团队/基础-qwen3.8-max` | 团队 BYOK | 200 | stop | 659ms | 200 | stop | 515ms |
| `团队/基础（Standard）` | 团队 BYOK | 200 | stop | 571ms | 200 | stop | 530ms |
| `团队/旗舰` | 团队 BYOK | 200 | stop | 752ms | 200 | stop | 522ms |
| `团队/旗舰（Ultra）` | 团队 BYOK | 200 | stop | 953ms | 200 | stop | 753ms |
| `团队/机密（Confidential）` | 团队 BYOK | 200 | stop | 635ms | 200 | stop | 611ms |
| `团队/模数预发验证-37594610-多应用模式` | 团队 BYOK | 200 | stop | 640ms | 200 | stop | 566ms |
| `团队/模数预发验证-37594610-模式` | 团队 BYOK | 200 | stop | 867ms | 200 | stop | 480ms |
| `团队/线上化基础-claude-opus-4-7` | 团队 BYOK | 200 | stop | 670ms | 200 | stop | 576ms |
| `团队/线上化基础-gpt-5.6-sol` | 团队 BYOK | 200 | stop | 521ms | 200 | stop | 574ms |
| `团队/线上化基础-gpt-5.6-sol #f2b820` | 团队 BYOK | 200 | stop | 521ms | 200 | stop | 729ms |
| `团队/线上化基础-qwen3.8-max` | 团队 BYOK | 200 | stop | 572ms | 200 | stop | 625ms |
| `团队/预发-Cantus` | 团队 BYOK | 200 | stop | 594ms | 200 | stop | 530ms |
| `团队/预发-Qwen3.7-Plus` | 团队 BYOK | 200 | stop | 1137ms | 200 | stop | 688ms |
| `团队/预发-Qwen3.8-Flash1` | 团队 BYOK | 200 | stop | 504ms | 200 | stop | 511ms |
| `团队/预发-Qwen3.8-Max` | 团队 BYOK | 200 | stop | 718ms | 200 | stop | 986ms |
| `团队/预发-Qwen3.8-Max-DogFooding-演练` | 团队 BYOK | 200 | stop | 792ms | 200 | stop | 610ms |
| `团队/预发-Sonus` | 团队 BYOK | 200 | stop | 707ms | 200 | stop | 632ms |
| `团队/预发-基础` | 团队 BYOK | 200 | stop | 518ms | 200 | stop | 867ms |
| `团队/预发-旗舰` | 团队 BYOK | 200 | stop | 720ms | 200 | stop | 696ms |
| `团队/预发-旗舰-TS` | 团队 BYOK | 200 | stop | 534ms | 200 | stop | 553ms |
| `团队/预发-高级` | 团队 BYOK | 200 | stop | 538ms | 200 | stop | 819ms |
| `团队/预发测试模式` | 团队 BYOK | 200 | stop | 615ms | 200 | stop | 542ms |
| `团队/高级` | 团队 BYOK | 200 | stop | 723ms | 200 | stop | 517ms |
| `团队/高级（Pro）` | 团队 BYOK | 200 | stop | 860ms | 200 | stop | 539ms |
| `基础（Standard）` | 企业专属 | 200 | stop | 1228ms | 200 | stop | 1078ms |
| `旗舰（Ultra）` | 企业专属 | 200 | stop | 1569ms | 200 | stop | 1816ms |
| `机密（Confidential）` | 企业专属 | 200 | stop | 1931ms | 200 | stop | 1905ms |
| `高级（Pro）` | 企业专属 | 200 | stop | 1203ms | 200 | stop | 1144ms |

## 说明

- 企业专属模型即官方 CLI `qoder --list-models` 展示的 18 个 `mode-…` 模型。
- 团队 BYOK 模型在原始目录的 `byok_teams` scene 中，CLI 的模型选择列表不展示；网关仍接受其 `source=byokTeams` 且可正常对话，因此一并纳入本次全量测试。
- 三个同名团队模型（`Qwen3.8-Max-DogFooding`、`Auto`、`线上化基础-gpt-5.6-sol` 各出现两次）通过各自 key 的后 6 位后缀区分；全部测试通过。
- 每个请求都真实发送到上游网关；未使用离线 mock 或缓存回答。结果 JSON 保留在本地 `probe/`，不入库。

原始结果文件：`probe/model_matrix.json`（流式）、`probe/model_matrix_nonstream.json`（非流式）；抓包/日志包含敏感令牌，均不提交。
