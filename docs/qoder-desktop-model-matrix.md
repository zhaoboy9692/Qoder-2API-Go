# Qoder 桌面账号全模型测试矩阵

测试时间：2026-12-21T01:10:40+0800（Asia/Shanghai）。

测试对象：Qoder 生产环境官方设备登录账号（Teams / Alibaba）。令牌由管理员面板发起登录、浏览器点击授权、服务端轮询 `/api/v1/deviceToken/poll` 取得，没有使用手工 PAT。

测试条件：
- 模型来源：测试时 `/v1/models` 返回的完整目录；不是仓库内置静态表。
- 每个模型分别发一次流式、一次非流式请求；相同提示 “Reply with OK only.”，`reasoning_effort=none`，有限输出，无额外重试。
- 成功条件：HTTP 200、至少一段正文内容、存在 `finish_reason`。
- 账号池并发上限为 1，全部请求串行执行。
- 测试记录中所有模型 `credits` 均为 0。

## 汇总

- 目录模型数：82（企业专属 18 + 团队 BYOK 64）。
- 流式通过：82/82；非流式通过：82/82；失败 0。
- 流式延迟：min 461ms / median 717ms / max 2269ms。
- 非流式延迟：min 474ms / median 713ms / max 2248ms。
- 所有成功响应均为 `finish_reason=stop`，正文为 `OK`。

## 全量明细

| 模型 | 组 | 流式 HTTP | 流式 finish | 流式延迟 | 非流式 HTTP | 非流式 finish | 非流式延迟 |
| --- | --- | ---: | --- | ---: | ---: | --- | ---: |
| `DeepSeek-Flash` | 企业专属 | 200 | stop | 865ms | 200 | stop | 659ms |
| `DeepSeek-V4-Pro` | 企业专属 | 200 | stop | 1571ms | 200 | stop | 1445ms |
| `Deepseek-V4.1-Flash-1017` | 企业专属 | 200 | stop | 818ms | 200 | stop | 840ms |
| `Deepseek-V4.1-Flash-1214` | 企业专属 | 200 | stop | 1431ms | 200 | stop | 738ms |
| `GLM-5.3-Flash` | 企业专属 | 200 | stop | 1555ms | 200 | stop | 1360ms |
| `GLM-5.4` | 企业专属 | 200 | stop | 1187ms | 200 | stop | 1962ms |
| `Kimi-K3.1-Pro` | 企业专属 | 200 | stop | 2269ms | 200 | stop | 2248ms |
| `Ling-3.1-flash` | 企业专属 | 200 | stop | 1524ms | 200 | stop | 1485ms |
| `Ling-3.2-air` | 企业专属 | 200 | stop | 1011ms | 200 | stop | 998ms |
| `MiniMax-M3.1-Flash` | 企业专属 | 200 | stop | 1466ms | 200 | stop | 1225ms |
| `MiniMax-M4` | 企业专属 | 200 | stop | 1186ms | 200 | stop | 1292ms |
| `Qwen3.8-Flash` | 企业专属 | 200 | stop | 936ms | 200 | stop | 1184ms |
| `Qwen4-Max` | 企业专属 | 200 | stop | 1713ms | 200 | stop | 1505ms |
| `Step-5` | 企业专属 | 200 | stop | 1022ms | 200 | stop | 977ms |
| `团队/Aria` | 团队 BYOK | 200 | stop | 853ms | 200 | stop | 659ms |
| `团队/Auto` | 团队 BYOK | 200 | stop | 617ms | 200 | stop | 832ms |
| `团队/Auto #4de254` | 团队 BYOK | 200 | stop | 744ms | 200 | stop | 692ms |
| `团队/Auto-预发-演练` | 团队 BYOK | 200 | stop | 718ms | 200 | stop | 527ms |
| `团队/Auto-预发测试-1130` | 团队 BYOK | 200 | stop | 1023ms | 200 | stop | 738ms |
| `团队/DeepSeek-Flash` | 团队 BYOK | 200 | stop | 1056ms | 200 | stop | 619ms |
| `团队/DeepSeek-V4-Pro` | 团队 BYOK | 200 | stop | 638ms | 200 | stop | 639ms |
| `团队/DeepSeek-V4-Pro（采供线专属）` | 团队 BYOK | 200 | stop | 789ms | 200 | stop | 680ms |
| `团队/Deepseek-V4.1-Flash-1017` | 团队 BYOK | 200 | stop | 621ms | 200 | stop | 637ms |
| `团队/Deepseek-V4.1-Flash-1214` | 团队 BYOK | 200 | stop | 645ms | 200 | stop | 594ms |
| `团队/Dogfooding` | 团队 BYOK | 200 | stop | 784ms | 200 | stop | 614ms |
| `团队/GLM 5.2（采供线专属）` | 团队 BYOK | 200 | stop | 545ms | 200 | stop | 642ms |
| `团队/GLM-5.3-Flash` | 团队 BYOK | 200 | stop | 685ms | 200 | stop | 607ms |
| `团队/GLM-5.4` | 团队 BYOK | 200 | stop | 598ms | 200 | stop | 571ms |
| `团队/Kimi 2.6（采供线专属）` | 团队 BYOK | 200 | stop | 685ms | 200 | stop | 675ms |
| `团队/Kimi-K3.1-Pro` | 团队 BYOK | 200 | stop | 521ms | 200 | stop | 637ms |
| `团队/Ling-3.1-flash` | 团队 BYOK | 200 | stop | 715ms | 200 | stop | 872ms |
| `团队/Ling-3.2-air` | 团队 BYOK | 200 | stop | 619ms | 200 | stop | 996ms |
| `团队/MiniMax-M3.1-Flash` | 团队 BYOK | 200 | stop | 614ms | 200 | stop | 616ms |
| `团队/MiniMax-M4` | 团队 BYOK | 200 | stop | 794ms | 200 | stop | 921ms |
| `团队/Qwen3.8-Flash` | 团队 BYOK | 200 | stop | 562ms | 200 | stop | 736ms |
| `团队/Qwen3.8-Flash（采供线专属）` | 团队 BYOK | 200 | stop | 465ms | 200 | stop | 736ms |
| `团队/Qwen3.8-Max-DogFooding` | 团队 BYOK | 200 | stop | 707ms | 200 | stop | 777ms |
| `团队/Qwen3.8-Max-DogFooding #794841` | 团队 BYOK | 200 | stop | 476ms | 200 | stop | 807ms |
| `团队/Qwen3.8-Max-测试` | 团队 BYOK | 200 | stop | 905ms | 200 | stop | 948ms |
| `团队/Qwen3.8-Max（采供线专属）` | 团队 BYOK | 200 | stop | 786ms | 200 | stop | 773ms |
| `团队/Qwen4-Max` | 团队 BYOK | 200 | stop | 782ms | 200 | stop | 645ms |
| `团队/Qwen4-Max-DogFooding-1123` | 团队 BYOK | 200 | stop | 716ms | 200 | stop | 771ms |
| `团队/Qwen4-max` | 团队 BYOK | 200 | stop | 620ms | 200 | stop | 832ms |
| `团队/Step-5` | 团队 BYOK | 200 | stop | 574ms | 200 | stop | 1183ms |
| `团队/gpt-6.3-astra-测试` | 团队 BYOK | 200 | stop | 478ms | 200 | stop | 761ms |
| `团队/tingmu专属模式` | 团队 BYOK | 200 | stop | 673ms | 200 | stop | 711ms |
| `团队/tokenswitch测试模式` | 团队 BYOK | 200 | stop | 1121ms | 200 | stop | 750ms |
| `团队/ziliu测试2` | 团队 BYOK | 200 | stop | 590ms | 200 | stop | 713ms |
| `团队/千问办公测试-gemini-3.8-flash` | 团队 BYOK | 200 | stop | 865ms | 200 | stop | 893ms |
| `团队/基础` | 团队 BYOK | 200 | stop | 896ms | 200 | stop | 766ms |
| `团队/基础-claude-opus-4-7` | 团队 BYOK | 200 | stop | 857ms | 200 | stop | 881ms |
| `团队/基础-claude-opus-5` | 团队 BYOK | 200 | stop | 613ms | 200 | stop | 560ms |
| `团队/基础-gpt-5.6-sol` | 团队 BYOK | 200 | stop | 556ms | 200 | stop | 493ms |
| `团队/基础-gpt-6-astra` | 团队 BYOK | 200 | stop | 461ms | 200 | stop | 574ms |
| `团队/基础-qwen3.8-max` | 团队 BYOK | 200 | stop | 557ms | 200 | stop | 713ms |
| `团队/基础（Standard）` | 团队 BYOK | 200 | stop | 531ms | 200 | stop | 906ms |
| `团队/旗舰` | 团队 BYOK | 200 | stop | 724ms | 200 | stop | 683ms |
| `团队/旗舰（Ultra）` | 团队 BYOK | 200 | stop | 849ms | 200 | stop | 661ms |
| `团队/机密（Confidential）` | 团队 BYOK | 200 | stop | 542ms | 200 | stop | 565ms |
| `团队/模数预发验证-37594610-多应用模式` | 团队 BYOK | 200 | stop | 567ms | 200 | stop | 688ms |
| `团队/模数预发验证-37594610-模式` | 团队 BYOK | 200 | stop | 513ms | 200 | stop | 561ms |
| `团队/线上化基础-claude-opus-4-7` | 团队 BYOK | 200 | stop | 809ms | 200 | stop | 653ms |
| `团队/线上化基础-gpt-5.6-sol` | 团队 BYOK | 200 | stop | 793ms | 200 | stop | 573ms |
| `团队/线上化基础-gpt-5.6-sol #f2b820` | 团队 BYOK | 200 | stop | 516ms | 200 | stop | 661ms |
| `团队/线上化基础-qwen3.8-max` | 团队 BYOK | 200 | stop | 557ms | 200 | stop | 584ms |
| `团队/预发-Cantus` | 团队 BYOK | 200 | stop | 674ms | 200 | stop | 618ms |
| `团队/预发-Qwen3.7-Plus` | 团队 BYOK | 200 | stop | 766ms | 200 | stop | 734ms |
| `团队/预发-Qwen3.8-Flash1` | 团队 BYOK | 200 | stop | 639ms | 200 | stop | 644ms |
| `团队/预发-Qwen3.8-Max` | 团队 BYOK | 200 | stop | 874ms | 200 | stop | 576ms |
| `团队/预发-Qwen3.8-Max-DogFooding-演练` | 团队 BYOK | 200 | stop | 491ms | 200 | stop | 628ms |
| `团队/预发-Sonus` | 团队 BYOK | 200 | stop | 704ms | 200 | stop | 724ms |
| `团队/预发-基础` | 团队 BYOK | 200 | stop | 676ms | 200 | stop | 823ms |
| `团队/预发-旗舰` | 团队 BYOK | 200 | stop | 994ms | 200 | stop | 525ms |
| `团队/预发-旗舰-TS` | 团队 BYOK | 200 | stop | 675ms | 200 | stop | 508ms |
| `团队/预发-高级` | 团队 BYOK | 200 | stop | 523ms | 200 | stop | 501ms |
| `团队/预发测试模式` | 团队 BYOK | 200 | stop | 604ms | 200 | stop | 666ms |
| `团队/高级` | 团队 BYOK | 200 | stop | 586ms | 200 | stop | 666ms |
| `团队/高级（Pro）` | 团队 BYOK | 200 | stop | 1133ms | 200 | stop | 474ms |
| `基础（Standard）` | 企业专属 | 200 | stop | 1114ms | 200 | stop | 1133ms |
| `旗舰（Ultra）` | 企业专属 | 200 | stop | 2039ms | 200 | stop | 1613ms |
| `机密（Confidential）` | 企业专属 | 200 | stop | 1499ms | 200 | stop | 1603ms |
| `高级（Pro）` | 企业专属 | 200 | stop | 1088ms | 200 | stop | 1003ms |

## 说明

- 企业专属模型即官方 CLI `qoder --list-models` 展示的 18 个 `mode-…` 模型。
- 团队 BYOK 模型位于 `byok_teams` scene，CLI 常规模型选择器不展示；网关接受其 `source=byokTeams` 并正常对话，因此纳入本次全量测试。
- 三个同名团队模型（`Qwen3.8-Max-DogFooding`、`Auto`、`线上化基础-gpt-5.6-sol`）通过 key 后 6 位后缀区分，全部通过。
- 每个请求都真实发送到上游网关；未使用离线 mock 或缓存回答。

原始结果：`probe/model_matrix.json`（流式）、`probe/model_matrix_nonstream.json`（非流式）；含令牌的数据文件均在忽略目录中。
