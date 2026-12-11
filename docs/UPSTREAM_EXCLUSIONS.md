# 上游合并排除列表

适用范围为 Wei-Shaw 主上游、DeanZFC 第二上游及 ranxi2001 第三上游。

| 功能 | 排除范围 | 必须保留 |
| --- | --- | --- |
| 共享账号池 | 两个 fork 的共享账号池页面、API、调度、权限、计费和专属迁移。 | 普通账号池、账号代理池及无关供应商钱包。 |
| 生图二开 | 两个 fork 的生图、编辑、批量任务二开及对应界面、入口、路由、队列、计费、文档和测试。 | Wei-Shaw 原生生图、编辑、异步单图及批量生图。图片输入和视觉理解继续保留。 |

机器检查按 Wei-Shaw 当前合并基线验证批量生图专属文件和共用文件的接线。对其他生图差异，逐段检查来源，保留同一文件内的非生图修复。审查输出仍使用 `excluded_batch_image_paths` 记录生图二开排除路径，以便读旧报告。

历史迁移与校验和保持兼容。两个 fork 的新增迁移若与现有迁移或主上游撞号，需审查 DDL 及依赖、保留已发布文件，并验证从空库和现有库升级。


## 2026-12-08 第二上游冲突集中修复（20261208T163001Z-421526，第 1/3 轮）

使用本地引用核对三个来源的提交记录和双方差异：`upstream/main=fa5fcab5f0`、`overdraft/sub2api-custom=eb6d188fa4`、`ranxi/production=964880047e`。本轮只修复正在进行的第二上游合并；第三上游相对目标分支的 257 个后续非合并提交不冒充已合入功能。当前候选包括主上游赞助者更新和第二上游 QQ 群宠、成长生效窗口、探针统一载荷及智力检测用量记录。本轮累计范围仍为稳定发布 `v2026.10.23=23fd587350` 之后的全部未发布差异：候选包含 5,566 个去重非合并上游提交，包含前序已合入的第三上游更新。累计候选净变化为 8,572 个文件、增加 1,178,658 行、删除 60,051 行。

逐段解决 44 个文本冲突文件及自动合并依赖：保留本项目 API Key/用户并发、发送前权限复验、区域账务、耐久计费、严格分层、利润门、账号绑定、WS 逐轮准入与已发送不重放边界；保留有效请求上下文重建和群授权。合并共享重试预算日志、普通账号池模型失配时的粘性保留、旧 extra 清理和非破坏性支付查询规则。严格分层快照按最终平台与映射模型构建一次，消除重复准备与重复结果字段；wire 保留完整本项目处理器依赖；版本仍为 `2026.10.23`。

QQ 成长任务按服务端生效窗口统计，改名不重置、同一任务/自然周期发奖身份和已领取记录保持。保留本项目 `LiveLotteryRecharge` 充值抽奖权益：它继续按全部有效充值计算，不受普通成长任务生效窗口裁剪，不改写已发奖励。

群宠按非生图功能合入：保留喂食、训练、换装、群内聊天、合作口令、群/机器人/环境隔离、并发串行与消息去重。移除 fork 的模型生成提示词、`generateImage`、生图配置及两个额度计数；形象改为管理员上传已有 PNG/JPEG，由本地合成预览和衣服，不发起生图请求。服务端限制 4 MiB、边长 4096 和总像素 1600 万并解码重编码，入口仅 QQ 管理员可用；预览、领养复验保存的允许群和版本。新增路由加入 `mature_qqbot.go` 的既有注册器，不重复注册 QQ 接口。移除 `help.go` 的生图命令/能力开关及 `api/qqbot.ts` 的独立生图 Key 设置；中英文文案和群宠测试相应改为图片输入。

以主上游当前树复核：63 个 batch_image/image_task/image_intent 专属文件逐字节一致；普通生成、编辑、异步单图和原生批量路由保持。共用 `handler/openai_images.go`、`service/openai_images.go`、`service/openai_images_responses.go` 仅保留本项目 Key 并发、通用准入/健康、HTTP2 已发送保护和 Excel OAuth 非支持端点拒绝；本轮不引入第二上游的图片重试/计费接线。BPS/QQ 图片输入、视觉理解、查询卡片及本地换装合成不属于模型生图。

迁移 `382_qq_bot_periodic_growth_window.sql`、`383_qq_bot_group_pets.sql` 与本项目已有 382/383 撞号，新增文件顺延为 **428/429**，原 DDL 字节保留；runner 新增旧文件名及精确字节/TrimSpace checksum 兼容，已执行旧名时不重复应用。发布基准全部 354 份 SQL、目标 `origin/main` 的 615 份 SQL、对应 38/111 个 checksum 字面值均逐项保留。批量历史 159–169/187/234 与迁移 runner 兼容逻辑、历史任务、数据、冻结余额均不删除；本轮不执行数据库操作。

继续保留第二上游累计的质量恢复、严格分层/利润、Codex/Excel/BPS/Mihomo 非生图、普通账号/代理池、订单/发票/充值券/Binance USDT、QQ 运营、签到与优惠券；第三上游已合入的 Anthropic 真透传、WS 连接寿命、DeepSeek 工具与文件归属、区域签名、多分组、SLA/免费层、MCP OAuth、Grok 视频、BEpusdt/C2C、运维报表和恢复保护继续保留。普通账号池和代理池不属于共享账号池。

本轮明确排除/恢复共用代码的位置：`backend/internal/qqbot/help.go:commandRegistry/helpDisabledReason`；`backend/internal/qqbot/pet_adoption.go:reservePetPreview/PreviewPet`；`backend/internal/handler/qq_bot_pets_handler.go:GroupPet`；`backend/internal/qqbot/group_pet_integration_test.go`；`frontend/src/api/qqbot.ts:QQSetupRequest/previewPet`；`frontend/src/components/admin/qqbot/QQGroupPetSettings.vue` 及其测试；`frontend/src/i18n/locales/{en,zh}/qqbot.ts:pet`；`docs/qq-bot.md:群宠领养与群内互动`；`backend/internal/handler/openai_images.go` 和 `backend/internal/service/openai_images_responses.go`。

本轮再次逐项确认下列 fork 生图专属路径不在候选（保留它们所在共用文件中的非生图功能）：

- `.github/scripts/image-header-timeout-screenshot.mjs`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/image_billing_response.go`
- `backend/internal/handler/image_billing_response_test.go`
- `backend/internal/handler/image_task_error_message_test.go`
- `backend/internal/handler/moderation_upstream_images_test.go`
- `backend/internal/pkg/imageeditcompat/convert.go`
- `backend/internal/pkg/imageeditcompat/convert_test.go`
- `backend/internal/qqbot/chat_image_tool.go`
- `backend/internal/qqbot/chat_image_tool_integration_test.go`
- `backend/internal/qqbot/chat_image_tool_test.go`
- `backend/internal/qqbot/image_edit.go`
- `backend/internal/qqbot/image_edit_integration_test.go`
- `backend/internal/qqbot/image_edit_test.go`
- `backend/internal/qqbot/image_intent.go`
- `backend/internal/qqbot/image_intent_eval_test.go`
- `backend/internal/qqbot/image_intent_helpers_integration_test.go`
- `backend/internal/qqbot/image_intent_integration_test.go`
- `backend/internal/qqbot/image_intent_store.go`
- `backend/internal/qqbot/image_intent_test.go`
- `backend/internal/qqbot/image_output.go`
- `backend/internal/qqbot/image_output_integration_test.go`
- `backend/internal/qqbot/image_output_test.go`
- `backend/internal/qqbot/image_progress_integration_test.go`
- `backend/internal/qqbot/setup_image_integration_test.go`
- `backend/internal/repository/batch_image_money_integration_test.go`
- `backend/internal/repository/batch_image_owned_money.go`
- `backend/internal/repository/batch_image_receipt.go`
- `backend/internal/repository/batch_image_receipt_integration_test.go`
- `backend/internal/repository/batch_image_snapshot_roundtrip_integration_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_legacy_receipt_test.go`
- `backend/internal/service/batch_image_money_precision_test.go`
- `backend/internal/service/image_intent_prefilter_test.go`
- `backend/internal/service/image_task_error_message_test.go`
- `backend/internal/service/image_usage_billing.go`
- `backend/internal/service/image_usage_billing_test.go`
- `backend/internal/service/openai_excel_bps_images.go`
- `backend/internal/service/openai_excel_bps_images_e2e_test.go`
- `backend/internal/service/openai_excel_bps_images_test.go`
- `backend/internal/service/openai_image_routing.go`
- `backend/internal/service/openai_image_routing_test.go`
- `backend/internal/service/openai_images_allowlist.go`
- `backend/internal/service/openai_images_allowlist_test.go`
- `backend/internal/service/openai_images_billing_error_test.go`
- `backend/internal/service/openai_images_form_compat_test.go`
- `backend/internal/service/pr885_images_refresh_test.go`
- `backend/migrations/305_batch_image_owned_money.sql`
- `docs/OPENAI_IMAGE_ACCOUNT_ROUTING.md`
- `docs/extra-image-models.md`
- `docs/features/image-usage-billing.md`
- `docs/formal-verification/BatchImageHoldLifecycle.tla`
- `docs/formal-verification/BatchImageHoldLifecycle_Buggy.cfg`
- `docs/formal-verification/BatchImageHoldLifecycle_Fixed.cfg`
- `docs/image-edit-form-compat.md`
- `docs/screenshots/image-usage/README.md`
- `docs/screenshots/image-usage/manifest.json`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/components/account/ExtraImageModelsField.vue`
- `frontend/src/components/admin/qqbot/QQBotImageAISettings.vue`
- `frontend/src/i18n/locales/en/imageUsage.ts`
- `frontend/src/i18n/locales/zh/imageUsage.ts`
- `frontend/src/utils/extraImageModels.ts`

共享账号池专属排除路径：

- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

累计剩余风险沿用上一候选的具体代码/数据边界：摘要认证/槽位/outbox 混跑、历史破坏性迁移与 VM 出口归档、旧任务冻结余额、利润和视觉判定失败放行、IPv6 状态复用、USDT 金额复用与迟到归属、充值券/QQ 已发奖励和迟到资格、黑名单传播/DNS/视觉 URL、已发生上游费用与 usage/quota 镜像竞态、通知/密钥一致性、AI 应急缓存确认及历史增长、探针持续 DB 故障、模型参考集及非 CAS 缓存、图片文字审计盲区、真透传不可观察 usage、processing 幂等记录异常退出后的人工恢复。这些风险覆盖完整未发布窗口，不将工具或执行环境限制列作合并风险。

验证补记：前端相关 6 套件 543 项、完整 vue-tsc、变更文件 ESLint 均通过。生产 Vite 构建通过，vue-tsc 单独执行，构建只移除重复 typecheck worker，所有生产 transform/output 选项保持，产物仅在 `/tmp/dec08-review/frontend-dist`。后端完整 server 构建通过（Go 1.27.4，service 包关闭内联，未关闭优化）；QQ 成长/群宠/充值权益定向回归通过；共享 429 重试预算原测试使用全部 142 个 handler 生产文件独立装配通过；QQ 全部 103 个生产文件及 156 个原测试文件在 integration 标签下编译通过，涉及 repository 的迁移全局回归另行验证。迁移 runner 使用原生产文件和原测试文件，37 个顶层、含子用例 741 项通过，包括 428/429 旧名兼容和历史 checksum/事务/非事务模式。排除规则 12 项、decision 输出回归 3 项通过。首次 QQ 普通整包在 httptest 监听被阻止后停止，未计为全量通过；整包 handler/repository 编译曾主动中止后改为原用例定向装配，完整 unit/integration/lint/security 仍由外层执行。

仅修改本临时工作树，真实索引和 :2/:3 保留；临时索引/对象目录、来源差异、迁移核对及验证日志在 `/tmp/dec08-review/`。未 fetch、git add、提交、推送、打标签、发布或重启服务。完整全量验证由外层在本轮集中修复结束后执行。


## 2026-12-07 候选全量验证集中修复（20261207T163001Z-2522052，第 1/3 轮）

逐项读取本轮普通测试 `WJRbGr`、unit `9HQlhp`、integration `CXgecc`、golangci-lint `6OEqkN` 的独立日志，集中处理全部已报告失败：

- 最近使用时间的四项 SQL mock 回归采用候选实际的 DISTINCT/LATERAL 查询，保留每用户倒序索引探测、去重、UTC、空输入及查询错误传播断言。集成兑换码竞态夹具补齐 `NewAdminService` 新增的用户平台配额依赖，保留到账后不可改写兑换历史的不变量。
- Seedance 非文本端点的“未知模型”夹具改为真正未知的媒体模型，避免 Doubao 新平台检测器已能识别原模型后产生假失败；不删除 Doubao 检测或媒体处理。调度桶回归按完整平台注册表验证桶数，并显式保留 Mistral/Qwen/MiMo/Doubao/Hunyuan，替换过期的 16 平台/34 桶常数。
- Gemini 单次解码同时读取直出 `promptFeedback`，恢复无 candidates 的 prompt 拦截到 `refusal` 的映射，保留 usage、正常候选和封装响应语义。
- 监控创建先校验本地必填字段，再执行 DNS/endpoint 校验；有效请求仍须经过原有 endpoint 与拨号时 SSRF 防护，不把外网 DNS 失败误报为缺失 API key 的校验结果。
- Anthropic 流状态保留原始错误类型、脱敏后的诊断文案和原始错误载荷供内部 Ops 与策略使用；只在客户端输出边界将已分类的欠费改为既有统一欠费文案。修复 Chat/Responses 的文案冲突及 Messages 内部诊断被客户端文案覆盖的问题，不改变 failover、部分 usage 结算与非欠费错误策略。HTTP 400 回归同时覆盖普通敏感地址脱敏和欠费提前返回 failover；即使已发 keepalive，欠费处理也不追加响应。API-key 兼容流测试注入完整状态仓储并验证账号禁用，避免空依赖 panic 掩盖后续断言；同时修复被该 panic 遮住的实际缺陷：已开始输出的兼容流遇到欠费后须发送脱敏终止错误帧，保留 usage 且不得重放。客户端断开时不尝试补写。
- lint 日志仅有系统 `Killed`/137。同步验证和 CI 为完整分析设置两路并发、`GOFLAGS=-p=2`、`GOMEMLIMIT=4GiB` 和 `GOGC=25`，配置同样限制 analyzer 并发；保留全部原有 lint/security 规则、测试范围与超时预算。

使用已有本地引用核对来源，未 fetch。主上游 39 个异步/批量生图专属文件逐字节一致，功能排除检查通过；本轮无新增排除路径，两个 fork 的生图二开及共享账号池沿用既有完整排除清单，普通生成、编辑、异步单图、原生批量生图与视觉输入保留。稳定发布 `v2026.10.23` 的 354 份 SQL、`origin/main` 的 615 份 SQL 均逐字节保留，对应 38/111 个历史 checksum 字面值无缺失；未删除历史表、记录或冻结余额。真实索引无 unmerged stages，本轮不修改索引。

Release 工作流、归档打包、校验和、提交/版本绑定及更新清单 19 项回归、发布恢复 6 项回归通过；镜像发布脚本语法通过，无需改动发布配置或发布元数据。同步验证 13 项和集成验证脚本 10 项通过，Gemini finish-reason 原失败集合通过。其余针对性验证证据记录于 `/tmp/dec07-validation-repair/`，完整全量复验由外层执行。本轮只修改工作树，未 fetch、提交、推送、打标签、发布、重启服务或访问密钥；版本保持 `2026.10.23`，未发布新版本。

定向验证补记：使用全部 1,265 个 service 生产文件和 71 个原始测试/依赖文件，31 个顶层、含子用例共 91 项通过（0.213s），覆盖全部已报告服务层失败及新增终止帧修复。仓储最近使用时间和 composite 路由原失败集合通过；仓储包在 integration 标签下完整编译通过，仅确认构造器修复，不冒充真实数据库执行。完整 unit 测试包编译曾主动中止后改为上述原用例定向集合；完整测试仍由外层执行。临时索引及独立对象目录构树、真实冲突标记和 diff 空白检查通过，真实索引保持不变。

lint 验证边界：使用 Go 1.27.4 / golangci-lint 2.14.0、完整 `./...`、两路并发及上述堆限制，本地运行约 25 分钟，分析缓存持续写入但未返回最终诊断，随后主动中止（130）。配置 schema 校验通过。原独立失败日志仅为 `Killed`/137，没有具体 lint 违规可据此修复；资源限制已落实到同步验证和 CI，但本阶段不声明完整 lint 通过，由外层保留的 90 分钟预算重新执行。没有禁用 lint、安全规则或测试。

## 2026-12-07 ranxi 合并集中审查（20261207T163001Z-2522052，第 1/3 轮）

仅使用已有来源引用：`upstream/main=aa5d53fe81`、`overdraft/sub2api-custom=841b6af129`、`ranxi/production=739d9f24bc`；分别核对提交记录、双方版本和候选结果。主上游相对 `origin/main` 有 17 个非合并提交，第三上游有 91 个，第二上游无新增未包含提交。从稳定发布 `v2026.10.23=23fd587350` 起，三个上游去重共有 5,564 个非合并提交；审查及风险涵盖整个未发布窗口，未把上次同步当成发布基准。

本轮逐段处理 45 个冲突文件及其自动合并的依赖文件：平台注册表融合 Ollama 与 MiMo/Doubao/Hunyuan；保留服务器聚合排序并合入用户 DISTINCT/LATERAL 最近使用时间查询和异步属性加载；请求体克隆继续独立分配 Body 并保留内容指纹与派生状态恢复；SSE 融合转义 JSON、模型观察、usage、错误脱敏和性能优化，保留协议终止完整性与工具 flush；异常收尾适配 firstData/dataLines。WS 四路预热使用账号/代理/TLS 身份池，保留逐轮准入 fencing 与 TurnStarted hooks。支付创建失败使用有限脱离取消的 CAS 写入，保留 Binance USDT 预约；交易号仅在验证付款后的事务内持久化，避免提前刷新 updated_at 绕过恢复窗口。失败订单保留已验证付款证据并要求管理员明确批准，未付款和重复通知不能触发到账，充值券与 USDT 原有审核不变量保留。

普通 OAuth 账号池不是共享账号池：保留其触发/恢复策略、观察模式、定时任务所有权、覆盖率与未知样本区分，以及 IP 管理页 OAuth 代理池 CAS、权威 404 清理和取消保护。保留本项目票据总开关、IPv6/Mihomo、模型白名单显式禁用、观察者个人导航及已退役 NEW 徽标/全局搜索行为。第二上游的非生图 QQ 运营/查询/支付、质量恢复、分组探针、利润、Codex/Excel/BPS/Mihomo、订单/发票/充值券与 USDT 等功能，以及第三上游既有视觉输入、文件归属、区域账务、SLA/MCP、认证恢复和 AI 运维边界继续保留。

生图按来源逐段排除，而非覆盖共用文件：`batch_image_repo.go`、`image_output_accounting.go`、`gemini_image_output_accounting.go` 恢复主上游；`usage_billing_repo.go` 仅恢复主上游 capture/release，保留其他账务与归属检查；`openai_gateway_response_handling.go` 恢复原生图片计数/归一化/提取路径，保留非生图搜索与终止事件优化。排除 fork `batch_image_owned_money.go`、BatchImageHoldLifecycle 三份 TLA/config；从共用状态机测试、JSON marker 测试、token benchmark、formal README/verify_all 与 PR1220 CI/evidence 中移除生图二开部分，保留其他测试/模型及其证据完整性要求。此前 62 个生图二开路径和两个共享账号池专属路径均确认未恢复；完整路径记录在本轮 decision 的兼容字段中。主上游 39 个异步/批量生图专属文件逐字节一致，两个图片归一化/提取函数也与主上游一致。普通生图、编辑、异步单图及原生批量生图均保留，图片输入/视觉理解不受排除影响。

稳定发布的 354 份 SQL、origin/main 的 615 份 SQL 全部逐字节保留；各自 38/111 个历史 checksum 字面值全部保留。本轮没有新增 SQL 或编号冲突，没有删除历史表、记录或冻结余额。

验证：后端最终生产构建通过；使用全部 1,265 个 service 生产文件及 62 个原测试/依赖文件，39 个定向测试（含子用例共 156 项）通过，覆盖克隆、JSON/usage、模型、新平台、支付、普通账号池、WS 身份/代理隔离、安全配置刷新、幂等与冷却竞态。迁移兼容和 config 定向测试通过。前端相关 21 套件在集中修复后分批验证，完整 TypeScript 检查、变更文件 ESLint 和 Vite 生产构建通过。功能排除规则 12 项、工作树/decision 验证器 10 项、PR1220 evidence 12 项通过。完整 service 测试装配曾被内存限制终止；需要 Redis/HTTP 端口的回归被沙箱阻断，沙箱外重跑自动审批仅返回 `approval request failed`，均未计为通过；完整全量验证由外层执行，不将这些环境限制计入产品风险。

真实索引中的 134 条冲突 stages（含 :2/:3）保留；用临时索引及独立对象目录检查增量/累计空白、真实冲突标记和候选构树。本轮不 fetch、不暂存、不提交、不推送、不打标签、不发布、不重启服务；版本仍为 `2026.10.23`。证据位于 `/tmp/dec07-review/`。

## 2026-12-06 候选全量验证集中修复（20261206T163001Z-449686，第 3/3 轮）

本轮失败清单仅有前端完整测试，已读取独立日志 `20261206T163001Z-449686-check-_.log.5jKLrc` 并核对完整运行日志。774 个套件中，BillingView、ConnectHubView 和 OAuthInitialProxyPool 共 5 项失败，均仍要求显示或点击 NEW 公告徽标。本项目在 `a830255afe` 已明确退役该组件，现有组件及客户导航回归也要求不显示；这些合入测试与既有行为冲突。

集中调整全部 5 项回归，继续验证不显示退役徽标，同时验证账单充值入口、兑换切换和余额、管理员接入配置、静态代理加载失败后保留选择及重试、每日 OAuth 次数与账号绑定数的区别、零值与不可用值、启用事件和不同用户的历史已读偏好。重挂载后偏好原文不变，不将未读 ID 自动标为已读。没有修改生产组件、权限、计费、调度或日志实现。3 个原失败套件及组件、偏好 store、客户导航共 6 个套件、34 项通过。

使用已有引用核对 `upstream/main=e0685ff08e`、`overdraft/sub2api-custom=841b6af129`、`ranxi/production=3ebc480071` 均已包含于候选。按主上游运行功能排除检查通过；39 个按 `async_image`、`batch_image`、`useBatchImage` 前缀选取的原生专属文件逐字节一致。普通图片 handler/service 相对主上游的差异仍为通用并发/准入及健康记账、Excel 不支持端点的拒绝和 HTTP2 错误边界。原生生成、编辑、异步单图和批量生图保留，两个 fork 的生图二开及共享账号池沿用既有排除清单，本轮无新增排除路径。发布基准 `v2026.10.23` 的 354 份 SQL 和 `origin/main` 的 607 份 SQL 均逐字节保留，两者各 38 个历史 checksum 字面值均保留。

Release 工作流、归档、校验和、源码提交绑定及更新清单 19 项、发布恢复 6 项、功能排除规则 12 项及发布镜像脚本语法检查通过，无需修改发布配置或元数据。前端完整 TypeScript 检查与修改测试文件 ESLint 通过。没有未解决的 Git index stages；修改文件的冲突标记和 diff 空白检查通过。整套验证由外层脚本重跑。本轮仅修改测试及本记录，未 fetch、暂存、提交、推送、打标签、发布、重启服务或访问密钥；版本仍为 `2026.10.23`，未发布新版本。

## 2026-12-06 候选全量验证集中修复（20261206T163001Z-449686，第 2/3 轮）

逐项读取失败清单引用的普通测试 `UmoGwN`、单元测试 `BwXs1I`、集成测试 `bqkZRF` 和前端完整测试 `SPGIDx` 四份独立日志；同时核对完整运行日志。按共同原因集中修复，而非遇到首个错误即停止：

- OpenAI Responses、Messages、Chat Completions 及 WS 的平台策略重选每次从当前请求上下文重新构造候选屏蔽，保留刚写入的原账号重试约束、恢复后的历史、权限与取消信号。转发携带选中的利润门和优先级信息，并使用最终准入后的账号快照。WS 的 RPM 预留交给真实发送边界只认领一次，移除重复的账号审核调用；同一入站连接在换号时保留抢占登记，平台解析仅限本次尝试，候选池不被上一次平台污染。`TestOAuthRetryOwnerBusyAfterSlotRelease` 的 8 个子用例通过，断言未修改。
- 主上游普通账号池的原生 Responses API-key 续接与本项目旧恢复检查冲突。仅为原候选池内、明确使用原生 Responses 的兼容 API-key 生产账号增加资格；仍校验原响应的账号绑定、用户/Key/分组、当前路由及发送前权限。OAuth、CC 转换状态、其他生产账号和错误平台不能继承原生续接资格。恢复层已证明命中响应账号时向 handler 正确报告 previous-response 命中；数据库明确返回 `ErrAccountNotFound` 时清除失效绑定，临时状态仍保留。未关闭加密任务归属检查。
- Qwen 数字版本模型（`qwen3.8-max`、`qwen2.5-coder-32b`）恢复平台识别，同时不按名称把含 `:tag` 的 Ollama 模型误判为 Qwen。Mistral 测试同时验证检测器和优先级更高的账号归属；多个提供者按主上游原生候选池报告，显式路由仍优先。Ollama 推理别名测试显式请求 summary，保留默认隐藏推理摘要的隐私约定。
- 测试夹具补齐最终发送的权威账号读取、OAuth 初始代理准备接口、默认允许长上下文的已认证 Key，以及实际生产账号的响应绑定。普通账号池策略夹具的可选 RPM mock 原以带类型 nil 传入接口，引发 panic 和泛化 502；现在提供真实的隔离 mock，不改变生产失败处理。原生池失败切换测试显式设置零次额外 429 重试，保留每账号一次尝试的断言。RPM 分别断言用户与分组各一次，不再把两个独立上限的计数相加当成重复准入。未知生产账号的响应指针断言在占槽前拒绝且零额外发送；不放宽恢复边界。粘性回归记录具体删除键，仅允许本项目 CAS 兼容路径清理 SHA-256 旧键，当前会话键一旦被删即失败。原生 CN 的上游 429 后保留本项目既有 `encrypted_agent_recovery_owner_unavailable`/409；验证仅尝试原账号、零跨账号发送，以及上游恢复后同一响应指针仍可在原账号续接。DeepSeek SQL 回归保留原子失效检查并兼容 Ollama 的 CASE 合并表达式。修复 unit 的旧夹具类型名、integration 的 AccountID 指针及性能读取函数名，保留质量/并发/余额断言。管理路由清单补齐 91 条实际路由，记录现有细分权限与 IPv6 step-up，删除已退役的三条管理员自动授信配置/结算路由清单项；不恢复退役功能，不更改运行时授权。
- 前端恢复本项目已退役的 NEW 公告组件，保留新客户导航及后台控件；新增导航回归遵守既有搜索/公告退役约定，保存的已读偏好不变。中英文懒加载 console 补齐 OVH IPv6、GPT Direct 与发票文案；订单竞态夹具提供真实表格必需金额字段；Fast/Ultra Fast 测试使用现有服务档位选择器，保留两个 OAuth 范围与提交负载断言。原失败的 17 套件及服务档位补充回归共 18 套件、702 项全部通过，完整 vue-tsc 与修改文件 ESLint 通过。

Release 工作流、归档打包、校验和、源码版本绑定与发布恢复共 25 项回归通过，镜像发布脚本语法通过；没有发现需修改的发布元数据。版本保持 `2026.10.23`，本轮未发布新版本，未创建标签或触发发布。

已有三个本地来源引用继续作为来源证据；本轮没有 fetch。主上游原生普通生图、编辑、异步单图和批量生图接线保留，两个 fork 的生图二开与共享账号池仍排除。本轮不新增排除路径，无未解决冲突；功能排除检查通过。逐字节核对 `origin/main` 的 607 份历史 SQL、稳定发布 `v2026.10.23` 的 354 份 SQL，以及 38 个历史 checksum 字面值，均保留；未改迁移、历史表/记录或冻结余额。

服务层使用全部 1,259 个生产文件和 98 个原测试/依赖文件，56 个顶层、含子用例 185 项通过，覆盖原失败项、原生池、加密归属、RPM、长上下文和媒体兼容。后端集成测试包编译通过；真实数据库集成运行与整套验证交外层执行。路由定向复验 28 个顶层、含子用例 33 项全部通过，包括 906 条管理路由权限清单、完整路由一致性、普通池平台策略与原生续接。

网络回归的明确限制：`TestResponsesWebSocketDeferredModerationPreservesRPM`、`TestIssue600AccountSwitchBeforeGeneration`、`TestIssue600NestedAccountSwitch`、`TestGatewayResponsesGeminiVertexHTTP`、`TestScopedAdminRegisteredStatisticsAndOpenAIRoutes` 的测试代码编译通过，但此环境在 `httptest.NewServer` 创建监听时返回 `listen tcp6 [::1]:0: socket: operation not permitted`；不能报告这些网络断言已复验通过。扩展检查中的 `TestOpenAIRPMPassthroughRejectsFollowUpBeforeUpstreamWrite`、`TestQwenEffortAliasesForwardWireAndResult` 同样受此限制。申请沙箱外复验时工具拒绝批准请求（`approval request failed`，未提供进一步原因），未绕过限制或削弱断言。

证据在 `/tmp/dec06-repair2-*.log`、`/tmp/dec06-repair2-review/`。本轮仅修改工作树并检查 diff，真实 Git 索引不变，未提交、推送、打标签、发布、重启服务或访问密钥。

## 2026-12-06 主上游集中冲突修复（20261206T163001Z-449686，第 1/3 轮）

本轮只处理临时工作树正在进行的 `upstream/main=e0685ff08e` 合并；基线 `origin/main=33900cce2f`，发布累计基准 `v2026.10.23=23fd587350`。读取了三个本地上游引用及其提交记录，没有 fetch、暂存、提交、推送、打标签、发布或重启服务。主上游新增 86 个非合并提交，当前候选的累计窗口为 5,236 个去重非合并提交（目标已有 5,150 个）；三上游引用全集的 5,466 个中，另有 230 个第三上游提交尚不属于此次主上游候选，不能作为本轮已合入功能报告。

逐段处理 74 个文件中的 232 处文本冲突，并检查自动合并的运行链路：

- 保留主上游跨平台普通账号池的候选归属、逐次渠道/平台配额、推理策略、跨组回退、协议分发及续接 owner；它不属于共享账号池。保留本项目 API Key 主分组限制、实际分组模型白名单、区域账务、严格分层/利润、质量停调、恢复预算、真实出站前复验和持久化结算。修复重选上下文被局部变量遮蔽、构造器未接入定价依赖、别名误计价以及模型资格暂时变化时清除粘性绑定的问题。原样 Anthropic 透传与池级渠道/推理改写冲突时明确拒绝，不静默跳过策略。
- 保留 Mistral/Qwen 并加入 Ollama Cloud 的三协议、legacy/credits 用量、出站白名单、保存/启用/请求期无价拒绝、tag 定价、调度阈值和监控。沿用原定制管理 provider 接入 BillingService；兼容 URL 统一使用主上游版本感知构造，保留实际出站记录与原有长上下文/文件归属检查。
- Gemini 保留主上游 PDF tool_result、三协议 grounding、Responses 历史存储及 namespace/tool-search 恢复；继续使用本项目已有传输/计费错误边界、完整终态检查、工具选择验证及流内错误信封。修复自动合并重复拼接文本文档，并在终态写给客户端前保存历史，取消时先处理已缓冲的完整上游事件。
- `vue-i18n` 及 intlify 锁定到主上游 11.4.25，同时保留项目其他安全依赖更新。前端平台表取并集，编辑表单以正在编辑的账号状态为准，保留自定义端点、旧授权状态和权限控件。

数据库：新增主上游 `243_ollama_cloud_channel_monitor_provider.sql` 与现有两份 243 撞号，改为尚未占用的 `421_ollama_cloud_channel_monitor_provider.sql`，保持 DDL 内容并同步其测试引用。该迁移仅扩展两张监控表的 CHECK，无 DML，不恢复已移除的平台 CHECK。目标已有 607 份 SQL、发布基准 354 份 SQL 和 38 个历史 checksum 字面值逐字节保留；历史 159–169/187/234 批量迁移、历史表/记录和冻结余额均未清理。

按 `.github/upstream-exclusions.json` 对照三个来源逐项审查：主上游原生普通生图、编辑、异步单图及批量生图保留。`openai_images.go` 等共用文件相对主上游的差异仅为项目通用并发/准入、Excel 不支持原生端点的拒绝及 HTTP2 恢复；未引入 fork 生图。明确继续排除 62 个 fork 生图二开专属路径及两个共享账号池退役专属路径；详细路径随本轮 decision 输出。QQ 图文查询卡片、BPS 附件和视觉输入保留，普通账号池/代理池保留。

第二上游既有非排除功能：QQ 运营、教程/查询卡片、充值支付与私发用量，质量恢复/题库、分组探针、严格分层/利润、Codex/Excel/BPS/Mihomo、普通代理池、订单/发票/充值券/Binance USDT、签到。本项目群授权、充值抽奖和优惠券入口保留。第三上游既有 Anthropic 真透传、双格式运维报告、WS 寿命/恢复、DeepSeek 文件预筛/工具/视觉、多分组、区域签名快照、SLA/免费层、MCP OAuth、Grok 视频、BEpusdt/C2C、认证恢复和 AI 运维继续保留。

累计仍存在的具体产品边界：旧摘要认证/槽位/outbox 节点混跑；历史破坏性迁移后的无备份数据与 VM/出口归档；丢失队列和旧供应商任务的冻结余额对账；利润快照/视觉裁判失败放行；IPv6 回滚和重叠出口；USDT 冷却复用、跨库同地址和迟到错额归属；充值券释放后复用以及 QQ 退款/迟到奖励；黑名单初读/传播和最终 DNS/视觉 URL 边界；已发生供应商费用及迟到 usage/quota 镜像竞态；通知丢失与凭据密钥一致性；AI 应急只确认调度缓存且历史增长；分组探针持续数据库失败可丢监测/采购费用记录；模型指纹参考集和调度缓存非 CAS；图片封装及结构化图片的文字审计盲区；原样透传缺失/非法/不可观察 usage 无法自动结算。它们覆盖全部未发布窗口，未把环境或工具状态当作产品风险。

已通过验证：服务层全部 1,247 个生产文件及 312 个原测试/依赖文件定向回归，262 个顶层用例、含子用例 490 项（1.564s）；domain、apicompat 和 migrations 原测试通过；config、model 及 securityaudit 图片/恢复上下文相关测试通过。前端 11 套件 725 项测试、完整 vue-tsc、修改组件 ESLint 和 Vite 生产构建通过；pnpm 9.15.9 frozen/offline 锁文件校验通过。现有 node_modules 的 vue-i18n 实际为 11.4.16，不将现有依赖运行结果冒充 11.4.25 升级后的运行验证。完整后端构建在此前修复点通过；最新完整 service 测试包编译因资源回收被终止，不能计为完整验证通过，外层仍须执行全部验证。运行环境不计入产品风险。独立临时索引的增量/累计空白、真实冲突标记、完整 decision schema 和功能排除检查通过，真实索引原样保留。证据在 /tmp/dec06-review/ 与 /tmp/dec06-*.log；网关使用全部 139 个生产文件及 58 个原测试/依赖文件，账号池/权限/JSON-SSE 错误边界/Claude 恢复与粘性回归通过（10.294s）；原生图片集合 83 个顶层、含子用例 276 项通过（0.149s），包括生成、编辑、尺寸路由和断连计量；临时依赖链接已清除。本轮版本仍为 2026.10.23，未发布新版本。

## 2026-12-05 候选全量验证集中修复（20261204T163001Z-718386，第 1/3 轮）

逐项读取本轮失败清单及其两份独立日志：后端单元测试 `ZGP2Ds`、前端依赖安全审计 `DivC7n`，并核对审计原始 JSON `QonSgP`。本轮全部失败集中处理如下：

- `TestOpenAIResponsesWebSocket_CurrentTurnReplayAfterContinuationIsNotRejected`：错误发生在跨连接续接首轮，收到 `previous_response_not_found`，尚未进入 429 换号。模拟上游只提供 `response.completed` 事件名，缺少响应自身的 `status: completed`，无法通过生产代码的完成状态检查并在客户端读取前发布响应所有权。补全模拟响应状态，保留首轮续接、429/长 Retry-After、两账号请求次数及重放不携带 previous_response_id 的全部断言；不放宽生产所有权、权限、调度或计费检查。
- 前端 `vue-i18n`、`@intlify/core-base` 和 `@intlify/shared` 命中高危 `GHSA-9qc3-h48f-7h96`（修复版本至少 11.4.19）；同份审计还包含中危 `GHSA-786j-gfwp-vhm5`（至少 11.4.22）。统一升级 vue-i18n、直接依赖 message-compiler 和全部四个 intlify 包至 11.4.22，清单、锁文件及相互引用同步。完整性哈希来自本机缓存的官方 npm 注册表元数据；不增加审计豁免。按原审计的 semver 范围核对，这六条记录均不再包含 11.4.22。

Release 工作流、打包归档、校验和、源码提交绑定及更新清单 19 项回归、发布恢复 6 项、功能排除规则 12 项、审计验证器 9 项均通过；发布镜像脚本语法通过。本轮未发现其他发布配置或元数据故障，无需修改版本号，版本仍为 `2026.10.23`，未发布新版本。

使用已有三上游引用核对：79 个主上游原生批量/异步/意图专属文件逐字节一致；64 个 fork 生图排除路径及两个共享账号池排除路径仍不存在。354 份已发布 SQL、合并前目标的 606 份 SQL 和 38 个历史 checksum 字面值全部保留。本轮无新增排除路径或数据库修改；无未解决冲突。功能排除、真实冲突标记、临时索引的累计/增量空白检查通过，真实 Git 索引未修改。

pnpm 9.15.9 的冻结离线锁文件校验通过，清单与锁文件没有被安装工具重写。沙箱无法解析 registry.npmjs.org，隔离完整离线安装因缓存缺失 `@airwallex/components-sdk@1.30.2` 返回 `ERR_PNPM_NO_OFFLINE_TARBALL`；现有 node_modules 仍为旧版，不能将其测试结果冒充升级后的前端运行验证。最新联网审计、升级后的国际化测试和完整构建交外层执行。证据位于 `/tmp/dec05-concentrated-repair1/`。

Go 1.27.4 下全部 138 个 handler 生产文件及 69 个原测试/依赖文件编译通过；定向执行 `TestOpenAIResponsesWebSocket_CurrentTurnReplayAfterContinuationIsNotRejected` 在创建 `httptest.NewServer` 时因 `listen tcp6 [::1]:0: socket: operation not permitted` 中止，尚未运行续接/重放断言，不能计为原失败已复验通过。未删除测试、放宽断言或绕过沙箱。`migrations` 包的迁移/校验和相关定向测试通过。完整后端和升级后前端验证由外层脚本执行。

本轮仅修改工作树并检查 diff，未 fetch、提交、推送、打标签、发布、重启服务或访问密钥。

## 2026-12-04 推送后 CI 集中修复（20261204T163001Z-718386，第 1/3 轮）

逐项读取本轮失败清单指向的 `remote.log.JcwOd0` 中全部失败 job 日志。候选 `3c4692dec886b13edc31688bd2c5ec688aebcf68` 的 CI `47435748415` 只有 unit-test (0) 发生实际用例失败：

- `TestIssue854OwnerContinuation/http_bridge/guard_live`：旧父响应检查先以 1008 拒绝，`OpenAIWSClientCloseError` 没有底层 recovery cause，出现 `An error is expected but got nil`。
- `TestIssue854OwnerFailurePersistence/http_bridge/guard`：同一提前拒绝没有进入 recovery 失败记录，出现 `ISSUE854_FAILURE_NOT_PERSISTED`，期望一条记录、实际零条。
- `test` 汇总 job 因 `UNIT_RESULT=failure` 连带失败，无独立产品错误。其他三个 unit 分片、integration、lint、frontend、shell、prism-adapter 和 release-helpers 均成功。

共同原因是 HTTP bridge 的本连接父响应/历史重建路径抢先处理原生加密 agent 历史。现在仅对已接入 recovery manager 的 OpenAI 原生加密历史保留父响应和输入，禁止混入当前连接的无关 warmup 历史，交给已有 `begin` 在真实发送之前核对 owner、响应绑定、权限、工具来源和最终字节。只有既有发送前证据可触发安全重建；禁用恢复或校验拒绝仍走结构化失败及运维记录。普通明文父响应检查、smart session 边界、并发/计费、账号准入、权限及日志脱敏规则保留。两个原失败用例及其断言均未修改。

Release 工作流、打包归档、校验和、源码提交绑定及更新清单 19 项回归、发布恢复 6 项、功能排除规则 12 项和镜像脚本语法检查通过，没有需要修改的发布元数据。版本保持 `2026.10.23`，本轮未发布新版本。

使用已有三上游引用核对，79 个主上游原生批量/异步/意图专属文件逐字节一致，64 个 fork 生图排除路径及两个共享账号池排除路径均不存在；合并前目标的 606 份 SQL、发布基准的 354 份 SQL 及 38 个历史 checksum 字面值全部保留。本轮无新增排除路径或数据库修改。功能排除检查通过；真实冲突标记、未合并项及临时索引的增量/累计空白检查通过，真实索引未变。

Go 1.27.4 完整后端 server 构建通过；服务层使用全部 1,239 个生产文件及 267 个原测试/依赖文件，14 个顶层用例、含子用例 101 项通过，覆盖真实发送前绑定复验、实际出站字节完整性、未发送重建证据、混合 owner 最终校验、工具证明、独立任务隔离和诊断脱敏。

服务包增量 lint 首次使用系统默认的 golangci-lint 2.13.0，因无法读取 Go 1.27.4 的 export data version 5（仅支持 4）而失败；其连带 typecheck 错误不作为业务代码错误处理。随后使用外层提供的 Go 1.27.4 / golangci-lint 2.14.0，执行 `run ./internal/service --tests=false --new-from-rev=HEAD --timeout=8m`，超过八分钟预算仍未返回结果且无诊断输出，已中断并返回 130，不能计为 lint 通过；完整 lint 留给外层验证。

定向编译还包含全部 138 个 handler 生产文件及 69 个原测试/依赖文件。两个原失败测试的全部 25 个子用例因 `requires isolated real redis-server` 跳过，不能计为复验通过。扩大集合的 `TestOpenAI409WSAmbiguousOracleMutations/http_bridge/valid`、`TestOpenAIWSHTTPBridgeHistoryOverLimitReconnectsWithFullInput/connection` 在 `httptest.NewServer` 创建监听时因 `listen tcp6 [::1]:0: socket: operation not permitted` 中止，尚未执行业务断言；没有删除测试或规避沙箱限制。完整验证由外层执行。

证据位于 `/tmp/dec04-ci-repair/`，发布回归日志为 `/tmp/dec04-ci-repair-release.log`。本轮仅修改工作树，未 fetch、提交、推送、打标签、发布、重启服务或访问密钥。

## 2026-12-04 候选全量验证集中修复（20261204T163001Z-718386，第 1/3 轮）

逐一读取普通测试 `2iOpG7`、unit `JjoRNv`、integration `kU0GgO` 和 lint `eIuB7I` 四份独立日志；全部失败按以下共同原因集中修复：

- `TestQQCheckinAdminReadReturnsPrivateDistribution`、`TestLotteryRechargeMigrationPreservesChancesAndProgress`：本候选审查决定保留原充值抽奖兼容行为，但第二上游 `88d2baafc1` 的退役逻辑混入了管理员断言和只读预览。恢复既有实时充值任务预览及管理员配置断言，不结算奖励、不消耗次数、不改历史 SQL。新命令测试 `TestSplitCommandsKeepRepliesFocusedAndDeduplicateDraw`、`TestRetiredLotteryCallbackCannotSpend`、`TestRewardBudgetRejectsWholeLotteryBatchWithoutConsumingChances` 按其预期显式发放隔离测试次数；原金额型 fixture 及退款、余额、预算和幂等断言保留。
- `TestCouponCheckinGrowthAndWallet`、`TestRankingCommandSendsBothBoardsWithoutBindingOrModelCalls`、`TestQQBotMyRewardsCommandSettlesInvitesWithoutDuplicatePayouts`：适配第二上游的结构化查询结果和通用图片上传文件名，继续验证券数量、关闭状态、渲染内容、原始 PNG、邀请结算和重复查询不重复发奖。这些图片是数据报表截图，不属于生图功能。
- 四项 `TestAnthropicPassthrough{Billing403SkipsSameAccountRetry,HTTP200BillingEnvelopeFailsOverBeforeWriting,SSEBillingBeforeOutputFailsOver,SSEBillingAfterOutputHidesProviderBalance}`：旧测试错入新增原样透传路径。明确使用未 opt-in 的兼容账号和实际兼容转发入口，保留余额耗尽换号、禁止同账号重试、响应提交边界、计量和余额信息脱敏断言；不改变原样透传的字节保留或重试策略。
- `TestOpenAIWSContextWindowSession_UsesFrameWindowBeforeHandshakeNormalization`：适配主上游 `2f39007e86` 的逐帧窗口元数据，验证窗口切换、缺省继承、续接切断及初始握手身份不变。`TestPassthroughLifecycle_CapacityShedSanitizesErrorCodeAndStripsRetryAfter` 在错误前明确交付文本，进入其要验证的已输出脱敏分支；保留主上游仅元数据阶段暂存及安全换号机制。
- `TestEasyPayRecoveryAfterUnconfirmedCallbackAndExpiry`：适配主上游支付核验失败保留 pending 的行为，增加 pending/零过期断言；随后模拟成功确认未支付才过期，再验证迟到支付恢复及重复回调只入账一次。
- lint 原清单 18 项及复验新增的两处：补齐清理错误处理和类型断言检查（含私聊 Markdown 内容与 renderer 的 atomic.Value），简化 switch/无效赋值，移除无人使用的旧字段和调度 helper。旧 `growthTasks` 文本包装仍被 integration 使用，移入 integration 测试文件，不删除原回归覆盖。

Release 工作流、打包归档、校验和、源码提交绑定及更新清单的 19 项测试、发布恢复 6 项、功能排除规则 12 项通过；发布镜像脚本语法通过，没有需要修改的发布元数据。本轮版本仍为 `2026.10.23`，未发布新版本。

使用已有引用核对 `upstream/main=eb413d9b39`、`overdraft/sub2api-custom=841b6af129`、`ranxi/production=48fb5803fb`；65 个主上游批量生图专属文件及 7 个异步单图/意图识别文件逐字节一致，64 个 fork 生图排除路径和 2 个共享账号池排除路径均未恢复。合并前目标的 606 份 SQL 原文和 38 个历史 checksum 字面值全部保留。本轮无新增排除路径，无未合并索引项或真实冲突标记；临时索引累计/增量空白检查通过，真实索引未变。

后端使用 Go 1.27.4、全部 1,239 个 service 生产文件及 265 个原测试/依赖文件定向复验：22 个顶层测试、含子用例 334 项通过，覆盖上述四项余额错误及原样透传授权、计量完整性和原生 Anthropic 计费。handler 两项管理员配置/权限测试通过，QQ 九项配置/奖励规则测试通过；QQ integration 包编译通过。

受当前沙箱限制，以下原失败用例不能计为复验通过：`TestOpenAIWSContextWindowSession_UsesFrameWindowBeforeHandshakeNormalization`、`TestPassthroughLifecycle_CapacityShedSanitizesErrorCodeAndStripsRetryAfter`、`TestEasyPayRecoveryAfterUnconfirmedCallbackAndExpiry` 分别执行后均在 `httptest.NewServer` 创建监听时得到 `listen tcp6 [::1]:0: socket: operation not permitted`，尚未执行其断言。上述七项 QQ integration 测试均明确因 `QQBOT_TEST_DSN is required` 跳过。未规避沙箱、伪造测试通过或放宽业务校验。日志为 `/tmp/dec04-repair-service-{pure,capacity,payment}-1.log`、`/tmp/dec04-repair-service-initial.log`、`/tmp/dec04-repair-handler.log` 和 `/tmp/dec04-repair-qqbot-{targeted,pure}.log`。

QQ 包完整 lint 与 service 包 errcheck（关闭重复问题截断）均为 0 issues；原 service unused helper 已删除并核对无调用。覆盖原失败的 lint 项和复验新增两处，完整 service 静态分析未在本轮完成，完整 lint 及整套验证仍由外层脚本执行。日志为 `/tmp/dec04-repair-lint-qqbot.log` 和 `/tmp/dec04-repair-lint-service.log`。本轮仅修改工作树，未 fetch、提交、推送、打标签、发布、重启服务或访问密钥。

## 2026-12-04 候选全量验证集中修复（20261203T163001Z-2728512，第 3/3 轮）

逐一读取普通测试 `Ri2Isi`、unit `ivZgvt`、integration `EGviTK` 和前端审计 `vUl2wP` 四份独立失败日志。本轮全部失败归为两项：

- 三种后端测试均仅失败于 `TestOpenAIResponsesWebSocket_CurrentTurnReplayAfterContinuationIsNotRejected`：夹具未指定新增的账号级 429 重试次数，默认五次重试配合 `Retry-After: 600` 触发单次 60 秒等待，超过测试的 3 秒读取期限。对这项跨账号当轮重放夹具显式设置零次同账号重试，保留 429 和长 Retry-After，并增加账号请求次数断言（9921 三次、9922 一次），继续验证替换账号成功完成且不携带 previous_response_id。生产重试、权限复验、准入、调度和计费逻辑未改。
- 前端审计新增高危 `dompurify / GHSA-hrxw-jjj6-2g2j`，受影响版本 `<3.5.0`；同时存在中危 `GHSA-qm7q-q8h9-jg8q`。直接依赖和传递依赖 override 均提升至 3.5.0，锁文件同步更新直接依赖、mermaid 和类型包的引用。完整性哈希来自本地缓存的官方 npm 3.5.0 元数据，不伪造哈希或增加审计豁免。使用项目指定的 pnpm 9.15.9 在隔离目录完成 frozen/offline 锁文件校验，清单和锁文件字节未被重写；尚未将本地旧 node_modules 视为升级后运行结果，联网安装、最新审计及完整构建由外层验证。

Release、归档、校验和、源码提交绑定和更新清单的 19 项回归、发布恢复 6 项、审计验证器 12 项、排除规则 12 项均通过，发布镜像脚本语法检查通过。没有发现需要修改的发布配置或发布元数据；版本保持 `2026.10.23`，本轮未发布新版本。

按已有三上游引用核对，79 个主上游原生批量/异步/意图识别专属文件逐字节一致，64 个 fork 生图排除路径及两个共享账号池专属路径均未恢复。354 份已发布 SQL 和 38 个历史 checksum 全部保留，新增迁移编号没有碰撞。本轮没有新增排除路径、数据库修改或未解决冲突。功能排除检查 `python3 .github/check-upstream-exclusions.py . --primary upstream/main` 通过；累计和增量空白检查、真实冲突标记检查通过，使用临时索引及对象目录，真实索引未变。

后端定向复验包含全部 137 个 handler 生产文件和 25 个原测试/依赖文件，使用 Go 1.27.4 编译完成；`TestOpenAIResponsesWebSocket_CurrentTurnReplayAfterContinuationIsNotRejected` 随后在 `httptest.NewServer` 创建端口时因 `listen tcp6 [::1]:0: socket: operation not permitted` 被沙箱阻断，尚未执行重放断言。未跳过测试、放宽断言或绕过端口限制；不能将编译完成计为原超时已通过复验。具体日志为 `/tmp/dec04-concentrated-repair3/handler.log`。

本轮证据位于 `/tmp/dec04-concentrated-repair3/`。仅修改工作树并检查 diff，未 fetch、提交、推送、打标签、发布、重启服务或访问密钥；完整验证仍由外层脚本执行。

## 2026-12-03 候选全量验证集中修复（20261203T163001Z-2728512，第 2/3 轮）

逐一核对本轮普通测试 `z0QTX7`、unit `GKnVUY`、integration `phOk0t` 的独立日志，共有八个失败用例，按四类原因集中修复：

- `TestOpenAIResponsesWebSocket_WaitsForUserSlotOnEveryTurn` 和 `TestOpenAIResponsesWebSocket_CurrentTurnReplayAfterContinuationIsNotRejected`：旧夹具使用空凭据和零值 APIKeyService，第二轮被真实认证复验以 1013 拒绝。补齐合成 Key 的身份、状态、用户并发及现有可变仓储夹具，使用真实 APIKeyService 查询，并为 handler 接入与网关一致的 simple 配置；避免新鲜快照的零并发和缺失 handler 配置进一步破坏等待及计费模式。保留逐轮认证、用户槽等待及跨账号当轮恢复断言，不放宽生产权限或计费入口。
- `TestOpenAIGatewayService_CompactAndFlattenStillStripExternalMessageNamespace/oauth_compact`：旧断言要求服务层直接剥离独立上下文的身份，与本项目已有 compact 入口批准转换边界冲突。改为验证未获批准的 `browser_tabs` 输入在上游发送前明确拒绝、原始 namespace 不变且不伪造 call_id；flatten 和正常 OAuth 原生 ExternalMessage 保留断言继续执行，不放宽生产转换规则。
- `TestOpenAIWSHTTPBridgeUncachedIndependentTurnKeepsFailoverRetryPayload`：夹具仅准备一个 429，新增的同账号重试耗尽响应后返回 nil，HTTP 测试服务 panic，主测试最终超时。显式配置一次重试并提供两份独立的 429 响应，增加总计三次请求的断言；继续验证溢出后独立当轮的重放载荷、无 previous_response_id 和历史预算归还。
- `TestRateLimitService_HandleUpstreamModelNotFound_PoolModeFailsOverWithoutModelRateLimit`、`PoolModeHonorsExplicitTempUnschedRule`、`PoolMode401FailsOverWithoutModelRateLimit`（同一前缀）以及 `TestOpenAIAccountUpstreamError_PoolModeModelNotFoundStillFailsOver`：重复的账号池提前返回遮蔽了后面的模型错误分类、失败转移和显式停调规则。移除该提前返回，保留现有账号池分支：默认不写模型冷却，不停调整个账号，但当前请求仍可转移；管理员显式规则和自定义错误码保持生效。关联 `TestPoolModelNegativeCacheWriterRespectsPoolDefaultAndOverrides` 同步校验所有入口的显式规则，默认账号池仍不得写负缓存。这是普通账号池，不属于共享账号池排除项。

Release 工作流、归档、校验和、源码提交绑定及更新清单的 19 项回归、发布恢复的 6 项回归通过；工具链 9 项和整体验证策略 13 项回归通过；发布镜像脚本语法检查通过。没有发布元数据故障需要修改，版本保持 `2026.10.23`，本轮未发布新版本。

本轮功能排除检查按 `upstream/main` 通过，排除规则 12 项回归通过；79 个主上游原生批量/异步/意图识别专属文件逐字节一致，既有 64 个 fork 生图排除路径及两个共享账号池专属路径均未恢复。354 份已发布 SQL 原文与全部 38 个历史 checksum 保留；新迁移 418/419 的编号无碰撞。没有新增排除路径、未解决冲突或数据库修改，权限、价格、冻结余额、调度状态、日志隐私和原生图片执行路径保持原有边界。

本轮证据位于 `/tmp/dec03-concentrated-repair2/`。使用临时索引与对象目录检查累计和增量空白、真实冲突标记及来源保留，真实索引未修改。仅修改工作树，未 fetch、暂存、提交、推送、打标签、发布、重启服务或读取密钥。后端定向复验结果在收尾补记；完整验证由外层脚本重新执行。

收尾复验：服务层使用全部 1,227 个生产文件和 128 个原测试/依赖文件，账号池失败转移、负缓存、命名空间、compact 保护和 429 重试集合通过（0.143s）；相关四份测试文件的全部 47 个顶层用例及子用例通过（0.128s）。handler 最终使用全部 137 个生产文件和 25 个原测试/依赖文件，`TestRefreshOpenAIWSTurnBillingAPIKey`、`TestOpenAIWSTurnRevalidatesFallbackGroup`、`TestOpenAIResponsesCompactStandaloneContextBoundary` 及其子用例通过（0.216s），覆盖身份/凭据变更拒绝、fallback 撤权和入口批准的 legacy compact 文本转换。

以下三项已修复夹具但无法在当前沙箱完成端口执行验证：`TestOpenAIResponsesWebSocket_WaitsForUserSlotOnEveryTurn`、`TestOpenAIResponsesWebSocket_CurrentTurnReplayAfterContinuationIsNotRejected`、`TestOpenAIWSHTTPBridgeUncachedIndependentTurnKeepsFailoverRetryPayload`。它们分别单独运行，均在 `httptest.NewServer` 创建监听时以 `listen tcp6 [::1]:0: socket: operation not permitted` 失败，尚未执行原来的 WS/bridge 断言；具体日志为 `handler-wait-final.log`、`handler-replay-final.log`、`bridge.log`。未删除或跳过断言，未绕过沙箱限制；不将定向通过计为完整普通/unit/integration 通过，完整验证仍由外层脚本执行。

## 2026-12-03 候选全量验证集中修复（20261203T163001Z-2728512，第 1/3 轮）

已逐一读取普通测试 `Ksi8ww`、unit `f5Odxn`、integration `WLZLVH` 和 lint `BreOca` 四份独立失败日志，按全部失败而非首个错误集中修复：

- `TestAPIKeyPolicyHTTPFinalUpstreamPayloadAndKeyIsolation`、`TestOpenAIUltraSuffixRejectedBeforeScheduling`、`TestCompositeUltraSuffixPolicySurvivesRouteRewrite`：Responses 新增的预解析入口遗漏 API Key 强制推理策略及客户端原始模型。复用既有 API Key 策略入口，使强制 effort、分组上限和 composite 改写前的 ultra 后缀都在选账号前处理。
- `TestCapacityRecoveryWSRetriesOnlyCurrentTextTurn/ctx_pool`：主上游新增输出完整性判断后，普通账号池仍只保留工具输出，导致第二轮容量恢复被判历史不完整。为普通账号池保留完整已交付输出，单轮及累计保留限制为 8 MiB；溢出后禁用历史重放，仍保留无语义输出、无用量、无工具结果和完整历史的恢复条件。普通账号池不属于共享账号池排除项。
- `TestOpenAIResponsesWebSocket_WaitsForUserSlotOnEveryTurn`、`ClosesWhenUserSlotWaitTimesOut`、`CurrentTurnReplayAfterContinuationIsNotRejected`、`FirstFrameStickyMissFailsLoudlyWithPreviousResponseNotFound`、`FirstFrameStickyHitContinuesWithPreviousResponseID`、`FirstFrameContinuationPinsBoundAccountInStickyWeightedMode`：旧夹具未设置已发布数据库默认开启的 AllowLongContext，续接先被本地上下文策略拒绝。只补齐这些路由夹具；真实受限 Key 的上下文检查不放宽。用户等待超时和队列满恢复 1013 关闭码，存储异常仍为 1011；移除已被带分组限额的统一准入路径取代的未使用旧 helper。
- `TestOpenAIWSSSEIncompleteRegionalHandlerOwnsSingleResponse`、`TestOpenAIGatewayService_Forward_WSSSEAccelerationInvalidEncryptedContentStripsOnNextTurn`：HTTP 客户端的原生 WS 决策过早降级为 HTTP，后续 opt-in 加速无法恢复，测试 HTTP stub 无响应时触发空指针。首次决策即包含现有加速策略，保留原始执行作用域、区域计量、无输出后重放和加速排除条件。
- `TestGroupSmartWSFailureDeliveredBeforeVisibleOutput` 的 normal/passthrough bare_only：同一个裸错误在收尾记录两次。合并为一次保留失败用量的原始错误记录，仍仅交付一个脱敏终态，保持响应提交及禁止重放。
- `TestGeminiCompatibilityMediaPolicyIsTargetScoped`、`TestAntigravityCompatibilityMediaPolicyIsTargetScoped`：按主上游当前 `claudeDocumentToGeminiPart` 核实，base64 文档已统一走 inlineData。更新旧的文本载体断言，继续逐一校验 MIME 与原始数据，保留 text/plain 文本、图片、PDF、OAuth 和平台隔离断言。这是视觉/文档输入，不是 fork 生图二开。删除无人调用的旧图片别名，测试调用现行媒体 helper。
- `TestGeminiStreamingWriteFailureStopsAtCollectedUsage/messages`：Vertex 新接入共享 Antigravity renderer 后继续读取并覆盖断开时已收集用量。为 Vertex 添加逐行消费许可和写失败立即停止策略，避免异步预读后续用量；其他 Antigravity 调用原有 drain 行为保留。空流按主上游 renderer 拒绝，不伪造完成或零用量成功，测试明确验证错误和空结果。
- `TestQQBotFullGroupCommandsAndMentionedChat`：绑定用户的邀请说明补回参与条件和邀请人充值门槛，不改资格判断或奖励记账。
- `TestScheduledTestActionsIntegration/intelligence_routing_and_historical_reviews`：隔离夹具补建新增全站题库读取依赖的 settings 表，不改生产迁移或读取错误处理。
- `TestIssue594ProductionGatewayConnectionRouteAndAccountSafety`：显式 session header 的哈希分支补齐授权连接粘性键，使已保存会话保持原连接，禁用后的连接仍不能悄然切换。补充所有已支持 session header 的定向回归。
- lint 四项：显式忽略事务 defer Rollback 的清理错误；旧 WS/媒体别名按现行调用点处理；普通 namespace helper 复用 endpoint helper，保留 compact 和 standalone 输入语义。

Release、打包归档、校验和、源码提交绑定和更新清单 19 项、发布恢复 6 项、功能排除规则 12 项回归通过，发布镜像脚本语法检查通过。功能排除检查按 `upstream/main` 通过；92 个主上游批量/异步图片及意图识别文件逐字节一致，354 份已发布 SQL 原文和 38 个 checksum 字面值全部保留。本轮不新增排除路径，无未合并索引项；未修改迁移、冻结余额、发布版本或生图入口。

本轮端口测试执行受沙箱限制：`TestCapacityRecoveryWSRetriesOnlyCurrentTextTurn/http_bridge` 在 `httptest.NewServer` 报 `listen tcp6 [::1]:0: socket: operation not permitted`；Docker API socket 同样被拒绝，不能在此重跑真实数据库集成用例。未跳过/放宽这些断言，完整普通、unit、integration 和 lint 验收交由外层脚本重跑。其余定向验证结果及完整输出保存在 `/tmp/dec03-concentrated-repair1/`。本轮仅修改工作树并检查 diff，不 fetch、暂存、提交、推送、打标签、发布、重启服务或访问密钥；未发布新版本。

补充验证结果：handler/路由的强制 effort、ultra 后缀及 composite 回归通过（1.336s / 0.265s）；用户/分组准入、队列关闭码及受限 Key 上下文错误回归通过（0.884s）。服务层保留全部 1,227 个生产文件，并按原失败用例及夹具依赖编入 114 个测试文件，六组原始回归通过（0.233s）：Gemini/Antigravity 媒体、Gemini 写失败计费、Smart WS 单一失败日志、WS SSE 加速密文 lineage、显式 session header 授权连接绑定。没有把该定向执行计为全部 1,907 个服务测试文件的完整 unit 通过。

本机完整服务测试包编译曾报 `compile: signal: killed`；内存受限重试未完成后结束，随后以上述原用例定向验证完成修复确认。本机 `golangci-lint v2.13.0` 的导入器无法解析 Go 1.27.4 标准库，报 `export data version 5 is greater than maximum supported version 4`（`internal/cpu` / `internal/goarch` typecheck），因此不能宣称完整 lint 通过。尝试只用缓存源码在 `/tmp` 构建匹配导入器，因离线依赖 `github.com/dlclark/regexp2@v1.12.0` 不可用而停止；未更改项目工具链、lint 配置或依赖。完整 lint、真实 WS 及数据库集成验收仍由外层脚本执行。

## 2026-12-03 最终三上游兼容审查（第 1/3 轮）

本轮接手已合并候选 `79f0f43e4e`，相对本项目 `origin/main=6d7bdf1225` 复核三阶段结果。主上游为 `874e1b337a`，第二上游为 `0adaa892f4`，第三上游为 `5396110a69`，三个引用均已包含在候选中。累计审查从已发布的 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 开始，包括此前已合入但未发布的更新；三个来源去重后为 **5082 个非合并提交**。前阶段报告中的 5003 仅是第三上游合入前的来源集合，不能用作最终累计计数。

跨阶段复核发现并修复 `backend/internal/handler/openai_codex_models_handler.go:writeLocalCodexModelsFallback` 的权限缓存兼容问题：主上游新增的本地目录回退直接读取 `If-None-Match`，绕过本项目针对用户禁用模型的 `modelsIfNoneMatch`，可能在权限收紧后返回 304，让客户端继续显示旧的完整目录。回退现与正常/固定账号目录使用同一过滤入口；受限用户获得 200、过滤后的模型列表且没有共享 ETag，未受限用户原有 304 缓存仍保留。新增回归覆盖上游 5xx 与空目录两种回退，以及旧 ETag 和 `*` 条件头；先在未修复代码上复现实际 304，再修复生产入口。不改变执行模型授权、价格或调度。

主上游普通生图、编辑、异步单图及原生批量生图全部保留；79 个原生批量、异步和意图识别文件逐字节一致。逐段核查 `handler/openai_images.go`、`service/openai_images.go`、`openai_images_responses.go`、`openai_image_size_routing.go` 相对主上游的差异，保留通用 Key/账号准入、健康分类、严格分层/利润粘性、Excel 不支持端点拒绝和 HTTP2 错误处理。BPS relay、工具截图、QQ 图片引用是图片输入/视觉理解，不属于生成/编辑执行路径。

本轮明确核对下文“主上游集中冲突审查”列出的 64 个 fork 生图专属/退役入口路径全部不存在；共用位置 `backend/internal/qqbot/help.go:helpSystemItems` 不包含生图命令，`frontend/src/i18n/locales/{en,zh}/index.ts` 不接入 imageUsage。共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go` 仍不存在。功能排除规则同时检查共用文件接线；普通账号池、普通代理池、供应商钱包、视觉输入不受排除影响。

数据库复核保留全部 354 份已发布 SQL 原文及 38 个 checksum 字面值。历史迁移以完整文件名为身份，已有同数字前缀的已发布文件不改名；本轮新增 418/419 与候选其余文件不撞号，承接第二上游原 379/380 的 DDL 及依赖。保留累计 406–417 的整合结果和 runner 的归档/兼容执行边界；302 在新库只建立非生图引用，已执行库的历史表和记录仍保留。159–169/187/234 历史批量迁移、任务、账务及冻结余额不删除，不执行数据库操作。

继续保留第二上游渠道来源聚合、全站题库/执行顺序、逐轮逐题结果、分组探针的零客户费用和预约幂等记账，以及质量恢复、严格分层/利润、Codex/Excel/BPS/Mihomo、普通代理池、QQ 非生图、支付/发票/充值券和 USDT。第三上游保留 DeepSeek 文件归属/工具、风控账号排除、受限用户 ETag 隔离、有界 bridge 历史、输出后不重放、Redis PERSIST/EXISTS 和 Redis 6.0 写入、模型指纹冻结库；已有区域授权、SLA/免费层统计、MCP OAuth、视频及 AI 运维的权限/预算/归属/outbox 边界保持。退役的 VIP 自动垫付写入、路由和工作流不恢复，历史只读查询继续保留。

累计剩余边界沿用各阶段已记录的具体风险：新旧认证/槽位/outbox 节点混跑，旧破坏性迁移已执行且无备份的数据恢复，历史任务/冻结余额对账，利润快照与视觉裁判失败放行，IPv6 状态回滚/地址段重叠，USDT 金额复用/跨库同地址及迟到支付归属，QQ 奖励退款与迟到资格，邮箱黑名单缓存/初读放行和出口 DNS/视觉 URL 边界，已发生上游费用及断连 usage/quota 镜像补写，通知丢失/密钥一致性，AI 应急传播证明与历史清理，探针记账重试耗尽，模型指纹封闭参考集及调度缓存非 CAS 竞态。另明确主上游 `securityaudit/prompt_inline_data.go` 自带的已接受边界：图片仅验证签名与尾标，伪造图片封装可隐藏 base64 文本；结构化图片本就不做文字审计。本轮保留主上游实现，不将它误报为完整图片结构校验。

验证证据记录于 `/tmp/dec03-final-review/`；使用独立临时索引与对象目录检查累计/增量空白和真实冲突标记，真实索引原样保留。完整 backend unit/integration、lint、安全及构建验收仍由外层执行，不把定向回归称为全量通过。本轮不 fetch、暂存、提交、推送、打标签、发布或重启服务，版本仍为 `2026.10.23`，未发布新版本。

本轮验证补记：服务层、handler 和仓储定向回归通过（0.600s/1.385s/0.286s）；修复后的 Codex 目录/缓存回归通过（1.595s），覆盖新增权限收紧用例及既有未受限用户 304。Antigravity、apicompat、ModelTrace 和提示审计定向回归通过，完整 vue-tsc 类型检查通过；12 项排除规则和 17 项发布元数据回归通过。前端完整测试中最初未收集成功的四个大型套件独立复跑全部通过（159 + 515 项），没有改动原断言。

前端完整套件总表另发现 `QualityProtectionStatus.spec.ts` 一处旧断言仍写死“鹈鹕作品 · 人工否决”，与第二上游 `c38804c726` 引入自定义题库后的通用“作品”文案不符。只将固定名称改为“作品 · 人工否决”，保留逐模型归属、人工否决、原始审批说明、无关糖果题排除和恢复进度全部检查，不回退自定义题库或更改生产审核逻辑。完整前端本次执行未计为整套通过：未改动的 `codexQuickConfig.spec.ts` 在 tree-sitter-batch 解析处未返回，独立执行达到 30 秒限时后结束；其余结果及修复后复验日志保留供外层重跑完整验收。

最后复验：作品题断言、监测流程及 i18n 六个套件共 54 项测试通过，修改文件 ESLint 通过；合并各次原始运行记录后，745 个前端套件已验证通过。临时依赖链接已清除，工作树只保留本轮四个审查/修复文件。

## 2026-12-03 全量验证集中修复（第 3/3 轮）

读取本轮完整失败清单及其唯一独立日志 `20261202T163001Z-577517-check-_.log.krh1nq`，逐项提取全部失败。唯一失败检查为后端 unit：`TestPoolCapacityExhaustionPreservesClassificationOnWire` 及 `TestPoolCapacityTwoLayersKeepHealthyCandidatesAndBoundAllBusy` 的 `status=429/503/200`、`retry=2`、`healthy=false` 三个子用例，共四处均为期望 `Retry-After: 2`、实际为空。共同原因是 handler 合并后的容量卸载分支一律丢弃重试提示，覆盖了第三上游 `02607a2914` / `07de6b73ed` 保留两层普通账号池容量语义的行为；普通账号池不属于共享账号池排除项。

集中修复 `applyRateLimitRetryAfter`：仅对已识别的请求级容量卸载保留严格解析的 1–8 秒 `Retry-After` 秒数，与现有服务层请求级重试预算一致，并继续遵守配置上限。超过短期预算的提示直接忽略，不将长冷却截短后伪造恢复时间；日期、正文提示、溢出、负数、凭据文本及头注入均不由此分支转发。已提交响应不再修改提示。真实 429 的既有毫秒转换、脱敏、配置上限及普通 5xx 拒绝策略保持。保留原失败断言及两层真实调度／Forward 用例，新增短期上限、长窗口、配置上限、缺失／非法／私密提示及已提交流的 14 个边界子用例；未改变换号次数、持久冷却、账号健康、计费或权限。

按当前 `upstream/main=667902572f` 执行功能排除检查通过，12 项排除规则回归通过；65 个主上游原生批量／异步图片专属文件逐字节一致。重新逐段核对普通图片 handler、service、Responses 和尺寸选路相对主上游的差异，仍为通用 API Key／账号准入、调度健康、严格分层／利润粘性、Excel 原生端点拒绝和 HTTP2 恢复。主上游原生生图、编辑、异步单图及批量生图保留，两个 fork 的生图二开和共享账号池沿用现有排除路径；本轮没有新增排除路径或未解决文本冲突。迁移文件和 runner 没有修改，发布基准的历史 SQL 原文和全部 38 个 checksum 字面值保持。

本轮再次执行 Release 工作流／归档／校验和／源码提交绑定／更新清单 19 项及发布恢复 6 项回归，全部通过；发布镜像脚本语法检查通过，未发现需要修复的打包或发布元数据。外层最新完整验证也已通过普通后端测试、真实 integration、vet、lint、漏洞检查、前端检查／完整测试／构建／审计和部署验证，不用上一轮完整验证代替修改后的整套验收。

修改后的 handler 定向 unit 集合通过（0.792s）：包含两个原失败顶层测试的全部子用例、新增 14 个边界、两层健康候选／全忙换号／冷却到期／真实配额隔离／语义输出后不重放，以及 `FailoverExhaustion`、真实 429 提示、BPS 本地图片准入和 `ModelCapacityExhausted` 回归。服务层补充 unit 集合通过（0.162s）：包括全部 `PoolCapacity`、容量卸载及模型规则保护、OAuth 容量重试／截止时间、真实限流提示和配置上限用例。首次命令因默认只读缓存造成标准库解析失败，改用已有 `/tmp` 可写缓存及项目要求的 Go 1.27.4 后，两组原始测试均实际运行通过，没有降低工具链、删改既有断言或跳过失败测试。354 份已发布 SQL 原文、38 个 checksum 字面值、真实冲突标记为零、无未合并索引项及最终 diff 空白检查均通过；本轮清单没有遗留未修项。完整验证仍交由外层脚本重跑。

本轮仅修改工作树并检查 diff，未 fetch、暂存、提交、推送、打标签、发布、重启服务或访问密钥；未发布新版本，服务版本仍为 `2026.10.23`。验证日志位于 `/tmp/dec03-repair3/`，修改后的完整验证由外层脚本执行。

## 2026-12-03 全量验证集中修复（第 2/3 轮）

读取本次全部四项失败检查的独立日志（普通测试 `nlDz7J`、unit `o14tFf`、integration `0jn3xn`、lint `2ma6Fe`），集中修复以下共同原因：

- `TestNormalizeCodexAgentContextUnknownNames`、`TestNormalizeCodexBrowserTabsNameVariantsUseOwnTag`：主上游 `638b48c876` / `f84d1d3eb2` 新增未知 agent 上下文名称兼容，但合并后的 `apicompat` 来源投影仍只接纳旧名称。补齐安全的用户文本投影；保留原始 HTTP 来源、完整字段与出现次数匹配、重复 JSON 字段拒绝、三种调用 ID 保护、已知页面信封校验、原生 Responses 透传及无来源协议转换拒绝。未知名称只在符合安全字符规则时进入标签，否则用通用标签。compact 的旧未知名称拒绝断言改为检查主上游新增的用户文本表示，增加未知名称的调用身份与来源防伪回归。
- `TestModelCapacityExhausted_CommittedStream`：已提交流不再修改 Retry-After。`TestFailoverExhaustionCapacityShedOmitsRetryAfter` 与 `TestOpenAIResponsesExcelBPSImageBusyOnEveryAccountReturns503`：区分上游容量卸载与本地准入拒绝；前者不转发长冷却，后者保留既有安全的 1 秒提示。真实 429 的脱敏、截断和配置策略保持。
- `TestOAuthDegradationOutboxSchedulerChain/live_compensation`、`restart_durable_retry` 以及 `TestOAuthDegradationGroupOutboxSchedulerChain`：调度快照新增的 Redis `PERSIST` 未被集成夹具添加隔离前缀，导致初始发布失败、恢复写权限后仍然 NOPERM、持久重试无法完成。给共享夹具补齐该命令；没有放宽 ACL、改写生产调度、延长超时或绕过真实持久重试断言。
- lint 的 3 条 errcheck 和 3 条 ST1005（定向复查又修复恢复队列中的同类第 4 处 errcheck、汇率查询中的第 4 处 ST1005）：USDT 查询显式关闭结果集，保留扫描/迭代错误并处理正常关闭错误；Binance 错误文本使用小写开头。订单认领、签名验证、幂等入账及历史查询逻辑保持。

按当前 `upstream/main=667902572f` 运行功能排除检查通过；46 个已有原生图片文件逐字节比对通过。再次逐段检查普通图片 handler、service、Responses 和尺寸路由相对主上游的差异，均为通用 API Key/账号准入、调度健康、严格分层/利润粘性、Excel 原生端点拒绝及 HTTP2 恢复。原生普通生图、编辑、异步单图和批量生图保留；两个 fork 的生图二开及共享账号池专属路径沿用现有排除清单。本轮没有新增排除路径或未解决文本冲突。

相对发布基准 `v2026.10.23` 的 354 份 SQL 原文不变，runner 中全部 38 个已发布 checksum 字面量保留，本轮没有修改迁移或数据库内容。Release 工作流、归档、校验和、源码提交绑定及更新清单的 17 项回归、发布恢复 6 项、功能排除 12 项和协议兼容包全量测试通过，发布配置及版本元数据无需改动。完整验证由外层脚本重新执行。

失败清单中的 handler 专项全部通过，服务层独立上下文/工具身份边界回归通过；Binance 定价与禁用入口、USDT 舍入专项通过，6 个 USDT PostgreSQL 用例因缺少 `BINANCE_TEST_POSTGRES_DSN` 按既有夹具跳过，未计为数据库验证通过。仓储 integration 测试二进制编译通过；以 `CI=true` 运行两个 OAuth 降级链测试时，TestMain 明确报 `docker is not available (CI=true); failing integration tests`，因此真实链路仍需外层实跑。额外的 `TestNamedStandaloneContextSurvivesHTTPOAuthToolContinuation` 因沙箱 `listen tcp6 [::1]:0: socket: operation not permitted` 无法执行，未绕过其监听断言。实际命名空间函数的 `PERSIST` 前缀及幂等处理独立验证通过。

本机 golangci-lint v2.13.0 内嵌旧 x/tools，报 `export data version 5 is greater than maximum supported version 4`，并非新的源码 typecheck 错误；仓库 CI 已固定支持当前工具链的 v2.14.0，未降级项目 Go 版本。使用 `/tmp` 中基于缓存源码和兼容 x/tools 构建的临时 errcheck / staticcheck，对服务层和支付 provider 生产代码执行 errcheck 与 ST1005 复查，最终全部通过；覆盖日志中的 6 项及额外发现的 2 项同类错误。最后修改后的服务层专项（包含汇率阈值、异常拒绝及缓存）、最终功能排除、冲突标记和 diff 空白检查均通过。完整 lint 仍由外层执行。

本轮仅修改工作树；未对项目执行 fetch、暂存、提交、推送、标签、发布、服务重启或密钥访问，未发布新版本。验证日志位于 `/tmp/dec03-repair2/`。

## 2026-12-01 全量验证集中修复（第 1/3 轮）

完整失败清单仅有前端完整测试；独立日志为 `20261201T163001Z-2704344-check-_.log.djcYXR`，736 个套件中仅 `DeepseekToolPricingFields.spec.ts` 的 `shares a dismissal across pricing dialogs and persists it for this user` 失败，错误为第 33 行期望按钮存在但实际不存在。该测试逐字继承 `ranxi/production`，与本项目已退役 `NewFeatureBadge` 的行为及既有回归冲突。

将该用例改为验证无用户及两个用户身份下均不显示徽标，创建、编辑和重新打开的表单仍可使用，历史偏好保持原文；通过真实输入验证工具价格单位转换、零价、清空及弹窗间隔离。保留已有工具价格换算、通配规则和中英文文案断言，没有恢复徽标。仅修改测试和本记录，权限、计费实现、调度、日志和数据库运行逻辑保持。

外层本次完整验证中的 Release 工作流及打包元数据、后端各项、前端类型检查、构建及安全审计均已通过；本轮补充 Release／归档／校验和／提交绑定／更新清单回归 17 项、功能排除回归 12 项和前端三个套件 15 项测试通过。按 `upstream/main` 执行功能排除检查通过，保留主上游原生图片功能，未新增 fork 生图或共享账号池路径。相对 `v2026.10.23` 的已发布 SQL 原文检查通过，17 条历史 checksum 兼容规则参数全部保留。整套验证交由外层脚本重跑。

本轮前端全量类型检查、修改测试文件 ESLint、最终 diff 空白和冲突标记检查均通过。没有 fetch、暂存、提交、推送、打标签、发布、服务重启或访问密钥；未发布新版本。

## 2026-12-01 第三上游集中冲突修复（第 1/3 轮）

接手 HEAD 为 `1cb3df7c0`，本项目基线 `origin/main=eca5ff3a7`，主上游 `f53641e53`、第二上游 `8867bca3d` 已合入，当前合并第三上游 `33ccaf48c`。读取三个上游的本地提交记录与双方实现，没有 fetch。累计窗口从 `v2026.10.23=23fd58735` 开始，三个上游去重后为 **4838 个非合并提交**；此前已合入但未发布的全部更新和风险仍在本次审查范围内。

逐段解决 31 个文本冲突文件，并修复自动合并的语义冲突：

- `wire_gen.go` 和 handler provider 同时保留定时测试与用户历史垫付查询；消除重复 provider。服务版本保持 `2026.10.23`，没有发布新版本。
- 历史垫付查询新增只读仓储，在 repeatable-read、read-only 事务内按认证用户读取待付款总额和 ID 游标分页；不读取私有触发标识/备注，不复活已退役的自动发放、配置写入或邮件队列。用户详情与充值页保留第三上游的历史查询，前端补齐翻页和重试文案。
- DeepSeek 保留 search/fetch/OCR/ASR/TTS、文件归属、文件上传配额、多分组准入、按工具单位定价及跨协议输入兼容。新 handler 适配本项目正文错误签名、准入否决和 429 恢复参数；头覆写沿用本项目带调用身份上下文的实现。账号 extra 更新融合原有质量状态剥离、保护状态、Excel 授权、Astra pause、Codex 用量快照及事务 outbox，不以第三上游简化版覆盖原逻辑。批量凭据编辑的历史标量/JSON null 保护放在最终 SQL 表达式外层，同时覆盖 Excel 授权和保护状态处理，避免新增内部 guard 被本项目外层 JSONB 操作绕过。
- 文件 owner 固定选路保留本项目严格分层、API Key fallback、利润门与风险选路；风险指定账号不持有该文件时拒绝调度。工具 handler 继续使用本项目准入否决预算，否决不占实际上游换号次数；严格分层记录真实失败并遍历有限候选，不被普通换号上限提前截断。原生图片尺寸分档与溢出粘性逻辑保持。
- 断线后的 OCR/TTS 槽位续租保留原有账号准入；用户分组续租跟随原子回退后的分组和额度，代理池续租固定原出口，释放幂等并停止续租。DeepSeek 工具在最终账号刷新时恢复已预留代理，并拒绝代理池或并发上限变化，避免用默认出口发送已预留其它出口的请求。API Key 槽位继续使用本项目已有的独立生命周期。
- Claude 工具恢复保留可选开关和单次恢复边界、原参数字节、真实用量与终态错误身份；结构化安全拒绝不进入账号惩罚/再切换；保留本项目已有的明确 safeguard-policy 文本终止边界，并分别覆盖普通 api_error 的原有切换与已知策略文本不重试。恢复重发使用本项目账号出站包装，保留实际并发和既有 429 预算。代理 TCP 阶段标记与 TLS session cache 同时保留，模型目录仅在实际发送时选择代理，缓存读取不轮换出口；保留 IPv6/退役账号检查。
- IP 白名单和记录分页融合本项目通用控件、焦点与键盘操作；RPM 保留 OAuth 自动配置默认 200、账号编辑默认 0 和显式关闭语义。账号运维余额刷新、邮箱增量添加、400 历史诊断、WS 当前 turn 凭据错误单次留档保留。公告徽标沿用本项目退役行为，相关新增测试改为验证设置仍可使用。

本轮再次逐路径核对既有排除记录。复核发现上一版把 65 个主上游原生批量专属文件和 7 个异步单图文件列入 `excluded_batch_image_paths`，名称容易误导；这些文件实际均逐字节等于当前 `upstream/main`，必须保留，不属于被排除功能。现已从排除路径清单中移除，仅列出确属 fork 且候选中不存在的专属文件。普通图片 handler/service/尺寸路由仍逐段对比主上游；其中 API Key 并发、调度准入、账号健康、Excel 原生端点拒绝、HTTP2 恢复及本项目严格分层/利润准入属于通用或本项目行为，保留。两个 fork 的额外模型/路由/计费/最低收费/QQ 生图/BPS 生成端点继续排除。混合代码位置包括 `backend/internal/handler/openai_images.go`、`backend/internal/service/openai_images.go`、`backend/internal/service/openai_images_responses.go`、`backend/internal/service/admin_group_duplicate.go`、`backend/internal/service/deepseek_recovery_projection_test.go`、`backend/cmd/server/wire_gen.go` 及 `backend/internal/repository/migrations_proxy_pool.go`；按主上游实现核对并只排除 fork 生图逻辑，保留非生图行为。`backend/migrations/302_qq_bot_image_intent.sql` 的文件身份和已发布内容保持，runner 仅对新安装执行保留图片引用来源 ID 的 DDL，不创建 fork 生成计划表。图片输入、OCR 和视觉理解继续保留。

发布基准的 354 份 SQL 原文及 17 条 checksum 兼容规则均完整不变，累计新增仍为 242 份 SQL，本轮没有新增或修改迁移。第二上游 406–412、第三上游 413–415 的既有重编号和 DDL 依赖适配保持。批量历史 159–169/187/234、302 原 SQL 身份、checksum、历史记录和冻结余额均保留；没有执行数据库操作。

累计保留主上游 Codex、Gemini/Vertex、Anthropic/Antigravity 修复；第二上游的探针用量定价/智力详情、分组探针、流式监控、质量恢复、严格分层/利润控制、Codex/Excel/BPS/Mihomo、QQ 非生图、普通账号代理池及订单/发票/充值券；第三上游既有多分组授权、区域签名快照、HTTP/WS 历史保护、SLA、免费层统计、MCP OAuth 生命周期和 Grok 视频兼容。本项目更新器强制校验和继续保留。

明确继续排除的共享账号池专属路径：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

本轮删除或明确继续排除的 fork 生图二开路径（按主上游及两个 fork 树逐项复核）：
- `.github/scripts/image-header-timeout-screenshot.mjs`
- `.github/scripts/prepare-image-usage-free-fast-red.py`
- `.github/workflows/image-header-timeout.yml`
- `.github/workflows/issue765-image-scheduler.yml`
- `backend/internal/handler/admin/group_handler_image_choice_test.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/image_billing_response.go`
- `backend/internal/handler/image_billing_response_test.go`
- `backend/internal/handler/image_task_error_message_test.go`
- `backend/internal/handler/moderation_upstream_images_test.go`
- `backend/internal/handler/pr714_image_header_timeout_test.go`
- `backend/internal/pkg/imageeditcompat/convert.go`
- `backend/internal/pkg/imageeditcompat/convert_test.go`
- `backend/internal/qqbot/chat_image_tool.go`
- `backend/internal/qqbot/chat_image_tool_integration_test.go`
- `backend/internal/qqbot/chat_image_tool_test.go`
- `backend/internal/qqbot/image_edit.go`
- `backend/internal/qqbot/image_edit_integration_test.go`
- `backend/internal/qqbot/image_edit_test.go`
- `backend/internal/qqbot/image_intent.go`
- `backend/internal/qqbot/image_intent_eval_test.go`
- `backend/internal/qqbot/image_intent_helpers_integration_test.go`
- `backend/internal/qqbot/image_intent_integration_test.go`
- `backend/internal/qqbot/image_intent_store.go`
- `backend/internal/qqbot/image_intent_test.go`
- `backend/internal/qqbot/image_output.go`
- `backend/internal/qqbot/image_output_integration_test.go`
- `backend/internal/qqbot/image_output_test.go`
- `backend/internal/qqbot/image_progress_integration_test.go`
- `backend/internal/qqbot/setup_image_integration_test.go`
- `backend/internal/repository/batch_image_money_integration_test.go`
- `backend/internal/repository/batch_image_owned_money.go`
- `backend/internal/repository/batch_image_receipt.go`
- `backend/internal/repository/batch_image_receipt_integration_test.go`
- `backend/internal/repository/batch_image_snapshot_roundtrip_integration_test.go`
- `backend/internal/repository/image_billing_recovery_export_test.go`
- `backend/internal/repository/image_billing_recovery_integration_test.go`
- `backend/internal/repository/pr714_image_header_timeout_test.go`
- `backend/internal/repository/scheduler_cache_image_authorization_integration_test.go`
- `backend/internal/repository/scheduler_cache_image_authorization_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_legacy_receipt_test.go`
- `backend/internal/service/batch_image_money_precision_test.go`
- `backend/internal/service/image_intent_prefilter_test.go`
- `backend/internal/service/image_task_error_message_test.go`
- `backend/internal/service/image_usage_billing.go`
- `backend/internal/service/image_usage_billing_test.go`
- `backend/internal/service/openai_excel_bps_images.go`
- `backend/internal/service/openai_excel_bps_images_e2e_test.go`
- `backend/internal/service/openai_excel_bps_images_test.go`
- `backend/internal/service/openai_image_routing.go`
- `backend/internal/service/openai_image_routing_test.go`
- `backend/internal/service/openai_images_allowlist.go`
- `backend/internal/service/openai_images_allowlist_test.go`
- `backend/internal/service/openai_images_billing_error_test.go`
- `backend/internal/service/openai_images_form_compat_test.go`
- `backend/internal/service/openai_images_gif_test.go`
- `backend/internal/service/openai_images_header_timeout_test.go`
- `backend/internal/service/pr885_images_refresh_test.go`
- `backend/internal/service/qq_bot_setup_image_test.go`
- `backend/migrations/305_batch_image_owned_money.sql`
- `backend/migrations/369_qq_bot_image_intent.sql`
- `docs/OPENAI_IMAGE_ACCOUNT_ROUTING.md`
- `docs/extra-image-models.md`
- `docs/features/image-usage-billing.md`
- `docs/image-edit-form-compat.md`
- `docs/screenshots/image-usage/README.md`
- `docs/screenshots/image-usage/manifest.json`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/components/account/ExtraImageModelsField.vue`
- `frontend/src/components/admin/qqbot/QQBotImageAISettings.vue`
- `frontend/src/components/admin/qqbot/__tests__/QQBotImageAISettings.spec.ts`
- `frontend/src/i18n/locales/en/imageUsage.ts`
- `frontend/src/i18n/locales/zh/imageUsage.ts`
- `frontend/src/utils/extraImageModels.ts`

累计仍未消除的产品边界：
- 累计迁移 300 将 API Key 摘要化，旧明文认证节点不能混跑，回滚旧认证程序需要匹配的数据库备份。
- 已经执行旧版 324、390、398 退役迁移且没有完整归档的数据库，无法恢复此前删除的遥测和流量历史；当前归档只能保护后续升级。
- 迁移 353 停调旧 VM 母/影子账号；旧版 404 缺少完整出口和停调前状态，405 只能恢复可辨识的代理绑定，相关部署仍需核对归档并迁移出口。
- 缺少 Redis 队列的历史批量任务及旧 fork 已提交但未终结的供应商任务，可能不能由原生恢复流程自动结算，冻结余额仍需对账。
- 利润配置或快照读取失败时保留放行策略，异常期间可能选择低于目标毛利率的账号。
- 质量检测中 HTML 生成成功但视觉裁判不可用或失败时仍可能判定通过，恢复未经视觉确认的账号。
- 新区域签名快照字段会被旧版严格 reader 拒绝，混用新 publisher 与旧 reader 可能中断区域鉴权。
- 共享 Redis 槽位命名空间内混用不同 API Key TTL，短 TTL 实例可能提前裁剪活跃长 TTL 槽位并超授容量。
- EasyPay 回调仍拒绝非标准附加字段，相关支付依赖标准回调或主动查询和对账恢复。
- 图片下载使用环境代理时，本地 DNS 预检无法约束代理实际解析的目的地址，代理仍需限制私网访问。
- Claude 防护可能拒绝刻意在独立文本块开头展示同形已声明工具示例的回复；此类示例需要代码围栏或前置说明。
- DeepSeek 上传已发送但结果不明时，Redis 配额预占不会自动过期，需核对上游库存后定向释放；旧节点不执行新增配额准入，混用新旧上传节点会绕过配额。

前端 19 套件共 456 项专项测试通过（对修复后的三个套件最终重跑 98 项通过），全量类型检查和冲突文件定向 ESLint 通过；前端打包及最终后端生产构建通过，产物均仅在 /tmp。Vue 类型检查与打包分开执行。部署 compose 安全回归、正文/解压预算、代理 TCP 阶段、配额配置、IP 白名单和 apicompat 包专项通过。专项不能代替完整后端、真实空库/升级数据库集成及远端 CI。

最终后端边界专项：handler 26 个顶层用例/118 项测试与子测试、仓储 6 个顶层/13 项、管理 handler 2 个顶层/12 项、中间件 5 个顶层/61 项和路由 3 个顶层/7 项全部通过，合计 42 个顶层/211 项；使用正式 Go 1.27.4，并关闭 service 包优化及内联以控制测试编译资源。保留真实生产类型的固定代理公共 API 独立回归也通过，临时测试目录已删除。最终生产构建保留正常优化，仅沿用已验证的 service 包禁用内联参数；前后端产物仅在 /tmp。完整 service 包尝试没有完成，早先 269 项断言通过后遇监听限制，不把非零退出的整包运行记为通过；真实 Redis/数据库和网络监听用例由外层继续验证。本阶段发现的行锁 mock、退役夹具引用、标量 extra 的 SQL guard 和安全拒绝测试语义问题均已修复并重跑对应专项。

真实索引及全部 `:2/:3`、HEAD/MERGE_HEAD 保留接手状态。没有 fetch、git add、commit、push、打 tag、发布或服务重启；临时 Git 索引和对象只写入 `/tmp/dec01-ranxi-review/`。验证、逐路径来源、迁移及累计窗口证据也位于该目录。

## 2026-12-01 第二上游集中冲突修复（第 1/3 轮）

接手基线为 `origin/main=eca5ff3a7`，当前合并 `overdraft/sub2api-custom=8867bca3d`，主上游仍为 `f53641e53`。读取三个远端的已有提交记录；按本轮要求没有 fetch。第三上游当前引用为 `33ccaf48c`，其中 `eb464c37c` 之后的新增内容属于后续第三上游合并阶段，本节不把它们记为已合入。累计审查窗口仍从已发布 `v2026.10.23=23fd58735` 开始，当前已纳入的三个上游去重后有 4770 个非合并提交，包含以前已合并但尚未发布的更新。

本轮处理四个文本冲突文件，没有整文件选择一方覆盖另一方：服务 `VERSION` 保持本项目已发布日期 `2026.10.23`，第二上游版本通过 `FORK_VERSION` 表达；`wire_gen.go` 只给已有的账号测试服务补入定价解析器，保留原有插件依赖顺序、CRS 导入校验和配置、性能服务的 Redis/配置参数以及原生批量任务启动/停止接线，避免重复声明服务。`UsageTable.vue` 融合第二上游的探针账号成本和未定价显示，同时保留本项目客户成本快照、探针附加费明细、可固定的弹层、移动端交互、排队耗时和缓存率。`UsageView.vue` 的导出保留缓存率列及完整身份/模型审计列，未知探针成本与账号倍率导出为空，用户扣款继续为零。

第二上游本轮新增的定时探针定价及智力检测详情弹窗完整保留：成本按实际出站模型、reasoning effort、请求时间、账号倍率和分组/渠道规则计算；每次实际请求沿用独立预占及幂等留档，不扣客户余额。详情弹窗保留轮次、账号分页、模型切换、检查项、请求取消和失败重试，展示的是既有 HTML 输出及视觉理解，不是图片生成。沿调用链核对缺失最终 token 的处理：既有账号统计定价助手对零 token 成本返回 nil，保持未知，不需要额外改写；不依赖 token 的有效按次账号报价继续保留。新增包含缓存率列的已定价/未定价探针导出回归。

重新逐项核对此前 101 个生图排除位置：75 个专属路径仍不存在；19 个有 fork 改写的原生批量路径继续采用主上游实现；其余共用文件只保留通用修复和历史兼容。65 个原生批量专属文件及 7 个异步单图文件与当前主上游逐字节一致。普通图片 handler/service 与主上游逐段比较，差异仅为通用 API Key 并发、调度准入、账号健康、Excel 原生端点拒绝、HTTP2 恢复以及本项目严格分层/利润准入后的粘性兼容；没有恢复 fork 的图片路由、模型授权、计费回执或最低收费。QQ 仅保留视觉输入、引用记忆及普通迁移回归；`migrations_proxy_pool.go` 对 302 仅执行引用字段 DDL，保留历史 SQL 身份，不创建生图意图队列。共享账号池专属的 `255_retire_shared_account_pool.sql` 和 `retire_shared_account_pool_integration_test.go` 继续明确排除，普通账号池和代理池保留。逐路径来源证据位于 `/tmp/dec01-review/excluded-image-audit.json`，原生文件证据位于同目录的 `native-audit.json`。

发布基准的 354 份 SQL 原文及迁移运行器原有 17 条校验和兼容定义均完整不变，累计新增 SQL 仍为 242 份，本轮没有新增迁移。历史批量 SQL 159–169、187、234 及 QQ 迁移 302 的原始文件及 checksum 均保留；第二上游 406–412、第三上游 413–415 的重编号及依赖适配保持原样。未删除历史任务、记录、归档或冻结余额。迁移清单和历史同号分组见 `/tmp/dec01-review/migration-audit.json`。

累计保留第二上游的分组探针、流式渠道监控、质量恢复、严格分层、利润控制、Codex/Excel/BPS/Mihomo、QQ 非生图、订单/发票/充值券；保留已合入第三上游的多分组授权、区域签名快照、HTTP/WS 历史保护、SLA、免费层统计、MCP OAuth 生命周期、Claude 工具文本防护和 Grok 视频兼容。主上游普通生图、编辑、异步单图及原生批量生图完整保留，更新器仍强制校验和。

累计仍需披露的具体边界沿用上一阶段，并核对相关代码未被本轮覆盖：摘要密钥不支持旧明文认证节点混跑；已执行旧退役迁移且无归档的历史数据不能恢复；旧 VM/代理退役部署仍需核对出口；丢失 Redis 队列或旧 fork 未终结供应商任务的冻结余额需对账；利润配置读取失败及视觉裁判不可用时的既有放行边界；区域签名快照的新旧 reader 兼容；共享 Redis 槽位混用不同 TTL 的容量边界；EasyPay 非标准回调字段拒绝；环境代理实际 DNS 目的地址不受本地图片预检约束；Claude 同形工具示例可能误判。没有把后续待合并提交、测试运行环境或尚未启动的远端工作流列为产品风险。

本轮验证：最终源码后端探针专项 22 个顶层用例、62 项测试及子测试通过（使用正式 Go 1.27.4，低并发并关闭 service 包内联）；前后端生产构建通过。前端用量表、智力轮次及导出共 3 套件最终 183 项通过（先前 182 项后补充导出回归，导出套件 36 项重跑通过）；预览隔离与国际化 5 套件 41 项通过。修改组件和其传递依赖的类型检查及修改文件 ESLint 通过；全量类型检查受内存上限中止，不记为通过。后端最终源码生产构建通过，产物仅在 `/tmp/dec01-review/sub2api-server`。仓储 integration 标签编译通过，未把编译等同于真实空库/升级集成执行。功能排除检查及 12 项规则回归、修改 Go 文件 gofmt、全跟踪源码真实冲突标记、临时索引相对 HEAD/发布基准的空白检查通过；真实索引、所有 stage 和 HEAD/MERGE_HEAD 未变。完整 service 包初次编译受资源限制终止，专项低并发重跑记录与最终构建结果保存在同一证据目录，不将专项验证宣称为完整验证集或远端 CI 已完成。

本阶段只修改工作树，真实索引和全部 `:2/:3`、HEAD/MERGE_HEAD 保持原样，供外层检查后暂存；未 fetch、git add、commit、push、打 tag、发布或重启服务。验证证据位于 `/tmp/dec01-review/`，不将专项验证表述为全量数据库升级或远端 CI 已通过。

## 2026-11-30 最终三上游兼容审查

本阶段接手的候选为 `9af3e3c90`，`origin/main=d6a0e8e77`，主上游 `f53641e53`、第二上游 `1e1a48f7d`、第三上游 `eb464c37c` 均为候选祖先。接手时工作树干净、真实索引没有未合并条目，前阶段的 8 处文件冲突已由外层合入候选；本阶段没有重建或改写真实索引。审查继续覆盖发布基准 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 到候选的全部累计差异，而非仅本次第三上游增量：三上游去重后 4769 个非合并提交，接手时净差异为 7576 个文件、1053744 行增加、54131 行删除。

重新生成合并提交的 remerge-diff，逐项核对 `.gitignore`、`handler/grok_media.go`、`handler/openai_page_context.go`、`service/gateway_upstream_response.go`、`service/grok_media.go`、`service/grok_media_video_billing_test.go`、`service/openai_gateway_forward.go`、`service/ratelimit_cn_providers.go` 的融合。确认上下文的原始 HTTP 来源和调用身份约束、工具名分片恢复和错误身份、Grok 视频回执归属及一次计费、过期窗口的保守判定同时保留；没有通过整文件选择一方覆盖另一方。

本阶段的生图来源核对补充如下：

- 65 个原生批量生图专属文件、7 个 `async_image*`/`image_task*` 文件与当前 `upstream/main` 逐字节一致。19 个批量路径在两个 fork 中存在差异，候选明确采用主上游原生实现，包括批量 job ORM/schema、handler、repository、资金预留/结算、公共 API、worker runtime、前端 API 和指南；排除的是 fork 的改写，原生功能保留。
- `handler/openai_images.go`、`service/openai_images.go` 和 `service/openai_images_responses.go` 逐段对比主上游，保留通用并发/准入、账号健康、Excel 原生端点拒绝和 HTTP2 恢复。`service/openai_image_size_routing.go` 另保留本项目既有严格分层、利润准入后的粘性绑定及连接能力上下文适配；尺寸分档本身来自主上游 `e452e41e4`、`6b565e45a`。这些适配没有加入 fork 的额外图片模型、专属选路或图片计费实现。
- QQ 的 `config.go` 仅把旧 `image_enabled` 配置兼容为图片引用记忆，不恢复生成能力；`migration_integration_test.go` 保留普通 QQ 迁移回归，并断言新库没有生图意图表/列。`repository/migrations_proxy_pool.go` 是保留的兼容适配：302 只执行引用字段 DDL，404 不退役普通代理池；列入生图排除代码位置不代表删除整个文件。图片输入、引用、BPS 视觉附件和普通采购统计继续保留。
- 继续明确排除 QQ 生图工具和设置、BPS 生成/编辑端点、额外图片模型授权、fork 图片计费回执和最低收费、fork 批量资金收据、对应队列/文档/测试；`pr885_images_refresh_test.go` 仍不存在。共享账号池专属的 `255_retire_shared_account_pool.sql` 及 `retire_shared_account_pool_integration_test.go` 仍不存在，普通账号代理池保留。

重新核验发布基准的 354 份 SQL 原文和迁移运行器原有 17 条校验和规则，均无修改或丢失；累计新增 242 份 SQL。第二上游的 406–412、第三上游的 413–415 保留重编号和 DDL 依赖。历史同号迁移继续按完整文件名记录；302 的原文/checksum、159–169/187/234 的历史批量迁移、历史任务和冻结余额均保留，404/405 的普通代理池兼容及退役数据归档继续生效。

本阶段保留主上游普通生图、编辑、异步单图和批量生图，以及 Codex、Gemini/Vertex、Anthropic/Antigravity 的原生修复；第二上游的分组探针、流式监控、智力检测、质量恢复、严格分层、利润控制、Codex/Excel/BPS/Mihomo、QQ 非生图、订单/发票/充值券继续保留；第三上游的多分组授权、区域签名快照、HTTP/WS 历史保护、SLA、免费层统计、MCP OAuth 生命周期、Claude 工具文本防护和 Grok 视频兼容继续保留。本项目更新器强制校验和未随主上游回退而移除。此前列出的摘要认证混跑、旧退役数据/出口、旧任务冻结余额、利润及视觉裁判放行、区域快照版本、Redis TTL、支付回调、代理 DNS 和工具文本示例误判等具体累计边界仍需随升级报告披露。

本阶段重跑冲突/迁移专项 144 个顶层用例（1269 项测试及子测试）、原生生图/尺寸与兼容适配专项 111 个顶层用例（364 项测试及子测试），全部通过；`apicompat`、`requestmodel`、`claude` 三包测试通过。前端 9 套件/170 项和类型检查通过；首次运行的测试断言已全部通过，但缓存写入只读依赖目录导致非零退出，随后以相同源码快照禁用缓存重跑，进程正常退出。功能排除检查、12 项规则回归、临时索引的真实冲突标记和相对 HEAD/发布基准的空白检查通过。没有把这些专项结果宣称为全量后端或真实数据库的空库/升级集成验证。

验证证据及逐路径来源清单位于 `/tmp/final-tri-review-1130/`。本阶段只补充审查记录，未发现需要进一步改动业务代码的未解决冲突；未 fetch、暂存、commit、push、打标签、发布或重启服务。前阶段关于保留三阶段条目的记述属于当时状态，本阶段以接手时的真实索引为准。

## 2026-11-30 第三上游集中冲突修复（第 1/3 轮）

基线为 `origin/main=d6a0e8e77`，主上游 `f53641e53`、第二上游 `1e1a48f7d` 已在 HEAD，当前合并第三上游 `eb464c37c`。累计窗口从已发布 `v2026.10.23`（`23fd58735`）开始，三上游去重后有 4769 个非合并提交（主上游 453、第二上游独有 83、第三上游独有 4233），包含以前已合并但未发布的更新。

- 逐段处理 8 个文本冲突文件。`.gitignore` 合并既有文档例外和 Claude 工具防护文档例外；上下文校验迁入 `apicompat` 后保留 handler 兼容入口、原始 HTTP 来源约束、重复键检查与普通工具结果快速路径。额外补回 `tool_use_id` 身份保护，并同步到独立输入的字节/对象判定，避免工具结果绕过续链证明。
- `gateway_upstream_response.go` 同时保留主上游的跨分片工具名恢复、缓存释放、安全拒绝与终态边界，以及第三上游的 Claude 工具文本检测、真实用量、错误 Write/FlushError 检查。恢复缓存写失败时也保留语义错误链；待定文本期间使用中立 ping，已交付内容不触发自动重放。
- Grok 冲突仅涉及视频：保留 done/completed 成功态、取消/失败/无输出拒绝计费、任务回执身份校验、原始模型和分辨率报价、固定生成参数，以及 status/content 的同一持久去重标识。兼容回执的下载路径重建到账号源站，不跟随匿名输出 URL。图片生成/编辑分支未引入 fork 扩展。
- 国产 Coding Plan 429 仅忽略同一窗口已确认过期的快照；缺失、畸形或仍有效的高用量继续使用额度窗口冷却。保留账号用量 PostgreSQL→仓储→服务→管理接口及组件的真实链路回归。
- 累计保留主上游普通生图、编辑、异步单图和批量生图、图片 URL 审核、Codex 工具名恢复和协议转换、Gemini thought signature、Antigravity 冷却和内存优化。第二上游保留流量感知分组探针、流式渠道监控、智力检测、质量恢复、严格分层、利润控制、Codex/Excel/BPS/Mihomo、普通账号代理池、QQ 非生图业务、订单/发票/充值券。第三上游保留多分组授权、区域签名快照、WebSocket 与 HTTP 历史完整性、SLA 归因、账号用量和 MCP OAuth 生命周期封禁。更新器继续保留本项目强制校验和安全约束。

以主上游当前树核对专属文件及混合文件接线，原生批量文件和异步单图实现保留；普通图片共用文件仅保留通用并发/准入、账号健康、Excel 路由拒绝和 HTTP2 恢复。继续排除 QQ 生图工具/界面与意图队列、Excel BPS 生图端点、额外图片模型/路由、图片计费扩展及 fork 批量资金收据；视觉输入、图片引用和普通采购统计保留。具体路径沿用既有排除清单，并明确核对 `backend/internal/service/pr885_images_refresh_test.go` 继续不存在。共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go` 继续不存在。

发布基准的 354 份 SQL 原文与 17 条 checksum 兼容定义完整不变，累计新增 242 份 SQL。本次第三上游增量没有迁移。已有第二上游撞号迁移为 406–412，第三上游 SLA、免费层统计、MCP OAuth 生命周期迁移分别为 413、414、415；历史同号文件继续以完整文件名标识，保留既有 DDL 执行适配和退役归档。302 首次应用仅增加图片引用字段，已应用时保留原 checksum 及历史表记录；404/405 不破坏普通代理池。没有删除历史批量任务、记录或冻结余额。

累计仍有以下具体边界：摘要密钥迁移 300 不支持旧明文节点混跑；已经执行旧版退役迁移而缺少归档的遥测无法恢复；迁移 353 和旧版 404 的出口/停调状态需要核对归档迁移；丢失 Redis 队列或旧 fork 供应商未终结任务的冻结余额需对账；利润快照失败按可用性优先放行，HTML 生成成功但视觉裁判不可用时可能通过；新区域签名快照与旧严格 reader、共享 Redis 槽位的不同 TTL 均需协调实例版本；EasyPay 非标准回调字段会被拒绝；环境代理端 DNS 的实际目的地址不能由本地图片下载预检约束。新增 Claude 防护对在独立文本块开头刻意展示同形已声明工具示例的回复可能产生误判。以上均为保留功能的具体边界，不代表存在待解决冲突。

本阶段通过冲突专项 117 个顶层用例/610 项测试及子测试、公共协议包 1078 项、前端 2 套件/108 项、前端类型检查和修改文件 ESLint、12 项排除规则回归，以及新增账号用量 integration 测试编译。完整 service/handler 集合在既有监听用例处受沙箱限制中止，未声称全量后端或真实数据库升级通过。工作树与临时索引的冲突标记、累计空白、功能排除检查通过。

本阶段只修改工作树，真实索引、全部三阶段条目和 HEAD/MERGE_HEAD 保持原样。验证证据位于 `/tmp/ranxi-review-1130/`；未 fetch、git add、commit、push、打标签、发布或重启服务。

## 2026-11-27 最终三上游兼容审查

基线为 `origin/main=a830255af`，主上游 `4233cc3d8`、第二上游 `efab61923`、第三上游 `91aa59645` 均已进入候选。累计审查以已发布的 `v2026.10.23`（`23fd58735`）为起点，包含三上游去重后的 4574 个非合并提交以及本项目的未发布变动。

- 主上游的原生生图、编辑、异步单图和批量生图继续保留。`openai_images.go` 保留普通网关准入、账号健康和计费接线，排除 fork 的图片请求专属改写、选路和计费扩展。QQ 和 BPS 图片输入、引用和视觉理解保留。
- 排除两个 fork 的 QQ 生图工具和专属设置、Excel BPS 生图端点、额外生图模型与选路、批量任务自定义资金收据、图片计费扩展及相应测试和文档。共享账号池专属的 `255_retire_shared_account_pool.sql` 和 `retire_shared_account_pool_integration_test.go` 继续排除，普通账号代理池保留。
- 迁移 `302_qq_bot_image_intent.sql` 的原文件与校验和保留。首次应用时仅添加图片引用使用的 `source_job_id`，排除 `image_decision` 和 `qq_bot_pending_image_plans` 的建表改动。已应用的库保留历史列、表和记录。迁移回归分别覆盖首次应用与已有校验和时的跳过行为。
- 第二上游的分组探针、流式渠道监控、智力检测和质量恢复保留，迁移重编号为 406–412。第三上游的 API Key 多分组策略、区域快照、WebSocket 换号约束和 SLA 用量归因保留，SLA 迁移编号为 413。迁移 405 保留普通代理池并恢复可辨识的旧绑定。已发布的 354 份 SQL 和 17 条既有校验和兼容定义保持原样。

## 2026-11-25 第三上游首次合并

- QQ 机器人跳过旧队列中的生图任务及补发，历史结果仍按既有数据保留规则处理。图片输入和引用继续支持。
- 排除第三上游的 `.github/workflows/issue765-image-scheduler.yml`。该工作流验证第三上游专属生图模型授权和调度缓存，基准为第三上游提交 `e295f336`。
- 排除第三上游专属的生图意图预筛选测试 `backend/internal/service/image_intent_prefilter_test.go`，以及第二上游异步生图错误文案改写测试 `backend/internal/service/image_task_error_message_test.go`（第二上游提交 `7825868a24`）。
- 排除第三上游专属的生图选路后内容审核及异步任务行为测试 `backend/internal/handler/moderation_upstream_images_test.go`（第三上游提交 `7968fb36df`）。保留原有生图审核入口和文本请求的账号级审核。
- 排除第三上游自定义编辑表单测试 `openai_images_form_compat_test.go`（`64ec861bcf`）和第二上游生图计费扩展测试 `openai_images_billing_error_test.go`（`3926b962f2`）。原生生图流式限额和未完成事件边界由 `sse_transport_limits_test.go` 覆盖。

## 旧策略下的历史记录

下文记录先前全局排除批量生图时的审查，供核对历史变更。

## 批量生图删除记录

- 前端：`frontend/src/views/user/BatchImageGuideView.vue`、`frontend/src/api/batchImage.ts`、`frontend/src/composables/useBatchImageAccess.ts` 及中英文专属文案已删除。
- 入口：删除 `/batch-image` 和 `/docs/batch-image` 路由、侧栏菜单、菜单设置项、用户及管理员首页快捷入口。
- 分组：删除批量生图开关、折扣和冻结倍率的界面、请求字段、服务逻辑、缓存映射及 ORM 字段。
- 后端：删除 `backend/internal/{handler,service,repository}/batch_image*.go`，移除 `/v1/images/batches` 系列路由、依赖注入和后台任务。
- 配置：删除 `BatchImageConfig`、相关默认值和校验、开发部署中的 `BATCH_IMAGE_*` 环境变量。
- 数据模型：删除 `backend/ent/schema/batch_image_*.go` 并重新生成 ORM；删除 `docs/BATCH_IMAGE_MVP.md`。

历史迁移 159–169、187 和 234 中与批量生图有关的文件保持原样，精确路径列在机器规则的 `preserved_paths` 中；其他已发布迁移（包括 `241_channel_monitor_v2_cache_eligibility.sql`）也必须保留。第二上游新增的共享账号池退役迁移 `255_retire_shared_account_pool.sql` 及其测试不属于已发布兼容记录，继续排除。数据库中的旧表、记录、分组字段和冻结余额不会被删除或修改；这些兼容性记录不代表功能仍可使用。新上游迁移不自动进入保留列表。

若已有部署运行过批量生图，应在升级前用旧版本完成或取消未终结任务并核对冻结余额。删除后的版本不再处理旧队列或结算任务；本次代码修改不连接生产数据库、不自动退款或删除上游资源。

本轮基于 `origin/main`（`3233df636`）、`upstream/main`（`1c0a69c0c`）和 `overdraft/sub2api-custom`（`5e1584ff6`）核对，采用已逐项处理文本与语义冲突的合并树 `c5e76798b`，并补回当前基线的服务版本 `2026.9.22`。第二上游的质量保护、定时测试增强、上游计费限流、Codex 代理选择和账号状态更新均保留；共享账号池与批量生图运行时实现继续排除。源码文件没有待解决的冲突标记。

2026-09-22 后续合并审查：`upstream/main` 仍为 `1c0a69c0c`，第二上游推进到 `c975fc661`。该增量仅包含渠道质量检查、模型身份校验、执行快照及配套迁移，不包含新的共享账号池或批量生图路径，因此本轮 `excluded_shared_account_pool_paths` 和 `excluded_batch_image_paths` 均为空；既有排除路径保持不变。`backend/cmd/server/VERSION`、`backend/internal/service/account_test_service.go` 和 `frontend/src/components/tests/__tests__/AdminTestResultHistory.spec.ts` 的文本冲突已逐项解决，`unresolved_conflicts` 为空。

2026-09-23 主上游合并冲突审查：当前阶段合并 `upstream/main`（`a3eb7ef30`）到本项目基线 `9f5e40e61`。保留 OpenCode Go 用量窗口、Claude Code 版本同步、简易模式密钥额度窗口、月度备份归档、线下提现幂等登记及网关兼容性修复，同时保留已有账号质量保护、Codex 打票与代理池、上游计费限流及网关运行策略。账号更新的行锁查询同时保留用量快照、打票数据和质量调度状态，响应关闭取消与最终账号健康观测同时生效。

本阶段明确排除 `backend/cmd/server/wire_gen.go` 冲突侧重新出现的 `batchImageCleanupService`、`batchImageWorkerRuntime` 清理依赖；没有新增共享账号池专属路径。历史批量生图 SQL 与 `migrations_runner.go` 校验和兼容记录逐字节保持基线内容，普通生图和异步单图任务继续保留。第二上游现有功能不因本次主上游冲突处理而删除；已审阅第二上游 `2519a1f5b` 的增量记录，其后续合并由同步流程的第二上游阶段处理，本记录不替代最终双上游审查。

语义复查同时修复账号编辑弹窗重复导入，以及仅携带 `x-codex-turn-metadata` 时跳过账号身份隔离的问题；保留本项目的身份命名空间、指纹字段删除策略和上游的 ASCII 安全编码。账号全选测试补齐组件卸载和防抖刷新等待，避免定时任务跨用例访问已重置的 mock。相关 103 个服务层测试、36 个仓储测试通过，单元与集成测试包均可编译，前后端构建通过，后端静态检查为零问题。完整后端测试已运行并重跑，涉及本地监听、Docker 和外网的检查受当前沙箱限制，须由外层验证环境完成；这不改变功能排除规则。

前端最终重跑：353 个测试文件、2752 项测试全部通过，进程正常退出；类型检查、lint 和生产构建通过。源码无残留冲突标记，功能排除检查通过。本阶段只修改工作树，Git 索引的冲突标记由外层同步流程统一暂存后清除。


## 2026-09-25 第二上游冲突审查

审查基线为 `origin/main=b7715623e`，主上游为 `upstream/main=a3eb7ef30`，第二上游为 `overdraft/sub2api-custom=3ffa4c943`；发布累计基准为 `v2026.9.24`（`0b8e1a894`）。主上游已完整包含在本项目中。本轮第二上游新增一个合并提交，没有新增非合并提交；不能据此忽略该合并提交携带的手工修复和文档。

累计审查覆盖已合并但未发布的 `f8dd91ed4` 版本同步和 `b7715623e` 自动发布恢复修复，包括等待远程工作流的新运行次数、收集失败日志后集中修复和完整重验、保护已占用标签、恢复未完成的稳定发布、确认正式资产后清除待发布状态。这些变化继续保留；本轮没有执行仓库 fetch、commit、push、打标签、发布或服务重启。

### 文本和语义处理

- 逐段解决 22 个文件、34 个冲突块；设置服务、管理 API、DTO 和前端保留本项目网关运行策略、打票代理脱敏展示、掩码回填及热更新缓存失效，兼容第二上游 Codex 292/332 打票。
- `backend/internal/handler/wire.go` 和 `backend/cmd/server/wire_gen.go` 对齐依赖顺序，保留账号健康管理，OpenCode 用量服务只注入一次；账号 DTO 的用量与门票配置字段各保留一次。
- `backend/internal/repository/account_repo.go` 保留行锁查询中的 OpenCode/Ollama 用量、Codex 门票与质量调度状态；保留本项目保护状态的额外查询及对应 SQL mock。`backend/internal/service/admin_account.go` 在校验前删除受管用量字段，同时保留账号保护、上游计费限流和打票策略校验。
- `backend/internal/service/openai_alpha_search.go` 在出站身份收口前仅执行一次账号身份隔离，避免重复哈希。元数据测试同时覆盖有 Codex UA 与仅有元数据的请求，保留 ASCII 安全编码及指纹删除规则。
- `backend/internal/service/scheduler_snapshot_service.go` 重建历史正分组缓存时按分组读取账号；新的简易模式请求仍通过 `bucketFor` 归一为全局桶。保留第二上游新增的普通/混合调度边界断言和生命周期测试。
- 保留请求日志集成测试的清理、Codex 高用量快照节流测试和 `docs/ANTIGRAVITY_ATTRIBUTION_429.md`。服务版本保持 `2026.9.24`，第二上游标识 `FORK_VERSION` 更新为 `v0.2.8-custom.1`。
- 验证发现 `tools/check_pnpm_audit_exceptions.py` 会把 registry 错误 JSON 当成无漏洞结果；现对网络错误、无效 JSON 和缺失/类型错误的审计结果明确失败，新增 `.github/test_upstream_audit.py` 回归。该修复不会放宽已有漏洞例外规则。

第二上游的组合质量规则、最新结果展示、定时测试与自动重试、缓存质量恢复、Codex 门票及账号身份隔离、普通账号代理池、API key 回退、上游计费限流和请求用量归因均保留。普通生图与异步单图任务继续保留。全部 SQL 迁移相对发布基准没有变化；批量生图保留路径及迁移校验和兼容记录逐字节一致，不操作历史表、记录或冻结余额。

### 本轮明确核对并继续排除的路径

以下专属文件在候选中不存在；混合用途文件仅排除对应批量生图代码，文件内其他功能仍保留。排除检查已通过。

共享账号池：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

批量生图：
- `backend/cmd/server/wire.go`
- `backend/cmd/server/wire_gen.go`
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/client.go`
- `backend/ent/ent.go`
- `backend/ent/group.go`
- `backend/ent/group/group.go`
- `backend/ent/group/where.go`
- `backend/ent/group_create.go`
- `backend/ent/group_update.go`
- `backend/ent/hook/hook.go`
- `backend/ent/intercept/intercept.go`
- `backend/ent/migrate/schema.go`
- `backend/ent/mutation.go`
- `backend/ent/predicate/predicate.go`
- `backend/ent/runtime/runtime.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/ent/schema/group.go`
- `backend/ent/tx.go`
- `backend/internal/config/config.go`
- `backend/internal/handler/admin/group_handler.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/handler/dto/mappers.go`
- `backend/internal/handler/dto/types.go`
- `backend/internal/handler/handler.go`
- `backend/internal/handler/wire.go`
- `backend/internal/repository/api_key_repo.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/repository/group_repo.go`
- `backend/internal/repository/usage_billing_repo.go`
- `backend/internal/repository/wire.go`
- `backend/internal/server/routes/gateway.go`
- `backend/internal/service/admin_group.go`
- `backend/internal/service/admin_group_duplicate.go`
- `backend/internal/service/admin_service.go`
- `backend/internal/service/api_key_auth_cache.go`
- `backend/internal/service/api_key_auth_cache_impl.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `backend/internal/service/group.go`
- `backend/internal/service/usage_billing.go`
- `backend/internal/service/wire.go`
- `deploy/EDGE_SECURITY.md`
- `deploy/docker-compose.dev.yml`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/batchImage.ts`
- `frontend/src/api/index.ts`
- `frontend/src/components/layout/AppSidebar.vue`
- `frontend/src/components/user/dashboard/UserDashboardQuickActions.vue`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/admin/overview.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/en/common.ts`
- `frontend/src/i18n/locales/en/dashboard.ts`
- `frontend/src/i18n/locales/en/index.ts`
- `frontend/src/i18n/locales/en/landing.ts`
- `frontend/src/i18n/locales/zh/admin/overview.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/i18n/locales/zh/common.ts`
- `frontend/src/i18n/locales/zh/dashboard.ts`
- `frontend/src/i18n/locales/zh/index.ts`
- `frontend/src/i18n/locales/zh/landing.ts`
- `frontend/src/router/index.ts`
- `frontend/src/types/index.ts`
- `frontend/src/views/admin/DashboardView.vue`
- `frontend/src/views/admin/GroupsView.vue`
- `frontend/src/views/user/BatchImageGuideView.vue`

源码冲突标记已清除；本阶段仅修改工作树，Git 索引的未合并状态由外层同步流程统一暂存清除。

验证结果：前端 354 个文件、2806 项测试全部通过，类型检查、ESLint、i18n 与生产构建通过；合并服务回归 215 项、仓储/DTO/退役路由回归 76 项通过；同步、发布恢复与审计回归 40 项通过；部署脚本检查、`go vet ./...`、golangci-lint（0 issues）和后端生产构建通过。完整后端普通、unit、integration 测试均已执行并重跑，分别有 2885、4037、2648 项通过，失败包均涉及当前沙箱的网络/监听权限，仓储 Docker 测试按既有 harness 跳过。在线 Go/前端漏洞数据库查询受网络限制，未将错误响应视为通过；外层仍须执行完整安全门禁。本轮未发现未消除的产品、权限、计费或数据库风险。


## 2026-09-25 最终双上游兼容复核

在候选 `1be8e72ec` 上继续复核上一阶段结果，`origin/main=b7715623e`、`upstream/main=a3eb7ef30`、`overdraft/sub2api-custom=3ffa4c943` 均未移动。两上游都已成为候选祖先，Git 索引无未解决条目，源码无冲突标记。复核覆盖 `v2026.9.24`（`0b8e1a894`）至候选的全部累计 23 个文件，不仅是本轮合并：包括 `f8dd91ed4` 版本同步、`b7715623e` 发布恢复，以及第二上游合并提交自身的修复和文档。该窗口内两上游去重后的新增非合并提交数仍为 0。

逐项核对第二上游合并提交的手工新增内容，保留 OpenCode Go 用量与 Codex 门票 DTO/依赖注入、账号行锁状态、受管字段校验顺序、Alpha Search 单次身份隔离、调度历史分组边界、快照节流、请求日志夹具清理及 Antigravity 429 文档。服务版本使用本项目 `2026.9.24`，第二上游版本信息通过 `FORK_VERSION=v0.2.8-custom.1` 保留；账号健康管理、网关运行策略、打票代理脱敏和热更新继续与第二上游功能共同生效。

最终复核发现并修复 `tools/check_pnpm_audit_exceptions.py` 的条目级漏检：`critical` 结果的 `via` 为空、缺失严重级别或缺失包名原先可能静默通过。现明确拒绝不完整条目，支持数字公告编号而不抛出类型异常，并保留间接依赖及原有漏洞例外匹配规则。`.github/test_upstream_audit.py` 新增相应回归。该修复未修改依赖版本或放宽漏洞例外。

已从两个上游的实际树重新核对上述 119 个批量生图排除路径，其中 64 个专属文件缺席，55 个混合用途文件仅移除专属实现。共享账号池的两条迁移/测试路径继续缺席；另明确核对并继续排除以下混合用途文件中的共享账号池专属延迟传递代码：

- `backend/internal/service/usage_billing.go`：不恢复 `UsageBillingCommand.DurationMS`。
- `backend/internal/service/gateway_usage_billing.go`：不恢复 `buildUsageBillingCommand` 中向上述字段赋值的代码。

这两处源自第二上游 `448b458ac`（共享请求延迟持久化），其唯一消费者为已退役的 `settleSharedAccountUsage`。普通请求的 `UsageLog.DurationMs`、日志持久化与 DTO 映射不受影响，普通账号池、账号代理池、普通生图和异步单图任务继续保留。全部 SQL 迁移和批量生图历史校验和兼容记录与发布基准逐字节一致；未触及历史表、记录或冻结余额。

本阶段仅修改临时工作树；未对目标仓库执行 fetch、commit、push、标签操作、发布或服务重启。

最终复跑结果：前端锁定依赖离线安装、ESLint、类型检查、354 个文件的 2806 项测试、3 项 i18n 检查及生产构建全部通过；服务合并专项 215 项、仓储/DTO/退役路由专项 76 项、同步/发布恢复/审计 44 项、发布辅助 10 项通过。部署脚本及语法检查、`go vet ./...`、golangci-lint（0 issues）和后端生产构建通过。后端完整普通/unit/integration 检查分别有 2885/4040/2643 项通过，失败均可归因于本地监听、Docker 或外网访问限制；在线 Go 漏洞扫描及 pnpm 审计因网络权限/DNS 未完成，错误响应被检查器明确拒绝，未将其记为安全通过。外层流程仍需完成这些环境相关验证；这些限制不构成产品合并风险。最终 decision 已通过目标仓库 schema 的全部字段与类型校验，未发现剩余产品、代码、安全、权限、计费或数据库风险。

## 2026-10-07 最终双上游兼容复核

审查候选为 `4b6a61c45`，本项目基线为 `origin/main=be74b223b`，主上游为 `upstream/main=3f1a2ea0a`，第二上游为 `overdraft/sub2api-custom=ebe7dd8d9`。两上游均为候选祖先，索引无未解决条目，源码无冲突标记。本轮仅修改工作树，不执行 fetch、提交、推送、标签操作、发布或服务重启。

累计窗口从指定的已发布提交 `4b76ca9d07647443c85f3db27b593144261c78ce` 开始，候选净变化为 28 个文件、1073 行新增、168 行删除；两上游去重后新增 5 个非合并提交。审查也覆盖此前已合并但尚未发布的 `be74b223b`：审计例外、前端历史审计记录及 `FORK_VERSION` 的变化，以及 `6c8875099` 的项目版本同步。

保留远程 Codex 模型目录的 API key 发现配置、EasyPay 订单签名重放防护、随机管理员登录邮箱、登录接口一致的邮箱校验、bcrypt 的 72 字节口令上限、Vue 3.5.43 与 source-map-js 1.2.2 的锁定依赖更新及部署文档。第二上游合并提交自身新增的三处 `UseKeyModal.spec.ts` 断言修正逐项核对并保留，`FORK_VERSION` 为 `v0.2.14-custom.1`。项目 `backend/cmd/server/VERSION` 保持 `2026.10.3`，分别保留本项目和第二上游版本身份。

本轮从第二上游实际树明确复核并继续排除前述批量生图专属文件，以及混合用途文件中的路由、依赖注入、分组权限、计费、配置、ORM、菜单和文案；其中 `deploy/docker-compose.dev.yml` 合入管理员邮箱更新后仍无 `BATCH_IMAGE_*` 配置。共享账号池的 `255_retire_shared_account_pool.sql`、`retire_shared_account_pool_integration_test.go` 继续缺席；`usage_billing.go` 的 `UsageBillingCommand.DurationMS` 和 `gateway_usage_billing.go` 对该字段的赋值继续排除。普通日志的 `UsageLog.DurationMs` 不受影响。

全部 SQL 迁移及 `backend/internal/repository/migrations_runner.go` 与指定发布提交逐字节一致，包含批量生图历史迁移 159–169、187、234 及校验和兼容记录。未修改历史表、记录或冻结余额。普通账号池、账号代理池、普通生图、异步单图、组合质量规则、定时测试与自动重试、Codex 门票和身份隔离、API key 回退、上游计费限流及本项目网关策略继续保留。

支付兼容性仍有一个明确限制：EasyPay 回调新增标准字段白名单，带有额外字段的兼容供应商回调会被拒绝；既有主动订单查询与对账恢复路径保留。该限制来自主上游的防伪策略，不能通过放宽回调验证消除，否则会重新开放签名重放攻击。

本轮验证：功能排除检查、47 项同步与审计回归、10 项发布辅助回归、管理员初始化包测试、EasyPay 防伪回调专项、支付返回地址和恢复令牌专项、普通生图/异步单图/退役批量生图路由专项通过。后端生产构建、`go vet ./...`、全部 unit/integration 测试包编译、部署 Shell 语法检查、四项 Compose/资源检查和安装令牌检查通过。前端锁定离线安装因缺少 Vue 3.5.43 缓存未完成，未宣称前端测试或构建通过；完整支付供应商测试被沙箱监听权限阻断，Apple 容器测试缺少 `plutil`，这些属于验证环境限制。最终 JSON 已通过目标仓库决策 schema 校验。

全仓库 golangci-lint 长时间未返回结果，已停止该检查，未宣称其通过；完整前后端和在线安全门禁仍由外层验证流程执行。

## 2026-10-08 冲突修复复核

本轮审查发布基准 `v2026.10.3`（`4b76ca9d07647443c85f3db27b593144261c78ce`）至候选工作树的累计差异，主上游为 `upstream/main=5fc0e486c`，第二上游为 `overdraft/sub2api-custom=ebe7dd8d9`。主上游和第二上游的账号、网关、协议兼容、运维、支付、前端竞态修复及测试增强继续保留。

逐项解决 `account_test_service.go`、`openai_gateway_forward.go`、`PricingEntryCard.vue` 的文本与语义冲突：账号测试同时保留日志归因、后台测试标记、保护统计排除和指纹租约释放；OpenAI 加密内容重试同时保留 429 重试标记并兼容特定 `thinking_signature_invalid` 响应；价格默认值仅对空白条目首次加入单个模型时填充。批量生图访问 composable 及其专属重试测试被删除：

- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`

本轮没有共享账号池专属路径新增或恢复；`255_retire_shared_account_pool.sql` 及其测试继续缺席。批量生图历史迁移 159–169、187、234 和 `migrations_runner.go` 校验兼容记录保持原样，普通生图、异步单图任务、普通账号池和账号代理池继续保留。排除检查 `python3 .github/check-upstream-exclusions.py .` 通过；本阶段未执行 fetch、提交、推送、标签、发布或服务重启。

## 2026-10-08 最终兼容修复

复核主上游合并后的模型目录语义冲突时，发现通用 `ConfiguredTestModelIDs` 快捷路径会把未配置映射的 Antigravity 账号误转成无显示元数据的默认映射列表。已在 `backend/internal/handler/admin/account_handler.go` 将 Antigravity 专用目录处理提前，仅读取显式保存的映射；无映射账号继续返回带显示名称和创建时间的 `antigravity.DefaultModels()`，显式映射仍保留自定义模型。相关管理处理器测试通过，源码无未解决冲突标记，功能排除检查继续通过。

## 2026-10-12 主上游冲突与累计兼容复核

本轮只修改临时工作树。基线为 `origin/main=819a47789`，主上游为 `upstream/main=ab80abc6d`，第二上游为 `overdraft/sub2api-custom=0976d0215`。审查覆盖 `v2026.10.3`（`4b76ca9d07647443c85f3db27b593144261c78ce`）到候选工作树的全部累计差异，两个上游去重后共 109 个非合并提交；也逐项复核第二上游最新合并提交自身的修复。未执行 fetch、提交、推送、标签、发布或服务重启。索引由外层流程统一暂存，本阶段只清除工作文件的冲突。

### 保留的上游变化

- 平台清单与 provider profile、多协议端点和模型目录路由、Cline 与 Command Code 接入及钱包/用量/冷却、OpenCode Zen 路由和不支持模型限制。应用层平台校验覆盖管理 API、服务、仓储和 Ent。
- 分组名称与描述多语言、语言代码大小写归一、保留 Origin 的 Vary 响应头、用户显示本地化与管理员原始编辑数据分离。
- GPT-6.1 Sol 默认上下文 500k、订阅凭据豁免模型长上下文附加费（保留 API Key 价卡、自定义区间价格）、OAuth 搜索历史工具声明和 Responses Lite additional_tools 支持。
- 累计窗口内的 EasyPay 签名重放防护、安全管理员初始化、口令长度限制、远程 Codex 目录与账号映射、协议转换和流式心跳、逐轮 WS 计费与图片输入用量、渠道健康样本要求、TPS 及账号名称展示、支付倒计时和各类前端过期请求保护。
- Go 1.27.2、x/net 等安全依赖、Vue/source-map-js 锁定依赖与 CI 配套升级；本项目同步邮件的阶段状态、失败归因与文本/HTML 报告改进。

### 冲突与语义修复

- 解决 10 个文件的文本冲突。服务 VERSION 保留 `2026.10.3`，第二上游版本身份更新到 `FORK_VERSION=v0.2.15-custom.1`。
- Ent 分组增加 i18n 后重新计算 runtime 描述符、mutation 容量和迁移索引；批量生图字段继续缺席。重新生成全部 Ent 与手工修复结果一致。
- 模型路由测试采用新的通用函数名称，Responses 和 adaptive Anthropic 路径继续传递自定义 prompt；未登记的协议端点跳过。补强测试验证提示词确实发送到三种协议端点。
- 渠道模型同步同时保留平台能力判断、去重、默认价格、DeepSeek 独立价格拆分、并发请求及用户修改保护。配置配额测试覆盖完整平台清单；Codex 配置测试保留 API key 模型发现和 WebSocket/goals 断言。
- 合入第二上游最新合并的 Antigravity 通配符过滤、账号质量暂停筛选回归、updater Go 版本和相关测试适配。普通账号池、账号代理池、组合质量规则、定时测试/自动重试、Codex 门票与身份隔离、API key 分组回退、网关运行策略、429 重试与计费不变量保持。
- 修复自动合并未提示的 Cline/Command Code 钱包错误分支顺序：恢复可充值钱包冷却优先于通用永久停用；Cline 冷却持久化失败也不误置永久错误，普通账号账单错误仍停用。保留第二上游对应回归。
- 累计复核与全量测试发现上次合并仍允许替换已有模型时填充默认价格；现遵循两上游规则，仅空条目首次增加单个模型时填充，保留本项目倍率字段与手动编辑/过期响应保护。

### 本轮明确排除的位置

下列共享账号池迁移/测试继续不存在；两个混合用途计费文件仅排除共享池专属 DurationMS 传递，普通 UsageLog.DurationMs 保留：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`
- `backend/internal/service/usage_billing.go`
- `backend/internal/service/gateway_usage_billing.go`

以下批量生图位置逐项核对，混合用途文件仅排除批量生图字段、权限、计费、路由或文案，其他实现保留；两个访问 composable/重试测试路径继续不存在：
- `backend/ent/group.go`
- `backend/ent/group/group.go`
- `backend/ent/group_create.go`
- `backend/ent/group_update.go`
- `backend/ent/migrate/schema.go`
- `backend/ent/mutation.go`
- `backend/ent/runtime/runtime.go`
- `backend/ent/schema/group.go`
- `backend/internal/handler/admin/group_handler.go`
- `backend/internal/handler/dto/mappers.go`
- `backend/internal/handler/dto/types.go`
- `backend/internal/repository/api_key_repo.go`
- `backend/internal/repository/group_repo.go`
- `backend/internal/server/api_contract_test.go`
- `backend/internal/server/routes/gateway.go`
- `backend/internal/service/admin_group.go`
- `backend/internal/service/admin_group_duplicate.go`
- `backend/internal/service/admin_service.go`
- `backend/internal/service/group.go`
- `frontend/src/i18n/locales/en/admin/overview.ts`
- `frontend/src/i18n/locales/zh/admin/overview.ts`
- `frontend/src/types/index.ts`
- `frontend/src/views/admin/GroupsView.vue`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`

全部已发布 SQL 迁移与发布基准逐字节一致，包含规则指定的 14 个历史迁移/校验兼容文件。本轮新增 `242_drop_platform_check_constraints.sql` 和 `242_group_i18n.sql`；迁移器以完整文件名为主键，两个 242 文件均可登记并执行。未操作历史表、记录、冻结余额或生产数据库。普通生图、异步单图任务及其权限和计费继续保留。

### 剩余兼容限制

累计窗口中 EasyPay 回调使用标准字段白名单，发送额外自定义字段的兼容支付商回调会被拒绝；既有主动查询与对账恢复仍保留。保留此防伪边界，不能以兼容为由重新开放签名重放。

验证：功能排除检查、历史 SQL/校验兼容文件比对、Ent 重新生成一致性通过；后端专项 1070 项（包含子测试）通过，涵盖提示词透传、统一协议分流、钱包冷却、平台权限、长上下文计费、普通/异步单图及退役路由。后端构建和 `go vet ./...` 通过。后端使用 `/tmp` 隔离 modfile 和已缓存 Go 1.27.1/依赖作兼容验证，未更改仓库的 Go 1.27.2 或安全依赖版本，不将其等同于完整版本门禁。Docker 仓储集成由既有 harness 跳过，在线审计超时产生的空报告被明确拒绝；完整 Go 1.27.2、Docker 集成及在线安全扫描仍由外层流程执行。同步/审计 47 项、发布辅助 10 项、部署配置和脚本检查通过。

前端最终验证：392 个测试文件、3169 项测试全部通过；最终类型检查、ESLint、i18n 及生产构建通过。一次并行全量复跑曾发生 worker RPC/用例超时，降低到两个 worker 后完整重跑通过，未放宽测试超时或修改产品代码绕过失败。源码无冲突标记，`git diff --check` 通过；最终决策按目标仓库 schema 校验通过。


## 2026-10-12 第二上游冲突与累计复核

本阶段在主上游合并候选 `78030d735` 上处理第二上游 `0976d0215`，本项目基线为 `origin/main=819a47789`，主上游为 `ab80abc6d`。继续审查 `v2026.10.3`（`4b76ca9d07647443c85f3db27b593144261c78ce`）以来全部累计变化，包括两个上游去重后的 109 个非合并提交、第二上游合并提交自身的手工修复，以及之前尚未发布的同步邮件、支付安全、管理员初始化、依赖升级等变化。仅修改临时工作树；不执行仓库 fetch、commit、push、打标签、发布或服务重启，Git 索引由外层同步流程统一暂存。

逐段解决 5 个文件的 7 处文本冲突：VERSION 保持本项目 `2026.10.3`，第二上游版本身份由 `FORK_VERSION=v0.2.15-custom.1` 保留；Antigravity 显式映射在通用配置模型之前处理，过滤通配符并保留默认模型元数据；后台测试同时保留 reasoning effort、自定义提示词、日志归因、指纹租约释放及账号健康统计隔离；价格默认值仅在空条目首次加入单个模型时填充；Codex 配置测试同时断言 API key 模型发现、goals 与对应 WebSocket 配置，移除重复断言。

语义复核另发现并修复价格默认值的过期响应：父页面在查询期间重置空条目时，旧响应原先会恢复已清空的模型和价格。`PricingEntryCard.vue` 现仅对原始条目允许等待父组件接收更新的兼容处理，父组件替换后的空条目不再被回填。新增回归先复现失败，再验证修复；后台模型身份测试补充实际出站请求的健康统计排除断言。

第二上游的组合质量规则、定时测试与自动重试、模型身份校验、Codex 门票与账号身份隔离、普通账号代理池、API key 分组回退、上游计费限流，以及模型同步中的 DeepSeek 独立价格和并发修改保护继续保留。Cline/Command Code 可充值钱包冷却优先于永久账单错误，冷却持久化失败不误停用账号。主上游的平台清单及多协议路由、分组多语言、GPT-6.1 Sol 上下文与订阅计费、搜索历史和 Lite 工具、逐轮 WS 计费、图片用量、协议转换与界面竞态修复均保留。

全部 321 个历史 SQL／迁移兼容文件与发布基准逐字节一致；新增的两个 242 迁移以完整文件名分别登记。未修改历史表、记录或冻结余额。普通账号池、普通生图和异步单图继续保留。

累计窗口仍有一项支付兼容限制：EasyPay 回调白名单拒绝额外自定义字段；主动查询与对账恢复仍保留，不能通过放宽校验重新引入签名重放。

以下为本阶段从两个上游实际树逐项明确排除的位置。共享池两个计费文件仅排除专属 `DurationMS` 传递，普通 `UsageLog.DurationMs` 保留；批量生图 65 个专属文件继续缺席，70 个混合用途文件只排除专属字段、调用、测试、文案和配置，不删除其余实现。历史 SQL 及校验和兼容记录不列入排除。

共享账号池：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`
- `backend/internal/service/usage_billing.go`
- `backend/internal/service/gateway_usage_billing.go`

批量生图：
- `backend/cmd/server/wire.go`
- `backend/cmd/server/wire_gen.go`
- `backend/cmd/server/wire_gen_test.go`
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/client.go`
- `backend/ent/ent.go`
- `backend/ent/group.go`
- `backend/ent/group/group.go`
- `backend/ent/group/where.go`
- `backend/ent/group_create.go`
- `backend/ent/group_update.go`
- `backend/ent/hook/hook.go`
- `backend/ent/intercept/intercept.go`
- `backend/ent/migrate/schema.go`
- `backend/ent/mutation.go`
- `backend/ent/predicate/predicate.go`
- `backend/ent/runtime/runtime.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/ent/schema/group.go`
- `backend/ent/tx.go`
- `backend/internal/config/config.go`
- `backend/internal/config/config_test.go`
- `backend/internal/handler/admin/group_handler.go`
- `backend/internal/handler/admin/group_handler_simple_mode_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/handler/dto/mappers.go`
- `backend/internal/handler/dto/types.go`
- `backend/internal/handler/gateway_model_allowlist_listing_test.go`
- `backend/internal/handler/handler.go`
- `backend/internal/handler/security_audit_media_submit_test.go`
- `backend/internal/handler/security_audit_order_test.go`
- `backend/internal/handler/wire.go`
- `backend/internal/repository/api_key_repo.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/repository/group_repo.go`
- `backend/internal/repository/usage_billing_repo.go`
- `backend/internal/repository/usage_billing_repo_unit_test.go`
- `backend/internal/repository/wire.go`
- `backend/internal/server/api_contract_test.go`
- `backend/internal/server/middleware/group_model_allowlist_test.go`
- `backend/internal/server/routes/gateway.go`
- `backend/internal/server/routes/prompt_audit_route_coverage_test.go`
- `backend/internal/service/admin_group.go`
- `backend/internal/service/admin_group_duplicate.go`
- `backend/internal/service/admin_group_duplicate_test.go`
- `backend/internal/service/admin_service.go`
- `backend/internal/service/admin_service_group_test.go`
- `backend/internal/service/api_key_auth_cache.go`
- `backend/internal/service/api_key_auth_cache_impl.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `backend/internal/service/group.go`
- `backend/internal/service/usage_billing.go`
- `backend/internal/service/wire.go`
- `deploy/EDGE_SECURITY.md`
- `deploy/docker-compose.dev.yml`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/batchImage.ts`
- `frontend/src/api/index.ts`
- `frontend/src/components/layout/AppSidebar.vue`
- `frontend/src/components/user/dashboard/UserDashboardQuickActions.vue`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/admin/overview.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/en/common.ts`
- `frontend/src/i18n/locales/en/dashboard.ts`
- `frontend/src/i18n/locales/en/index.ts`
- `frontend/src/i18n/locales/en/landing.ts`
- `frontend/src/i18n/locales/zh/admin/overview.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/i18n/locales/zh/common.ts`
- `frontend/src/i18n/locales/zh/dashboard.ts`
- `frontend/src/i18n/locales/zh/index.ts`
- `frontend/src/i18n/locales/zh/landing.ts`
- `frontend/src/router/index.ts`
- `frontend/src/types/index.ts`
- `frontend/src/views/admin/DashboardView.vue`
- `frontend/src/views/admin/GroupsView.vue`
- `frontend/src/views/admin/__tests__/ChannelsView.pricingSync.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.codexManifest.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.duplicate.spec.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

本阶段最终验证：前端 392 个文件、3170 项测试全部通过，类型检查、ESLint、i18n 和生产构建通过；后端服务／图片路由专项 103 项（含子测试）通过，管理模型目录和 EasyPay 防伪专项通过；后端构建、相关服务／管理处理器 `go vet` 通过；同步／审计回归 47 项通过。后端使用缓存 Go 1.27.1 和 `/tmp` 隔离 modfile 作兼容验证，未变更仓库 Go 1.27.2 或安全依赖版本。较宽的账号测试选择因一项 httptest 本地监听受限而中断，随后明确选取无需监听的协议、提示词、日志、健康隔离和钱包回归验证通过；不将兼容验证等同于完整工具链、Docker 集成或在线安全门禁。历史 SQL／兼容记录、功能排除、源码冲突标记和 `git diff --check` 最终检查通过，决策 JSON 按目标仓库 schema 验证通过。

## 2026-10-12 最终双上游兼容审查

候选为 `2691bcb334`，两个上游及本项目基线与上一节相同。重新阅读两路提交历史、双方差异、两次合并的冲突解决差异，以及 `v2026.10.3` 到候选的累计 389 个文件变化。累计包含 109 个去重后的上游非合并提交，也覆盖此前已合并未发布的支付安全、初始化安全、WS 计费、前端竞态、安全依赖和同步邮件改进。没有执行仓库 fetch、提交、推送、标签、发布或服务重启。

最终复核修复两处遗漏：

- 主上游分组多语言与第二上游 API Key 回退分组融合不完整：`backend/internal/handler/dto/group_localize.go` 现在同时本地化主分组和回退分组，用户 API Key 及嵌套用量记录不再携带回退分组完整译文表。回归先复现错误，再检查本地化结果、分组 ID、管理员原始数据及其他语言响应；不修改回退调度、权限或计费。
- 共享账号池排除规则此前不能识别第二上游残留 DTO 名称 `SharedTotalCallCount`、`SharedListingStatus`。候选原本已删除这两个字段；现补强 `.github/upstream-exclusions.json`，并用 Go 字段名与前端 snake_case 字段名四种用例验证。普通账号池、账号代理池、Gemini 共享配额和 WS 连接池仍允许。

本轮逐项确认上一节列出的 135 个批量生图路径继续排除：65 个专属文件不存在，70 个混合用途文件仅排除专属代码。共享账号池除上一节四处外，补充明确排除 `backend/internal/handler/dto/types.go` 的上述两个专属字段；普通账号 DTO 字段及 `UsageLog.DurationMs` 保留。没有新增数据清理迁移；321 个历史 SQL／校验兼容文件（包含机器规则指定的 14 个路径）与发布基准逐字节一致，两个新增 242 迁移仍按完整文件名登记。

此前已解决的版本身份、Ent 字段索引、Antigravity 模型目录、提示词透传、账号健康隔离、钱包冷却、渠道价格同步与过期响应保护均复核保留。第二上游的组合质量规则、定时测试和自动重试、模型身份校验、Codex 门票与身份隔离、普通账号代理池、API key 分组回退和上游计费限流继续保留；普通生图和异步单图继续可用。累计窗口剩余的具体兼容限制仍为 EasyPay 拒绝附加自定义回调字段；保留主动查询／对账恢复与防伪校验。

本轮验证：前端 392 个测试文件、3170 项测试全部通过，类型检查、ESLint、i18n 和生产构建通过。后端专项 278 项（含子测试）、DTO 全包、DTO `go vet`、服务构建及仓储／迁移集成测试编译检查通过；同步／审计 47 项通过。后端沿用 `/tmp` 隔离 modfile 和缓存 Go 1.27.1 做兼容验证，没有更改仓库 Go 1.27.2 或安全依赖。需要本地监听的 WS 图片用量测试受沙箱限制；无监听的图片用量归集、普通／异步单图和退役路由测试通过。不把编译检查等同于数据库集成或完整安全门禁。功能排除、历史文件比对、冲突标记、`git diff --check` 和目标仓库完整决策 schema 校验通过。

## 2026-10-12 全量验证集中修复（第 1/3 轮）

已逐一读取失败清单中的七份独立日志。后端普通测试、单元测试、集成测试、静态检查、golangci-lint、漏洞检查和生产构建都在包加载前失败，共同错误为 `go.mod requires go >= 1.27.2 (running go 1.27.0; GOTOOLCHAIN=local)`，日志没有报告具体业务测试断言失败。

同步脚本改为按候选 `backend/go.mod` 为每个后端检查选择镜像，保留显式自定义镜像配置；样例配置不再固定旧版本。检查工具缓存按 Go 版本及平台隔离，golangci-lint 与 CI 同步到 v2.14.0。CI、安全扫描及 Release 的构建和发布节点按选定源码精确验证 Go 版本，避免固定版本断言误匹配或阻止旧标签构建。三个 Docker 构建入口已使用 1.27.2，无需修改；发布归档、校验和、源码提交绑定和镜像标签回归通过。

本次仅修改自动化、工作流、相应测试和文档；未修改 Go 安全版本、依赖、业务代码、历史 SQL 或迁移校验和兼容记录，也没有新增排除路径或未解决冲突。共享账号池与批量生图继续排除，普通生图与异步单图任务保持。同步回归 52 项、发布辅助回归 11 项、功能排除检查和脚本语法检查通过。

执行限制：当前修复沙箱连接 Docker socket 返回 `permission denied`，因此未实际重跑上述七项容器检查。正在运行的外层旧脚本已加载 `GO_IMAGE=golang:1.27.0`；只修改候选工作树不能更新其内存函数、外部脚本或配置。本次没有访问外部配置或密钥，没有对候选或远程仓库执行 fetch、commit、push、打标签、发布或重启服务。必须由使用新版脚本和满足 Go 1.27.2 要求镜像的外层环境重新完成全量验证；不能将上述辅助回归视为七项后端检查已通过。

## 2026-10-12 全量验证集中复核（第 2/3 轮）

再次逐一读取失败清单中的七份独立日志，全部仍在包加载前报错：`go.mod requires go >= 1.27.2 (running go 1.27.0; GOTOOLCHAIN=local)`。受阻检查为后端普通测试（`go test ./...`）、单元测试（`go test -tags=unit ./...`）、集成测试（`go test -tags=integration ./...`）、静态检查（`go vet ./...`）、golangci-lint、govulncheck 和后端生产构建。golangci-lint 退出码为 3，其余为 1；没有执行到具体业务测试断言，不能据此认定业务测试通过或失败。

完整日志显示第 2 轮全量验证在 `18:37:15Z` 开始，七项后端检查在 `18:37:38Z` 至 `18:37:41Z` 重复工具链错误。候选已包含上一轮的动态镜像选择、工具缓存隔离和 CI／Release 工具链校验，修改候选脚本不会替换外层父进程已加载的函数及配置。显式 `SUB2API_GO_IMAGE` 仍按设计优先于默认值；即使采用新版脚本，保留旧镜像覆盖值也会继续失败。

本轮核对 CI、安全扫描、Release 构建／发布节点、完整及简化 GoReleaser 配置、归档校验和、源码提交绑定及镜像元数据，未发现这七项日志之外的新发布错误。工具链回归 5 项、发布辅助回归 11 项均通过，功能排除、脚本语法及差异空白检查通过。仅补充配置样例中的生效边界说明及本记录；不修改业务实现、Go 1.27.2 安全要求、依赖、历史 SQL 或迁移校验和兼容记录，没有新增排除路径或未解决冲突。

七项后端检查仍未解除阻塞，不能标记本次集中修复成功。恢复条件是外层执行环境采用修复后的同步脚本，并清除旧 `SUB2API_GO_IMAGE` 覆盖值以按候选选择 `golang:1.27.2`，或提供满足候选最低版本的自定义镜像，再对保留候选执行完整验证。此条件涉及本轮禁止修改的外部运行状态，不能通过工作树内降级安全版本、绕过检查、修改父进程或隐式重启来解决。本轮未读取外部配置或密钥，未执行 fetch、commit、push、标签、发布、服务重启或通知；没有推送候选。

## 2026-10-12 全量验证集中复核（第 3/3 轮）

逐一读取本轮失败清单的全部七份独立日志，结果如下。日志位于 `state/20261012T173001Z-1529495-check-*`，下表列出唯一后缀，便于定位；七项均因 `go.mod requires go >= 1.27.2 (running go 1.27.0; GOTOOLCHAIN=local)` 在模块加载阶段失败，未执行到业务测试断言。

| 检查 | 独立日志后缀 | 退出码 |
| --- | --- | --- |
| 后端普通测试 `go test ./...` | `_.log.02up8J` | 1 |
| 后端单元测试 `go test -tags=unit ./...` | `_.log.Bol49X` | 1 |
| 后端集成测试 `go test -tags=integration ./...` | `_.log.DVD9GZ` | 1 |
| 后端静态检查 `go vet ./...` | `_.log.TDENCZ` | 1 |
| `golangci-lint` | `golangci-lint.log.oNDcNI` | 3 |
| 后端漏洞检查 `govulncheck ./...` | `_.log.1RV0p5` | 1 |
| 后端生产构建 | `_.log.39UVU2` | 1 |

完整日志记录这七项检查在 `18:48:53Z` 至 `18:48:57Z` 再次失败。候选的动态 Go 镜像选择、按工具链隔离 lint／漏洞工具缓存、CI 与 Release 的精确版本校验均已存在；本轮工具链回归 5 项及 Release／归档／校验和／源码绑定／镜像元数据回归 11 项全部通过。这些使用替身的辅助回归不代表实际后端测试、漏洞扫描或发布构建通过。

本轮仅补充审查记录。剩余七项共同依赖外层运行环境更新已加载的旧脚本和 Go 镜像配置，无法仅在本轮允许修改的候选工作树内安全解除；继续修改候选脚本也不会更新父进程。恢复条件沿用上一节，不降低 Go 1.27.2 安全要求，不访问外部配置或密钥，不执行提交、推送、发布或重启。没有新增排除路径或未解决冲突；业务实现、历史 SQL、迁移校验和兼容记录保持原样。本轮不能报告集中修复成功，候选尚未推送。

## 2026-10-13 定时同步恢复

复用 2026-10-12 已审查候选及两路上游，不重新引入任何已排除功能。修复实际调度环境固定 Go 1.27.0、修复后仍复用父进程旧验证函数、失败阶段误报，以及修复提交检查失败后提前退出的问题。后端镜像按候选 go.mod 选择，验证函数每轮重新加载，工具缓存按 Go 版本隔离。CI／Release 同样从选定源码读取工具链要求。

集成测试改为提供 Docker 访问和临时 PostgreSQL，避免无 Docker 或无 MIGRATION_TEST_DATABASE_URL 时悄悄跳过。真实执行发现账号并发状态测试的临时表缺少已有迁移 233 中的 rate_limit_429_retry_count，补齐测试夹具；生产模型和历史 SQL 不变。CI 同步提供临时 PostgreSQL。

EasyPay 实现与主上游完全一致；按既定用户决策将上游 d1aac6b98 的附加回调字段白名单兼容限制记录为已接受发布风险，保留签名、防伪、防重放及对账恢复，不接受新增签名绕过。共享账号池与批量生图排除范围不变，无新增排除路径。

## 2026-10-13 远程检查集中修复（第 1/3 轮）

本轮逐一读取失败清单的两份独立日志：`20261013T173001Z-3247539-remote.log.4OOoDh`（CI）和 `20261013T173001Z-3247539-remote.log.LDsHHx`（Security Scan）。两者仅记录提交 `95c94f86fc9a34d96dd0332360ba030ae9dd2443` 的工作流“未确认结束或等待超时”；完整日志显示分别等待约 90 分钟，没有作业 ID、具体失败测试或 API 错误。因此不能将这两项认定为业务测试失败，也不能报告远程验证通过。

修复了可从源码确认的共同问题：工作流列表查询不再丢弃错误或将无效 JSON 当成空列表，连续三次查询错误后保留诊断并停止；重跑查询同样保留错误并限制连续失败次数。等待超时记录已观察到的作业 ID 和状态，CI、安全扫描及 Release 的独立失败日志包含查询诊断。尚未确认结束或作业日志采集不完整时保留候选，不进入猜测性的代码修复和推送。失败日志下载会尝试所有失败作业，任一下载失败都返回失败；已有成功/失败判断、重跑次数、提交匹配和发布门禁仍然有效。

验证：同步及安全辅助回归 85 项通过（含新增远程查询与日志回归 9 项），Release 工具链、打包矩阵、归档校验和、源码绑定及镜像元数据回归 11 项通过；同步/验证/镜像脚本语法检查、功能排除检查和 diff 空白检查通过。没有证据表明本轮 Release 工作流或发布产物存在独立故障，未凭超时日志修改打包或发布版本。

两项真实远程检查仍未确认完成：旧逻辑已经丢弃查询错误，现有日志无法恢复直接原因；本轮未访问凭据或远程 API，不能确定是查询失败、缺失运行记录还是远程排队/执行。工作树修复不会替换外层进程已经加载的旧等待函数，须由外层后续加载修复后的脚本再确认远程结果。本轮只修改工作树及本地测试临时目录，未对目标仓库执行 fetch、commit、push、标签、发布或重启操作。无新增排除路径和未解决冲突，业务代码、历史迁移及校验和兼容记录均保持原样。

## 2026-10-16 主上游冲突修复

本阶段审查 `origin/main` / HEAD `70f1aea3f` 与 `upstream/main` `b0a02a330` 的在途合并，读取第二上游 `419b579ab` 的提交和差异。累计发布基准为 `v2026.10.13`（`13e903e42`）；基准到合并前 HEAD 只有版本号同步，主上游新增 63 个非合并提交。本阶段不替代外层后续第二上游合并及最终双上游审查；第二上游新到达的 QQ 群助手、活动、转账确认、质量统计恢复及顺序渠道检查等更新仍应由该阶段完整合并。

23 个冲突路径逐项融合：保留本项目日期版本、Codex 门票时序归一化和调度凭据 `chatgpt_plan_type`，加入最小输出 token 配置、显式缓存候选凭据和 Gemini 缓存服务生命周期；重试耗尽同时保留模型级隔离、钱包错误换号和脱敏。Responses HTTP / WS 采用统一时间戳，同时保留错误事件身份、序列和计费信息脱敏。账号筛选采用主上游恢复的内联布局，并保留第二上游质量暂停筛选和对应行为测试。

语义补充：Gemini 模型列表功能迁移到新文件后继续使用本项目账号 429 重试策略；绑定上游网关缓存的请求则绕过该透明重试，维持主上游“不重试、不惩罚整个网关账号”的约束。响应体重建保留重试标记和 Request。显式缓存纯存储费不套用按次账号统计价，普通请求仍按实际回退分组和渠道计费。DeepSeek Pro 已有价格规则不回退为过时的 Pro→Flash 切换；新增缓存存储价格完整保留。Antigravity 普通图片测试、映射后模型协议判断、自定义提示词及图片输出，与现有截断/未完成响应拒绝校验共同生效。旧计费与流式响应测试同步新函数签名，并修复新增 Vertex 缓存错误用例引用不存在夹具的问题。

本轮明确排除的批量生图位置：

- `backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go`：不恢复批量清理器、worker 参数或停止钩子，仅加入 Gemini 显式缓存服务；现有账号健康服务保留。
- `backend/cmd/server/wire_gen_test.go`：不恢复批量清理器和 worker 测试参数。
- `backend/internal/repository/wire.go`：不恢复 `NewBatchImageRepository`。
- `frontend/src/i18n/locales/en/batchImage.ts`、`frontend/src/i18n/locales/zh/batchImage.ts`：删除合并产生的专属文案文件。
- `frontend/src/i18n/locales/en/admin/accounts.ts`、`frontend/src/i18n/locales/zh/admin/accounts.ts`：Vertex API Key 提示中只删除批量生图说明，保留显式/隐式缓存和认证限制。

本轮无新增共享账号池专属路径；机器排除规则继续通过。普通账号代理池、API Key 分组回退、质量保护、定时测试、模型身份校验、Codex 门票与身份隔离、上游计费限流以及普通/异步单图保持。发布基准中的 349 个历史 SQL / 校验和兼容文件逐字节不变，仅新增主上游 243–245 三个 Gemini 缓存迁移；不删除历史表、记录或冻结余额。EasyPay 仍拒绝非标准附加回调字段，沿用此前已接受的兼容限制；本轮同时保留主上游主动查询确认、商户绑定、退款待定扣款和对账恢复。

没有执行 fetch、git add、commit、push、标签、发布或服务重启；真实索引的冲突 stage 记录供外层继续核对。

支付安全复核先用回归复现 EasyPay 查询金额为字符串 `NaN` 时误通过金额确认的问题，再同时校验查询金额与回调金额必须为有限正数；保留正常金额容差、签名和商户校验。新增回归使用内存 HTTP transport，不依赖网络监听。

本阶段验证：前端 393 个测试文件、3197 项测试全通过，类型检查、ESLint、i18n 完整性和生产构建通过；后端配置、协议转换、Antigravity 基础包，以及服务/处理器/管理接口/仓储/依赖注入专项通过，支付防伪、金额有限性、退款待定扣款、回退路由专项通过；后端构建、相关包 go vet、Responses 时间戳专项和仓储/迁移 integration 标签编译通过。后端兼容验证使用缓存 Go 1.27.1 及 `/tmp` 隔离 modfile，并将本机缺失的五项 golang.org/x 模块仅在该临时文件映射到缓存版本，未改动仓库 Go 1.27.2 或依赖要求。这不等同于正式工具链全量验证、数据库集成执行或漏洞扫描；需要本地监听的支付测试受环境限制未完成。外层仍应对候选执行完整正式验证。功能排除、真实源码冲突标记和 `git diff --check HEAD` 通过，66 条真实冲突索引 stage 记录未改动。

## 2026-10-16 第二上游集中冲突修复（第 1/3 轮）

审查发布基准 `v2026.10.13`（`13e903e4210bc9254a1cf6ba1d1f8d73d1e3a166`）到当前候选的整个累计窗口：主上游 `b0a02a330` 有 63 个非合并提交，第二上游 `419b579ab` 有 103 个；两路去重为 104 个，其中第二上游独有 41 个。`origin/main` 到当前 HEAD `61cd26286` 已包含本轮主上游合并；此前未发布的 Gemini 显式缓存、Vertex 认证/模型目录、Argon/Haiku、思考兼容、Responses 时间戳、Web Search、工作区隔离、支付查询确认和退款待定扣款均纳入本次复核。发布基准到同步前项目基线仅有日期版本同步。

56 个冲突路径逐项核对，保留本项目日期版本与第二上游 `FORK_VERSION`。依赖注入同时包含 QQ 服务、Gemini 缓存和账号健康生命周期；Ent 继续采用移除批量字段后的索引。设置 API、DTO、前端、持久化及缓存保留本项目网关运行策略、账号身份/TLS 保护、自适应并发、代理池、429 重试和计费不变量。定时测试的恢复状态扫描与新日程列同时合入，账号测试用量观测覆盖插件/TLS 路径；计划任务自行管理重试预算，避免透明 429 重试形成额外付费探测。

第二上游主动采票退役与本项目已有采票功能发生语义冲突。本次按“保留本项目已有功能”的要求保留 Codex 292/332 采票、240 秒上限、专用代理、账号开关、脱敏诊断、HTTP/WS 注入及连接复用时的新鲜度检查。新迁移 `269_retire_codex_ticket_harvesting.sql` 适配为只清理已经不用的账号私有采票代理字段与旧代理 ID 设置；保留正在使用的总开关、全局代理、票据及 Cookie。导入、创建、更新和仓储写入同样只清理这些废弃字段。对应单元与迁移回归验证保留有效配置、非对象 extra、幂等性与原业务字段。没有改写已发布 SQL。

DeepSeek Pro 保持已确认的独立价卡，不重新采用已撤销的 Pro→Flash 定时降价；已公开的 Flash 别名继续保留。渠道模型同步保留每模型默认价、手工价格与过期响应保护，新增账号模型目录替换和批量同步完整合入。前端继续使用第二上游新增的真实消息编译，测试改为断言实际翻译和新的统计恢复探测语义。

第二上游其余功能均保留：QQ 群助手的签名回调、绑定、邮箱确认、群发现、提及、引用、聊天与普通单图、活动/签到/邀请/抽奖、充值资格、保底与自定义命令、记录/绑定管理、余额转账和手续费确认；账号平台计数与标签页、模型映射替换、质量暂停详情、每日时段与时区、组合规则、顺序检查、统计恢复探测、失败退避和用量归集、样本不足展示、调用错误页、冷却默认值与图片依赖安全升级。QQ 使用单条消息任务，未引入批量生图功能。

QQ 转账安全复核补充了具体修复：锁定绑定及双方账号，核对确认时的邮箱身份和余额；稳定的账号锁顺序防止反向转账锁序冲突；令牌在等待锁后再次检查到期，入账失败或令牌过期会回滚扣款。金额文本在 decimal 缩放之前限制长度、精度和普通十进制格式，避免极端科学计数指数造成无界分配。确认令牌请求体不写审计日志。新增事务回归覆盖解绑、邮箱变化、收款账号缺失、余额不足、到期及入账失败。CI 和外层完整验证脚本补传 `QQBOT_TEST_DSN`，使新增数据库测试不会因缺少该变量而静默跳过。

本阶段明确排除批量生图的冲突位置：

- `backend/cmd/server/wire_gen.go`：合入 QQ 处理器和清理钩子，排除 `batchImageHandler`、清理器和 worker。
- `backend/ent/mutation.go`、`backend/ent/runtime/runtime.go`：维持删除批量分组字段后的容量和字段索引。

累计窗口同时复核主上游阶段的排除：`backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen_test.go`、`backend/internal/repository/wire.go` 的批量依赖；`frontend/src/i18n/locales/en/batchImage.ts`、`frontend/src/i18n/locales/zh/batchImage.ts` 专属文件仍不存在；`frontend/src/i18n/locales/en/admin/accounts.ts`、`frontend/src/i18n/locales/zh/admin/accounts.ts` 不含批量生图说明，其 Vertex 认证和缓存说明保留。

共享账号池明确排除 `backend/internal/handler/dto/types.go` 冲突侧的 `SharedTotalCallCount`、`SharedListingStatus`，保留普通账号、代理池及 429 重试字段。`backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go` 继续不引入，不清理历史共享账号数据。普通生图与异步单图任务继续支持。发布基准的 323 个历史 SQL/迁移校验和兼容源码文件逐字节未变，历史批量表、记录与冻结余额不做处理。

剩余具体兼容限制沿用此前已接受的 EasyPay 非标准附加回调字段拒绝策略；保留主动查询/对账、商户绑定、防伪与有限正金额校验。该限制不是新发现的采票、QQ 或数据库风险。

只修改本临时工作树，未对目标仓库执行 fetch、git add、commit、push、标签、发布或服务重启；155 条真实冲突索引记录仍保留供外层临时索引核验。

本阶段验证：前端 407 个文件、3302 项测试全通过，类型检查、ESLint 与生产构建通过；同步自动化回归共 100 项，98 项通过、2 项按条件跳过。后端专项测试及子用例 2349 项通过，覆盖采票与 compact 出站门控、定时测试、计费、账号设置、QQ 转账等；需要监听端口的用例仅在临时运行脚本中排除，仓库测试未禁用。后端生产构建、相关包 go vet、QQ/仓储/迁移 integration 标签编译通过。后端验证沿用 `/tmp` 隔离 modfile 和缓存 Go 1.27.1，仅在临时文件映射本机缺失的依赖，仓库 Go 1.27.2 和依赖要求未降级；这些兼容验证不代表正式全量 CI、实际数据库集成执行或漏洞扫描通过。功能排除、真实源码冲突标记、历史迁移及校验兼容源码、差异空白和原始冲突索引不变检查均通过，外层可继续使用临时索引核验并执行完整正式验证。

## 2026-10-16 最终双上游兼容审查

最终候选为 `972c6a86a`，已包含主上游 `b0a02a330` 和第二上游 `419b579ab`。本阶段开始时外层已经完成两次合并，工作树干净，真实索引没有未合并条目；上一阶段的 155 条冲突索引记录描述的是当时状态，不代表本阶段仍有冲突。本阶段没有执行 fetch、暂存、提交、推送、标签、发布或服务重启，只补充本审查记录。

累计窗口仍从已发布的 `v2026.10.13`（`13e903e42`）计算，而非从第二次合并前的 HEAD 计算：两上游去重后 104 个非合并提交，主上游 63 个，第二上游独有 41 个；候选相对发布树涉及 499 个文件。发布基准至 `origin/main=70f1aea3f` 仅有服务版本同步。通过临时对象目录重建两次合并的冲突差异，复核手工融合，并对照两个上游的提交、文件增删与当前实现，未发现需要再次改写业务代码的遗漏或冲突。

- 主上游的 Gemini 显式缓存及存储计费、Vertex API Key／服务账号模型目录、Argon／Haiku、思考摘要、Responses 时间戳、Web Search、工作区隔离、模型级错误策略、支付主动查询和退款待定扣款均保留。缓存绑定错误仍遵守不透明重试、不惩罚整个网关账号的边界；纯存储费不进入按次账号统计价。
- 第二上游的 QQ 群助手、签名回调、邮箱绑定、提及和引用、普通单图、活动／签到／邀请／抽奖、资格窗口、保底、自定义命令、记录管理、转账预览及手续费确认完整保留；账号平台统计、模型目录替换及批量同步、质量暂停详情、每日时段／时区、顺序检查、统计恢复探测、失败退避、测试用量归集、样本不足展示、调用错误页和图片依赖安全升级均保留。
- 复核已有功能与新实现的交叉边界：采票设置及 HTTP／WS 注入保留，迁移 269 只清理废弃私有代理字段；账号身份、TLS、普通代理池、自适应并发和 429 策略继续生效。定时测试自行控制重试预算。DeepSeek Pro 独立价卡、Flash 别名、手工价格及过期查询响应保护继续保留。
- QQ 转账仍在确认事务内核对绑定、双方邮箱、有效账号和余额，按稳定顺序锁定账号，在等待后再次校验令牌有效期，失败回滚；提交后使双方余额及认证缓存失效。公开确认入口保留限流、二次点击确认和令牌请求体脱敏。EasyPay 查询金额和回调金额均拒绝非有限值与非正数。

本轮明确复核并排除以下位置，混合用途文件的其他实现保持：

- 共享账号池：`backend/internal/handler/dto/types.go` 的 `SharedTotalCallCount`／`SharedListingStatus`；继续排除 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go`。
- 批量生图：`backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go`、`backend/cmd/server/wire_gen_test.go`、`backend/internal/repository/wire.go` 的批量依赖；`backend/ent/mutation.go`、`backend/ent/runtime/runtime.go` 的批量字段容量及索引；`frontend/src/i18n/locales/en/batchImage.ts`、`frontend/src/i18n/locales/zh/batchImage.ts` 专属文件；`frontend/src/i18n/locales/en/admin/accounts.ts`、`frontend/src/i18n/locales/zh/admin/accounts.ts` 中批量生图说明。

重新逐字节比对发布树中的 322 份历史 SQL 与 `backend/internal/repository/migrations_runner.go`，共 323 个文件，均未改变；迁移 108 的兼容加宽、243–245 的缓存表及 269–277 的采票兼容／定时测试／QQ 迁移作为新增文件保留。不删除历史表、记录或冻结余额；普通生图和异步单图的路由、处理器及服务继续存在。

本阶段补充验证：前端 25 个文件、167 项相关回归及类型检查通过；同步自动化回归 98 项通过、2 项按条件跳过；QQ 转账授权／回滚／金额解析和 EasyPay 有限正金额专项通过。服务层 333 个测试函数连同子用例共 1037 项通过，覆盖采票、定时测试、缓存存储及账号统计计费；仓储、管理员处理器和普通处理器的相关专项通过。一次扩大范围的服务层检查因采票代理测试需要本地监听而中断，随后在临时运行命令中选择无需监听的专项，仓库测试未禁用。后端仍使用 `/tmp` 隔离 modfile 与缓存工具链进行兼容验证，未修改仓库工具链或依赖要求，外层应继续执行正式完整验证。完整验证与构建结果以上一阶段记录为准，本段不将专项检查表述为全量通过。功能排除检查、实际源码冲突标记检查和差异空白检查均通过。

剩余具体兼容限制仍为此前已接受的 EasyPay 非标准附加回调字段拒绝策略，需要标准回调或主动查询／对账恢复；没有新增产品、权限、计费或数据库风险。最终未解决冲突为空。

## 2026-10-16 全量验证集中修复（第 1/3 轮）

逐项读取七项失败检查的独立日志后，集中处理以下共同原因：

- 模型同步事务测试的 SQL mock 补入现有账号保护字段保留表达式，继续验证模型映射与元数据原子保存，以及 outbox 失败回滚；未放宽生产写入保护。
- 重试耗尽的计费失败分支删除提前设置的响应提交标记，使账号切换仍可继续；非计费错误写出前的提交标记保留。
- 结构化输入协议回退测试显式设置账号 429 重试预算为零，独立验证协议回退次数；生产默认预算与共享重试预算实现保持，既有 429 专项继续验证。
- QQ 全群命令集成测试跟随第二上游明确的 `/我的额度` → `/我的余额` 改名，补充未入队时的具体命令诊断。权限、绑定确认、转账事务和日志隐私逻辑未变。
- 修复事务回滚与类型断言的 errcheck、Antigravity 错误文本及两个无调用包装函数的 lint 问题，保留完整响应校验和普通单图解析。
- Vitest 设置最小 worker 数，兼容外层 `--maxWorkers=2`。验证安装步骤拒绝复用指向其他工作树的依赖链接，并清理 Vue 全局类型与 TypeScript 增量缓存，避免新旧 Vue 类型及运行时混用。Release 工作流、归档及发布元数据回归纳入每轮完整验证。
- 前端完整重跑额外发现余额通知的三条计时器断言把 Vitest 自身的 10ms 任务上报 timeout 计入组件泄漏。改为直接断言验证码倒计时的 `setInterval` 未启动，继续保护删除邮箱或卸载后的异步响应不创建计时器，不修改组件生命周期逻辑。

本轮没有新增共享账号池或批量生图排除路径，既有排除列表继续生效；没有未解决的合并冲突。所有 SQL 迁移及 `migrations_runner.go` 保持本轮修复前内容，不处理历史表、记录或冻结余额。仅修改候选工作树，未 fetch、暂存、提交、推送、打标签、发布或重启服务。

验证记录：后端普通专项及 unit 标签的 112 个测试／子用例通过，本地 golangci-lint 零问题；使用缓存 Go 1.27.1、golangci-lint 2.13 和 `/tmp` 隔离 modfile 依赖映射，未改动仓库 Go 1.27.2 或依赖要求，不替代外层正式工具链验证。QQ 命令配置专项通过；`TestQQBotFullGroupCommandsAndMentionedChat` 的 integration 标签编译通过，但因本地缺少 `QQBOT_TEST_DSN` 跳过执行，沙箱也无法连接 Docker，须由外层数据库环境复验。前端完整执行 407 个文件、3302 项测试，3299 项通过，额外发现的三条余额通知断言修复后该文件 5 项全部通过；类型检查、生产构建、i18n 与 ESLint 通过。验证脚本回归 12 项、Release 工作流／打包元数据回归 11 项及 Release actionlint 通过。功能排除、真实冲突标记与差异空白检查通过，外层仍须在本轮修复结束后执行完整验证。

## 2026-10-17 第二上游集中冲突修复（第 1/3 轮）

本轮项目基线为 `origin/main=HEAD=c29dab54f`，主上游 `upstream/main=b0a02a330` 已包含在基线中；第二上游推进到 `807fb4b89`，新增 `33fb94be9` 的 QQ 群共享上下文和 `807fb4b89` 的 GPT 直充。累计审查仍以已发布的 `v2026.10.13`（`13e903e4210bc9254a1cf6ba1d1f8d73d1e3a166`）为起点：主上游 63 个、第二上游 105 个非合并提交，两路去重 106 个，第二上游独有 43 个。此前已合并但未发布的更新继续纳入审查，不能只按本轮两个提交描述发布内容。

### 文本与语义融合

- `backend/cmd/server/VERSION` 保留本项目日期版本 `2026.10.13`；`FORK_VERSION` 保留第二上游 `v0.2.17-custom.11`。
- `backend/cmd/server/wire_gen.go` 提前构造唯一的设置服务供 GPT 直充与 QQ 共同使用，补回本项目 `NewProxyRepository` 的配置参数；合入 `gptDirectHandler`，排除冲突侧 `batchImageHandler`，保留普通/异步单图、Gemini 缓存和账号健康生命周期。
- `backend/internal/server/middleware/audit_log.go` 同时保留 QQ 转账预览/确认与五个 GPT 直充接口的整段凭证请求体排除规则；审计回归同时覆盖这七个入口，防止解决一侧冲突时泄露另一侧的令牌。
- 逐文件重建本轮 58 个上游路径的三方合并：54 个与无冲突合并结果一致，3 个文本冲突按上述语义融合，另 1 个为补强的审计回归；没有选择性遗漏第二上游的其他增量。

### 保留行为与累计复核

QQ 群上下文按应用/群隔离、同群任务串行，兼容旧 `history_turns` 配置，保留显式零禁用、消息条数和 token 上限、空闲过期、重投去重及明确引用。旧个人会话不迁入共享历史，绑定/转账等命令及其引用结果不写入共享上下文；普通单图继续支持。这里的“共享上下文”不是被排除的共享账号池。

GPT 直充保留管理员配置、默认关闭的菜单开关、购买、验码、订阅查询、确认兑换、任务查询和浏览器恢复；用户接口保留认证与面板限流，服务器固定产品/渠道，写请求不自动重试、不跟随重定向，任务凭据不进入浏览器 URL，公开配置与上游返回按白名单投影。直充 CDK 独立于本站余额兑换码，不改写本站账户余额或原有计费。

累计窗口保留 Gemini 显式缓存/存储计费、Vertex API Key 与服务账号模型目录、Argon/Haiku、思考兼容、Responses 时间戳、Web Search、工作区隔离、模型级错误处理、支付查询确认与退款待定扣款；同时保留第二上游账号平台统计、模型目录替换/同步、质量保护与恢复探测、每日时段/时区、顺序检查、失败退避、测试用量归集、QQ 活动/邀请/抽奖/转账、调用错误页和安全依赖更新。复核本项目 Codex 采票/身份保护、普通代理池、429 重试、DeepSeek Pro 独立价卡、纯缓存存储不按次计价、QQ 转账身份行锁/到期复核/失败回滚及 EasyPay 有限正金额校验均仍存在。迁移 269 继续只清理废弃私有采票代理字段，不移除有效采票设置。

### 本轮明确排除位置

- 批量生图：`backend/cmd/server/wire_gen.go` 冲突侧的 `batchImageHandler` 及批量依赖；累计复核 `backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen_test.go`、`backend/internal/repository/wire.go` 的批量依赖仍被排除，`backend/ent/mutation.go`、`backend/ent/runtime/runtime.go` 不恢复批量分组字段。`frontend/src/i18n/locales/en/batchImage.ts`、`frontend/src/i18n/locales/zh/batchImage.ts` 仍不存在；`frontend/src/i18n/locales/en/admin/accounts.ts`、`frontend/src/i18n/locales/zh/admin/accounts.ts` 保留 Vertex 认证/缓存说明但不恢复批量生图说明。
- 共享账号池：`backend/internal/handler/dto/types.go` 不恢复 `SharedTotalCallCount` / `SharedListingStatus`；`backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go` 继续排除。普通账号池及代理池保持。

发布基准的 322 份历史 SQL 与 `backend/internal/repository/migrations_runner.go`（共 323 个文件）逐字节未变；本轮新增迁移 278 仅创建群历史表与引用可共享标志，不搬运旧个人会话。不删除批量生图历史表、记录或冻结余额。

剩余已知兼容限制仍是 EasyPay 拒绝非标准附加回调字段，此类支付需使用标准回调或由主动查询/对账恢复；未发现新增的产品、权限、计费或数据库风险。本阶段仅修改临时工作树，没有 fetch、git add、commit、push、标签、发布或服务重启，真实索引的 9 条冲突 stage 记录保持原样供外层核验。

本阶段验证：前端 7 个相关测试文件、63 项测试全部通过，类型检查、ESLint、i18n 检查及生产构建通过。后端 QQ 群历史、直充设置/鉴权、七个敏感接口审计及服务清理专项通过；直充请求隔离/幂等/禁止重定向与重试、QQ 转账授权/回滚/金额边界、缓存及账号统计计费、EasyPay 有限金额专项通过；后端生产构建与 QQ/迁移 integration 标签编译通过。后端采用缓存 Go 1.27.1 和 `/tmp` 隔离 modfile 映射本机缺失依赖，仓库 Go 1.27.2 与依赖声明未改动；直充 HTTP 用例通过临时 Go overlay 使用内存 transport，保留原断言且未修改仓库用例。一次扩大审计匹配范围的检查命中了需要本地监听的既有内容审核测试，随后改为精确匹配本次相关用例；未禁用仓库测试。以上是兼容专项验证，不代表正式工具链全量测试、真实数据库集成或漏洞扫描通过，外层仍需完整验证。

最终功能排除、真实源码冲突标记、差异空白及原始冲突索引不变检查通过；源码未解决冲突为空。

## 2026-10-17 最终双上游兼容审查

本阶段起始候选为 `25930a081`，项目基线为 `origin/main=c29dab54f`，已包含主上游 `b0a02a330` 和第二上游 `807fb4b89`。外层已完成合并，进入本阶段时工作树干净、索引没有未合并条目；上节的 9 条冲突 stage 记录属于前一阶段。本阶段不 fetch、不暂存、不提交、不推送、不打标签、不发布、不重启服务。

累计审查从已发布的 `v2026.10.13`（`13e903e4210bc9254a1cf6ba1d1f8d73d1e3a166`）计算，覆盖两上游去重后的 106 个非合并提交（主上游 63 个、第二上游独有 43 个）。核对累计提交记录、双方文件差异、前次融合差异和当前实现；重新逐文件复算本轮第二上游的 58 个路径，54 个与自动三方合并一致，版本、依赖注入和审计脱敏三个冲突文件已语义融合，另一个差异为敏感接口联合审计回归。

最终复核发现并修复 GPT 直充传输层自动重放：`bytes.Reader` 使 `http.NewRequestWithContext` 自动设置 `GetBody`，兑换请求又携带 `Idempotency-Key`，因此 Go 默认传输层会在复用连接丢失响应时自动重放兑换 POST。新增 `backend/internal/service/gpt_direct_transport_test.go`，以真实 `http.Transport` 和内存连接模拟上游接收兑换后断开响应；修复前一次调用产生两次兑换请求，回归失败。`backend/internal/service/gpt_direct_service.go` 现对 POST 清空 `GetBody`，关闭请求体重放；修复后回归通过，同时验证用户主动重试仍可沿用原幂等键取得回执。未修改直充的购买、验码、订阅查询、任务查询、鉴权、渠道隔离、审计脱敏或本站余额计费。

此前未发布的更新继续保留：Gemini 显式缓存与存储计费、Vertex 认证及模型目录、Argon/Haiku、思考兼容、Responses 时间戳、Web Search、工作区隔离、模型级错误策略、支付主动查询和退款待定扣款；第二上游的账号平台统计、模型同步、质量保护、每日时段/时区、顺序检查、统计恢复探测、失败退避、测试用量归集、QQ 活动/绑定/邀请/抽奖/转账、调用错误页和安全依赖更新。QQ 群共享上下文及 GPT 直充完整保留；群上下文不是共享账号池，仍按应用/群隔离并排除账号命令及私密引用。已有 Codex 采票、身份保护、普通代理池、429 策略、DeepSeek Pro 独立价卡、QQ 转账事务保护和纯缓存存储不按次计费均保留。

本阶段明确复核并继续排除以下位置，混合用途文件中的其他功能保留：

- 共享账号池：`backend/internal/handler/dto/types.go` 中的 `SharedTotalCallCount` / `SharedListingStatus`，以及专属的 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go`。
- 批量生图：`backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go`、`backend/cmd/server/wire_gen_test.go`、`backend/internal/repository/wire.go` 中的批量依赖；`backend/ent/mutation.go`、`backend/ent/runtime/runtime.go` 中的批量分组字段；`frontend/src/i18n/locales/en/batchImage.ts`、`frontend/src/i18n/locales/zh/batchImage.ts` 专属文案；`frontend/src/i18n/locales/en/admin/accounts.ts`、`frontend/src/i18n/locales/zh/admin/accounts.ts` 中的批量说明。
- 累计双方文件差异中再次确认不引入的批量专属路径：`backend/ent/batchimagejob.go`、`backend/ent/batchimagejob/batchimagejob.go`、`backend/ent/batchimagejob/where.go`、`backend/ent/batchimagejob_create.go`、`backend/ent/batchimagejob_update.go`、`backend/ent/schema/batch_image_job.go`、`backend/internal/handler/batch_image_handler.go`、`backend/internal/repository/batch_image_repo.go`、`backend/internal/service/batch_image.go`、`backend/internal/service/batch_image_processor_test.go`、`backend/internal/service/batch_image_public.go`、`backend/internal/service/batch_image_public_test.go`、`backend/internal/service/batch_image_settlement.go`。

发布树中的 322 份历史 SQL 与 `backend/internal/repository/migrations_runner.go`，共 323 个文件，重新逐字节比对一致。本阶段不改写迁移，不删除历史表、记录或冻结余额。累计新增迁移继续保留，迁移 269 只清理废弃的私有采票代理字段，迁移 278 不搬运旧个人会话。普通生图、编辑及异步单图提交/查询路由继续存在。

剩余具体兼容限制仍为 EasyPay 拒绝非标准附加回调字段，此类订单需要标准回调或主动查询/对账恢复；本次发现的直充自动重放问题已修复，不再列作剩余风险。最终没有未解决的文本或语义冲突。

本阶段验证：前端 8 个相关文件、66 项测试及类型检查通过；同步自动化回归 101 项，99 项通过、2 项按条件跳过。后端普通专项 37 项、unit 标签专项 547 项测试及子用例通过，覆盖直充、QQ 群历史/转账、敏感接口审计、EasyPay 金额、服务清理、缓存存储/账号统计计费和定时测试；后端生产构建通过。新增连接中断回归使用真实 `http.Transport`，已确认修复前失败、修复后通过。后端沿用缓存 Go 1.27.1 和 `/tmp` 隔离 modfile，既有直充 HTTP 用例通过临时内存 transport overlay 执行原断言；仓库 Go 1.27.2、依赖要求和既有测试未改写。本阶段为兼容专项复验，不将其表述为正式全量测试、实际数据库集成或漏洞扫描通过。功能排除、真实源码冲突标记和差异空白检查通过，真实索引保持未暂存状态，外层继续完整验证。


## 2026-10-19 主上游集中冲突修复（第 1/3 轮）

本轮项目基线为 `origin/main=HEAD=5226b8e08`，合并主上游 `upstream/main=8f2cbb53d`；第二上游 `overdraft/sub2api-custom=807fb4b89` 已完整进入基线。使用外层已获取的引用，不 fetch、不暂存、不提交、不推送、不打标签、不发布、不重启服务；两个冲突文件的 6 条真实索引 stage 记录保持原样，供外层继续核对 `:2` / `:3`。

累计审查从已发布的 `v2026.10.13`（`13e903e4210bc9254a1cf6ba1d1f8d73d1e3a166`）起算，覆盖两上游去重后 109 个非合并提交：主上游 66 个、第二上游独有 43 个（第二上游累计 105 个，包含共同祖先）。本次主上游新增 3 个非合并提交，涉及 11 个路径；审查同时覆盖此前已合并但未发布的更新，没有将累计窗口缩减到本次增量。

### 冲突及语义处理

- `backend/internal/service/gemini_chat_completions_compat_service.go`：延迟发送 `message_start`，先识别余额错误以允许首帧前换号；同时保留主上游的断连计费结果。所有退出路径统一返回已收集用量、断连标志和完成标志，在首次客户端写入前记录上游完成状态及首帧时间，避免首帧写失败丢失状态或误用图片兜底计费。
- `backend/internal/service/gemini_messages_compat_service.go`：同时保留原生 SSE 前缀缓冲与 `clientDisconnect` / `finished` 状态；保留余额错误脱敏、已输出后禁止重放、模型观测和账号错误策略。Messages、Chat Completions、原生 Gemini 三个入口继续按已收集用量处理客户端取消；完成前图片按实际支持的输出计数，完成后的模型计价规则保留。
- Chat Completions 同步原生及 Messages 的残行语义：取消或读错误携带的未终止 SSE 行不进入计费，正常 EOF 的最后一行仍处理。新增首帧写失败（未完成、已完成、空流）、取消与 EOF 尾帧、原生缓冲前缀后断连共 8 个回归子场景。已有上游断连与余额故障转移回归全部保留。
- 主上游 `9c41b3269` 的输入 token 下限修复完整保留，避免只报缓存命中时出现负输入用量；`ab71e12ec` 的异步单图下载策略完整保留，包括私网/元数据地址拒绝、直连 socket IP 校验、逐跳重定向校验、代理分支解析检查、连接池复用和图片类型校验。
- 逐文件复算本次三方合并：除上述两个冲突文件及追加回归的测试文件，其余 8 个路径与自动三方合并结果完全一致；没有省略主上游其他更新。

### 累计保留行为

主上游的 Gemini 显式缓存、存储计费及预留、Vertex API Key/服务账号模型目录、Argon/Haiku、思考摘要、Responses 时间戳、Web Search、工作区隔离、模型级错误处理、支付通知主动确认、Stripe 本地订单快照与退款待定扣款均保留。

第二上游的账号平台统计、模型目录替换/同步、质量暂停与恢复探测、每日时段/时区、顺序检查、失败退避、测试用量归集、调用错误页及安全依赖升级继续保留。QQ 群助手、绑定、签到/邀请/抽奖/转账及群共享上下文完整保留；群上下文按应用/群隔离，不把命令或私密引用加入群历史，它不是共享账号池。GPT 直充保持默认关闭、认证、配置/渠道隔离、凭证审计脱敏、响应白名单和显式重试；此前修复的兑换 POST 禁止传输层自动重放仍在。

本项目的 Codex 采票/身份保护、普通账号代理池、429 重试、DeepSeek Pro 独立价卡、纯缓存存储不按次计价、QQ 转账绑定/双方邮箱行锁/到期复核/失败回滚、EasyPay 有限正金额校验继续保留。迁移 269 仅清理废弃私有采票代理字段，不删除有效采票配置。

### 本轮明确复核并继续排除的路径

共享账号池专属迁移及测试继续不引入：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

混合 DTO `backend/internal/handler/dto/types.go` 不恢复 `SharedTotalCallCount` / `SharedListingStatus`；普通账号、调度、代理池及 QQ 群上下文保持。

累计上游窗口涉及的批量生图专属路径均不存在：
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_settlement.go`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`

混合用途文件继续排除批量依赖、分组字段及专属说明，其他实现保留：
- `backend/cmd/server/wire.go`
- `backend/cmd/server/wire_gen.go`
- `backend/cmd/server/wire_gen_test.go`
- `backend/internal/repository/wire.go`
- `backend/ent/mutation.go`
- `backend/ent/runtime/runtime.go`
- `frontend/src/i18n/locales/en/admin/accounts.ts`
- `frontend/src/i18n/locales/zh/admin/accounts.ts`

重新逐字节比较发布基准的 322 份历史 SQL 与 `backend/internal/repository/migrations_runner.go`，共 323 个文件，全部未变。批量生图历史迁移 159–169、187、234 及校验和兼容记录保留，不操作旧表、记录或冻结余额；新增的 Gemini 缓存、QQ 和定时测试迁移保持。普通生图/编辑和异步单图提交/查询路由仍存在。

剩余具体兼容限制沿用累计窗口已记录的 EasyPay 非标准附加回调字段拒绝策略：此类订单需要标准回调或主动查询/对账恢复。保留商户绑定、签名防伪及有限正金额校验，不为兼容未知字段放宽安全边界。

另保留主上游图片下载实现明确注明的代理信任边界：`backend/internal/service/image_storage.go:72` 的代理 Transport 不校验最终目标 socket，`:129` 的路由分支只检查本地 DNS 解析，然后将原域名交给环境代理。若代理侧解析结果不同或发生 DNS 重绑定，且代理自身不限制私网目的地，仍可能访问代理可达的私网资源；直连分支的实际 socket IP 校验不受此限制。环境代理需要执行目的地址限制；本轮保留代理下载能力，没有把本地预检描述成代理目标 IP 的强保证。该项属于代码的剩余安全边界，不是验证环境或工具限制。

没有未解决的文本或语义冲突。

### 本阶段验证

- 前端完整测试：409 个文件、3315 项测试全部通过；类型检查、ESLint、i18n 检查与生产构建通过。
- 后端 Gemini、图片转存、显式缓存、定时测试及 GPT 直充传输回归：413 个测试函数及子用例共 1405 项通过，新增 8 个断连子场景全部通过。Antigravity、协议转换和配置包测试通过；QQ 转账授权/回滚、群上下文及 EasyPay 金额边界专项通过。
- 后端生产构建、相关包 unit 标签 go vet 和 golangci-lint 2.14.0 通过，静态扫描为零问题。仓储、QQ 与迁移 integration 标签编译通过；这不表示已执行真实数据库集成测试。
- 同步自动化回归 101 项，99 项通过、2 项按条件跳过；Release 工作流/打包元数据回归 11 项通过。
- 后端使用缓存 Go 1.27.1 和 `/tmp` 隔离 modfile，将缺失的五项 golang.org/x 模块仅映射到本机缓存版本。仓库 Go 1.27.2 与依赖声明未改动。静态扫描的临时 go 包装器只在 go/packages 的非模块标准库探测中移除 modfile 参数，业务模块加载仍使用隔离 modfile。
- 较宽的初次专项命中 Vertex 令牌和图片转存测试的本地监听限制，随后仅在临时测试选择中排除需要监听的用例并完成上述专项复跑；仓库测试未禁用或改写以绕过失败。本阶段不冒充正式工具链全量测试、实际数据库集成或在线漏洞扫描；外层继续完整验证。
- 最终功能排除、源码冲突标记、差异空白、323 个历史迁移/校验和源码逐字节不变及真实冲突索引不变检查通过。最终决策 JSON 已用项目 schema 校验通过。

## 2026-10-19 最终双上游兼容审查

本阶段起始候选为 `1b9b9af78`，项目基线为 `origin/main=5226b8e08`，已包含主上游 `8f2cbb53d` 和第二上游 `807fb4b89`。进入本阶段时工作树干净、真实索引没有未合并条目；上节的 6 条冲突 stage 记录属于已由外层完成的主上游合并阶段。本阶段仅修改临时工作树，不更新远程引用，不暂存、提交、推送、打标签、发布或重启服务。

累计审查从已发布的 `v2026.10.13`（`13e903e4210bc9254a1cf6ba1d1f8d73d1e3a166`）计算，覆盖去重的 109 个上游非合并提交（主上游 66 个、第二上游独有 43 个），起始候选相对发布树共 534 个文件变化。已核对双方提交记录、累计涉及路径、与候选的逐文件差异及前阶段的三方融合；没有把审查窗口缩减为本轮主上游的 3 个提交。第二上游独有提交涉及的 286 个路径中，216 个与第二上游文件逐字节相同，66 个保留本项目兼容融合，4 个为上游自身删除或替换的路径。66 个差异包含依赖注入的批量生图移除、既有设置及账号保护、普通代理池、重试边界、审计脱敏、QQ 转账事务保护、GPT 直充禁止自动重放及测试清理，没有另行删减第二上游功能。

### 本阶段新增修复

三协议写失败回归复现了前阶段未覆盖的计费边界：Messages 和原生 Gemini 的流式处理忽略下游 `Write` 错误，在客户端已无法接收时仍读取后续上游事件；没有读取错误、仅以 EOF 结束时还会保留正常请求的图片兜底计数。Chat Completions 已有写失败处理，作为对照保留。

- `backend/internal/service/gemini_stream_client_abort.go` 新增请求内的写失败记录器，记录首次错误或短写，后续写入直接返回该错误。
- `backend/internal/service/gemini_messages_compat_service.go` 的 Messages 和原生流在读取下一事件前停止，所有返回路径保留已收集用量、完成标志及断连状态；未完成且尚无图片时不触发图片兜底。已收到完成帧的计费口径、首帧前余额故障转移、输出后的错误脱敏与禁止重放、模型观测、账号策略及原生 SSE 前缀缓冲继续保留。
- `backend/internal/service/gemini_stream_client_abort_test.go` 增加三协议对照，覆盖未完成、已完成、缓冲前缀和兼容空流的写失败，断言不再读取后续上游用量。本阶段开始时 Messages/原生的 5 个子场景失败，修复后专项通过；原有断连、正常 EOF 和上游读取错误断言保留。

### 累计功能与排除边界

主上游的 Gemini 显式缓存与存储计费/预留、Vertex 认证和模型目录、Argon/Haiku、思考摘要、最小输出 token、Responses 时间戳、Web Search、工作区隔离、模型级错误处理、支付主动确认、Stripe 订单快照、退款待定扣款，以及本轮负输入 token 修复和异步单图安全下载均保留。

第二上游的账号平台统计、模型替换与同步、质量暂停/恢复探测、每日时段及时区、顺序检查、失败退避、测试用量归集、调用错误页、安全依赖更新、QQ 活动/绑定/邀请/抽奖/转账及群共享上下文、GPT 直充完整保留。群上下文按应用/群隔离并排除命令和私密引用，不属于共享账号池。本项目 Codex 采票/身份保护、普通账号代理池、429 策略、DeepSeek Pro 独立价卡、纯缓存存储不按次计价、转账绑定及双方邮箱行锁、到期复核和失败回滚继续生效。

本阶段重新确认上节列出的 15 个累计批量生图专属路径仍不存在；混合用途文件中的批量依赖、ORM 字段和专属说明仍排除。另明确检查 `backend/internal/handler/wire.go`、`backend/internal/service/wire.go` 的批量依赖，`frontend/src/router/index.ts`、`frontend/src/components/layout/AppSidebar.vue` 的批量路由和导航，以及 `backend/internal/server/routes/gateway.go` 的 `/images/batches` 路由均未恢复；普通图片生成/编辑及异步单图提交/查询路由仍保留。共享账号池专属的 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go` 继续排除；混合 DTO `backend/internal/handler/dto/types.go` 不恢复 `SharedTotalCallCount`、`SharedListingStatus`。

发布树中的 322 份历史 SQL 与 `backend/internal/repository/migrations_runner.go` 共 323 个文件再次逐字节比对一致，包括批量生图历史迁移及校验和兼容记录。不操作历史表、数据或冻结余额；累计新增迁移保留，269 仅清理废弃私有代理字段，278 不搬运旧个人会话。

仍存在两项既有具体边界：EasyPay 拒绝非标准附加回调字段，此类订单需标准回调或主动查询/对账恢复；图片下载经环境代理时，本地 DNS 预检不能保证代理最终解析地址，代理自身仍须限制私网目的地。此次写失败计费问题已修复，不列为剩余风险。工具链或验证环境限制不作为产品风险。

### 本阶段验证

- 后端 414 个专项测试函数，共 1420 项测试及子用例全部通过，包含新增的 11 个三协议写失败场景；余额故障转移、断连计费、图片下载、显式缓存、定时测试及 GPT 直充传输回归保持通过。Antigravity、协议转换、配置包以及 QQ 转账/群历史、EasyPay 金额和回调安全专项通过。
- 前端重新完整运行 409 个测试文件、3315 项测试，全部通过；使用仓库指定的 pnpm 9.15.9，类型检查、ESLint、i18n 检查和生产构建通过。
- 后端生产构建、服务包 unit 标签 go vet、golangci-lint 2.14.0（零问题），以及仓储、QQ、迁移 integration 标签编译通过。首次 lint 指出的 QF1006 循环条件已简化，随后重新运行全部 414 个后端专项（1420 项测试及子用例）、构建、go vet 和完整 lint，均通过。同步自动化回归 101 项（99 项通过、2 项条件跳过），Release 元数据回归 11 项通过。
- 后端沿用缓存 Go 1.27.1 与 `/tmp` 隔离 modfile，仓库 Go 1.27.2 和依赖声明未改动。一次较宽的 QQ 测试选择命中本地监听限制，随后收窄为无需监听的转账、群历史和支付安全专项并通过；没有改写或禁用仓库测试。以上不代表正式工具链全量测试、真实数据库集成或在线漏洞扫描通过，外层仍执行完整验证。
- 重算本轮主上游 11 个路径的三方合并：7 个与自动结果逐字节一致，其余为两个已融合冲突文件、断连辅助实现和追加回归测试。历史 SQL/校验和源码不变、功能排除、真实源码冲突标记、差异空白、决策 JSON schema 及真实索引不变检查通过；源码未解决冲突为空。


## 2026-10-20 第二上游集中冲突修复

本阶段基线为 `origin/main=043894559`，主上游为 `8f2cbb53d`，第二上游为 `5d05f665e`，三方合并共同祖先为 `807fb4b89`。只修改临时工作树；真实索引的 8 个冲突文件及其 stage 1/2/3 保留，交由外层临时索引检查后暂存。本阶段不 fetch、提交、推送、打标签、发布或重启服务。

审查窗口从已发布的 `v2026.10.13`（`13e903e4210bc9254a1cf6ba1d1f8d73d1e3a166`）到候选累计计算，覆盖 116 个去重非合并上游提交：主上游 66 个、第二上游独有 50 个。本轮第二上游新增 7 个非合并提交、182 个路径；逐文件重算自动三方结果，对冲突和有意适配逐项核对。累计两上游相对发布基准涉及的路径中，没有发现排除功能以外的上游文件丢失。

### 冲突处理及本轮保留功能

- `backend/internal/service/update_service.go` 和测试：融合本项目仓库身份、双上游版本/提交比较与第二上游发布就绪清单、缓存渠道隔离、宿主机托管更新。源码/发布构建均只提示已完成的本项目发布，不把分支版本或其他仓库版本当成可安装更新；托管更新器不可用时禁止退回容器内替换二进制，并禁止托管部署的手动二进制回滚。新增回归覆盖草稿/预发布、错误清单地址、外部镜像、版本不匹配、缓存的双上游数据及实时托管状态。
- 更新清单、宿主机更新器、安装脚本、文档和页面手动命令统一绑定 `MIEnchating/sub2api`、`ghcr.io/mienchating/sub2api` 与本项目日期版本。固定摘要、版本/源码 SHA 双校验、健康检查、旧镜像恢复、任务重启恢复、从发布镜像提取更新器均保留。项目 `VERSION` 仍为 `2026.10.13`，第二上游 `FORK_VERSION` 为 `v0.2.17-custom.18`；不伪造已发布版本。
- `.github/workflows/release.yml` 保留本项目 DockerHub 凭证判断、日期标签与正式工具链校验，同时保留第二上游跨架构更新器打包、镜像摘要元数据及最终上传就绪清单的步骤。CI 的 PostgreSQL 端口索引改用字符串，符合工作流表达式类型要求。
- `backend/cmd/server/wire_gen.go` 保留本项目代理池/TLS 配置与账号健康清理，接入直充奖励后台任务及清理；复用提前初始化的渠道仓储，避免重复声明，不恢复批量生图任务。
- 定时测试仓储冲突保留 `excluded_account_ids` 的查询/扫描与行锁，并保留本项目显式关闭/回滚约定。前端统计恢复测试继续检查失败后重新冷却的既有不变量。
- 第二上游 QQ 自主群聊（默认关闭、按应用/群隔离、限额、去重、隐私过滤）、价格通知、奖励兑换码、余额/抽奖/实物奖励与直充奖励幂等结算完整保留。定时测试的账号排除、输出 token 上限、管理员移组撤销旧保护、通过/失败动作，以及渠道健康卡片、最近请求、模型过滤、Pelican 展示完整保留；业务调度继续执行实时保护准入。

### 累计保留与排除边界

主上游累计的 Gemini 显式缓存/存储计费和预留、Vertex 身份与模型目录、Argon/Haiku、思考摘要、Responses 时间戳、Web Search、工作区隔离、模型级错误处理、支付主动确认、Stripe 本地订单快照及退款待定扣款保持；Gemini 负输入 token 修复、三协议客户端断连按已收集用量计费和异步单图下载保护保持。

第二上游此前未发布的账号平台统计、模型替换/同步、质量暂停与恢复探测、每日时段/时区、顺序检查、失败退避、测试用量、调用错误页、安全依赖、QQ 活动/绑定/邀请/转账/群共享上下文及 GPT 直充均保留。本项目 Codex 采票/身份保护、普通账号代理池、429 策略、DeepSeek Pro 独立价卡、纯缓存存储不按次计价、转账绑定与双方邮箱行锁、到期复核、失败回滚及直充 POST 禁止自动重放继续生效。

本轮明确复核并继续排除的共享账号池专属路径：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

混合 DTO `backend/internal/handler/dto/types.go` 不恢复 `SharedTotalCallCount` / `SharedListingStatus`。普通账号池、代理池、QQ 群上下文和活动抽奖均不属于排除功能。

累计窗口明确复核并继续排除的批量生图专属路径：
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

混合文件 `backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go`、`backend/cmd/server/wire_gen_test.go`、`backend/internal/{handler,service,repository}/wire.go` 不恢复批量依赖。`frontend/src/router/index.ts`、`frontend/src/components/layout/AppSidebar.vue` 和 `backend/internal/server/routes/gateway.go` 不恢复批量入口；普通生成/编辑与异步单图提交/查询继续保留。分组权限/计费配置、环境配置及 ORM 的排除由机器规则复查。

发布树中的 322 份历史 SQL 与 `backend/internal/repository/migrations_runner.go` 共 323 个文件逐字节一致，包括批量生图迁移 159–169、187、234 及校验和兼容记录。不删除历史表、记录、冻结余额。本轮新增 279–285 的直充奖励、QQ 奖励、定时测试成员撤销/排除、价格通知、输出 token 和自主聊天迁移全部保留。

剩余具体边界：EasyPay 的标准回调字段白名单仍拒绝额外自定义字段，需标准回调或主动查询/对账恢复；图片下载经过环境代理时，本地 DNS 预检无法保证代理实际目的地址，代理须自行限制私网访问。新增宿主机更新器仅恢复镜像，不备份或回退已执行的数据库迁移；上线前需数据库备份及新旧版本模式兼容确认，不能把镜像恢复当作数据库恢复。这些是实际代码/兼容边界，工具链与验证环境限制不计入产品风险。

### 本阶段验证

- 前端完整测试 415 个文件、3363 项测试通过；类型检查、ESLint、i18n 5 项检查及生产构建通过。
- 后端服务 658 个测试函数、1761 项测试及子用例全部通过，包含更新服务新增边界回归，以及累计 Gemini 缓存/断连/图片下载、定时测试、渠道监控、支付配置和直充传输保护。QQ 奖励/自主聊天/价格通知、仓储、管理接口、清理函数和 EasyPay 回调/金额安全专项通过；宿主机更新器和清单策略完整单元测试通过。
- 后端生产构建通过；仓储、QQ、迁移的 integration 标签编译通过，不代表已运行真实数据库集成测试。
- 同步自动化 101 项（99 项通过、2 项条件跳过），发布工具 13 项、工作流 actionlint 和部署脚本语法检查通过。
- 本地后端使用缓存 Go 1.27.1 和 `/tmp` 隔离 modfile，五项缺失 golang.org/x 依赖仅映射到本机缓存；仓库声明的 Go 1.27.2 与依赖版本未改动。较宽测试遇到禁止监听端口后，仅在临时测试选择中排除对应场景，未改写或禁用仓库测试。完整后端正式工具链测试、真实数据库集成与在线漏洞检查仍由外层验证，本阶段不冒充这些检查已通过。

- 静态检查发现的 4 项上游遗留问题已集中修复：QQ 价格通知和最近请求测试显式检查类型断言，测试数据库关闭错误显式处理，奖励码字符判断改为等价的直接区间判断；同时补齐新增仓储/兑换结果集关闭错误的显式处理。相关仓储、管理处理器和 QQ 单元回归已复跑通过。`go vet`（unit 标签）和最终生产构建通过。
- 最终功能排除、源码真实冲突标记、差异空白、323 个历史迁移/校验和文件不变、真实冲突索引不变和指定决策 schema 检查通过；工作树文本/语义冲突为空，保留真实索引未合并条目供外层复核。

- 上述修复后再次运行覆盖更新策略、宿主机更新器、QQ、仓储、服务、处理器和命令包的 golangci-lint（含 gosec），结果为 `0 issues`；服务 658 个函数/1761 项测试及子用例和生产构建再次通过。


## 2026-10-20 最终双上游兼容审查

本阶段进入时，外层已生成候选 `ac29d4ffe`，工作树干净、真实索引没有未合并条目。项目基线为 `origin/main=043894559`，候选已包含 `upstream/main=8f2cbb53d` 与 `overdraft/sub2api-custom=5d05f665e`。上节的 8 个冲突文件及 stage 记录属于此前第二上游合并阶段，本阶段没有清除或改写真实索引。仅修改临时工作树，不 fetch、暂存、提交、推送、打标签、发布或重启服务。

累计审查仍从已发布的 `v2026.10.13`（`13e903e4210bc9254a1cf6ba1d1f8d73d1e3a166`）计算，覆盖 116 个去重非合并提交：主上游 66 个、第二上游独有 50 个；起始候选相对发布树共 631 个文件变化。已读取双方提交记录，并检查累计提交涉及路径在候选中的保留情况，没有发现排除功能以外的上游文件丢失。第二上游独有提交涉及 386 个路径；没有把此次审查缩减为本轮新增 7 个提交。

重新计算本轮第二上游 182 个路径的三方结果：159 个与自动融合结果逐字节一致；8 个原始文本冲突文件和 15 个有意适配文件逐项复核。发布工作流、日期版本、更新清单仓库身份、宿主机更新器、定时测试行锁/账号排除、代理池/TLS、直充奖励清理及原有冷却恢复测试均保留双方有效行为。

### 本阶段修复

- `backend/internal/service/update_service.go`：补回第二上游的可选缓存保护。此前手工融合遗漏 `getFromCache` / `saveToCache` 的 nil 检查，无缓存运行时检查更新会 panic。新增 `TestUpdateServiceWithoutCache` 先复现空指针，再覆盖普通/强制检查以及发布服务可用/不可用的四种组合；失败时保留警告和双上游信息，不把缓存变成强制依赖。
- 同文件将主/第二上游比较基准更新到候选实际包含的两个提交，并通过既有基准签名淘汰旧缓存，避免把已经合并的更新再次提示为待合并。托管更新器注释同步实际行为：源码与发布镜像均可由宿主机管理；已配置但不可用时仍禁止回退到容器内二进制替换。

### 累计保留、排除和数据库边界

主上游累计的 Gemini 显式缓存、存储计费与预留、Vertex 认证/目录、Argon/Haiku、思考摘要、最小输出 token、Responses 时间戳、Web Search、工作区隔离、模型级错误处理、支付主动确认、Stripe 订单快照与退款保护、负输入 token 修复、三协议断连计费和安全图片转存均保留。

第二上游的模型同步、账号统计、质量保护/恢复、每日时段、顺序检测、失败退避、测试用量、调用错误页、安全依赖、QQ 活动/绑定/邀请/抽奖/转账/群上下文、GPT 直充，以及本轮不可变镜像更新、自主群聊、价格通知、奖励兑换与直充奖励、定时测试账号排除/输出上限/移组撤销、渠道健康卡片/最近请求/Pelican 均保留。本项目 Codex 采票与身份保护、普通代理池、429 策略、独立价卡、缓存存储计费和转账授权/事务保护继续生效。

重新逐项确认上节列出的 65 个批量生图专属路径不存在，9 个混合用途路径中的批量依赖、路由与导航未恢复；完整路径沿用上节清单。共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql` 与 `backend/migrations/retire_shared_account_pool_integration_test.go` 继续明确排除，混合 DTO `backend/internal/handler/dto/types.go` 不含 `SharedTotalCallCount` / `SharedListingStatus`。普通账号池、代理池、普通生图、编辑与异步单图提交/查询继续保留，QQ 群上下文不属于共享账号池。

发布树中的 322 份历史 SQL 和 `backend/internal/repository/migrations_runner.go` 共 323 个文件逐字节不变；包含历史批量生图迁移及其校验和兼容记录。累计新增迁移及本轮 279–285 全部保留；不操作历史表、记录或冻结余额。

剩余具体边界仍为：EasyPay 拒绝非标准附加回调字段，需要标准回调或主动查询/对账；图片下载经过环境代理时，本地 DNS 预检无法保证代理最终目的地址，代理需限制私网目的地；宿主机更新失败仅恢复镜像，不备份或回退已执行的数据库迁移，部署前仍需数据库备份和模式兼容确认。已修复的无缓存 panic 和旧基准误报不列为剩余风险。


### 本阶段验证

- 后端累计服务专项重新无缓存运行：659 个测试函数、1766 项测试及子用例通过，覆盖新增四种无缓存更新场景，以及 Gemini 缓存/断连/图片下载、定时测试、支付与直充等累计边界。更新清单策略、宿主机更新器及其命令包测试通过。
- 前端针对版本菜单、应用状态与保护编辑器重新运行 3 个文件、57 项测试，全部通过。前阶段同一前端树的完整 415 个文件/3363 项测试、类型检查、ESLint、i18n 与生产构建日志已核对；本阶段没有修改前端代码。
- 同步自动化 101 项（99 项通过、2 项条件跳过）、发布工具 13 项、actionlint 及安装脚本语法检查通过。
- 后端沿用缓存 Go 1.27.1 与 `/tmp` 隔离 modfile，仓库 Go 1.27.2 及依赖声明不变；上述验证不代表正式工具链的全量测试、真实数据库集成或在线漏洞扫描已通过，外层继续执行完整验证。

- 本阶段后端生产构建与服务包 unit 标签 go vet 通过；源码冲突标记、累计差异空白、功能排除、323 个历史迁移/校验和文件不变、真实索引不变及指定决策 schema 校验通过。
- 最终服务包 golangci-lint（含 gosec）通过，结果为 `0 issues`。所有本阶段修复已纳入上述专项重跑、生产构建和静态检查。

## 2026-10-21 主上游集中冲突修复

本阶段在 `origin/main=ad0b087c1` 上处理已开始的 `upstream/main=7da09cab4` 合并，合并共同祖先为 `8f2cbb53d`。真实索引的 13 个冲突文件及 stage 1/2/3 保留，交由外层检查和暂存；本阶段只改工作树，没有 fetch、暂存、提交、推送、打标签、发布或重启服务。

累计审查从已发布 `v2026.10.13`（`13e903e4210bc9254a1cf6ba1d1f8d73d1e3a166`）计算：候选包含主上游 83 个非合并提交及第二上游独有的 50 个非合并提交，共 133 个。本次主上游增量为 17 个非合并提交、85 个路径；逐文件重算三方结果，除冲突融合和明确的兼容适配外均保留自动合并结果。已读取第二上游 `5d05f665e..a08b78173` 的 9 个新增提交及其 131 个变更路径，涉及 QQ 成长/周期奖励、排行领取、指令排版、健康通知和定时测试；它们尚未进入当前主上游合并阶段，仍由外层第二上游阶段完整合并，不能将本阶段 resolved 理解为已经合并这些提交。

### 冲突和语义修复

- 三份 CI/发布工作流继续从 `backend/go.mod` 精确核验 Go 补丁版本，自动跟随本次 `1.27.3`；保留本项目日期版本、发布清单及镜像发布逻辑。四处 Docker 构建镜像同步到 `1.27.3-alpine`，避免镜像工具链低于模块声明。
- `account.go` 保留本项目的 429 重试校验和 `fmt`，融合主上游零分配模型映射签名、只读调度快照和 Vertex `service_account` 配额；普通账号池的类型边界不扩大。调度快照保留质量保护、Codex、上游计费限流字段，模型限流写时复制继续生效。`account_shared_snapshot_test.go` 是进程内只读快照测试，不是共享账号池，不删除。
- `gateway_forward.go` 将原生 Messages 与 Chat/Responses 兼容路径统一接入流错误分类：保留上游余额耗尽的专门换号/脱敏行为、输出后的部分用量计费和已有 429 标记；兼容流输出前不写错误帧，输出后不重放请求。保留上游断连后读取最终用量、缺少终止事件时报错及 handler 提交部分用量的新行为。
- `gateway_forward_compat_stream.go` 与两个 OpenAI/Anthropic 原生转换文件继续读取后台可热更新的流超时策略；构造计时器时应用实际运行值。关闭普通读间隔限制后，客户端断连仍有读取上限。新增 `gateway_merge_stream_policy_test.go` 覆盖两种兼容协议的输出前/后余额错误、账号状态、用量、客户端脱敏及静态/动态超时组合。
- 创建/编辑账号弹窗保留第二上游质量保护、代理配置和模型同步，加入 Vertex 配额编辑；账号页同时保留平台统计页签、模型同步类型和上游筛选记忆。筛选记忆额外保留第二上游 `quality_paused` 状态，新增三个恢复筛选回归。
- 分组服务与页面保留新的 Gemini/Antigravity 普通生图默认值、Gemini 系入口和映射后模型门禁。新增 `246_enable_gemini_image_generation_groups.sql` 按上游设计把存量 Gemini/Antigravity 分组的普通生图开关置为 true；Composite 不在迁移范围内，之后仍可关闭开关。该迁移不涉及批量生图、历史数据删除或冻结余额。

### 排除与累计保留

本轮从混合文件中明确排除批量生图代码：
- `backend/internal/repository/usage_billing_repo_unit_test.go`：不恢复冻结、扣取、释放批量余额的六项测试，保留新的账号配额 SQL 选择/回退测试。
- `backend/internal/service/admin_group.go`：不恢复 `AllowBatchImageGeneration` 的分组派生配置。
- `backend/internal/service/admin_service_group_test.go`：不恢复批量分组测试，并删除自动合并区残留的批量字段断言；普通生图默认值和关闭权限测试保留。
- `frontend/src/views/admin/GroupsView.vue`：不恢复 `resetDisabledBatchImagePricing` 调用，保留普通生图开关默认值。

累计核对继续排除前节列出的 65 个批量生图专属文件（包括 `frontend/src/i18n/locales/en/batchImage.ts`、`frontend/src/i18n/locales/zh/batchImage.ts`）；路由、导航、依赖注入、配置与 ORM 不恢复批量入口。共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql` 与 `backend/migrations/retire_shared_account_pool_integration_test.go` 继续排除；DTO 不恢复 `SharedTotalCallCount` / `SharedListingStatus`。普通账号池、账号代理池、普通生图、编辑与异步单图任务均保留。

累计窗口的 Gemini 显式缓存/存储计费与预留、Vertex 认证/模型目录、Argon/Haiku、思考摘要、Responses 时间戳、Web Search、工作区隔离、支付主动确认、Stripe 订单快照及退款保护仍保留。第二上游已经进入候选的账号平台统计/模型同步、质量保护与恢复、每日时段/顺序检查/退避/测试用量、定时测试账号排除与输出上限、QQ 绑定/邀请/转账/活动/群上下文/自主聊天/价格通知/奖励及直充、渠道健康卡片/最近请求/Pelican、不可变镜像宿主机更新均保留。本项目的 Codex 采票及身份保护、普通代理池、429 策略、独立价卡、纯缓存存储计费和转账权限/事务边界保持。

发布树中的 322 份历史 SQL 与 `backend/internal/repository/migrations_runner.go` 共 323 个文件逐字节未变，包括退役批量生图迁移及其校验和兼容记录。没有删除历史表、记录或冻结余额。

仍存在的具体产品边界：EasyPay 拒绝带非标准附加字段的回调，需标准回调或主动查询/对账恢复；图片下载经环境代理时，本地 DNS 预检不能约束代理实际目的地址，代理必须限制私网访问；宿主机更新失败只恢复镜像，不回退已执行的数据库迁移，部署前需备份并确认模式兼容。此处记录的是代码与数据库边界，不把工具链或沙箱限制视为合并风险。

### 本阶段验证

- 后端服务 865 个测试函数、2262 项测试及子用例全部通过，包含新增兼容流计费、脱敏、动态超时回归及累计缓存/支付/定时测试/更新服务专项。账号配额仓储、网关处理器、DTO 和迁移专项通过；生产构建与相关包 unit 标签 go vet 通过。仓储、QQ、迁移的 integration 标签编译通过，不代表运行了真实数据库集成。
- 前端类型检查、完整 ESLint、修改后的账号筛选专项（12 项）、i18n（5 项）与生产构建通过。初次全量测试的 3367 项断言通过，但共享依赖目录的结果缓存不可写；改用本工作树可写缓存后，高并发重跑暴露资源拥挤导致的超时，随后以两个 worker 重跑完整套件。没有删减测试、修改断言或提高超时阈值。
- 同步自动化 101 项（99 项通过、2 项条件跳过）、发布工具 13 项与工作流 actionlint 通过。真实索引未变、源码真实冲突标记为空、差异空白和功能排除检查通过，69 个批量专属/混合排除路径与 2 个共享账号池专属路径已核对；其中 65 个批量专属路径不存在，4 个混合文件只移除对应退役代码。
- 本地后端使用缓存 Go 1.27.1 和 `/tmp` 隔离 modfile，五项缺失 golang.org/x 依赖映射到已有本机缓存，仓库的 Go 1.27.3 与依赖声明保持不变。较宽服务测试遇到八个 WebSocket 监听场景受限，仅从临时执行选择中排除这些场景后重跑，仓库测试未删除或禁用；正式工具链全量测试、真实数据库集成和在线漏洞扫描仍由外层完成。
- 前端最终低并发完整重跑正常退出：415 个文件、3370 项测试全部通过（包含新增的三项筛选恢复回归）；最终类型检查和修改文件 ESLint 也通过。上述高并发超时未在完整重跑中复现。
- 后端 golangci-lint 未计为通过：本机工具使用隔离模块镜像加载相关服务/仓储/处理器后长时间没有返回诊断，限制两个并发并设置三分钟超时的重试仍未完成，已停止两次进程。已完成的生产构建、go vet 与上述回归结果不受影响；外层须补跑正式 lint/gosec 与在线安全检查。这是验证范围限制，不是已发现的代码风险，也不改变文本/语义冲突已解决的结论。

## 2026-10-21 第二上游集中冲突修复

本阶段处理临时工作树中已开始的 `overdraft/sub2api-custom=a08b78173` 合并，起始 `HEAD=7b441ae08` 已包含 `upstream/main=7da09cab4`，项目基线为 `origin/main=ad0b087c1`。第二上游共同祖先为 `5d05f665e`，增量为 9 个非合并提交、131 个路径。本阶段遵照任务只改工作树，不抓取仓库、不暂存、不提交或推送、不打标签或发布、不重启服务；真实索引的 8 个冲突文件及 stage 1/2/3 保留供外层复核。这些索引条目不表示工作树仍有未处理的文本冲突。

累计审查仍以实际已发布 `v2026.10.13`（`13e903e4210bc9254a1cf6ba1d1f8d73d1e3a166`）为起点，覆盖主上游 83 个及第二上游独有 59 个非合并提交，共 142 个；不能只记录本轮 9 个提交。逐路径重算第二上游三方结果：120 个路径与自动融合结果逐字节一致；8 个冲突文件逐段核对；另 3 个路径是内容检测回归测试及两份依赖配置的必要适配。另在累计代码中修复后台探测请求头初始化，并更新已合入上游的比较基准。

### 冲突与语义处理

- `.github/workflows/backend-ci.yml`、`release.yml`、`security-scan.yml` 保留从 `backend/go.mod` 精确核对 Go 补丁版本的实现，兼容上游 `1.27.3`，保留本项目发布清单、日期版本和镜像策略。服务 `backend/cmd/server/VERSION` 保持已发布的 `2026.10.13`，第二上游标识 `FORK_VERSION` 为 `v0.2.17-custom.25`；本阶段未发布新版本。
- `backend/cmd/server/wire_gen.go` 将渠道缓存、渠道服务、计费服务和价格解析器只初始化一次，满足新增 QQ 模型报价依赖，同时保留本项目 TLS 配置参数。消除自动合并留下的重复局部变量声明；不恢复批量 worker/清理依赖。
- `backend/internal/qqbot/reward_codes.go` 按第二上游最终设计迁移到自动成长、周期和排行奖励，保留历史奖励查询、停用及履约记录。旧兑换命令在持久化前清除正文、附件、引用等所有口令副本；不把已删除的生成/hash 函数碎片插入新的脱敏函数。旧兑换入口和创建 API 的撤除是上游奖励流程演进，既有奖励表和历史记录仍保留。
- `backend/internal/qqbot/group_messages_integration_test.go` 保留本项目入队诊断、未绑定 QQ 身份的邀请查询及邀请参与/充值门槛断言，适配新排版，同时增加成长任务和未绑定余额提示的上游覆盖。普通 `/生图` 与双事件去重继续保留；第二上游明确退役的 `/画图` 等旧别名不复活。
- `backend/internal/service/account_test_service.go` 先应用定时 HTML/SVG 内容要求，再生成本项目账号身份保护快照，避免内容被误判为完整性篡改。兼容重试保持正文、推理强度及账号身份一致，关闭保护时不注入身份元数据。
- 新增回归实际复现并修复 `backend/internal/service/intelligent_test_protection.go` 的空请求头 panic：后台检测构造的 `http.Request` 没有 Header，现只在启用保护且需写入身份时初始化。测试覆盖保护开启/关闭以及不支持默认输出上限的重试，保持普通检测和显式输出上限规则。
- `frontend/package.json` 与 `frontend/pnpm-lock.yaml` 去除自动合并产生的重复 `follow-redirects` override，继续保留 `>=1.16.1` 安全下限及其他双方依赖升级。
- `backend/internal/service/update_service.go` 的主/第二上游比较基准分别更新到 `7da09cab4` / `a08b78173`，使用已有基准签名使旧缓存失效，避免把本次已融合的内容再次提示为待合并。

### 累计保留、排除与数据库兼容

主上游累计的 Gemini 显式缓存、存储计费及预留、Vertex 认证/模型目录/配额、Argon/Haiku、思考摘要、Responses 时间戳、Web Search、工作区隔离、支付主动确认、Stripe 订单快照与退款保护、流式断连后用量回收及计费、调度快照与模型限流写时复制、普通生图权限、账号筛选记忆等全部保留。

第二上游累计的账号平台统计/模型同步、质量保护与恢复、每日时段、顺序检测/退避/测试用量、账号排除与移组撤销、输出上限、QQ 绑定/邀请/转账/活动/群上下文/自主聊天/价格通知、GPT 直充、渠道健康卡片和不可变镜像宿主机更新均保留。本轮新增自动成长与周期奖励、每日排行及历史待领补发、健康异常/恢复通知、实际计费器驱动的模型报价、聊天输出包装清理、交互确认与指令分页、跨协议 HTML/SVG 定时检测全部合入。手动禁用账号不产生排队/跳过结果，质量暂停账号仍参与恢复检测。本项目 Codex 采票与身份保护、普通代理池、429 策略、独立价卡、缓存存储计费、转账授权及事务不变量继续生效。

本轮逐项重新确认此前列出的 65 个批量生图专属路径不存在（包含 24 个 ORM/schema 路径、handler/repository/service 专属实现和测试、前端 API/composable/文案/页面及文档）；混合文件 `backend/cmd/server/wire_gen.go` 明确不恢复批量依赖。路由、导航、配置、计费、分组权限和其余 ORM 中未检出批量运行时残留。共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go` 继续排除；混合 DTO 不含共享池展示字段。普通账号池、账号代理池、只读账号快照、QQ 群上下文均不属于共享账号池，保留。普通生图、图片编辑和异步单图任务继续支持。

发布基准中的 322 份历史 SQL 和 `backend/internal/repository/migrations_runner.go` 共 323 个文件逐字节未变，包含历史批量迁移及校验和兼容条目。新增 286–290 的健康通知、自动奖励、排行规则/领取记录和周期进度迁移完整保留；未删除历史表、记录或冻结余额。成长/周期/排行奖励使用用户行锁、唯一来源键、不可变奖励快照和提交后缓存失效，保持并发幂等及事务原子性。

累计窗口仍保留三个具体边界：EasyPay 签名白名单拒绝非标准附加回调字段，需要标准回调或主动查询/对账；图片下载通过环境代理时，本地 DNS 预检无法约束代理最终目的地址，代理需限制私网访问；宿主机更新失败只恢复镜像，不备份或回退已执行的数据库迁移，需要数据库备份和新旧模式兼容确认。已修复的后台探测 panic、重复注入和重复配置不属于剩余风险。

### 本阶段验证

- 后端最终服务专项：913 个测试函数、2410 项测试及子用例通过，包含保护开关、HTML 内容检测、兼容重试、累计 Gemini 缓存/用量计费、支付、定时测试和更新服务边界。QQ 无本地监听依赖的 58 个函数、197 项测试及子用例通过；本轮仓储与管理接口、EasyPay 签名/回调/金额、宿主机更新器及清单策略回归通过。
- 前端完整套件 416 个文件、3404 项测试通过；类型检查、完整 ESLint、i18n 5 项和生产构建通过。同步自动化 101 项（99 项通过、2 项条件跳过）、发布工具 13 项、actionlint 与同步脚本语法检查通过。
- 最终后端生产构建及相关服务/QQ/处理器/仓储/命令包的 unit 标签 `go vet` 通过；QQ、仓储和迁移的 integration 标签编译通过，不代表已执行真实数据库集成测试。
- 后端沿用缓存 Go 1.27.1 与 `/tmp` 隔离 modfile，缺失的五项 golang.org/x 依赖仅在隔离文件映射到本机缓存；仓库的 Go 1.27.3 与依赖声明不变。宽范围 QQ/支付运行遇到禁止监听端口后，对应可运行专项已重跑；没有修改或禁用仓库测试。正式工具链全量测试、真实数据库集成和在线漏洞扫描交由外层验证。
- 后端全范围 golangci-lint 在三分钟限定内未完成包加载，未计为通过；已完成的 go vet、构建和回归结果不受影响。这是验证范围限制，不列入产品风险。
- 缩小至本轮 QQ 包后的 golangci-lint（含 gosec）完成并返回 `0 issues`；全范围 lint 的未完成状态不改写为通过。最终真实冲突标记、累计差异空白、功能排除、323 个历史兼容文件、真实索引和指定完整决策 schema 均通过检查。

## 2026-10-21 最终双上游兼容审查

最终审查开始时，候选为 `58f4b8e3b`，已包含主上游合并 `7b441ae08` 和第二上游合并；`upstream/main=7da09cab4`、`overdraft/sub2api-custom=a08b78173` 均已进入候选祖先。`origin/main=ad0b087c1`，发布累计基准仍为 `v2026.10.13`（`13e903e4210bc9254a1cf6ba1d1f8d73d1e3a166`）。本次不是仅审查第二上游的 9 个新增提交：累计窗口覆盖主上游 83 个、第二上游独有 59 个非合并提交，候选提交相对发布基准为 741 个文件、68062 行新增及 3438 行删除。

外层已完成前两阶段的暂存和合并；本阶段开始时工作树干净、真实索引没有 unmerged 条目。此状态不同于前两节修复时保留的 stage 1/2/3；本阶段不改写真实索引，通过合并提交的父树及隔离到 `/tmp` 的重建结果复核双方实现。历史兼容性重新核对：发布树中的 322 份 SQL 及 `migrations_runner.go` 共 323 个文件逐字节相同，功能排除检查通过。未执行 fetch、git add、commit、push、打标签、发布或服务重启。

### 最终融合结果

- 在隔离对象目录重建两次合并并逐段核对原冲突，确认 13 个主上游冲突文件和 8 个第二上游冲突文件的处理均保留双方有效行为。主上游此次更新的文件在第二次合并后仅有前端依赖清单和锁文件继续变化，变化是合入 `follow-redirects` 的安全版本，不回退主上游代码。没有以单侧版本覆盖整个冲突文件。
- 主上游累计保留：Gemini 显式缓存、存储计费及额度预留，Vertex 认证/目录/配额，Argon/Haiku、思考摘要、Responses 时间戳、Web Search、工作区隔离，支付主动确认、订单快照和退款保护，客户端断连后的用量回收、兼容流异常终止、模型限流写时复制与调度快照、普通生图门禁及筛选记忆。上游依赖安全更新继续保留。
- 第二上游累计保留：平台统计和模型同步、质量保护/恢复、每日时段/顺序检测/退避/用量、账号排除/移组撤销/输出上限，QQ 绑定/邀请/转账/活动/群上下文/自主聊天/报价/健康通知、自动成长和周期奖励、每日排行及历史待领补发、指令分页与确认、跨协议 HTML/SVG 检测、GPT 直充、渠道健康卡片和不可变镜像宿主机更新。旧奖励码创建/兑换入口退出遵循第二上游最终流程，历史奖励和履约记录保留。
- 本项目融合点再次确认：`wire_gen.go` 的渠道/计费/报价依赖只初始化一次且保留 TLS 参数；`account_test_service.go` 先添加内容要求再取身份保护快照，后台 nil Header 已初始化；流式余额错误保留脱敏、输出前换号、输出后部分计费及动态超时；转账复核当前绑定、账户状态和邮箱，按稳定顺序锁定双方，最终过期检查失败回滚全部余额修改。自动奖励通过用户行锁、唯一来源键、不可变快照和提交后失效缓存保持幂等。定时检测保留质量暂停恢复，不复活手动禁用账号。
- `269_retire_codex_ticket_harvesting.sql` 在本项目仅清理旧账号专属代理配置，不清理仍使用的票据、cookie、启用开关和全局采票代理；普通账号代理池、Codex 采票/身份保护、429 策略、独立价卡和缓存存储计费继续保留。该迁移不在已发布的 322 份历史 SQL 中。
- 发布累计窗口还保留更新器打包、镜像 digest/提交绑定的更新清单、日期版本校验、前端锁定安装及 QQ 集成数据库接入。版本为 `2026.10.13`，上游标识为 `v0.2.17-custom.25`，本次没有发布新版本。

### 最终排除核对

此前逐项列出的 65 个批量生图专属路径全部不存在。再次明确排除五个混合文件中的退役代码：`backend/cmd/server/wire_gen.go` 的批量 worker/清理依赖，`backend/internal/repository/usage_billing_repo_unit_test.go` 的批量余额冻结/扣取/释放测试，`backend/internal/service/admin_group.go` 的批量开关派生，`backend/internal/service/admin_service_group_test.go` 的批量字段断言，`frontend/src/views/admin/GroupsView.vue` 的批量价格重置。其余普通功能和测试保留。

共享账号池专属的 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go` 继续排除；DTO 中不恢复 `SharedTotalCallCount` / `SharedListingStatus`。普通账号池、代理池、`account_shared_snapshot_test.go` 的只读快照和 QQ 群上下文不是共享账号池，没有误删。普通生图、编辑及异步单图任务继续保留。对两上游存活路径的核对未发现排除范围以外的缺失文件。

### 最终验证和剩余风险

- 本阶段重新无缓存执行：服务层 913 个函数、2410 项测试及子用例，QQ 58 个函数、197 项测试及子用例，前端 7 个文件/81 项兼容与 i18n 回归，全部通过。仓储配额/计费、兼容流 handler、普通生图权限、QQ 管理权限与请求验证、DTO、EasyPay 签名/回调/有限金额、宿主机更新器及清单策略专项通过。
- 同步自动化 101 项（99 项通过、2 项条件跳过）、发布工具 13 项再次通过。QQ/仓储/迁移的 integration 标签编译通过，不冒充真实数据库集成。前阶段同一前后端源码的完整前端 416 个文件/3404 项测试、类型检查、ESLint、生产构建及后端构建/go vet/QQ lint 日志已复核。
- 宽范围仓储/handler 检查遇到 miniredis/WebSocket 的监听限制；随后只在临时执行选择中限定到可运行的上述边界回归并全部通过，仓库测试未删除或禁用。沿用缓存 Go 1.27.1 和 `/tmp` 隔离 modfile，仓库正式 Go 1.27.3 与依赖声明未改动；正式工具链全量测试、真实数据库集成、全范围 lint 和在线漏洞检查由外层执行。这些验证限制不列为产品风险。
- 本阶段未发现需要追加修复的代码冲突，实际工作树改动仅为本节审查记录。源码真实冲突标记为空；两类功能排除、历史兼容文件、累计差异空白、真实索引完整性及完整决策 schema 均作最终检查。

合并后仍存在三项具体边界：
1. `backend/internal/payment/provider/easypay.go` 的回调字段白名单拒绝带非标准附加字段的支付回调；此类上游需要标准回调或主动查询/对账恢复到账，不能放宽白名单重新暴露签名拼接重放问题。
2. `backend/internal/service/image_storage.go` 经环境代理下载图片时，本地 DNS 预检不能约束代理实际解析和连接的目的地址；代理须拒绝私网目的地，否则保留代理侧 SSRF 风险。
3. `backend/internal/sourceupdater/updater.go` 更新失败只恢复镜像，不备份或回退已经执行的数据库迁移；更新前需要数据库备份并确认新旧模式兼容，镜像恢复不等于数据库恢复。


## 2026-10-22 第二上游集中冲突修复

本阶段在临时工作树处理 `overdraft/sub2api-custom=5f988ae20d30053093b512f1d2870e0bb7670e87` 的进行中合并。起始 `HEAD=5dff501ed` 已合入 `upstream/main=dba770d56a0ee0ae5bad1b3dc5e11614d323163c`，项目基准为 `origin/main=b43ebea1c`，第二上游共同祖先为 `a08b78173`。遵照本次任务只修改工作树，没有 fetch、git add、commit、push、标签、发布或服务重启；真实索引及八个文件的 stage 1/2/3 保持原样，交由外层使用临时索引检查后暂存。索引中的 UU 不表示工作树仍存在文本冲突。

发布累计基准仍为 `v2026.10.13`（`13e903e4210bc9254a1cf6ba1d1f8d73d1e3a166`）。累计审查覆盖主上游 85 个和第二上游独有 62 个非合并提交，共 147 个，包含之前合入但尚未发布的变化。本轮主上游新增 Grok 4.7 Fast 独立价卡修正与 Go 构建补丁对齐；第二上游新增 custom.26–28 三个提交、165 个路径，涵盖统一渠道质量、被动保护、能力题库、预算/供应商/回放、鹈鹕总耗时、账号分组标签和 QQ 生图/编辑。初次逐文件三方重算：157 个非冲突路径与合并结果逐字节一致，其余八个文件逐段融合。完整回归后另适配其中一个测试文件，生产功能不回退。

### 文本与语义融合

- `backend/cmd/server/VERSION` 保持实际已发布的 `2026.10.13`；`FORK_VERSION` 保留第二上游 `v0.2.17-custom.28`。`backend/internal/service/update_service.go` 更新两个上游比较基准和已有缓存签名，避免把本次已经融合的提交再次列为待合并；此改动不代表发布新版本。
- `backend/cmd/server/wire.go` 和 `wire_gen.go` 同时保留本项目账号健康服务、Codex 采票器清理及新增被动质量服务的启动/停止，管理 handler 注入同时包含账号健康、被动质量和渠道质量。拒绝恢复冲突另一侧的批量 worker/清理依赖；渠道、计费、报价和 TLS 参数保持既有融合结果。
- `backend/internal/repository/account_proxy_concurrency_test.go` 保留两个 Redis 客户端和断言式类型转换，采用可扩展初始化循环；新增质量总并发上限及普通代理池跨实例行为均保留。
- `backend/internal/repository/scheduled_test_actions_repo.go` 将 SQL 新增的延迟/状态两列与 Scan 对齐，保留本项目显式关闭 rows 的错误处理；人工评审不能覆盖耗时阈值失败，旧轮次和恢复状态栅栏继续生效。
- `backend/internal/service/account.go` 同时保留请求局部的质量优先级/并发字段与本项目仍生效的 429 重试语义，不采用第二上游将该兼容字段描述为退役的注释。
- `backend/internal/service/antigravity_gateway_retry.go` 将后台检测发送统一放入质量预算准入后，禁止合并片段造成先发送一次再执行带预算发送；检测不嵌套客户 429 重试，保留账号保护的有效并发和代理路径。客户请求继续经过本项目 `doAccountHTTPUpstream`，保留按账号的同号 429 重试预算、正文重放和最终错误处理。`antigravity_quality_budget_test.go` 增加预算拒绝时零发送、成功/429 各一次发送和一次用量结算、普通客户重试的回归。
- `frontend/src/views/admin/AccountsView.vue` 同时保留平台常量和新增分组标签导入，平台/状态筛选记忆、选择清理、分页与分组切换兼容；没有以任一侧整个文件覆盖另一侧功能。

完整前端回归发现并修复三份测试夹具：`ChannelMonitorView.duplicate.spec.ts` 与 `ChannelMonitorView.checkModeBadge.spec.ts` 为新增质量总览链接提供 RouterLinkStub，保留复制、错误处理和检测模式断言，并断言质量入口目标；`TestManagementView.spec.ts` 补充总耗时翻译并将完成态断言更新为 130.123 秒，仍验证运行中计时与完成后停表。三文件的 42 项专项重跑全部通过。

### 累计功能、权限与数据库

主上游累计的 Gemini 显式缓存及存储计费/预留、Vertex 认证/模型目录/配额、Argon/Haiku、思考摘要、Responses 时间戳、Web Search、工作区隔离、支付主动确认、Stripe 快照及退款保护、断流用量回收、模型限流写时复制与调度快照、普通生图门禁和账号筛选记忆继续保留。

第二上游累计的平台统计/模型同步、主动质量保护/恢复、时段/顺序/退避/用量、排除账号/移组撤销/输出上限、QQ 绑定/邀请/转账/活动/群上下文/自主聊天/报价/健康通知/成长周期奖励/排行及历史补领、GPT 直充、渠道健康卡片和不可变镜像更新继续保留。新增质量管理 API 位于既有管理员认证、审计与合规组内；被动质量不清除人工停止及其他策略限制，代理池共享总上限，预算账本事务预占、幂等结算并按原始日期归属，缺失用量不当作零消耗，历史回放只读。供应商只是管理员定义的质量检测聚合，不是共享账号池。

QQ 新增工具严格限制每轮一个图片操作，图片编辑只能选择本次输入的已验证原图，群/应用隔离与引用有效期保持；图片另行校验功能开关和额度，生成/编辑均为 `n=1`，不属于退役批量生图。处理进度不进入对话历史且不重复消耗发送序号。本项目 Codex 采票/身份保护、普通账号代理池、429 策略、独立价卡、缓存计费与转账授权/事务不变量均保留。

逐字节复核发布基准的 322 份 SQL 和 `backend/internal/repository/migrations_runner.go`，共 323 个历史兼容文件均未改变，包含批量迁移及校验和兼容条目。新增 291–295 迁移完整保留，分别支持被动保护、QQ 图片引用、质量总览、预算/供应商/频率与账号时间窗口索引；没有删除历史表、记录或冻结余额。此前累计的 269 迁移仍只清理旧账号专属采票代理，保留本项目仍使用的票据、cookie、开关和全局采票代理。

### 本轮明确排除位置

本轮核对两个上游全部存活路径：主上游缺失的 65 个路径均为批量生图专属实现，第二上游额外缺失的两个路径均为共享账号池退役实现；未发现其他第二上游功能文件被排除。以下专属文件继续不存在，混合文件只排除所述退役依赖。普通账号池、代理池、只读账号快照、普通生图、异步单图任务和 QQ 群上下文均保留。

共享账号池：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

批量生图：
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`
- `backend/cmd/server/wire_gen.go`：只排除 `batchImageCleanupService` / `batchImageWorkerRuntime` 注入与清理依赖。

路由、导航、配置、分组权限、计费和其余 ORM 未恢复批量运行时实现；共享池 DTO 字段未恢复。历史 SQL 的保留不表示退役功能被重新启用。

### 累计窗口仍存在的边界

1. `backend/internal/payment/provider/easypay.go` 的签名字段白名单拒绝非标准附加回调字段；此类支付渠道需要标准回调或主动查询/对账恢复到账。不能为兼容扩展字段重新放宽签名校验。
2. `backend/internal/service/image_storage.go` 使用环境代理下载时，本地 DNS 预检不能约束代理最终连接的目标；若代理允许私网目标，代理侧 SSRF 风险仍存在。
3. `backend/internal/sourceupdater/updater.go` 失败回滚只恢复镜像，不回退已执行的数据库迁移；需要升级前备份和新旧数据库模式兼容。镜像恢复不是数据库恢复。

### 本阶段验证

- 服务层专项 944 个测试函数、2461 项测试及子用例全部通过，包含新增 Antigravity 预算/重试回归、质量保护/能力/预算、累计缓存计费、支付、定时检测和更新服务边界。另行运行本轮主上游 Grok Fast 的三项计费/价卡回归，全部通过。
- QQ 无监听依赖的 63 个函数、202 项测试及子用例通过；仓储定时保护/SQL 扫描、管理端质量接口与最小清理依赖专项通过。支付回调签名/重放防护/有限金额、宿主机更新器和发布清单测试通过。
- 后端生产构建与服务/仓储/管理 handler/QQ/命令包的 unit 标签 go vet 通过。仓储、QQ 和迁移的 integration 标签编译通过，不代表执行了真实数据库集成测试。
- 上游同步自动化 101 项（99 通过、2 条件跳过）、发布工具 13 项和 actionlint 通过。两类功能排除、源码真实冲突标记、累计空白与 323 个历史兼容文件检查通过。
- 后端使用缓存 Go 1.27.1 和 `/tmp` 隔离 modfile，缺失的五项 golang.org/x 模块只映射到缓存版本，仓库 Go 1.27.3 与依赖清单未改。代理池/Redis 快照测试在禁止监听端口时不能执行，随后可运行的 SQL/handler 专项重跑通过；仓库没有禁用或删除这些测试。首次并行服务编译被资源限制终止，降低并发后上述完整专项重跑通过。正式工具链、真实数据库集成及在线漏洞检查仍须由外层运行，这些不是产品风险。
- 全范围 golangci-lint 在隔离模块目录的包加载阶段达到三分钟上限，未计为通过；不将验证资源限制记为代码风险。保留外层正式全范围 lint/gosec 与漏洞扫描职责。QQ 包按仓库默认含测试配置重跑 golangci-lint（含 gosec），结果为 `0 issues`；仅生产代码模式的 unused 提示来自测试辅助入口，已确认实际被测试使用，保持该入口。
- 前端冻结锁文件离线安装、类型检查、完整 ESLint、修复后的三份测试文件 ESLint、i18n 5 项及生产构建通过。首次构建与多个后端编译并行时被资源限制终止；降低并发后的生产构建完成，保留既有分块大小警告，未改动依赖或降低构建要求。
- 前端完整套件最初发现三份测试文件的 9 项夹具兼容失败：两份监控测试缺少新增导航的 RouterLink，检测耗时断言仍使用旧毫秒展示。保留原行为断言并补齐路由桩及秒级总耗时后，42 项专项通过；完整重跑最终为 422 个文件、3438 项测试全部通过。
- 最终重新检查功能排除、真实冲突标记、累计差异空白、真实索引及全部 stage 1/2/3 条目，均通过；决策 JSON 按指定完整 schema 校验通过。真实索引的 UU 状态有意保留，供外层临时索引检查及后续暂存。

## 2026-10-22 最终双上游兼容审查

本阶段开始时，外层已经完成两次合并：候选 `fda9fd7ef` 的第一父提交为主上游合并 `5dff501ed`，`upstream/main=dba770d56` 和 `overdraft/sub2api-custom=5f988ae20` 均为候选祖先，项目基线为 `origin/main=b43ebea1c`。工作树起始干净，真实索引没有未合并条目；上一阶段所述的 8 个文件、10 处冲突及 stage 1/2/3 保留状态属于当时记录，不能当作本阶段仍有冲突。本阶段不抓取、不暂存、不提交、不推送、不打标签、不发布、不重启服务，不修改真实 Git 索引。

累计窗口仍从实际发布基准 `v2026.10.13`（`13e903e4210bc9254a1cf6ba1d1f8d73d1e3a166`）开始，覆盖主上游 85 个、第二上游独有 62 个非合并提交，共 147 个。起始候选相对发布树为 817 个文件、78936 行新增、4009 行删除；本轮主上游只有 4 个实际改动路径，第二上游新增 3 个提交、165 个路径，但最终审查同时覆盖此前已经合入且尚未发布的更新。

重新检查两上游的全部存活路径：主上游只有 65 个批量生图专属路径在候选中缺失，第二上游仅另缺少 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go` 两个共享账号池专属路径，没有其他第二上游功能文件被排除。前节的 65 个批量生图专属路径与 `backend/cmd/server/wire_gen.go` 中退役服务注入/清理依赖继续明确排除；混合用途文件的非退役实现保留。功能排除检查通过。

再次逐字节比对发布树中的 322 份 SQL 与 `backend/internal/repository/migrations_runner.go`，323 个历史兼容文件均未改变，包括批量生图的历史迁移及校验和兼容记录；没有删除历史表、记录或冻结余额。新增 291–295 迁移保留，普通账号/代理池、普通生图、异步单图任务继续存在。

### 三方复核与通用安全修复

按两次合并各自的父提交和共同祖先逐文件重算：主上游的 5 个增量路径均与自动融合内容一致，其中 Go 镜像对齐已在本项目基线中，只有 4 个路径形成实际差异。第二上游 165 个增量路径中，156 个与自动融合内容逐字节一致，8 个原冲突文件逐段复核，另一个检测管理测试文件适配秒级耗时。版本、依赖注入、代理池测试、保护状态 SQL 扫描、账号质量字段、Antigravity 检测预算/客户重试、账号筛选与分组标签均保留双侧语义；没有使用整文件 ours/theirs 代替融合。

最终全树核对发现，第二上游早期 `ec34b96d9` 共享池安全提交中的两项通用安全修改未进入候选。它们同时服务普通代理和渠道监控，不属于共享账号池专属实现，本阶段补回：

- `backend/internal/pkg/proxyurl/parse.go` / `parse_test.go`：恢复 `Redact` 及上游三项回归，去除代理用户名、密码、路径、查询和片段；无效输入返回固定占位。额外修复 `Parse` 的 `%v` 仍回显 `url.Error` 原始地址、以及缺失 host 时仍暴露用户名/查询字段的问题，失败时返回不含输入的错误，并覆盖畸形 host、转义、端口和缺失 host。
- `backend/internal/repository/http_upstream.go`：恢复 TLS 指纹请求、建池和 HTTP/2 回退日志的 URL 脱敏；复用、淘汰和创建日志不再输出内含凭据的 `cache_key`。保留真实连接凭据、连接池行为、本项目账号健康观测、Codex 采票不复用连接及配置重试。新增 `http_upstream_proxy_log_test.go` 从真实日志出口覆盖创建、复用、淘汰、请求及回退，并验证连接配置中的凭据没有被改写。
- `backend/internal/service/gemini_oauth_service.go`：恢复 Gemini OAuth 代理日志脱敏，OAuth、授权状态校验与代理连接保持原样。
- `backend/internal/service/channel_monitor_ssrf.go`：恢复通用 `ip.IsMulticast()` 拒绝，覆盖 IPv4、IPv4 映射 IPv6 及非链路本地 IPv6 组播。新增 `channel_monitor_ssrf_test.go` 验证主机预检和实际拨号入口拒绝这些目标，公网单播地址继续允许。

函数级差异核对中的其余缺项为已退役批量生图 ORM 的 `RoutedGroupID` 方法，以及第二上游 `93f9f788a` 明确删除的未使用 Antigravity 提取辅助函数；不是其他功能遗漏。两上游路由差集仅为十个 `/images/batches` 路由；因此本阶段还明确核对并排除 `backend/internal/server/routes/gateway.go` 的批量入口及 `backend/ent/mutation.go` 的批量模型方法，普通图片路由与普通实体方法保留。

### 累计行为与剩余边界

主上游累计的 Gemini 显式缓存/存储计费及额度预留、Vertex 认证/模型/配额、Argon/Haiku、思考摘要、Responses 时间戳、Web Search、工作区隔离、支付主动确认、退款保护、断流计费回收和调度性能修复完整保留。第二上游的账号平台统计/模型同步、主动与被动质量保护、检测时段/顺序/退避/预算/能力题库/供应商聚合/回放、账号排除/移组撤销/输出上限、QQ 绑定/邀请/转账/群上下文/自主聊天/成长奖励/排行补领、GPT 直充、渠道健康卡片、账号分组标签、普通单图生成/编辑和不可变镜像更新继续保留；本项目 Codex 采票/身份隔离、普通代理池、429 重试、独立价卡及转账事务/权限加固均保留。

质量管理入口位于既有管理员认证、审计与合规组内；被动质量限制独立叠加，不清除人工停用或其他策略，普通代理池共享质量总并发上限。后台检测先预占预算再发送，客户请求不消耗检测预算；账本事务和幂等结算保留原始日期，缺失用量保留预占，历史回放只读。QQ 图片工具每轮只允许一次操作且 `n=1`，编辑只能选择本次已验证原图，引用按应用/群隔离且有有效期，图片另做功能开关和额度校验。供应商聚合和群上下文不是共享账号池。

仍存在前节记录的三项具体边界：EasyPay 签名白名单拒绝非标准附加回调字段（需标准回调或主动查询/对账恢复）；环境代理图片下载的 DNS 预检不能约束代理最终目的地址（代理侧仍需限制私网）；宿主机镜像回滚不恢复已执行迁移（需备份及新旧模式兼容）。本阶段已修复的日志凭据泄露和组播缺口不再列为剩余风险，工具链/沙箱/远程工作流状态不列为合并风险。

### 最终验证

- 修复后的代理 URL 解析/脱敏、真实 HTTP 日志出口、组播主机和拨号阻断回归通过；HTTP 连接池完整 `TestHTTPUpstreamSuite` 通过。服务层 948 个测试函数的专项选择集复验通过，包含既有 944 个函数、Grok Fast 三项计费回归和新增组播回归；Gemini OAuth 状态校验继续通过。QQ 专项本阶段也已通过。
- 修改包的 unit 标签 `go vet`、后端构建和集成标签下仓储/QQ/迁移编译检查通过；`proxyurl` 包 golangci-lint（含 gosec）为 `0 issues`。只把集成编译记录为编译，不冒充真实数据库执行。
- 前端本阶段 9 个文件、100 项专项通过，涵盖账号分组/筛选、质量管理与上一阶段三份修复夹具；前端源文件没有改动。前一阶段的完整 422 文件/3438 项测试、类型检查、ESLint、i18n 和生产构建记录继续适用于未改动的前端。
- 同步自动化 101 项（99 通过、2 条件跳过）、发布工具 13 项、工作流 actionlint、功能排除、真实冲突标记及累计差异空白检查通过。邮件测试夹具中的等号标题是测试数据，不是冲突标记。
- 后端复验沿用缓存 Go 1.27.1 和 `/tmp` 隔离 modfile；仓库 Go 1.27.3、依赖清单和全量验证要求未变。正式工具链全量单元/数据库集成、全范围 lint 和在线漏洞检查由外层执行，本阶段没有把这些未执行的检查记为通过。
- 真实索引校验和、两上游与项目分支引用均保持起始状态；没有执行暂存或其他 Git 写操作。当前只有上述安全修复、两份新增回归文件及本节审查记录待外层检查。服务版本仍为 `2026.10.13`，第二上游标识仍为 `v0.2.17-custom.28`，本阶段没有发布新版本。


## 2026-10-23 主上游冲突审查

本阶段只解决外层已启动的主上游合并：项目基线 `origin/main=e13061f1f`，`MERGE_HEAD=upstream/main=5c185c5c5`，共同祖先 `dba770d56`。发布累计基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）；该基准到合并前 HEAD 只有 `e13061f1f` 版本同步，没有其他已合并未发布的功能更新。本阶段不抓取、不暂存、不提交、不推送、不打标签、不发布、不重启服务，真实索引的四组 stage 1/2/3 留给外层检查。

主上游新增四个非合并提交，覆盖 23 个路径：Codex 出站默认身份改为 `codex_cli_rs`、旧 TUI 配置配对归一化、空内容 SSE 安全重试、请求级过载 Retry-After/Retry-After-Ms 及响应体退避提示、DOMPurify 3.4.17 安全更新、赞助信息及上游版本同步。所有功能变更保留；DOMPurify 和 follow-redirects 安全约束已在本项目基线中，合并后继续保持，锁文件不降级、不重复键。

第二上游已合入的基线为 `5f988ae20`（`v0.2.17-custom.28`），其主动/被动质量保护、检测预算/供应商/回放、普通账号及代理池、分组标签、QQ 绑定/邀请/转账/奖励/排行、普通单图生成编辑、GPT 直充、渠道监控和镜像更新均未被本阶段删除。已阅读最新 `c2acfcd79`、`c2dfc8a0c` 的提交记录及增量，涉及质量管理与缓存统计、QQ 控制/通知、API key 摘要存储与模型级质量控制；它们尚不属于当前主上游合并的父提交，由外层后续第二上游阶段完整合并，不能把后续增量声称为本阶段已完成。新出现的批量图片面板测试等仍须遵循同一排除规则。

### 文本与语义冲突

- `backend/cmd/server/VERSION` 保留本项目 `2026.10.23`；`frontend/package.json` 保留现有依赖、脚本、安全约束，去除冲突块中重复的 follow-redirects 覆写。
- `backend/internal/service/settings_view.go` 保留本项目完整字段，包括网关错误重试、流超时/首输出超时、粘性逃逸、平台开关、Codex 采票和代理设置，同时合入主上游 CLI 身份说明；双方字段逐项核对，没有整文件替换。
- `backend/internal/service/openai_gateway_upstream_errors.go` 同时保留账户计费失败切号与主上游请求级退避。计费、413 和账户访问状态优先于响应中的过载文字，仍返回对应安全客户端消息，不泄露供应商余额，也不重新启用同账号重试。
- 同文件进一步修复自动融合的语义缺口：本项目 OAuth 429 重试窗口不再覆盖上游从毫秒头或响应体读取的过载退避；合并两个最小等待要求，并限制在原截止时间内。不可同账号重试的账户错误不挂上该等待时间或截止时间。
- `backend/internal/service/openai_capacity_shed_test.go` 新增混合错误优先级与 OAuth 退避/截止时间回归，保留全部主上游新增用例及本项目原有测试。默认 CLI 身份变化不影响入站官方 TUI 识别、账号命名空间隔离、管理员版本覆写及关闭强制统一后的回退语义；有实际输出或工具完成后仍禁止重放。

### 排除与兼容核对

按主上游及已合入第二上游的全部存活路径核对，候选缺少的主上游路径恰为前节逐条列出的 65 个批量生图专属路径，第二上游仅额外缺少 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go`；没有其他第二上游功能路径被排除。这些专属路径继续明确排除，批量路由、导航、配置、计费、分组权限与 ORM 未恢复；普通生图及异步单图任务保留。 另逐项复核 `backend/cmd/server/wire_gen.go` 的批量服务注入/清理依赖、`backend/internal/server/routes/gateway.go` 的 `/images/batches` 路由以及 `backend/ent/mutation.go` 的批量实体方法，三处退役代码继续明确排除，其他实现保留。

发布基准中的 354 份历史 SQL 及 `backend/internal/repository/migrations_runner.go` 共 355 份兼容文件逐字节未变，包含全部批量生图历史迁移及校验和条目。没有新增数据库迁移，也没有删除历史表、记录或冻结余额。功能排除检查通过。


### 本阶段验证

- 服务层 284 个测试函数、591 项测试及子用例全部通过，包含新增账户错误优先级和 OAuth 退避/截止时间回归，以及身份、版本同步、普通图片计费、Messages/Alpha Search、流式输出边界与既有 429 策略。OpenAI 包完整测试、handler 重试专项通过。
- 前端冻结锁文件离线安装、类型检查、完整 ESLint、国际化 5 项和生产构建通过；仅保留原有 Browserslist 与分块大小提示，没有改动依赖或降低构建标准。同步验证回归 12 项通过，决策 JSON 已按指定完整 schema 校验。
- 后端验证使用缓存 Go 1.27.1 和 `/tmp` 隔离 modfile，五项 golang.org/x 模块映射到已有缓存版本；仓库要求的 Go 1.27.3 与依赖清单未改。首次服务测试在监听端口用例处被沙箱阻止，随后重跑不依赖监听的完整专项选择集；12 个需要监听端口的函数保留在仓库，未计为通过。正式工具链、全量单元及真实数据库集成验证由外层完成，不将环境限制记为合并风险。

- 后端构建及 OpenAI 包/服务包的 unit 标签 go vet 通过。最终复核真实索引校验和、全部 stage 1/2/3 和仓库引用均未改变；真实冲突标记为零，累计空白、排除规则及 355 份历史兼容文件检查通过。本阶段未发现未解决的合并风险，决策为 `resolved`，`risks` 为空数组；当前阶段没有发布新版本。


## 2026-10-23 第二上游文本与语义冲突审查

本阶段基于外层已经启动的第二上游合并：`HEAD=78d84c000`、`MERGE_HEAD=overdraft/sub2api-custom=c2dfc8a0c`，项目基线 `origin/main=e13061f1f`；`upstream/main=5c185c5c5` 已包含在 HEAD 中。发布累计基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）。累计窗口包括上一阶段已合入但尚未发布的主上游四个非合并提交、本轮第二上游两个非合并提交及本项目版本同步；不能只按本轮第二上游统计。本阶段仅修改工作树，保留真实索引的全部 stage 1/2/3，供外层复核。

### 累计变化与保留功能

- 主上游：Codex 默认 CLI 出站身份、旧 TUI 配对归一化、空内容 SSE 安全重试、Retry-After/Retry-After-Ms 与响应体退避、DOMPurify 3.4.17、安全依赖约束及赞助更新继续保留；上一阶段的计费错误优先级及 OAuth 重试截止时间修复未被覆盖。
- 第二上游 `58959f3c4→c2dfc8a0c` 涉及 283 个增量路径。保留质量管理简化、独立可用性/延迟/缓存证据、模型级状态/试探/恢复、缓存新会话分配与健康池兜底、渠道统计与错误详情、按有效输入计算缓存命中率及旧聚合数据未知值语义。
- 保留 API Key 摘要存储、列表掩码、创建/重置时一次性展示、二次验证、限流、幂等响应去密钥、轮换后凭据校验和缓存失效；普通网关仍要求真实密钥。
- 保留 QQ 管理概览、分区配置/CAS、活动预览、群策略、管理员/成员状态、禁言与审核记录、转账回执、排行奖励事务通知、成员隔离上下文和图片意图复核。普通单图生成/编辑与异步单图任务继续支持；图片工具每轮一次且没有恢复批量队列。
- 本项目既有风险路由、采票指纹/身份隔离、网关健康观测、代理池、计费恢复、权限及账号/分组筛选保持；供应商聚合和正常账号/代理池不属于共享账号池。

### 冲突处理

逐段解决 16 个文件（14 个内容冲突、2 个删除/修改冲突）：服务版本保留 `2026.10.23`，第二上游标识保留 `v0.2.17-custom.30`；依赖安全下限不降级。账号页去除重复平台常量导入，检测耗时测试保留秒级语义并对齐文案，KeysView 同时保留两个请求取消及一次性密钥/二次验证清理，其测试同时保留用量和密钥槽。

`transfer.go` 将回执插入与余额、令牌删除放在同一事务，保留当前绑定/邮箱校验、固定锁顺序、精确小数和锁等待后的实时时效检查；回执写入或令牌有效性失败均回滚。新增回执失败回归，修正新集成测试缺少真实绑定和邮箱的夹具。新迁移 `299_qq_bot_transfer_history.sql` 的 `net_amount` 允许零值，与现有允许 100% 手续费及非负到账金额的契约一致，同时保持金额恒等式和禁止负值；新增集成断言覆盖零到账回执及余额守恒。这是未发布的新迁移，未修改任何已发布 SQL。

请求详情集成测试同时保留摘要密钥和本项目清理回调。Anthropic 转发保留统一 SSE 错误/部分用量处理，再合入入口缓存采集；Gemini 在首次写出前记录完成标识，保留写入失败/断流计费，并仅发送一次 message_start。OpenAI 转发及 WebSocket 同时保留本项目诊断、指纹租约、下游缓冲和第二上游最终线路缓存证据；调度文件同时保留风险定向选路和缓存降权后的可用账号兜底。

### 本轮排除位置

- 删除重新出现的 `frontend/src/api/batchImage.ts`、`frontend/src/views/user/BatchImageGuideView.vue` 和新增 `frontend/src/api/__tests__/batchImage.panel.spec.ts`。
- 移除 `backend/internal/server/routes/user.go` 的 `/key-image-batches/:key_id` 路由及专属参数，恢复 `backend/internal/server/router.go` 的普通用户路由注入。
- 删除仅服务该批量面板的 `backend/internal/server/middleware/panel_api_key_auth.go`、`panel_api_key_auth_test.go`；移除 `api_key_auth.go` 中该路径专属的状态码和跳过计费条件，保留普通网关鉴权及普通异步单图查询。
- 从混合用途文件 `backend/internal/service/api_key_secret.go`、`backend/internal/repository/api_key_repo.go` 和 `api_key_secret_test.go` 移除仅用于批量面板的按 ID 认证入口/断言；摘要、轮换、所属用户校验、真实密钥鉴权及通用最小字段查询保留。
- 扩展 `.github/upstream-exclusions.json` 和回归测试，禁止通过 `/key-image-batches` 别名恢复该功能。
- 对两上游完整路径清单复核：主上游缺失的 65 个文件均为既有批量生图专属实现；第二上游额外缺失三个本轮新增的批量专属文件及两个共享账号池专属迁移/测试，无其他功能文件被排除。前文 65 个批量专属路径继续明确排除；`wire_gen.go` 的批量服务清理、`routes/gateway.go` 的批量路由、`ent/mutation.go` 的批量方法亦继续排除，其他实现保留。
- 共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go` 继续排除。没有恢复共享账号池 UI、调度、权限、计费或 ORM，也没有删除历史表或冻结余额。

发布基准中的 354 份 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 份历史兼容文件逐字节一致；新增 296–304 共九份非退役功能迁移保留。

### 剩余部署兼容边界

`300_api_key_digest_only.sql` 不可逆地将明文凭据转换成摘要，旧二进制不能继续以明文查询；`303_passive_quality_model_states.sql` 改变质量状态/租约的唯一键，旧进程的冲突目标不再兼容。升级必须协调所有应用实例，不能仅回退镜像来恢复旧版本；需要升级前备份和明确的数据回退方案。已有客户端原始密钥在新版本中继续有效，配额、计费与历史用量保留。该边界是本轮实际数据库兼容风险；工具链、监听权限和远程工作流状态不作为产品风险。

### 验证结果

- 前端首次全套发现自动融合删除了 `EditAccountModal.spec.ts` 中本项目采票测试仍使用的 `flushPromises` 导入，导致六项失败；恢复导入后该文件 90 项通过，完整重跑 433 个文件、3511 项全部通过。类型检查、完整 ESLint 和国际化五项检查通过。
- 后端服务层最终 17876 项测试及子用例通过；QQ、仓储、handler、admin handler、server、中间件和路由专项合计 4232 项通过。上述八组共 22108 项通过、53 项按原条件跳过，无代码失败。转账回执失败/到期回滚新增回归通过，摘要存储/轮换/原密钥失效、模型隔离/缓存兜底、SSE/Gemini/重试/采票兼容均包含在验证中。
- 后端构建、受影响包 unit 标签 go vet、全仓 integration 标签编译通过；集成检查使用 `-exec=true` 只验证编译，不声称已运行真实数据库测试。同步自动化 112 项（110 通过、2 条件跳过）通过，含新增批量面板别名排除回归。
- 后端采用缓存 Go 1.27.1 与 `/tmp` 隔离 modfile，五项 golang.org/x 模块映射到已有缓存版本；仓库 Go 1.27.3 与依赖未修改。先尝试全仓单元检查，收集监听/DNS/子进程工具链限制后，再完整运行不依赖这些条件的受影响包测试；这些条件用例仍保留，未计为通过。服务层额外排除一个依赖真实 DNS 的参数矩阵和三个 Unix socket 插件用例后重跑通过。
- 全范围 golangci-lint（含 gosec）在隔离副本的包加载阶段三分钟超时；govulncheck 和 pnpm audit 因无法访问漏洞服务未完成，不计为通过。没有降低安全规则或添加漏洞例外，正式工具链完整验证及在线审计仍由外层负责；这些验证环境限制不列入 risks。

- 前端生产构建及修复后完整 ESLint 最终通过；仅保留既有 Browserslist 和大分块提示。最终复核真实索引、16 组冲突阶段、所有引用、355 份历史兼容文件均保持起始状态；真实冲突标记、累计空白与功能排除检查通过。当前未提交、未推送、未发布。

## 2026-10-23 最终双上游兼容复核

本阶段从外层已生成的候选 `5a0ee9470` 开始；其父级主上游合并为 `78d84c000`，两上游分别为 `5c185c5c5` 和 `c2dfc8a0c`，项目基线为 `origin/main=e13061f1f`。进入本阶段时工作树干净、没有未合并索引项；上一阶段的 16 组冲突已由外层处理，本阶段不重新构造或改写索引。未执行 fetch、git add、commit、push、tag、发布或服务重启。

累计审查从已发布的 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）到整个候选，进入阶段时共 302 个文件、15501 行增加和 1476 行删除，包含主上游四个及第二上游两个非合并提交，以及本项目版本同步和融合修复。对主上游的 23 个增量路径、第二上游的 283 个增量路径逐文件比对；第二上游有 45 个保留了本地差异的文件，新增代码中未原样保留的部分均对应退役批量面板、项目版本、转账验证夹具或零到账兼容修复，没有按功能规模筛除其他更新。

复核密钥摘要与缓存失效、TOTP 二次验证、普通网关权限与计费、转账余额/回执/令牌事务、模型独立试探租约、缓存降权兜底及风险选路、SSE 中断用量和 WebSocket 指纹租约。保留主上游 Codex CLI 身份、空内容流重试和退避、安全依赖更新；保留第二上游质量管理、缓存统计与证据、密钥一次性展示与轮换、QQ 分区配置和活动预览、群管理、奖励事务通知、转账回执、成员上下文及单图意图复核。

### 最终明确排除位置

- 两上游完整文件清单复核：主上游缺失的 65 个文件均为本文件前文列明的批量专属实现；第二上游缺失 68 个批量专属文件和两个共享账号池专属文件，没有其他缺失路径。
- 继续明确排除 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go`；普通账号池、代理池、QQ 群上下文及通用并发池均保留。
- 批量前端 API、页面和专属测试，以及 `backend/internal/server/middleware/panel_api_key_auth.go`、`panel_api_key_auth_test.go` 继续不存在；`routes/user.go` 不注册 `/key-image-batches`，`router.go` 不注入面板密钥鉴权，`api_key_auth.go` 不保留其权限或计费例外。
- `api_key_secret.go`、`api_key_repo.go` 及仓储密钥测试不含批量面板专用的按 ID 认证入口；`wire_gen.go`、`routes/gateway.go`、`ent/mutation.go` 不含批量依赖、路由或 ORM 方法，混合用途文件的其他实现保留。完整专属路径见本文件前文和本阶段决策的两个排除数组。
- 发布基准的 354 份 SQL 和 `migrations_runner.go` 共 355 份文件逐字节一致；新增 296–304 九份迁移保留，未连接数据库或改动历史数据、冻结余额。普通生图与异步单图任务入口及测试保留。

### 剩余数据库兼容风险

`300_api_key_digest_only.sql` 将明文密钥不可逆地转为摘要，旧应用无法继续按明文认证或写入；`303_passive_quality_model_states.sql` 改变状态和租约唯一键，旧应用的冲突目标不再兼容。这两项来自保留的第二上游功能，需要协调所有实例升级，准备升级前备份及数据回退方案，不能仅回退镜像。历史迁移校验兼容和现有客户端原始密钥有效性不受破坏。

### 最终语义补修和验证

- 发现主上游新增的秒/毫秒退避解析在转成 `time.Duration` 后才限幅，超大合法浮点数会溢出并被忽略，造成退避从预期的八秒变成零。`openai_gateway_upstream_errors.go` 的两个解析函数现于转换前限幅；`openai_capacity_shed_test.go` 新增四个请求头/响应体回归，修复前四项均失败，修复后全部通过。已有八秒上限、正常退避、计费错误优先级和 OAuth 截止时间继续保留。
- 前端全套 433 个测试文件、3511 项测试通过；类型检查、完整 ESLint、国际化五项检查和生产构建通过。
- 后端八组可执行用例合计 22112 项测试及子用例通过，53 项按原条件跳过，其中服务层 17880 项通过；转账、密钥、权限、调度和普通/异步单图回归均保留。沿用上一阶段记录的监听、DNS 和插件进程环境排除清单，没有删除或弱化测试。
- 后端构建、受影响包的 unit 标签 go vet、部署安全检查通过；修复后重新运行同步自动化，112 项检查中 110 项通过、两项条件跳过。全量线上漏洞审计和真实数据库集成不计为本阶段已通过，留给外层完整验证。
- 全仓 integration 标签编译最终通过（`go test -tags=integration -run='^$' -exec=/bin/true ./...`）；该检查仅编译，不声称执行了真实数据库集成测试。
- 后端使用缓存 Go 1.27.1 和 `/tmp` 隔离 modfile（沿用五项缓存模块映射），仓库 Go 1.27.3 与依赖清单保持原样。没有修改安全规则或漏洞例外。
- 再次确认 355 份历史兼容文件逐字节不变、真实冲突标记为零、累计空白及排除规则检查通过；真实索引、冲突阶段和仓库引用与进入本阶段时一致。本阶段只留下两个 Go 文件和本审查文档的未暂存修改。

## 2026-10-24 主上游文本与语义冲突审查

本阶段处理外层已启动的主上游合并：`HEAD=origin/main=82080b8e2`，`MERGE_HEAD=upstream/main=37067e8e3`。发布累计基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）；审查同时覆盖该基准至 HEAD 的全部未发布变化和本轮 92 个主上游增量路径。累计窗口包含五个主上游、两个已合入第二上游的不同非合并提交，以及本项目融合修复。仅修改工作树；没有 fetch、暂存、提交、推送、打标、发布或重启服务，真实索引 stage 1/2/3 留给外层检查。

第二上游已合入点仍为 `c2dfc8a0c`。已阅读其后至当前 `overdraft/sub2api-custom=af7a290ec` 的提交记录和差异，包括分组质量目标/预算/兜底、断连失败证据、QQ 垃圾信息举报与成员选择。这些新增变化属于外层后续第二上游合并阶段，不是本阶段的产品排除，也不宣称已经合入本候选。

### 累计变化与保留功能

- 本轮主上游加入按操作、账号类型、平台和分组授权的管理员 API 密钥，含摘要存储、到期/IP 限制、轮换、二次验证、路由权限目录、资源投影与脱敏、受限账号写入事务、Codex 导入、代理选择、分组模型接口、设置 UI、双语文案及 `247_scoped_admin_api_keys.sql`。
- 累计主上游 Codex CLI 出站身份、旧身份归一化、空流安全重试、秒/毫秒退避及八秒限幅、DOMPurify 安全更新、赞助和版本同步继续保留；此前本项目计费错误优先级、重试截止时间与溢出修复未被覆盖。
- 已合入第二上游的用户 API Key 摘要存储、一次性展示、轮换与缓存失效、模型级质量状态/试探/恢复、缓存证据/命中率/新会话分配及健康池兜底、渠道统计保留。
- 已合入第二上游 QQ 分区配置/CAS、活动预览、群管理与审核、奖励事务通知、转账回执、成员隔离上下文和单图意图复核保留；本项目 GPT Direct、采票/指纹隔离、风险选路、代理池、权限与计费继续保留。

### 文本融合与语义补修

逐段融合八个冲突文件：`.gitignore` 保留全部项目文档例外、插件/缓存/部署忽略规则并加入新文档；`wire_gen.go` 保留本项目带配置的代理仓储及所有原有服务并注入密钥仓储；`account_handler.go` 在上游公共模型响应 helper 中保留 Antigravity 默认目录和显式模型映射语义；`account_repo.go` 同时保留上游事务范围、本项目多代理原子写入、关联保护、退役字段过滤和指纹种子保护；两个服务结构保留全部本地字段并加入新依赖/代理模式；两个语言入口同时保留 GPT Direct、QQ 和管理员密钥文案。最终复查补回 `.gitignore` 遗漏的原有尾部规则。

- 受限账号事务在账号行锁之前调用 `ScopedAdminLockAccount`，沿用 membership gate → plan → account 锁顺序，避免与现有质量保护写入倒置。不存在账号仍返回既有 NotFound。受限分组变更保留未变关联的优先级和创建时间，并在同一事务内清理离组保护、撤销旧测试轮次和写 outbox；不删除历史事件。
- `custom_account_proxy_selection.go` 的 least_used 统计补入 `account_proxies`，按账号/代理去重并排除软删除账号，保留本项目多代理池占用语义。
- 补充仓储/服务锁顺序与回滚、受限分组保护生命周期、模型目录和凭据不泄露回归；真实数据库夹具补齐账号代理表及现有保护迁移，并覆盖离组被动保护清理和历史留存。usage 响应测试与累计密钥摘要/掩码契约一致，完整管理员也不回显明文用户 API Key。设置页独立测试 stub 新组件，其组件测试仍独立运行。
- 完整服务回归发现既有串行化测试复用了生命周期夹具的 40 毫秒超时：繁忙时第一个执行提前超时重试，被误判为另一个定义并发执行。`scheduled_test_execution_serial_test.go` 单独采用与外层测试上下文一致的三秒预算，仍明确阻塞第一个执行并保留全部串行/跨账号并行断言；生产执行超时与重试行为不变。

### 本轮明确排除与数据库兼容

- 对主上游及已合入第二上游的全部路径复核：主上游缺少 65 个批量生图专属文件，第二上游缺少 68 个批量生图专属文件及两个共享账号池专属文件，均属于本文件已记录的排除范围，没有其他已合入第二上游功能路径被排除。完整路径亦记录在本阶段决策的排除数组。
- 明确排除共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go`；普通多分组账号、代理池、通用并发池及文档中的普通“共享账户”均保留。
- 批量生图 UI/API/worker/queue/计费/配置/测试/文档/生成 ORM 继续排除。混合文件 `backend/cmd/server/wire_gen.go`、`backend/internal/server/routes/gateway.go`、`backend/internal/server/routes/user.go`、`backend/internal/server/router.go`、`backend/internal/server/middleware/api_key_auth.go`、`backend/internal/service/api_key_secret.go`、`backend/internal/repository/api_key_repo.go`、`backend/ent/mutation.go` 中的批量依赖、路由、面板鉴权例外和 ORM 方法均未恢复，其余实现保留。
- 发布基准中的 354 份历史 SQL 和 `backend/internal/repository/migrations_runner.go` 共 355 份兼容文件逐字节一致；累计新增 296–304 九份迁移与本轮管理员密钥迁移保留。没有操作历史数据库、表、记录或冻结余额；普通生图和异步单图任务保留。
- 累计窗口仍有两个明确部署兼容风险：`300_api_key_digest_only.sql` 不可逆转换明文凭据，旧二进制无法继续按明文认证/写入；`303_passive_quality_model_states.sql` 改变状态/租约主键及冲突目标，旧进程不兼容。须协调所有实例升级、提前备份并准备数据回退方案，不能只回退镜像。这是保留功能的升级边界，不是未解决的文本或语义冲突。

### 验证记录

- 前端冻结锁文件离线安装、类型检查、完整 ESLint、国际化五项及生产构建通过；组件隔离修复后再次完整运行 434 个文件、3523 项测试，全部通过。仅保留已有 Browserslist 和大分块提示。
- 最终九个受影响后端包的可执行用例共 22344 项测试及子用例通过、70 项按原条件跳过，无失败；其中服务层 17916 项通过。串行化夹具修复后完整重跑通过，并另外连续重复该测试 50 次通过。权限/脱敏、锁顺序/回滚、代理池计数、质量调度、QQ、普通及异步单图相关用例均保留；需要真实数据库的新增用例只计为编译、未计为执行通过。
- 后端构建、受影响包 unit 标签 go vet、全仓 integration 标签编译通过；集成标签使用 `-run='^$' -exec=/bin/true`，只计为编译验证，不计为真实数据库测试。部署安全检查通过；同步自动化 112 项中 110 通过、两项按原条件跳过。
- 后端使用缓存 Go 1.27.1 和 `/tmp` 隔离 modfile，五项 golang.org/x 模块映射到已有缓存版本；仓库 Go 1.27.3 和依赖清单未修改。先收集全量运行的失败，再以 `/tmp` 清单排除确证依赖端口、真实 DNS 和 Unix socket 的用例，仓库测试未删除或弱化，这些用例不计为通过。
- 全仓 golangci-lint（含 gosec）首先因工具包加载不接受隔离 modfile 失败；转入完整隔离源码副本后，包加载长时间占用资源，已中止，未计为通过。重复编译也出现编译进程被终止，收尾改用低并发；未降低静态检查规则。govulncheck 与 pnpm audit 因无法访问漏洞服务未完成，未计为通过。上述环境限制不列入合并风险，正式工具链完整检查及在线审计由外层执行。
- 真实索引、全部冲突阶段和仓库引用保持不变；355 份历史兼容文件逐字节一致，真实冲突标记为零，累计差异空白与功能排除检查通过；决策已按指定 schema 验证。当前阶段没有发布新版本。

## 2026-10-24 第二上游文本与语义冲突审查

本阶段基于 `origin/main=82080b8e2`、已包含主上游 `37067e8e3` 的 `HEAD=43503820a`，处理 `overdraft/sub2api-custom=af7a290ec` 的进行中合并。第二上游合并基点为 `c2dfc8a0c`，本轮增量涉及 223 个路径，65 个路径与本项目相对共同基点均有变化。发布累计基准仍为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）；审查覆盖两上游累计 13 个不同非合并提交及本项目融合修复，不仅限于本轮六个第二上游提交。此前决策文件属于主上游阶段，本节补全后续第二上游审查。

### 上游变化与保留功能

- 主上游累计管理员 API 密钥按操作/资源授权、摘要存储、IP/到期约束、轮换与二次验证、受限事务写入及其 UI/迁移全部保留。Codex CLI 身份归一化、空流安全重试、退避解析、DOMPurify 安全更新继续保留。
- 第二上游本轮保留分组质量目标、跨公开模型共享的质量流量预算、验证状态、评分兜底、健康供给恢复及预算耗尽后的 API Key 分组回退；“共享缓存预算”是普通分组质量管理，不是退役共享账号池，不予排除。
- 保留客户端断连后已确认的上游失败证据、统一上游错误提示（HTTP/SSE/WS 与异步单图）、原始 Ops 错误和健康分类、QQ 谨慎垃圾信息举报/双重审核/撤回与禁言流程、成员选择和隐私隔离；保留新增 305–307 迁移。
- 累计此前已合入的密钥摘要/一次性展示/轮换、模型级被动质量与缓存证据、渠道统计、QQ 奖励/转账通知、群管理与成员上下文均保留；本项目风险选路、利润控制、采票代理脱敏、平台开关、流式超时、多代理池和普通/异步单图不被替换。

### 冲突融合与语义修复

- 逐段处理 14 个文件中的 19 个文本冲突块，并移除三个 modify/delete 冲突留下的退役运行时文件；真实索引的全部 17 组未合并项保持原样，供外层核对 stage 1/2/3。没有执行 fetch、git add、commit、push、打标签、发布或重启服务。
- 设置读取、写入、DTO、审计、前端与契约测试同时保留 `upstream_error_message` 和本项目网关策略、导航权限、采票开关/代理掩码；部分更新不覆盖省略字段。服务版本保持 `2026.10.23`，`FORK_VERSION=v0.2.18-custom.2`。
- 根别名及 Codex 直连中间件保留原有 retry → endpoint normalization 顺序，在 Ops 之前加入错误展示策略；原始错误仍用于重试、计费和日志。普通生图与异步单图端点继续保留，用户批量路由不恢复。
- 调度同时保留风险指定账号/平台和新质量评分兜底。回归复现风险指定账号的质量预算拒绝被旧抢槽路径吞掉并转为等待计划，现明确返回预算错误；不能绕到其他账号。上游退避仅在最终分类确认为请求级容量不足后设置，避免覆盖计费/载荷过大/权限失败优先级；八秒限幅、浮点溢出保护与 OAuth 重试截止时间均保留。
- WS 透传同时保留输出互斥、已提交回合的用量收集、容量重试包装和第二上游错误展示；Ops 使用原始 provider payload，客户端只收到展示副本。HTTP bridge 保留已发送的两帧协议顺序，并采用新上游错误提示。
- 新增回归复现本项目 WS 客户端会话上下文脱离取消后会继续处理质量兜底请求，且可能丢失租约失效原因。现按实时租约状态响应取消，覆盖首轮和后续轮次进入兜底、租约失效及客户端断连；普通请求保留原有有界用量收集。回归不依赖真实网络监听。
- 全量服务回归发现本项目旧 `The service is busy` 客户端文案断言与第二上游统一错误展示冲突；更新断言，继续验证已输出后不切换账号、唯一失败终态、可重试代码及内部错误保留原文，未放宽这些不变量。

### 排除与数据库兼容

本轮实际删除 `backend/internal/handler/batch_image_handler.go`、`backend/internal/service/batch_image_download.go`、`backend/internal/service/batch_image_public.go`，以及自动合入的 `backend/internal/handler/batch_image_error_message_test.go`、`backend/internal/service/batch_image_error_message_test.go`。`backend/internal/server/routes/user.go` 不恢复 `/key-image-batches/:key_id`。其余批量 UI、配置、分组计费、worker/queue、ORM 及面板批量鉴权仍排除；混合用途文件保留其他功能。本轮完整决策记录 78 个明确排除的批量路径（70 个专属文件和八个混合用途文件）。

共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go` 继续明确排除，不执行其中的资源退役 SQL。逐一比对两上游树，候选缺失路径均属于上述两类排除，没有其他第二上游功能路径被删除。

发布基准的 354 份历史 SQL 和 `backend/internal/repository/migrations_runner.go` 共 355 份文件逐字节一致；保留累计新增的 247、296–307 迁移。未连接或修改历史数据库、记录、表及冻结余额。

累计窗口仍有两个数据库部署兼容风险：`300_api_key_digest_only.sql` 将明文密钥不可逆转为摘要，旧二进制不再兼容其认证/写入；`303_passive_quality_model_states.sql` 改变状态与租约主键及冲突目标，旧进程不兼容。须协调实例升级、提前备份并准备数据回退方案，不能仅回退镜像。这些是保留功能的升级边界，不是未解决的合并冲突。

### 验证记录

- 最终完整重跑 14 个累计受影响后端包的可执行用例，23746 项测试及子用例通过、70 项按原条件跳过，无失败；其中服务层 18304 项通过。网络监听、真实 DNS 和插件进程依赖用例按 `/tmp` 清单排除，原仓库测试保留，未计为通过。
- 首轮回归确证风险指定账号预算拒绝被吞掉，以及 WS 兜底上下文取消失效/原因丢失；修复后 31 项针对性回归全部通过，覆盖首轮/后续轮次、租约失效/断连、普通用量收集、容量退避限幅/优先级和客户端展示/内部原文分离。随后再次全量重跑上述 14 个包通过。
- 前端完整 439 个文件、3598 项测试通过；类型检查、完整 ESLint、国际化五项检查及生产构建通过。后端最终修改后再次执行类型检查与 lint，通过。保留既有 Browserslist 和大分块提示。
- 同步自动化 112 项中 110 通过、两项按原条件跳过；部署安全检查通过。自动化测试内使用隔离临时仓库/模拟工作流，不操作工作仓库远端或真实发布。
- Go 使用缓存 1.27.1 和 `/tmp` 隔离 modfile，沿用已验证的五项缓存模块映射；仓库声明的 1.27.3 和依赖清单未修改。真实数据库集成、完整 golangci-lint 及在线漏洞审计不计为本阶段已通过；这些验证边界不列作产品合并风险。
- 最后一次完整重验的后端构建、全仓 unit 标签编译、全仓 integration 标签编译及受影响包 go vet 均通过。`-run='^$' -exec=/bin/true` 的标签检查仅计为编译验证，不计为真实数据库集成执行。
- 最终确认真实索引、17 组冲突阶段和引用均与进入本阶段时一致；355 份历史兼容文件逐字节不变，真实冲突标记为零，累计空白与排除检查通过；决策按指定 schema 校验。当前阶段没有发布新版本。


## 2026-10-24 最终双上游兼容审查

最终审查入口为 `HEAD=2c2621c90`，项目基准为 `origin/main=82080b8e2`，两个上游为 `upstream/main=37067e8e3` 和 `overdraft/sub2api-custom=af7a290ec`；两上游均已是候选的祖先。发布累计基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`），累计覆盖 13 个不同非合并上游提交及本项目融合修复，包含前一轮已合并但未发布的更新；入口候选涉及 527 个变更路径，加上本次回归补修后为 528 个。本阶段开始时工作树干净、索引无未合并项；前两阶段的冲突已由外层完成合并，本阶段没有操作真实索引、仓库引用或远端。

### 保留范围与最终语义补修

- 保留主上游管理员密钥操作/资源授权、摘要、IP/到期限制、二次验证、事务锁顺序与关联保护，Codex 身份与空流重试、容量退避、DOMPurify 安全更新；保留本项目风险选路、利润/计费保护、采票指纹、代理池、网关策略与原始 Ops 错误。
- 保留第二上游整个累计窗口中的密钥一次性展示/轮换/摘要存储、模型级质量与缓存证据、渠道统计、分组质量目标/预算/评分兜底/健康恢复、预算耗尽后的普通 API Key 分组回退、断连确证失败、统一错误展示，以及 QQ 配置分区、活动预览、群管理、双重垃圾举报审核、成员选择/上下文隔离、奖励与转账通知。共享缓存预算不属于退役共享账号池。
- 最终回归复现风险指定账号/分组请求在主组质量预算耗尽后，被通用调度器切换到 API Key 备用组和另一个账号，同时将计费组与倍率改为备用组；旧调度、非批量负载调度和高级调度的六个用例修复前全部失败。根因是 `openai_account_scheduler.go` 的实际主入口未应用风险目标，而 `api_key_group_fallback.go` 没有区分显式风控路由。
- 现于统一调度入口应用风险分组和平台，指定账号走现有能力、利润、隐私、额度及实时准入校验，明确绕过可更换账号的通用质量恢复；同时禁止显式风险路由进入 API Key 分组回退。指定账号的增量响应必须属于相同凭据，未知或不同持有者拒绝；正常可回放请求的原有调度不变。新增回归覆盖三种调度模式、正常风险选路、质量拒绝、其他账号恢复诱因、原计费组/倍率与响应所有权。普通请求仍保留第二上游新增的预算耗尽分组回退。

### 排除与累计数据库兼容

- 比对两上游完整文件树：主上游缺少 65 个批量专属文件，第二上游缺少 70 个批量专属文件和两个共享账号池专属文件；没有其他上游文件缺失。所有排除均沿用前两阶段决策，本阶段没有再次删除文件。
- 共享账号池继续明确排除 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go`。普通账号池、多代理池、通用并发池及质量预算保持支持。
- 批量专属 UI/API/队列/worker/计费/配置/测试/文档/生成 ORM 继续排除；明确核对八个混合文件 `backend/cmd/server/wire_gen.go`、`backend/internal/server/routes/gateway.go`、`backend/internal/server/routes/user.go`、`backend/internal/server/router.go`、`backend/internal/server/middleware/api_key_auth.go`、`backend/internal/service/api_key_secret.go`、`backend/internal/repository/api_key_repo.go`、`backend/ent/mutation.go`，只排除批量依赖、路由、面板鉴权例外及 ORM 方法，其他功能保留。普通生图和异步单图的路由、鉴权、计费和测试继续保留。
- 发布基准 354 份历史 SQL 与 `migrations_runner.go` 共 355 份兼容文件逐字节一致。累计新增 247、296–307 共 13 份迁移保留，未修改历史表、记录或冻结余额。
- 累计风险仍为两项数据库升级边界：`300_api_key_digest_only.sql` 不可逆转换明文密钥并拒绝旧格式写入；`303_passive_quality_model_states.sql` 更换状态/租约主键及冲突目标，旧进程不兼容。需协调所有实例升级并预备备份及数据回退方案，不能仅回退镜像。这些不是未解决的合并冲突。


### 最终验证记录

- 修复后完整重跑 14 个受影响后端包，23768 项测试及子用例通过、70 项按原条件跳过，零失败；服务层 18326 项通过。新增风险路由回归 22 项测试及子用例全部通过。沿用前阶段已确认的环境依赖排除清单，未删除或弱化仓库用例，排除项不计为通过。
- 前端默认并发首轮出现 13 个失败测试文件及 19 个 worker 错误，均为测试/RPC 超时；保留完整日志后只将并发设为两个 worker，439 个文件、3598 项测试完整重跑全部通过，无未处理错误。类型检查、完整 ESLint、国际化五项检查和生产构建通过，未修改前端代码、断言或超时。
- 后端构建、全仓 unit 标签编译、全仓 integration 标签编译及受影响包 go vet 通过。标签编译使用 `-run='^$' -exec=/bin/true`，不计为真实数据库集成执行；Go 使用缓存 1.27.1 与 `/tmp` 隔离 modfile，仓库声明的 1.27.3 和依赖清单未修改。
- 同步自动化 112 项中 110 通过、两项条件跳过；同步脚本语法、部署安全、网关环境、资源、简易模式和 Caddy 缓存检查通过。macOS 容器脚本检查因缺少 `plutil` 未完成；真实数据库集成、完整 golangci-lint 与在线漏洞审计不计为本阶段通过，正式验证留给外层。这些环境边界不列作产品合并风险。
- 355 份历史兼容文件逐字节一致，源码无真实冲突标记，累计差异空白、功能排除和指定决策 schema 检查通过。真实索引与仓库引用保持进入本阶段时的状态，只留下两个生产文件、两个测试文件和本审查文档的未暂存修改。本阶段未发布新版本。


## 2026-10-25 主上游文本与语义冲突审查

本阶段处理外层已启动的 `upstream/main` 合并：`HEAD=origin/main=09c24e0c3`，`MERGE_HEAD=upstream/main=ba81c7fd7`。发布累计基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`），累计审查覆盖两个上游的 19 个不同非合并提交、版本同步和本项目融合修复，包含此前合并但尚未发布的全部变化。本轮主上游增量有六个非合并提交、50 个路径。仅修改工作树；未对工作仓库 fetch、git add、commit、push、打标、发布或重启服务。真实索引中的 25 组冲突阶段保留给外层核对。

已合入第二上游的最新提交为 `af7a290ec`。同时阅读其后至 `overdraft/sub2api-custom=8c54f4005` 的两个提交及差异：QQ 排行配置版本通过专用响应头穿过压缩，以及隔离 vm2api 账号路由、桥接管理、代理、WebSocket、配套迁移与管理界面。它们属于外层后续第二上游合并阶段，不是产品排除，本阶段不宣称已经合入。

### 累计变化与保留功能

- 本轮保留普通生图的分组级 `image_count_billing` 开关、按实际返回图片数量计费、无法取得数量时的兼容回退、专用图片端点标记、渠道 token/按次/图片定价优先级、分组管理与可用分组 API 契约，以及默认关闭的 `248_group_image_count_billing.sql`。一次普通请求返回多张图片不等于退役的异步批量作业。
- 累计主上游管理员 API 密钥的操作与资源范围授权、摘要/IP/到期约束、轮换、二次验证、关联保护、事务锁顺序、Codex 身份及安全重试、容量退避、DOMPurify 安全更新和赞助资料全部保留。
- 累计第二上游用户密钥一次性展示/摘要/轮换、模型级质量状态和缓存证据、渠道统计、分组质量目标/预算/评分兜底/健康恢复、普通 API Key 预算耗尽分组回退、断连确证失败和统一错误展示继续保留。共享缓存预算是普通质量管理，不是共享账号池。
- 第二上游 QQ 配置分区、活动预览、群管理、双重举报审核、成员选择及隔离上下文、奖励与转账通知继续保留。本项目风险指定账号/平台/分组、原计费组与倍率、利润控制、采票指纹隔离、多代理池和网关策略未被覆盖。

### 文本融合与语义补修

- 逐段处理 25 个文件中的 70 个文本冲突块：服务、请求、DTO、仓储、缓存、前端类型/表单/双语文案和生成 ORM 增加普通按张计费字段，同时排除夹带的批量开关、折扣和冻结倍率。没有整文件简单选择 ours/theirs。
- 认证缓存版本在本项目摘要凭据 v27 基础上升级为 v28，防止复用没有新计费开关的缓存。保留摘要认证、并发限制、利润保护及所有本地字段；新增缓存序列化往返和旧版本拒绝回归。
- ORM 的 group runtime 描述符按实际 schema 重新对应索引；保留本项目 `user_concurrency_limit`，排序索引指向 `sort_order`。分组复制、创建、更新和数据库实体到服务的映射保留新字段。回归覆盖平台限制、部分更新、关闭图片权限、缓存失效及深复制。
- 前端将计费开关清理从退役批量配置中分离为 `resetDisabledImageCountBilling`；创建/编辑提交和平台/生图权限变化时都按 OpenAI/Composite 范围归一化，避免隐藏开关残留。新增两种支持平台的编辑保存及关闭生图权限回归。
- 新增 `image_count_context_tier_test.go` 复现 16 个上下文定价组合错误：Gateway 分组定价没有传 token，用渠道定价时漏掉缓存 token；OpenAI 图片分支的分组和渠道定价同样漏传上下文。修复 `gateway_usage_billing.go:calculateImageCost` 和 `openai_gateway_usage.go:calculateOpenAIImageCost`，将实际上下文用于按次/图片价格档位选择；Claude 加上缓存读写，OpenAI 的总输入已包含缓存，不重复相加。保留实际图片数量、图片倍率、显式图片单价及混合请求 token 计费。

- 补齐本项目持久化失效不变量：新增 `308_group_image_count_auth_cache_invalidation.sql`，在迁移 300 的分组触发器基础上加入 `image_count_billing` 变化检测，完整保留摘要 cache key、主/备用分组、软删除和权限/利润条件。避免直接 SQL 更新或提交后进程中断留下旧计费快照；新增迁移兼容断言与集成场景，历史迁移及校验和不变。

- 完整服务测试复现 `sync.Map.Store` 后台 panic：Grok 测试重置了已有异步刷新使用中的全局 `sync.Map`，而被测高级调度器实际使用独立实例缓存。删除五处无关且不安全的全局重置，并等待真正缓存写入而不是仅等待仓储调用；不改生产调度逻辑、不删用例、不放宽断言。

### 排除和数据库兼容

- 比对主上游与已合入第二上游的完整文件树，缺失分别为 65 个批量专属文件、70 个批量专属文件及两个共享账号池文件，没有其他已合入上游功能文件被删除。普通账号池、普通生图与异步单图任务保持支持。
- 明确排除共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go`，不执行其退役 SQL。
- 本轮冲突文件只排除批量字段及其支持代码，保留各文件中的普通计费、权限、调度和其他功能。完整明确排除路径如下（专属文件保持不存在，混合用途文件仅排除对应实现）：
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/group.go`
- `backend/ent/group/group.go`
- `backend/ent/group/where.go`
- `backend/ent/group_create.go`
- `backend/ent/group_update.go`
- `backend/ent/migrate/schema.go`
- `backend/ent/mutation.go`
- `backend/ent/runtime/runtime.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/ent/schema/group.go`
- `backend/internal/handler/admin/group_handler.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/handler/dto/mappers.go`
- `backend/internal/handler/dto/types.go`
- `backend/internal/repository/api_key_repo.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/repository/group_repo.go`
- `backend/internal/server/api_contract_test.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/service/admin_group.go`
- `backend/internal/service/admin_group_duplicate.go`
- `backend/internal/service/admin_service.go`
- `backend/internal/service/api_key_auth_cache.go`
- `backend/internal/service/api_key_auth_cache_impl.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `backend/internal/service/group.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/admin/overview.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/admin/overview.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/types/index.ts`
- `frontend/src/views/admin/GroupsView.vue`
- `frontend/src/views/user/BatchImageGuideView.vue`

发布基准的 354 份历史 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 份兼容文件逐字节不变。保留累计新增的 247、248、296–307，并新增 `308_group_image_count_auth_cache_invalidation.sql`，共 15 份迁移。没有删除批量生图历史表、记录或冻结余额。

累计仍有两个具体部署兼容风险：`300_api_key_digest_only.sql` 将明文凭据不可逆转换为摘要并拒绝旧格式写入；`303_passive_quality_model_states.sql` 更换状态/租约主键与冲突目标，旧进程不兼容。升级需协调所有实例、提前备份并准备数据回退方案，不能只回退镜像。这些是累计保留功能的部署边界，不是未解决的合并冲突。

### 本轮最终验证记录

- 修复后完整重跑 14 个累计受影响后端包的可执行用例：23817 项测试及子用例通过，70 项按原条件跳过，零失败；服务层 18374 项通过。沿用已确认的环境依赖排除清单，相关用例保留且不计为通过。16 个上下文计费组合修复前均失败，最终全部通过；分组创建/更新、认证缓存往返/旧版本拒绝、迁移兼容断言和 Grok 并发修复回归均通过。
- 前端 439 个文件、3601 项测试全部通过；类型检查、完整 ESLint、五项国际化检查和生产构建通过。使用两个测试 worker，构建时关闭测试缓存，未修改断言或超时。临时 `frontend/node_modules` 符号链接已移除。
- 后端生产构建、全仓 unit 标签编译、全仓 integration 标签编译和受影响包 go vet 在最终复验中全部通过。标签编译使用 `-run='^$' -exec=/bin/true`，不计为真实数据库集成执行。Go 使用缓存 1.27.1 与 `/tmp` 隔离 modfile；仓库声明的 1.27.3 和依赖清单保持不变。
- 迁移包另有 110 项测试及子用例通过；新增数据库触发器集成场景完成编译。独立重新生成的完整 ORM 与工作树逐字节一致；发布基准的 354 份历史 SQL 与迁移运行器共 355 份兼容文件逐字节一致。
- 同步自动化 113 项中 111 通过、两项条件跳过；同步脚本语法及部署安全、网关环境、资源和 Caddy 检查通过。真实数据库集成、完整 golangci-lint 和在线漏洞审计未计为通过；这些验证边界不列入产品合并风险。
- 工作树无真实冲突标记，累计空白、功能排除及指定决策 schema 检查通过。真实索引、25 组冲突阶段及仓库引用保持原样，供外层检查后暂存。本轮仅修复工作树，未对工作仓库 fetch、git add、commit、push、打标签、发布或重启服务。


## 2026-10-25 第二上游文本与语义冲突审查

本阶段处理外层已经启动的第二上游合并：`origin/main=09c24e0c3`，`HEAD=ab065d24b` 已包含 `upstream/main=ba81c7fd7`，`MERGE_HEAD=overdraft/sub2api-custom=8c54f4005`。发布累计基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）。审查覆盖两个上游累计 21 个不同的非合并提交、此前已合并但未发布的融合修复，以及本轮 91 个第二上游增量路径。

### 累计变化与保留功能

- 本轮完整保留 QQ 排名配置独立版本头、压缩 ETag 的旧客户端兼容及 CORS 暴露；完整保留可选 vm2api 专属账号路由、Docker/KVM 槽位生命周期、受管 CONNECT、管理员二次验证界面/API、桥接服务、部署脚本和文档。VM 槽位按母账号及其影子账号隔离，不是被排除的共享账号池。
- 累计主上游管理员 API 密钥按操作/资源授权、摘要/IP/到期/轮换和二次验证、事务关联保护、Codex 身份与空流安全重试、DOMPurify 更新全部保留。普通生图按实际图片数计费、端点/混合请求区分、渠道上下文档位、分组计费开关及认证缓存失效迁移保留。
- 累计第二上游用户密钥一次性展示/摘要/轮换、模型级质量/缓存证据、渠道统计、分组质量目标与共享缓存预算、评分兜底、健康恢复和预算耗尽回退全部保留；共享缓存预算与普通多代理池不属于共享账号池。
- 累计 QQ 配置分区、活动预览、群管理、成员隔离、双重举报审核、奖励与转账通知、断连后的确证失败和统一错误展示保留。本项目工具诊断、账号健康、风险选路、利润控制、采票/指纹隔离、网关策略及普通/异步单图继续保留。

### 冲突处理与语义融合

- 逐段融合七个文件、17 个文本冲突块。服务版本保持本项目 `2026.10.23`，第二上游标识为 `v0.2.18-custom.4`。依赖注入同时保留账号健康管理与 OpenAI VM 服务；管理界面同时保留工具诊断和专属槽位事件、弹窗及刷新逻辑。
- `openai_plugin_transport.go` 与 `openai_codex_models_service.go` 在现有同账号 429 重试内优先执行 VM 传输，保留非 VM 的插件、保护 TLS、代理校验和测试观测；VM 不可用不能静默转为直连；同一次请求一旦经过 VM，重试期间即使绑定消失且调度快照尚无受管标记，也必须返回错误，禁止回落到插件或原生直连。
- 回归复现并修复新 VM HTTP 主链绕过本项目保护配置、请求完整性和 429 重试，以及模型同步提前返回绕过重试的问题。保留续传内容、模型/费用策略、用量解析、响应绑定和失败时禁止直连的语义。
- WS 保留首帧/后续帧完整性校验、原生票据刷新、保护 TLS、429 握手重试、客户端输出互斥和断连用量收集；VM 使用独立 HTTP client 与凭据，不注入原生票据/TLS。首个上游输出前仍读取客户端控制帧，保留中断确认、后续轮次队列、逐轮授权和图片用量。
- VM 队列的中断和排队请求绕过原生策略读取器，故在接收时立即禁止首轮重放，并在最终重试判定前取消、等待额外读取协程退出，避免丢失已接收的下一轮或中断后重复执行。回归使用内存帧连接，不需要监听端口。
- 管理员受限 API Key 对新 VM 管理路径仍默认拒绝；新增明确断言。完整管理员操作继续沿用二次验证，不扩张已有权限目录。

### 排除与数据库兼容

逐一比对两上游完整树：候选缺少主上游 65 个批量生图专属文件；第二上游缺少 70 个批量生图专属文件（含面板批量鉴权及测试）、两个共享账号池专属文件，没有其他第二上游文件被遗漏。以下为本轮明确核对的排除路径；存在的混合用途文件仅排除退役功能代码、文案或专属文档白名单，保留其他实现。

共享账号池：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

批量生图：
- `.gitignore`
- `backend/cmd/server/wire_gen.go`
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/handler/handler.go`
- `backend/internal/handler/wire.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/repository/wire.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `backend/internal/service/wire.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/admin/accounts.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

发布基准的 354 份历史 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 份文件逐字节一致；没有修改历史表、数据或冻结余额。保留累计新增迁移 247、248、296–307，以及本项目 `308_group_image_count_auth_cache_invalidation.sql` 和第二上游 `308_openai_vm_bindings.sql`。迁移运行器使用完整文件名排序及记账，两份 308 前缀文件互不覆盖，旧迁移与校验和兼容表均未改动。

累计部署兼容风险仍包括：迁移 300 不可逆地转换用户密钥存储并拒绝旧格式写入，迁移 303 改变模型级质量状态/租约的主键及冲突目标，旧进程不兼容；须协调实例升级、备份并准备数据库回退方案，不能只回退镜像。新增可选 VM 路由启用后，回退旧版本前必须先按 `docs/openai-vm.md` 清理全部绑定并恢复母账号/影子账号原代理，否则旧版本不能执行槽位生命周期和路由恢复。固定的 vm2api v1.3.225 不支持 compact，绑定账号的 compact 请求保留 404，不绕过隔离槽位直连；依赖该端点的客户端启用前须确认兼容性。这些是累计保留功能的部署边界，不是未解决的合并冲突。

本阶段仅修改临时工作树；未对工作仓库 fetch、git add、commit、push、打标签、发布或重启服务。真实索引及 :2/:3 保留，供外层临时索引验证后暂存。

### 本阶段验证结果

- 最终采用 19 个累计受影响后端包的可执行测试结果；最后的传输补修完成后重新运行整个 service 包。合计 24050 项测试及子用例通过、70 项按原条件跳过、零失败；新增五组融合回归（含子用例共 15 项）全部通过。另有需要本地监听、外部进程或真实数据库的原有用例保持原样，未在沙箱中计为通过。
- 前端完整重跑 442 个文件、3627 项测试通过，进程正常退出；类型检查、完整 ESLint、国际化五项检查、生产类型构建和 Vite 构建通过。首轮并发验证期间的 worker/hook 超时经完整重跑消除，未放宽断言或测试超时。临时依赖符号链接已经移除。
- 同步自动化 113 项中 111 通过、两项条件跳过，发布工具 13 项全部通过；部署安全、网关环境、资源、Caddy、同步及 VM 脚本语法检查通过。新 VM 部署测试中权限初始化需要映射到非 root UID，当前沙箱仅映射 UID 0，相关完整部署用例未计为通过；没有为此放宽生产目录权限或修改测试断言。
- Go 使用缓存 1.27.1 与 `/tmp` 临时 modfile，构建额外映射缓存的 x/term 版本；仓库声明的 1.27.3 与依赖清单保持不变。真实数据库集成、完整 golangci-lint 和在线漏洞审计未计为通过；这些验证边界不作为产品合并风险。
- 最终传输修改后的后端构建、全仓 unit/integration 标签编译及累计受影响包 go vet 全部通过；`-run=^$ -exec=/bin/true` 仅计为编译检查，不计为真实数据库集成执行。
- 最终真实冲突标记、累计空白、上游功能排除及指定决策 schema 检查通过。全部 21 条冲突索引阶段（七个文件）、真实索引和仓库引用保持原样；最终候选相对发布基准涉及 650 个路径。仅新增融合回归测试文件未进入索引，供外层统一检查和暂存。


## 2026-10-26 最终双上游兼容复核

复核对象为外层已生成的候选 `a4a8be136`，本项目基线 `origin/main=09c24e0c3`，主上游 `ba81c7fd7`、第二上游 `8c54f4005` 均为候选祖先。本次没有重新合并或改写索引：进入本阶段时真实索引已无未合并阶段，前述七文件的 :2/:3 保留说明仅描述上一阶段；本阶段通过合并父提交及原冲突对象记录核对双方实现。

从发布基准 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）到候选累计覆盖两上游 21 个不同的非合并提交、650 个变更路径。逐项复核七个原冲突文件及 HTTP/WS VM 传输、按张计费、权限与迁移交叉逻辑，保留上一阶段的融合修复，未发现需要追加的代码修复。保留完整第二上游 VM 槽位、QQ 配置版本/压缩兼容、模型质量目标、共享缓存预算、评分与预算耗尽回退、用户密钥摘要/轮换等功能；普通账号池及普通/异步单图不受排除影响。

独立比对两上游完整文件树：主上游缺少的 65 个路径全部为批量生图专属文件，第二上游缺少的 72 个路径为 70 个批量生图文件及两个共享账号池专属迁移/测试，没有遗漏其他上游文件。本轮明确继续排除的路径沿用上一节清单；混合用途文件只排除对应退役实现。发布基准 354 份历史 SQL 与迁移运行器共 355 份兼容文件逐字节一致；16 份新增迁移保留，两份 308 按完整文件名独立执行。未删除历史数据、表或冻结余额。

本阶段重新运行 VM 融合回归和跨网关图片上下文档位回归通过；真实冲突标记扫描、累计空白检查和功能排除检查通过。此前阶段记录的 24050 项后端测试/子用例及 3627 项前端测试通过结果已经核对日志，不冒充本阶段重新全量执行。此次扩大 VM 测试因本地监听受限而停止，前端重跑因工作树未安装依赖而无法启动；均未计为通过，也没有修改用例断言。此前集成标签检查仅为编译，真实数据库集成、在线漏洞审计等未完成项目仍由外层验证。

剩余具体兼容风险保持不变：迁移 300 的密钥摘要转换、迁移 303 的质量主键变更均要求协调实例升级并准备数据库回退；已启用 VM 时须先解绑再停用桥接或回退；固定 vm2api v1.3.225 不支持 compact，绑定账号返回 404 且不回落直连。当前无未解决文本或语义冲突，产品排除规则满足。仅补充本审查文档，未 fetch、git add、commit、push、打标签、发布或重启服务。


## 2026-10-27 主上游文本与语义冲突审查

当前阶段为 `origin/main=HEAD=726ee3254` 合并 `upstream/main=MERGE_HEAD=f178e5ae3`。发布累计基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）。候选累计包含主上游及已经合入的第二上游 `8c54f4005` 的 54 个不同非合并提交，本次主上游增量为 33 个非合并提交。

已经阅读第二上游最新 `136706a53` 及前序 `787154384`：新增质量恢复预算/证据、遥测范围、分组质量汇总、独立评分、定时测试通过率保护与 VM 设置界面。这两个提交尚不在当前主上游合并阶段的候选中，须由外层后续第二上游阶段完整合并；本阶段没有把它们当作功能排除，也不宣称已完成最终双上游同步。

### 冲突与累计功能

- 七个文件的 25 处文本冲突逐段融合。账号行锁 SELECT/Scan 同时保留 OpenCode/Ollama 用量、上游计费限流、Codex 票据与质量/手动调度状态，以及新增 Grok 目录与能力快照；同步更新所有关联 SQL mock，包括未产生文本冲突的票据、质量保护、限流及新 Grok 测试。回归另发现上游 Grok CAS 快照测试漏掉本项目普通多代理池查询，补齐 `account_proxies` 预期并保留单账号快照刷新断言。
- DeepSeek Pro 保持官方 Pro 价格，保留命名空间/版本化名称、默认价请求时点峰谷倍率和自定义价不覆盖规则；同时合入上游固定计费时点接口及回归。缓存计数保留 DeepSeek `prompt_cache_hit_tokens`、Gemini `cachedContentTokenCount` 和显式数值零优先，避免折损计费与质量证据。
- Grok 统一目录解析、CAS 观察快照、响应模型审计、诊断界面和编辑草稿/模式隔离保留；本项目显式替换白名单仍要求实时列表，404/405 不可用配置兜底覆盖白名单，但记录失败并保留旧成功快照。新增融合回归覆盖该边界。前端上游新增 API 测试同时适配本项目已有 180 秒超时和显式替换参数，新增携带替换参数时保留诊断响应的断言；未删除现有 API 行为。
- 本次 GPT-6.1 Terra、UTF-16 Claude 指纹、OpenCode/DeepSeek developer 角色兼容、分页溢出保护、畸形工具调用拒绝、超限图片上传拒绝、Gemini fileData 图片计数、模型广场分组价格优先及国产频率型 429 短冷却完整保留。
- 累计管理员 API 密钥操作/资源授权、二次验证、用户密钥摘要/轮换、普通图片按实际张数与上下文档位计费、模型级质量目标/共享缓存预算/评分兜底、QQ 配置版本/压缩兼容与群管理、VM 独占槽位/HTTP/WS 路由和失败禁止直连均保留。本项目账号健康、利润控制、指纹/票据隔离和网关策略保持。

### 排除与兼容性

独立比对完整树：主上游缺少的 65 个路径全部为批量生图专属实现；已经合入的第二上游缺少的 72 个路径为 70 个批量生图文件及两个共享账号池迁移/测试，没有遗漏其他已合入第二上游文件。最新第二上游另有 62 个新增路径等待后续阶段，均不属于本次排除。

本轮明确核对并继续排除的共享账号池路径：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

本轮明确核对并继续排除的批量生图路径：
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

现存混合用途文件继续保留普通账号、生图和异步单图代码；功能排除检查覆盖路由、依赖注入、分组权限/计费、配置和前端入口。本轮无需新增删除，未恢复任何退役运行时实现。发布基准的 354 份历史 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 份文件逐字节一致；累计 16 份新增迁移保留，两份 308 按完整文件名独立记账。未删除历史表、记录或冻结余额。

累计部署兼容边界仍包括：迁移 300 的密钥摘要转换不可仅回退镜像；迁移 303 的模型级质量主键不兼容旧进程。必须协调实例升级并准备数据库备份/回退。启用 VM 后须先解绑、恢复原代理再停用桥接或回退；固定 vm2api v1.3.225 的 compact 请求保留 404。新频率型 429 判断依赖额度快照，默认十分钟探测间隔内真实耗尽可能暂时按短冷却重试，刷新快照后恢复额度窗口冷却。历史批量任务如仍未终结，升级前仍须用旧版本完成或取消并核对冻结余额，当前版本不恢复旧队列处理。

本轮只修改工作树，真实索引的七组 :2/:3 保留供外层验证后暂存；未 fetch、git add、commit、push、打标签、发布或重启服务。

### 本阶段验证结果

- 融合回归 311 项测试及子用例通过；本轮 Terra、图片上传/计数、定价、角色、UTF-16 指纹、频控及畸形响应等功能回归 158 项通过；管理权限/诊断回归 283 项通过、1 项按既有条件跳过；另完整覆盖本轮变更的仓储单元测试 104 项通过。这些集合有交集，不相加为独立用例总数。分页、响应、协议兼容、OpenAI 包测试及指定 Antigravity/审计测试通过。
- 前端全量执行 444 个文件、3749 项测试：首轮 3747 项通过，新 Grok API 文件两项因未适配既有超时/替换参数失败；修正并新增回归后，该文件四项通过，全部六个本轮受影响前端测试文件重跑 212 项通过。没有再次执行未受修改影响的其余前端测试；不把首轮描述为全绿。类型检查、完整 ESLint、修正文件 ESLint、国际化测试和生产构建通过。
- 后端构建、全仓 unit/integration 标签编译和十个受影响包的 go vet 通过。使用缓存 Go 1.27.1 与 `/tmp` modfile，构建将缺失的 x/term 映射到缓存 v0.45.0；仓库 Go 1.27.3 和依赖声明未改。标签编译使用 `-run=^$ -exec=/bin/true`，不计作真实数据库集成执行。
- 同步自动化 113 项中 111 通过、2 项条件跳过；部署安全、网关环境、运行资源、Caddy 和脚本语法检查通过。需要本地监听的 Grok OAuth、Antigravity 列表、代理质量、审计外呼与 miniredis 权限用例未计为通过，其他独立检查完成；真实数据库集成、完整 golangci-lint 和在线漏洞审计未执行。本阶段不是外层发布验证完成声明。
- 最终候选相对发布基准涉及 732 个路径。真实冲突标记扫描、累计空白检查、功能排除检查、指定决策 schema 校验通过。21 条冲突索引阶段保持原样，测试依赖临时符号链接已移除。


## 2026-10-27 第二上游文本与语义冲突审查

本阶段 `HEAD=8bd1f81ae` 已包含主上游 `f178e5ae3`，正在合并第二上游 `136706a53`；本项目基线为 `origin/main=726ee3254`。累计审查从正式发布基准 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）开始，覆盖两上游 56 个不同的非合并提交，包括此前已经合入但未发布的更新。

### 冲突处理与功能保留

- 逐段解决四个文件、五处文本冲突。服务 `VERSION` 维持本项目已发布日期版本，`FORK_VERSION` 保留第二上游版本标识；没有生成新的发布版本。缓存恢复 SQL mock 同时保留本项目显式关闭错误处理和新增模型参数。质量集成测试提取共享建表夹具，同时保留排除账号字段与原分页/独立保护断言。设置页测试同时保留管理员访问密钥、导航排除与 Codex 打票代理断言，以及新增 VM 独立表单、URL 切换测试。
- 语义复核修复新增通过率保护与本项目账号写入/缓存的衔接：`backend/internal/repository/account_repo.go` 在行锁内保留最新 `active_pass_rate_holds`，旧 OAuth 刷新、表单快照或显式账号状态编辑均不能清除、复活或注入其他保护所有者的限制；`backend/internal/repository/scheduler_cache.go` 将该字段纳入调度投影。新增 `account_pass_rate_merge_test.go` 覆盖五种状态交错，并经过真实缓存投影与 JSON 往返验证模型隔离，数据库最终准入保持不变。
- 第二上游两个新增提交完整保留：独立真实流量评分及配置版本冲突检查、定时测试通过率保护/持久证据/删除投影修复、恢复预算预留及不可变证据、遥测缺口范围与运行诊断、分组质量报告与分钟预算、供应商隔离、评分/会话亲和回退、QQ 1–10 次连抽的事务及幂等、VM 全局设置与二次验证。QQ 连抽不属于批量生图。
- 累计主上游 Terra、Grok CAS 目录/诊断/响应审计、DeepSeek 定价/角色/缓存、UTF-16 指纹、图片限额与实际张数计费、Gemini fileData 计数、分页/畸形响应/429 修复保留。既有管理员密钥范围权限、用户密钥摘要/轮换、账号健康与利润控制、票据/指纹隔离、普通多代理池、模型级质量目标与缓存预算、QQ 配置压缩/群管理、VM HTTP/WS 槽位与禁止直连回退均保留。新质量接口仍受管理员鉴权；受限管理密钥没有因接口新增而获得目录通配权限。

### 排除与数据库兼容

独立比对完整上游树：主上游缺少的 65 个路径均为批量生图专属；第二上游缺少的 72 个路径仅为 70 个批量生图专属文件和两个共享账号池专属迁移/测试，没有遗漏其他第二上游文件。混合用途的 `group_repo.go` 保留普通生图及按张计费，同时继续排除批量生图权限/折扣/冻结配置。

本轮明确核对并继续排除的共享账号池路径：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

本轮明确核对并继续排除的批量生图路径（最后一项仅排除对应代码）：
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`
- `backend/internal/repository/group_repo.go`

发布基准的 354 份 SQL 与迁移运行器共 355 个兼容文件逐字节不变；累计新增 21 份 SQL，包括此前两份不同文件名的 308 及本轮 309–313。没有删除历史表、记录或冻结余额。普通生图和异步单图任务继续可用。历史批量任务如果仍未终结，升级前应使用旧版本完成或取消并核对冻结余额，当前版本不恢复退役队列。

### 累计剩余兼容风险

- 迁移 300 的密钥摘要转换与迁移 303 的模型级质量主键不兼容旧进程，必须协调实例升级并准备数据库备份/回退，不能仅回退镜像。启用新增通过率保护前也需完成所有服务实例升级，旧进程不识别该独立模型保护。
- 已启用 VM 时，停用桥接或回退前必须解绑并恢复母账号/影子账号原代理。固定 vm2api v1.3.225 不支持 compact，绑定账号保留 404；CONNECT 白名单外的图片 CDN 下载也会失败，不自动绕过槽位。
- 国产频率型 429 判断依赖额度快照，默认十分钟探测间隔内真实额度耗尽可能暂按秒级冷却重试，刷新快照后才恢复额度窗口冷却。

本阶段只修改工作树，四组冲突的 12 条真实索引阶段保持原样；未 fetch、git add、commit、push、打标签、发布或重启服务。最终验证结果补记如下。

### 本阶段最终验证

- 后端融合及受影响用例去重后共 315 项测试/子用例通过，包括新增五种账号保护交错场景；前端关闭测试缓存后全量运行正常退出，454 个文件、3845 项测试全部通过。前端类型检查与完整 ESLint 通过。
- 后端服务构建、前端生产构建通过；后端全仓 unit/integration 标签编译及五个修改包的 `go vet` 通过。编译检查不等同于数据库集成测试执行。
- 同步自动化测试 113 项（111 通过、2 跳过）及发布工具测试 13 项通过；部署安全、环境配置、资源配置、Caddy 配置及 shell 语法检查通过。测试中的仓库和发布动作仅发生在临时测试夹具中。
- 完整后端 unit 执行因沙箱禁止本地监听而在 miniredis/httptest 用例中中断；完整 golangci 检查遇到包加载器的 modfile 错误。真实数据库集成及在线漏洞审计未执行，均不计为通过。Go 检查使用缓存的 1.27.1 工具链和临时 modfile，未改仓库要求的工具链或依赖声明。
- 全工作树文本冲突标记扫描、相对发布基准的 `git diff --check`、上游功能排除检查及决策 JSON schema 校验通过。再次核对 355 个已发布数据库兼容文件未变。临时前端依赖链接已移除，仅留下预期源码、测试和审查文档修改。

## 2026-10-27 最终双上游兼容复核

本阶段开始时，外层已将前两阶段修复纳入候选 `5a2e46947`，其父提交分别包含主上游 `f178e5ae3` 与第二上游 `136706a53`；真实索引没有未合并阶段，工作树干净。本阶段没有重建或暂存索引，也没有 fetch、commit、push、打标签、发布或重启服务。

再次审阅 `origin/main=726ee3254`、两上游提交记录和合并差异，累计范围仍从 `v2026.10.23=23fd587350` 开始，包含 56 个不同的上游非合并提交及此前三轮已合并、未发布的更新。主上游 Terra、Grok 目录 CAS/诊断/响应审计、DeepSeek 定价/缓存/角色兼容、UTF-16 指纹、分页与畸形响应保护、普通图片按实际张数及上下文档位计费均保留；第二上游的密钥摘要与轮换、模型级质量目标/共享缓存预算、独立评分/通过率保护、恢复证据与遥测、会话亲和回退、QQ 配置/群管理/事务连抽、VM HTTP/WS 隔离槽位及独立设置均保留。共享缓存预算和 QQ 连抽不属于被排除的两个产品功能。本项目管理员范围权限、二次验证、账号健康、利润控制、票据/指纹隔离和普通多代理池保持。

复核发现并修复一个此前未覆盖的语义缺口：完整账号保存已在行锁内保护 `active_pass_rate_holds` 与 `passive_quality`，但通用 `UpdateExtra` 和 `BulkUpdate` 仍会接收这些字段，允许旧表单清空限制或注入陈旧限制。`backend/internal/repository/account_protection.go` 新增专属投影过滤，`account_repo.go` 的通用增量写入仅合并普通字段，从而原子保留数据库当前限制；创建/导入/复制账号也不会复制没有对应持久所有者的限制。专用质量流程继续直接在账号锁下更新投影，恢复、计划删除和缓存事件语义不变。新增单元回归先确认四种更新场景失败，再确认修复后通过；新增数据库集成回归覆盖创建、清空、覆盖及恢复后旧快照重放。

独立完整树比对再次确认：主上游缺少的 65 个路径全为批量生图专属；第二上游缺少的 72 个路径全为上一节列出的 70 个批量生图文件及两个共享账号池迁移/测试。继续明确排除上一节全部路径，`group_repo.go` 仅排除批量生图权限、折扣和冻结字段；没有删除任何其他第二上游功能。`panel_api_key_auth.go` 的上游调用链仅服务已退役的面板批量图片路由，普通密钥鉴权保留。354 份已发布 SQL 与迁移运行器共 355 个文件逐字节不变，累计 21 份新增 SQL 保留；历史批量生图 SQL、校验和、表、记录及冻结余额不变，普通生图与异步单图入口保留。

最终复核的剩余兼容边界沿用上一节：迁移 300/303 与旧进程不兼容，启用通过率保护需所有实例支持；VM 停用/回退须先解绑并恢复原代理，固定 vm2api 版本不支持 compact 且 CDN 仍受 CONNECT 白名单约束；频率型 429 在额度快照刷新前可能误用短冷却。这些是累计代码/数据库兼容边界，不是工具或验证环境问题。

本阶段重新执行仓储受影响测试与通用写入回归，去重后 133 项测试及子用例通过；后端构建与仓储 unit/integration 标签 `go vet` 通过。前端没有修改，沿用前阶段全量 454 文件/3845 项测试、类型检查、ESLint 和构建的已记录结果，不声称本阶段重跑。新增数据库集成回归的实际执行由外层完整验证负责；编译不替代数据库集成执行。

最终全仓编译分别使用 `-tags=unit` 与 `-tags=integration`，两者均通过；最初同时启用两种标签触发现有 TLS 测试重名，改为项目规定的独立编译后消除。构建/编译沿用前阶段缓存工具链与临时 modfile，没有修改仓库依赖。全工作树冲突标记扫描、累计空白检查、新增文件空白检查、功能排除检查和指定决策 schema 校验通过。真实索引仍未修改，保留五个预期源码、测试与文档变更供外层检查暂存。


## 2026-10-28 主上游文本与语义冲突审查

本阶段基于 `origin/main=HEAD=dfb9c0ee0`，处理已经开始的 `upstream/main=a3298b46e` 合并；主上游共同基点为 `f178e5ae3`。发布累计基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`），审查覆盖候选中两上游 70 个不同的非合并提交（主上游 58 个、第二上游独有 12 个），包括前四轮已合入、尚未发布的更新。本轮主上游新增 14 个非合并提交。候选相对发布基准涉及 878 个文件；另有本项目日期版本同步，不计入上游提交数。

第二上游已合入基点为 `136706a53`；已审阅最新 `overdraft/sub2api-custom=136ab14d9` 的六个增量提交和路径差异，涉及模型级保护、自动复核与渲染、输出 TPS、质量治理简化、可用回退容量、用户账号亲和及恢复稳定性。其 67 个新增路径属于外层后续第二上游合并阶段，不是产品排除，本阶段不将尚未合入的功能报告为已完成。第二上游既有功能完整保留。

### 文本冲突与语义融合

- 逐段解决四个文件、七个文本冲突块，未选择整文件 ours/theirs。`backend/cmd/server/VERSION` 保持本项目已发布的 `2026.10.23`，不以主上游 `0.2.19` 覆盖，也不提前生成发布版本。
- `backend/go.mod` 保留主上游 `x/net v0.62.0`、`x/crypto v0.58.0` 及配套依赖更新，同时保留本项目较新的 `x/image v0.45.0`；其校验和仍在 `go.sum`。仓库 Go 版本保持 `1.27.3`。
- Gemini 原生、Claude Messages 和 Chat Completions 三条路径使用新的可配置同账号重试预算；签名降级独立计数，退避按扣除降级后的实际重试次数计算。保留本项目 `sleepRetryBackoff` 注入接口、透明 429 预算和耗尽标记、上游计费故障分类与脱敏、质量调度及完整流结束判定。
- `gemini_messages_compat_service.go` 同时保留 `newGeminiUpstreamBillingFailoverError` 与新增 `boundCacheUpstreamPassthroughError`。绑定显式缓存仍只访问原账号，绕过本项目透明 429 重试，由 handler 按普通池模式的状态码/次数重试；失败不污染账号健康，耗尽后保留绑定缓存的透传语义。
- 复核发现旧 `gemini_429_retry_failover_test.go` 仍引用已删除的常量，现改为三条路径 × 0/1/4 次配置的回归矩阵，同时检查透明预算只消耗一次和退避序号；签名降级测试补充两次降级后退避仍从 1 开始的融合断言。

### 本轮及累计功能保留

本轮保留 OAuth 非流式 Responses 的 SSE 聚合、缺失 Content-Type 的帧识别、incomplete/cancelled 终态 JSON 与用量；模型列表 singleflight 内二次缓存检查；Gemini 声明映射列表/详情与分组白名单、默认目录更新、Google One 保守测试模型及普通图片模型识别；渠道网页搜索设置的跨平台维度保留与显式清空；管理员保护错误使用 400 状态。

累计保留主上游 Terra、Grok CAS 目录/诊断/响应审计、DeepSeek 价格/缓存/角色兼容、UTF-16 指纹、分页溢出保护、畸形响应拒绝、上传大小保护及按实际图片数量计费。已合入第二上游的用户密钥摘要与轮换、模型级质量目标及共享缓存预算、独立评分和定时测试通过率保护、恢复预算/证据/遥测、评分和会话亲和回退、QQ 配置压缩/群管理/事务连抽、VM HTTP/WS 独占槽位及独立设置继续保留。共享缓存预算、QQ 连抽和普通账号代理池均不属于退役功能。本项目管理员范围权限、二次验证、账号健康、利润控制、指纹/票据隔离和普通多代理池保持。

### 排除路径与数据库兼容

完整树比对确认主上游缺少的 65 个路径均为批量生图专属；已合入第二上游缺少的 72 个路径仅为 70 个批量生图文件及两个共享账号池迁移/测试。`panel_api_key_auth.go` 仅服务退役的面板批量图片路由，普通 API 密钥鉴权仍保留。混合用途的 `group_repo.go` 和 `wire_gen.go` 只继续排除批量字段和后台依赖，其他行为不变。本阶段无需新删除退役文件，下列路径已逐项核对并明确继续排除。

共享账号池：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

批量生图（末两项仅排除相应代码）：
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`
- `backend/internal/repository/group_repo.go`
- `backend/cmd/server/wire_gen.go`

发布基准中的 354 份 SQL 与 `migrations_runner.go` 共 355 个兼容文件逐字节保持不变；累计新增 21 份 SQL 保留，两份不同文件名的 308 继续按完整名称记账。历史批量生图迁移及校验和兼容记录不变；不操作历史表、记录或冻结余额。普通生图和异步单图入口保持。

### 累计剩余兼容边界

- 迁移 300 的密钥摘要转换和迁移 303 的模型级质量主键不兼容旧进程；不能仅回退镜像，需要协调实例升级及数据库备份/回退。通过率保护也必须在全部服务实例支持后启用。
- 有 VM 绑定时，停用桥接或回退旧版本前必须解绑并恢复母账号和影子账号原代理。固定 vm2api v1.3.225 不支持 compact；CONNECT 白名单外的图片 CDN 访问失败，不绕开独占槽位或改走直连。
- 国产频率型 429 判断依赖额度快照，默认十分钟探测窗口内真实额度耗尽可能暂按秒级冷却重试，刷新快照后恢复额度窗口冷却。

本阶段仅修改工作树，不执行 fetch、git add、commit、push、打标签、发布或服务重启；四组冲突的真实索引阶段保留供外层核对。

### 本阶段验证

- 前端全量 455 个文件、3850 项测试通过；类型检查、完整 ESLint、五项 i18n 检查及生产构建通过。临时依赖符号链接已移除，构建产物仅放在 `/tmp`。
- 后端六个受影响包的 220 个顶层测试函数、535 项测试及子用例全部通过，覆盖配置、处理器、模型目录、仓储保护投影、三路径 429 预算与签名降级、绑定缓存重试、OAuth SSE 聚合和累计兼容边界。Ent schema 测试在隔离源码副本通过；服务生产构建、全仓 integration 标签编译与受影响配置/处理器/仓储/服务包的 `go vet -tags=unit` 通过。integration 检查使用 `-run='^$' -exec=/bin/true`，仅确认测试可编译，不执行数据库测试。
- 同步自动化 113 项（111 通过、2 跳过）、发布辅助 13 项通过；部署安全、网关/简化模式环境、资源、Caddy 及 shell 语法检查通过。
- 后端使用精确 Go 1.27.3 工具链和 `/tmp` 隔离 modfile，将六个本地未缓存的新依赖临时映射至已有缓存版本；仓库依赖及安全升级未降级。因此这些结果是融合行为的兼容验证，不代表正式依赖版本的完整验证。
- 已执行全量后端 unit；18 个包因本地监听/miniredis 受限或 Ent 子进程的 modfile 参数问题未通过，后者已在隔离副本复验通过。没有将全量 unit 报为通过；真实数据库集成及在线漏洞审计未执行。
- 全仓 `golangci-lint` 在 8 分钟限制后超时，没有返回 lint 结果；Ent schema 独立包检查通过且报告 0 issues。受影响包 `go vet` 已通过。
- 历史 SQL/兼容文件、排除检查、源码真实冲突标记、累计差异空白与 31 个改动 Go 文件格式检查通过，决策 JSON 按目标仓库完整 schema 验证通过。真实索引 SHA 和全部冲突 stage 逐字节未变。

## 2026-10-28 最终双上游兼容审查

候选基准为 `origin/main=dfb9c0ee0`，主上游为 `upstream/main=a3298b46e`，第二上游为 `overdraft/sub2api-custom=136ab14d9`；发布累计基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）。本候选相对发布基准累计包含 76 个不同的上游非合并提交（主上游 58 个、第二上游独有 18 个）和本项目版本同步；净差异为 973 个文件、增加 87,594 行、删除 3,765 行及 3 个二进制路径。候选已包含两个上游指针，审查范围涵盖本轮合并及此前全部未发布更新。

### 冲突融合

- `backend/cmd/server/VERSION` 保持 `2026.10.23`；`FORK_VERSION` 保留第二上游的 `v0.2.18-custom.12`。
- `backend/internal/repository/scheduled_test_actions_repo.go` 按模型读取和初始化保护状态，保留模型级组合/全通过决策、统计检测账号级保护与账号分组一致性约束。
- `backend/internal/repository/scheduled_test_repo.go` 保留多模型 `model_ids` 的读写、结果展示证据补水和关闭错误处理。
- `backend/internal/service/account_test_service.go` 同时保留 Agent Identity 智能测试保护与第二上游视觉输入。
- `backend/internal/service/group_quality_fallback_test.go`、`openai_account_scheduler.go` 和 `openai_gateway_scheduling.go` 同时覆盖精确风险账号/compact 门控、账号亲和迁移、预算拒绝和健康容量回退。
- 七处文本冲突均已融合，未发现待解决冲突标记。当前索引没有未合并条目；双方实现通过合并提交父树逐文件比对。

### 本轮排除和保留

本轮第二上游新增的 `backend/migrations/255_retire_shared_account_pool.sql` 及 `backend/migrations/retire_shared_account_pool_integration_test.go` 不进入候选。批量生图专属 UI、API、队列/worker、计费、供应商适配、测试、文档及 ORM 路径按本文件上一节的逐项清单继续排除；混合文件只排除对应实现：`backend/internal/repository/group_repo.go`、`backend/cmd/server/wire_gen.go`、`backend/internal/server/routes/gateway.go`、`backend/internal/service/gateway_usage_billing.go`、`backend/internal/service/usage_billing.go`、`backend/internal/repository/usage_billing_repo.go`、`backend/ent/mutation.go`，不移除普通账号池、普通生图、异步单图或普通 API 密钥鉴权。

发布基准中的批量生图历史迁移 159–169、187、234、`backend/internal/repository/migrations_runner.go` 及 checksum 兼容记录逐字节不变；没有删除历史表、记录或冻结余额。候选新增迁移 247、248、296–318 均保留，包含第二上游的被动规则治理和多模型质量更新。

### 累计剩余风险与验证

- 迁移 300 将 API 密钥改存为摘要并清除含凭据的历史幂等响应；迁移 303、315 改变模型级保护和定时测试状态键，迁移 318 归档配置后退休自定义被动规则及其状态/租约。已运行这些迁移后，单独回退旧二进制不能恢复旧数据库语义；需协调所有实例升级并保留可恢复备份。
- VM 账号绑定需使用支持 compact 的桥接版本，并按需配置图片 CDN 的 CONNECT 白名单；不满足时相应请求会失败。
- 国产频率型 429 判断依赖额度快照，额度耗尽至快照刷新期间可能暂用较短冷却。
- `backend/internal/payment/provider/easypay.go` 继续拒绝非标准回调字段；使用附加字段的支付渠道需改用标准回调或主动查询/对账，不能放宽签名校验。
- `backend/internal/service/image_storage.go` 通过环境代理下载时，只能预检本地 DNS 解析；若代理实际解析到私网目标，代理侧仍可能访问非公网地址。
- `backend/internal/sourceupdater/updater.go` 自动回滚只恢复应用镜像，不回滚已执行的数据库迁移；升级前仍需备份并确认数据库模式兼容。
- `python3 .github/check-upstream-exclusions.py .`、决策 schema、累计 `git diff --check`、历史迁移字节比对和源码冲突标记检查通过。定向 Go 测试未运行：本地工具链需要下载 Go 1.27.3，沙箱网络禁止该下载；此项是验证限制，不是产品风险。


## 2026-10-29 第二上游文本与语义冲突审查

本轮工作树基准为 `origin/main=HEAD=b8816ae2c`，主上游 `upstream/main=a3298b46e` 已在基准内；第二上游推进到 `overdraft/sub2api-custom=3604ba2fc`。按要求只读本地上游引用，不 fetch、暂存、提交、推送、打标签、发布或重启。原索引的 53 个冲突路径及双方 stage 原样保留，工作树中的 70 个文本冲突块逐段融合；七个修改/删除冲突按新的主动保护架构处理，不以整文件 ours/theirs 代替语义审查。

发布累计基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）。累计审阅 82 个不同的上游非合并提交（主上游 58 个、第二上游独有 24 个），包括本轮六个第二上游增量及此前已合并但尚未发布的更新。

### 冲突融合与不变量

- 服务版本仍为 `2026.10.23`，第二上游 `FORK_VERSION` 更新保留。依赖注入与清理移除已退役被动质量服务，保留本项目账号健康管理和 Codex ticket harvester 清理。
- 严格账号分层、实际上游故障证据、响应归属锁定与风险账号/分组路由共同生效：风险指定账号不得被通用回退替换，也不得绕过当前层级；本项目利润、隐私、模型能力、compact 冷却、代理和计费授权限制继续保留。最终准入错误直接返回，不转成等待计划。
- HTTP/WS 的真实上游状态与本项目透明 429 重试耗尽标记同时保留；保留主上游 Gemini 配置重试预算、签名降级独立计数、绑定显式缓存同账号重试及不污染账号健康的语义。
- 保留 OpenAI 工具诊断、请求完整性暂存、WS 首输出缓冲与取消/用量排空；只移除已不存在的被动质量租约引用。原普通 WS 排空测试迁移到独立测试文件。
- 账号全量写入继续在行锁下保留当前 `active_pass_rate_holds`，同时剔除退役 `passive_quality`、`group_quality_targets` 和 trial 元数据。旧管理表单和慢刷新不能解除新保护或恢复旧保护。统计规则仓储的扫描列与新查询一致，并保留关闭错误处理。
- 双方都使用缓存版本 28、内容却不同，融合后提升 API 密钥缓存版本至 29，包含按图片数量计费、密钥摘要与严格分层配置。Ent 保留新 `strict_failover` 字段，重新核对排除批量字段后的默认值下标、排序列下标与 mutation 字段容量。
- 新增小时统计 API 精确登记到全站 `ops.read` 权限；账号范围读取权限不能获取全站统计，未登记接口仍默认拒绝。管理员账号页同时保留工具诊断和新的完整滚动小时统计；渠道监控测试保留 RouterLink 的目标校验，并对齐到新的测试计划页。

### 上游变化及累计行为

本轮第二上游的全部非排除更新保留：主动定时测试与恢复、完整小时保护、模型级通过率、测试时间/TPS 和 HTML 展示、独立账号小时统计、渠道监控历史聚合边界修复、严格故障转移、QQ 名称唤醒与嵌套消息识别。知识截止检查随后由迁移 320 退役；评分、被动规则、统计型测试和客户流量恢复已由最新上游明确退役，迁移 322–324 归档配置并移除旧状态，与主动测试新架构一致，这些不是产品排除项。

累计保留主上游 Terra、Grok 目录 CAS/诊断/响应模型审计、DeepSeek 价格与缓存/角色兼容、管理员范围密钥、UTF-16 指纹、分页与上传边界、真实图片数量计费、OAuth 非流式 SSE 聚合、Gemini 模型声明/目录/重试、模型列表 singleflight 二次缓存和跨平台搜索设置。此前第二上游的密钥摘要/轮换、多模型测试与自动复核、账号亲和、QQ 配置版本/群管理/事务连抽、VM HTTP/WS 独占槽位和独立设置均保留；质量治理遵循本轮主动架构，不恢复已被后续上游替代的评分与被动流量逻辑。本项目权限、二次验证、健康管理、利润控制、票据/指纹隔离及普通代理池继续保留。

### 本轮明确排除的路径

完整路径对照：候选缺少主上游 65 个路径，均为批量生图专属；缺少第二上游 72 个路径，仅为以下 70 个批量生图路径和两个共享账号池路径。`panel_api_key_auth.go` 只服务面板批量图片接口，普通 API 密钥鉴权保留。混合文件仅排除批量依赖或字段，新增严格分层代码保留。

共享账号池：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

批量生图专属路径：
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

混合路径：`backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go`、`backend/ent/migrate/schema.go`、`backend/ent/mutation.go`、`backend/ent/runtime/runtime.go`，仅排除批量任务依赖和 ORM 字段。

发布基准全部历史 SQL 迁移及 `backend/internal/repository/migrations_runner.go` 逐字节不变；本轮新增迁移 319–325 保留。批量生图历史表、记录、冻结余额及 checksum 兼容记录不动，普通生图与异步单图支持继续保留。

### 累计剩余风险

- 迁移 300 的密钥摘要、303/315 的模型级状态键，以及 318/322–324 的质量配置归档和状态表退役不兼容旧进程；需协调全部实例升级并保留数据库备份。自动更新器只回滚镜像，不回滚这些数据库迁移。
- VM 账号的 compact 需要桥接版本支持，图片 CDN 仍受 CONNECT 白名单约束；停用桥接或回退前需解绑并恢复原代理，否则相关请求失败。
- 国产频率型 429 分类依赖额度快照，真实额度耗尽到刷新期间可能短冷却重试。
- EasyPay 仍拒绝非标准回调字段，使用附加字段的渠道须走标准回调或主动查询/对账。
- 图片下载经环境代理时，本机 DNS 预检不能约束代理端的实际解析，代理可能访问本机预检未发现的私网地址。


### 本阶段验证结果

- 前端全量 444 个文件、3,784 项测试通过；类型检查、完整 ESLint 和生产构建通过。首轮发现的旧导航目标断言已修复并全量重跑；依赖链接仅临时用于验证，构建产物位于 `/tmp`。
- 后端三组干净回归去重后 302 个顶层测试、1,029 项测试及子用例通过，覆盖严格分层与风险路由、准入失败、响应所有权、计费组、行锁保护投影、HTTP/WS 429 预算、Gemini 配置重试/签名降级/绑定缓存、主动测试和小时统计，以及权限目录。
- 服务生产构建、全仓 integration 标签编译、受影响服务/仓储/处理器/路由/中间件/启动包的 `go vet -tags=unit` 通过。integration 使用 `-run='^$' -exec=/bin/true`，只证明编译通过，不替代实际数据库测试。
- 两次较宽测试筛选受 httptest/miniredis 本地监听限制而失败，随后对相关无需监听的回归按测试文件或精确名称重跑通过；没有把完整后端 unit 或数据库集成标为通过。
- 验证使用 Go 1.27.3 与隔离临时 modfile，将六个本地未缓存的依赖映射到已有缓存版本；仓库 `go.mod`、`go.sum` 和安全升级未修改。因此后端结果用于融合兼容验证，正式依赖的完整验证与在线漏洞检查仍由外层执行。
- 历史 SQL 和 checksum 兼容记录字节核对、功能排除、真实冲突标记、累计空白和改动 Go 格式检查通过。真实索引的全部 stage 与开始时逐字节一致；只解决工作树，不清除外层要求保留的冲突索引。


## 2026-10-29 最终双上游兼容复核

本阶段开始时，外层已生成候选合并提交 `98ddfc242`，父提交为 `origin/main=b8816ae2c` 与 `overdraft/sub2api-custom=3604ba2fc`；主上游 `upstream/main=a3298b46e` 已包含。工作树和真实索引没有未合并条目，前阶段 53 个冲突路径通过合并父树继续核对。本阶段没有 fetch、git add、commit、push、打标签、发布或重启，真实索引保持原样。

累计复核仍覆盖 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）以来 82 个不同的上游非合并提交（主上游 58 个、第二上游独有 24 个），包括此前已经合并但尚未发布的更新。按第二上游最终树保留严格账号分层、主动定时测试、模型级通过率、完整小时统计、监控历史聚合、QQ 交互、VM 桥接、密钥摘要/轮换和账号亲和；评分、被动保护和统计型测试按第二上游后续提交退役，不将这些架构替换误判为产品排除。

### 本阶段补齐的语义兼容

- `backend/internal/service/gateway_scheduling.go`：通用网关的非批量调度入口及风险指定账号入口，实时准入或代理槽位获取错误直接返回；不再把主动保护拒绝或数据库错误转换成成功的并发等待计划。普通槽位繁忙仍可等待；风险账号不得被通用回退替换，严格层级和原计费分组约束保持。新增回归先复现了返回 nil 错误的失败，修复后两种调度配置均通过。
- `backend/internal/repository/account_repo.go`、`account_protection.go`：全量写入在既有行锁下保留当前 `active_test_model_holds` 与 `active_test_all_models_paused`，与 `active_pass_rate_holds` 一致；创建/复制、单条及批量 JSONB 补丁不得复制、注入或清除这些受管投影。旧表单和慢刷新不能恢复过期模型保护或清掉新保护，专属主动测试写入与恢复保持。全量覆盖和补丁回归均先复现失败，再验证修复；数据库集成用例也补齐了这些字段。
- 复核 API 密钥缓存版本 29 同时携带图片数量计费、严格分层及摘要凭据，Ent 分组默认字段下标全部对应；小时统计仍精确要求全站 `ops.read`，普通账号读取权限不能读取全站统计。

### 排除与迁移兼容

候选缺少主上游 65 个路径，均为批量生图专属；缺少第二上游 72 个路径，仅为上一节逐项列出的 70 个批量生图专属路径及两个共享账号池路径。共享账号池继续明确排除 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go`。面板 API 密钥中间件只服务批量图片接口，普通 API 密钥鉴权保留。

除上一节 70 个专属路径外，本阶段还逐项扫描并确认以下混合文件中的批量生图依赖、字段、入口、计费、配置或专属测试片段已排除，文件的其他功能保留：

- `backend/cmd/server/wire.go`
- `backend/cmd/server/wire_gen.go`
- `backend/cmd/server/wire_gen_test.go`
- `backend/ent/client.go`
- `backend/ent/ent.go`
- `backend/ent/group.go`
- `backend/ent/group/group.go`
- `backend/ent/group/where.go`
- `backend/ent/group_create.go`
- `backend/ent/group_update.go`
- `backend/ent/hook/hook.go`
- `backend/ent/intercept/intercept.go`
- `backend/ent/migrate/schema.go`
- `backend/ent/mutation.go`
- `backend/ent/predicate/predicate.go`
- `backend/ent/runtime/runtime.go`
- `backend/ent/schema/group.go`
- `backend/ent/tx.go`
- `backend/internal/config/config.go`
- `backend/internal/config/config_test.go`
- `backend/internal/handler/admin/group_handler.go`
- `backend/internal/handler/admin/group_handler_simple_mode_test.go`
- `backend/internal/handler/dto/mappers.go`
- `backend/internal/handler/dto/types.go`
- `backend/internal/handler/gateway_model_allowlist_listing_test.go`
- `backend/internal/handler/handler.go`
- `backend/internal/handler/security_audit_media_submit_test.go`
- `backend/internal/handler/security_audit_order_test.go`
- `backend/internal/handler/wire.go`
- `backend/internal/repository/api_key_repo.go`
- `backend/internal/repository/group_repo.go`
- `backend/internal/repository/usage_billing_repo.go`
- `backend/internal/repository/usage_billing_repo_unit_test.go`
- `backend/internal/repository/wire.go`
- `backend/internal/server/api_contract_test.go`
- `backend/internal/server/middleware/api_key_auth.go`
- `backend/internal/server/middleware/group_model_allowlist_test.go`
- `backend/internal/server/router.go`
- `backend/internal/server/routes/gateway.go`
- `backend/internal/server/routes/prompt_audit_route_coverage_test.go`
- `backend/internal/server/routes/user.go`
- `backend/internal/service/admin_group.go`
- `backend/internal/service/admin_group_duplicate.go`
- `backend/internal/service/admin_group_duplicate_test.go`
- `backend/internal/service/admin_service.go`
- `backend/internal/service/admin_service_group_test.go`
- `backend/internal/service/api_key_auth_cache.go`
- `backend/internal/service/api_key_auth_cache_impl.go`
- `backend/internal/service/group.go`
- `backend/internal/service/usage_billing.go`
- `backend/internal/service/wire.go`
- `deploy/docker-compose.dev.yml`
- `frontend/src/api/index.ts`
- `frontend/src/components/layout/AppSidebar.vue`
- `frontend/src/components/user/dashboard/UserDashboardQuickActions.vue`
- `frontend/src/i18n/locales/en/admin/overview.ts`
- `frontend/src/i18n/locales/en/common.ts`
- `frontend/src/i18n/locales/en/dashboard.ts`
- `frontend/src/i18n/locales/en/index.ts`
- `frontend/src/i18n/locales/en/landing.ts`
- `frontend/src/i18n/locales/zh/admin/accounts.ts`
- `frontend/src/i18n/locales/zh/admin/overview.ts`
- `frontend/src/i18n/locales/zh/common.ts`
- `frontend/src/i18n/locales/zh/dashboard.ts`
- `frontend/src/i18n/locales/zh/index.ts`
- `frontend/src/i18n/locales/zh/landing.ts`
- `frontend/src/router/index.ts`
- `frontend/src/types/index.ts`
- `frontend/src/views/admin/DashboardView.vue`
- `frontend/src/views/admin/GroupsView.vue`
- `frontend/src/views/admin/__tests__/GroupsView.codexManifest.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.duplicate.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.strictFailover.spec.ts`

发布基准的 354 份 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 个兼容文件逐字节不变。累计新增 33 份 SQL 均保留；两份 308 迁移以完整文件名独立记账。历史批量生图迁移及 checksum 兼容记录保持，不删除历史表、记录或冻结余额；普通生图、异步单图任务和普通账号/代理池继续保留。

累计剩余风险仍为上一节列出的数据库模式回退边界、VM 桥接版本和 CONNECT 白名单、国产 429 额度快照延迟、EasyPay 非标准回调限制及代理端 DNS 的图片下载边界；本阶段修复的准入与模型保护问题不再列为剩余风险。


### 最终复核验证

- 新增失败回归先复现网关吞掉准入拒绝、旧快照恢复模型保护和补丁注入受管字段；修复后，网关/严格分层/风险路由/429/WS、仓储保护投影、权限与通用调度回归共 121 个顶层测试、358 项测试及子用例全部通过。
- 后端生产构建、全仓 integration 标签编译、受影响 service/repository 包的 `go vet -tags=unit` 通过。integration 使用 `-run=^$ -exec=/bin/true`，仅确认编译，不代表实际数据库集成执行。
- 同步自动化 113 项检查中 111 通过、2 跳过。前阶段前端 444 个文件、3784 项测试及类型检查、lint、构建通过；本阶段未修改前端，未重复执行这些检查。
- 本阶段使用 Go 1.27.3 与前阶段隔离临时 modfile，六个未缓存依赖仍映射到已有缓存版本；仓库依赖与安全升级未修改。正式依赖的完整验证、实际数据库集成及在线漏洞检查仍由外层执行，不将其记为已通过。
- 全仓真实冲突标记、累计空白、改动 Go 格式、功能排除、355 个历史兼容文件字节比对及指定决策 schema 检查通过。真实索引 SHA256 保持 `848694b1ce3e0d6b11e5f084fb855b97cb999a8c242cde38a64a1f016619788c`，不存在未合并索引条目；留下 8 个未暂存文件供外层审查。


## 2026-10-29 集中修复（第 3/3 轮）

本轮完整失败清单只有前端依赖安全审计，独立日志列出 GHSA-83rm-6c8r-g728 的三个 Vue I18n 依赖报告及 GHSA-qr28-fpjm-wq7f 的 URI 解码报告。Release 工作流、打包和发布元数据在外层上一轮已通过，本轮补充补丁输入回归后 14 项测试通过。

- 删除未使用的 `@lobehub/icons` 依赖及其 533 个不可达锁文件快照，消除唯一引入 `decode-uri-component` 的链路。ModelIcon/ProviderIcon 使用仓库内 SVG 路径，图标功能保留；所有保留包的版本、integrity 和依赖边保持原样，仅 shared 引用增加补丁标识。
- npm registry 在本轮沙箱内返回 DNS `EAI_AGAIN`，修复版本未缓存。对 `@intlify/shared@9.14.5` 的全部五种 JS 实现回补 srcdoc 属性名中和，使用 pnpm 哈希锁定补丁；项目既有 ESM runtime 入口使用此实现。三个精确公告例外到期日为 2026-11-28，不使用 `origin: upstream` 的免到期策略。后续迁移到 >=11.4.14 时应一起删除补丁和例外；独立 global/browser 内嵌包不在补丁范围，不能切换到这些入口。
- 两个 Dockerfile 在锁定安装前复制补丁；Release 所执行的 `pnpm build` 包含攻击样例回归。六个攻击样例先全部失败，补丁后通过；普通富文本/插值、56 项 i18n 测试、类型检查、审计校验器 9 项测试、干净临时目录的离线锁定安装及五种 shared 入口攻击复查通过。
- 原始审计报告与当前锁文件的离线核对通过；实际 `pnpm audit --prod --json` 因 `getaddrinfo EAI_AGAIN registry.npmjs.org` 无法完成，不能视为在线审计成功。完整前后端及在线安全验证由外层重跑。

本轮没有新增功能排除或未解决冲突。功能排除检查通过，后端、全部历史 SQL 和校验和兼容记录未修改。没有 fetch、提交、推送、打标签、发布、服务重启或密钥访问。补丁范围与退出计划见 `frontend/patches/README.md`。

本轮最终补充验证：完整 ESLint 和 `pnpm build`（i18n 安全回归、类型构建及 Vite 生产构建）通过；实际生成的 vendor-i18n chunk 包含 srcdoc 中和补丁。最终 diff 空白检查通过，未改动后端及历史数据库兼容文件。


## 2026-10-31 主上游文本与语义冲突审查（第 1/3 轮）

本阶段基于 `origin/main=HEAD=d3901d54b`，处理已经开始的 `upstream/main=d851a3847` 合并；第二上游指针为 `overdraft/sub2api-custom=e4f28e7d6`。累计发布基准是 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`），覆盖候选中的 90 个不同上游非合并提交（主上游 66 个、此前已合入第二上游独有 24 个），并审阅本项目未发布修复。本轮主上游增量为 8 个非合并提交。

本任务仅处理主上游阶段。另已阅读第二上游自 `3604ba2fc` 起的 11 个独有非合并提交及两个合并提交的差异：QQ 站内聊天/知识/查询执行、定时复核与全通过进度、严格层级耗尽重试、模型字段歧义拒绝、删除账号结果过滤、访问控制/分组兜底，以及账号亲和/Codex 身份扩展的后续退役等，留给外层第二上游合并阶段处理，不把尚未合入的增量误报为产品排除或已保留功能。

### 冲突和升级衔接

- 逐段解决 `.gitignore`、`backend/cmd/server/wire_gen.go`、`backend/internal/handler/wire.go`、CORS 实现及测试、前端 package/lockfile 和支付套餐测试共 8 个文件的冲突，未整体选择任一侧。
- 依赖注入保留带配置的代理仓储、GPT Direct、QQ 和定时测试服务，同时接入 MCP 仓储/服务/处理器及全会话撤销；`ProvideUserHandler` 仍接收定时测试服务。批量生图依赖没有恢复。
- CORS 同时保留 `If-Match`、`X-QQBot-Section`、所有 QQ 版本响应头及 `MCP-Protocol-Version`、`MCP-Session-Id`、`WWW-Authenticate`；OAuth 公共端点例外仍只匹配精确路径。已有回归补充断言两类请求头共同存在。
- MCP 默认关闭，配置固定 URL 后启用；仍通过私有路由复用管理 API 的所有权、二次验证、模式门控和审计，OAuth 绑定资源、PKCE、授权范围、只读、撤销及重放检测保持。普通/受限管理密钥认证没有被 MCP 替代；返回结果继续删除密钥和凭证，创建密钥只在成功结果的指定位置返回一次。
- Vue I18n 与消息编译器完整升级到 11.4.16，保留固定 runtime 入口与现有 srcdoc 攻击回归；删除 9.14.5 临时补丁、补丁说明和三个对应审计例外。两份 Dockerfile 同步删除失效补丁 COPY；发布辅助测试支持没有补丁的配置，并继续检查声明与锁文件对应关系。删除 Vitest 中过时的 JIT define；支付套餐继续按真实消息编译断言。
- 锁文件只保留可达依赖，未恢复本项目已删除的未使用 `@lobehub/icons` 依赖；上游 decode-uri-component 安全 override 保留。CI/安全/发布工作流使用 Node 24，两份构建镜像也使用 Node 24。

累计保留 Terra、Grok 目录 CAS/诊断/响应模型审计、DeepSeek 定价/缓存/角色、UTF-16 指纹计费、分页与上传边界、真实图片数量计费、Gemini 目录/声明模型/重试、模型列表二次缓存和 OAuth SSE 聚合。已合入第二上游的严格账号分层、主动定时测试、模型级通过率保护、完整小时统计、监控历史、用户密钥摘要/轮换、账号亲和、QQ 配置/群管理/事务连抽、VM HTTP/WS 独占槽位及上游计费限流保持。本项目权限、二次验证、账号健康、利润控制、票据/指纹隔离及普通代理池保持；主动架构已替代的评分与被动保护不恢复。准入错误不转为等待计划、风险指定账号和原计费分组约束、受管保护投影防旧快照覆盖的回归仍通过。

### 本轮明确核对的排除位置

主上游缺少的 65 个路径全部属于批量生图；已合入第二上游缺少 72 个路径，其中 70 个属于批量生图，两个属于共享账号池。以下专属文件继续缺席；两个混合 Wire 文件只排除批量生图注入，其他服务均保留。

共享账号池：

- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

批量生图：

- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`
- `backend/cmd/server/wire_gen.go`
- `backend/internal/handler/wire.go`

发布基准的 354 份 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 个兼容文件逐字节不变；累计新增 34 份 SQL 保留，包含本轮 `249_mcp_oauth.sql`，两份 308 仍按完整文件名独立记账。批量生图历史 SQL 与 checksum、历史表、记录和冻结余额均不删除或改写。普通生图和异步单图入口继续保留。

### 累计剩余风险

- 累计迁移 300 的密钥摘要、303/315 的模型级状态键及 318/322–324 的质量配置归档和旧状态表退役不兼容旧进程；自动更新器仅回滚镜像，升级需协调所有实例并保留数据库备份。
- VM 账号的 compact 依赖桥接版本支持，图片 CDN 受 CONNECT 白名单约束；停用或回退桥接前未解绑并恢复原代理会导致相关请求失败。
- 国产频率型 429 分类依赖额度快照，实际额度耗尽至快照刷新期间仍可能按短冷却重试。
- EasyPay 拒绝非标准回调附加字段，使用该类字段的渠道仍需标准回调或主动查询对账。
- 图片下载经环境代理时，本机 DNS 预检不能约束代理端实际解析，仍存在代理解析到私网地址的访问边界。

### 验证和 Git 边界

- 定向配置、MCP 服务/仓储、CORS、机器凭证与 step-up、严格分层、风险准入、受管投影和管理员设置回归：91 个顶层测试、320 项测试/子用例通过。使用 Go 1.27.3 和隔离临时 modfile，将六个未缓存依赖映射到已有缓存版本；仓库 go.mod/go.sum 安全升级未降级。
- 配置、服务、仓储、中间件和管理员处理器五个包的 integration 标签编译通过，使用相同隔离临时 modfile；`-run=^$ -exec=/bin/true` 仅验证编译，不代表实际数据库集成执行。
- 完整前端 ESLint 通过。实际新版本依赖安装、前端测试及完整后端 MCP/构建检查已尝试，Vue I18n 11.4.16 与 MCP SDK 1.4.1 未缓存且 registry DNS 不可达；没有使用旧依赖测试冒充新依赖通过。较宽后端用例中的端口监听失败也已收集。正式依赖的完整验证与真实数据库集成仍须由外层执行。
- 同步自动化 113 项中 111 通过、2 跳过，发布辅助 14 项通过；部署安全、网关环境、运行时资源、简易模式环境与 Caddy 缓存测试通过。Apple container 测试因缺少 macOS `plutil` 未完成。
- 排除检查、355 份历史兼容文件字节比对、改动 Go 语法/格式、完整冲突标记和累计空白检查通过；用临时索引和临时对象目录构建候选检查，真实索引及所有冲突 stage 保持不变，供外层暂存。
- 本轮没有 fetch、git add、commit、push、标签、发布或服务重启。工作树文本及语义冲突已处理，`conflicts` 为空；索引的 U 状态按要求保留。


## 2026-10-31 第二上游集中冲突修复

本轮继续审查 `origin/main=d3901d54b`、已合入主上游 `upstream/main=d851a3847` 和 `overdraft/sub2api-custom=e4f28e7d6`，累计发布基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）。两个上游自发布基准以来共有 101 个去重非合并提交；累计评估包含前次同步后尚未发布的更新，不以本轮新增提交数代替发布范围。`VERSION` 保持本项目的 `2026.10.23`，第二上游的 `FORK_VERSION=v0.2.19-custom.8` 保留。本轮没有 fetch、暂存真实索引、commit、push、标签、发布或重启服务。

### 合并内容和冲突处理

- 逐段核对 56 个冲突路径及 97 个文本冲突块。批量生图的两个 modify/delete 文件按产品规则删除；QQ 举报功能随第二上游退役，旧排队处罚取消，保留历史记录、普通群管理和只读原文查询。其余业务更新完整保留。
- 第二上游的严格分层在同一请求内耗尽明确失败的账号后进入下一层，增加未分层账号末层、真实流读取故障证据和利润门提前准入；基础设施错误、未知状态、并发繁忙不构成跳层依据。保留本项目风险指定账号/分组、准入错误不得转等待计划、请求完整性、健康/并发、Codex 打票和 VM 专属传输边界。
- 保留管理员配置的账号不可用分组回退：先原分组、再分组回退、再个人 API key 回退。分组回退按原分组计费与订阅，个人回退按目标分组计费；利润门采用相同的计费身份。新增风险路由回归，风险指定请求禁止任一通用回退。WebSocket 逐轮核对原分组恢复及 owner-bound 状态。
- 第二上游退役其自定义身份/亲和与计费限流时，和本项目活跃功能发生语义冲突。恢复自动合并删除的账号亲和 CAS、单机多窗口、Mac TLS/会话缓存、HTTPS 代理、票据/Cookie 连接池隔离、智能测试同源传输、计费上限与探测联动；兼容官方 off/device/session/full 模式。新迁移 `329_retire_custom_routing_identity_and_rate_limit.sql` 保留序号但不清除本项目仍生效的策略、种子、探测及上限，回归验证其数据保留和幂等性。
- 保留 Grok 目录与 metadata 的最新行锁列，避免旧管理表单覆盖受管快照；保留投影和保护策略写入限制。受限管理员的成员关系写入按计划锁先于账号锁，继承外层事务；兼容新成员锁接口和本项目旧保护锁适配器，保留完整的受限管理操作场景并补齐真实迁移测试依赖，避免重复建表。
- 设置解析、读取、更新和前端同时保留本项目网关超时、粘性逃逸、平台开关、掩码打票代理与第二上游大陆网页访问开关。大陆限制默认关闭，仅限 `/`、`/login`、`/home`，使用受信代理解析和 no-store 响应，不改变 API 鉴权。
- 完整保留 QQ 站点知识、用户绑定身份的价格/渠道/活动只读查询、管理员试问、工具能力提示、有限重试和执行诊断；保留连续完整成功轮次恢复、模型独立进度、删号结果过滤、上游认证失败测试重试、渲染就绪/安全错误与账号质量手动恢复。
- 新增分组回退 ORM 字段时按排除批量生图后的字段顺序修正 runtime descriptor、迁移索引和 mutation 容量，继续保留普通生图及异步单图任务。移除混合回退测试中重新带入的批量生图结算测试和前端测试中的专属字段；IP 数据版权说明仅去除行尾空格，声明原文保留。

### 累计未发布范围

保留上轮全部 MCP OAuth 管理能力、PKCE/资源/范围/只读/撤销/重放防护、受限管理权限/二次验证/审计、SDK 安全升级和 Vue I18n 11/依赖安全修复；保留 Terra、Grok 目录 CAS/诊断/响应模型审计、DeepSeek 定价/缓存/角色、UTF-16 指纹计费、分页与上传边界、按真实图片数量计费、Gemini 目录/声明模型/重试、模型列表二次缓存、OAuth SSE 聚合。第二上游累计严格分层、主动定时测试、模型级通过率、完整小时统计、监控历史、用户密钥摘要与轮换、普通代理池、QQ 配置/群管理/事务连抽和 VM HTTP/WS 独占槽位继续有效。已由主动架构替代的评分和被动保护不恢复。

发布基准的 354 份 SQL 与 `backend/internal/repository/migrations_runner.go` 逐字节不变；累计新增 39 份 SQL。本轮新增 326–330，329 为本项目策略保留兼容槽位，其他迁移保留第二上游行为。批量生图历史迁移、checksum、历史表、记录及冻结余额均不删除或改写。旧部署未结批量任务仍需用旧版本完成或取消并核对余额；新版本不运行旧队列或自动退款。

### 本轮明确排除路径

与两个上游逐路径核对：主上游缺失的 65 个文件全部属于批量生图；第二上游缺失的 72 个文件中，70 个属于批量生图、2 个属于共享账号池。其他第二上游文件均保留。共享账号池专属路径：

- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

批量生图专属文件及混合文件中的专属代码（混合文件其余实现保留）：

- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`
- `backend/cmd/server/wire_gen.go`
- `backend/ent/migrate/schema.go`
- `backend/ent/mutation.go`
- `backend/ent/runtime/runtime.go`
- `backend/internal/service/api_key_auth_cache_impl.go`
- `backend/internal/service/group_unavailable_fallback_test.go`
- `frontend/src/views/admin/__tests__/GroupsView.strictFailover.spec.ts`

### 累计剩余产品风险

- 累计迁移 300 的密钥摘要、303/315 的模型级状态键及 318/322–324 的质量配置归档与旧状态表退役不兼容旧进程；仅回滚镜像不能回退数据库，升级应协调实例并保留备份。
- VM 账号 compact 需要兼容桥接版本，图片 CDN 受 CONNECT 白名单限制；停用桥接前未解绑并恢复原代理会导致相关请求失败。
- 国产 Coding Plan 频率型 429 分类依赖额度快照，真正额度耗尽到快照更新前仍可能按短冷却重试。
- EasyPay 对非标准回调附加字段执行严格拒绝，相关渠道需要标准回调或主动查询对账。
- 图片经环境代理下载时，本机 DNS 预检不能约束代理端最终解析，代理解析到私网仍存在访问边界。

### 验证记录

后端分组回退/原分组计费、严格分层、风险路由、计费限流、Grok 锁定快照与 Codex 指纹定向回归通过；服务/仓储/QQ/迁移包 integration 标签编译通过，未宣称执行真实数据库集成。完整前端 ESLint 通过；QQ 知识/只读查询/能力提示与输入验证的纯逻辑回归通过。后端定向测试使用 Go 1.27.3 及隔离临时 modfile 的六个缓存依赖映射；仅服务/仓储等不依赖 MCP SDK 的测试中去掉未缓存 SDK/jsonschema 的临时根依赖，仓库 go.mod/go.sum 没有降级或删依赖。

修复新旧锁接口兼容后，已重跑分组回退、严格分层、受限管理事务、保护/亲和、自动重试、计费上限、Grok 与指纹的合并回归，服务及仓储包全部通过。渲染服务与测试文件的 Node 语法检查通过。

正式依赖构建、完整前端类型/测试/构建、真实 PostgreSQL 集成及需监听的 QQ 协议用例仍由外层验证；实际尝试记录了未缓存依赖和沙箱监听失败，未使用旧依赖测试冒充正式版本通过。本地 golangci-lint 的解析器不能读取 Go 1.27 导出格式，完整后端 lint 交由外层执行。这些执行限制不列作产品风险。排除检查、真实冲突标记、累计空白检查以及临时索引候选验证均须通过，真实索引和全部 :2/:3 保持不动。

## 2026-10-31 最终双上游兼容审查

最终候选为 `1bd047475`，已经包含主上游 `d851a3847` 和第二上游 `e4f28e7d6`；项目基准为 `origin/main=d3901d54b`。本阶段开始时工作树干净、真实索引没有未合并条目：前面两阶段的合并提交由外层完成，本阶段没有可保留或清除的 :2/:3，也没有修改真实索引。只补充本审查记录，未 fetch、git add、commit、push、打标签、发布或重启服务。

累计范围仍从正式发布 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）起算：两个上游共有 101 个去重非合并提交，候选相对发布树涉及 1131 个路径。覆盖此前尚未发布的 MCP OAuth、管理员范围密钥与二次验证、安全依赖升级、Terra/Grok/Gemini/DeepSeek、按实际图片数量计费、UTF-16 计费指纹、分页上传边界、用户密钥摘要/轮换、主动质量管理、QQ 和 VM 更新，以及本项目同步验证、远程失败修复、发布累计窗口和通知兼容修复。

### 最终语义核对

- 再次比较两上游与当前候选的路径、提交记录及关键实现。前一阶段的 56 个冲突路径已经融合；本阶段没有新增文本冲突，也没有发现需要再次修改的业务语义冲突，没有用整文件 ours/theirs 覆盖已有修复。
- 分组回退保持原分组订阅和计费身份，个人密钥回退才切换计费分组；OpenAI 与通用网关利润门均读取同一计费身份。风险指定账号/分组不能触发通用回退，未知故障、owner-bound 状态和严格分层未确认状态不能授权跨组重试。
- 保留本项目活跃账号亲和、Codex 身份/票据隔离、单机多窗口、Mac TLS/HTTPS 代理、计费上限与探测；329 兼容槽位不会清除这些数据。受限管理员成员修改仍在外层事务中按计划、账号的顺序加锁，自动测试保护的撤销与缓存规则保留。
- 第二上游其余功能继续保留：严格分层及同请求耗尽、账号不可用分组回退、歧义 model 字段拒绝、连续完整成功轮次恢复、模型级通过率、自动复核/重试、删号结果过滤、QQ 知识和绑定身份只读查询/试问/诊断、大陆网页限制、普通代理池和 VM 独占槽位。评分与被动保护遵循第二上游后续主动架构替代结果。

### 排除与数据库兼容确认

重新逐路径确认：候选缺少主上游的 65 个文件全部属于批量生图；缺少第二上游的 72 个文件中，70 个属于批量生图，两个为共享账号池专属的 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go`。具体批量专属路径及混合文件代码位置沿用紧邻上一节的完整清单，本阶段明确继续排除；没有遗漏其他第二上游文件。普通账号池、普通图片生成和异步单图任务继续保留。

再次逐字节核对发布基准全部 354 份 SQL 和 `backend/internal/repository/migrations_runner.go`，355 个兼容文件全部一致；累计新增 SQL 为 39 份。批量生图历史迁移与 checksum 兼容条目不改写，不删除历史表、记录或冻结余额。已经运行过旧批量队列的部署仍须在升级前用旧版本结束或取消未终结任务并核对余额，新版本不会代为结算。

### 本阶段验证及剩余风险

重新执行的核心服务/仓储合并回归、连续成功轮次/渲染错误分类/model 字段/大陆网页限制回归、QQ 知识/只读查询纯逻辑回归均通过。同步自动化 113 项中 111 项通过、2 项条件跳过；发布工具 14 项通过；部署安全、网关环境、运行资源和 Caddy 检查通过。后端定向回归使用 Go 1.27.3 和既有 `/tmp/sub2-service.mod` 的隔离缓存映射，不代表正式依赖完整验证，仓库依赖清单没有改写。

正式依赖完整构建、完整前端类型/测试/构建、安全审计和真实数据库集成仍由外层完整验证集执行。本阶段已实际尝试正式依赖检查，未缓存模块的只读缓存错误没有被记作通过；扩大 Grok 回归时需监听的用例和缺少 Playwright 的渲染测试也没有被记作通过。这些验证边界不进入产品风险。

累计剩余产品风险与上一阶段一致：密钥摘要和质量状态迁移不支持仅回滚旧镜像；固定 VM 桥接不支持 compact 时保留 404，解绑前停桥接会中断请求；Coding Plan 429 分类存在额度快照窗口；EasyPay 非标准回调字段会被拒绝；环境代理解析目标到私网时，本地 DNS 预检不能约束代理的实际访问。旧批量队列升级前的结束/取消与余额核对要求仍适用。

收尾验证：完整前端 ESLint 通过；定向 Go vet 通过；服务、仓储、QQ、迁移四个包的 integration 标签编译通过（不代表真实数据库集成执行）。渲染服务及两份测试文件的 Node 语法检查通过。临时候选索引的累计空白检查、全树冲突标记扫描、未合并条目检查与功能排除检查通过；真实索引摘要未变。决策 JSON 已按仓库完整 schema 校验通过。

## 2026-11-02 主上游集中冲突修复

本阶段将主上游 `upstream/main=4a4a83ee5` 合入 `origin/main=5137d439b` 的候选工作树。已阅读两上游提交与差异；候选已合入的第二上游为 `e4f28e7d6`，新出现的 `overdraft/sub2api-custom=5ef57bfb3`（custom.9，执行租约、模型状态、回退预留及 QQ 增强）留给外层后续第二上游合并阶段，本记录不将其宣称为已经合入。累计审查从已发布 `v2026.10.23=23fd58735` 起算，当前候选覆盖两上游 104 个去重非合并提交，其中本次主上游新增三个非合并提交。

### 文本与语义融合

- `backend/internal/repository/account_repo.go` 的 `BindGroups` 使用 `RestrictedFromContext` 区分受限密钥和明确确认过的全权密钥。受限写入继续要求授权事务、按计划先于账号的顺序加锁并清理已脱离分组的质量保护；全权密钥采用普通管理员事务路径，仍保留同样的质量保护和 outbox 原子性。旧分组在锁内读取，不恢复上游锁前快照，避免重复声明及并发失效。
- `frontend/package.json` 与 `frontend/pnpm-lock.yaml` 合并安全升级语义：本项目已包含同一 `follow-redirects >=1.16.2` 覆盖和完整性记录，只保留一份；不恢复已无依赖的 `for-in` 孤立 snapshot。冻结锁文件的离线安装成功，未降级依赖。
- 复核全部 65 个主上游增量文件：53 个逐字节等于上游，其余 12 个保留本项目已有扩展与安全修复。新增的身份/额度/统计读取、费率写入、OpenAI 额度和邀请权限、分组列表/容量权限、受限数据投影、中英文权限标签及 ES2020 兼容修复均保留。
- 全权模式默认关闭、扩权要求显式确认、不能管理管理员密钥自身；密钥的生命周期、IP 限制、限流、审计与幂等身份不丢失。并发策略更新仍用版本条件防止旧请求恢复已撤销的全权。受限额度读取不触发合成模型请求或自动额度重置，shadow 账号同时核对母账号权限。
- 增加全权/普通/受限管理员分组写入的事务边界回归，以及真实数据库集成场景中的全权分组迁移、保留保护、清空分组和 outbox 回滚断言。

### 累计行为与排除核对

累计保留 MCP OAuth 与 SDK 安全升级、管理员范围授权/二次验证/审计、Vue I18n 11、Terra/Grok/Gemini/DeepSeek 更新、按实际返回图片数量计费、UTF-16 计费指纹及分页/上传边界。第二上游已有的严格分层与同请求耗尽、原分组计费的分组回退、个人 API key 回退、主动质量保护/定时测试/连续成功恢复、模型级通过率、用户密钥摘要与轮换、QQ 知识/绑定身份查询/试问/群管理、大陆网页限制、普通代理池和 VM 独占槽位完整保留。本项目仍在使用的账号亲和、Codex 票据/身份隔离、Mac TLS/HTTPS 代理、计费限额及探测联动不被删除。

重新逐路径核对：主上游缺失的 65 个文件均为批量生图；已合入第二上游缺失的 72 个文件中，70 个为批量生图，两个为共享账号池专属的 `backend/migrations/255_retire_shared_account_pool.sql` 与 `backend/migrations/retire_shared_account_pool_integration_test.go`。明确继续排除上一节完整清单中的这些专属文件，并核对混合文件中的路由、注入、配置和 ORM 均无退役功能实现。本阶段没有新增需删除的退役实现。普通账号池、普通生图与异步单图任务保留。

发布基准的全部 354 份 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 份兼容文件逐字节不变；不改写历史批量生图迁移/checksum，不删除历史表、记录或冻结余额。历史批量任务仍须在升级前用旧版本完成或取消并核对冻结余额。

累计尚存的产品边界：密钥摘要和质量状态归档/退役迁移不能只靠回滚旧镜像恢复；VM compact 依赖桥接支持且停桥接前须解绑；Coding Plan 429 分类存在额度快照更新窗口；EasyPay 非标准回调附加字段会被拒绝；环境代理解析图片目标到私网时，本地 DNS 预检不能约束代理端实际解析。这些不是本轮新增冲突。

### 本阶段验证边界

使用仓库要求的 Go 1.27.3 和原始 go.mod/go.sum，管理员权限/服务/仓储/处理器/中间件定向回归共 98 个顶层测试、234 项测试及子用例通过；18 个数据库条件用例跳过，另一个需要本地监听的额度刷新测试因沙箱限制未完成。新增事务边界及账号锁定快照回归通过，定向 Go vet 通过。前端权限界面与国际化五个测试文件、32 项测试通过，完整 ESLint 通过。路由包因 MCP SDK 1.4.1 缓存缺失未完成；这些限制不当作产品风险或已通过检查。未修改依赖清单绕过安全版本。

本阶段只修改工作树，没有 fetch、git add、commit、push、标签、发布或服务重启；真实索引的 :2/:3 保留，外层仍需完成最终双上游合并及完整发布前验证。

收尾结果：前端生产构建（含 vue-tsc 类型检查）通过；严格分层及分组回退定向回归通过；仓储、服务和管理员处理器三个包的 integration 标签编译通过，未宣称真实数据库执行。使用临时索引及临时对象目录完成候选累计空白检查、全树冲突标记扫描和排除检查，真实索引摘要不变，三个冲突文件的九个 stage 条目全部保留。最终决策按仓库九字段 schema 校验通过。

## 2026-11-02 第二上游集中冲突修复

本阶段在主上游已合入的 `d3abe8410` 上融合 `overdraft/sub2api-custom=5ef57bfb3`，项目基准为 `origin/main=5137d439b`。遵照本次授权，仅修改工作树；未 fetch、暂存、提交、推送、打标签、发布或重启服务，真实索引的八个冲突文件及双方 stage 保留给外层。发布累计基准仍为 `v2026.10.23=23fd58735`，覆盖两个上游 105 个去重非合并提交。

### 冲突与语义处理

- `.gitignore` 融合本项目文档白名单和第二上游新增文档；服务版本保留已发布的 `2026.10.23`，`FORK_VERSION` 保留第二上游来源版本 custom.9，不冒充本项目已经发布。
- 个人密钥回退采用第二上游请求内指针状态，保留风险路由目标禁止通用回退的边界。目标组重新准入余额、订阅、额度及 RPM，原子转移分组并发，按目标价格重新预留余额，异步计费携带准入订阅快照。管理员配置的账号不可用分组回退仍保留原组计费和订阅身份，利润门使用相同身份。
- 账号成员变更即使没有脱离已有计划，也刷新新增或移除模型的保护投影；主上游全权管理员与本项目受限密钥事务、计划先于账号的锁顺序及 outbox 原子性继续保留。
- 调度缓存同时保留模型保护、模型归一化及上游计费限流字段，去除重复键。完整账号写入采用锁内的模型状态；合并重复保护逻辑，避免同一 map 被再次删除后丢失保护。旧的显式状态/陈旧快照测试与第二上游模型投影测试均保留，并新增 map 别名回归。
- QQ 集成测试融合旧邀请/奖励命令断言与新增无斜杠命令。Codex 指纹文档同时说明本项目单机多窗口、Mac TLS、账号保护以及第二上游的会话粘性、多代理隔离与 VM 连接清理。

### 保留功能及累计范围

本轮第二上游 181 个增量路径全部纳入：跨实例检测租约与失效写入隔离、检测题软删除及历史结果保留、模型正常/待测/阻断展示、个人密钥回退准入与预留、语音/搜索并发限制、QQ 无斜杠命令和本人只读查询、隐私历史过滤、回复截止预算、群名称缓存，以及更新器检查点持久化与健康目标恢复。未按功能大小或相关性筛除更新。

累计范围还包括此前未发布的 MCP OAuth、管理员范围密钥/全权确认/二次验证/审计、安全依赖升级、Terra/Grok/Gemini/DeepSeek、按实际返回图片数量计费、UTF-16 计费指纹、分页/上传边界、密钥摘要及轮换、主动质量保护和连续成功恢复、严格分层、QQ 运营、普通代理池、VM 专属槽位、大陆网页限制以及同步/发布累计和通知修复。项目已有账号亲和、Codex 身份/票据、Mac TLS、账号保护、计费上限和探测联动继续保留。

### 排除与数据库兼容

重新对照两个上游全部路径：主上游缺失 65 个批量生图文件；第二上游缺失 70 个批量生图文件及两个共享账号池专属文件，无其他缺失文件。本轮明确继续排除前文完整清单中的批量 UI、API、队列、worker、计费、配置、测试、文档及生成 ORM；共享池专属路径仍为 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go`。

本轮还从新增 `docs/custom-features.md` 移除已排除的批量图片面板入口及 `panel_api_key_auth.go` 引用，并明确个人密钥兜底与账号分组兜底的计费区别；其他功能清单条目保留。普通账号池、普通生图和异步单图任务继续支持。

发布基准全部 354 份 SQL 及 `backend/internal/repository/migrations_runner.go` 逐字节不变；累计新增 42 份 SQL，其中本轮新增 331–333。批量生图历史迁移及校验兼容记录、历史表、记录、冻结余额均未删除或改写。

### 累计剩余产品边界

密钥摘要及质量状态归档/退役迁移不能只靠回滚旧镜像恢复；新增检测题归档和执行租约也要求协调旧实例，旧实例不执行租约隔离。VM compact 依赖桥接支持，停桥接前须解绑恢复代理；Coding Plan 频率型 429 分类存在额度快照窗口；EasyPay 非标准回调附加字段会被拒绝；环境代理解析图片目标到私网时，本地 DNS 预检无法约束代理端最终访问。历史批量队列未结任务仍需升级前用旧版本完成或取消并核对冻结余额，新版不自动结算或退款。

### 本阶段验证结果

使用缓存中的 Go 1.27.3 可执行文件及仓库原始 go.mod/go.sum，仓储、服务、QQ、更新器共 66 个顶层定向测试、251 项测试及子用例通过，覆盖模型保护写入、管理员事务、回退准入/并发/订阅快照、原组计费和风险路由、租约取消、本人只读查询、回复预算及更新器恢复。上述四包 Go vet 通过。仓储、服务、QQ、管理员处理器和迁移五包的 integration 标签编译通过，不代表真实数据库执行。

前端七个相关测试文件共 67 项通过；国际化完整性、编译及 HTML 安全检查 12 项通过；完整 ESLint、vue-tsc 与生产构建通过。需 Redis/HTTP 本地监听的用例受沙箱限制，处理器整包受未缓存 MCP SDK 1.4.1 限制；未修改依赖或宣称这些用例通过，完整数据库及发布前验证仍由外层运行。

临时索引验证全树无真实冲突标记、无未合并条目，当前及发布累计差异的空白检查与功能排除检查通过。真实索引摘要不变，八个冲突文件共 24 个 stage 条目全部保留；工作树处理完成但未暂存。完整决策遵循仓库九字段 schema。

## 2026-11-02 最终双上游兼容审查

最终候选 `03ae57f00` 已包含 `upstream/main=4a4a83ee5` 和 `overdraft/sub2api-custom=5ef57bfb3`，项目基准为 `origin/main=5137d439b`。本阶段开始时工作树干净、真实索引没有未合并条目；前两阶段由外层完成合并提交，本阶段不存在需要清除的 :2/:3。本阶段仅补充审查记录，未 fetch、git add、commit、push、打标签、发布或重启服务。

累计范围从已发布 `v2026.10.23=23fd58735` 起算，覆盖两个上游 105 个去重非合并提交、1230 个变化路径；本轮相对 origin/main 涉及 245 个路径。累计涵盖 MCP OAuth 与安全依赖升级、管理员范围授权及全权确认、二次验证与审计、Terra/Grok/Gemini/DeepSeek、按实际返回图片数量计费、UTF-16 指纹、分页与上传边界、密钥摘要及轮换、主动质量治理、严格分层、QQ、VM，以及本项目同步验证、发布累计窗口、失败恢复和通知修复。

### 融合结果复核

- 使用临时对象目录重建两次合并的冲突差异，逐段核对前两阶段处理；未发现新增文本或语义冲突，无需再次修改业务代码。主上游本轮 65 个增量路径中 53 个与上游一致，第二上游 181 个增量路径中 146 个一致；其余路径保留本项目扩展、主上游更新、安全修复及规定的功能排除。
- 个人密钥回退保留请求内状态、目标组余额/订阅/额度/RPM 准入、并发转移、目标价格预留及异步订阅快照；账号不可用分组回退保留原组计费和订阅。风险指定目标、不可迁移的响应归属及未耗尽的严格分层不会被通用回退绕过。
- 全权管理员沿普通管理员事务路径写入；受限密钥仍要求授权事务、计划先于账号的锁顺序及 outbox 原子性。模型保护投影在成员变化后刷新，完整账号写入保留锁内最新状态，调度缓存同时保留模型保护、模型归一化和上游计费限流。
- 第二上游跨实例执行租约及失效写入隔离、检测题软删除和历史结果、模型状态、语音/搜索并发、QQ 无斜杠命令/本人只读查询/隐私过滤/回复截止预算/群名称缓存、更新器检查点和健康恢复全部保留。已有严格分层、主动质量保护、连续成功恢复、自动复核、普通代理池和 VM 槽位继续保留。
- 本项目账号亲和、Codex 票据/身份隔离、单机多窗口及 Mac TLS、账号保护、计费上限与探测联动保留；329 迁移兼容槽位不会清除这些数据。QQ 转账金额边界、绑定复核、双用户有序锁和令牌到期复核等既有安全修复保留。

### 排除与数据兼容

逐路径重新核对两个上游：主上游缺失的 65 个文件均属批量生图；第二上游缺失的 72 个文件中 70 个属于批量生图，另两个为 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go`。无其他上游文件被遗漏。批量生图专属 UI/API/队列/worker/计费/配置/测试/文档/ORM 及面板密钥中间件继续明确排除，专属路径沿用前文完整清单。`docs/custom-features.md` 中批量面板条目继续排除；混合文件的普通图片、异步单图和普通账号池功能保留。

发布基准的 354 份 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 份文件逐字节一致；累计新增 42 份 SQL。历史批量迁移及 checksum 不变，不删除历史表、记录或冻结余额。

### 累计剩余产品风险

- 密钥摘要、质量状态归档及退役迁移不能只靠回滚旧镜像恢复，升级须保留可恢复备份；检测题归档和执行租约要求协调旧实例，旧实例不执行新的租约隔离。
- 旧批量队列未终结任务需升级前用旧版本完成或取消并核对冻结余额，新版本不会自动结算或退款。
- VM compact 取决于桥接支持；停止桥接或回滚旧二进制前必须解绑并恢复原代理，否则绑定账号请求中断。
- Coding Plan 频率型 429 依赖额度快照，额度耗尽到快照刷新前仍可能短冷却重试。
- EasyPay 带非标准附加字段的回调会被拒绝，相关渠道需标准回调或主动查询对账。
- 图片经环境代理下载时，本地 DNS 预检不能约束代理端最终解析；代理解析到私网仍存在访问边界风险。

### 最终阶段验证

使用 Go 1.27.3 和原始 go.mod/go.sum，核心合并回归 331 项、图片计费及 Codex 指纹 68 项、QQ 只读查询/回复预算/转账安全等逻辑回归 91 项测试及子用例通过。相关四包 Go vet 通过，仓储、服务、QQ、管理员处理器及迁移五包 integration 标签编译通过；未将编译当作真实数据库集成执行。两个需本地 HTTP 监听的 QQ 用例因沙箱限制中断，独立逻辑用例重跑通过；没有修改测试绕过业务断言。

前端定向六文件 32 项及构建前国际化 12 项通过，完整 ESLint、vue-tsc 和生产构建通过。同步自动化 113 项中 111 项通过、2 项条件跳过，发布工具 14 项通过。完整后端测试、安全审计及真实数据库集成仍由外层验证集执行，环境执行限制不列为产品风险。

临时索引及临时对象目录检查确认：全树无真实冲突标记、无未合并条目，发布累计空白和功能排除检查通过，真实索引逐字节未变。九字段决策 JSON 已按仓库 schema 校验通过。


## 2026-11-04 主上游集中冲突修复（第 1/3 轮）

当前阶段在 `origin/main=06268df9b` 上处理 `upstream/main=876b96d20` 的合并；真实 MERGE_HEAD 仍为该主上游。第二上游当前为 `653e6397b`，已合入基线为 `5ef57bfb3`。已查阅新增 custom.10 的 432 个路径（Codex 票据、Mihomo、Basispoints 及 Grok 视频计费兼容），该增量由外层后续第二上游合并阶段处理，不属于本阶段的功能排除，也不宣称已合入。没有 fetch、git add、commit、push、标签、发布或服务重启。

累计审查从已发布 `v2026.10.23=23fd58735` 起算，本阶段覆盖主上游及已合入第二上游的 117 个去重非合并提交。本轮主上游新增注册邮箱收件箱身份黑名单、命中普通用户批量禁用与 MCP 授权撤销、普通生图 1K/2K/4K 档位路由及溢出粘性、空 instructions 透传和客户端原值回显、Grok 委派消息正文兼容、Antigravity 旧身份消歧与任务正文保留、Kimi 并发 403 短冷却、CSV 分页与 Retry-After 重试，以及赞助信息更新。

### 文本和语义融合

- 五个冲突文件逐段融合：`scheduler_cache.go` 同时投影账号保护与图片尺寸字段；`openai_account_scheduler.go` 同时保留严格分层、不可迁移响应归属、风险指定路由、个人密钥及账号分组回退和尺寸分流；前端设置 API 与测试同时保留 Codex 输出前重试、票据代理和邮箱黑名单；账号编辑同时保留上游计费探测/限流组件与尺寸配置。
- 额外修复尺寸分流与严格分层的语义交互：显式尺寸不兼容属于能力不足，可以耗尽该严格层；未指定尺寸时仅在当前严格层内尝试后续尺寸偏好，不能把并发繁忙当成允许跳层或分组回退的证据。新增覆盖高级、传统批量负载、传统顺序调度三条路径的回归；修复前九个场景均失败。
- 额外修复尺寸溢出与本项目最终准入绑定的交互：首轮前仍有效的会话归属通过 `PreserveStickyBinding` 传给 handler，传统调度也不会在最终抢槽后覆盖旧绑定；新会话或已清除绑定允许在利润终检后绑定服务账号，不提前绕过利润门。补充已有溢出测试及利润准入回归。
- 邮箱批量禁用保持管理员排除、事务内 MCP 撤销与授权缓存失效；受限管理员密钥按精确路由默认拒绝新入口，完整管理员仍可使用。未扩大已有受限权限。

累计保留 MCP OAuth、管理员范围密钥/全权确认/二次验证/审计、密钥摘要及轮换、Terra/Grok/Gemini/DeepSeek、按实际图片数量计费、UTF-16 指纹、分页/上传边界与安全依赖更新。第二上游已合入的主动质量保护、定时检测/执行租约/软删除/连续成功恢复、模型状态、严格分层、个人密钥目标组重新准入及计费、账号不可用分组回退保留原组计费、QQ 运营及本人只读查询、普通代理池、VM 槽位和更新器恢复全部保留。本项目账号亲和、Codex 票据/身份隔离、Mac TLS、账号保护、计费上限及探测联动继续保留。

### 本轮明确核对的排除位置与数据兼容

主上游缺失的 65 个文件均为批量生图；已合入第二上游缺失的文件中，70 个为批量生图、两个为共享账号池，另有主上游本轮明确删除的赞助图片 `assets/partners/logos/apimart.jpg`，不是功能遗漏。以下专属路径继续明确排除；混合文件中的路由、依赖注入、配置、分组权限/计费、ORM 以及 `docs/custom-features.md` 的批量面板条目也未恢复。普通账号池、普通生图及异步单图任务继续保留。

共享账号池：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

批量生图：
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

发布基准的 354 份 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 份兼容文件逐字节不变；累计新增 42 份 SQL，本次主上游没有新增迁移。历史批量迁移及 checksum 均保留，不删除历史表、记录或冻结余额。

### 累计尚存的产品边界

- 密钥摘要、质量归档/退役等迁移不能仅靠回滚旧镜像恢复；检测题软删除及执行租约要求协调旧实例升级，旧实例不执行新租约隔离。
- 旧批量队列未终结任务仍须升级前由旧版本完成或取消并核对冻结余额，新版不自动结算或退款。
- VM compact 仍依赖桥接能力；停桥接或回滚前未解绑、未恢复代理会中断绑定账号请求。
- Coding Plan 频率型 429 依赖额度快照，实际额度耗尽到快照刷新之间可能继续短冷却重试。
- EasyPay 非标准附加回调字段会被拒绝，相关渠道仍需标准回调或主动查询对账。
- 图片环境代理下载的本地 DNS 预检不能约束代理端最终解析；代理解析到私网仍存在访问边界风险。
- 新邮箱黑名单在其他实例最多延迟正常缓存 TTL（60 秒）生效；首次读取数据库失败时沿用空名单，失败期间无法保证黑名单拦截。

### 本阶段验证结果

Go 1.27.3、原始 go.mod/go.sum 下，六个相关包的 192 个顶层测试、644 项测试及子用例通过，涵盖尺寸/粘性/严格分层、邮箱黑名单、用户禁用、缓存投影、回退和客户端 instructions 回显。仓储、服务、管理员处理器三个包 Go vet 通过；上述三包及 migrations 的 integration 标签编译通过，不代表真实数据库集成执行。第一次扩展定向执行中，Redis 配额投影及一个检测题 HTTP 用例需要监听端口，受环境限制；后续只单独重跑可执行的逻辑回归，未改写这些用例。

使用与本工作树锁文件 SHA256 完全相同的缓存依赖（vue-i18n 11.4.16），前端 13 个文件、343 项测试通过，包含国际化编译、完整性及 HTML 安全回归；vue-tsc、完整 ESLint 和生产构建通过。同步自动化 113 项中 111 项通过、2 项条件跳过。后端完整构建、handler 整包测试和 govulncheck 受未缓存 MCP SDK 1.4.1/x/term 0.47.0 限制，未降低依赖版本，也不将环境限制列为产品风险；完整数据库与发布前验证仍由外层验证集完成。

临时索引及独立临时对象目录中，全树无真实冲突标记、无未合并条目，当前及发布累计差异的空白检查通过；功能排除检查通过。真实索引 SHA256 不变，五个冲突文件的 15 个 stage 条目保留供外层核对和暂存。工作树文本与语义冲突处理完成，尚未暂存或提交。九字段决策按仓库 schema 校验。


## 2026-11-04 第二上游集中冲突修复（第 1/3 轮）

本阶段承接前述主上游候选，融合 `overdraft/sub2api-custom=653e6397b`，基线仍为 `origin/main=06268df9b`，主上游为 `upstream/main=876b96d20`。按本轮明确授权，仅修改工作树，没有 fetch、git add、commit、push、打标签、发布或重启服务；真实索引的冲突双方留给外层临时索引核验。

累计审查覆盖已发布 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 到当前候选的全部未发布窗口，两个上游共 118 个去重非合并提交。除前节所列的邮箱黑名单、图片尺寸分流、管理员权限与 MCP、安全依赖、模型协议、账号质量保护、严格分层、个人密钥、QQ、普通代理池及 VM 更新外，本轮完整保留 custom.10 的 Codex 票据采集、780 票据、备用/固定策略、定向和并行采集、节点学习与诊断、Mihomo 管理/订阅/国家筛选、普通 IP 代理池、Basispoints 模型路由/工具/历史/结构化输出/图片附件与临时图片中继、403 自动禁用或移组、缓存创建计费及 Grok 视频计费兼容。普通 IP 代理池不是已排除的共享账号池。

### 冲突处理及交叉修复

- 39 个真实索引冲突文件逐段融合。依赖注入同时保留账号健康处理器和新增采集服务；移除自动合并产生的重复字段、方法、复合字面量及重复关闭回调，避免重复定义和重复生命周期动作。
- 调度缓存同时保存账号保护、计费探测限流、图片尺寸档位、BPS 与跳过采集字段；仓储 JSON 更新同时保留保护状态和 BPS 403 状态，不用一方 SQL 覆盖另一方。账号创建/修改继续验证保护字段、凭据注入和 BPS 目标组。
- 本项目既有账号级 Enabled/FailClosed、292/332 套餐选择、Cookie 隔离、短 TTL、独立并发调度与诊断历史保留；显式 780 及定向采集使用新引擎。旧调度器同样执行新增采集范围、skip_harvest 与 BPS 模型排除。默认长度保留已有 292 配置，780 可显式启用。调度补全按每账号 FailClosed 判定，compact 使用实际映射模型。
- 新票据热更新缓存使用 CAS；旧票据兼容读取按原短 TTL 裁剪，旧 292 票据缺 Cookie 时不得使用客户端 Cookie 补齐。导出、DTO 和插件目录不泄漏票据、Cookie 或代理凭据。WS 保留 state/Cookie 摘要与 TLS 身份隔离，并在确定 WebSocket 传输后注入票据，避免被误当 SSE。
- 新绑定票据继续执行发送前数据库复核、出口租约和严格响应校验；普通插件、VM、TLS 与原有重试链保留。BPS 的首次发送、附件和修复请求也执行账号保护校验、TLS 选择和有效并发限制，且不进入 Codex 插件或通用 429 重放。完整性严格模式在图片/加密内容被忽略时于发送前拒绝；协议封装和 compact 转换继续支持。
- 设置页票据配置统一由 `CodexTicketSettings.vue` 独立保存，主设置表单省略票据字段，不再相互覆盖；原代理测试与掩码回显保留。后台省略字段沿用已保存值。新增采集及 Mihomo 管理入口对受限管理员密钥默认拒绝，完整管理员可用。
- 回归修复保留业务断言：采集取消测试同时统计 ready 屏障和等待响应两处取消；恢复时间测试使用本地日期构造，验证同日/跨日行为而不依赖机器时区。

### 排除范围与数据库兼容

重新比较两个上游完整树：主上游不存在于候选的 65 个文件全部为批量生图；第二上游不存在于候选的 73 个文件中，70 个为批量生图、两个为共享账号池，另一个 `assets/partners/logos/apimart.jpg` 是主上游明确删除的旧赞助图片。没有把其他第二上游功能作为排除项。

本轮明确排除的共享账号池路径仍为 `backend/migrations/255_retire_shared_account_pool.sql` 与 `backend/migrations/retire_shared_account_pool_integration_test.go`。本轮明确排除的 70 个批量生图专属路径与前节完整清单逐项一致，包含面板密钥中间件；混合文件中 `backend/internal/server/routes/gateway.go`、`backend/internal/handler/wire.go`、`backend/internal/service/wire.go`、`backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go`、配置/权限/计费/生成 ORM、前端路由导航及 `docs/custom-features.md` 的批量实现继续不恢复。普通账号池、普通生图和异步单图任务均保留。

发布基准的 354 份 SQL 及 `backend/internal/repository/migrations_runner.go` 共 355 份兼容文件逐字节不变。累计新增 43 份 SQL，本轮新增 `334_restore_codex_ticket_harvesting.sql`，以 `ON CONFLICT DO NOTHING` 保留已有设置。历史批量迁移及 checksum 均保留，不删除历史表、记录或冻结余额。

### 累计尚存的产品边界

- 密钥摘要、质量归档/退役等迁移不能仅靠回滚旧镜像恢复；检测题软删除及执行租约要求协调旧实例升级，旧实例不执行新租约隔离。
- 旧批量队列未终结任务仍须升级前由旧版本完成或取消并核对冻结余额，新版不自动结算或退款。
- VM compact 仍依赖桥接能力；停桥接或回滚前未解绑、未恢复代理会中断绑定账号请求。
- Coding Plan 频率型 429 依赖额度快照，实际额度耗尽到快照刷新之间可能继续短冷却重试。
- EasyPay 非标准附加回调字段会被拒绝，相关渠道仍需标准回调或主动查询对账。
- 图片经环境代理下载的本地 DNS 预检不能约束代理端最终解析；代理解析到私网仍存在访问边界风险。
- 邮箱黑名单在其他实例最多延迟正常缓存 TTL（60 秒）生效；首次读取数据库失败时沿用空名单，失败期间无法保证拦截。
- 启用票据严格响应检查后，拒绝不匹配正文时上游可能已执行并收费；该路径不自动重放，也无法撤销上游费用。
- BPS 临时图片中继使用不可猜测 URL 作为访问凭证；持有完整链接者在有效期内可以读取图片，链接泄漏仍会暴露内容。

### 本阶段验证结果

使用 Go 1.27.3 与原始 go.mod/go.sum：服务包 393 项定向顶层回归及新增两项 BPS 保护测试通过；并行采集取消回归连续 50 次通过。Basispoints 189 项、Mihomo 76 项可执行测试通过；仓储票据/采集/BPS、DTO 账号脱敏、config、adminaccess 全套及压缩请求体边界和传输诊断检查通过。服务、仓储、config、adminaccess、Basispoints、Mihomo、DTO 七包 Go vet 通过；服务、仓储、migrations 的 integration 标签编译通过，不代表真实数据库集成执行。全树 Go 语法、重复声明、重复结构字段与复合字面量检查通过。

前端 22 个文件、315 项测试通过，包括采集/Mihomo/BPS、账号编辑、设置保存、国际化完整性/编译/HTML 安全；类型检查、完整 ESLint 和生产构建通过。已修复测试暴露的业务兼容问题、并发测试计数竞态和时区依赖，没有删除双方测试或放宽核心断言。

部分测试需要沙箱不可用的本地监听或外部服务；管理员处理器及完整路由编译还需要未缓存的 x/term v0.47.0 和 MCP SDK v1.4.1。外层仍须运行完整验证集，以上编译、定向测试不替代完整 CI、安全审计和真实数据库集成；这些执行条件不作为产品风险或 blocked 理由。

临时索引与独立对象目录检查确认候选无真实冲突标记、无未合并项，累计空白及功能排除检查通过；真实索引 SHA256 不变，39 个文件的 109 条冲突阶段记录仍保留。历史迁移/checksum 再次逐字节核验无变化。最终九字段决策按仓库 JSON schema 校验。


## 2026-11-04 最终双上游兼容审查（第 1/3 轮）

本阶段审查外层已合成的 `fe18006cc`：`origin/main=06268df9b`、`upstream/main=876b96d20`、`overdraft/sub2api-custom=653e6397b`。进入本阶段时工作树干净、真实索引没有未合并条目；前两节的 stage 保留记录描述的是各自修复阶段，不代表最终阶段仍有这些条目。本阶段没有 fetch、git add、commit、push、标签、发布或服务重启。

累计范围仍从已发布 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起算，覆盖 118 个去重非合并上游提交。逐项复核前两阶段的合并差异、冲突记录、票据/WS/BPS/调度/设置保存融合，并保留邮箱黑名单、尺寸分流、空 instructions 回显、MCP 和管理员范围授权、安全依赖、模型与图片计费兼容、主动质量保护、严格分层、个人密钥与分组回退、QQ、普通代理池、VM，以及 custom.10 的票据采集、Mihomo、Basispoints 和 Grok 视频计费。没有以大小或相关性为由排除其他第二上游更新。

最终复核额外修复两个语义遗漏：

- `backend/internal/service/openai_codex_ticket_scheduler.go` 的旧账号调度器现在执行实时 fixed/standby 刷新策略；fixed 不再提前花费采集请求，票据或配套 Cookie 失效仍会触发采集。读取策略发生在调度互斥锁之外，原并发、失败退避及诊断保持。
- `backend/internal/service/openai_codex_ticket_legacy.go` 中，显式保存的新采集控制优先于旧账号开关的“存在性”，防止已有账号绕过新请求预算和定向引擎。账号 Enabled/FailClosed 仍独立生效；`codex_harvest_hunt.go` 在没有专用采集代理时保留原账号代理或直连出口，代理引用失效不得退回直连，空 IP 池不得退回其他出口。
- `backend/internal/service/openai_codex_ticket_merge_policy_test.go` 覆盖刷新策略热更新、主票与 Cookie 到期、已耗尽/可用预算、账号禁用及 FailClosed、直连/账号代理/无效代理。修复前 fixed 提前采集和两个预算场景均明确失败。

独立树比较再次确认：主上游缺失的 65 个文件均为批量生图；第二上游缺失的 73 个文件为 70 个批量生图、两个共享账号池文件，以及主上游主动删除的旧赞助图片 `assets/partners/logos/apimart.jpg`。共享账号池专属排除路径为 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go`；批量生图 70 个路径沿用前述完整清单，混合用途文件只排除其路由、依赖注入、配置、权限、计费、ORM 和前端入口。普通账号池、普通生图及异步单图任务均保留。

发布基准的 354 份 SQL 以及 `backend/internal/repository/migrations_runner.go` 共 355 份兼容文件再次逐字节一致；累计新增 43 份 SQL。本阶段不修改迁移或数据库，不删除历史表、记录和冻结余额。

累计仍有前节列明的九项产品边界：不可仅靠回滚镜像恢复的迁移及旧实例租约兼容、旧批量任务结算、VM 桥接依赖、Coding Plan 额度快照窗口、EasyPay 非标准回调、图片环境代理远端 DNS 边界、邮箱黑名单跨实例缓存与首次读取失败、严格票据检查的上游已计费可能、BPS 图片链接泄漏。此次票据策略修复不消除这些边界，也不将执行环境限制列为产品风险。

### 本阶段验证

Go 1.27.3、原始 go.mod/go.sum 下，扩展服务回归逐项执行：398 个顶层测试通过，15 个依赖本地监听的用例受沙箱限制；另 11 个显式依赖监听的测试未选入此定向集合。新增三个顶层测试的 11 个场景全部通过。权限、config、DTO 整包单元测试以及 service/repository/config/adminaccess 的 Go vet 通过。完整后端构建因未缓存 MCP SDK 1.4.1 和 x/term 0.47.0 无法完成；不降低依赖版本，不把环境条件计入产品风险。

使用与工作树锁文件 SHA256 一致且实际安装 vue-i18n 11.4.16 的缓存依赖，前端 13 文件 232 项测试、vue-tsc、完整 ESLint、Vite 生产构建通过。初次误用旧安装缓存的国际化失败在切换正确依赖后消失，没有改写安全断言。同步自动化 113 项中 111 项通过、2 项条件跳过；完整数据库集成及 CI 仍由外层验证。仅供验证的 node_modules 链接已经移除。

最终临时索引/对象目录检查无真实冲突标记、无未合并项，当前与发布累计差异空白检查通过，功能排除检查通过；真实索引 SHA256 保持不变。最终决策按仓库九字段 JSON schema 校验通过。本阶段仅留下三个服务实现文件、一份回归测试及本审查文档的未暂存修改。


## 2026-11-05 主上游集中冲突修复（第 1/3 轮）

本阶段在 `origin/main=HEAD=c50e660049` 上解决 `upstream/main=25608d216b` 的合并冲突。遵守本轮明确要求，没有 fetch、git add、commit、push、标签、发布或服务重启。真实索引的 10 个文件、30 条冲突阶段记录保留供外层核对；下述“解决”指工作树内容，不能以真实索引仍显示 UU 误判源码仍有冲突。

累计审查起点是已发布 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`。当前候选涉及两个上游 121 个去重非合并提交。本轮主上游新增资源安全改进、CC Switch 默认 Codex 模型 `gpt-5.6-sol` 和赞助资源更新。第二上游引用已到 `058143e54`，新增 `feb73e54b` 的 Excel 授权、Mihomo 调度、QQ 奖励及 custom.11 版本提交已阅读；这两个提交尚待外层的第二上游合并阶段，本记录不宣称已合入 custom.11，也没有把这些功能作为产品排除项。

### 累计保留与冲突融合

继续保留此前未发布的管理员密钥范围授权、MCP OAuth、安全依赖更新、邮箱精确黑名单、普通图片按尺寸分流和实际输出计费、Grok 模型目录审计、Gemini 映射、空 instructions 回显、质量保护/主动恢复/严格分层、个人密钥及分组回退、QQ、普通代理池和 VM 桥接。第二上游已合入的 Codex 292/332/780 采集、账号级 Enabled/FailClosed、定向/并行采集、fixed/standby 热更新、Cookie 与出口隔离、Mihomo 管理/订阅、BPS 模型/工具/历史/结构化输出/图片中继、403 移组或禁用及视频计费均保留。

- `.gitignore` 合并双方文档例外；`wire.go`/`wire_gen.go` 同时保留账号健康服务、GPTDirect、QQ、原有服务和新增摘要缓存/余额通知清理依赖；不恢复批量生图清理器或 worker。
- `openai_gateway_handler.go` 在提交计费任务时先保存 API-key/分组不可变快照，再复制必要上下文到独立背景上下文，兼顾回退计费正确性及 Gin 请求复用隔离。
- `http_upstream.go` 保留最终账号健康观测、取消请求豁免、BPS HTTP/2 诊断与重试，融合客户端断开后的有限总排水预算和响应关闭释放。
- 网关路由共用入口内存预算，并保留 BPS 图片入口及专用准入、模型字段歧义校验、错误策略、普通图片和异步单图路由。
- Anthropic 原生及兼容转换使用新行/事件/队列上限，同时继续使用本项目实时设置的读间隔；配置对象传入队列预算。补回自动合并遗漏的 config import。
- `openai_images.go` 合并有界原始帧缓冲和先检查后转发的计费脱敏：超限帧不得补成成功事件；正常帧保留 CRLF、注释和未知字段；已收到用量保留，额度错误不泄漏供应商余额、不重放已开始输出。删除被新有界读取器取代的旧未使用行读取 helper。
- 修复无文本标记的交叉问题：`httputil/body_limit.go` 仍调用上游已删除的读取函数。现在 BPS 的可配置解压上限共用原始/解压内存预算与受限 zstd 解码器；保留其独立上限。`request_model_fields.go` 的 JSON 规范化也计入预算，两个自定义准入路径正确返回临时过载 503/Retry-After 或取消状态，保持体积超限 413。新增预算耗尽、释放和规范化回归。
- 前端默认模型断言同步为上游的新默认值；保留对实际模型值的精确断言。

### 排除与数据库兼容

完整树比较：主上游的 65 个缺失路径均为批量生图；已合入的第二上游 `653e6397b` 的 73 个缺失路径由以下 70 个批量路径、2 个共享账号池路径及主上游主动删除的 `assets/partners/logos/apimart.jpg` 组成。没有额外剔除第二上游功能。

本轮明确继续排除共享账号池：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

本轮明确继续排除批量生图：
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

混合用途文件继续只排除批量实现：`backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go`、`backend/internal/server/routes/gateway.go`、`backend/internal/handler/wire.go`、`backend/internal/service/wire.go`，以及配置、分组权限/计费、生成 ORM、前端路由导航中的批量字段。此次 `wire_gen.go` 冲突侧明确出现的 `batchImageCleanupService` 与 `batchImageWorkerRuntime` 均未恢复。

发布基准的 354 份 SQL 及 `backend/internal/repository/migrations_runner.go` 共 355 份兼容文件再次逐字节一致；累计新增 43 份 SQL，本轮主上游不新增 SQL。历史批量表、记录、冻结余额及 checksum 兼容项保持，不连接数据库或自动退款。

### 累计仍存的产品边界

- 密钥摘要、质量归档/退役等迁移不能仅靠回滚旧镜像恢复；检测题软删除及执行租约需要协调旧实例升级。
- 旧批量队列未终结任务仍需在升级前由旧版本完成或取消并核对冻结余额；新版不处理旧队列结算。
- VM compact 仍依赖桥接能力；停桥接或回滚前未解绑、未恢复代理会中断绑定账号请求。
- Coding Plan 额度耗尽到额度快照刷新之间可能继续短冷却重试。
- EasyPay 非标准附加回调字段会被拒绝，相关渠道需标准回调或主动查询对账。
- 图片环境代理下载的本地 DNS 预检不能约束代理端最终解析，代理解析到私网仍有访问边界风险。
- 邮箱黑名单跨实例最多延迟正常缓存 TTL（60 秒）生效；首次数据库读取失败沿用空名单。
- 严格票据响应校验拒绝正文时，上游可能已执行并收费；不自动重放，也无法撤销费用。
- BPS 图片中继 URL 是访问凭证，完整链接泄漏会在有效期内暴露图片。
- 新增有限断连排水预算到期会终止上游读取；此后才到达的最终 usage 无法补记。
- 余额/账号配额通知为有限队列的尽力投递，队列满、超时或关闭会丢弃通知；不丢弃扣费任务。
- 配额 DB 补写失败有日志和计数，但没有持久重试队列；Redis 失效后可能出现配额视图与已扣费消费不一致，需要对账。


### 本阶段验证

使用原始 go.mod/go.sum 与 Go 1.27.3：178 个定向顶层测试、343 项测试及子用例通过，覆盖两侧图片计费与传输限制、动态超时、配额持久化、通知/摘要/会话缓存、BPS 策略、票据合并策略、严格分层和入口预算。补充的 BPS/模型字段/压缩请求预算回归通过；异步用量任务不捕获 Gin 的 AST 边界检查通过。服务、仓储、httputil、apicompat、中间件、config 六包 Go vet 通过，服务/仓储/中间件/migrations 的 integration 标签编译通过，不代表数据库集成执行。

锁文件 SHA256 一致、vue-i18n 11.4.16 的前端依赖下，5 个文件的 34 项定向测试、vue-tsc、完整 ESLint 及 Vite 生产构建通过；仅供验证的 node_modules 链接已移除。同步自动化 113 项中 111 项通过、2 项条件跳过，没有实际派发工作流。

完整后端 unit 集合已执行并重跑；剩余失败是测试监听限制或未缓存的 MCP SDK 1.4.1、x/term 0.47.0、x/tools 0.51.0。完整后端构建及 govulncheck 同样未完成依赖加载。没有降低依赖或改写受限制测试的业务断言；上述情况属于外层完整验证的待执行条件，不作为产品风险，也不把定向通过误报为全量、安全或真实数据库验证通过。


入口预算/解压/取消与清理的竞态回归通过。全树 Go 语法、重复复合字段以及可静态识别的本地函数调用参数数目检查通过；此静态核对不替代缺失依赖包的类型检查。

临时索引和独立对象目录下，当前与发布累计差异空白检查通过，候选没有真实冲突标记；功能排除检查通过。真实索引 30 条 stage 记录与进入修复时完全相同。决策九字段按仓库 JSON schema 验证通过。当前阶段不暂存或提交，后续第二上游阶段及完整外层验证仍由同步流程执行。

服务层图片流超限/原始帧、计费脱敏、动态超时、通知队列、配额持久化及会话缓存的定向 `-race` 回归通过；入口 httputil 和 middleware 的定向 `-race` 回归也通过。

## 2026-11-05 第二上游集中冲突修复（第 1/3 轮）

本阶段在主上游合并候选 `83b10299e` 上融合 `overdraft/sub2api-custom=058143e54`。本项目基准 `origin/main=c50e66004`，主上游 `25608d216b`，发布累计基准仍为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`。累计审阅两上游 123 个去重非合并提交，包含前阶段已合并但未发布的全部更新；没有 fetch、git add、commit、push、标签、发布或服务重启。

23 个文本冲突文件逐段融合，真实索引中的 69 条 stage 记录原样保留。服务 VERSION 保持本项目已发布版本，FORK_VERSION 保留 custom.11。`wire.go`/`wire_gen.go` 同时保留账号健康、余额通知、摘要缓存及新授权/调度停止依赖，去除重复 harvester 停止注册和重新出现的批量 worker/cleanup。DTO 同时保留 Excel 凭据状态、脱敏票据、429 重试及上游计费限流状态；账号编辑和原子 SQL 写入同时执行保护字段、403 标记、授权状态及调度所有权守卫。设置构造同时初始化网关运行策略和 Astra 动态加载器；审计、路由、导航开关、前端保存校验与双方测试均保留。

语义交叉修复：全站 BPS 关闭后，全模型 BPS 账号的原生 Codex 路径、旧票据调度器、Enabled/FailClosed 策略、状态展示及历史查询使用一致的运行时资格判断；保留模型范围配置，不把 Excel 主凭据用于原生通道。Astra 调度和票据复用也遵守账号的票据禁用策略。普通原生账号不额外读取 BPS 设置。新增 `openai_codex_ticket_bps_merge_test.go` 覆盖原生回退、失败关闭/放行、全站与账号开关、旧采集器及 Excel 主凭据隔离。账号测试的新票据通道在保护校验之后进入，原 VM 重试期间绑定改变时禁止直连的守卫继续生效；删除重复指纹租约释放。新 Config 原子加载器禁止复制锁值，因此 WS 协议测试仅复制其需要的 Gateway 配置，原断言保持。

第二上游本轮新增的 Excel 手动 OAuth 与独立加密授权、密码/TOTP Worker、授权诊断、BPS 文本/工具三步验证、全站协议开关、403 定时恢复、Mihomo 节点检测/固定监听代理、780 两轮验收、SSE 票据复用、覆盖率与历史、三种 Astra 调度模式、糖果题观察及 QQ 奖励/邀请开关完整保留。Astra 内部票据池与普通账号/代理池不属于被排除的共享账号市场。此前累计的管理员范围权限、MCP OAuth、安全依赖、邮箱黑名单、普通图片分流与实际输出计费、Grok/Gemini 协议、严格分层、质量保护/恢复、个人密钥、分组回退、QQ、VM 和主上游资源预算继续保留。

逐树比较：主上游缺失 65 个路径全部属于批量生图；第二上游缺失的 73 个路径是前节列出的 70 个批量路径、两个共享账号池迁移/测试，以及主上游主动删除的 `assets/partners/logos/apimart.jpg`。本轮明确继续排除 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go` 和前节完整列出的 70 个批量路径；`backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go` 只排除批量清理器和 worker 的接线。混合文件中的普通图片、异步单图、普通池功能均保留。

发布基准的 354 份 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 份兼容文件逐字节不变；累计新增 47 份 SQL，本轮新增 335–338 的固定代理、Astra 历史、调度状态和 Excel 授权表。不删除历史批量表、记录或冻结余额。

累计仍存的具体产品边界沿用前节十二项：迁移/旧实例升级协调、旧批量任务结算、VM 桥接解绑、Coding Plan 快照窗口、EasyPay 标准回调、图片环境代理远端 DNS、邮箱黑名单缓存/首次读取失败、严格票据校验后的上游费用、BPS 图片链接凭证、有限断连排水后的 usage、尽力通知队列及配额 DB 补写无持久重试。新增独立授权依赖持久化且跨实例一致的凭据加密密钥；丢失密钥无法解密既有授权材料。启用三步 BPS 验证、自动恢复及票据准备/糖果题观察会实际发送模型请求，可能产生上游费用。这些是保留功能的运行边界，不是未解决的合并冲突。

验证中先引用到锁文件相同但实际安装 vue-i18n 9.14.5 的旧依赖目录；切换到实际 11.4.16 的匹配依赖并限制测试并发后，28 个前端文件、387 项测试通过，类型检查、完整 ESLint、Vite 生产构建通过，没有修改国际化或安全断言。Python 授权工具 12 项中 8 项通过、4 项条件跳过，Node 离线授权工具测试通过。完整后端验证已尝试并收集监听和未缓存依赖等限制；可执行定向检查另行记录，不将这些条件视为产品风险，也不宣称已执行真实数据库或真实账号授权验证。

最终服务层按顶层测试逐项执行，651 项通过，25 项因本地监听限制无法执行；没有剩余业务断言失败。覆盖新增授权/恢复、Astra 调度、票据与采集、旧策略兼容、凭据及账号保护；两项新增 BPS 合并回归通过。仓储 33 个顶层测试、70 项含子用例检查通过；DTO、config、reauthruntime、adminaccess 整包测试通过。service、repository、migrations 的 integration 标签编译通过，不代表真实数据库集成执行。全树 Go 语法、重复声明/字段与本地函数参数数目检查通过。

临时索引及独立对象目录检查通过：无真实冲突标记、无未合并候选项，当前及发布累计空白检查通过，功能排除检查通过；真实索引 23 个文件、69 条 stage 记录保持不变。临时前端依赖链接已移除。九字段中文决策已按仓库 schema 验证。

修复后的七包 unit 标签 Go vet 以及 WS 协议解析器回归通过。最终候选相对发布基准累计涉及 1883 个路径；仅工作树修改，外层仍负责完整集成、安全验证、暂存与后续发布流程。


## 2026-11-05 最终双上游兼容审查（第 1/3 轮）

本阶段复核外层合成的 `c2ae83b13`：`origin/main=c50e660049`、`upstream/main=25608d216b`、`overdraft/sub2api-custom=058143e54`，两上游引用均为候选祖先。进入本阶段时工作树干净且真实索引没有未合并项；前两阶段的 stage 保留记录属于当时修复现场。本阶段不对项目 fetch、暂存、commit、push、打标签、发布或重启服务。

累计审查自已发布 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起，涵盖两上游 123 个去重非合并提交及此前已合并但未发布的功能。主上游的资源预算、有限断连排水、通知/摘要缓存清理、邮箱黑名单、尺寸分流与实际图片计费、空 instructions 回显、Grok/Gemini 协议和安全更新保留。第二上游的范围管理员权限、MCP OAuth、主动质量恢复和严格分层、QQ 奖励/邀请、个人密钥及分组回退、VM、普通代理池、Mihomo、BPS 与 292/332/780 采集、Excel 独立授权、403 恢复、三种 Astra 调度模式、SSE 复用与糖果题观察均保留。

### 最终语义修复

复核依赖注入、账号行锁写入、凭据脱敏、设置热更新、受限管理员准入、BPS 全站开关与原生通道隔离，以及入口预算和异步计费快照。前两阶段融合保留，不对冲突文件整份采用任何一侧。

本阶段发现并修复 `backend/internal/service/astra_account_scheduling.go` 的跨上游遗漏：新票据池调度仅检查票据有效期，可能恢复仍被本项目旧式 292 Cookie 门禁拒绝的账号、模型或分组。现在其就绪判断同时要求有效且账号/出口匹配的配套 Cookie，与真实请求准入一致；新式票据继续使用原有规则。`backend/internal/service/astra_ticket_cookie_merge_test.go` 对三种模式分别覆盖缺失、过期、出口不匹配、有效 Cookie 和新式票据共 15 个场景。修复前九个拒绝场景均复现调度误判。

### 排除及数据库兼容

重新逐树核对：主上游缺失 65 个批量路径；第二上游缺失 70 个批量路径、两个共享账号池路径，以及由主上游 `e353c8322` 删除的赞助图片 `assets/partners/logos/apimart.jpg`。没有其他路径被作为产品例外剔除。

本轮明确继续排除共享账号池的 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go`；批量路径采用本日主上游修复章节完整列出的 70 项。混合文件 `backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go`、`backend/internal/server/routes/gateway.go` 继续排除批量 worker/cleanup 及 API 接线，配置、分组权限/计费、ORM、前端路由导航亦无批量实现。Astra 内部票据池与普通账号/代理池继续保留，不按共享账号市场排除；普通生图和异步单图路由保留。

发布基准的 354 份 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 份兼容文件逐字节一致，累计新增 47 份 SQL。本阶段不修改 SQL、校验和、历史数据或冻结余额。

累计剩余产品边界仍包括前述十二项，以及凭据加密密钥持久化/跨实例一致性和授权后验证、恢复、票据准备等真实模型调用的上游费用。本阶段消除了调度与 Cookie 门禁不一致的问题，不将其继续列为风险，也不将验证环境限制计入产品风险。

### 最终阶段验证

原始 go.mod/go.sum、Go 1.27.3 下，修复后的服务回归 23 个顶层测试、含子用例 71 项全部通过，包含新增 15 个场景、三种调度模式和既有采集 Cookie 行为。权限、DTO、配置、reauthruntime 四包单元测试及仓储相关定向测试通过；middleware/apicompat 资源预算相关定向测试通过；service/repository/adminaccess 的 Go vet 通过。较宽服务及 httputil 集合触及本地监听限制，生产构建触及未缓存 MCP SDK 1.4.1、x/term 0.47.0，未将这些检查冒充为完整通过，也未改变依赖版本或业务断言。

前端使用锁文件 SHA256 相同且实际 vue-i18n 11.4.16 的依赖，16 个文件、150 项授权/调度/设置/路由/国际化测试通过；临时 node_modules 链接已移除。同步自动化 113 项中 111 项通过、2 项条件跳过，工作流派发输出来自隔离测试夹具，没有派发真实远程工作流。

临时索引与独立对象目录下，当前及发布累计差异空白检查通过，无真实冲突标记或未合并项，功能排除检查通过。真实索引 SHA256 与进入本阶段时一致。最终中文九字段决策按指定 schema 校验通过。最终候选累计涉及 1884 个路径，本阶段留下一个服务实现、一个回归测试和本审查文档的未暂存修改；完整集成、安全及发布前验证仍由外层执行。

## 2026-11-05 全量验证集中修复（第 1/3 轮）

读取完整失败清单及两份独立日志：golangci-lint 的 19 项（2 项 errcheck、17 项 unused），以及前端 `EditAccountModal.antiDegrade.spec.ts` 的 13 项失败。完整验证日志中的 Release 工作流及打包元数据检查已通过，本轮另行复核，不改写版本、标签或发布状态。

- Astra 查询的两处延迟关闭采用仓储既有的显式忽略关闭错误写法，保留 Scan/Rows.Err 错误传播、账号锁、调度所有权和组恢复判断。
- 逐个核对 unused 定义在候选和 `overdraft/sub2api-custom=058143e54` 的引用：两侧均未被实际入口调用。清理未接入的 780 路由缓存及网关字段、旧回调请求/解析器、重复 Worker 环境常量、无调用方的诊断适配函数、探针包装和测试辅助函数。`codex_harvest_780_cache.go` 的删除属于不可达代码清理，不是新增产品功能排除；实际 780 两轮探针、路由 Cookie 验证及响应反馈继续由 `codex_harvest_780.go`、`openai_codex_ticket.go` 和 `openai_codex_ticket_feedback.go` 提供。当前授权 Worker 认证、直接凭据提交、手动 OAuth、白名单错误信号解析及脱敏任务诊断均保留，没有通过导出私有定义或关闭 lint 来掩盖问题。
- 前端失败共同原因是旧 `useI18n` mock 只提供 `t`，新增授权子面板读取 `locale.value` 时抛错；补充响应式英文 locale，保留真实子面板及全部权限/指纹/恢复断言。

本轮没有新增共享账号池或批量生图排除项，沿用前节完整路径清单。功能排除检查通过；已发布基准 `v2026.10.23` 的 354 份 SQL 及 `migrations_runner.go` 共 355 份文件逐字节一致。没有未解决的文本冲突，仅修改工作树，不暂存、fetch、提交、推送、打标签、发布、重启服务或读取密钥。

定向前端 3 个文件、117 项测试通过，变更测试文件 ESLint 通过；Release 工作流/打包矩阵/发布元数据 14 项本地测试通过。后端检查结果见下文；整套验证由外层脚本重跑。

后端 28 个精确选取的顶层回归、含子用例 69 项全部通过，覆盖 780 两轮探针/路由校验、独立 Excel OAuth、Astra 调度恢复/旧式 Cookie 准入、票据响应反馈及授权诊断隐私。较宽的回归集合中，`TestCodex780WebSocketRejectsTerminalErrorWithoutCookies` 因 `listen tcp6 [::1]:0: socket: operation not permitted` 无法创建 httptest 监听；仓储 `TestExcelOAuthUsesOfficialTokenContract` 和 `TestExcelOAuthRejectsWithoutEchoingCredentialBody` 也由既有 harness 因监听限制跳过。未修改这些测试或跳过规则。管理员包加载另受未缓存 `golang.org/x/term v0.47.0` 和只读模块缓存阻断。

完整 lint 已改用与外层一致的 golangci-lint 2.14.0（Go 1.27.3），仍在 `ent/schema/auth_identity_schema_test.go` 加载 `golang.org/x/tools v0.51.0` 时遇到只读模块缓存；没有降低依赖或关闭检查。首次误用的本地 2.13.0 导出格式错误不属于代码问题。完整 lint、真实监听和数据库集成必须由外层环境复验，不能以本轮定向通过替代。

最终使用同一 golangci-lint 2.14.0 完成 `./internal/service/... ./internal/repository/...` 全规则局部检查：`0 issues`。最终 diff 空白检查通过；本轮只留下 10 个路径的工作树变更（包含本记录），没有修改 lint 配置、go.mod/go.sum、发布版本或任何 SQL。


## 2026-11-08 主上游集中冲突修复（第 1/3 轮）

当前阶段在 `origin/main=789ee65ac` 上融合 `upstream/main=6b4b37db4`，第二上游引用为 `overdraft/sub2api-custom=de1328d42`。遵守本轮显式操作边界，没有 fetch、git add、commit、push、标签、发布或服务重启。真实索引 11 个冲突文件、33 条 stage 记录保留原样；通过独立临时索引及对象目录检查候选，不修改真实索引。

发布累计基准仍为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`。当前主上游与已合入第二上游 `058143e54` 的累计窗口包含 165 个去重非合并提交，不以本次增量替代累计审查。已阅读第二上游后续 8 个非合并提交：custom.12–14、指标恢复规则、官方 0.2.20 融合、密钥测试/QQ 引导/渠道监控和 QQ 奖励/成长挑战。它们仍属于外层后续第二上游合并阶段，本记录不将其误报为已进入当前候选，也不按产品例外过滤这些更新。

11 个文本冲突文件逐段融合，并核对非冲突的自动合并结果：

- `backend/cmd/server/VERSION` 保留项目版本 `2026.10.23`，不通过上游 VERSION 改写发布状态；CC Switch 测试跟随实际默认导出 `gpt-6.1-sol`。
- `openai_gateway_handler.go` 采用统一错误透传助手，同时保留项目的上游错误消息脱敏及管理员显式替换，新 413 透传规则仍可覆盖默认响应。
- `antigravity_gateway_service.go` 保留双方探测能力：默认 hi/256 token、管理员提示词、显式及自定义输出预算、图片探测完整终态校验。原完整性回归与新增提示词回归同时保留；自定义提示词断言按项目原有预算规则验证，不降低显式配置。
- `api_key_auth_cache_impl.go`/`api_key_auth_cache.go` 清除自动合并产生的重复隐私字段；快照升至 v31，使新分组 RPM 查询状态生效。保留权限、计费、回退、隐私字段和请求间指针隔离。新增查询分组归属与指针隔离回归；`billing_cache_service.go` 防止已有非空覆盖值跨分组复用，保留未携带归属的旧式内部调用兼容。
- `api_key_service.go` 同时拒绝非法 UTF-8 与项目内部摘要前缀，保留摘要认证安全边界。
- 两个 Gemini 兼容服务同时保留有界 SSE 行/事件读取、计费错误观察、终态/用量及模型信号、写失败停止和取消残行拒绝。新增 collector 取消残行与正常 EOF 的回归；上游新增行上限测试适配项目扩展的 Chat Completions 方法签名，保留原四条路径的超限断言。
- `openai_images.go`/`openai_images_responses.go` 保留计费错误优先识别、完整 JSON 转流完成事件和 GPT Image 2.6 原生通道限制，避免误回退和已付费输出丢失。普通生图、多图参数及异步单图任务的独立内存预约继续保留。
- 自动合并未识别的 `request_model_fields.go` 旧接口调用已适配；与新入口统一 408/499/413 分类和无正文日志，同时继续输出 Google/Anthropic 对应错误格式。补充九个协议/读失败组合回归，不移除重复模型字段或内存预算守卫。

主上游本轮新增请求体读取超时/内存归还、Bedrock 帧长校验、JSON 补丁和解析复用、缓冲 reasoning、Terra 参数/描述/订阅计费、GPT Image 2.6、Antigravity 配额及图片 INTERNAL 500 隔离、工具媒体与结构化输出、WS 指纹及每轮首 token、网络错误冷却开关、依赖安全更新与 Codex 导出配置均保留。累计既有第二上游的范围管理员权限、MCP OAuth、质量保护/主动恢复/严格分层、个人密钥/分组回退、QQ、VM、普通账号/代理池、Mihomo、BPS/292/332/780 采集、Excel 独立授权、403 恢复、Astra 三种调度模式、SSE 复用和糖果题观察均保留。

本轮明确核对并继续排除共享账号池专属路径：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

本轮明确核对并继续排除的 70 个批量生图专属路径：

- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

混合用途位置继续只排除批量实现：`backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go`、`backend/internal/handler/wire.go`、`backend/internal/service/wire.go`、`backend/internal/server/routes/gateway.go` 的批量 API/worker/cleanup 接线，以及配置、分组权限/计费、ORM 和前端路由/导航中的批量字段。Astra 内部票据池不属于共享账号市场。

逐树核对主上游缺失的 65 个路径全部属于批量实现；已合入第二上游缺失的 74 个路径包括上述 72 个排除项、主上游删除的赞助图片和前轮 lint 清理的不可达 `codex_harvest_780_cache.go`。真实 780 两轮探针与响应反馈仍保留，这两项不属于新的产品排除。发布基准的 354 份 SQL 与 `migrations_runner.go` 共 355 个兼容文件逐字节不变，累计新增 47 份 SQL，本轮主上游没有新增 SQL。不连接数据库、删除历史数据、退还冻结余额或变更 checksum 兼容记录。

累计尚存的具体产品边界仍包括：密钥摘要/质量归档迁移与旧实例升级协调；旧批量队列必须由旧版完成或取消并核对冻结余额；VM 停桥接前解绑及恢复代理；Coding Plan 额度快照窗口；EasyPay 标准回调约束；图片环境代理的远端 DNS 边界；邮箱黑名单最多 60 秒跨实例延迟及首次读取失败放行；严格票据拒绝响应后的上游费用；BPS 图片链接作为访问凭证；有限断连排水后迟到 usage 无法补记；尽力通知队列可能丢弃通知；配额 DB 补写无持久重试；Excel 凭据密钥必须持久化且跨实例一致；授权验证/自动恢复/票据准备会实际调用模型产生费用。这些均为此前累计保留实现的运行边界，没有将本轮已修复的冲突继续列为风险。

验证：匹配锁文件且实际 vue-i18n 11.4.16 的依赖下，14 个前端文件、192 项测试通过；vue-tsc、完整 ESLint、Vite 生产构建通过。首次前端测试的结果缓存写入只读依赖目录失败，改用 --no-cache 后完整重跑通过；不修改产品配置。config、apicompat、gemini、googleapi、openai 五包测试通过，Antigravity 转换/流响应定向集合通过，请求体读错误分类的独立文件测试通过。完整受影响后端 unit、integration 标签编译、构建、lint 与安全扫描已尝试；缺少对应版本依赖导致未能完成完整验证；本地可用 golangci-lint 2.13.0 也无法读取 Go 1.27.3 导出格式（CI 要求 2.14.0），不将其伪装为代码类型错误。没有降级依赖或关闭业务断言。这些执行条件不列为产品风险。新增服务和中间件回归留在候选，供外层完整验证执行。

全树 Go 语法、重复字段/声明与本地非方法函数参数检查通过；本地静态检查不替代完整类型检查。临时索引的当前及发布累计差异空白检查通过，候选没有真实冲突标记，功能排除检查通过。真实 :2/:3 全部 33 条记录保持不变；临时前端依赖链接已移除。本阶段只完成主上游候选修复，完整双上游合并与发布前验证继续由外层执行。


## 2026-11-08 第二上游集中冲突修复（第 1/3 轮）

本阶段在已融合主上游的 `d227ce828` 上处理 `overdraft/sub2api-custom=de1328d42`；主上游为 `6b4b37db4`，项目远端基准为 `origin/main=789ee65ac`。没有 fetch、git add、commit、push、标签、发布或重启服务。真实索引的双方 stage 内容保留，外层仍需统一暂存完成 Git 合并。

累计审查基准为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`，两上游累计包含 173 个去重非合并提交；第二上游本次增量是 `058143e54..de1328d42` 的八个提交，未把以前已合并但未发布的变化排除在报告之外。

### 冲突与融合行为

逐段处理 38 个文本冲突文件，并核对双方实现及自动合并结果。

- 生命周期同时保留本项目 AccountHealth、Codex 采集器和第二上游 AccountPerformance 的启动/清理；Wire 源文件和生成调用参数一致，排除批量 worker/cleanup。
- 保留请求体共享内存预算、归还和上下文感知的 JSON 规范化；第二上游的解压上限通过项目已有可变上限接口实现，不新增无调用方的重复包装函数。保留双方等价回归中的更完整预算归还/成功重试断言。
- 保留跨分组 RPM 覆盖归属、请求间指针隔离、隐私/回退权限快照、非法 UTF-8 和摘要认证拒绝；快照版本维持 v31。
- 保留本项目最终重试结果健康观测、风控指定账号与不可迁移响应归属、严格层级内后续图片尺寸偏好和粘性绑定保护。账号性能暂停采用独立数据库权威与原子试运行，不改手动调度、限流或旧健康门禁。
- Gemini 两种兼容入口继续拒绝取消后的残缺末行，在写失败后停止；保留行/事件边界、终态和用量观察。Anthropic 流间隔继续使用本项目动态策略。
- 图片流继续整帧缓冲后再发出，保持 SSE 超限和余额错误优先；第二上游基础 `gpt-image-2.6` 别名加入原生能力与禁止降级保护，保留 flare/sunburst。普通图片数量参数、GIF 和异步单图任务保持支持。
- WS 每个 turn 使用首个语义输出计时，保留主上游逐轮计时；空 delta、元数据和仅终止事件不计首字。SSE/WS 指标改进不改变已发送内容及重放边界。
- 面板密钥测试复用了先前批量专属文件中的通用认证能力。提取到 `panel_key_auth.go`，补回 `APIKeyService.GetForOwnerAuth` 与仓储 `GetByIDForAuth`，仅通过 JWT+所有权访问无密钥正文的认证投影，再执行原网关权限、IP、配额、余额及计费；停用密钥/用户返回 403，避免丢弃有效登录会话。原批量接口及旧专属文件不恢复。新增/恢复所有权、已删除密钥、秘密不回传及网关策略回归。
- 上下文超限保留规范 400、`context_length_exceeded`、原始上游状态和可诊断信息，同时修复新增入口遗漏本项目客户端错误脱敏策略的问题；HTTP 和已提交 SSE 均使用安全展示副本，管理员错误透传规则继续按原逻辑覆盖。新增原生/透传两种分支回归。
- 账号编辑尺寸字段只渲染一次；版本状态同时保留本项目双上游展示与第二上游警告、缓存刷新时间，服务 VERSION 仍为 `2026.10.23`，不伪造已发布版本。

### 保留的第二上游更新与累计范围

本次新增账号请求指标规则和自动试运行恢复、持久化 Scheduler outbox 补偿及最新状态发布、独立 API Key 槽位 TTL/续期、上下文拒绝统计、语义首 token、渠道监控统计、账号性能弹窗、面板密钥实际计费测试、QQ 引导/专用密钥/配置历史/诊断/活动模板、签到里程碑、每日及每周成长挑战、奖励预算、抽奖次数奖励、自主跟进和 GIF 输出均保留。范围管理员权限、MCP OAuth、质量检测及主动恢复、严格分层、个人密钥/分组回退、VM、普通账号及代理池、Mihomo、BPS/292/332/780、Excel 独立授权及 403 恢复、Astra 三种模式、SSE 复用与糖果题观察等累计更新也继续保留。

主上游累计请求/后台资源预算、Bedrock 帧校验、JSON 解析和补丁优化、缓冲 reasoning、Terra 参数/模型描述/订阅计费、图片按尺寸分流及 2.6 原生能力、Antigravity 配额/图片错误隔离、Gemini/Grok/Anthropic 协议兼容、邮箱黑名单、CSV 重试、WS 指纹、Codex 导出和依赖安全更新全部保留。

### 排除路径与数据库兼容

本轮明确核对并继续排除以下共享账号池专属路径：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

本轮明确核对并继续排除以下批量生图专属路径（通用面板认证已迁到独立文件供密钥测试使用）：
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

混合文件仅排除批量代码：`backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go` 的批量 cleanup/worker；`backend/internal/server/middleware/api_key_auth.go` 的批量专用 URL 识别；既有 handler/service 接线、gateway/user 路由、配置、分组计费/权限、ORM、前端路由/导航继续无批量实现。`panel_key_auth.go` 是通用自有密钥认证，不是共享账号池。Astra 内部票据池、普通账号/代理池与 QQ 多次抽奖不属于产品例外。

逐树核对主上游缺失的 65 条路径均为批量实现；第二上游缺失的 73 条路径为 70 条批量路径、两条共享账号池路径及前轮 lint 已清理的无调用方 `codex_harvest_780_cache.go`。实际 780 探针和响应反馈继续保留，无其他功能被选择性排除。

发布基准的 354 份 SQL 及 `migrations_runner.go` 共 355 个兼容文件逐字节不变；累计新增 52 份 SQL（本阶段 339–343 五份）。批量历史 SQL、checksum、历史表、记录和冻结余额不变。新迁移增加独立指标/补偿数据结构及 QQ 跟进计数，并按第二上游决策退役其旧指标/分组零缓存设置，不触及本项目现有账号健康和风控功能。

### 累计仍存的具体产品边界

沿用此前累计十二项边界：摘要/质量归档迁移及旧实例租约协调；旧批量队列升级前结算；VM 停桥接前解绑与恢复代理；Coding Plan 额度快照窗口；EasyPay 标准回调约束；环境代理远端 DNS 解析边界；邮箱黑名单 60 秒跨实例缓存及首次读取失败空名单；严格票据拒绝后的上游费用；BPS 图片 URL 凭证；有限断连排水后的迟到 usage；通知有限队列尽力投递；配额 DB 补写没有持久重试。

另需持续保持 Excel/机器人凭据加密密钥持久化且跨实例一致；授权验证、自动恢复、票据准备及用户主动密钥测试会产生上游费用。新增 API Key 统计槽位 TTL 在混用新旧 TTL 读者时可能被过早清理，升级/回滚需排空并统一实例配置；回滚至不识别 outbox 补偿的版本前需排空补偿表，否则延迟事件无法继续发布。上述均是保留实现的具体运行边界，没有把本轮已修复问题或验证环境限制列为风险。


### 本阶段验证

功能排除检查及 7 项规则测试通过。临时索引的当前与发布累计差异空白检查通过，无真实冲突标记；真实索引的 106 条 stage 记录逐字节不变。全树 Go 语法、重复声明/字段与本地非方法函数参数检查通过。Go 1.27.3 和原始依赖版本下，openai_ws_v2、openai、config、adminaccess、apicompat 五包测试通过，QQ 奖励/成长/GIF/设置的 14 个定向顶层测试通过；上述四个相关包集合使用 golangci-lint 2.14.0 复验为 `0 issues`，已修复新增 GIF 测试的两个 errcheck，没有关闭规则或改低依赖。

完整受影响后端单元、integration 标签编译、生产构建和 govulncheck 均已尝试，依赖加载遇到未缓存的 brotli 1.2.7、compress 1.20.2、MCP SDK 1.4.1、x/term 0.47.0；全量 lint 的包加载也超时。未将这些执行条件伪装成代码失败或完整验证通过，不计入产品风险。新增面板认证/上下文脱敏回归留给外层完整验证执行。

前端依赖锁文件 SHA256 一致且实际 vue-i18n 为 11.4.16；类型检查和完整 ESLint 通过。首次借用主工作树依赖实际仍为旧版 9.14.5，已中止该次验证并切换到匹配依赖重跑，没有按错误依赖的翻译失败改产品代码。前端完整集合运行 488 个文件、4291 项测试，首次结果为 487 个文件、4289 项通过，严格分层文件两个用例失败（首项超时，其后用例出现断言失败）；该文件独立重跑 2 项全部通过，原断言及超时配置不变。未把首次运行报告改写成零失败，也没有因执行耗时改变产品逻辑。GIF 纯逻辑三项在 errcheck 修复后再次通过。

最终 Vite 生产构建通过，产物写入 `/tmp/nov8-custom-frontend-dist`。仅用于验证的 node_modules 链接已移除；没有生成到仓库发布目录或改写发布文件。

## 2026-11-08 最终双上游兼容审查（第 1/3 轮）

最终复核接手候选 `9c9bc4ea0`，其双亲为已融合主上游的 `d227ce828` 和第二上游 `de1328d42`。远端参照仍为 `origin/main=789ee65ac`、`upstream/main=6b4b37db4`、`overdraft/sub2api-custom=de1328d42`；本阶段没有 fetch、git add、commit、push、标签、发布或服务重启。接手时工作树干净、真实索引没有未合并 stage；本阶段不重建或修改真实索引，前两阶段的双方实现通过合并双亲逐文件核对。

发布累计基准仍为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`。累计窗口包含两上游 173 个去重非合并提交；本阶段修改前净差异为 2112 个文件、210867 行新增、23616 行删除，包含先前已合并但未发布的更新。最终审查不以本轮第二上游的八个增量提交代替累计范围。

### 最终语义复核

- 核对前轮冲突文件和自动融合后的依赖注入、认证投影、流式协议、图片路由及调度链路，没有发现新的待修复冲突；不改变前轮逐段融合的代码。
- 账号健康管理与新增性能规则同时保留。性能暂停通过实时数据库权威查询、并发入口复核及原子试运行计数执行，不覆盖手动调度、既有账号健康、上游计费限流和风控门禁。调度 outbox 延迟补偿在发布前重新读取当前账号并按分组和平台过滤，不把事件中的旧账号状态直接写回缓存。
- 面板密钥测试仅凭 JWT 访问自有密钥的无密钥正文投影，复用原网关 IP、用户/分组权限、过期、配额、订阅/余额、并发和计费校验；没有恢复批量 API。请求只接受模型名，并使用固定、限制输出的实际计费探针。
- 保留资源预算归还、上下文感知 JSON 规范化、隐私与分组 RPM 快照、Gemini 取消残行拒绝及写失败停止、图片整帧限额与余额错误优先、每轮语义首 token、严格层级内图片尺寸偏好和粘性绑定保护。上下文超限的客户端脱敏与运维原始证据同时保留。
- 第二上游的性能规则、调度补偿、独立密钥槽位续期、渠道统计、QQ 奖励/成长/预算/跟进/GIF、范围管理员、MCP、质量检测、VM、Mihomo、BPS/292/332/780、Excel 授权及 Astra 模式全部保留。此前 lint 清理的无调用方 `codex_harvest_780_cache.go` 不承载实际 780 探针或反馈路径，没有新增功能例外。

### 排除与迁移核对

本轮继续明确排除上一节列出的两条共享账号池路径及 70 条批量专属路径；`backend/cmd/server/wire.go`、`backend/cmd/server/wire_gen.go` 和 `backend/internal/server/middleware/api_key_auth.go` 继续只排除批量接线及专用 URL 识别。配置、分组计费/权限、ORM、handler/service、前后端路由和导航内的批量支持也维持排除。通用 `panel_key_auth.go`、普通账号/代理池和异步单图任务继续保留。

逐树比较再次确认主上游缺失的 65 条路径全部属于批量生图，第二上游缺失的 73 条路径为 70 条批量路径、两条共享账号池路径及上述无调用方缓存文件。全树关键词核对只发现排除断言、历史审查记录及无关功能文档中的历史引用，没有功能入口或运行时实现。

发布基准中的 354 份 SQL 和 `migrations_runner.go` 共 355 个兼容文件再次逐字节校验一致；累计新增 52 份 SQL。历史批量迁移、校验和、旧表、记录及冻结余额均未修改。累计剩余产品风险沿用上一节列出的具体边界，包含旧队列结算、不可逆摘要迁移、代理端 DNS、缓存生效窗口、迟到 usage/配额补写、凭据密钥持久化以及槽位 TTL 和 outbox 的混合版本/回滚约束；这些不因最终文本冲突消失而被省略。

### 本阶段验证

功能排除检查与 7 项排除规则测试通过；上游同步自动化 113 项测试通过（其中 2 项跳过），发布工具 14 项测试通过。后端 `openai_ws_v2`、`openai`、`config`、`adminaccess`、`apicompat` 五包测试通过；全树 Go 语法、重复结构字段及 unit 标签下重复声明检查通过。

前端使用锁文件逐字节一致、实际 vue-i18n 11.4.16 的依赖，关键集合 20 个文件、276 项测试全部通过，包含前轮全量运行曾失败的严格分层用例，未放宽断言或超时。前轮全量 4291 项测试的初次两项失败记录仍保留，不能把本轮定向重跑写成全量零失败。

完整受影响后端单元验证再次尝试，因 brotli 1.2.7、compress 1.20.2、MCP SDK 1.4.1、x/term 0.47.0 的依赖加载条件未能执行；不报告为通过，也不将其列为产品风险。服务版本仍为 `2026.10.23`，本阶段未发布新版本。

最终前端类型检查、完整 ESLint 和 Vite 生产构建通过，产物仅写入 `/tmp/nov8-final-frontend-dist`，验证用依赖链接已移除。临时索引的当前及发布累计空白检查通过，无真实冲突标记，真实索引及 HEAD 字节/标识不变；功能排除检查通过。最终决策结构按仓库 JSON schema 校验通过，无待解决冲突；本阶段唯一工作树修改为本节审查记录。


## 2026-11-09 主上游文本与语义冲突审查（第 1/3 轮）

本阶段基线为 `origin/main=44f08e2d2`，正在合并 `upstream/main=ee58c0013`；第二上游参照为 `overdraft/sub2api-custom=87eea4e9b`。已阅读两个上游的提交记录、双方冲突 stage、自动融合差异和累计审查记录。第二上游已融合至 `de1328d42`；后续 `1494426d8`、`87eea4e9b` 的发票、优惠券、QQ AI/图片与奖励增量已纳入兼容核对，仍由外层第二上游合并阶段处理，本节不宣称其已进入本阶段候选，也不将其作为功能排除。

发布累计基准仍为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`，本阶段候选包含两上游累计 181 个去重非合并提交。累计范围继续覆盖管理员范围权限、MCP OAuth、密钥摘要与安全依赖、邮箱黑名单、图片实际输出与尺寸计费、Grok/Gemini 协议、质量/性能规则与恢复、严格分层、账号健康、个人密钥与分组回退、调度 outbox、QQ 奖励/成长/跟进/GIF、Codex 292/332/780、Excel 授权、Mihomo、BPS 和 Astra/VM 等此前尚未发布的更新。

### 本阶段融合

- 逐段解决 8 个文件、11 个冲突块。`OpenAIUsage` 及响应解析同时保留 30m/12h 写入明细、缓存证据与图片字段；非零渐进用量和终态整体权威语义继续保留。
- 计费和日志使用同一组归一化的总量与 TTL 桶。BPS 将缓存创建按普通输入计费时同时清零总量和两类 TTL，不修改原始上游测量；下游 JSON/SSE 回显也清零两种 TTL，保留读取量、输入总量和无关扩展字段。
- 补齐 WebSocket 每轮/累计用量及适配器的 TTL 传递，沿用与 HTTP 相同的完整性校验及未知明细退回总量价格策略；embedding 与 Responses 到 Messages 的转换保留匹配的原始 TTL，不能用不匹配的观测覆盖规范总量。
- 渠道保持单模型自动填充、手工编辑及异步响应竞态保护、按默认价格归组和 DeepSeek 显式拆价。新增 12h 字段参与手工设置判断、默认价格复制与归组签名，避免静默覆盖价格或将不同定价的模型合并。中英文缓存价格标签同时保留。
- orphan 分配测试复用本项目已有的带超时子进程隔离，保留主上游隔离意图与原分配断言；没有重复启动两层子进程或放宽阈值。
- 保留 Antigravity 强制查询、按物理/cgroup/GOMEMLIMIT 自适应请求体预算和 `os.Root` 限定 cgroup 读取、Fast 免费输入价格倍率修复及图片格式说明。修复新增 `250_openai_cache_write_ttl.sql` 的末尾空白。

### 排除与兼容性

逐树核对主上游缺失的 65 个路径均为退役批量生图；已融合第二上游缺失的 73 个路径仍为 70 个批量专属文件、两条共享账号池专属路径和此前 lint 清理的无调用方 `codex_harvest_780_cache.go`。实际 780 探针与反馈保持。完整专属路径沿用上一节清单；明确排除 `backend/migrations/255_retire_shared_account_pool.sql` 与 `backend/migrations/retire_shared_account_pool_integration_test.go`，以及批量 ORM、handler/repository/service、panel 批量认证、前端 API/入口/文案/指南与 `docs/BATCH_IMAGE_MVP.md`。混合文件的批量接线、配置、分组权限/计费、路由导航继续不恢复，普通账号/代理池、通用面板密钥认证、普通生图及异步单图任务均保留。

发布基准 354 份历史 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 份兼容文件逐字节不变；累计新增 53 份 SQL，本阶段新增可重复执行的 250 号 TTL 字段迁移，不删表、旧数据或冻结余额。累计剩余产品边界沿用上一节的 16 项具体风险：不可逆摘要/质量迁移及旧实例租约、旧批量队列结算、VM 桥接依赖、Coding Plan 快照窗口、EasyPay 非标准回调、代理 DNS 边界、黑名单缓存/失败空名单、严格票据费用、图片 URL 凭证、有限断连排水、通知尽力投递、配额 DB 补写无持久重试、凭据密钥持久化、主动验证费用，以及混合版本槽位 TTL 与 outbox 回滚限制。

本阶段仅修改工作树，保留真实索引与全部 :2/:3；未执行 fetch、git add、commit、push、标签、发布或服务重启。


### 本阶段验证

原始 Go 1.27.3 与依赖版本下，WebSocket、config、sysutil 三包测试及 Go vet 通过；全树 Go 语法和重复复合字面量字段检查通过。前端依赖与锁文件一致，实际 vue-i18n 为 11.4.16，类型检查与完整 ESLint 通过。功能排除及 7 项规则测试通过；临时索引当前与发布累计空白检查、冲突标记检查通过，真实索引与 HEAD 保持不变。

完整后端单元、integration 标签编译、govulncheck 和全量前端测试均已尝试，未把未完成检查报告为通过：integration 包加载缺少 MCP 的部分传递依赖；全量前端完成 178 个文件且没有断言失败后，因并发编译资源争用收敛到受影响集合。沙箱和验证执行条件不列入产品风险。首次定向前端 16 个文件、284 项断言全部通过，退出阶段尝试向只读依赖缓存写 results.json，随后使用禁用测试缓存的原测试集合重跑；没有修改产品配置或降低断言。

禁用缓存后的前端受影响集合重跑：16 个文件、284 项测试全部通过，进程正常退出。

服务、仓储和管理员处理器定向回归最终重跑：三个包全部通过，287 项测试及子用例通过，覆盖 TTL 解析/计费、BPS 已知与未知生命周期、规范用量转换及 orphan 分配隔离。未知 TTL 的原聚合费用断言仍保留，明确 TTL 的场景独立验证 12h 费率，未放宽计费精度。

最终 Vite 生产构建通过，产物仅写入 `/tmp/nov9-main-frontend-dist`。验证用 `frontend/node_modules` 链接已移除，不生成或替换仓库发布目录；服务版本保持 `2026.10.23`，本阶段未发布新版本。


## 2026-11-09 第二上游文本与语义冲突审查（第 1/3 轮）

接手 `HEAD=7f8c2c93a`，以 `origin/main=44f08e2d2` 为本项目参照，保留已融合的 `upstream/main=ee58c0013`，完成 `overdraft/sub2api-custom=87eea4e9b` 的工作树融合。已阅读 AGENTS.md、两上游非合并提交记录、双方 stage、自动合并差异及前轮审查。按本轮明确指令不 fetch、不 git add、不提交、不推送、不打标签、不发布、不重启服务；真实索引和全部 :2/:3 保持供外层临时索引复核。

发布累计基准仍为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`；累计审查覆盖两上游 183 个去重非合并提交。追加本节前候选累计净变化为 2255 个文件、228528 行新增、24274 行删除；本次第二上游相对接手 HEAD 为 172 个文件、15486 行新增、441 行删除。统计基于候选临时索引，不用本轮两条新增提交替代整个未发布窗口。

### 冲突及保留行为

- 逐块处理 10 个文件、13 个文本冲突块。服务版本维持 `2026.10.23`，`FORK_VERSION` 保留第二上游版本追踪，不宣称本项目已发布新版。
- OpenAI 网关用量结构、响应处理和日志计费同时保留 30m/12h 缓存桶、缓存质量证据和图片字段，消除重复字段。保留主上游阶段已补齐的 WebSocket、适配器、embedding 和 Responses→Messages TTL 传递，规范总量与明细一致后才使用分桶价格。
- BPS 按普通输入计费时归零缓存创建总量及两种 TTL，客户端 JSON/SSE 同步清零；上游原始测量、读取量、流非流、余额与订阅断言均保留。回归同时验证未知 TTL 聚合价格、本项目 1:1 和第二上游 1:3 两种分桶比例，保留精度阈值。
- 渠道保留单模型自动填价、手工编辑/零价保护、对象和模型异步竞态保护、按默认价归组及 DeepSeek 显式拆价。12h 字段参与已有复制及手工检测，不用第二上游简化实现覆盖本项目保护。
- orphan 分配测试复用本项目带超时子进程隔离，保留第二上游新增用例及原分配断言，清理仅为重复隔离服务的 import。
- 完整保留第二上游 `1494426d8`、`87eea4e9b` 的发票申请/管理/PDF/费用、固定/折扣/加赠充值券、阶梯叠加策略、发放快照与幂等、取消释放与迟到付款审核、微信支付 OAuth 券上下文、QQ 券奖励和查询、AI/图片独立设置、回复策略/合并/预算/持久化投递及监控展示。
- 用户发票与优惠券查询始终限定认证用户；PDF 下载限定归属及已开票状态，使用附件/no-store/nosniff。发票申请锁支付订单并条件绑定，费用从可用余额条件扣除，失败回滚、驳回按原费用仅退款一次；退款的最终状态更新复核发票占用。受限管理员密钥对未登记发票/券路由保持默认拒绝，全权管理员及既有后台 JWT 仍可管理，不扩大已有权限。
- 优惠券按用户/模板及订单/券锁序串行化，规则快照不随模板修改。迟到付款遇券已复用或作废时保留收款记录、拒绝自动重复优惠，待管理员审核重试后兑现原承诺；普通支付、返利本金和充值奖励继续排除免费赠送部分。
- 累计保留范围管理员、MCP OAuth、安全依赖与密钥摘要、邮箱黑名单、图片输出/尺寸计费、Grok/Gemini、质量/性能规则/自动恢复、严格分层、个人密钥和分组回退、调度 outbox、QQ 成长/奖励/跟进/GIF、Codex 292/332/780、Mihomo、Excel 授权、BPS、Astra/VM、普通账号与代理池及异步单图。没有其他功能例外。

### 排除与数据库兼容

主上游缺失的 65 条路径全部为批量生图；第二上游缺失的 73 条路径为 70 条批量专属文件、两条共享账号池文件及前轮 lint 清理的无调用方 `codex_harvest_780_cache.go`。实际 780 探针及反馈路径完整保留。此次第二上游 244 条增量路径没有因冲突处理退回旧内容；与第二上游不同的混合文件均保留本项目功能和退役排除。

本轮继续明确排除共享账号池专属路径：

- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

本轮逐树复核并明确排除以下批量专属路径及混合文件内的批量字段/接线/权限/计费/测试/导航/文案；混合文件中的其他功能完整保留：

- `backend/cmd/server/wire.go`
- `backend/cmd/server/wire_gen.go`
- `backend/cmd/server/wire_gen_test.go`
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/client.go`
- `backend/ent/ent.go`
- `backend/ent/group.go`
- `backend/ent/group/group.go`
- `backend/ent/group/where.go`
- `backend/ent/group_create.go`
- `backend/ent/group_update.go`
- `backend/ent/hook/hook.go`
- `backend/ent/intercept/intercept.go`
- `backend/ent/migrate/schema.go`
- `backend/ent/mutation.go`
- `backend/ent/predicate/predicate.go`
- `backend/ent/runtime/runtime.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/ent/schema/group.go`
- `backend/ent/tx.go`
- `backend/internal/config/config.go`
- `backend/internal/config/config_test.go`
- `backend/internal/handler/admin/group_handler.go`
- `backend/internal/handler/admin/group_handler_simple_mode_test.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/handler/dto/mappers.go`
- `backend/internal/handler/dto/types.go`
- `backend/internal/handler/gateway_model_allowlist_listing_test.go`
- `backend/internal/handler/handler.go`
- `backend/internal/handler/security_audit_media_submit_test.go`
- `backend/internal/handler/security_audit_order_test.go`
- `backend/internal/handler/wire.go`
- `backend/internal/repository/api_key_repo.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/repository/group_repo.go`
- `backend/internal/repository/usage_billing_repo.go`
- `backend/internal/repository/usage_billing_repo_unit_test.go`
- `backend/internal/repository/wire.go`
- `backend/internal/server/api_contract_test.go`
- `backend/internal/server/middleware/api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/server/routes/gateway.go`
- `backend/internal/server/routes/prompt_audit_route_coverage_test.go`
- `backend/internal/server/routes/user.go`
- `backend/internal/service/admin_group.go`
- `backend/internal/service/admin_group_duplicate.go`
- `backend/internal/service/admin_group_duplicate_test.go`
- `backend/internal/service/admin_service.go`
- `backend/internal/service/admin_service_group_test.go`
- `backend/internal/service/api_key_auth_cache.go`
- `backend/internal/service/api_key_auth_cache_impl.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `backend/internal/service/group.go`
- `backend/internal/service/group_unavailable_fallback_test.go`
- `backend/internal/service/usage_billing.go`
- `backend/internal/service/wire.go`
- `deploy/docker-compose.dev.yml`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/api/index.ts`
- `frontend/src/components/layout/AppSidebar.vue`
- `frontend/src/components/user/dashboard/UserDashboardQuickActions.vue`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/admin/overview.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/en/common.ts`
- `frontend/src/i18n/locales/en/dashboard.ts`
- `frontend/src/i18n/locales/en/index.ts`
- `frontend/src/i18n/locales/en/landing.ts`
- `frontend/src/i18n/locales/zh/admin/overview.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/i18n/locales/zh/common.ts`
- `frontend/src/i18n/locales/zh/dashboard.ts`
- `frontend/src/i18n/locales/zh/index.ts`
- `frontend/src/i18n/locales/zh/landing.ts`
- `frontend/src/router/index.ts`
- `frontend/src/types/index.ts`
- `frontend/src/views/admin/DashboardView.vue`
- `frontend/src/views/admin/GroupsView.vue`
- `frontend/src/views/admin/__tests__/GroupsView.codexManifest.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.duplicate.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.strictFailover.spec.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

保留发布基准 354 份 SQL 和 `backend/internal/repository/migrations_runner.go` 共 355 份历史兼容文件，逐字节不变。累计新增 58 份 SQL，本阶段新增 344、345、346、348、349；250 与 345 的 TTL 加列均为相同的 `IF NOT EXISTS`，可共存，不删任何一方迁移。批量生图历史迁移、checksum 兼容记录、旧表、记录、冻结余额不变。344/346 新增发票及费用，348 新增 QQ 投递元数据，349 新增充值券及 QQ 奖励约束，不引入共享账号池或批量任务。

### 累计剩余边界

沿用主上游审查的 16 项具体产品边界：密钥摘要/质量归档回滚及旧实例租约协调；旧批量队列由旧版结算/取消核冻；VM 停桥前解绑恢复代理；Coding Plan 快照刷新窗口；EasyPay 标准回调约束；环境代理最终 DNS 解析边界；邮箱黑名单 60 秒缓存与首次数据库失败空名单；严格票据拒绝后已有上游费用；BPS 图片 URL 凭证；有限断连排水后的迟到 usage；有限队列通知丢失；配额 DB 补写无持久重试；Excel/机器人加密密钥持久化及跨实例一致；授权/恢复/准备/诊断/主动测试产生上游费用；混合版本 API Key 槽位 TTL；outbox 回滚前排空。

本轮新增需运维处理的产品边界：迟到付款遇优惠券已复用或作废时，会进入已收款待人工审核状态，需要管理员检查并重试履约，不能假定支付回调成功即自动到账。QQ 图片输入预算中的每图 1024 token 是规划估算，不是供应商实际账单，实际 usage 仍独立记录并按已有余额/配额规则计费。

### 本阶段最终验证

服务层收窄测试集合正常退出，249 项测试及子用例通过；4 项依赖 PostgreSQL 的优惠券/发票生命周期与并发用例跳过，不宣称数据库集成已验证。QQ 策略/预算/队列/奖励等定向集合 42 项通过；`internal/service/openai_ws_v2`、`internal/coupon`、`internal/adminaccess`、`internal/config`、`internal/sysutil` 及管理员处理器受影响集合通过。Go 全树语法与重复复合字面量字段检查通过。

前端 39 个受影响文件共 359 项断言分别通过：首次 38 文件、356 项通过，语言键完整性文件因 worker 加载 raw 源码超时未加载；该文件单独重跑 3 项通过。类型检查、完整 ESLint、Vite 生产构建通过，产物仅写入 `/tmp/nov9-custom-frontend-dist`，临时依赖符号链接已移除。

完整后端单元测试、集成标签编译、生产构建、后端 lint 与两端安全检查已尝试但未全部完成：部分 MCP 传递依赖离线缺失，部分测试依赖监听端口或数据库，另有检查超时；不报告完整验证或安全检查通过。运行日志保存在 `/tmp/nov9-custom-review/`，这些验证限制不作为产品合并风险。

最终功能排除与规则测试、临时索引的当前及发布累计空白检查、全候选真实冲突标记检查通过；真实索引 SHA、30 条未合并 stage 记录及 HEAD 不变。当前工作树的文本与语义冲突均已处理，真实索引待外层检查后统一暂存。本轮没有发布新版本，原因是用户明确限定仅修改工作树。

## 2026-11-09 最终双上游兼容审查（第 1/3 轮）

本阶段接手候选 `7378f213e`，本项目参照为 `origin/main=44f08e2d2`，两上游分别为 `upstream/main=ee58c0013`、`overdraft/sub2api-custom=87eea4e9b`。外层已完成前两阶段合并，接手时真实索引没有未合并条目；本阶段不创建、清除或覆盖 stage 记录，不将上一阶段的 30 条 stage 描述为当前状态。HEAD 与真实索引保持接手状态，最终修改交由外层临时索引复核。

累计范围仍从实际发布基准 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起算，包含两上游 183 个去重非合并提交和此前合并但尚未发布的更新。接手候选累计为 2255 个文件、228718 行新增、24274 行删除。逐项复核主上游本轮 75 条增量路径和第二上游 244 条增量路径，没有用提交数较少或文件与当前基线相同作为忽略功能的理由。

### 双方实现与排除范围复核

- OpenAI HTTP、JSON/SSE、WebSocket、embedding 和 Responses 转换的缓存总量及 30m/12h 明细继续贯通；未知或不一致明细不推算长时缓存价格。缓存质量证据、图片计费、BPS 原始测量与普通输入计费策略同时保留，BPS 客户端回显与落账同步清零写入明细。
- 渠道单模型填价保留显式零价、手工修改、异步竞态、默认价格归组及 DeepSeek 拆价保护。主上游 Antigravity 强制查询、自适应请求体预算、cgroup 读取限制、Fast 倍率和图片格式说明均保留。orphan 测试复用本项目已有超时子进程隔离并保留双方断言，没有退回进程内分配计数。
- 发票申请、费用、PDF、充值券及阶梯叠加、QQ 券奖励、AI/图片独立配置、接话策略/合并/预算和持久化投递完整保留。复核用户归属、PDF 下载状态、订单与券锁序、条件扣费、申请失败回滚、驳回一次退款及退款写入的发票占用复核。受限管理员密钥对未登记路由默认拒绝，全权密钥与后台管理员 JWT 仍可操作。
- 累计保留范围管理员密钥、MCP OAuth、密钥摘要与依赖安全更新、邮箱精确黑名单、图片实际输出/尺寸计费、Grok/Gemini 兼容、质量/性能规则及恢复、严格分层、个人密钥/分组回退、调度 outbox、QQ 成长/奖励/跟进/GIF、Codex 292/332/780、Excel、Mihomo、BPS、Astra/VM、普通账号与代理池、普通生图和异步单图。
- 纠正上一阶段路径清单的表述：`backend/internal/server/middleware/panel_api_key_auth.go` 的通用认证实现与当前 `panel_key_auth.go` **逐字节相同**，是重命名保留，不能将整份认证实现算作批量功能排除。`panel_key_auth_test.go` 保留归属、状态、IP、分组与额度断言；仅把批量任务测试路由替换为实际保留的主动密钥测试路由，并保持普通 GET 模型列表的额度校验。
- 两上游候选缺失路径中，主上游 65 条均属批量功能；第二上游 73 条包括 68 条批量专属路径、上述两条认证/测试重命名、两条共享账号池专属路径及前轮删除的无调用方 `codex_harvest_780_cache.go`。780 实际探针和反馈仍在，未把无关的通用认证或普通池功能排除。

本轮共享账号池仍明确排除 `backend/migrations/255_retire_shared_account_pool.sql` 与 `backend/migrations/retire_shared_account_pool_integration_test.go`。批量专属文件及混合文件内的接线、路由、分组权限、计费、ORM、队列、worker、导航、文案及专属测试继续按上一阶段逐路径清单排除，但从整文件排除清单移除通用 `panel_api_key_auth.go`。补充明确核对的批量代码位置：

- `backend/internal/server/middleware/group_model_allowlist_test.go`：批量路由测试；普通分组模型白名单仍保留。
- `deploy/EDGE_SECURITY.md`：批量入口说明；普通边缘安全部署说明仍保留。
- `frontend/src/i18n/locales/en/admin/accounts.ts`、`frontend/src/i18n/locales/zh/admin/accounts.ts`：批量任务专属说明；Google One 等同名共享额度池文案与其他账号功能仍保留。

发布基准的 354 份 SQL 与 `backend/internal/repository/migrations_runner.go` 共 355 份历史兼容文件再次逐字节核对一致，累计新增 SQL 为 58 份。250/345 的 TTL 加列均为 `IF NOT EXISTS`，不互相替换。发票、费用、投递和优惠券迁移不包含共享账号池或批量任务；历史批量表、数据、字段和冻结余额均保留。

### 累计剩余产品边界

前两阶段记录的具体边界仍适用于整个未发布窗口：密钥摘要/质量归档迁移不能只回滚镜像恢复，旧实例需协调软删除和执行租约；旧批量任务须由旧版完成或取消并核冻；VM 停桥前需解绑恢复代理；Coding Plan 快照刷新窗口内仍可能短冷却重试；EasyPay 非标准回调需对账；环境代理端最终 DNS 不受本地预检约束；邮箱黑名单存在 60 秒缓存及首次读库失败空名单；严格票据拒绝不能撤销既有上游费用；BPS 图片完整 URL 在有效期内具有访问能力；有限断连排水后的迟到 usage 无法补记；有限通知队列会丢通知；配额 DB 补写没有持久重试；凭据加密密钥须持久化并跨实例一致；主动验证/恢复/准备/诊断会产生上游费用；混合版本 API Key 槽位 TTL 需统一配置；旧版本回滚前须排空 outbox 补偿表；优惠券已复用/作废的迟到付款需管理员审核重试。QQ 图片的每图 1024 token 仅为输入规划估算，不能视作实际账单或费用上限，实际 usage 仍独立计费。

本阶段没有发布新版本；服务版本仍为 `2026.10.23`，`FORK_VERSION` 仅追踪第二上游。按用户要求不 fetch、不 git add、不提交、不推送、不打标签、不发布、不重启服务。

### 最终阶段验证

- 服务层选取 251 个测试入口，803 项测试及子用例通过；4 项 PostgreSQL 生命周期/并发用例跳过，不宣称数据库集成已验证。QQ 策略/预算/奖励定向集合 42 项、认证中间件集合 42 项通过；WebSocket、coupon、adminaccess、config、sysutil 五个包的单元测试通过。
- 服务层首次扩选包含需要监听端口的 VM 路由测试而中断，随后按原始断言执行上述明确集合；没有修改产品代码、测试配置或放宽断言来规避失败。完整后端单元、数据库集成和安全验收本阶段没有完成，前两阶段未完成的检查也没有被视为通过。
- 前端完整测试正常退出：495 个文件、4364 项测试全部通过；类型检查、完整 ESLint 和 Vite 生产构建通过。复用的依赖目录与当前 manifest/lockfile 逐字节一致，vue-i18n 为 11.4.16；临时符号链接已移除，生产构建仅输出 `/tmp/nov9-final-frontend-dist`。
- 全树 Go 语法、重复复合字面量字段及声明检查通过；功能排除与 7 项规则测试通过。最终候选用独立临时索引检查本阶段及发布累计空白、真实冲突标记与功能排除，真实索引 SHA 和 HEAD 保持不变。决策 JSON 按指定完整 schema 校验，日志及审查中间结果保存在 `/tmp/nov9-final-*`。

## 2026-11-10 主上游文本与语义冲突审查（第 1/3 轮）

本阶段基线为 `origin/main=0dae8a618`，正在合并 `upstream/main=e2c981219`，第二上游参照为 `overdraft/sub2api-custom=34606511b`。阅读双方提交、冲突 stage、自动合并结果及发布累计差异；本阶段是外层流程的主上游合并修复，不提前替换第二上游合并阶段。候选保留第二上游已融合的 `87eea4e9b` 全部非排除功能；新增 `8ec92375d`（粘性路由重绑、SmartWS、固定 IPv6 出口、QQ 奖励编辑）及 `34606511b`（请求 Fast 定价）已审阅，须由后续第二上游阶段完整融合，不视为功能排除或已进入本候选。

发布累计基准为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`。本候选覆盖两上游累计 216 个去重非合并提交，包含此前已合并但尚未发布的更新；本阶段主上游新增 33 个非合并提交、106 条变更路径。

### 冲突与融合行为

- 逐段处理 14 个文件中的文本冲突；真实索引保留原有 42 条 stage 记录，供外层临时索引检查后统一暂存。
- 两个 Anthropic 兼容转发入口先统一执行账号错误策略，包括默认切换列表外的状态码；同时保留余额耗尽切换、429 标记、原始状态及响应头、普通账号池重试约束，避免重复执行账号策略。
- 调度 hydrate 失败总是清理已传入的释放回调；成功路径继续保留代理预留一致性校验、利润门禁和 ReleaseFunc 归属，不提前释放成功选择。
- OpenAI 过载仅在 OpenAI 平台应用请求级容量语义，显式模型冷却优先于同账号重试；原有余额限制、OAuth 429 deadline、毫秒/正文 retry hints 和 HTTP 观测状态保持。
- WebSocket Relay 组合可配置 semantic/visible TTFT 与 VM 中断确认、逐轮用量及有限断连排水。未注入判定函数时继续使用本项目既有语义输出判定，空 delta、元数据和纯终止事件不计为首 token。分配回归复用本项目带超时的子进程隔离，保持双方原分配断言。
- 搜索启用重连、完整历史校验和后续轮失败禁止重放首帧全部保留。修复自动合并遗漏的 `currentPayloadBytes` 引用：本项目发送边界已按 pin 后的最终 payload 计算长度，不恢复失效的外层长度缓存。
- 账号刷新保留行与缓存用量，同时保留容量列、过滤器、平台/分组面板和模型同步诊断。密钥用量采用独立可取消请求、隐藏列不查询、过期响应不回写；新增加载提示，缺失或失败仍显示“—”，不伪装为零消费。设置保存浮标保留，独立的 GPT Direct 与备份页不显示公共保存按钮。
- 原子消费 refresh token、UTF-8 校验、Codex Page 外部上下文归一化、sealed function call 元数据、会话 seed 稳定性、最终 effort 策略校验、Gemini 正文排除思考摘要、Antigravity 工具结果顺序及 Pro Argon 配额隔离全部保留。
- 保留 Claude 5.2 与 Sonnet 5.5 价格修复、价格哈希不一致后重试、按实例配置 EasyPay 退款成功码和六位充值倍率。额外修复倍率乘百万时极小正数归零、极大有限值溢出的问题，使用十进制格式化/回读校验；增加最小正倍率、极小非法倍率及极大有限倍率回归。

### 排除与数据库兼容

主上游缺失的 65 条路径均为批量生图专属实现；已融合第二上游的缺失路径中，68 条为批量专属文件、两条为共享账号池迁移/测试、两条为通用认证重命名，另一条为此前已清理的无调用方 780 缓存辅助文件。通用 `panel_key_auth.go` 与第二上游 `panel_api_key_auth.go` 逐字节相同，普通认证、780 探针及反馈均保留，不将它们当作产品功能排除。

本轮在 `.gitignore` 中合并普通图片说明 `docs/OPENAI_IMAGES_CODEX.md`，明确拒绝恢复 `docs/BATCH_IMAGE_MVP.md` 的跟踪例外。批量专属路径继续按此前完整逐路径记录排除，包括 ORM/schema、handler/repository/service、前端 API/composable/页面/文案及专属测试。混合文件中的批量接线、队列/worker、权限/计费开关、配置、路由/导航继续不恢复；普通生图及异步单图完整保留。

共享账号池继续明确排除 `backend/migrations/255_retire_shared_account_pool.sql` 与 `backend/migrations/retire_shared_account_pool_integration_test.go`；用户/管理员入口、共享市场调度、权限与钱包支持均未恢复。普通账号池、代理池、Astra 内部票据池、同名 Google One 共享配额概念不受影响。

发布基准的 354 份历史 SQL 逐字节不变，`migrations_runner.go` 的既有校验和兼容规则块逐字节保留。累计新增 59 份 SQL；本阶段新增 `249_add_usage_logs_api_key_cost_index_notx.sql`，仅并发创建 API Key 用量覆盖索引，迁移重试会先清理无效索引。不删除历史批量表、数据、冻结余额，也不执行共享账号池退役迁移。250/345 TTL 字段迁移的幂等性继续保持。

### 累计保留功能与剩余边界

此前未发布的范围管理员密钥、MCP OAuth、密钥摘要/依赖安全更新、邮箱黑名单、图片实际输出/尺寸计费、Grok/Gemini 兼容、质量/性能规则与恢复、严格分层、个人密钥和分组回退、调度 outbox、Codex 292/332/780、Excel、Mihomo、BPS、Astra/VM、发票申请/费用/PDF、充值券/阶梯叠加、QQ AI/图片独立连接、接话/预算/持久化投递、优惠券奖励及成长/GIF均保留。

上一阶段仍存在的具体产品边界继续覆盖整个累计窗口：摘要/质量迁移不能只回滚镜像，旧实例须协调软删除及租约；旧批量任务须由旧版结算/取消并核冻；VM 停桥前需解绑恢复代理；Coding Plan 快照刷新窗口内可能短冷却重试；EasyPay 非标准回调需对账；环境代理最终 DNS 不受本地预检约束；邮箱黑名单有 60 秒缓存和首次读库失败空名单；严格票据拒绝不能撤销已有上游费用；BPS 图片 URL 在有效期内具有访问能力；有限断连排水后的迟到 usage 无法补记；有限通知队列可能丢通知；配额 DB 补写没有持久重试；凭据加密密钥须持久化并跨实例一致；主动验证/恢复/准备/诊断会产生上游费用；混合版本 API Key 槽位 TTL 须统一配置；旧版回滚前须排空 outbox；优惠券已复用/作废的迟到付款需人工审核重试；QQ 每图 1024 token 仅是规划估算，不能视为实际账单或费用上限。

本阶段仅修改工作树，未 fetch、git add、commit、push、打标签、发布或重启服务；服务版本保持 `2026.10.23`，不宣称已发布新版本。


## 2026-11-10 双上游候选集中验证修复（第 1/3 轮）

逐项读取普通测试、unit、integration 三份独立失败日志，去重后共有六类失败，本轮集中处理：

- `TestCapacityRecoveryWSRetriesOnlyCurrentTextTurn/ctx_pool` 与 `TestUpstreamErrorRetryWebSocketPreservesCurrentTurn` 的两个 `turn_2` 子例：native ingress 的兜底 defer 再次包装已构建的当前轮失败，覆盖为 nil 正文，分别触发 1013 关闭与“正文不包含 second question”。兜底现只包装没有当前轮标记的失败；显式安全正文与显式 nil 均保留。仅完整历史允许当前轮重试，孤立工具结果、容量失败携带工具结果、已输出内容和已有 usage 的禁止重试规则继续保留。
- `TestOpenAIUserAffinityCapacityAndQualitySpilloverPreserveOwner/{legacy,advanced}/quality_held=false`：第二上游新增普通会话的容量溢出准入后重绑时，遗漏用户亲和绑定的临时溢出语义。legacy 与 advanced 均恢复 `PreserveStickyBinding`；普通会话成功准入后重绑及明确质量/硬失败的迁移继续保留。
- `TestOpenAIWSPassthroughFirstTokenFollowsTTFTMode/semantic`：容量保护暂存推理元数据，导致 relay 以可见输出到达时间记录语义 TTFT（901ms，而上限为 550ms）。缓冲帧现保留上游接收时间，relay 在正常读取和断连后的内存结算中使用该时间；不提前提交容量尝试，不释放未提交元数据，不改变计费 usage。新增无监听端口的双模式时间回归。
- `TestOpenAIResponsesWebSocket_NativeLaterTurnUsageLimitDoesNotReplayFirstMessage/handshake_after_disconnect`：账号新增的默认五次 429 握手重试超过测试五秒读取预算，得到 -1 而非 1013。该测试显式将额外重试设为零，单独验证耗尽后的禁止首帧重放；产品默认重试次数与已有握手重试专项回归不变。
- `TestGuardEvaluatorFlagSharedDeadlineFailClosedAndContextCancel/all_failovers_share_first_endpoint_deadline`：繁忙执行器可能让第一次 35ms 等待耗尽整个 70ms 预算，实际调用一次而非两次。移除首次人为延迟，改为精确断言两个端点的 deadline 相同；70ms 总预算、第二端点 500ms 配置、调用数、超时计数、失败关闭和取消断言全部保留。

同时检查 Release、打包和发布元数据：两个 GoReleaser 配置显式注入所选版本，避免独立标签构建沿用旧 VERSION；矩阵收集归档前核对真实 `dist/metadata.json` 的版本和完整提交，再核对 checksum，拒绝将错误构建重新标记为候选版本。工作流步骤与回归同步更新，矩阵、普通/简化发布、dry-run、镜像与 updater 校验继续保留。

本轮没有新增功能排除路径：共享账号池和批量生图继续按上述完整路径记录排除，普通生图、异步单图和其他双上游功能保留。历史 SQL 及 `backend/internal/repository/migrations_runner.go` 没有修改，不操作历史表、记录或冻结余额。

验证证据：调度/用户亲和/容量暂存/安全重试正文定向普通及 unit 标签测试通过；WebSocket relay 全包通过；安全审计原失败函数连续 20 次通过；受影响 service、handler、securityaudit、relay 四个包的 Go vet 通过；Release 工具 16 项与功能排除规则 7 项通过，功能排除扫描与 diff 空白检查通过。日志位于 `/tmp/sub2api-concentrated-*.log`。

验证限制：当前沙箱禁止监听本地端口，`TestCapacityRecoveryWSRetriesOnlyCurrentTextTurn`、`TestOpenAIResponsesWebSocket_NativeLaterTurnUsageLimitDoesNotReplayFirstMessage`、`TestOpenAIWSPassthroughFirstTokenFollowsTTFTMode`、`TestUpstreamErrorRetryWebSocketPreservesCurrentTurn` 的原网络链路需外层重新验证，错误为 `httptest: failed to listen on a port: socket: operation not permitted`；完整安全审计包的 `TestOpenAICompatibleScannerRequestContract` 同样受此限制。`go test ./cmd/server -run '^$'` 在包加载阶段缺少 `github.com/google/jsonschema-go v0.4.2`、`github.com/segmentio/encoding v0.5.4`、`github.com/yosida95/uritemplate/v3 v3.0.2`，模块缓存只读且本轮使用 `GOPROXY=off`，未改依赖版本来规避；不宣称完整构建已通过。外层仍需执行普通、unit、integration、安全及构建的整套验证。

本轮仅修改工作树，没有 fetch、提交、推送、打标签、发布、重启服务或读取密钥；没有发布新版本，服务 VERSION 保持 `2026.10.23`。

## 2026-11-10 双上游候选集中验证修复（第 2/3 轮）

逐份读取失败清单指定的三个独立日志：后端单元测试 `_.log.FJaoF7`、后端集成测试 `_.log.6mK8zm` 和后端生产构建 `_.log.VxpBU7`。共同错误均为 `no space left on device`：编译器无法写入 `$WORK/.../_pkg_.a`、`vet.cfg` 或 `importcfg.link`，链接器报 `mapping output file failed`。`TestAuthIdentityFoundationSchemas` 的失败同样来自 `entc/load` 子进程写盘失败，不是 schema 断言变化；日志没有暴露新的业务断言失败，编译中断的包仍须重跑。

验证脚本此前只挂载模块与构建缓存，Go 临时工作目录及 `/tmp/sub2api-server` 仍写入容器文件系统。本轮让 `docker_go` 为每次调用创建独立宿主机临时目录并绑定到容器 `/tmp`，显式设置 `TMPDIR` 和 `GOTMPDIR`，覆盖普通、unit、integration 测试、嵌套 ent 加载及生产构建。函数使用独立子 shell 和 EXIT 清理，仅删除本次创建的目录；保留 Docker/测试原始退出码及外层数据库清理 trap，不清理共享缓存或其他任务的临时目录。回归覆盖包含空格的路径、连续检查隔离、成功及 23/125 失败状态、临时目录创建失败和无关文件保留；该回归对原始脚本的 12 个子例均失败，对修复后脚本全部通过。

本轮完整同步自动化回归执行 115 项，113 项通过、2 项按既有条件跳过；集成验证器的 9 项、Go 工具链与存储的 8 项均包含在该集合内。Release、打包和发布元数据的 16 项回归全部通过，继续保留上一轮对所选版本注入、完整提交元数据与归档 checksum 的校验；无需新增发布配置修改。功能排除扫描、Shell 语法及差异空白检查通过。日志位于 `/tmp/sub2api-repair2-*.log`。

真实后端复验仍需外层环境完成：当前沙箱访问 Docker API 报 `permission denied while trying to connect to the docker API at unix:///var/run/docker.sock`，无法在此确认容器写层容量或执行 `go test -tags=unit ./...`、`go test -count=1 -tags=integration -timeout=30m ./...` 和 `CGO_ENABLED=0 go build -trimpath -o /tmp/sub2api-server ./cmd/server`。宿主机检查时约有 70 GB 可用空间；没有把脚本回归视为这些真实后端检查通过，也没有通过跳过测试或放宽断言绕过原失败。

本轮没有新增功能排除路径，没有修改业务源码、历史 SQL、`migrations_runner.go` 或校验和兼容记录；共享账号池与批量生图继续排除，普通生图、异步单图及两上游其他功能保持。没有对项目执行 fetch、commit、push、打标签、发布、重启服务或读取密钥；服务 VERSION 仍为 `2026.10.23`，本轮没有发布新版本。


## 2026-11-11 主上游文本与语义冲突审查（第 1/3 轮）

本阶段基线为 `origin/main=d07960411`，合入 `upstream/main=530c5e3a4`；第二上游参照为 `overdraft/sub2api-custom=38ad66d30`。已逐项阅读主上游 26 条增量路径、两个上游的提交记录、冲突 stage 和自动合并结果。第二上游已融合至 `34606511b`，其最新 `38ad66d30` 的 193 条增量路径及合并说明已纳入兼容核对；按同步脚本的顺序，该提交仍由后续第二上游阶段合入，本阶段不将它误报为已合入，也不把其普通功能列作排除。

发布累计基准为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`。两个上游截至上述参照共有 223 个去重非合并提交，其中第二上游最新提交尚待下一阶段处理。累计审查保留此前未发布的范围管理员密钥、MCP OAuth、密钥摘要及依赖安全更新、邮箱精确黑名单、图片实际输出与尺寸计费、Grok/Gemini 协议、质量/性能规则及恢复、严格分层、个人密钥与分组回退、调度 outbox、QQ 成长/奖励/跟进/GIF、AI/图片独立配置与预算/投递、发票申请/费用/PDF、充值券/阶梯叠加、Codex 292/332/780、Excel、Mihomo、BPS、Astra/VM、SmartWS 和固定 IPv6 出口。

### 文本与语义融合

- `backend/cmd/server/VERSION` 的唯一文本冲突按版本语义处理：服务保持当前已发布版本 `2026.10.23`；主上游 `0.2.21` 是来源版本，不提前当作本项目已发布版本。索引的 base/ours/theirs 保持原样，供外层核对。
- 保留 Claude Fable/Mythos 5.2 的 Anthropic/Bedrock 模型映射、账号状态缩写、白名单/预设、OpenCode 配置及 Codex 目录能力；不为 Antigravity 虚构模型映射。
- Responses/Chat/Anthropic 转换保留签名及 redacted thinking 历史、空思考签名、流式封装和工具调用顺序；新模型使用 adaptive thinking、默认 high，并检查采样及强制工具选择。旧模型路径继续保留。
- 新模型复用现有精确模型识别和定价目录优先逻辑，保留显式零价、5m/1h 缓存拆价、无旧版长上下文附加费及适用平台上的 Fast 倍率；不重复覆盖前轮已合入的 5.2 价格实现。同步版本测试的有效 fixture 随内置版本下限调整，低版本回退和手动配置优先规则仍保留。
- 主上游赞助说明更新及相应资源删除完整保留；本项目与第二上游已有的权限、计费、调度、授权、普通生图和异步单图接线没有被替换。

### 排除与数据库兼容

功能排除扫描通过。主上游存在而候选缺失的 65 个路径全部属于批量生图，逐路径明确继续排除如下；本阶段没有删除历史 SQL 或执行数据库操作：

- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

第二上游额外的三项批量专属测试也继续明确排除：

- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`

共享账号池专属路径继续明确排除：

- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

混合文件中的批量路由、注入/worker、分组权限/计费、配置、ORM 字段、导航及文案保持此前排除结果。通用 `panel_api_key_auth.go` 已以 `panel_key_auth.go` 保留；普通账号池、代理池、Google One 同名配额概念及实际 780 探针/反馈均不属于共享账号池排除项。第二上游新增的档位控制、SmartWS 表单和迁移等属于下一阶段普通更新，不能因本阶段尚未出现便认定为排除。

发布基准的 354 份历史 SQL 逐字节一致；候选累计新增 60 份 SQL。`migrations_runner.go` 的既有校验和兼容规则块逐字节一致，新增非事务索引恢复逻辑另行保留。批量生图的 159–169、187、234 迁移及兼容记录均在；不删除历史表、记录、字段或冻结余额。250/345 的重复 TTL 字段迁移保持 `IF NOT EXISTS` 兼容。

### 累计仍存的具体产品边界

此前完整累计风险仍适用：摘要/质量归档迁移不能只回滚镜像，旧实例须协调软删除与执行租约；旧批量任务须由旧版完成/取消并核冻；VM 停桥前须解绑并恢复代理；Coding Plan 快照刷新窗口内仍可能短冷却重试；EasyPay 非标准回调需对账；环境代理最终 DNS 不受本地预检约束；邮箱黑名单最多 60 秒跨实例缓存且首次读库失败为空名单；严格票据拒绝不能撤销已有上游费用；BPS 图片完整 URL 在有效期内具有访问能力；有限断连排水后的迟到 usage 无法补记；有限通知队列会丢通知；配额 DB 补写没有持久重试；凭据加密密钥须持久化且跨实例一致；主动验证/恢复/准备/诊断会产生上游费用；混合版本 API Key 槽位 TTL 须统一配置；旧版本回滚前须排空 outbox；优惠券已复用/作废的迟到付款需人工审核重试；QQ 每图 1024 token 仅为规划估算，不能当作实际账单或费用上限。

本轮仅修改工作树，没有 fetch、git add、commit、push、打标签、发布或重启服务；没有发布新版本。


### 本阶段验证

- Go 1.27.3：`claude`、`apicompat`、`domain` 三个包的 unit 测试全部通过；service 中 5.2 价格/请求/目录、5.5 兼容、Fast 资格及版本同步/设置的定向测试通过，补充的最新稳定版本选择和 OAuth 请求体归一化测试也通过。
- 前端三个受影响测试文件共 72 项全部通过；全量 TypeScript、ESLint 和 Vite 生产构建通过。只复用与当前 package/lockfile 逐字节一致的依赖；临时依赖符号链接与测试配置已经移除，构建产物位于 `/tmp/nov11-upstream-frontend-dist`。
- 15 份变更 Go 文件的 gofmt 检查、功能排除扫描及 7 项排除规则测试通过；本阶段和发布累计差异的空白检查通过，整个工作树没有真实冲突标记。Git HEAD、真实索引摘要以及 VERSION 的三个冲突 stage 均保持接手状态。
- 本阶段未执行完整后端单元/数据库集成、安全及发行构建验收；外层应在第二上游及最终兼容审查后执行完整验证。本节不以定向测试替代完整验证，也没有将其列作产品风险。验证日志为 `/tmp/nov11-upstream-*.log`。


## 2026-11-11 第二上游文本与语义冲突审查（第 1/3 轮）

本阶段接手 `HEAD=2288bbe075525d5dc9c651484ba9c44176455449`，合入 `overdraft/sub2api-custom=38ad66d3010b0400463c1b5aa150e6f7d1d84a90`；本项目参照为 `origin/main=d07960411`，主上游 `upstream/main=530c5e3a4` 已由前一阶段合入。本轮按用户要求不 fetch，只审阅现有引用、两上游提交记录、第二上游相对 34606511b 的 193 条变更路径、当前自动合并结果及全部 21 个冲突文件的 base/ours/theirs。没有执行 git add、commit、push、标签、发布或服务重启；真实索引及双方 stage 保持接手状态，交由外层统一检查和暂存。

发布累计范围从 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起算，两上游共 223 个去重非合并提交。审查覆盖此前已合并但尚未发布的范围管理员密钥、MCP OAuth、密钥摘要与依赖安全修复、邮箱精确黑名单、图片实际输出/尺寸及多张计费、Grok/Gemini 协议、质量/性能规则与恢复、严格分层、个人密钥/分组回退、调度 outbox、Codex 292/332/780、Excel、Mihomo、BPS、Astra/VM、QQ 成长/奖励/跟进/GIF、AI/图片独立连接与预算/持久化投递、发票费用/PDF、充值券及阶梯叠加、SmartWS 和固定 IPv6 出口。这些普通功能全部保留；本轮没有将第二上游文档中的已发布状态当作本项目已发布。服务 VERSION 保持 `2026.10.23`，FORK_VERSION 记录来源 `v0.2.21-custom.1`。

### 文本与语义融合

- `.gitignore` 同时保留本项目排除文档与第二上游合并说明的跟踪规则，不恢复批量生图文档例外；服务 VERSION 不改成来源版本。
- Ent 保留新 `force_openai_service_tier` 的全部 schema、CRUD、查询、upsert、默认值与校验器；按当前不含批量字段的 schema 逐项核对 51 个 runtime descriptor 索引，修正新字段索引为 50，后续字段整体顺移一位，GroupMutation 的容量为 69。没有采用含退役字段的上游偏移。
- 鉴权快照版本升至 32，完整保留本项目 v31 的 privacy 门槛、分组 RPM（含缓存不存在）及其他投影，新档位贯通缓存构建/恢复、仓储、DTO、分组复制与管理端。旧 Fast 布尔 API 继续兼容，显式档位优先；全局 pass/filter/block/force_priority 策略在分组强制之后继续生效。Excel BPS 保留原路径，免费 Fast 仍只适用于 priority。
- 按第二上游新计费约定，所有档位使用最终出站请求值计费，回包档位独立用于诊断；兼容转换的可计费部分流同样带正确档位。粘性缓存补偿只用于最终 OAuth/setup-token 账号，不把 API Key、Bedrock、Vertex 的普通付费输入改为缓存；原生 Anthropic 按量响应不改写上游用量。保留实际输出计数、尺寸、多张图片、显式零价、30m/12h 写入与 5m/1h 缓存定价及成本/额度归因。
- 网关 hydrate/代理预留校验失败仅释放已获取槽位；余额耗尽即使为 400 仍按账号 failover。显式模型冷却优先于 OAuth 429/容量重试，不因追加 deadline 恢复已禁止的重试。
- Native WS 的 defer 保留已验证的当前轮正文以及显式 nil 禁止重试标记，后续轮不会重放首帧；保留 VM interrupt、逐轮及管理端可配 TTFT、容量元数据暂存的上游接收时间、身份/票据/代理隔离和有限断连结算。工具 schema 内存断言继续复用带超时的独立子进程，不重复引入另一套 os/exec 隔离。
- 充值倍率保留六位小数及本项目对巨大有限值、微小正数舍入成零的保护；双方回归断言同时保留。EasyPay 实例退款成功码、金额有限性校验、原子 refresh token 消费、审计 worker 唤醒和定价刷新重试继续保留。
- SmartWS 并入编辑表单，同时保留按图片数量计费关闭清理、重复提交保护、白名单/严格分层校验、revision 冲突重载、失败反馈与部分保存提示；没有整体替换分组实现。
- 密钥页统一使用本项目已有的按列显隐、独立 AbortController 和竞态保护的异步用量 watcher，删除自动合并产生的第二个加载器，保持失败展示未知而非假零。账号刷新保留行和用量、Codex setup-token 门票状态与持久化筛选测试。修复 AccountsView 自动合并产生的重复 aria-busy/inert 属性。

### 迁移与兼容性修复

发布基准的 354 份历史 SQL 逐字节不变，`migrations_runner.go` 既有 checksum 兼容规则块逐字节保留；历史批量生图 159–169、187、234 均在，不删除表、记录、字段或冻结余额。

保留主上游 `249_add_usage_logs_api_key_cost_index_notx.sql` 与第二上游同 SQL 的 `351_add_usage_logs_api_key_cost_index_notx.sql`，runner 对两个文件名均执行无效索引清理，避免第一次并发创建失败后因为文件改号漏过恢复；两个别名均有 SQL mock 重试回归。二者均为 IF NOT EXISTS 的同名覆盖索引，不会创建两份索引。

第二上游 `352_group_force_openai_service_tier.sql` 逐字节保留；它替换的触发函数会遗漏本项目 308 已有的 image_count_billing 条件。追加 `353_group_billing_auth_cache_compat.sql` 合并全部旧条件、新档位条件以及 OAuth/privacy/免费 Fast 门槛，保留摘要 cache_key、直接和 fallback 分组覆盖；不改写历史迁移或账单。扩展真实仓储集成回归，验证档位持久化、旧 Fast 回填/幂等及计费/权限字段 SQL 更新产生鉴权失效事件。

### 本轮明确核对并排除的路径

共享账号池仍明确排除：

- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

以下 68 条批量专属路径均未恢复：

- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

混合用途代码继续排除批量路由、worker/queue 注入、配置、分组权限/计费与 ORM 字段、前端导航/文案；本轮特别核对 `.gitignore`、`backend/ent/{schema/group.go,mutation.go,runtime/runtime.go,migrate/schema.go,group.go,group_create.go,group_update.go,group/group.go,group/where.go}`、分组 handler/DTO、group/api_key 仓储、admin_group、鉴权缓存、`frontend/src/types/index.ts` 与 `frontend/src/views/admin/GroupsView.vue`。普通生图、异步单图、普通账号/代理池、Google One 同名额度概念均保留。

逐树核对：主上游缺失 65 条均属批量专属实现；第二上游缺失 74 条为上述 68 条批量路径、两条共享专属路径、通用面板认证及测试的两条重命名路径、主上游删除的赞助图片和此前 lint 清理的不可达 780 缓存文件。通用面板认证由 panel_key_auth.go 与配套测试保留，实际 780 探针/路由验证/反馈不依赖该未调用缓存；这些均不作为新增功能排除。

### 整个累计窗口仍存的具体产品边界

- 摘要/质量归档迁移不能仅靠回滚镜像恢复，旧实例须协调软删除和执行租约；旧版本回滚前须排空 outbox，API Key 槽位 TTL 要跨实例一致。
- 新强制档位需协调更新共享数据库的实例；旧程序只理解 Fast 布尔值，无法保证 ultrafast 行为，回退前需将分组改回 priority 或不强制。
- 退役版本不消费旧批量队列；既有未终结任务和冻结余额须由旧版完成/取消并核对，不自动退款。
- VM 停桥前须解绑恢复代理；Coding Plan 快照刷新窗口内仍可能短冷却重试。
- EasyPay 非标准回调需对账；优惠券已复用/作废的迟到付款需人工审核及重试履约。
- 环境代理最终 DNS 不受本地预检约束；邮箱黑名单有最多 60 秒缓存且首次读库失败为空名单；BPS 图片完整 URL 在有效期内具有访问能力。
- 严格票据拒绝不能撤销已产生的上游费用；有限断连排水后的迟到 usage 不能补记，配额 DB 补写无持久重试。
- 有限通知队列会丢通知；加密凭据的密钥须持久化并跨实例一致；主动验证/恢复/准备/诊断会产生上游费用。
- QQ 图片输入每图 1024 token 是预算估算，不是供应商实际账单或费用上限。

本次没有发布新版本，原因为用户明确要求仅修改临时工作树。


### 本阶段验证结果

- Go 1.27.3 的服务层定向回归 164 个顶层测试、973 项含子用例全部通过，涵盖最终档位计费、部分流、OAuth 补偿、分组强制档位/旧 API、缓存投影、充值精度、工具 schema 内存保护及槽位释放。仓储与迁移定向回归通过；带 integration 标签的仓储测试包编译通过，包含本轮新增的实际 SQL 更新失效断言。
- 前端相关 15 个文件共 207 项测试通过；全量 TypeScript、ESLint 与 Vite 生产构建通过。初次发现的重复 Vue 属性已修复并重验；产物仅位于 `/tmp/nov11-custom-frontend-dist`。依赖的 package.json 和 pnpm-lock.yaml 与工作树逐字节一致，实际 vue-i18n 为 11.4.16；验证用链接和配置已移除。
- 59 份变更 Go 文件的 gofmt、功能排除扫描及 7 项规则回归、工作树和发布累计 diff 空白检查、真实冲突标记扫描通过；HEAD 与真实索引 stage 摘要保持接手状态，62 条未合并 stage 供外层复核。
- 未把定向验证视为完整验收：原始宽选 service 命令触发依赖本地监听的 WS 用例，错误为 socket: operation not permitted，后续采用不需监听的明确回归集合且保留原断言；真实 PostgreSQL/Redis 集成、全量后端、安全及发行构建须由外层完成。Ent 完整生成所需离线模块不可用，本轮逐个校验 runtime descriptor 并通过真实服务/仓储编译，没有修改依赖版本规避问题。这些是验证范围说明，不列为产品风险。

本阶段验证日志为 `/tmp/nov11-custom-*`；最终 decision 严格按仓库 schema 校验。没有新增发布，原因仍为仅修改工作树。

最终管理员 handler/DTO 档位回归及 service/repository 的 unit 标签 Go vet 通过；前端构建正常退出为 0。

## 2026-11-11 最终双上游兼容审查（第 1/3 轮）

最终审查接手时外层已完成两次合并：`HEAD=aea3ed1915cb7d4e3b2e48c7403c15ee0328715d`，主上游为 `530c5e3a4`，第二上游为 `38ad66d30`，本项目参照仍为 `origin/main=d07960411`。本节补充独立复核，不将前述第二上游阶段的 62 条冲突 stage 当作当前状态：接手时真实索引已无未合并项，本阶段不暂存或改写索引。双方实现通过合并父树与现有上游引用逐项核对。

累计窗口仍从正式发布 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起算，覆盖两上游 223 个去重非合并提交，以及此前已合并未发布的全部更新。接手候选相对发布树为 2404 条变更路径、243474 行新增、25167 行删除；不能只用本轮相对 origin/main 的 106 条路径描述发布范围。此前的范围管理员密钥、MCP OAuth/摘要密钥与依赖安全、模型协议和图片实际输出计费、质量/性能规则、严格分层与回退/outbox、Codex/Excel/Mihomo/BPS/Astra/VM、QQ 成长奖励与图片预算/持久投递、发票/PDF/充值券、SmartWS 和固定 IPv6 全部继续保留。

独立语义复核确认：分组 priority/ultrafast 先于全局 pass/filter/block/force_priority 策略应用；HTTP、原生 WS 与 Messages/Chat/Responses 兼容路径均按最终出站档位计费，部分流保留档位但不绑定失败响应为后续轮上下文。免费 Fast 仅适用于 priority，Excel BPS 保持原路径。OAuth/setup-token 缓存补偿按最终账号收口，原生按量响应保留上游用量。简易模式仍只允许名称、描述和 i18n 更新。鉴权快照 v32 同时保留 privacy 和分组 RPM 投影；Ent runtime 的全部 49 个具名字段 descriptor 引用与当前不含退役字段的 Group schema 一致。

354 份已发布 SQL 及 migrations_runner.go 的完整历史 checksum 兼容规则块再次逐字节比对一致；候选累计新增 63 份 SQL。249/351 两个索引迁移文件名都支持失败后的无效索引恢复；352 保持第二上游原文，353 在新档位之外同时保留 image_count_billing、OAuth/privacy、免费 Fast、摘要 cache_key 及直接/fallback 分组失效。未操作数据库，也不删除历史表、记录、字段或冻结余额。

再次逐树核对缺失路径：主上游 65 条均为批量专属路径；第二上游 74 条仍由前节列出的 68 条批量专属路径、两条共享账号池迁移/测试、两条面板鉴权重命名前路径、主上游删除的赞助图片及不可达的 780 缓存文件组成。面板鉴权与测试以 panel_key_auth.go 保留，实际 780 探针、路由验证和反馈保留。本阶段明确复核并继续排除前节完整专属清单及混合文件的批量 ORM/分组字段、handler/DTO、仓储和鉴权缓存；同时扫描配置、依赖注入、路由、前端导航/文案及部署资源，没有恢复共享账号池或批量生图。普通账号池、代理池、普通生图与异步单图任务保持支持。

整个累计窗口的具体产品边界仍按前节保留：数据库归档/摘要迁移与 outbox 的回滚限制，混合版本 ultrafast/槽位 TTL，旧批量任务及冻结余额，VM 解绑，Coding Plan 快照冷却，支付/优惠券迟到履约，代理 DNS、邮箱黑名单缓存与 BPS URL 权限，严格票据的既有上游费用，有限断连用量排水和配额补写，有限通知队列与凭据密钥，以及 QQ 每图 1024 token 估算。没有把本地工具、监听权限或尚未启动的远程流程列为产品风险。

本阶段仅修改工作树审查记录；没有对真实仓库执行 fetch、git add、commit、push、打标签、发布或服务重启。服务 VERSION 仍为 `2026.10.23`，本次没有发布新版本，原因是本轮仅审查并修改临时工作树。

### 最终复核验证

- 从 frontend 目录运行完整 Vitest：499 个文件、4419 项测试全部通过，退出码 0；TypeScript、全量 ESLint 与 Vite 生产构建通过。首次从仓库根目录启动导致依赖 process.cwd() 的权限目录测试加载失败，已改正启动目录并完整重跑，未修改测试断言。仅复用 package.json/lockfile 逐字节一致的依赖；本轮依赖链接和临时配置均已移除，构建产物保存在 `/tmp/nov11-final-frontend-dist`。
- 后端档位/补偿/部分流、管理 API 与鉴权快照、槽位释放的定向回归通过；relay/迁移回归、相关 service/repository/admin/DTO 的 Go vet、仓储 integration 测试编译通过。全量 unit 命令已执行并收集全部失败：52 个测试包通过，其余为缺失离线模块或禁止监听本地端口导致的 setup/httptest/miniredis 失败，未发现新的业务断言失败；这不替代外层完整后端、真实数据库集成和安全验收。
- 同步自动化回归 115 项通过（2 项条件跳过），功能排除规则回归 7 项通过。退役功能扫描、真实冲突标记扫描、工作树及发布累计空白检查通过，决策对象字段/类型符合仓库 schema。
- HEAD 和真实索引 SHA-256 保持接手值（`e699a21dd523d92e188241822fbdb186a85412319d4aabd729346880e9744287`）；唯一持久修改为本文的最终复核记录。没有本轮业务代码修复，也没有新增功能排除或未解决冲突；本轮明确排除的路径仍按前节完整清单记录。验证日志为 `/tmp/nov11-final-*.log`。


## 2026-11-12 第二上游集中冲突审查（第 1/3 轮）

接手基线为 `origin/main=70fa9768f`，主上游 `upstream/main=530c5e3a4` 已被包含，第二上游为 `overdraft/sub2api-custom=8e0368ec7`。本轮新增 `8ff1afd1d` 与 `8e0368ec7` 两个非合并提交，共 42 条变更路径。累计范围仍从正式发布 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起算：两上游 225 个去重非合并提交；解决版本冲突后的候选相对发布树为 2428 条变更路径、245907 行新增、25206 行删除（不含本节追加文本）。已复核两上游提交记录、当前增量的全部文件，以及累计窗口的迁移、权限、计费和既有兼容修复，未以本轮两次 QQ 提交替代累计审查。

### 文本及语义合并

- 唯一文本冲突 `backend/cmd/server/VERSION` 保留本项目尚未发布的服务版本 `2026.10.23`；`FORK_VERSION` 保留第二上游新增的 `v0.2.21-custom.3`。版本标识分别承担本项目发布版本和来源版本职责，不以任何一侧整体覆盖候选。
- 第二上游手动公告完整保留：严格管理员鉴权、32 KiB 请求限制、未知字段及尾随 JSON 拒绝、显式目标群、已保存配置与群通知权限校验、UUID 与内容哈希幂等、整批事务入队、发送前配置锁复核、1 小时过期、与自动通知共享 3.1 秒节流和任务记录。手动公告绕过自动通知静默时段，不调用 AI；失败及未知结果不自动重发。错误仅记录 QQ 状态/错误码，不暴露凭据或上游正文。
- 自动价格和健康通知独立保留默认关闭的 @所有人开关；仅修改提及选项不清空价格基线或健康状态，同批次同群仅第一条提及；排行继续只提及获奖成员。旧队列没有 continuation 字段时仍作为首条处理。
- 四类消费/充值累计或连续达标日任务完整保留：北京时间归日、完整精度消费、扣赠送/退款的有效充值、排除关联支付订单兑换码重复、1～3650 整数天、每日两位小数金额门槛、成就与循环任务、历史连续段、独立金额门槛、每轮最多 25 次追补。游标、奖励和余额在用户锁/同一事务中更新，换绑、重启、退款或改规则不会重新使用已奖励日期；预览、站点规则、前端及双语文案保持一致。
- 本项目 `353_group_billing_auth_cache_compat.sql` 与第二上游 `353_qq_bot_growth_amount_days.sql` 同时保留。runner 按完整文件名排序、校验和登记，并不按数字前缀去重；两者分别作用于鉴权缓存触发函数与 QQ 日期游标，不冲突。不重命名或改写任何上游历史 SQL。
- 累计分组 priority/ultrafast 与全局策略、最终出站档位计费、OAuth/setup-token 粘性缓存补偿、实际图片计数与尺寸/TTL 定价、摘要密钥及鉴权快照、双索引迁移恢复均继续保留。范围管理员密钥、MCP OAuth、安全依赖、质量/性能及严格分层、outbox、Codex/Excel/Mihomo/BPS/Astra/VM、QQ 图片预算与持久投递、发票/PDF/充值券、SmartWS、固定 IPv6 和普通账号/代理池均未过滤。

### 退役功能与数据库兼容

354 份已发布 SQL 与历史 checksum 兼容规则块逐字节保持发布树内容；累计新增 64 份 SQL。未删除历史表、记录、字段或冻结余额，普通生图与异步单图继续支持。逐树缺失路径保持前轮范围：主上游 65 条全部为批量生图专属；第二上游 74 条包括 68 条批量专属、两条共享账号池专属，以及已保留实现的面板鉴权旧路径、主上游移除的赞助图片和未被调用的 780 缓存文件。实际 780 探针、路由和反馈及重命名后的面板鉴权继续保留。

本轮明确继续排除的共享账号池路径：

- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

本轮明确继续排除的批量生图专属路径如下；历史 SQL 和 checksum 兼容文件不属于删除范围：

- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

混合用途文件仅排除退役支持代码，保留其他功能：依赖注入 `backend/cmd/server/{wire.go,wire_gen.go}`、配置 `backend/internal/config/config.go`、路由 `backend/internal/server/routes/gateway.go`、Group ORM/schema/descriptor、group handler/DTO、group/api_key 仓储、admin_group/鉴权缓存，以及前端 types、GroupsView、路由和导航。排除机器扫描和规则回归通过，没有恢复共享账号池或批量生图入口。

### 累计窗口剩余产品边界

前节九项具体风险继续适用：摘要/质量迁移、租约和 outbox 的回滚边界；混合实例 ultrafast 与 API Key 槽位 TTL；旧批量任务和冻结余额；VM 解绑和 Coding Plan 冷却；支付及优惠券迟到履约；代理 DNS、邮箱名单缓存与 BPS URL 权限；严格票据既有费用、有限断连 usage 与配额补写；有限通知队列和凭据密钥；QQ 图片 token 预算估算。

本轮新增 QQ 边界：@所有人需要 QQ 群管理员权限，手动及自动通知共用每群每日一次的平台额度，平台拒绝不会降级或自动重发；公告幂等墓碑沿用 30 天保留期。消费/充值按日奖励依赖尚存的源记录，已发奖励不因后续退款追回，日期游标之前迟到达标的记录不会补奖；删除后新建任务会重新计算历史资格。这些行为均在 `docs/qq-bot.md` 公开说明。

本阶段仅修改临时工作树；不执行 fetch、git add、commit、push、打标签、发布或服务重启。真实索引的 VERSION 三个 stage 保留供外层复核。没有发布新版本，原因是本轮仅审查与修复工作树。


### 本阶段验证结果

- 匹配 package.json/锁文件并确认实际 vue-i18n 11.4.16 后，用仓库原始 Vitest 配置运行全量前端。首次全量进程在资源竞争期间出现 7 项测试超时和 9 项 worker 通信超时，不能称为单次全量绿灯；对失败或未完成的 6 个文件串行补跑，351 项全部通过，退出码 0。合并每个文件的最后结果，覆盖 501 个文件、4433 项测试，无剩余业务断言失败。设置页另一次独立 61 项回归也通过；未修改任何断言或超时设置。
- 全量 TypeScript、ESLint 和 Vite 生产构建通过。构建仅以临时配置关闭重复的内嵌类型检查 worker（独立 vue-tsc 已通过），生产打包和 CSP/i18n 配置不变；构建产物位于 /tmp/nov12-review/frontend-verified-dist。验证依赖包装目录、缓存和临时配置均已移除，没有修改依赖或锁文件。
- QQ 新增参数、金额门槛、时区、连续奖励和规则展示的 5 个顶层纯逻辑回归通过；公告管理员权限/严格请求回归通过，QQ 模块 Go vet 通过；相关仓储/迁移回归通过。QQ 新增 integration 用例已编译，因未配置 QQBOT_TEST_DSN 而跳过，不声称已完成真实数据库验证。测试使用可用的 Go 1.27.3 和 /tmp 内仅调整工具补丁版本的 modfile，没有改写仓库要求的 Go 1.27.4 或依赖。
- 广泛后端 QQ 用例受本地监听限制，累计服务包重编译遇内存限制；不把这些验证范围限制视为产品风险，也不声称已完成全量后端、安全及发行验收。外层仍须完成完整验证。
- 同步自动化回归 115 项通过（2 项条件跳过），排除规则回归 7 项通过。变更 Go 文件 gofmt、功能排除、真实冲突标记及工作树/发布累计空白检查通过。候选用 /tmp 中的临时索引及对象目录校验，没有暂存真实索引；真实索引 SHA-256 与 VERSION 的三个 stage 和接手时一致。决策对象全部字段、类型、枚举和额外字段约束通过仓库 schema 检查。

日志与决策对象保存在 /tmp/nov12-review/。运行开始于 2026-11-12 16:30:01 UTC；本阶段报告时间为 2026-11-12 17:29 UTC。本轮未发布新版本，原因是仅修改临时工作树。

## 2026-11-12 最终双上游兼容复核

接手候选为 `e0aa96dc7`，工作树干净，真实索引已无未合并 stage；前一阶段的修复已由外层合入候选。本阶段没有重建或覆盖真实索引。现有 `origin/main=70fa9768f`、`upstream/main=530c5e3a4`、`overdraft/sub2api-custom=8e0368ec7` 均为候选祖先。继续核对前阶段修复及两上游差异，不执行 fetch、git add、commit、push、标签、发布或服务重启。

累计范围仍为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 至候选，两上游共 225 个去重非合并提交；本次 QQ 增量不能代替累计审查。复核范围包括范围管理员密钥和 MCP OAuth、密钥摘要及鉴权快照、安全依赖、协议/模型与请求预算、实际图片输出和尺寸/TTL 计费、质量/性能规则与严格分层、租约/outbox、Codex/Excel/Mihomo/BPS/Astra/VM、QQ 持久投递及奖励、支付/发票/优惠券、SmartWS 和固定 IPv6。VERSION 继续为本项目 `2026.10.23`，FORK_VERSION 为来源 `v0.2.21-custom.3`。

逐树复核缺失路径与前阶段一致：主上游 65 条均为批量专属；第二上游 74 条包括 68 条批量专属、两条共享账号池专属、面板鉴权及测试的两条重命名路径、主上游删除的赞助图片、前轮 lint 清理的不可达 780 缓存。通用面板鉴权与测试逐字节保留于 `panel_key_auth.go` 及对应测试，实际 780 探针/路由验证/反馈仍在，没有新增产品功能过滤。

本次发现并移除两个混合用途测试夹具中的批量生图支持残留：`frontend/src/views/admin/__tests__/GroupsView.openaiServiceTier.spec.ts` 与 `frontend/src/views/admin/__tests__/GroupsView.smartWS.spec.ts` 的 `allow_batch_image_generation`、`batch_image_discount_multiplier`、`batch_image_hold_multiplier`。仅删除退役字段，不改测试断言；服务档位与 SmartWS 功能及其回归完整保留。继续明确排除前节所列 68 条批量专属路径、批量依赖注入/配置/路由/分组权限及计费/ORM/导航的代码，以及共享账号池的 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go`。普通账号池、代理池、普通生图和异步单图保持支持。

354 份已发布 SQL 再次逐字节对照发布基准，全部未变；历史 checksum 兼容规则块也未变。迁移 runner 的累计变动只增加两条同名索引迁移的无效索引恢复，不放宽 checksum 检查。两份 353 迁移按完整文件名分别登记执行：分组计费/鉴权缓存兼容修复和 QQ 日期奖励游标同时保留。没有删除或修改历史表、数据及冻结余额。

公告继续保留管理员鉴权、严格 JSON 与请求体上限、配置和群权限锁复核、事务入队、内容哈希幂等、共享节流与过期控制；失败或未知结果不自动重放。金额达标日奖励继续保留北京时间、完整金额精度、扣赠送/退款及兑换码去重、独立门槛、已奖励日期游标和奖励/余额同事务。前节列出的累计数据库回滚、混合实例、历史批量余额、支付迟到履约、代理 DNS、黑名单缓存、有限用量/通知队列、凭据密钥及 QQ 平台额度/奖励源记录边界仍然适用，本次夹具清理未改变这些行为。

本阶段复验：前端 7 个文件 74 项测试通过，覆盖修改的两个夹具、QQ 公告/成长设置/API 和退役导航断言；全量 TypeScript 与修改文件 ESLint 通过；QQ 新增参数/金额/时区/规则展示的 5 个纯逻辑顶层回归及公告 handler 权限/严格解析回归通过。同步自动化 115 项通过（2 项条件跳过），发布辅助工具 16 项通过；自动化测试中的工作流派发和标签输出来自隔离夹具。没有实际派发远程流程或发布新版本。日志位于 `/tmp/nov12-final-review/`，前阶段全量验证证据保留于 `/tmp/nov12-review/`；本阶段定向复验不替代外层发布前完整验收。

最终功能排除扫描、全树真实冲突标记检查、当前及发布累计空白检查、完整决策 schema 校验通过。候选使用 `/tmp` 内的临时 Git 索引与对象目录检查，真实索引 SHA-256 和 HEAD 与接手时相同；本阶段依赖包装目录已经清理。没有未解决冲突。


## 2026-11-13 第二上游集中冲突修复（第 1/3 轮）

接手候选与 `origin/main` 均为 `bb780ccc2`，主上游 `upstream/main=530c5e3a4` 已包含于候选；本次第二上游为 `5876d7d86`，新增 `1024d004a`（固定 IPv6、OVH provider 与 VM bridge 退役）及来源版本提交。按用户本轮指令不 fetch，直接核对现有 refs、双方 stage、两上游提交与逐树缺失路径。累计发布基准为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`，两上游共 227 个去重非合并提交；业务候选相对发布树为 2456 条变更路径、245132 行新增、25379 行删除（不含本节记录）。累计审查同时覆盖此前合并未发布的权限、计费、迁移和网关更新。

### 冲突与语义合并

- 逐段处理版本、生成注入、账号导入导出/管理、代理仓储、风控配置/页面、模型目录、HTTP/WS 传输和账号页面的文本冲突。服务 VERSION 保持本项目尚未发布的 `2026.10.23`，来源 FORK_VERSION 保留 `v0.2.21-custom.4`；没有用来源版本冒充本项目发布。
- 合并账号 `ProxyMode`、受管 IPv6 分配及事务/家族排空约束，同时保留本项目 429 重试次数、普通轮转代理池备份、Codex 导出票据脱敏、受保护代理模式、调度与账号健康功能。显式导入出口选择覆盖旧 `ProxyPoolKeys`，防止 OVH/direct/random 模式仍携带旧代理池引用；新增同一回归中的真实输入覆盖。
- 固定 IPv6 出站继续校验权威租约、代理可用性及来源控制服务；不交给可改变出口的插件。HTTP/测试/模型目录保留 429 预算及重放规则，HTTP/WS 保留 TLS 指纹和请求完整性验证。WebSocket 保留首帧与逐轮语义校验、已接收控制帧后禁止重放、客户端读者生命周期、有限断连 usage 排水和缓存 TTL 用量。
- 第二上游主动退役 VM bridge：删除 modify/delete 冲突中的旧 VM 实现及本项目依赖该实现的 `openai_vm_merge_test.go`，由现有退休路由及普通传输回归分别覆盖。没有恢复已停用的 VM 路由，也不让旧绑定账号或代理静默变为直连；数据库保留绑定、原配置、退休审计与调度禁用保护。账号工具诊断、健康管理和其他非 VM 功能仍保留。
- 风控保留本项目命中后分组/账号路由和账号搜索，同时合并每个审核 Key 的独立 IPv6、自动分配、事务保存及双引擎绑定。清理合并后的重复测试 mock；卸载时同时取消搜索与 IPv6 step-up。
- 第二上游其他增量完整保留，包括代理页分配/预留/存储统计、管理权限与 step-up、OAuth 代理选择、导入租约隔离、中英文页面、daemon/部署说明，以及成功生成 HTML 在视觉评审不可用时默认通过、人工否决仍生效的渠道质量规则；没有按功能大小或相关性过滤。

### 累计功能与数据库兼容

累计保留范围管理员密钥、MCP OAuth、摘要密钥及鉴权快照、安全依赖、邮箱黑名单、Claude/GPT/Grok/Gemini 协议与模型目录、实际图片输出/尺寸/缓存 TTL 和最终档位计费、priority/ultrafast 分组策略、OAuth/setup-token 粘性缓存补偿、质量与性能规则/恢复、严格分层与 outbox、Codex 292/332/780、Excel 独立授权、Mihomo/BPS、Astra、QQ 成长/金额达标日奖励/公告/图片预算/持久投递、发票/PDF/充值券、SmartWS、原固定 IPv6、普通账号及代理池、普通生图与异步单图。

发布基准中 354 份 SQL 逐字节未变，历史 checksum 兼容规则未变；累计 runner 仅增加两条 API Key cost 索引的无效索引恢复。三个 353 文件（分组鉴权缓存兼容、QQ 日期奖励、VM 退休）按完整文件名独立登记执行，354 为独立 OVH provider，不以数字前缀去重。不删历史批量表、记录、字段或冻结余额。主上游缺失的 65 个路径均为批量生图；第二上游缺失的 74 个路径仍为 68 个批量专属、两个共享账号池专属、两条已重命名面板认证、主上游删除的赞助图和此前清理的不可达 780 缓存；实际面板认证和 780 探针功能仍在。

本轮明确核对并继续排除的共享账号池专属路径：

- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

本轮明确核对并继续排除的批量生图专属路径（已发布 SQL 与 checksum 兼容条目除外）：

- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

混合用途文件仅排除批量支持代码：`backend/cmd/server/{wire.go,wire_gen.go}`、`backend/internal/config/config.go`、`backend/internal/server/routes/gateway.go`、Group ORM/schema/descriptor、group handler/DTO、group/api_key 仓储、admin_group/鉴权缓存、前端 types/GroupsView/路由/导航。机器规则及共享测试夹具扫描均未发现批量运行时残留；普通账号池和同名无关概念保持支持。

### 累计尚存的具体产品边界

- 摘要/质量归档迁移不能仅回滚镜像恢复，旧实例需要协调软删除和租约，outbox 回滚前须排空；API Key 槽位 TTL 和 ultrafast 需跨实例兼容，旧实例仅理解 Fast 布尔值。
- 退役版本不处理旧批量队列和冻结余额；须用旧版完成或取消并核对，不自动退款。
- 新增 VM 退休迁移会停用旧绑定母/影子账号并阻止发送；恢复流量须通过旧版解绑并恢复原路由，不能直接开启账号。Coding Plan 快照刷新窗口内仍可能短冷却重试。
- EasyPay 非标准回调需对账，优惠券已复用/作废的迟到付款进入人工审核与重试履约。
- 环境代理最终 DNS 不受本地预检约束；邮箱黑名单存在最多 60 秒缓存及首次数据库失败空名单；BPS 完整图片 URL 在有效期内具有访问能力。
- 严格票据拒绝不能撤销已有上游费用；有限断连排水后的迟到 usage 不再补记，配额 DB 补写无持久重试。主动验证/恢复/准备/诊断会实际产生上游费用。
- 有限通知队列会丢通知；凭据加密密钥须持久化并跨实例一致；QQ 每图 1024 token 仅为规划估算。@所有人依赖群管理权限和每日平台额度，未知/失败结果不自动重发；公告幂等墓碑保留 30 天。按日奖励依赖源记录，退款不追回已发奖励、日期游标前的迟到达标不补奖，删除重建任务会重新计算历史资格。
- 新增 HTML 默认通过规则在视觉裁判缺失或配置失效时仍可把成功生成的 HTML 计为通过；未经过视觉质量验证的结果可能恢复调度，明确失败和超时规则仍生效。
- 原固定 IPv6 与 OVH 的地址段和状态目录必须独立；计数高水位或租约状态回滚可能造成地址复用，双计数文件均丢失时须停止新分配并恢复可信状态；不能用数据库备份推断分配器高水位。

### 验证与交付边界

- 锁文件匹配的前端依赖（vue-i18n 11.4.16）下，仓库原始 Vitest 配置完整通过：503 个文件、4420 项测试；全量 TypeScript、ESLint、原始 Vite 生产构建通过。生产产物在 `/tmp/nov13-review/frontend-dist`，临时依赖包装目录已清理。最初误用旧 vue-i18n 的运行已停止并完整重跑，不以该次结果作为验收，不改测试断言。
- 后端 service/admin handler/repository 编译与相关包 Go vet 通过；另以 `unit` 标签运行固定出口/退休/完整性/传输保护及 Codex 票据策略回归，相关三个包均通过（仓储无匹配用例）；固定出口/退休/完整性纯回归 22 项（含子用例）、传输/TLS/429 回归 51 项（含子用例）、导入导出及视觉质量规则回归通过。IPv6 daemon 生产构建、地址/控制凭据与存储纯回归、WS relay 包回归通过。仓储 integration 已编译执行入口，Docker 条件跳过，未声称实际数据库验证。
- 广泛后端和 daemon 用例已运行并收集结果，部分用例需要监听或发现本地网络，受沙箱限制；server 构建缺少离线 MCP 间接依赖，不声称全量后端/真实数据库/在线安全及发布验收完成。没有将这些环境限制列为产品风险。测试使用可用的 Go 1.27.3 与 `/tmp` 内仅调整工具补丁版本的 modfile，未改仓库要求的 Go 1.27.4 或依赖。
- 排除规则 7 项回归、功能排除扫描、全树 Go 语法/重复字段、gofmt、真实冲突标记、工作树及累计空白、完整 decision schema 和临时 Git 索引检查通过；真实索引 SHA-256、全部冲突 stages 与 HEAD 均保持接手值。

日志位于 `/tmp/nov13-review/`。只修改临时工作树，不 fetch、git add、commit、push、打标签、发布或重启服务；真实索引、HEAD 及全部冲突 stage 保持接手值，外层通过临时索引复核后自行暂存。本轮没有发布新版本，原因是用户限定本阶段仅修复工作树。运行开始于 2026-11-13 16:30:01 UTC。

本阶段报告时间为 2026-11-13 16:52 UTC。所有文本及语义冲突已在工作树解决；真实索引保留未合并 stages 供外层复核暂存。

## 2026-11-13 最终双上游兼容复核

接手时外层已生成候选合并提交 `9210c0c83`，工作树干净，真实索引已无未合并 stage。`origin/main=bb780ccc2`、`upstream/main=530c5e3a4` 和 `overdraft/sub2api-custom=5876d7d86` 均为候选祖先。本阶段没有执行 fetch、git add、commit、push、标签、发布或服务重启，也没有重建或覆盖真实索引；不能把前阶段已经被外层完成的暂存描述成本阶段仍保留的未合并 stage。

累计范围仍为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 至候选，两上游共有 227 个去重非合并提交。逐段复核前阶段 24 个冲突路径的最终处理，继续保留账号健康和工具诊断、受保护代理策略、429 预算、导入导出普通代理池与票据脱敏、HTTP/WS 指纹和请求完整性、风控命中后的分组/账号路由，以及第二上游固定 IPv6/OVH provider、审核 Key 独立出口和主动退役 VM bridge。此前累计的管理员范围权限、MCP OAuth、摘要密钥及鉴权快照、安全更新、模型协议、图片输出/尺寸/TTL/最终档位计费、质量恢复/严格分层/outbox、Codex 292/332/780、Excel/Mihomo/BPS/Astra、SmartWS、QQ 公告/成长/金额达标日奖励/持久投递、支付/发票/PDF/充值券均在复核范围内，没有新增功能过滤。

发现并修复一处实际语义遗漏：本项目保留的通用聊天模型审核路径 `backend/internal/service/content_moderation.go:doModerationJSONRequest` 调用新增客户端选择逻辑时没有传入当前 `apiKey`，导致其绕过第二上游每 Key IPv6 的租约校验和代理选择。现传入当前 Key；原生审核、TypeSafe 和通用聊天审核共同遵守独立出口。`backend/internal/service/content_moderation_ipv6_test.go:TestContentModerationGeneralModelIPv6KeepsKeyRouteDuringFallback` 使用内存 HTTP transport 验证两个 Key 的独立代理、JSON Schema 降级重试时每次重新校验租约、退役租约拒绝和未保存 Key 拒绝；修复前同一测试明确因进入默认路由而失败，修复后通过，不监听本地端口、不发送真实网络请求。

再次逐树对照，两上游缺失路径与前阶段一致：主上游 65 条全部为批量生图专属，第二上游 74 条包括 68 条批量专属、两条共享账号池专属、两条重命名后的面板鉴权路径、主上游删除的赞助图和已清理的不可达 780 缓存。面板鉴权及实际 780 探针/反馈仍保留。本阶段明确继续排除前节列出的 68 条批量专属路径及混合用途文件中的批量依赖注入、配置、API、分组权限/计费、ORM、页面和导航代码；共享账号池继续排除 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go`。额外扫描共享测试夹具，仅发现退役断言和同名无关的账号 scope 用例，没有批量支持残留。普通账号池、代理池、普通生图和异步单图任务保持支持。

发布基准中的 354 份 SQL 再次逐字节核对，全部未变；历史 checksum 兼容规则也未变。迁移 runner 的累计变动仍仅为两条同名 API Key cost 索引迁移增加无效索引恢复。三个 353 迁移和独立的 354 OVH provider 继续按完整文件名登记，未删除或修改历史批量表、记录、字段及冻结余额。

本阶段验证：11 项审核顶层回归及服务包 Go vet 通过；全树 Go 语法/重复字段扫描和修改文件 gofmt 检查通过；同步自动化 115 项（2 项条件跳过）和发布辅助工具 16 项通过。自动化测试的派发/标签输出来自隔离夹具，没有真实派发工作流。前阶段同一候选的前端 503 文件/4420 项、类型检查、lint、构建及其他后端定向验证日志保留于 `/tmp/nov13-review/`，本阶段未修改前端或依赖。一次包含既有监听用例的定向运行因沙箱禁止监听而中断，随后将无需网络的相关回归独立运行并全部通过；这不替代外层完整后端、真实数据库、安全及发布验收。Go 验证使用已有 1.27.3 工具与前阶段的临时 modfile，不改仓库工具链要求或依赖。

前节列出的累计产品边界仍适用：不可仅回滚镜像恢复的迁移和混合实例协调、历史批量余额结算、VM 退休账号恢复、支付迟到履约、DNS/黑名单缓存/BPS URL、有限 usage 排水和通知队列、QQ 奖励源记录、HTML 无视觉裁判默认通过、IPv6 高水位和独立地址段。通用审核出口遗漏已消除，不再列为剩余风险。

最终功能排除、真实冲突标记、工作树和发布累计空白、临时 Git 索引以及完整决策 schema 检查通过；真实索引 SHA-256、未合并 stage 列表和 HEAD 与接手时相同。本阶段只修改审核服务、对应测试和本记录。日志及决策对象位于 `/tmp/nov13-final-review/`。本轮未发布新版本，原因为用户限定本阶段仅修改临时工作树；服务 VERSION 保持 `2026.10.23`，FORK_VERSION 保持来源 `v0.2.21-custom.4`。运行开始于 2026-11-13 16:30:01 UTC，本阶段报告时间为 2026-11-13 17:05 UTC。

## 2026-11-16 主上游文本与语义冲突修复

本阶段以 `origin/main=7d7f61461` 为本项目基准，合并 `upstream/main=9cd1a1eb21e84707685e1998dcb5a3d1ceafae49`；相对上次主上游 `530c5e3a4` 新增 100 个非合并提交。`overdraft/sub2api-custom=5876d7d864dae405c2a3b65074fb556f6985adb8` 已是基准祖先，没有新增第二上游提交。审查范围包括 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 至候选的整个未发布窗口，两上游去重共 327 个非合并提交；并非只审查本次增量。

主上游新增 Gemini 4 Carbon/Hydrogen、Vertex us/eu 多区域和实际区域默认价加价、DeepSeek 显式价格优先、Gemini 并行工具及参数最终快照、Claude 令牌轮换恢复、OpenAI 透传模型筛选和配额新鲜度、冷却账号配置池快照与 bucket 合并回源、通用按用户合并扣费、分组汇总非阻塞构建、TCP keepalive、流式首内容前故障转移和已输出后的账号副作用、Grok 错误与服务端搜索、工具 schema 清洗、协议及计费观测等更新。均保留，例外仅为已退役批量生图。

第二上游累计的 Codex 292/332/780、Excel 独立授权、Mihomo/BPS、Astra、SmartWS、固定 IPv6/OVH provider、账号和审核 Key 独立出口、VM bridge 退休保护、QQ 公告/成长/金额达标日奖励/持久通知、支付/发票/PDF/充值券、质量规则及恢复、普通账号池和代理池均保留。主上游缺失的 65 条路径全部为批量专属；第二上游缺失的 74 条已逐条归因，包括 68 条批量专属、两条共享账号池专属、两条重命名后的面板鉴权文件、主上游删除的赞助图和已不可达的旧 780 缓存文件，实际面板鉴权与 780 探针/反馈仍保留。

### 冲突处理与兼容行为

- 接手的 31 条 unmerged 路径均逐段处理，没有整文件选择 ours/theirs；真实索引的 :2/:3 保留不动。工作树不存在未解决文本冲突。
- CI、发布和安全扫描继续从 go.mod 选择并精确核对 Go 1.27.4；不降低仓库工具链要求。依赖注入保留全部本项目服务和新的通用扣费合并器，清理函数的 56 项形参与实参一致，排除批量 worker/cleanup。
- 调度投影同时保留能力、chatgpt_plan_type、透传模型筛选、账号质量/BPS/Astra/票据配置。模型归一化与透传模型筛选是独立开关，其前后端初始化、加载和保存互不覆盖。OAuth 配额新鲜度提示与 OAuth/setup-token 票据展示同时保留。
- RPM override 严格绑定所属 group；DeepSeek 显式计价覆盖优先，峰谷折扣及 Vertex 10% 区域倍率只应用于默认价格。通用余额/额度更新与按用户扣费合并保留，不恢复批量冻结/结算接口。
- 三种 Claude 转发路径均保留令牌轮换恢复，并经本项目账号出口/TLS/429 预算传输。OpenAI HTTP/WS 身份隔离、Codex 会话信息、严格分层故障转移、原始错误诊断与用量重试安全标记并存；未输出内容前不提前提交响应。
- Anthropic 透传按完整 SSE 事件处理计费错误，组合模型只改写 message_start 的公开 model；工具参数及普通内容不改写。Gemini 并行同名工具边界和最终参数快照保留本项目输出保护 writer。
- Responses 降级到 Chat Completions 同时保留客户端断连、上游响应模型及冲突标记、上游回显 service tier 和最终出站计费 tier；补回非流式结果遗漏的回显 tier。
- Grok 保留计费错误转 402 的账号副作用及优先故障转移；xAI 扁平错误只在专属提取器解析，不污染共享提取器。补充识别 invalid_image/invalid_size 为可操作请求错误，管理员配置透传时保留消息并脱敏凭据；内部错误和余额信息仍隐藏。
- 语义复查修复 `scheduler_snapshot_outbox_retry.go:filterOutboxRetryBucketAccounts`：重试发布保留处于临时冷却的配置成员，读取时判定是否可调度，到期无需新事件即可恢复；简易模式也不允许历史正分组桶混入其他组。更新旧查询 mock 以继续验证发布前最新行对账。新增两个回归在修复前均明确失败，修复后通过，证据为 `/tmp/nov16-review/outbox-repro.log` 和最终后端回归日志。

### 本轮明确排除的位置与数据库兼容

共享账号池继续明确排除 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go`。未发现新共享账号池运行时实现；普通账号池、代理池和无关同名功能保持支持。

批量生图继续逐树明确排除前节清单中的 68 条专属路径，包括 `backend/ent/batchimage*`、三个批量 schema、`backend/internal/{handler,repository,service}/batch_image*.go`、专属测试、`docs/BATCH_IMAGE_MVP.md` 及前端 API/composable/页面/文案。`batch_image_provider_vertex.go` 的删除/修改冲突按退役决定删除。混合文件继续只排除专属配置、权限、计费、依赖注入、API、ORM、导航和页面支持；完整路径写入本轮决策对象。

本轮额外清除或核对以下混合位置，其他实现全部保留：

- `backend/cmd/server/wire_gen.go`：批量 cleanup/worker 注入。
- `backend/internal/repository/usage_billing_repo.go`：批量冻结、结算、释放及 hold 查重函数；保留通用额度 SQL 和扣费。
- `backend/internal/service/usage_billing_lane.go`：批量 hold 接口；保留通用按用户合并扣费。
- `backend/internal/service/usage_billing_lane_test.go`：批量 hold mock/专属测试；保留通用合并器回归。
- `backend/internal/service/vertex_locations_test.go`：仅排除批量 Vertex endpoint 测试，普通多区域、global 降级与价格回归保留。

发布基准中的 354 份 SQL 逐字节未变，历史批量 SQL 和 checksum 兼容规则均未改。不删除表、记录、旧分组字段或冻结余额，不自动退款；普通生图与异步单图保持支持。`usage_billing_batch_repo.go` 中 batch 指通用扣费命令合并，不是批量生图，完整保留。

### 累计剩余产品边界

- 摘要/质量归档迁移不能仅回滚镜像恢复；混合实例须协调租约、软删除、outbox、API Key 槽位 TTL 与 ultrafast 支持。
- 退役版本不处理旧批量任务或释放冻结余额；升级前须用旧版完成或取消并核对，不自动退款。
- VM 退休后恢复流量须旧版解绑并恢复原路由；固定 IPv6 与 OVH 地址段不得重叠或回滚分配器高水位，否则可能复用地址。
- HTML 视觉裁判缺失或配置失效时，成功生成结果仍可能默认通过并恢复调度。
- EasyPay 非标准回调需对账；券已复用或作废后的迟到付款需人工审核与重试履约。
- 环境代理最终 DNS 不受本地预检约束；邮箱黑名单存在最多 60 秒缓存及首次读库失败空名单；BPS 完整图片 URL 在有效期内具有访问能力。
- 严格票据拒绝不能撤销已产生的上游费用；有限断连排水后的迟到 usage 无法补记，配额数据库补写没有持久重试；主动验证和恢复会产生费用。
- 有限通知队列可能丢通知，加密密钥须持久化且跨实例一致；QQ 图片 token 为预算估算，@所有人受平台权限/额度限制，公告幂等墓碑保留 30 天。
- QQ 日奖励退款不追回、游标前迟到达标不补奖，删重建任务会重算历史资格。前节冷却快照边界已由本轮配置池/读时过滤及 outbox 修复消除，不继续列为未消除风险。

### 验证与交付

前端全量 504 个文件、4445 项测试通过，TypeScript、ESLint 和原始 Vite 生产构建通过；锁文件匹配 vue-i18n 11.4.16，临时依赖包装目录已删除。后端最终定向回归及静态验证结果见本节末验收记录。仓储通用计费 11 项回归通过；同步自动化 115 项（2 项条件跳过）通过，其 Git/派发输出来自隔离夹具，没有对项目真实 fetch 或派发工作流。

广泛后端测试已收集结果，1093 项通过后遇到沙箱监听限制；scheduler cache 的 miniredis 用例同样受限，纯逻辑用例通过。计费数据库 integration 已编译执行入口，按 Docker 条件跳过。server/handler 完整构建尚缺离线 MCP 间接依赖；新增 schema 测试依赖离线缺失，临时 overlay 仅跳过该测试文件。Go 验证使用缓存 1.27.3 与 `/tmp` 内仅调整补丁版本的 modfile，仓库仍要求 1.27.4。未将这些验证环境限制作为产品风险，也未声称完整后端、真实数据库、在线安全或远程发布验收完成。

本阶段仅修改临时工作树，未 fetch、git add、commit、push、打标签、发布或重启服务。本轮未发布新版本，原因为用户限定本阶段仅工作树修复；VERSION 保持 `2026.10.23`，FORK_VERSION 保持 `v0.2.21-custom.4`。运行开始时间为 2026-11-16 16:30:01 UTC；最终报告时间和验证结果在验收记录补充。

最终验收记录（报告时间 2026-11-16 17:25:51 UTC）：后端 265 个顶层定向用例、795 项含子用例全部通过；另 41 个顶层出口/TLS/429/请求完整性回归、69 项含子用例全部通过。服务和仓储 Go vet、262 个修改 Go 文件的 gofmt、全树 Go 语法/重复 composite 字段、重复声明检查通过。Grok 配置透传修复前的实际失败记录在 `backend-safety.jsonl`，修复后原测试及安全展示回归均通过；Chat fallback 观测回归同时验证响应模型与回显 tier。最终日志在 `/tmp/nov16-review/`，完整决策对象为 `decision.json`。

功能排除、真实冲突标记、工作树及整个发布累计差异的空白检查、临时索引候选和完整决策 schema 均已复核；真实索引 SHA-256、31 条 unmerged 路径的全部 stage 和 HEAD 保持接手值，交由外层临时索引检查后统一暂存。本阶段没有尚未解决的文本或语义冲突。


## 2026-11-16 最终双上游兼容复核

本阶段接手候选 `b62f6e845f913ae2e1f57e866a7eff03d5da0d16`，工作树干净。`origin/main=7d7f614610eb5859943902b5220709609a3c1113`、`upstream/main=9cd1a1eb21e84707685e1998dcb5a3d1ceafae49`、`overdraft/sub2api-custom=5876d7d864dae405c2a3b65074fb556f6985adb8` 都是候选祖先。外层已在前阶段之后完成合并提交，真实索引接手时没有未合并 stage；本阶段没有重建、覆盖或清除 `:2/:3`，也不能将前阶段的31条冲突描述为仍在真实索引中。

复核范围是 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 至最终工作树，包含两上游327个去重非合并提交；本轮主上游增加100个，第二上游没有新增提交。重新逐段对照前阶段31条冲突路径的双方实现及最终树，保留本项目身份隔离、受保护出口、429预算、严格故障转移、票据、账号健康、权限和计费不变量，以及本节前述全部累计第二上游功能。没有增加产品排除项。

### 本阶段修复

发现 `backend/internal/service/gateway_anthropic_passthrough.go` 虽然按完整SSE事件处理计费错误，却仍逐行解析用量、上游模型、终结事件和组合路由的公开模型名。合法的多行 `data:` JSON因此可能丢失输入、输出和缓存用量，错判缺少终结事件，并泄露内部上游模型名。现按事件合并后解析原始上游数据，再仅改写 `message_start.message.model`；保留事件 `id`、工具参数及其他事件内容。断流或超时仍保留已收到的有效用量，不把未完成事件写给客户端，已输出后不重放请求，计费错误继续在输出前故障转移、输出后隐藏供应商余额。

新增 `backend/internal/service/gateway_anthropic_passthrough_multiline_test.go`，覆盖直接/组合路由、多行终结、输入/输出及5m/1h缓存计费、单行/多行断流、计费错误的输出前后边界。使用原实现的overlay运行时，直接/组合多行终结与多行断流用量回归明确失败，证据为 `/tmp/nov16-final-review/multiline-before-all.log`。没有通过放宽断言接受旧行为。

### 排除与兼容核对

主上游65条缺失路径均为批量专属；第二上游74条缺失路径逐条复核：68条批量专属、两条共享账号池专属、两条重命名的面板鉴权路径、主上游删除的赞助图和无调用者的旧780缓存。实际面板鉴权、780票据探针与反馈仍保留。`codex780RouteCache` 在第二上游仅有定义和未使用的服务字段，当前探针与票据反馈不依赖它，没有因此删除实际780功能。

共享账号池继续明确排除 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go`。共享测试中的 `shared-api-key` 账号名和 `account_scope` 限流测试与该功能无关，保留。普通账号池及代理池保留。

批量生图逐树核对68条专属路径，并扩展本阶段明确核对的混合位置：ORM client/ent/group/where/hook/intercept/predicate/tx、handler与repository依赖注入、用户路由和鉴权、分组复制/缓存/计费、配置/安全审计/路由测试、部署环境、前端API导出/快捷入口/仪表盘/文案及分组测试。完整149条排除路径记录于本阶段决策对象；混合文件仍在，仅排除专属代码。测试中剩余批量关键字全部为不可达路由/导航的退役断言。普通生图、异步单图、通用按用户合并扣费继续保留，不能按batch字面删除。

发布基准354份SQL逐字节未变；历史批量迁移和checksum兼容规则完整保留，迁移runner累计变动只为API Key cost同名索引增加无效索引恢复。不删除历史表、数据、分组字段或冻结余额，不自动退款。前节累计剩余产品边界继续适用，包括归档迁移回滚、旧批量余额结算、VM解绑恢复、IPv6高水位、HTML无视觉裁判默认通过、支付迟到履约、代理DNS和黑名单缓存、BPS图片URL访问、usage有限排水和通知/QQ奖励边界；多行SSE缺陷已修复，不列为剩余风险。

### 验证与交付边界

本阶段复核同一候选前阶段前端504文件/4445项测试、TypeScript、ESLint和Vite构建通过的日志；本阶段没有修改前端或依赖。同步自动化重新运行115项（2项条件跳过）通过，派发/标签输出只来自隔离夹具，没有真实派发或操作项目远程。重新验证仓储11个顶层用例、14项含子用例通过。后端最终回归、Go vet、功能排除、冲突标记、gofmt、累计空白、临时索引和完整决策Schema结果在本节末记录。

后端验证沿用缓存Go 1.27.3及临时modfile，仓库工具链要求仍是1.27.4；前阶段overlay仅替代离线缺失依赖的工具schema测试文件，不将该文件计入本阶段测试通过数量。本阶段不声称全量后端、真实数据库、在线安全或发布验收完成；验证环境限制不列为产品风险。

只修改临时工作树中的透传服务、对应回归测试和本记录；未fetch、git add、commit、push、打tag、发布或重启服务。真实索引SHA-256、HEAD及接手时为空的冲突stage列表保持不变，供外层用临时索引检查后统一暂存。运行开始为2026-11-16 16:30:01 UTC，本复核阶段开始为2026-11-16 17:28:49 UTC。本轮未发布新版本，原因是用户限定本阶段仅工作树审查；VERSION保持2026.10.23，FORK_VERSION保持v0.2.21-custom.4。

最终验收记录（报告时间2026-11-16 17:51:46 UTC）：最终后端300个顶层、854项含子用例全部通过；新多行SSE测试含3个顶层、6个子用例。仓储11个顶层、14项通过，服务及仓储Go vet通过。自动化115项（2项条件跳过）、gofmt、功能排除、真实冲突标记、工作树及发布累计空白、完整Schema和临时候选检查通过；真实索引与HEAD保持接手值。证据及决策对象位于 `/tmp/nov16-final-review/`。没有未解决文本或语义冲突。


## 2026-11-16 第一次集中验证修复（1/3）

逐一读取本轮普通、unit、integration 三份独立失败日志（`Sfv1bj`、`gt1xxi`、`dU9SDa`），按完整失败清单归并出 9 个顶层失败测试，全部处理，没有在第一个错误处停止。证据与逐项覆盖清单位于 `/tmp/nov16-concentrated-repair/`。

- 高级调度的质量保护回退和风控分组失败来自旧测试桩：快照回源已改用 `ListModelAvailabilityCandidates`，分组感知桩却继承了忽略分组的实现。补齐该查询的分组、平台、永久状态与简易模式语义，同时保留临时冷却账号；不回退上游配置池快照、不放宽真实账号准入或计费授权断言。
- Codex 元数据仅包含 `session_id` 或 `session-id` 时也执行凭据/API Key 命名空间隔离，避免正文保留原始 session 而缓存键已被隔离。父会话/临时 fork 的缓存继承仍保留；新增 raw/map、两种字段别名、父子会话及两个租户的回归。
- 客户端限流错误码 `rate_limit_exceeded` / `rate_limit_error` 保留已脱敏的可操作消息，使三项 Messages failed-frame 规则回归通过。余额错误和内部错误继续隐藏，新增限流凭据脱敏及错误分类优先级回归；原始诊断体不变。
- Bedrock 旧模型冷却用例显式关闭额外 429 重试，以独立验证最终响应的模型级冷却。产品默认五次及可配置重试不变，新增默认、零次、两次预算的内存 transport 转发回归，验证请求次数、耗尽标记、仅最终一次冷却且不回写整个账号冷却。

Release 工作流、打包、完整/简易矩阵、版本/提交绑定、校验和及发布元数据辅助测试 16 项全部通过，无需修改已正确的发布实现。同步自动化 115 项通过（2 项条件跳过）；测试中 Git、标签和派发输出均来自隔离夹具，没有操作项目远端或实际发布。

最终定向验证：unit 的 service/handler 共 46 个顶层、176 项含子用例全部通过，并自动核对原失败清单全部 9 项均有通过记录；普通和 integration 标签各 18 个顶层、137 项含子用例全部通过。service/handler 的 unit 标签 Go vet、修改文件 gofmt、功能排除检查及 `git diff --check` 通过。没有把这些定向结果描述为外层全量验证或真实数据库验证完成。

验证环境仍使用缓存 Go 1.27.3 和仅修改补丁版本的临时 modfile；仓库 `go.mod` 的 Go 1.27.4 要求未改。沿用的临时 overlay 只替代离线缺失依赖的 `openai_responses_tool_schema_test.go`，未替代本轮任何失败或新增回归。首次扩展运行中的额外 `TestCodex780WebSocketRejectsTerminalErrorWithoutCookies` 因 `listen tcp6 [::1]:0: socket: operation not permitted` 中断；这是沙箱监听限制，未在代码中删除、跳过或放宽该测试，随后独立运行本轮目标集合全部通过，外层仍须完整重验。

没有新增产品排除项，既有共享账号池和批量生图排除路径保持本文件及机器规则中的清单；普通账号池、普通生图和异步单图继续保留。历史 SQL 迁移、checksum 兼容记录与两个版本文件没有改动，没有未解决源码冲突。本轮只修改候选工作树，未对项目执行 fetch、commit、push、打 tag、发布、服务重启或读取密钥；未发布新版本，原因为本阶段明确限定工作树集中修复。整个同步任务开始于 2026-11-16 16:30:01 UTC，本次修复报告时间为 2026-11-16 19:38:03 UTC。


## 2026-11-17 主上游文本与语义冲突修复（第 1/3 轮）

### 累计审查范围

本次任务开始于 2026-11-17 16:30:01 UTC。发布累计基准仍为 v2026.10.23（23fd587350eb02645d5cac41796f837b2fb957a5），不是前一次同步。接手 HEAD / origin/main 为 b2cc72db7b47a6531451a9cb8e1b5bea71a29349；当前主上游 / MERGE_HEAD 为 15871f904056f548dd874a1d069ffc6cdf777b78，第二上游为 2ed0e4a694d6ad9c8db57b9e4e4c766b70d5ace5。外层已获取这些引用，本阶段未 fetch。

逐一检查两上游日志、接手时 32 条冲突路径的 stage 2/3、主上游本轮增量、第二上游 merge e17def3db 的手工合并结果及其后 945891307 / 2ed0e4a69，并以旧第二上游 5876d7d86 三方对照完整差异。发布基准之后两个上游共有 336 个去重非合并提交：主上游 278 个、第二上游 335 个，交集去重；其中 327 个已在接手 HEAD，本轮补齐 9 个（主上游 7 个、第二上游另外 2 个）。第二上游 merge 的手工修复也在审查范围，未用非合并提交数代替内容审查。

累计保留 Gemini 4 Carbon/Hydrogen、Vertex 多区域/global 降级与默认价格区域倍率、DeepSeek 显式价格覆盖、Claude 轮换/配额、Grok 错误与服务端搜索、模型筛选与能力投影、并行工具与最终参数、调度配置池与合并回源、通用合并扣费和分组汇总。第二上游累计的 Codex 292/332/780、Excel 独立授权、Mihomo/BPS/Astra/SmartWS、IPv6/OVH 独立出口、VM bridge 退休保护、QQ 公告/成长/日奖励/持久通知、支付/发票/PDF/充值券、质量规则、权限与严格分层全部保留。

### 冲突处理与语义兼容

- 主上游模型门控 ForceOpenAIUltrafast 与本项目 ForceOpenAIServiceTier 并存。显式 priority/ultrafast 继续优先，保留已有强制行为；没有显式枚举时，新布尔 Ultrafast 仅用于支持的 GPT-6 Astra / GPT-6.1 Sol 模型，其他模型按独立 Fast 布尔回退或遵循客户端。HTTP / WS 与 6 倍计费共用模型门控，Free Fast 仍只豁免 priority。
- 完整串联 schema、Ent 创建/更新/upsert/mutation/扫描/descriptor、主组与 fallback 组 SQL 鉴权投影、缓存快照、克隆、管理员 API / DTO 和前端。鉴权快照版本升至 33，阻止旧快照遗漏新字段。前端统一选择器同时表达旧显式档位与两个独立布尔组合，UI-only 值不传入后端枚举；切换布尔清除旧枚举，变更不支持平台清除相关控制。
- 保留主上游 Qwen3 Embedding/Reranker 兜底计费及 Go 1.27.4 安全工具链要求。未将验证用临时 Go 版本写回仓库。
- 第二上游 CC 回退流校验、错误分类、单次错误终结和分组倍率显示全部合入，零倍率仍显示。断流、空输出、错误事件和无效 JSON 不再伪装成功；部分 usage 保留，已计量请求不重放，真实客户端断开不算上游失败。
- 修复该新 CC 校验与累计实现的语义缺口：完整解析多行 SSE 事件后再验证，保留多行输出和 usage；终结凭据/限流/余额错误执行既有账号处置，仍不重放请求。扫描器继续限制行/事件大小。新增两协议多行成功/错误与账号副作用回归。Anthropic 原有多行 SSE、公开模型改写、缓存 TTL 和工具名还原不回退。
- scheduler_outbox_publication 增补零复制 GetSnapshotValues 路径，legacy 路径复制并跳过 nil；保留配置池冷却成员及每次读取准入、历史正分组隔离，不采用会回退现有边界的机械覆盖。
- 保持发布 VERSION=2026.10.23；FORK_VERSION 更新至 v0.2.22-custom.1 记录合入第二上游。未发布新版本：用户仅授权当前工作树修复。

### 数据库与退役功能

发布基准的 354 份 SQL 逐字节保留；历史批量 SQL 和 checksum 兼容规则不变，不删除历史表、记录、旧分组字段或冻结余额。新增主上游 251_group_force_openai_ultrafast.sql 和原样第二上游 355_group_ultrafast_auth_cache_invalidation.sql。355 会覆盖既有触发器，故追加 356_group_ultrafast_auth_cache_compat.sql，保留 353 的 image_count_billing、OAuth/privacy、Free Fast、利润、摘要 key、主组/fallback 组失效 guards 并增加 Ultrafast；不重写两边历史迁移。仓储回归验证 guards 完整性，并保留真实 DB 存取/失效集成测试。

主上游当前缺失 65 个专属路径全部属于批量生图；第二上游缺失 73 个路径，其中 68 个批量专属、2 个共享专属，其余面板鉴权已在 panel_key_auth.go / 测试中保留，旧 780 cache 文件无活跃调用且已有实际探针/缓存实现。补回第二上游 outbox 测试及 355 迁移后不存在其他未说明的功能遗漏。

共享账号池明确排除以下专属路径：

- backend/migrations/255_retire_shared_account_pool.sql
- backend/migrations/retire_shared_account_pool_integration_test.go

该破坏性退休迁移不会执行，不引入共享池页面、API、调度/权限/计费或数据库清理。普通账号池、代理池、普通生图、异步单图及 usage_billing_batch_repo.go / usage_billing_lane.go 的通用合并扣费保留。

本轮重新逐项核对批量专属及混合用途位置如下。不存在的专属文件继续明确排除；存在的混合文件仅排除批量支持，不删除其余实现或测试：

- backend/cmd/server/wire.go
- backend/cmd/server/wire_gen.go
- backend/cmd/server/wire_gen_test.go
- backend/ent/batchimageevent.go
- backend/ent/batchimageevent/batchimageevent.go
- backend/ent/batchimageevent/where.go
- backend/ent/batchimageevent_create.go
- backend/ent/batchimageevent_delete.go
- backend/ent/batchimageevent_query.go
- backend/ent/batchimageevent_update.go
- backend/ent/batchimageitem.go
- backend/ent/batchimageitem/batchimageitem.go
- backend/ent/batchimageitem/where.go
- backend/ent/batchimageitem_create.go
- backend/ent/batchimageitem_delete.go
- backend/ent/batchimageitem_query.go
- backend/ent/batchimageitem_update.go
- backend/ent/batchimagejob.go
- backend/ent/batchimagejob/batchimagejob.go
- backend/ent/batchimagejob/where.go
- backend/ent/batchimagejob_create.go
- backend/ent/batchimagejob_delete.go
- backend/ent/batchimagejob_query.go
- backend/ent/batchimagejob_update.go
- backend/ent/client.go
- backend/ent/ent.go
- backend/ent/group.go
- backend/ent/group/group.go
- backend/ent/group/where.go
- backend/ent/group_create.go
- backend/ent/group_update.go
- backend/ent/hook/hook.go
- backend/ent/intercept/intercept.go
- backend/ent/migrate/schema.go
- backend/ent/mutation.go
- backend/ent/predicate/predicate.go
- backend/ent/runtime/runtime.go
- backend/ent/schema/batch_image_event.go
- backend/ent/schema/batch_image_item.go
- backend/ent/schema/batch_image_job.go
- backend/ent/schema/group.go
- backend/ent/tx.go
- backend/internal/config/config.go
- backend/internal/config/config_test.go
- backend/internal/handler/admin/group_handler.go
- backend/internal/handler/admin/group_handler_simple_mode_test.go
- backend/internal/handler/batch_image_error_message_test.go
- backend/internal/handler/batch_image_handler.go
- backend/internal/handler/dto/mappers.go
- backend/internal/handler/dto/types.go
- backend/internal/handler/gateway_model_allowlist_listing_test.go
- backend/internal/handler/handler.go
- backend/internal/handler/security_audit_media_submit_test.go
- backend/internal/handler/security_audit_order_test.go
- backend/internal/handler/wire.go
- backend/internal/repository/api_key_repo.go
- backend/internal/repository/batch_image_download_limiter.go
- backend/internal/repository/batch_image_download_limiter_test.go
- backend/internal/repository/batch_image_queue.go
- backend/internal/repository/batch_image_queue_test.go
- backend/internal/repository/batch_image_repo.go
- backend/internal/repository/batch_image_repo_integration_test.go
- backend/internal/repository/group_repo.go
- backend/internal/repository/usage_billing_repo.go
- backend/internal/repository/usage_billing_repo_unit_test.go
- backend/internal/repository/wire.go
- backend/internal/server/api_contract_test.go
- backend/internal/server/middleware/api_key_auth.go
- backend/internal/server/middleware/group_model_allowlist_test.go
- backend/internal/server/middleware/panel_api_key_auth_test.go
- backend/internal/server/routes/gateway.go
- backend/internal/server/routes/prompt_audit_route_coverage_test.go
- backend/internal/server/routes/user.go
- backend/internal/service/admin_group.go
- backend/internal/service/admin_group_duplicate.go
- backend/internal/service/admin_group_duplicate_test.go
- backend/internal/service/admin_service.go
- backend/internal/service/admin_service_group_test.go
- backend/internal/service/api_key_auth_cache.go
- backend/internal/service/api_key_auth_cache_impl.go
- backend/internal/service/batch_image.go
- backend/internal/service/batch_image_billing_hold.go
- backend/internal/service/batch_image_billing_recovery.go
- backend/internal/service/batch_image_billing_recovery_test.go
- backend/internal/service/batch_image_cleanup.go
- backend/internal/service/batch_image_cleanup_test.go
- backend/internal/service/batch_image_download.go
- backend/internal/service/batch_image_download_test.go
- backend/internal/service/batch_image_error_message_test.go
- backend/internal/service/batch_image_mvp_smoke_test.go
- backend/internal/service/batch_image_processor.go
- backend/internal/service/batch_image_processor_test.go
- backend/internal/service/batch_image_provider.go
- backend/internal/service/batch_image_provider_gemini.go
- backend/internal/service/batch_image_provider_gemini_test.go
- backend/internal/service/batch_image_provider_vertex.go
- backend/internal/service/batch_image_provider_vertex_test.go
- backend/internal/service/batch_image_public.go
- backend/internal/service/batch_image_public_test.go
- backend/internal/service/batch_image_queue.go
- backend/internal/service/batch_image_settlement.go
- backend/internal/service/batch_image_settlement_test.go
- backend/internal/service/batch_image_test.go
- backend/internal/service/batch_image_worker.go
- backend/internal/service/batch_image_worker_runtime.go
- backend/internal/service/batch_image_worker_runtime_redis_test.go
- backend/internal/service/batch_image_worker_runtime_test.go
- backend/internal/service/batch_image_worker_test.go
- backend/internal/service/group.go
- backend/internal/service/group_unavailable_fallback_test.go
- backend/internal/service/usage_billing.go
- backend/internal/service/usage_billing_lane.go
- backend/internal/service/usage_billing_lane_test.go
- backend/internal/service/vertex_locations_test.go
- backend/internal/service/wire.go
- deploy/EDGE_SECURITY.md
- deploy/docker-compose.dev.yml
- docs/BATCH_IMAGE_MVP.md
- frontend/src/api/__tests__/batchImage.panel.spec.ts
- frontend/src/api/batchImage.ts
- frontend/src/api/index.ts
- frontend/src/components/layout/AppSidebar.vue
- frontend/src/components/user/dashboard/UserDashboardQuickActions.vue
- frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts
- frontend/src/composables/useBatchImageAccess.ts
- frontend/src/i18n/locales/en/admin/accounts.ts
- frontend/src/i18n/locales/en/admin/overview.ts
- frontend/src/i18n/locales/en/batchImage.ts
- frontend/src/i18n/locales/en/common.ts
- frontend/src/i18n/locales/en/dashboard.ts
- frontend/src/i18n/locales/en/index.ts
- frontend/src/i18n/locales/en/landing.ts
- frontend/src/i18n/locales/zh/admin/accounts.ts
- frontend/src/i18n/locales/zh/admin/overview.ts
- frontend/src/i18n/locales/zh/batchImage.ts
- frontend/src/i18n/locales/zh/common.ts
- frontend/src/i18n/locales/zh/dashboard.ts
- frontend/src/i18n/locales/zh/index.ts
- frontend/src/i18n/locales/zh/landing.ts
- frontend/src/router/index.ts
- frontend/src/types/index.ts
- frontend/src/views/admin/DashboardView.vue
- frontend/src/views/admin/GroupsView.vue
- frontend/src/views/admin/__tests__/GroupsView.codexManifest.spec.ts
- frontend/src/views/admin/__tests__/GroupsView.duplicate.spec.ts
- frontend/src/views/admin/__tests__/GroupsView.openaiServiceTier.spec.ts
- frontend/src/views/admin/__tests__/GroupsView.smartWS.spec.ts
- frontend/src/views/admin/__tests__/GroupsView.strictFailover.spec.ts
- frontend/src/views/user/BatchImageGuideView.vue

### 累计剩余产品边界

以下为自上次实际发布以来仍存在的具体产品/运行边界，不将工具链、沙箱监听、缺依赖或未启动远程工作流当作合并风险：

- 摘要密钥/质量归档迁移不能只回滚镜像；混合实例须协调租约、软删除、outbox、API Key 槽位 TTL 与新档位支持。
- 新版不结算旧批量任务或释放历史冻结余额；升级前须以旧版完成/取消并核对，不自动退款。
- VM 退休绑定恢复前须旧版解绑并恢复原路由；固定 IPv6/OVH 段重叠或分配器高水位回滚可能复用地址。
- HTML 视觉裁判缺失或配置失效时，生成成功结果可能默认通过并恢复调度。
- EasyPay 非标准回调仍须对账；券已复用/作废后的迟到付款须人工审核和重试履约。
- 环境代理远端 DNS 不受本地预检约束；邮箱黑名单最多 60 秒缓存且首次读库失败使用空名单；BPS 完整图片 URL 在有效期内具有访问能力。
- 严格票据拒绝不能撤销已发生的上游费用；有限断连排水后的迟到 usage 无法补记，配额数据库补写没有持久重试；主动验证/恢复会产生费用。
- 有限通知队列可能丢通知；凭据加密密钥须持久且跨实例一致；QQ 图片 token 为预算估算，@所有人受权限/额度限制，公告墓碑保留 30 天。
- QQ 日奖励退款不追回，游标前迟到达标不补奖，删除重建任务重新计算历史资格。

### 验证与工作树交付

证据目录为 /tmp/nov17-review/。最终结果在本节末尾补充。真实索引和 :2/:3 作为后续核对依据保留；仅使用临时索引及独立临时对象目录构造候选并检查真实冲突标记、累计空白和排除规则。本阶段不执行 git add、commit、push、tag、发布或服务重启。


### 本轮最终验证记录

- 最终受影响后端 6 个包全部通过，261 个顶层测试、576 项含子用例；包含新多行 CC/账号副作用、主组/fallback 缓存、模型门控、HTTP/WS、计费、迁移与监控回归。另一次最终 CC/handler 集合 16 个顶层、86 项通过。服务、仓储、handler、migration 的 unit Go vet 通过，58 个修改/新增 Go 文件 gofmt 检查通过，Group schema 67 字段与全部 50 个 runtime descriptor 索引一致。
- 最终前端全量尝试 497 套件通过；2 套件导入超时、2 套件中的 12 项测试超时，另 4 个 worker 的 RPC 超时。逐一核对全量 505 个套件清单，以单 worker 重跑所有受影响和未完成的 8 个套件，27 + 102 + 67 项全部通过。汇总每个套件的最终通过记录覆盖 505 套件 / 4455 项，证据 frontend-final-coverage.json；不将并发全量尝试宣称为一次全绿。最终关键前端 7 套件 / 50 项、TypeScript、ESLint 和 Vite 生产构建通过，构建物仅在 /tmp。临时依赖软链接已移除。
- 后端全量 unit 尝试收集到 5039 项通过记录；其他失败为禁止本地监听、无法发现本地出口地址、离线缺少模块和编译资源被回收。具体失败清单见 backend-all.jsonl / all-failure-classification.json，没有删除、跳过或放宽这些产品测试。最终集中集合及静态检查已重验通过。
- 集成标签仓储编译尝试保留，Docker 不可用时 harness 按原代码退出；不把退出 0 描述为真实 PostgreSQL/Redis 集成通过。后端完整构建因本地缓存缺少 jsonschema-go / uritemplate / segmentio/encoding 未完成；govulncheck 与 pnpm 在线审计未完成。不改变仓库 Go 1.27.4 要求；本地验证仅用缓存 Go 1.27.3、独立临时 modfile，以及仅替代缺离线依赖的旧 openai_responses_tool_schema_test.go 的 overlay，本轮新增/受影响断言均保留。
- 同步自动化 115 项通过（2 项条件跳过）；日志内派发/标签是隔离夹具。再次检查排除规则、真实冲突标记、发布基准到临时候选的 whitespace、354 份 SQL、真实 index 的 SHA-256 / 未合并 stages 和 HEAD 均符合要求。32 条真实未合并索引路径原样保留供外层临时索引核对；工作树源文件没有未解决冲突。
- 未 fetch、git add、commit、push、打 tag、发布或重启服务。本轮没有发布新版本；服务版本仍为 2026.10.23，第二上游来源版本为 v0.2.22-custom.1。任务开始时间 2026-11-17 16:30:01 UTC；报告时间 2026-11-17 18:00:13 UTC。


## 2026-11-18 主上游集中冲突修复

接手 origin/main=8f245bd1d40b200c6eb53cc6c28a20a383f4f3fc；当前合并侧 upstream/main=2af3f1e15c98c893a89255a037f551046883b8c0；第二上游 overdraft/sub2api-custom=6507a98d48ced501ff5a9f31fd043e1b0838ecc3。只修改临时工作树，未 fetch、git add、commit、push、打 tag、发布或重启服务。真实索引 12 条冲突路径的全部 stages 原样保留；工作树文本冲突已逐块解决，外层统一暂存。

### 累计范围与融合

发布基准 v2026.10.23（23fd587350eb02645d5cac41796f837b2fb957a5）以来两上游共有356个去重非合并提交（主上游298、第二上游355），其中336个此前已在HEAD，本轮增加20个。另逐项核对第二上游6507a98d4手工合并的96条变更路径，补齐独立倍率快照、BPS桶与回归，不因没有额外非合并提交而忽略。累计未发布变动还覆盖Gemini 4/Vertex区域与计费、Claude配额/令牌轮换、Grok、工具schema、调度、质量恢复、MCP、范围管理员和摘要密钥、QQ奖励/公告/成长、发票/充值券、Codex 292/332/780、Excel/BPS/Mihomo/SmartWS、固定IPv6/OVH与VM退休。前节累计产品边界仍适用。

- 服务VERSION保留2026.10.23；FORK_VERSION更新v0.2.23-custom.1，仅标明来源，未发布本项目新版本。
- ClaudeUsage和SSE patch合并缓存证据、aggregate presence、TTL和prompt total状态，保留cache-only更新、部分/零值快照及别名。OpenAIUsage保留图片、可信缓存、30m/12h及新增5m/1h桶。
- BPS按普通输入计缓存创建时统一清零所有TTL写入桶，日志与实际落账一致，原始usage不改写；扩展原BPS测试矩阵验证5m/1h。
- Responses终结事件顶层usage保留，避免重复合并；保留响应内usage覆盖顺序、原始TTL与缓存证据。新增CC回归适配现有账号参数及错误副作用。
- 显式priority/ultrafast维持既有行为；模型门控选项增加GPT-6.2套餐/目录权限与独立Fast回退。双语文案覆盖旧显式选项、套餐、促销日期和渠道倍率。
- 修复自动合并遗留的pricingAt未定义及调用链遗漏：默认价、统一计算、分组/渠道按请求时点计GPT-6.2倍率；时间无关断点传零时点。自定义倍率及DeepSeek显式价格仍优先。
- api_key_usage_snapshot.go深拷贝UltrafastMultiplier并补回第二上游回归，延迟结算不受后来分组修改影响。
- ChannelsView继续共用modelPricingSync填价/拆价及竞态保护，在createPricingEntry加入ultrafast_multiplier:null。内存回归复用限时子进程隔离，移除重复实现的未用import。
- 新252_channel_pricing_ultrafast_multiplier.sql按完整文件名独立登记，与已有252排序迁移并存；可空、正值约束和幂等DDL保留。

### 排除与数据库兼容

主上游缺失65条路径均为批量专属；第二上游缺失73条路径为68条批量专属、2条共享专属、2条通用面板认证重命名、1条此前删除的不可达780缓存。实际panel_key_auth认证与测试、780探针/反馈、普通账号/代理池、普通生图、异步单图和通用合并扣费均保留，不把同名无关共享配额删掉。

发布基准354份SQL逐字节不变；历史批量SQL和migrations_runner.go校验和兼容记录与接手HEAD一致。不删除表、数据、历史字段或冻结余额，不自动退款。

本轮明确排除的共享账号池专属路径：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

本轮明确排除的批量专属路径和混合文件内批量代码位置（混合文件其他功能保留；通用面板认证测试仅替换批量测试路由）：
- `backend/cmd/server/wire.go`
- `backend/cmd/server/wire_gen.go`
- `backend/cmd/server/wire_gen_test.go`
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/client.go`
- `backend/ent/ent.go`
- `backend/ent/group.go`
- `backend/ent/group/group.go`
- `backend/ent/group/where.go`
- `backend/ent/group_create.go`
- `backend/ent/group_update.go`
- `backend/ent/hook/hook.go`
- `backend/ent/intercept/intercept.go`
- `backend/ent/migrate/schema.go`
- `backend/ent/mutation.go`
- `backend/ent/predicate/predicate.go`
- `backend/ent/runtime/runtime.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/ent/schema/group.go`
- `backend/ent/tx.go`
- `backend/internal/config/config.go`
- `backend/internal/config/config_test.go`
- `backend/internal/handler/admin/group_handler.go`
- `backend/internal/handler/admin/group_handler_simple_mode_test.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/handler/dto/mappers.go`
- `backend/internal/handler/dto/types.go`
- `backend/internal/handler/gateway_model_allowlist_listing_test.go`
- `backend/internal/handler/handler.go`
- `backend/internal/handler/security_audit_media_submit_test.go`
- `backend/internal/handler/security_audit_order_test.go`
- `backend/internal/handler/wire.go`
- `backend/internal/repository/api_key_repo.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/repository/group_repo.go`
- `backend/internal/repository/usage_billing_repo.go`
- `backend/internal/repository/usage_billing_repo_unit_test.go`
- `backend/internal/repository/wire.go`
- `backend/internal/server/api_contract_test.go`
- `backend/internal/server/middleware/api_key_auth.go`
- `backend/internal/server/middleware/group_model_allowlist_test.go`
- `backend/internal/server/middleware/panel_api_key_auth_test.go`
- `backend/internal/server/routes/gateway.go`
- `backend/internal/server/routes/prompt_audit_route_coverage_test.go`
- `backend/internal/server/routes/user.go`
- `backend/internal/service/admin_group.go`
- `backend/internal/service/admin_group_duplicate.go`
- `backend/internal/service/admin_group_duplicate_test.go`
- `backend/internal/service/admin_service.go`
- `backend/internal/service/admin_service_group_test.go`
- `backend/internal/service/api_key_auth_cache.go`
- `backend/internal/service/api_key_auth_cache_impl.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `backend/internal/service/group.go`
- `backend/internal/service/group_unavailable_fallback_test.go`
- `backend/internal/service/usage_billing.go`
- `backend/internal/service/usage_billing_lane.go`
- `backend/internal/service/usage_billing_lane_test.go`
- `backend/internal/service/wire.go`
- `deploy/EDGE_SECURITY.md`
- `deploy/docker-compose.dev.yml`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/api/index.ts`
- `frontend/src/components/layout/AppSidebar.vue`
- `frontend/src/components/user/dashboard/UserDashboardQuickActions.vue`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/admin/accounts.ts`
- `frontend/src/i18n/locales/en/admin/overview.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/en/common.ts`
- `frontend/src/i18n/locales/en/dashboard.ts`
- `frontend/src/i18n/locales/en/index.ts`
- `frontend/src/i18n/locales/en/landing.ts`
- `frontend/src/i18n/locales/zh/admin/accounts.ts`
- `frontend/src/i18n/locales/zh/admin/overview.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/i18n/locales/zh/common.ts`
- `frontend/src/i18n/locales/zh/dashboard.ts`
- `frontend/src/i18n/locales/zh/index.ts`
- `frontend/src/i18n/locales/zh/landing.ts`
- `frontend/src/router/index.ts`
- `frontend/src/types/index.ts`
- `frontend/src/views/admin/DashboardView.vue`
- `frontend/src/views/admin/GroupsView.vue`
- `frontend/src/views/admin/__tests__/GroupsView.codexManifest.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.duplicate.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.openaiForcedTier.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.openaiServiceTier.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.smartWS.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.strictFailover.spec.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

### 验证记录

证据位于 /tmp/nov18-review/，完整结果与限制如下：

- 前端全量一次运行 506 套件、4459 项全部通过；专项 22 套件、232 项通过，TypeScript、ESLint 和 Vite 生产构建通过，构建产物仅写 /tmp。在线依赖审计因 registry DNS 不可达未完成，不将错误响应视作安全通过。
- 受影响后端 433 个顶层测试逐项独立运行全部通过；直接依赖的缓存证据、延迟结算、上下文与权限回归另 35 个全部通过，无空测试选择，两组去重 462 个顶层测试。受影响五包 Go vet 通过，75 个变动 Go 文件格式通过。
- 完整 backend unit / integration 已运行并收集全部失败：unit 5080 项含子测试通过、34 项失败；integration 3783 项含子测试通过、30 项失败。失败逐项核对为本地监听、出口发现限制；另外缺少 jsonschema-go、uritemplate、segmentio/encoding、x/tools 的离线模块阻止部分包构建。Docker harness 按条件退出不代表真实数据库集成通过。不声称完整后端测试、后端生产构建、全量 lint 或在线安全扫描通过。
- 后端验证使用缓存 Go 1.27.3 和 /tmp 中仅调整工具补丁版本的 modfile，仓库 Go 1.27.4 要求及依赖未修改；overlay 仅替代缺少离线模块的旧 openai_responses_tool_schema_test.go，未替代本轮新增或修复断言。全量 lint / govulncheck 已尝试，工具包加载未完成，诊断保存在 backend-lint-complete.log / backend-security-complete.log。
- 同步自动化共执行 115 项，其中 2 项按条件跳过、其余通过；发布辅助 16 项通过，Shell 语法、Compose 安全/网关/资源/简化模式及 Caddy 检查通过。Apple 容器测试因缺少 macOS plutil 未完成。自动化测试中的派发记录为隔离夹具，没有真实发布操作。
- 最终仅以临时索引和独立对象目录构造候选，检查实际冲突标记、相对 HEAD 与发布基准的 whitespace、功能排除、354 份已发布 SQL、全部历史批量 SQL 和 checksum 兼容记录。真实索引 SHA-256、12 条冲突路径的全部 stages 及 HEAD 均与接手时一致，保留 :2/:3；工作树文件不存在未解决冲突。临时 frontend/node_modules 链接已移除。
- 本轮没有发布新版本：用户仅授权工作树修复。未 fetch、git add、commit、push、打 tag、发布或重启服务；VERSION 为 2026.10.23，FORK_VERSION 为 v0.2.23-custom.1。运行开始 2026-11-18 16:30:01 UTC；最终记录时间 2026-11-18 16:55:44 UTC。

## 2026-11-18 第二上游集中冲突修复

本阶段接手 HEAD=35caa3875，合并侧为 overdraft/sub2api-custom=6507a98d4；origin/main=8f245bd1d、upstream/main=2af3f1e15，未更新远程引用。继续以 v2026.10.23（23fd587350eb02645d5cac41796f837b2fb957a5）审查整个未发布窗口：主上游 298、第二上游 355 个非合并提交，去重 356 个，其中 336 个已在 origin/main，本轮新增 20 个。前节累计功能及剩余产品边界继续适用，不将第二上游此次仅有一个合并提交误判为空更新。

### 冲突融合和功能保留

- 逐块核对真实索引的 7 条冲突路径及第二上游手工合并的全部 96 条变动路径。VERSION 保持本项目已发布的 2026.10.23，FORK_VERSION 保留 v0.2.23-custom.1 来源标识。
- OpenAIUsage 将缓存写入总量、5m/1h 和 30m/12h 放在同一结构中，每个字段只保留一次；保留缓存可信证据、图片输入/输出、缓存图片和 aggregate presence 字段。
- BPS 普通输入计费选项在 usage 副本上清零全部缓存写入总量及 TTL 桶，再统一推导互斥计费桶；保留原始响应用量和图片证据。测试同时保留无 TTL、半分和四分 TTL、流式/非流式、余额/订阅的交叉矩阵，以及非 BPS 端点的正常缓存计费。
- 双语 Ultra Fast 说明同时覆盖支持模型、GPT-6.2 OAuth 套餐/目录权限、Fast 回退、促销截止与渠道自定义倍率。显式档位不受新增模型门控替换，全局策略仍生效。
- 再核对已融合的公共内存隔离 helper、Anthropic prompt total/缓存证据、渠道公共填价/DeepSeek 拆价与竞态保护、UltrafastMultiplier 延迟计费深拷贝及完整文件名登记的新迁移；没有通过恢复旧实现覆盖这些功能。
- 第二上游的质量保护与恢复、严格分层/fallback、定时检测和视觉评审、Codex 292/332/780、Excel/BPS、Mihomo/SmartWS、固定 IPv6/OVH、QQ 奖励/成长/公告、充值券和发票全部继续保留。主上游的模型、网关、缓存计费、MCP、范围管理员和安全更新完整保留。

### 排除及数据兼容

本阶段重新明确核对前节列出的 149 条批量专属路径/混合文件内批量代码，以及两条共享专属路径 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go`；清单和边界不变。两上游分别缺失 65/73 条路径，均逐项归类。第二上游其中两条通用认证文件已由 panel_key_auth.go 及测试承接；无调用方的旧 780 路由缓存不承载实际探针/反馈功能。普通账号池、账号代理池、普通生图和异步单图路由完整保留。

额外逐行核对机器规则允许的共用测试，删除 `frontend/src/views/admin/__tests__/GroupsView.openaiForcedTier.spec.ts` 夹具残留的 allow_batch_image_generation、batch_image_discount_multiplier、batch_image_hold_multiplier 三个字段；只保留证明旧路由/导航不存在的回归断言，不保留批量支持测试。

354 份已发布 SQL 相对发布基准逐字节不变；历史批量 SQL 及 migrations_runner.go 校验兼容记录与 HEAD 一致。没有删除表、记录、历史分组字段或冻结余额，也没有连接数据库、自动退款或处理旧批量队列。

仅修改工作树。原始索引 SHA-256、7 条冲突路径的全部 stages 和 HEAD 保持不变；源码内容已解决，UU 供外层暂存前核对 :2/:3。候选通过独立临时索引/对象库检查实际冲突标记、相对 HEAD 和发布基准的 whitespace、排除规则及历史 SQL。证据目录为 /tmp/nov18-second-review/。本阶段没有 fetch、git add、commit、push、打 tag、发布或重启服务；没有发布新版本。

### 本阶段验证

- 新编译的服务层 unit 测试逐项运行 444 个顶层测试、含子用例 2693 项全部通过，无空测试选择；包含计费、缓存可信证据、TTL、HTTP/WS 档位、倍率快照、普通图片及分组权限相关断言。服务层 Go vet 及四个修改 Go 文件的 gofmt 检查通过。
- 使用与 package.json/pnpm-lock.yaml 逐字节一致、实际 vue-i18n 11.4.16 的依赖；8 个前端专项套件、40 项测试，TypeScript、相关 ESLint 及生产构建通过。初次误用主工作树旧版依赖的失败保留在 frontend.log，已切换匹配依赖重跑，未修改安全断言或产品配置。构建产物只在 /tmp；测试夹具清理后再次重跑同一专项集合。
- 排除检查及其 7 项规则回归通过；另逐行检查全部 149 条批量排除路径，避免共用测试豁免掩盖支持字段。前节全量后端/前端和自动化验证记录继续可追溯，不将本阶段专项重跑宣称为新一次全量验证。
- 后端使用前节的临时 Go 1.27.3 modfile 和仅替代缺少离线依赖的旧工具 schema 测试 overlay，仓库 Go 1.27.4 要求、产品依赖和当前回归断言不变。未将环境执行限制列为产品风险。

## 2026-11-18 最终双上游兼容复核

接手候选 HEAD=e198a0eb8a939cd9e6801befb818dcc55918dc94，真实索引无未合并项，工作树干净。origin/main=8f245bd1d、upstream/main=2af3f1e15 和 overdraft/sub2api-custom=6507a98d4 均已包含在候选历史。本阶段不把前两阶段保留过的 :2/:3 描述为当前仍存在，也不改写真实索引。

累计范围按注解标签 v2026.10.23 解引用后的发布提交 23fd587350eb02645d5cac41796f837b2fb957a5 计算，而非标签对象 31de8723f。完整未发布窗口包含两上游去重 356 个非合并提交，其中 336 个已在 origin/main，本轮增加 20 个；候选原有累计净差异为 2659 个文件、273156 行增加、27402 行删除。重新核对双方提交记录、96 条第二上游手工合并路径及前两阶段冲突融合结果，不以本次增量替代累计审查。

### 语义兼容与本阶段修改

- 核对缓存 aggregate presence、可信证据、Anthropic 5m/1h 和 OpenAI 30m/12h 桶的互斥投影及余量计费；BPS 仅在计费副本清空全部写缓存桶，原始响应、图片证据和非 BPS 计费不变。
- 核对首输出超时和默认一次换号预算；严格分层模式仍按已有有界层级遍历规则耗尽当前层，保留第二上游严格 fallback 语义。仅 keepalive 可安全重试，已有输出不重放；GPT-6.2 套餐/目录权限、显式档位及 Fast 回退同时保留。
- 新增 channel_ultrafast_pricing_test.go::TestGPT62ChannelUltrafastPricingUsesRequestTimeAndOverride：两种 GPT-6.2 模型、默认/自定义渠道倍率，复用同一价卡按促销截止前、截止后、再回到截止前结算，独立验证四类 token 成本、总额及价卡不被请求污染。前述生产融合逻辑无需改写。
- 累计保留 Gemini/Vertex 区域与计费、Claude 配额/令牌轮换、Grok、MCP OAuth、范围管理员权限、摘要密钥、质量规则与恢复、严格分层及 outbox、Codex 292/332/780、Excel/BPS、Mihomo/SmartWS、固定 IPv6/OVH、QQ 公告/成长/金额达标日奖励/持久投递、发票/PDF/充值券和普通账号/代理池。

### 排除与历史数据

关闭 rename 检测逐路径核对：主上游缺少的 65 条路径全部为批量专属；第二上游缺少的 73 条为 68 条批量专属、两条共享专属、两条改名的通用面板认证及一个已有不可达 780 路由缓存。Git 默认重命名检测只显示 63/71 条删除，不能据此认定已恢复退役文件。panel_key_auth.go 与第二上游 panel_api_key_auth.go 内容逐字节一致；普通面板鉴权及回归保留。780 探针仍要求每个候选重新签发并通过原票据续接，跨候选不复用回归及实际探针/反馈保留。

继续明确排除共享专属 backend/migrations/255_retire_shared_account_pool.sql 和 backend/migrations/retire_shared_account_pool_integration_test.go。逐条复核前节批量 ORM/schema、handler/repository/service、前端 API/composable/view/文案/专属测试、docs/BATCH_IMAGE_MVP.md，以及混合用途文件内的批量入口、字段、队列、计费、配置和依赖。通用 panel_api_key_auth 测试改名不计为批量测试排除；只保留旧路由和导航不可用的否定回归。普通账号池、账号代理池、共享配额/缓存预算等无关概念不受排除影响。

354 份已发布 SQL 与发布基准逐字节一致；全部历史批量 SQL 及 migrations_runner.go 的批量校验和兼容记录保持。累计新增 SQL 按完整文件名登记，同编号不同文件名迁移独立保留，252_channel_pricing_ultrafast_multiplier.sql 不覆盖旧迁移。不删除历史批量表、记录或冻结余额，不连接生产数据库或自动退款；普通生图和异步单图路由保留。

### 累计剩余产品边界

- 摘要密钥转换和质量归档/软删除/租约迁移不能仅靠旧镜像回滚；旧进程不识别新档位和部分鉴权快照/槽位 TTL。
- 历史批量队列不会再执行或结算，升级前需旧版完成/取消并核对冻结余额。
- VM 退休禁用绑定母/影子账号，恢复须解绑和还原路由；IPv6/OVH 地址段及状态目录不得重叠，高水位回滚可能复用地址。
- HTML 视觉裁判缺失或失败时成功生成仍默认通过，可恢复调度。
- EasyPay 非标准回调及充值券迟到付款保留人工对账/审核边界。
- 代理端 DNS、本地邮箱名单最多 60 秒缓存/首次读库失败空名单及有效期内 BPS 图片 URL 的访问能力保留。
- 严格票据拒绝不能撤销既有上游费用，有限断连排水后的 usage 和无持久重试的配额补写可能遗漏。
- 有限通知队列可能丢通知；凭据密钥需跨实例一致；QQ 图片 token 为预算估算，群权限/每日额度及 30 天公告幂等墓碑保留。
- QQ 日奖励退款不追回、游标前迟到不补奖、删除重建会重算历史资格。

本阶段仅修改测试和审查记录，没有 fetch、git add、commit、push、打 tag、发布或重启服务；没有发布新版本，VERSION 仍为 2026.10.23，FORK_VERSION 为 v0.2.23-custom.1。验证证据写入 /tmp/nov18-final-review/，结果后续补记。之前阶段全量验证的执行范围继续如实保留，不将专项通过等同于完整后端/安全/发布验收。

### 本阶段验证

- 新编译服务层 unit 回归逐项执行 445 个顶层测试、含子用例 2698 项全部通过；另选累计权限、质量规则、邮箱名单及 780 续接回归 50 个顶层测试、含子用例 153 项全部通过。两个集合独立报告，不将重复用例相加计为去重总数。
- apicompat、openai 和 migrations 三包 unit 测试分别通过 738、174 和 171 项（含子用例），没有跳过项；这不等同于实际 PostgreSQL 数据库集成执行。服务层 go vet 与修改 Go 文件 gofmt 通过。
- 同步自动化 115 项，其中 2 项按条件跳过，其余通过；发布辅助 16 项通过。测试中的 fetch、提交和派发仅发生在临时隔离夹具，无真实仓库/发布操作。
- 前端使用与当前 package.json、pnpm-lock.yaml 逐字节匹配的已有依赖，vue-i18n 为 11.4.16。类型检查、全量 ESLint 和 Vite 生产构建通过，构建产物只写 /tmp。全量测试结果另行补记。
- Go 继续使用缓存 1.27.3 工具链及 /tmp 临时 modfile，仅为可用补丁版本适配；overlay 仅替代离线依赖不足的旧工具 schema 测试，不替代当前回归断言，仓库 Go 1.27.4 及产品依赖未变。完整后端、真实数据库与在线安全检查沿用前阶段已记录结果，不声称本阶段重新全量通过。
- 逐条验证 148 处批量排除位置：68 条专属文件不存在、80 条混合文件无批量支持代码；两条共享专属路径不存在。迁移运行器的完整 checksum 兼容定义与发布树逐字节一致，docs/deploy/public 额外扫描只发现排除政策和历史审查记录，无退役操作说明或资源入口。
- 前端全量首次 506 套件、4459 项断言全通过，但退出时写入只读依赖目录的 Vitest 缓存失败，进程非零退出；保留 frontend-all.log。随后使用 --no-cache 重新完整运行，506 套件、4459 项全部通过且退出码 0，结果在 frontend-all-nocache.log；未改变测试断言或产品代码。
- 最终移除本阶段 frontend/node_modules 临时链接，仅留下 channel_ultrafast_pricing_test.go 与本审查文档的预期变更；独立临时索引/对象目录重新检查冲突标记、相对 HEAD 和发布基准的 whitespace、功能排除、354 份历史 SQL，真实索引 SHA-256、全部 stages 和 HEAD 与接手时相同。决策按指定 schema 严格校验。运行开始 2026-11-18 16:30:01 UTC；本阶段收尾 2026-11-18 17:50 UTC，未发布新版本。


## 2026-11-20 主上游集中冲突审查

本轮基线为 `origin/main=f37ab0f17`，主上游为 `upstream/main=328db26f4`，第二上游为 `overdraft/sub2api-custom=721962a61`。发布累计基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）；审查包含基准之后双方累计的 424 个不同非合并提交及第二上游合并提交中的手工修复，不把此前已同步、尚未发布的变化遗漏出报告。

本次主上游增量包含重复字段与 multipart 歧义防护、OAuth 轮换凭据 CAS 持久化、请求超时切换、Claude 5.5 thinking/temperature 兼容、ToolSearch/WebSearch 协议转换与 Exa、缓冲输出与计费归因、账号用量窗口费用和刷新、Antigravity 429 的请求范围限制。第二上游新增加的 DeepSeek 分组利润控制及其前后端校验、预览和测试完整保留，`FORK_VERSION` 记录为 `v0.2.24-custom.1`；服务日期版本仍由外层发布流程管理，本轮保持 `2026.10.23`。

累计未发布更新还包括 GPT-6.1/6.2 与 Ultra Fast 套餐权限和渠道倍率、缓存写入 TTL 与按图计费、作用域管理员密钥与摘要存储、MCP OAuth、质量治理和定时测试留档、QQ 报告及奖励、充值优惠券与发票、Excel BPS、Mihomo/Codex 打票、固定 IPv6 与 OVH，以及第二上游主动退役旧 VM 链路的迁移。普通账号池、账号代理池、普通生图及异步单图任务保留。

### 冲突和语义处理

- 逐段解决 15 个文件的 21 个文本冲突块，不直接用任一方文件覆盖整份冲突实现。保留现有 Excel/Astra 模型边界、严格优先级与组合路由、图像权限、错误透传及重试策略，同时纳入上游的新准入检查。
- WebSocket 所有首帧、后续 response.create 和 session.update 在归一化、模型映射及 HTTP 桥接之前检查完整字段歧义。保留第二上游手工合并的 `ValidateWebSocketRequestFields` 和错误身份：模型与 session 选择器沿用已有关闭原因，其他重复字段带专属错误身份，不误罚上游账号健康状态。保留已接受首轮的计费和控制帧之后不重放会话的行为。
- 全部 HTTP 网关链同时挂载原模型字段校验、白名单与新的嵌套字段/multipart 校验；原模型字段校验先于白名单，歧义请求返回 400，无歧义且未授权的模型仍返回 404。Codex 直连链在读体前按端点应用文本上限。
- Claude/Bedrock 测试请求兼容拒绝 temperature 的模型，同时保留自定义提示、输出预算及定时任务上下文限制；空提示的连通性测试不扩大输出额度。保留刷新测试的取消等待与新上下文回调，补齐管理服务新增配额依赖的两个定制测试调用点和 Grok 测试设置仓储方法。
- 中英文文案同时表达原强制 Ultrafast、支持模型回退、Pro 套餐目录权限、渠道自定义倍率及到期倍率规则；账号列表测试同时覆盖性能轮询与用量刷新。

### 本轮明确核对并继续排除的路径

以下共享账号池专属文件在候选中不存在：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

以下批量生图专属文件在候选中不存在；列表中的混合用途文件仍保留，仅排除其批量生图集成、权限、计费、配置和文案代码：
- `backend/cmd/server/wire_gen.go`
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/ent/schema/group.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/handler/dto/types.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/server/routes/gateway.go`
- `backend/internal/service/admin_service.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `backend/internal/service/group.go`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/admin/overview.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/zh/admin/overview.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/types/index.ts`
- `frontend/src/views/admin/GroupsView.vue`
- `frontend/src/views/user/BatchImageGuideView.vue`

历史批量生图 SQL 159–169、187、234 与发布基准逐字节一致；`migrations_runner.go` 中原有校验和兼容记录完整保留，累计差异仅新增其他迁移的兼容条目。不删除批量生图历史表、记录或冻结余额，不恢复已移除的队列结算实现。

### 累计升级边界

- 迁移 `300_api_key_digest_only.sql` 不可逆地转换密钥存储；旧明文认证节点不能与新节点混跑，旧版本回滚依赖数据库备份。
- 质量退役迁移（尤其 `324_retire_passive_quality_protection.sql`）归档配置后删除旧策略状态、遥测与统计表；归档不是完整历史备份。
- `353_retire_openai_vm_bridge.sql` 停用原 VM 账号及其影子，保留绑定和审计，不会自动转为原生 HTTP/WS 或直接出口；仍依赖这些账号的部署需要人工迁移。
- 旧批量生图队列与冻结余额不由候选版本处理；已有未结束任务仍需按既有退役要求由旧版本完成或取消并对账。

本轮仅修改工作树，不 fetch、暂存、提交、推送、打标签、发布或重启服务；原 Git 索引的 :2/:3 完整保留，交由外层验证后统一处理。

验证结果：前端全量 508 个测试文件、4513 项测试通过；类型检查、定向 ESLint 和生产构建通过。请求模型/字段校验（含新增错误身份回归）、Claude 与协议转换三个 Go 包单元测试通过；检查使用临时 modfile 和可用的 Go 1.27.3，仓库声明的 Go 1.27.4 未修改。全树 Go 语法/本地函数调用参数检查、变更 Go 文件格式化、空白检查及 7 项排除规则回归通过。完整后端/集成测试因沙箱依赖与网络/监听条件未完成，须由外层验证；此处不把环境条件列为合并风险。工作树无真实冲突标记，原索引三阶段条目不变。


## 2026-11-20 第二上游集中冲突审查

接手时 HEAD 为 `7dfe35277`，正在合并 `overdraft/sub2api-custom=721962a61`，主上游为 `upstream/main=328db26f4`，本项目基线为 `origin/main=f37ab0f17`。本阶段核对两上游已有引用，没有 fetch。发布累计基准仍为 `v2026.10.23` 的发布提交 `23fd587350eb02645d5cac41796f837b2fb957a5`。

重新去重计算，两上游自发布基准以来共有 **423 个非合并提交**，另有本项目日期版本提交 `e13061f1f`；前节的 424 包含这一个本项目提交，不能都称为上游提交。接手候选相对发布提交的累计差异为 2766 个文件、286428 行增加、27968 行删除。本阶段保留此前未发布更新，并逐文件核对第二上游 `721962a61` remerge-diff 的 23 条手工融合路径，以及 `5c6269153` 的 DeepSeek 利润控制增量。

### 冲突融合与保留行为

- 解决 4 个文件的 5 处文本冲突。`backend/cmd/server/VERSION` 保持本项目服务日期 `2026.10.23`，第二上游标识由已保留的 `FORK_VERSION=v0.2.24-custom.1` 表达；本阶段没有发布新版本。
- `gateway_request_field_conflict_test.go` 同时保留重复模型（含白名单内外混用）返回 400、单个未授权模型返回 404 的断言；未授权模型在 JSON 首部和末部两种顺序均覆盖，不以删除本项目的歧义断言解决冲突。
- 中英文 `admin/overview.ts` 合并明确的 `service_tier=ultrafast` 表述与本项目完整支持模型、Pro 200/500 和账号目录权限、回退方式、促销到期及渠道自定义倍率说明。
- 保留自动合并的 WebSocket 首帧大小写冲突关闭原因断言。核对首帧、后续 turn、session.update 的原始字段检查早于归一化和映射，保留专属错误身份、不处罚上游账号、拒绝后续帧时首轮正常计费、控制帧后不重放会话，以及严格优先级、Excel/Astra、普通图片权限和本项目重试策略。
- DeepSeek 的前后端利润配置校验、普通/高级调度、粘性和换号过滤、请求时刻倍率及离线预览保留；普通图片/视频和不计费请求继续沿用各自准入边界。分组配置读取失败时仍按上游明确的可用性优先策略放行，此时不能保证最低毛利率。
- 累计保留 GPT-6.1/6.2、Ultra Fast 套餐与渠道定价、缓存 TTL 和按图计费、Gemini/Vertex 区域、Claude 配额和 OAuth 轮换 CAS、MCP OAuth、范围管理员权限与摘要密钥、质量规则和定时测试留档、严格分层/outbox、Codex 292/332/780、Excel BPS/Mihomo/SmartWS、固定 IPv6/OVH、QQ 公告与奖励/报告、发票/PDF/充值券，以及普通账号池和账号代理池。主上游的嵌套字段/multipart 防护、超时换号、Claude 5.5 参数兼容、ToolSearch/WebSearch/Exa、缓冲输出和计费归因、Antigravity 429 修复均保留。

### 排除与数据库兼容性复核

逐条读取双方树中的批量生图匹配路径（剔除历史兼容路径后 148 条）；普通面板鉴权的 `panel_api_key_auth_test.go` 已改名为本项目 `panel_key_auth_test.go`，其中通用所有权和权限用例保留，不把普通面板鉴权文件计为专属功能排除。剩余 147 条专属或混合路径如下：专属文件不存在，混合文件中无批量支持代码。本阶段没有新增删除，只明确核对并继续排除这些位置。

普通 `panel_key_auth.go` 与第二上游对应实现逐字节一致；通用面板鉴权测试保留所有权与权限断言，测试路由改为普通 key-tests；仅将批量历史结果读取的额度豁免断言改为普通模型列表的额度拒绝断言。第二上游缺少的另一非批量路径 `codex_harvest_780_cache.go` 属于原有不可达缓存；实际 780 探针、每个候选重新签发及原票续接和跨候选不复用断言仍保留，不把整个 780 功能排除。

发布基准中的 **354 份 SQL** 与候选逐字节一致；迁移运行器原有 **17 条 checksum 兼容定义** 的完整参数不变，新增兼容条目不覆盖旧条目。历史批量 SQL 159–169、187、234 保持原样。没有删除历史表、记录或冻结余额；普通生图和异步单图端点、任务服务保留。

共享账号池明确排除：
- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

批量生图明确排除（混合文件仅排除对应代码）：
- `backend/cmd/server/wire.go`
- `backend/cmd/server/wire_gen.go`
- `backend/cmd/server/wire_gen_test.go`
- `backend/ent/batchimageevent.go`
- `backend/ent/batchimageevent/batchimageevent.go`
- `backend/ent/batchimageevent/where.go`
- `backend/ent/batchimageevent_create.go`
- `backend/ent/batchimageevent_delete.go`
- `backend/ent/batchimageevent_query.go`
- `backend/ent/batchimageevent_update.go`
- `backend/ent/batchimageitem.go`
- `backend/ent/batchimageitem/batchimageitem.go`
- `backend/ent/batchimageitem/where.go`
- `backend/ent/batchimageitem_create.go`
- `backend/ent/batchimageitem_delete.go`
- `backend/ent/batchimageitem_query.go`
- `backend/ent/batchimageitem_update.go`
- `backend/ent/batchimagejob.go`
- `backend/ent/batchimagejob/batchimagejob.go`
- `backend/ent/batchimagejob/where.go`
- `backend/ent/batchimagejob_create.go`
- `backend/ent/batchimagejob_delete.go`
- `backend/ent/batchimagejob_query.go`
- `backend/ent/batchimagejob_update.go`
- `backend/ent/client.go`
- `backend/ent/ent.go`
- `backend/ent/group.go`
- `backend/ent/group/group.go`
- `backend/ent/group/where.go`
- `backend/ent/group_create.go`
- `backend/ent/group_update.go`
- `backend/ent/hook/hook.go`
- `backend/ent/intercept/intercept.go`
- `backend/ent/migrate/schema.go`
- `backend/ent/mutation.go`
- `backend/ent/predicate/predicate.go`
- `backend/ent/runtime/runtime.go`
- `backend/ent/schema/batch_image_event.go`
- `backend/ent/schema/batch_image_item.go`
- `backend/ent/schema/batch_image_job.go`
- `backend/ent/schema/group.go`
- `backend/ent/tx.go`
- `backend/internal/config/config.go`
- `backend/internal/config/config_test.go`
- `backend/internal/handler/admin/group_handler.go`
- `backend/internal/handler/admin/group_handler_simple_mode_test.go`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/batch_image_handler.go`
- `backend/internal/handler/dto/mappers.go`
- `backend/internal/handler/dto/types.go`
- `backend/internal/handler/gateway_model_allowlist_listing_test.go`
- `backend/internal/handler/handler.go`
- `backend/internal/handler/security_audit_media_submit_test.go`
- `backend/internal/handler/security_audit_order_test.go`
- `backend/internal/handler/wire.go`
- `backend/internal/repository/api_key_repo.go`
- `backend/internal/repository/batch_image_download_limiter.go`
- `backend/internal/repository/batch_image_download_limiter_test.go`
- `backend/internal/repository/batch_image_queue.go`
- `backend/internal/repository/batch_image_queue_test.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/repository/group_repo.go`
- `backend/internal/repository/usage_billing_repo.go`
- `backend/internal/repository/usage_billing_repo_unit_test.go`
- `backend/internal/repository/wire.go`
- `backend/internal/server/api_contract_test.go`
- `backend/internal/server/middleware/api_key_auth.go`
- `backend/internal/server/middleware/group_model_allowlist_test.go`
- `backend/internal/server/routes/gateway.go`
- `backend/internal/server/routes/prompt_audit_route_coverage_test.go`
- `backend/internal/server/routes/user.go`
- `backend/internal/service/admin_group.go`
- `backend/internal/service/admin_group_duplicate.go`
- `backend/internal/service/admin_group_duplicate_test.go`
- `backend/internal/service/admin_service.go`
- `backend/internal/service/admin_service_group_test.go`
- `backend/internal/service/api_key_auth_cache.go`
- `backend/internal/service/api_key_auth_cache_impl.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_billing_hold.go`
- `backend/internal/service/batch_image_billing_recovery.go`
- `backend/internal/service/batch_image_billing_recovery_test.go`
- `backend/internal/service/batch_image_cleanup.go`
- `backend/internal/service/batch_image_cleanup_test.go`
- `backend/internal/service/batch_image_download.go`
- `backend/internal/service/batch_image_download_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_mvp_smoke_test.go`
- `backend/internal/service/batch_image_processor.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_provider.go`
- `backend/internal/service/batch_image_provider_gemini.go`
- `backend/internal/service/batch_image_provider_gemini_test.go`
- `backend/internal/service/batch_image_provider_vertex.go`
- `backend/internal/service/batch_image_provider_vertex_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_queue.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/batch_image_test.go`
- `backend/internal/service/batch_image_worker.go`
- `backend/internal/service/batch_image_worker_runtime.go`
- `backend/internal/service/batch_image_worker_runtime_redis_test.go`
- `backend/internal/service/batch_image_worker_runtime_test.go`
- `backend/internal/service/batch_image_worker_test.go`
- `backend/internal/service/group.go`
- `backend/internal/service/group_unavailable_fallback_test.go`
- `backend/internal/service/usage_billing.go`
- `backend/internal/service/usage_billing_lane.go`
- `backend/internal/service/usage_billing_lane_test.go`
- `backend/internal/service/wire.go`
- `deploy/EDGE_SECURITY.md`
- `deploy/docker-compose.dev.yml`
- `docs/BATCH_IMAGE_MVP.md`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/api/batchImage.ts`
- `frontend/src/api/index.ts`
- `frontend/src/components/layout/AppSidebar.vue`
- `frontend/src/components/user/dashboard/UserDashboardQuickActions.vue`
- `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts`
- `frontend/src/composables/useBatchImageAccess.ts`
- `frontend/src/i18n/locales/en/admin/overview.ts`
- `frontend/src/i18n/locales/en/batchImage.ts`
- `frontend/src/i18n/locales/en/common.ts`
- `frontend/src/i18n/locales/en/dashboard.ts`
- `frontend/src/i18n/locales/en/index.ts`
- `frontend/src/i18n/locales/en/landing.ts`
- `frontend/src/i18n/locales/zh/admin/accounts.ts`
- `frontend/src/i18n/locales/zh/admin/overview.ts`
- `frontend/src/i18n/locales/zh/batchImage.ts`
- `frontend/src/i18n/locales/zh/common.ts`
- `frontend/src/i18n/locales/zh/dashboard.ts`
- `frontend/src/i18n/locales/zh/index.ts`
- `frontend/src/i18n/locales/zh/landing.ts`
- `frontend/src/router/index.ts`
- `frontend/src/types/index.ts`
- `frontend/src/views/admin/DashboardView.vue`
- `frontend/src/views/admin/GroupsView.vue`
- `frontend/src/views/admin/__tests__/GroupsView.codexManifest.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.duplicate.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.openaiForcedTier.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.openaiServiceTier.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.smartWS.spec.ts`
- `frontend/src/views/admin/__tests__/GroupsView.strictFailover.spec.ts`
- `frontend/src/views/user/BatchImageGuideView.vue`

### 累计剩余产品风险

- `300_api_key_digest_only.sql` 不可逆地摘要化密钥，旧明文认证节点不能混跑，旧版本回滚依赖数据库备份。
- 质量退役迁移（尤其 `324_retire_passive_quality_protection.sql`）会删除旧策略状态和遥测表；配置归档不是完整历史备份。
- `353_retire_openai_vm_bridge.sql` 停用 VM 母/影子账号且不自动切换出口，依赖这些账号的部署需要人工迁移。
- 已存在的未结束批量生图任务和冻结余额不由候选结算，仍需旧版本完成或取消并核对。
- 分组利润配置读取失败时按保留的 fail-open 策略放行，异常期间可能选择低于目标毛利率的账号；DeepSeek 也继承此边界。
- HTML 已成功生成但视觉裁判缺失或失败时仍默认通过，可能恢复未实际通过视觉质量检查的账号调度。

本阶段只修改工作树；真实 Git 索引、全部 stage 条目及 HEAD/MERGE_HEAD 保持原样，:2/:3 留给外层下一轮核对。源码中没有冲突标记不代表刻意保留的真实索引 UU 已清除。没有 fetch、git add、commit、push、打 tag、发布或服务重启。验证证据目录为 `/tmp/nov20-second-review/`。

### 本阶段验证结果

- 前端专项 5 个套件、49 项测试通过，覆盖全部 i18n 编译/键完整性/HTML 安全、DeepSeek 利润表单及账号列表性能/用量刷新；类型检查、修改文案 ESLint、Vite 生产构建通过。使用与当前 package.json/pnpm-lock.yaml 逐字节匹配且 vue-i18n=11.4.16 的已有依赖，构建产物仅在 /tmp。
- requestmodel、claude、apicompat 三包 unit 测试通过；全树 Go 语法及本地函数调用参数检查、修改 Go 文件 gofmt 检查通过。检查使用临时 modfile 与可用 Go 1.27.3，仓库要求的 Go 1.27.4 未变。
- 路由定向 unit 测试在编译前因离线模块缺失及缓存 embed 文件形态失败，日志保留为 routes.log；未把源码检查宣称为路由运行测试通过，也未声称本阶段完成全量后端或数据库集成验证。前节全量前端 508 套件/4513 项结果仍属上一阶段。
- 功能排除检查及 7 项规则回归通过；全跟踪工作树无真实冲突标记，相对 HEAD 和发布基准的空白检查通过。已再次核对真实索引 SHA-256、全部 stages、HEAD 和 MERGE_HEAD 均与本阶段开始一致；临时依赖链接已移除。


## 2026-11-20 最终双上游兼容审查

本阶段从已合并候选 `ca1981d5a` 开始，基线 `origin/main=f37ab0f17`、主上游 `upstream/main=328db26f4`、第二上游 `overdraft/sub2api-custom=721962a61` 均已成为候选祖先。审查覆盖两次本轮合并及第二上游合并提交的手工融合差异，并覆盖 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）以来去重后的 423 个上游非合并提交。接手时累计差异为 2766 个文件、286626 行增加、27968 行删除；这不是仅本轮的更新规模。

最终复核保留重复模型先于白名单拒绝的 400、单个未授权模型的 404，以及 WebSocket 原始帧检查、错误身份、首轮计费、严格分层、Excel/Astra、图片权限和重试边界；保留账号测试自定义提示与预算和 Claude 温度参数兼容。第二上游 DeepSeek 利润准入的校验、调度、粘性与换号过滤、定价时刻和离线预览均保留。此前未发布的 GPT-6.1/6.2、Ultra Fast、缓存 TTL/按图计费、Gemini/Vertex、Claude 配额/OAuth 轮换、MCP OAuth、范围管理密钥/摘要认证、质量规则/定时测试、outbox、Codex、Excel BPS/Mihomo/SmartWS、固定 IPv6/OVH、QQ 公告/奖励/报告、发票/PDF/充值券和普通账号/代理池一并纳入审查。

本阶段修复两处累计遗漏：

- 恢复第二上游 `backend/internal/service/codex_harvest_780_cache.go`（与上游逐字节一致）及 `openai_gateway_service.go` 中的 `codex780Routes` 字段。前阶段以代码未被调用为由继续遗漏该文件，不符合完整保留第二上游代码的范围，本节更正该结论。没有把缓存接回签票流程，每个候选独立签票的现有行为保留；原有跨候选不复用、Cookie 删除和别名测试完整保留，追加缓存身份隔离、过期、读取副本和并发迟到结果保护回归。
- 删除 `openspec/changes/add-openai-compatible-prompt-audit/implementation-guide.md` 路由矩阵中批量生图提交入口的接入要求，普通图片、异步单图和视频提示词审计要求保留。这是前节 147 条路径以外新增明确排除的批量支持文档位置；完整排除清单因此为 148 条。共享账号池专属迁移及测试两条排除路径不变。

双方所有缺失文件再次逐项归类：主上游缺失文件均为批量生图；第二上游除产品排除文件外仅有 `panel_api_key_auth.go` 与其测试在本项目改名为 `panel_key_auth.go` 与其测试，通用实现及所有权/权限断言保留。354 份已发布 SQL 与发布基准逐字节一致，17 条原有校验和兼容定义参数不变；没有修改历史批量表、记录或冻结余额。普通生图和异步单图入口及服务保留。

剩余累计产品风险仍为：摘要密钥迁移 300 不支持旧明文节点混跑；质量退役迁移（尤其 324）的归档不覆盖全部已删除遥测；迁移 353 停用 VM 账号而不自动切换出口；旧批量任务和冻结余额须由旧版本完成/取消并对账；利润配置读取失败按既有 fail-open 策略放行；HTML 生成成功但视觉裁判不可用时仍默认通过。以上为具体升级或产品行为边界，不是未解决文本冲突。

本阶段未 fetch、git add、commit、push、打标签、发布或重启。真实索引及其全部既存条目保持接手状态，供外层检查后暂存；接手时真实索引已无三阶段冲突条目。验证证据和逐路径清单位于 `/tmp/nov20-final-review/`。


本阶段验证：前端专项 5 个套件/36 项测试（语言编译、键完整性、HTML 安全、DeepSeek 利润配置和退役导航）通过，类型检查与定向 ESLint 通过；requestmodel、claude、apicompat 三包 unit 测试通过。缓存回归使用原缓存文件、原路由及身份函数和最小依赖形状的隔离 harness 执行，两个测试及 race 检查通过；这不等同于完整服务包测试。完整服务包测试仍在依赖加载阶段受离线模块与缓存 embed 条件限制，未宣称其通过。全树 Go 语法/本地函数调用参数、Go 格式、功能排除及其 7 项回归、真实冲突标记与空白检查通过；Go 检查使用临时 modfile 和 1.27.3，仓库要求的 1.27.4 未修改。临时前端依赖链接已移除。


## 2026-12-02 主上游集中冲突审查（第 1/3 轮）

本次只修复当前临时工作树的 `upstream/main=667902572f` 合并；`HEAD=origin/main=353740c8f7`、第二上游 `a9b59ffd0b`、第三上游 `bb0f93d0f4` 的引用保持不动。已阅读三者提交记录及与候选的差异；第二、第三上游在当前 HEAD 之后的新提交仍由外层后续合并阶段处理，不将阅读提交记录当成已经合入。

累计审查基准为 `v2026.10.23`（`23fd587350eb02645d5cac41796f837b2fb957a5`）。三个当前上游引用相对该基准共有 4954 个去重非合并提交；接手候选累计工作树差异为 7722 个文件、1080052 行增加、55159 行删除。累计保留的非排除功能包括 DeepSeek 利润准入与报价、GPT-6/Codex/Ultra Fast/缓存 TTL、Gemini/Vertex/Claude 配额和 OAuth、范围管理密钥及摘要认证、MCP OAuth、质量规则与定时测试、outbox、Excel BPS/Mihomo/SmartWS、固定 IPv6、QQ 公告/奖励/报告、发票/PDF/充值券、普通账号池和代理池。

44 个冲突文件逐段融合：账号审计排除与本项目用户白名单、引擎分类、账号策略、IPv6、恢复上下文及日志权限并存；清洁结果缓存按完整有效策略和 Key URL 隔离；共享 singleflight 结果的元数据按请求复制。保留主上游 WS 历史的连接/进程限额，同时保留已送达 OAuth 历史、显式身份、权限预检、首轮计费、暖机、恢复与断线结算。调度保留代理预约和租约请求 ID，简易模式隔离在完整账号回读后再检查；差量缓存写回继续使用 Redis 6.0 GETSET。保留模型容量诊断并合入有界 Retry-After、无输出连接重置重试和安全审查详情剥离。

普通生图、编辑、异步单图及批量生图均保留 Wei-Shaw 当前原生实现；批量专属文件及共用接线通过当前主上游比较。`openai_images.go`、`openai_images_responses.go` 和 `openai_image_size_routing.go` 中剩余差异为本项目通用并发、HTTP/2 重置、严格分层、权限与粘性归属修复；Excel 专属图片实现继续排除。QQ 图片引用和视觉输入保留。354 份已发布 SQL 与基准逐字节一致，本轮所有 SQL 和 migrations_runner.go 与 HEAD 一致，因此没有引入新撞号 DDL，也没有更改批量历史表、任务、冻结余额或校验和兼容记录。

本轮明确复核排除的 fork 生图专属路径（原生批量文件不列作排除）：

- `.github/scripts/image-header-timeout-screenshot.mjs`
- `.github/workflows/image-header-timeout.yml`
- `.github/workflows/issue765-image-scheduler.yml`
- `backend/internal/handler/image_billing_response.go`
- `backend/internal/handler/image_billing_response_test.go`
- `backend/internal/handler/image_task_error_message_test.go`
- `backend/internal/handler/moderation_upstream_images_test.go`
- `backend/internal/pkg/imageeditcompat/convert.go`
- `backend/internal/pkg/imageeditcompat/convert_test.go`
- `backend/internal/qqbot/chat_image_tool.go`
- `backend/internal/qqbot/chat_image_tool_integration_test.go`
- `backend/internal/qqbot/chat_image_tool_test.go`
- `backend/internal/qqbot/image_edit.go`
- `backend/internal/qqbot/image_edit_integration_test.go`
- `backend/internal/qqbot/image_edit_test.go`
- `backend/internal/qqbot/image_intent.go`
- `backend/internal/qqbot/image_intent_eval_test.go`
- `backend/internal/qqbot/image_intent_helpers_integration_test.go`
- `backend/internal/qqbot/image_intent_integration_test.go`
- `backend/internal/qqbot/image_intent_store.go`
- `backend/internal/qqbot/image_intent_test.go`
- `backend/internal/qqbot/image_output.go`
- `backend/internal/qqbot/image_output_integration_test.go`
- `backend/internal/qqbot/image_output_test.go`
- `backend/internal/qqbot/image_progress_integration_test.go`
- `backend/internal/qqbot/setup_image_integration_test.go`
- `backend/internal/service/image_intent_prefilter_test.go`
- `backend/internal/service/image_task_error_message_test.go`
- `backend/internal/service/image_usage_billing.go`
- `backend/internal/service/image_usage_billing_test.go`
- `backend/internal/service/openai_excel_bps_images.go`
- `backend/internal/service/openai_excel_bps_images_e2e_test.go`
- `backend/internal/service/openai_excel_bps_images_test.go`
- `backend/internal/service/openai_image_routing.go`
- `backend/internal/service/openai_image_routing_test.go`
- `backend/internal/service/openai_images_allowlist.go`
- `backend/internal/service/openai_images_allowlist_test.go`
- `backend/internal/service/openai_images_billing_error_test.go`
- `backend/internal/service/openai_images_form_compat_test.go`
- `backend/internal/service/pr885_images_refresh_test.go`
- `docs/OPENAI_IMAGE_ACCOUNT_ROUTING.md`
- `docs/extra-image-models.md`
- `docs/features/image-usage-billing.md`
- `docs/image-edit-form-compat.md`
- `docs/screenshots/image-usage/README.md`
- `docs/screenshots/image-usage/manifest.json`
- `frontend/src/components/account/ExtraImageModelsField.vue`
- `frontend/src/components/admin/qqbot/QQBotImageAISettings.vue`
- `frontend/src/i18n/locales/en/imageUsage.ts`
- `frontend/src/i18n/locales/zh/imageUsage.ts`
- `frontend/src/utils/extraImageModels.ts`

本轮明确复核排除的共享账号池专属路径：

- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

共用文件继续排除 QQ 生图工具注册、生成/编辑入口、专属能力与配置及额外生图计费，保留非生成逻辑；机器排除规则未放宽。

验证记录位于 `/tmp/dec02-review/`。前端专项及全部 i18n 共 18 个套件、462 项测试通过；类型检查和定向 ESLint 通过；排除规则 12 项及发布矩阵 17 项回归通过。后端全部包及 unit 测试包编译通过，服务与处理器定向回归通过；最终代码复查后再次执行编译检查。广泛后端运行测试已尝试，但 httptest/miniredis 因无法监听端口中断；这不是产品风险，也不宣称全量运行通过。

本阶段未 fetch、git add、commit、push、打标签、发布或重启服务。真实索引中的 :2/:3 保持供外层核对。

累计仍存在的产品边界：摘要认证节点不能与旧明文认证节点混跑；质量退役迁移归档并非完整遥测备份；VM 退役账号需人工迁移出口；利润配置读取失败沿用 fail-open；HTML 已生成而视觉裁判不可用时仍默认通过。这些是保留的历史兼容或策略行为，不是未解决的合并冲突。旧的“候选不处理批量任务/冻结余额”说明不适用于当前保留主上游原生批量运行时的候选。

最终补充：修复 HTTP 请求在代理/计时封装后丢失一次性请求体重放限制的问题，实际发送副本以共享的单向否决状态阻止重放；已取消请求在发送前结束。主上游安全审查详情剥离保留本项目原有错误脱敏语义。恢复被无冲突自动合并误移除的定价目录查询和 Retry-After 校验助手；审计请求构建显式传递 Gin 上下文，保留原分组、WS 身份和恢复内容隐私。Codex 统一在共享适配器支持 browser_tabs 与未知 agent 上下文名称，重复键、真实调用 ID 和页面信封校验保持；对齐原生 standalone 输入校验及新未知标签的回归预期。前端 Vite 生产构建通过，临时依赖链接已移除。Go 验证使用可用 1.27.3 与 /tmp 中临时 modfile，仓库 go.mod 的 1.27.4 要求未改动。

收尾验证：最终服务与处理器定向回归通过；再次执行后端全部包及 unit 测试包编译检查通过（backend-compile-final2.log，161 行包结果、无失败）。真实索引所有 stage 条目、HEAD 和 MERGE_HEAD 保持接手状态；无真实冲突标记，空白及最后功能排除检查通过。验证与修复仅在工作树进行，没有暂存或发布。

## 2026-12-02 主上游集中冲突复核（第 2/3 轮）

本轮继续上一轮工作树结果，没有重置文件。上一轮最终输出因 JSON summary 字符串截断而无法解析，本轮重新按完整 schema 报告。当前阶段仅解决 upstream/main=667902572f 与 HEAD=origin/main=353740c8f7 的合并；已读取三个上游提交记录、44 个冲突文件的双方索引实现、工作树融合差异，以及发布基准 23fd587350eb02645d5cac41796f837b2fb957a5 以来的累计记录。主上游增量为 46 个非合并提交，三个引用累计去重为 4954。第二上游尚有 3 个、第三上游尚有 67 个不属于主上游或 HEAD 的非合并提交，属于外层后续合并阶段，不能宣称已经合入。

在已有文本冲突融合基础上，本轮补齐三处语义修复：

- content_moderation.go：singleflight 键区分恢复内容隐私标记，防止恢复请求加入普通请求后继承未脱敏的上游错误和 Key 健康记录。保留主上游缓存优化及本项目恢复内容不落盘策略，补充并发传输边界回归。
- content_moderation.go：已选账号使用冻结策略时，关键词匹配采用同一冻结策略，不误用刚更新的全局 matcher；补充新旧关键词双向断言。
- scheduler_snapshot_service.go：简易模式分组隔离统一覆盖成功返回的 Redis、区域本地快照和数据库回退结果，补充区域快照回归；保留完整账号回读、API Key 原分组约束、利润准入及租约释放。

生图来源逐段复核：openai_images.go、openai_images_responses.go、openai_image_size_routing.go 相对当前主上游只保留本项目通用 HTTP/2 恢复、Excel 原生端点拒绝、严格分层及利润/粘性归属；handler/openai_images.go 保留 API Key 槽位和原有出站审计。admin_group_duplicate.go 保留价格深拷贝及非生图权限。QQ 保留图片引用、图片输入和视觉理解，不注册 fork 生成/编辑工具。两个 fork 的额外图片模型、BPS 图片端点、最低收费、回执账单及专属配置继续排除。主上游原生普通生图、编辑、异步单图和批量生图运行时、路由、UI、权限、队列及计费保持；7 个异步任务专属路径逐字节等于主上游，原生批量专属文件和共用接线通过机器比较。

数据库复核：354 份已发布 SQL 原文和 17 条历史 checksum 参数完整保留；候选总计 596 份 SQL，本轮 SQL 和 migrations_runner.go 未改变。同前缀不同文件按完整 filename 执行，不能重命名已发布文件；第二上游 406–412、第三上游 413–415 的既有依赖适配保持。历史批量 159–169、187、234 不改；302 的文件身份和校验和保留，新安装只增加 QQ 图片引用来源字段，已有计划表和数据不删除；404/405 的代理恢复兼容不改。没有执行数据库操作或释放冻结余额。

本轮明确复核的共享账号池专属排除路径：

- backend/migrations/255_retire_shared_account_pool.sql
- backend/migrations/retire_shared_account_pool_integration_test.go

本轮明确复核的 fork 生图二开排除路径（不含保留的主上游原生文件）：

- .github/scripts/image-header-timeout-screenshot.mjs
- .github/workflows/image-header-timeout.yml
- .github/workflows/issue765-image-scheduler.yml
- backend/internal/handler/batch_image_error_message_test.go
- backend/internal/handler/image_billing_response.go
- backend/internal/handler/image_billing_response_test.go
- backend/internal/handler/image_task_error_message_test.go
- backend/internal/handler/moderation_upstream_images_test.go
- backend/internal/pkg/imageeditcompat/convert.go
- backend/internal/pkg/imageeditcompat/convert_test.go
- backend/internal/qqbot/chat_image_tool.go
- backend/internal/qqbot/chat_image_tool_integration_test.go
- backend/internal/qqbot/chat_image_tool_test.go
- backend/internal/qqbot/image_edit.go
- backend/internal/qqbot/image_edit_integration_test.go
- backend/internal/qqbot/image_edit_test.go
- backend/internal/qqbot/image_intent.go
- backend/internal/qqbot/image_intent_eval_test.go
- backend/internal/qqbot/image_intent_helpers_integration_test.go
- backend/internal/qqbot/image_intent_integration_test.go
- backend/internal/qqbot/image_intent_store.go
- backend/internal/qqbot/image_intent_test.go
- backend/internal/qqbot/image_output.go
- backend/internal/qqbot/image_output_integration_test.go
- backend/internal/qqbot/image_output_test.go
- backend/internal/qqbot/image_progress_integration_test.go
- backend/internal/qqbot/setup_image_integration_test.go
- backend/internal/repository/batch_image_money_integration_test.go
- backend/internal/repository/batch_image_owned_money.go
- backend/internal/repository/batch_image_receipt.go
- backend/internal/repository/batch_image_receipt_integration_test.go
- backend/internal/repository/batch_image_snapshot_roundtrip_integration_test.go
- backend/internal/service/batch_image_error_message_test.go
- backend/internal/service/batch_image_legacy_receipt_test.go
- backend/internal/service/batch_image_money_precision_test.go
- backend/internal/service/image_intent_prefilter_test.go
- backend/internal/service/image_task_error_message_test.go
- backend/internal/service/image_usage_billing.go
- backend/internal/service/image_usage_billing_test.go
- backend/internal/service/openai_excel_bps_images.go
- backend/internal/service/openai_excel_bps_images_e2e_test.go
- backend/internal/service/openai_excel_bps_images_test.go
- backend/internal/service/openai_image_routing.go
- backend/internal/service/openai_image_routing_test.go
- backend/internal/service/openai_images_allowlist.go
- backend/internal/service/openai_images_allowlist_test.go
- backend/internal/service/openai_images_billing_error_test.go
- backend/internal/service/openai_images_form_compat_test.go
- backend/internal/service/pr885_images_refresh_test.go
- backend/migrations/305_batch_image_owned_money.sql
- docs/OPENAI_IMAGE_ACCOUNT_ROUTING.md
- docs/extra-image-models.md
- docs/features/image-usage-billing.md
- docs/image-edit-form-compat.md
- docs/screenshots/image-usage/README.md
- docs/screenshots/image-usage/manifest.json
- frontend/src/api/__tests__/batchImage.panel.spec.ts
- frontend/src/components/account/ExtraImageModelsField.vue
- frontend/src/components/admin/qqbot/QQBotImageAISettings.vue
- frontend/src/i18n/locales/en/imageUsage.ts
- frontend/src/i18n/locales/zh/imageUsage.ts
- frontend/src/utils/extraImageModels.ts

完整累计产品边界仍纳入报告：摘要认证不能与旧明文节点混跑；已执行旧退役迁移且没有完整备份的历史遥测无法恢复；VM 退役和旧 404/405 部分代理状态需核对归档；旧 fork 已提交任务或丢失 Redis 队列的历史任务可能不能自动结算；利润配置故障 fail-open；HTML 成功而视觉裁判失败默认通过；IPv6 高水位回滚/重叠段复用地址；支付迟到及券复用人工履约；邮箱黑名单缓存及初次读失败放行；代理 DNS 和 URL 凭证；严格票据拒绝后的费用、有限断连 usage 排水及无持久重试配额补写；QQ 迟到奖励/退款不追回；有限通知队列和凭据加密密钥持久化。旧的“所有批量任务都不再执行”不适用于当前原生批量运行时。

未 fetch、git add、commit、push、打 tag、发布或重启服务。真实索引 stages、HEAD 和 MERGE_HEAD 保持原状；临时索引仅从现有对象构造检查基准。版本保持 2026.10.23，未发布新版本。证据位于 /tmp/dec02-review-round2/；最终验证在本节追加。

本轮验证补记：前端以单 worker 分两次覆盖 18 套件、462 项全部通过，类型检查和定向 ESLint 通过；功能排除 12 项及发布辅助 19 项回归通过。Go 全树语法/本地调用参数与本轮修改 gofmt 检查通过，前一次服务层定向回归通过；区域快照补丁后的最终服务/handler/迁移集合仍在复验。标准 Vite 构建在转换 1983 模块后被资源终止，去压缩重试也未完成，不将此前阶段构建结果冒充本轮通过。未把执行环境限制列作产品风险。

收尾补记：最终区域快照补丁后的服务层定向回归通过（backend-final.log，0.416s），覆盖本轮审计隐私/冻结策略/区域隔离及连接重试、容量诊断等集合。

最终交付验证：区域快照补丁后的服务层定向测试通过；handler/仓储迁移扩展集合编译耗时后已停止，未将其报告为本轮运行通过。标准 Vite 构建未完成，前端类型检查、ESLint 和 18 套件 462 项测试最终通过；Go 语法、调用参数、gofmt、排除规则、12 项排除回归与 19 项发布辅助回归通过。完整后端/数据库集成和安全验收交外层完整验证，不把环境限制列作风险。临时依赖链接已移除，最终 JSON 已按仓库决策 schema 校验。

补充当前代码确实仍存在的配额边界：启用 UserPlatformQuotaUsageFlusher 时，管理员强制重置未过期窗口与已读取的 flush 批次交错，可能由旧快照覆盖新 usage/window；脏集回填再次失败时数据库镜像可遗漏补写，Redis 仍为权威。此为累计保留的既有行为，不是本轮新增。


## 2026-12-02 第二上游集中冲突修复（第 1/3 轮）

本阶段接手 HEAD=0b9c1ab8f8、MERGE_HEAD=overdraft/sub2api-custom=a9b59ffd0b，本项目基线 origin/main=353740c8f7，主上游 upstream/main=667902572f 已合入。读取 AGENTS.md、三个上游本地提交记录、34 个冲突文件的 :1/:2/:3 及自动合并差异；遵从本阶段要求没有 fetch 或暂存。第三上游当前引用 bb0f93d0f4 的后续增量仍由外层第三上游合并阶段处理，不把阅读记录当作已合入。

累计审查窗口从 v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5 开始。三个上游本地引用去重共 4954 个非合并提交；本阶段 HEAD 加 MERGE_HEAD 可达的累计非合并提交为 4895。累计主上游保留 Codex/WS 历史和安全审查脱敏、同账号连接重试、Gemini/Vertex/Anthropic/Antigravity、风控、调度和原生图片更新；第二上游保留质量恢复、严格分层和利润、Codex/Excel/BPS/Mihomo、普通代理池、QQ 非生图、订单/发票/充值券；第三上游此前已合入的 DeepSeek 工具/视觉输入/文件归属、多分组授权、区域签名快照、历史恢复、SLA、免费层统计、MCP OAuth、Grok 视频和 BEpusdt 等继续保留。累计风险见本节末。

### 冲突和语义修复

- 支付类型、provider 工厂、敏感字段和待支付配置保护逐字段融合，保留 BEpusdt、Stripe 子方式费率、订阅 restart/extend、充值券和 EasyPay 恢复；新增 Binance 链上 USDT 的人民币报价、网络选择、精确金额预约、回执与付款同事务确认、唯一交易防重和履约恢复。按第二上游当前行为，Binance UID 新建入口停用，保留历史订单管理和对账。
- 修复自动合并绕过实例费率：payment.QuoteInstance 为显式 USDT 渠道调用同一报价回调，保留实例费率和来源，再锁定人民币/USDT 快照；补充 payment_usdt_instance_fee_test.go 验证实例 2% 覆盖全局 9%、报价失败拒绝及配置版本。
- payment_order_lifecycle.go 同时保留内置 BEpusdt 原子取消/恢复、EasyPay 回执校验与 24 小时恢复边界，以及 USDT 取消前实时查款、发现入金后拒绝取消和付款确认前截止时间校验。维护 worker 保留 EasyPay 单独 15 秒预算，并保留 USDT 独立 15 秒轮询；180 秒 leader 租约覆盖五阶段最长 135 秒。修复接口/测试 stub、重复局部变量和重复结构字段。
- 前端保留原币种精度、Stripe 费率范围、续订选择、券人工履约入口、通用表单和账号代理配置；增加 USDT 隐藏未预约报价/链路弹窗、断线恢复及网络配置。修复 totalAmount/ml 未定义，并让公开/认证付款结果均展示链上订单原人民币金额。
- QQ 签到采用结构化 AND/OR 资格与独立计数资格，兼容迁移旧充值门槛；移除与新规则并列、保存时会被忽略的旧充值输入。保留乐观版本、分区保存、历史计数、里程碑和奖励概率。实际计费大于 USD 0.001 才计调用次数，金额/Token 统计保持原数据。
- 审计保留本项目多引擎、指定账号/路由和运行时快照，补入白名单提前返回。Live 保留 API Key/用户/分组联合租约与准确 member 迁移及审计 hooks；失败事件保留隐私剥离，补充无审查详情时服务端错误脱敏断言。账号创建、数值导出及 Key 请求生命周期保持。

### 排除和数据库兼容

本轮重新逐路径核对下面源于两个 fork 的专属文件，候选中均不存在；普通池/代理池、图片输入和视觉理解保持。混合文件 backend/internal/handler/openai_images.go、backend/internal/service/openai_images.go、backend/internal/service/openai_images_responses.go、backend/internal/service/openai_image_size_routing.go 与主上游逐段比较，只保留本项目通用并发、调度准入、账号健康、Excel 端点拒绝、HTTP2 恢复及严格分层/利润保护；fork 额外模型、图片路由、最低收费、QQ 生图和 Excel/BPS 生成端点继续排除。batch_image_public.go 逐字节回到主上游当前实现，包括请求局部分组快照修复；主上游普通生成、编辑、异步单图和批量 API/worker/接线均保留。39 个按 batch_image/useBatchImage/async_image 小写路径抽取的主上游专属文件逐字节一致，完整批量专属集合另由排除检查器校验。

发布基准 354 份 SQL 原文不变，17 条历史 checksum 兼容规则参数不变，历史批量 159–169/187/234、相关记录及冻结余额保持；没有执行数据库操作。本轮新入 7 份 SQL，Binance 371/372/374–377 无既有编号冲突；签到 378 与已有 378_qq_bot_lottery_chance_grants.sql 撞号，改为新 416_qq_bot_checkin_counting.sql，两个测试读取同步更新。没有改动已发布 SQL，新增 DDL 没有删除历史订单/回执/预约或冻结余额；376 仅移除预约组合主键以保留金额复用历史，order_id 唯一与回执唯一仍保留。此前重编号 406–415 及依赖适配保持。

明确继续排除的共享账号池专属路径：
- backend/migrations/255_retire_shared_account_pool.sql
- backend/migrations/retire_shared_account_pool_integration_test.go

明确继续排除的两个 fork 生图二开路径：
- .github/scripts/image-header-timeout-screenshot.mjs
- .github/workflows/image-header-timeout.yml
- .github/workflows/issue765-image-scheduler.yml
- backend/internal/handler/batch_image_error_message_test.go
- backend/internal/handler/image_billing_response.go
- backend/internal/handler/image_billing_response_test.go
- backend/internal/handler/image_task_error_message_test.go
- backend/internal/handler/moderation_upstream_images_test.go
- backend/internal/pkg/imageeditcompat/convert.go
- backend/internal/pkg/imageeditcompat/convert_test.go
- backend/internal/qqbot/chat_image_tool.go
- backend/internal/qqbot/chat_image_tool_integration_test.go
- backend/internal/qqbot/chat_image_tool_test.go
- backend/internal/qqbot/image_edit.go
- backend/internal/qqbot/image_edit_integration_test.go
- backend/internal/qqbot/image_edit_test.go
- backend/internal/qqbot/image_intent.go
- backend/internal/qqbot/image_intent_eval_test.go
- backend/internal/qqbot/image_intent_helpers_integration_test.go
- backend/internal/qqbot/image_intent_integration_test.go
- backend/internal/qqbot/image_intent_store.go
- backend/internal/qqbot/image_intent_test.go
- backend/internal/qqbot/image_output.go
- backend/internal/qqbot/image_output_integration_test.go
- backend/internal/qqbot/image_output_test.go
- backend/internal/qqbot/image_progress_integration_test.go
- backend/internal/qqbot/setup_image_integration_test.go
- backend/internal/repository/batch_image_money_integration_test.go
- backend/internal/repository/batch_image_owned_money.go
- backend/internal/repository/batch_image_receipt.go
- backend/internal/repository/batch_image_receipt_integration_test.go
- backend/internal/repository/batch_image_snapshot_roundtrip_integration_test.go
- backend/internal/service/batch_image_error_message_test.go
- backend/internal/service/batch_image_legacy_receipt_test.go
- backend/internal/service/batch_image_money_precision_test.go
- backend/internal/service/image_intent_prefilter_test.go
- backend/internal/service/image_task_error_message_test.go
- backend/internal/service/image_usage_billing.go
- backend/internal/service/image_usage_billing_test.go
- backend/internal/service/openai_excel_bps_images.go
- backend/internal/service/openai_excel_bps_images_e2e_test.go
- backend/internal/service/openai_excel_bps_images_test.go
- backend/internal/service/openai_image_routing.go
- backend/internal/service/openai_image_routing_test.go
- backend/internal/service/openai_images_allowlist.go
- backend/internal/service/openai_images_allowlist_test.go
- backend/internal/service/openai_images_billing_error_test.go
- backend/internal/service/openai_images_form_compat_test.go
- backend/internal/service/pr885_images_refresh_test.go
- backend/migrations/305_batch_image_owned_money.sql
- docs/OPENAI_IMAGE_ACCOUNT_ROUTING.md
- docs/extra-image-models.md
- docs/features/image-usage-billing.md
- docs/image-edit-form-compat.md
- docs/screenshots/image-usage/README.md
- docs/screenshots/image-usage/manifest.json
- frontend/src/api/__tests__/batchImage.panel.spec.ts
- frontend/src/components/account/ExtraImageModelsField.vue
- frontend/src/components/admin/qqbot/QQBotImageAISettings.vue
- frontend/src/i18n/locales/en/imageUsage.ts
- frontend/src/i18n/locales/zh/imageUsage.ts
- frontend/src/utils/extraImageModels.ts

### 验证和累计边界

前端支付/签到 26 套件 368 项通过；付款结果、智力详情及 i18n 完整性/编译/HTML 安全另 5 套件 40 项通过。类型检查通过，定向 ESLint 通过；Go 6503 文件语法通过。功能排除检查通过，upstream 辅助回归共 125 项（2 项跳过）通过。后端定向回归结果在下方收尾补记；没有把旧阶段结果冒充本轮通过。真实索引 stages 完整保持，临时索引与独立对象目录内进行冲突标记、空白及累计树检查，未执行 git add。

累计保留风险包括：API Key 摘要认证和旧槽位/outbox 读者混跑不兼容；旧 324/390/398 已删除遥测无法由后来的归档恢复；VM 353/404/405 部分出口状态需对照归档；丢失 Redis 队列的历史批量和旧 fork 供应商任务可能无法自动结算；利润快照故障 fail-open；视觉裁判失败可能默认通过；IPv6 状态回滚/重叠段可复用出口；EasyPay/充值券迟到款及 QQ 历史奖励需人工处理；邮箱黑名单缓存/首次失败放行、环境代理最终 DNS 和持有效视觉 URL 可访问边界；严格票据拒绝后上游费用、有限 usage 排水和 quota flusher 旧快照重写；有限通知队列与持久加密密钥。新增 USDT 有限金额冷却无法识别旧二维码发起的新转账，冷却后可能误归新单；独立数据库共用同一收款地址无法共享预约锁；旧 writer 不遵守新冷却，升级时需停止混跑；错额或过期/取消后到账及超过有界历史查询预算的入金需人工核对。这些具体产品边界仍须在最终报告列明。

本轮未 fetch、暂存、commit、push、打 tag、发布或重启服务；服务 VERSION 保持 2026.10.23。FORK_VERSION 是第二上游来源版本元数据，不代表本项目发布新版本。

本轮收尾验证：USDT/充值策略/实例报价/Stripe 费率/脱敏/Live/智力数字提取/审计白名单服务定向集合通过，新增付款结果币种回归通过；provider 配置/匹配纯单元通过；QQ/迁移定向集合通过；cmd/server 与中间件编译通过；支付包 go vet 通过；checksum 兼容及迁移执行模式回归通过。前端完整生产 Vite 构建通过（1997 模块），全部本阶段变更前端文件 ESLint 通过。已运行的范围不是全量后端/数据库集成验收：需要监听端口的 HTTP/miniredis 用例因沙箱 socket 限制未完成，数据库用例无专属 DSN 时跳过；外层仍须执行完整验证。这些执行限制不列入产品 risks。真实冲突标记为零、gofmt 无差异，真实 34 个冲突文件的多阶段索引逐字节保持；UU 状态留给外层临时索引验收后暂存。

## 2026-12-02 第三上游集中冲突修复（第 1/3 轮）

接手 HEAD=0b4ad07fa3，MERGE_HEAD=ranxi/production=bb0f93d0f4；origin/main=353740c8f7、upstream/main=667902572f、overdraft/sub2api-custom=a9b59ffd0b。读取本地三个上游提交记录、20 个冲突文件的双方版本和本次自动合并差异，继续此前两阶段的累计审查。累计窗口仍从已发布 v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5 开始，三个上游去重 4954 个非合并提交，不把前两阶段尚未发布的更新排除在本次报告之外。

文本及语义处理：

- OAuth 刷新候选同时支持 quality_paused 和受结构化事件约束的 OpenAI 401 恢复。请求内刷新仍拒绝非 active；后台质量暂停只续凭据，不恢复调度；401 恢复保留事件、凭据、代理 CAS，必须刷新后通过 fresh models 验证才能清除错误。集成用例增加两个选择开关的四种组合，防止其中一项覆盖另一项。
- WS 回程融合恢复标记过滤与工具名恢复、原生元数据 ETag 改写；保留接收帧时钟和写前准入回调。握手配额分支保留本项目 429 额外重试耗尽参数；完整历史换号只处理明确的凭据/配额拒绝，保留客户端断线、显式禁止重放、节点续接及区域计费限制。合并后的统一 defer 保留已构造的当前轮重放载荷，包括显式 nil 的不可重放载荷，不覆盖管理员规则重试。透传配额分支必须存在已发送的活动轮次，防止重放已完成请求；已观察的失败用量独立结算，避免覆盖此前成功轮次或计入未发送轮次。
- 错误请求列表保留本项目 upstream-detail 判定和脱敏，同时合入余额不足 hide/collapse、分页前折叠及四维分布。设置增量保留前值和校验，并接入现有 settingsLocation；保留已退役的全文功能搜索删除，不引入缺失的 featureSearch 依赖。
- 保留第二上游 Binance USDT/费率/签到及支付恢复，本次合入第三上游 BEpusdt C2C 来源、手动锁定、固定调整、报价来源隔离和非正结果阻断。新面板使用现有表单组件；本项目新功能徽标保持退役，新增测试验证匿名及不同用户的设置操作不修改历史偏好。
- 保留第三上游 AI 运维只读证据、管理员兜底策略/事件/成本确认调查、容量确认和 outbox 原子调度；保持 full admin 与观察者边界、区域拓扑拒绝、版本/余额/归属/预算检查。保留 Claude 上下文拒绝透传规则和最终错误证据、供应商钱包读成功而消费采集失败时的余额、停用探针历史失败与实时余额状态区分。

排除核对：上一节列出的 62 个 fork 生图专属路径及两个共享账号池专属路径逐个复核，候选均不存在。当前 setting_handler_update.go 冲突消除了 ExcelBPSImageMaxImages/MaxTotalMiB/StorageMiB/StorageEntries/TTLMinutes/MaxRequests 的重复接线，并合入 ErrorRequestsBalanceMode；这些字段属于视觉输入的图片转换、暂存和请求并发限制，现有定义、校验、增量更新与回读均保留，不应归类为 fork 生图配置；中英文 locales/*/index.ts 不引入 imageUsage 和重复 coupon。settingsSearch.ts 及其测试保持本项目退役状态，其 fork 生图搜索入口不复活。既有 Excel/BPS 图片输入限制与协议设置继续保留，不按旧字段名误删视觉输入。QQ 不注册生成/编辑工具。对 openai_images.go、openai_images_responses.go、openai_image_size_routing.go 和 handler/openai_images.go 逐段比较主上游，差异仍限于本项目通用并发、准入、质量、严格分层/利润、端点排除和 HTTP2 恢复；主上游普通生图/编辑、异步单图和批量任务运行时、路由、权限、队列、计费继续保留。39 个原生批量专属文件和 7 个异步任务专属文件逐字节等于主上游。

数据库：354 份已发布 SQL 原文及 17 条历史 checksum 规则参数完整保留，历史批量 159–169/187/234 及数据/冻结余额不改。本轮第三上游新增 404_ai_ops_emergency.sql 与既有 404 前缀冲突，改为未占用的 417_ai_ops_emergency.sql，文档引用同步更新；仅新增策略/事件表和索引，不修改历史文件、不执行破坏性 DDL。第二上游既有 416 与此前 406–415 依赖适配保持。没有执行数据库操作。

累计保留的具体边界沿用上节：摘要认证/槽位/outbox 升级混跑；已执行旧退役迁移的遥测和部分 VM/代理状态恢复依赖归档；Redis 队列丢失或旧 fork 已提交任务的人工结算；利润配置 fail-open、视觉裁判失败放行、IPv6 状态回滚/重叠地址复用；支付迟到、金额冷却后旧二维码付款归属及独立数据库同地址预约不互斥；邮箱黑名单缓存/初次读失败放行、出站代理最终 DNS 和视觉 URL 持有者边界；票据拒绝后的上游成本、有限断连 usage 排水、quota flusher 旧快照覆盖重置及脏集补写丢失；QQ 迟到奖励/退款不追回；有限通知队列和凭据加密密钥持久化。新增 AI 应急证据只证明配置与近期观察，实际流量仍经过实时准入；传播确认只检查调度缓存，不能证明每一节点均已更新，事件历史暂无自动保留清理。没有把执行环境或未启动的远程 CI 记为合并风险。

本轮没有 fetch、git add、commit、push、打 tag、发布或重启服务。真实索引 stages 保留，独立临时索引及对象目录在 /tmp/dec02-ranxi/，供外层验收后暂存。VERSION 保持 2026.10.23，没有发布新版本。验证结果另补记如下。

验证补记：功能排除检查和 12 项排除回归通过；发布恢复辅助 6 项通过。前端首轮 12 套件 217 项断言通过（其后缓存写入受限，复验使用禁用缓存）；最终相关 11 套件 85 项通过，完整类型检查和全部本轮前端变更 37 文件 ESLint 通过。仓储 OAuth 候选查询/应急及管理员错误设置定向单测通过，WS relay 和 BEpusdt 汇率策略单元通过。Go 全树语法、变更文件 gofmt、真实冲突标记、独立临时索引空白与索引保留检查通过。完整后端/数据库集成与全量安全验收由外层执行；未把阶段记录或环境限制当作本轮验收通过或产品风险。服务层与生产构建收尾结果在下文补记。

收尾构建：最终生产 Vite 构建通过，转换 2010 模块（3m50s）；最终完整类型检查与 37 文件 ESLint 通过。临时依赖链接已移除，未将构建产物写入仓库。

服务定向收尾：使用完整生产服务 GoFiles 加四个原始测试文件（Issue1126 历史、配额用量、AI 应急资格、Claude 上下文拒绝）运行，结果通过（command-line-arguments，0.139s）。此前大 unit 集合编译未完成，未将其报告为通过。新增四组合数据库用例保留供外层真实数据库集成验收。

累计支付文案补正：中英文 USDT 安全提示原来宣称金额永久不复用，与本次保留的有限冷却实现不符；改为明确冷却后可能复用、禁止再次支付旧二维码及异常到账需人工核对。未改变支付匹配逻辑或既有金额冷却策略。

最终交付补记：支付提示修正后，中英文完整性/消息编译/HTML 安全 3 套件 12 项及对应 ESLint 复验通过。最终临时索引累计差异为 7853 文件、1098136 行增加、55443 行删除（此补记前），空白/冲突/已发布 SQL/checksum/原生图片比较通过。服务全生产代码加四个原始测试文件定向通过；管理员大 unit 扩展集合编译未完成已停止，不声称该扩展集合通过。真实 HEAD、MERGE_HEAD 和双方索引 stages 保持，新增 417 迁移留作未暂存文件，临时依赖链接已清理；最终决策 JSON 已通过仓库 schema。

## 2026-12-02 最终三上游兼容审查（第 1/3 轮）

接手候选 `HEAD=1b7d6b17ab`，三个上游已在前阶段合并；本轮没有再次合并、fetch 或操作真实索引。复核基准为 `origin/main=353740c8f7`，主上游 `667902572f`、第二上游 `a9b59ffd0b`、第三上游 `bb0f93d0f4` 均为候选祖先。已发布累计基准仍为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`；主、第二、第三上游分别可达 499、585、4368 个非合并提交，去重为 4954 个，覆盖此前合入但尚未发布的整个窗口。候选累计涉及 7853 个文件。

### 最终归属与冲突结论

- 没有剩余文本冲突；逐文件扫描真实工作树没有冲突标记。继续保留此前各阶段对支付/签到、OAuth 质量暂停和认证恢复、WS 重放和用量、安全审查、错误分析、AI 运维权限与调度事务的融合，不用任一上游覆盖共用文件。
- 主上游普通生成、编辑、异步单图及批量生图完整保留。原生批量和异步专属集合 46 个文件逐字节等于当前主上游；完整批量专属集合及共用文件接线另外通过排除检查器验证。普通图片四个共用文件与主上游的差异限于 API Key 并发、准入、账号健康、严格分层/利润、Excel 原生生成端点拒绝和通用 HTTP2 恢复。
- 额外按生成端点及 image_generation 标识检索主上游差异，复核分组 DTO、RequestModelFields、API Key 队列、Responses 内容观测、BPS 工具适配、WS 历史、能力丢失判定、UseKeyModal 和 GroupsView。保留的是原生权限、通用安全/监控/历史或客户端配置；BPS 对不支持的 hosted 图片工具仍拒绝或回退原生链路，没有新增 fork 生成端点、队列或计费。分组批量折扣/冻结参数仅调整声明位置，定义和保存接线保持。
- 纠正上一阶段报告中的来源归类：`setting_handler_update.go` 的 `ExcelBPSImageMaxImages/MaxTotalMiB/StorageMiB/StorageEntries/TTLMinutes/MaxRequests` 是视觉输入中转限制，定义、校验、增量更新及回读完整保留；此前处理的是重复接线。该文件不列入本轮生图二开排除清单。`basispoints/images.go`、图片暂存及 `/api/bps-images/:token` 提供视觉输入，不是生成或编辑服务。
- 上一阶段列出的 62 个 fork 生图专属文件继续不存在；已退役的 `frontend/src/utils/settingsSearch.ts` 及对应测试也没有复活其中的 fork 生图入口。中英文 `locales/*/index.ts` 排除 `imageUsage` 接线，保留其余文案。最终清单区分这 64 个不存在的路径与两个仍存在的共用语言入口。主上游原生文件不列为排除路径。
- 共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go` 继续排除；全树扫描没有重新引入其页面、API、调度、计费、权限或迁移。普通账号池、代理池及供应商钱包保持。
- `302_qq_bot_image_intent.sql` 保持既有 SQL 身份和校验和；runner 的特例仅供未执行该迁移的数据库保留视觉历史来源字段，避免创建 fork 生成计划。已经执行的历史表和记录不删除。

### 数据库和保留功能

354 份已发布 SQL 原文、17 条历史 checksum 兼容规则参数复核不变，批量历史 159–169/187/234、记录及冻结余额保持。累计现有 604 份 SQL；相对 origin/main 新增的八份迁移均无编号冲突，签到采用 416、AI 应急采用 417，此前 406–415 重编号与依赖适配保持。检查新增迁移未发现删除历史批量记录或冻结余额的 DDL；没有执行数据库操作。

累计保留第二上游的质量恢复、严格分层、利润控制、Codex/Excel/BPS/Mihomo 非生图、普通代理池、QQ 非生图、订单/发票/充值券及 Binance USDT、签到资格/计数；保留第三上游的 DeepSeek 工具和文件归属、视觉输入、多分组授权、区域签名快照、SLA、免费层统计、MCP OAuth、Grok 视频、BEpusdt 与 C2C 汇率、认证恢复、安全历史重放、错误请求分析及 AI 运维。AI 运维仍限定完整管理员，观察者与限权 Key 拒绝；备用启用保留版本、余额、归属、预算、拓扑和原子 outbox 检查。支付保留实例费率、原订单报价快照、回执唯一、防重和履约恢复。

### 累计仍存的具体产品边界

以下来自整个未发布窗口，不能因本日没有再次修改相应实现而省略：

- API Key 摘要认证不能与旧明文节点混跑；旧槽位 TTL/outbox 读者混跑或回滚可提前清理租约或停止事件补偿。
- 已执行旧 324/390/398 且无完整备份的遥测不能由后续归档恢复；353 及旧 404/405 的部分 VM/代理出口状态仍需核对归档。
- 丢失 Redis 队列的历史批量或旧 fork 已提交但未终结的供应商任务可能无法自动结算，冻结余额需对账。
- 利润快照读取失败继续 fail-open；HTML 成功而视觉裁判缺失或失败可能放行未有效判定的账号。
- IPv6 分配状态回滚或重叠地址段可能复用出口，破坏账号出口隔离。
- USDT 冷却后可复用金额，旧二维码发起的新转账可能归入新订单；独立数据库共用地址不共享预约锁，旧 writer 不遵守冷却；错额、迟到和超过历史扫描预算的到账仍需人工核对。
- EasyPay/充值券迟到款可能需人工履约；QQ 已发奖励不随退款追回，日期游标之前的迟到达标不补奖，删除重建任务会重算资格。
- 邮箱黑名单跨实例有缓存传播窗口，首次读失败放行；代理最终 DNS 及有效视觉 URL 的持有者访问仍依赖出口和资源服务边界。
- 严格票据拒绝不能撤销已发生的上游费用；有限断连排水可遗漏迟到 usage；quota flusher 旧快照与管理员重置交错可覆盖新窗口，脏集回填再次失败可遗漏数据库镜像补写。
- 通知队列满载或关闭可丢通知；原凭据加密密钥丢失或跨节点不一致会使授权材料无法解密。
- AI 应急传播只核对调度缓存，不能证明全部节点已更新；配置及近期余额不代替实时请求准入，事件历史尚无自动保留清理。

本轮仅修正归属报告并补充最终审查证据，不改变运行时功能、权限或计费策略。未暂存、提交、推送、打标签、发布或重启服务；版本仍为 2026.10.23。本轮验证证据保存在 `/tmp/dec02-final-review/`，最终结果另补记。

最终验证补记：本轮功能排除检查、12 项排除回归、3 项审计输出和 19 项发布辅助回归通过；前端 10 套件 93 项及完整类型检查通过。原始迁移 runner 源码及 checksum/执行模式用例通过；支付包和 provider 定向检查、USDT 配置及精确回执匹配用例通过。未使用定向结果冒充全量后端或真实数据库升级验收。真实工作树冲突标记为零，临时索引空白检查通过，真实索引及所有引用保持；临时前端依赖链接已清除，只有本审查文档留有未暂存修改。

验证范围补充：扩大仓储 unit 集合未完成编译已主动停止，不计为通过；本轮迁移源码独立集合和上述支付/前端结果均为实际运行通过。完整后端、真实数据库空库/升级集成、安全审计和生产构建仍由外层完整验证收集结果，本轮不据此增加产品风险或阻断兼容审查。

## 2026-12-02 全量验证集中修复（第 1/3 轮）

接手候选 `6f376a6344`。已读取普通测试、unit、integration 与 golangci-lint 四份独立失败日志，前三项去重共 26 个失败测试；静态检查共 13 项。没有再次 fetch 或合并，没有操作真实索引、提交、推送、标签、发布或服务。

- 生产边界：阻止明确的 HTTP/2 peer reset 在收到响应头前重放，继续保留其它连接中断的既有单次恢复；补回模型限流的恢复时间响应头，只为容量耗尽透传合法短期提示，其它错误沿用主上游 429 提示策略和 300 秒默认上限。compact 只转换已知独立上下文或 Codex Apps 来源，不把任意 `agent` 工具名转成用户文本，保留真实调用 ID 和原始 HTTP 来源校验。
- 调度与 Redis：受主分组约束的 Gemini 请求不能转为全平台查询；无约束的 simple 模式仍按既有全平台策略执行。历史正分组快照按原分组读取，不因 simple 模式填入其它分组账号。变化的 metadata 继续采用 Redis 6 兼容 GETSET，保留 WRONGTYPE 原值、全局修订号和失败后不激活新版本的边界；快照发布前清理历史 metadata TTL，未变化载荷仍不重写。最后使用时间的独立键保持不变。
- 夹具同步：错误日志查询补入前置折叠计数；审计 IPv6 测试使用生产代理客户端的实际池参数；WS ETag 夹具补齐所认证分组的账号归属；WS 模型失败对比主上游的字符串 input 规范化；独立回合换号用例显式关闭同账号 429 重试，避免默认五次重试掩盖所测边界。配额手动重置新增的额度查询计入代理请求数；禁用可选会话头不再误要求禁用强制 Codex 身份。Gemini 4 Argon 的旧用例同步主上游现行 4/20/0.2 美元每百万 token 定价，实际计费与价格资源不改。
- lint：检查/显式处理 HTTP body 和 SQL rows 的关闭结果，调整错误文本与嵌入字段调用，删除被现有后台生命周期取代的未使用方法/字段。Binance UID 新建订单继续拒绝，删除已失去生产调用的旧报价函数；保留历史报价快照、订单、收据、防重和对账，不恢复退役的支付入口。

逐项检查与本轮修改不涉及 fork 生图或共享账号池接线；既有排除路径清单继续有效，没有新增排除路径，也没有未解决文本冲突。按当前 `upstream/main` 执行功能排除检查与 12 项规则回归通过，46 个主上游原生图片专属文件逐字节一致。354 份已发布 SQL 原文及原 runner 的 38 个 checksum 字面值全部保留；本轮未改迁移文件或 runner。主上游普通生图、编辑、异步单图和批量生成保持。

Release 工作流、归档、校验和、提交绑定及更新清单 19 项回归通过，未发现发布配置或打包元数据需要修改。版本保持 `2026.10.23`，本轮未发布新版本。原始失败用例清单及本轮验证日志保存在 `/tmp/dec02-concentrated-repair/`；定向结果不替代外层脚本的完整验证，后端收尾结果另补记。

收尾验证：完整生产服务源码配合原始定价用例通过（Argon 两个顶层用例及其全部子用例），原始调度批处理回归通过；支付 provider、QQ 与 apicompat 的 `go vet` 通过。独立上下文边界回归、Binance 历史收据匹配、迁移 checksum/执行模式回归均通过。用于缩小测试集合的临时日志夹具已移除；没有修改或跳过仓库中的测试来规避执行限制。

完整后端包测试尝试未完成编译，已停止，不计为通过；补充 provider 整包测试中的 `TestEasyPayCreatePaymentKeepsUpstreamAbsoluteAndOpaqueValues` 因 `httptest` 无法监听本地端口（`socket: operation not permitted`）退出。需要本地监听的 WS/HTTP2/代理测试及真实 Redis 的 `TestIssue582SnapshotMemberUpdate`、`TestIssue582SnapshotWriteFailureKeepsActiveAndInvalidates` 留给外层完整环境复验，未删除其断言。本地 `golangci-lint` 二进制无法解码 Go 1.27.4 标准库的导出数据，报 `export data version 5 is greater than maximum supported version 4`（`internal/cpu`/`internal/goarch` 导入），因此不声称本轮完整 lint 通过；原清单的 13 项代码问题均已修正，未通过降低 Go 版本或禁用检查绕过工具限制。


## 2026-12-03 主上游集中冲突审查（第 1/3 轮）

本轮接手 `HEAD=origin/main=6d7bdf1225`，`MERGE_HEAD=upstream/main=874e1b337a`。只修改工作树，保留真实索引的 20 个未合并文件及 `:2/:3`，不 fetch、暂存、提交、推送、打标签、发布或重启服务。累计发布基准仍为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`，不是上一次同步。结合本文件前各阶段的逐项审查，复核发布基准至当前候选的累计差异：主上游新增 36 个非合并提交；当前已合入来源（主上游当前引用、第二上游 a9b59ffd0b、第三上游 bb0f93d0f4）累计去重 4990 个非合并提交。已阅读第二上游当前 0adaa892f4 的 5 个和第三上游当前 5396110a69 的 87 个候选以外非合并提交；它们属于外层后续合并阶段，本阶段不将这些后续更新宣称为已合入。

### 本轮融合

- 保留主上游 Responses 单遍字段提取、零拷贝历史扫描、规范化会话哈希、Codex heartbeat/ExternalMessage namespace 修复。保留本项目 DeepSeek 文件归属、显式 legacy compact 转换、独立上下文校验、通知调用 ID、原始加密历史保护和明确的恢复开关；修改正文后重建字段视图。HTTP SSE 加速或私有 anchor 后选到 WS 时，从原始身份正文补取执行作用域，不使用改写后的身份。
- WS 缺失/不完整 previous_response_id 立即报错；仅允许完整可重放历史恢复，保持节点归属、无重放标记、配额恢复截止时间、严格分层与当轮费用结算。裸续接错误下发后结束本轮，释放槽位，不等待不存在的终态。上游公布的消息限额用于 HTTP bridge；原有恢复设置及 SSE 加速限额独立保留。
- WS 用户槽等待接入原有 Key 预约和用户/分组联合限额，使用有界队列、权限复验和单读者等待监控；首轮、后续轮和重试均保留本项目准入、Key 限额、计费时点和明确释放所有权。等待期间不占账号槽。没有引入共享账号池。
- Vertex 使用主上游 Antigravity 渲染、工具结果顺序、文档及签名处理。新渲染路径补上本项目计费耗尽识别：输出前错误不提交 SSE 头，允许原有失败转移；输出后只下发脱敏错误并保留终态 usage，不重放。原 Antigravity 动态流超时策略继续传入共用渲染器。
- 流式输出后的失败去重记录为主上游 `stream_failed_after_output`，仍保留本项目失败 usage、健康分类与禁止重放边界。Codex 本地目录回退保留分组白名单和账号在分组内的模型限制。代理 IP/host 查询同时保留本项目可选代理过滤和 managed IPv6 搜索；用户最后使用时间仍用索引 LATERAL 查询。保留普通账号池的请求级容量与明确临时停调规则、Anthropic auto cache_control、Antigravity 令牌过期与配额缓存隔离、提示审计中验证完整图片后剥离内联数据。

### 图片来源、排除和数据库

主上游普通生图、编辑、异步单图和批量生图保留。65 个原生图片专属文件逐字节等于当前主上游；普通图片 handler、openai_images.go、openai_images_responses.go 和 openai_image_size_routing.go 逐段差异仍限于通用 Key/账号准入、调度健康、严格分层/利润粘性、Excel 不支持的原生端点拒绝及 HTTP2 处理。图片输入、视觉理解、BPS 图片暂存、QQ 图片引用与非生图功能保留。

再次明确排除并核对不存在的 fork 生图二开路径：

- `.github/scripts/image-header-timeout-screenshot.mjs`
- `.github/workflows/image-header-timeout.yml`
- `.github/workflows/issue765-image-scheduler.yml`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/image_billing_response.go`
- `backend/internal/handler/image_billing_response_test.go`
- `backend/internal/handler/image_task_error_message_test.go`
- `backend/internal/handler/moderation_upstream_images_test.go`
- `backend/internal/pkg/imageeditcompat/convert.go`
- `backend/internal/pkg/imageeditcompat/convert_test.go`
- `backend/internal/qqbot/chat_image_tool.go`
- `backend/internal/qqbot/chat_image_tool_integration_test.go`
- `backend/internal/qqbot/chat_image_tool_test.go`
- `backend/internal/qqbot/image_edit.go`
- `backend/internal/qqbot/image_edit_integration_test.go`
- `backend/internal/qqbot/image_edit_test.go`
- `backend/internal/qqbot/image_intent.go`
- `backend/internal/qqbot/image_intent_eval_test.go`
- `backend/internal/qqbot/image_intent_helpers_integration_test.go`
- `backend/internal/qqbot/image_intent_integration_test.go`
- `backend/internal/qqbot/image_intent_store.go`
- `backend/internal/qqbot/image_intent_test.go`
- `backend/internal/qqbot/image_output.go`
- `backend/internal/qqbot/image_output_integration_test.go`
- `backend/internal/qqbot/image_output_test.go`
- `backend/internal/qqbot/image_progress_integration_test.go`
- `backend/internal/qqbot/setup_image_integration_test.go`
- `backend/internal/repository/batch_image_money_integration_test.go`
- `backend/internal/repository/batch_image_owned_money.go`
- `backend/internal/repository/batch_image_receipt.go`
- `backend/internal/repository/batch_image_receipt_integration_test.go`
- `backend/internal/repository/batch_image_snapshot_roundtrip_integration_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_legacy_receipt_test.go`
- `backend/internal/service/batch_image_money_precision_test.go`
- `backend/internal/service/image_intent_prefilter_test.go`
- `backend/internal/service/image_task_error_message_test.go`
- `backend/internal/service/image_usage_billing.go`
- `backend/internal/service/image_usage_billing_test.go`
- `backend/internal/service/openai_excel_bps_images.go`
- `backend/internal/service/openai_excel_bps_images_e2e_test.go`
- `backend/internal/service/openai_excel_bps_images_test.go`
- `backend/internal/service/openai_image_routing.go`
- `backend/internal/service/openai_image_routing_test.go`
- `backend/internal/service/openai_images_allowlist.go`
- `backend/internal/service/openai_images_allowlist_test.go`
- `backend/internal/service/openai_images_billing_error_test.go`
- `backend/internal/service/openai_images_form_compat_test.go`
- `backend/internal/service/pr885_images_refresh_test.go`
- `backend/migrations/305_batch_image_owned_money.sql`
- `docs/OPENAI_IMAGE_ACCOUNT_ROUTING.md`
- `docs/extra-image-models.md`
- `docs/features/image-usage-billing.md`
- `docs/image-edit-form-compat.md`
- `docs/screenshots/image-usage/README.md`
- `docs/screenshots/image-usage/manifest.json`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/components/account/ExtraImageModelsField.vue`
- `frontend/src/components/admin/qqbot/QQBotImageAISettings.vue`
- `frontend/src/i18n/locales/en/imageUsage.ts`
- `frontend/src/i18n/locales/zh/imageUsage.ts`
- `frontend/src/utils/extraImageModels.ts`
- `frontend/src/utils/settingsSearch.ts`
- `frontend/src/utils/__tests__/settingsSearch.spec.ts`

共用语言入口 `frontend/src/i18n/locales/en/index.ts` 和 `frontend/src/i18n/locales/zh/index.ts` 保持不接入 imageUsage。共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go` 继续不存在；普通账号池、账号代理池、供应商钱包不受此排除影响。

354 份已发布 SQL 原文及全部 38 个历史 checksum 字面值不变，本次没有新增 SQL 或修改迁移 runner。累计 406–417 的编号/依赖适配继续保留；历史批量 159–169/187/234 的文件、记录和冻结余额不变；302 的既有文件身份及兼容执行边界不变。没有执行数据库操作。

### 累计保留与剩余产品边界

继续保留第二上游质量恢复、严格分层/利润、Codex/Excel/BPS/Mihomo 非生图、普通代理池、QQ 非生图、订单/发票/充值券、Binance USDT 及签到资格；第三上游 DeepSeek 工具/文件归属、视觉输入、多分组授权、区域签名快照、SLA/免费层统计、MCP OAuth、Grok 视频、BEpusdt/C2C 汇率、认证恢复、安全历史重放、错误分析和 AI 运维。AI 运维的完整管理员权限、观察者/受限 Key 拒绝、版本/归属/余额/预算/拓扑与原子 outbox 检查均保留。

前次累计审查的具体剩余边界仍适用：摘要认证与旧明文节点、旧槽位 TTL/outbox 读者不能混跑；旧退役迁移已删除而无备份的数据无法恢复，部分 VM/出口状态依赖归档核对；Redis 队列丢失或历史供应商任务可能需冻结余额人工对账；利润快照读取失败及视觉裁判失败存在放行策略；IPv6 状态回滚/重叠地址段可能复用出口；USDT 金额冷却后复用、独立数据库同地址预约和迟到/错额到账需人工归属核对；QQ 已发奖励退款不追回、日期游标前迟到资格不补发；邮箱黑名单初读失败/缓存窗口及代理最终 DNS、视觉 URL 访问边界不变；已发生上游费用不能撤销，有限断连排水和 quota flusher 重置竞态/补写失败可能遗漏账务镜像；通知队列满载/关闭可能丢通知，凭据加密密钥丢失或跨节点不一致无法解密；AI 应急传播只确认调度缓存，事件历史尚无自动清理。未把本地工具、监听限制或远程流程状态列为产品风险。

验证记录和临时索引位于 `/tmp/dec03-primary-review/`；真实索引保持原样，由外层在完整验收后暂存。版本保持 2026.10.23，本轮没有发布新版本。

本轮回归补正：namespace 的旧 standalone 豁免必须受显式保留策略控制，并同时通过主上游重复关键字段检查，不能绕过“关闭保留”或 flatten/compact 清理。用户 LATERAL 查询统一主上游别名以匹配原始 SQL 回归，查询语义和索引路径不变。新增测试夹具全部适配本项目 GatewayCache 构造参数；保留原断言与历史输出上限参考集合，WS 审计门断言指向实际用户/分组等待入口。既有裸 SSE 错误用例的诊断种类与主上游新的 stream_failed_after_output 契约对齐，仍断言唯一记录、账号归属、请求 ID、上游状态和终态不重放。

最终验证补记：服务层最终定向集合通过（2.600s），覆盖 namespace 关闭/保留/重复字段、账号分组目录限制、Vertex 签名/文档/计费、输出后失败诊断及规范化哈希；handler 并发等待/分组限制/字段解析/输出上限集合通过（0.976s），审计门最终独立复验通过（0.148s）；用户 LATERAL/代理搜索六项仓储用例通过（0.289s），配置包全部测试通过（2.455s）。Antigravity、apicompat 与 securityaudit 定向测试分别通过（0.037s/0.050s/0.421s）。前端三个套件 115 项、完整 vue-tsc 类型检查、本次全部前端变更 ESLint 通过；12 项功能排除规则回归通过。所有记录均为当前实际运行结果；早期编译/夹具/namespace 失败已修复，不用早期失败日志冒充最终结果。没有声称全后端/真实数据库/完整部署或远程发布验证已运行，由外层执行完整验证。

最终临时索引重新核对累计差异、真实冲突标记、空白、功能排除及历史 SQL/checksum；真实索引 stages 原样保留。临时前端依赖链接已清除。最终结构化输出按仓库 decision schema 校验，包含累计风险和本轮明确排除的路径，不包含工具/网络/端口或尚未启动远程工作流等环境事项。

## 2026-12-03 第二上游集中冲突审查（第 1/3 轮）

接手 `HEAD=9e36ba00d5`（已完成本轮主上游合并）、`MERGE_HEAD=overdraft/sub2api-custom=0adaa892f4`。遵照本轮要求不 fetch、不操作真实索引、不提交或推送、不打标签或发布、不重启服务。版本仍为 `2026.10.23`；`FORK_VERSION` 仅跟踪第二上游来源。真实索引的 11 个未合并文件及 `:2/:3` 保留，文本已在工作树解决，外层用临时索引检查后暂存。

审查窗口仍为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 至候选。读取三个上游日志、双方及候选差异，结合本文件前各阶段的累计审查核对既有未发布更新；当前 HEAD 加本轮第二上游共 5003 个去重非合并提交，第二上游本轮新增 5 个提交。第三上游 `5396110a69` 在这两个来源以外仍有 87 个非合并提交，属于外层后续合并阶段，本阶段不宣称已合入。

本轮融合和语义修复：

- 渠道监测流量来源映射与本项目的自定义平台及排序、分组排序、窗口/样本时间轴、糖果探针和历史条数共存。重建统一配置扫描及 UPDATE RETURNING 字段序列，保留旧客户端省略字段的配置；显式空来源对象可清空映射。配置读改写验证版本，最终 UPDATE 保持 CAS。
- 保留第二上游来源组同平台校验、唯一归属、拒绝链/环、自引用和显示冲突；按展示组授权后汇总匿名指标，共同探针多来源命中只计一次。用户排行榜还检查来源组直接访问权限，公开配置同时剥离 group_sources、group_order、探针及管理员字段。此功能仅合并监测指标，不建立共享账号池，不改变原分组计费倍率。
- 管理页增加全站题库/顺序编辑，同时保留本项目计划、检测类型和质量运营页及原有通用组件。保留工作流原子更新、版本栅栏、逐题结果、缺失 HTML 作品续测和按轮次/题型显示；HTML/SVG 文本检测属于非生图功能，不接入图片生成 API。
- 保留分组探针的逐次预算预约、账号归属、真实流终态验证、幂等 usage/错误记录和客户费用为零；保留 USDT 零折扣优先、金额预约与冷却、Binance 内部转账按接收账号和不可变 deposit ID 生成唯一收据，以及统计精度修复。QQ 非生图帮助、活动/签到/充值资格和准确进度文字保留。
- 两份新 fork 迁移与既有 379/380 撞号，分别迁到 `418_group_probe_usage.sql` 和 `419_channel_monitor_v2_group_sources.sql`，内容保持原 DDL；没有改写已存在文件。集成测试改用新文件名，并补齐本项目原有探针、条数、时间轴和分组排序迁移及前置 groups 外键夹具；新增配置读写回归同时断言来源映射和本项目字段。版本递增夹具继续模拟真实 CAS，不放宽旧测试断言。

本轮排除位置：`backend/internal/qqbot/help.go:helpSystemItems` 合入精简帮助文字时删除第二上游重新带入的 image/生图命令项；保留 QQ 图片输入/引用和视觉理解。上一节列出的 64 个 fork 生图专属/退役入口路径再次逐项确认不存在；`frontend/src/i18n/locales/en/index.ts` 和 `frontend/src/i18n/locales/zh/index.ts` 不接入 imageUsage。共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql` 与 `backend/migrations/retire_shared_account_pool_integration_test.go` 仍不存在。普通账号池、普通代理池和供应商钱包保留。

主上游普通生图、编辑、异步单图和原生批量生图保留；65 个主上游图片专属文件逐字节相同。共用图片文件相对主上游的差异继续限于前阶段核对过的通用准入、健康/严格分层/利润粘性、Excel 原生端点拒绝及 HTTP2 恢复；本轮未修改这些文件。历史批量 159–169/187/234 SQL、全部已发布 SQL 与 checksum 兼容字面值保留，不清理历史任务、记录或冻结余额。

累计保留第二上游质量恢复、严格分层/利润、Codex/Excel/BPS/Mihomo 非生图、代理池、QQ、订单/发票/充值券/Binance USDT；第三上游既有 DeepSeek 工具与文件归属、视觉输入、多分组授权、区域快照/SLA/免费层统计、MCP OAuth、Grok 视频、BEpusdt/C2C、认证恢复、安全历史重放、错误分析和 AI 运维，及完整管理员/受限 Key/预算/归属/拓扑/outbox 边界。

累计剩余产品边界沿用上一节列出的十一项：旧认证/槽位/outbox 节点混跑，已执行旧破坏性迁移的不可逆历史缺失，旧供应商任务和冻结余额对账，利润/视觉裁判失败放行，IPv6 回滚复用出口，USDT 跨库预约/冷却复用/迟到错额归属，QQ 退款奖励及日期游标补发，黑名单缓存/出口与视觉 URL 访问边界，断连迟到 usage/quota 镜像竞态，通知丢失和密钥一致性，以及 AI 应急缓存确认与历史增长。另，新增分组探针记录在 8 秒共享期限内仅即时重试两次，数据库持续失败会只记日志，可能缺失监测/采购费用统计；不会扣客户余额或重复入账。未把运行环境或远程工作流状态计为合并风险。

验证证据位于 `/tmp/dec03-overdraft-review/`。前端功能 70 项、usage 表 129 项、i18n 12 项通过；完整 vue-tsc、所有本轮前端变更 ESLint 通过；功能排除规则及 12 项排除回归通过。仓储渠道监测/配置双向读写、迁移 checksum/执行模式回归通过；QQ 资格/奖励、USDT 收据匹配回归通过。服务层最终回归和临时索引结果在下方补记；本阶段定向回归不替代外层完整 backend unit/integration、lint、安全及构建验收。

最终验证补记：服务层最终定向 unit 集合通过（0.210s），覆盖 ChannelMonitorV2、Intelligence、GroupProbe 和 USDT；仓储渠道监测及迁移 checksum/执行模式集合通过（0.408s），路由集合通过（0.571s）。QQ 定向资格/奖励集合通过（23.031s），Binance USDT 匹配集合通过（0.060s）。完整 QQ/provider 普通包测试尝试因 httptest 本地端口不可用而未完成，不将其计为通过，保留原测试供外层验收。早期版本夹具及新增 SQL mock Close 预期失败均已修复，最终原断言通过。临时索引的增量与累计空白检查、真实冲突标记扫描、354 份已发布 SQL 原文及 38 个 checksum 保留检查通过，真实索引 stages 未变；临时前端依赖链接已清理。最终结构化输出按仓库 schema 校验，遗留产品边界按累计窗口报告；本轮没有发布新版本。


## 2026-12-04 主上游集中冲突审查（第 1/3 轮）

本轮从 `HEAD=origin/main=faa9331510`、`MERGE_HEAD=upstream/main=eb413d9b39` 接手，真实索引有 29 个未合并文件。遵照本轮授权不 fetch、不操作真实索引、不提交、不推送、不打标签、不发布、不重启服务。保留 `:2/:3`，外层可继续核对原实现。发布累计基准为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`。

读取三上游提交记录、双方及候选差异，结合本文件累计审查重新核对未发布范围。主上游本轮新增 26 个非合并提交；HEAD 加主上游累计去重 5116 个非合并提交；仅按已合入的三上游来源去重为 5108 个，不把本项目修复计入上游发布阈值。第二上游当前 `841b6af129` 相对 HEAD 尚有 3 个提交，第三上游当前 `48fb5803fb` 尚有 29 个提交，留给外层后续合并，不能宣称本阶段已经合入。HEAD 中第二/第三上游最近公共祖先分别为 `0adaa892f4`、`5396110a69`。

### 冲突融合

- 保留主上游短时容量错误的 Retry-After 识别、长等待禁止 OAuth 同号重放及下游错误中延时字段剥离；同时保留本项目统一 429 恢复截止时间、配置重试、严格分层、取消判断和逐轮 Key/用户/账号准入。HTTP 和流内的 OAuth 亲和分支均不得重新开启被长等待上限拒绝的重试；共用解析器先饱和截断超大数字，保留原有防溢出保护。额度耗尽、权限错误及显式模型冷却优先，不被容量文本覆盖。Antigravity 同时保留明确 Retry-After 和计费耗尽分类。
- 主上游模型诊断缓存保留五秒 TTL、singleflight、容量上限及失败不缓存；融合本项目分组内模型限制、主分组授权和完整冷却计数。缓存键额外包含请求的策略分组与主分组约束，防止 simple 模式共用仓储查询范围时串用权限诊断。
- 断流熔断统一为账号＋实际出口代理键。保留本项目有界备用代理链、直连授权、每一跳未发送证明、响应后禁止重放，以及实际出口健康归属；备用链及原回归全部适配新键，不能让一个账号的故障连带隔离其他账号。
- 合并 WS HTTP bridge 未解析 parent 拒绝与已绑定 API Key 首轮续接、窗口轮换清空历史、终态 response ID 记忆。合并重复的窗口标准化块，使用身份改写前的客户端 window ID，并在后续省略字段时继承当前窗口；保留 warmup、agent 恢复、加密历史和重放预算边界。独立命名派发不当成工具完成，HTTP 缺 call_id 校验仍保留。
- 余额通知按已提交扣费的 Key ID＋request ID 去重，仍使用现有有界通知 worker；模板发送和回退邮件使用同一提醒键，避免后者仍被每日去重吞掉。保留金额量化、原始费用指纹、幂等结算和 simple 模式仅 Key 限流记账。
- 经验证的普通支付回调可恢复过期订单，查单失败在一小时重试窗口内不直接置过期；原子状态条件、金额/商户/收据校验、防重及充值券事务保留。后台 EasyPay 扫描仍受固定时限且不得撤销人工取消；内置链上收款仍受其恢复窗口和资金归属校验。旧回归仅调整普通已验证回调的期限断言，保留后台与链上拒绝断言。
- Gemini 分页参数仅放行 pageSize/pageToken，保留 Key 并发与分组模型过滤。自定义 Key 创建统一错误，格式非法与碰撞同时计入失败预算，避免通过后续限流响应区分两者；保留本项目 fallback 分组校验和权限。管理页保留通用组件与移动布局、分页前用量排序；CC Switch 提供 HTTP/WS 选择，保留一次性密钥、重新验证、快速配置、Magpie 及分组能力限制。目录下载默认使用服务器维护的身份，不再固定旧浏览器版本。

### 图片来源、排除及数据库

逐段对照 `upstream/main`：本轮图片输入、mask/markup、统一 generations 编辑及 2.6 计价识别来自主上游 `547c35acf5`、`c3f1b4bc75`，完整保留。79 个原生批量、异步及意图专属文件逐字节相同；普通图片共用文件差异仅为既有 Key 并发、通用准入/健康、Excel 不支持端点拒绝和 HTTP2 已发送边界。没有引入 fork 的生图调度、计费、队列或能力开关。BPS 图片输入与视觉理解保留。

再次逐项明确排除前文列出的 64 个 fork 生图路径（含 QQ 生成/编辑、imageeditcompat、额外模型路由/账单、专属页面/文档/测试、`305_batch_image_owned_money.sql`）。共用入口 `frontend/src/i18n/locales/en/index.ts`、`frontend/src/i18n/locales/zh/index.ts` 不接入 imageUsage；`backend/internal/qqbot/help.go` 不恢复生成命令。共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go` 均继续不存在；普通账号池、代理池及供应商钱包保留。

逐字节保留基准的 354 份已发布 SQL 及 38 个历史 checksum 字面值，本轮没有 SQL 或 migration runner 修改。累计 406–419 的冲突编号调和保持；批量历史 159–169/187/234、302 兼容执行路径、历史记录与冻结余额未删除或清理。

### 累计保留及剩余边界

继续保留第二上游质量恢复、严格分层/利润、Codex/Excel/BPS/Mihomo 非生图、代理池、QQ 非生图、订单/发票/充值券/Binance USDT、签到资格、渠道监测来源聚合与自定义智商题库；保留第三上游 DeepSeek 工具/文件归属、视觉输入、多分组授权、区域签名快照、SLA/免费层统计、MCP OAuth、Grok 视频、BEpusdt/C2C、认证恢复、安全重放、错误分析及 AI 运维。完整管理员、受限 Key、原子 outbox、预算、余额、归属及拓扑约束保留。

累计仍存的具体边界：旧摘要认证/槽位/outbox 节点不能混跑；已执行旧破坏性迁移且无备份的数据无法自动恢复；丢失队列及旧供应商任务需冻结余额对账；利润快照和视觉判定失败可能放行；IPv6 状态回滚/重叠段可复用出口；USDT 金额冷却复用、跨库同地址及迟到错额需人工归属；充值券已释放并被另单使用时仍需人工核对，QQ 退款奖励不追回且游标前迟到资格不补；黑名单初读失败/传播窗口及最终 DNS/视觉 URL 边界仍在；上游既有费用不可撤销、断连迟到 usage 和 quota flusher 重置/补写竞态可能遗漏镜像；通知满队列/关闭可丢弃、密钥丢失或跨节点不一致无法解密；AI 应急只确认调度缓存且历史不自动清理；分组探针数据库持续失败可丢监测/采购成本记录，但不扣客户余额。普通已验证支付回调的过期限制已在本轮解除，不再将其列为遗留风险。

验证证据在 `/tmp/dec04-primary-review/`。功能排除检查和 12 项排除规则回归通过；临时索引检查累计/增量空白、真实标记、79 个原生专属文件及 SQL/checksum 保留通过，真实索引原样保留。前端 7 套件共 211 项相关回归全部通过（最终独立重跑 KeysView 123 项通过），完整类型检查及本轮前端变更 ESLint 通过；迁移 runner 校验和/执行模式回归与 config 包通过。后端服务及 handler/routes 的最终复验结果在收尾补记。版本仍为 2026.10.23，本轮未发布新版本。


本轮最终验证补记：服务层使用全部 1,228 个生产文件及 194 个原测试/依赖文件完成编译，最终定向集合 220 个顶层用例、含子用例 545 项通过（47.929s）；需要 COUPON_TEST_DSN 的真实 PostgreSQL 充值券集合有 17 个顶层/子用例跳过，不计为通过。覆盖重试及数值溢出、HTTP/流内容量亲和否决、分组诊断缓存、真实出口熔断、独立上下文、原生图片输入、Gemini 分页、Grok 上下文错误、通知去重和迟到支付等。Handler 使用全部 137 个生产文件与 30 个原测试/依赖文件完成编译，定向集合通过（0.213s）；路由自动目录/原生目录回归通过（0.144s）。前端 211 项相关回归、完整 vue-tsc、变更文件 ESLint、config 包和迁移 runner 回归通过。

初次扩大服务层集合在真实端口用例创建监听时被沙箱阻断；它之前通过的 605 个顶层/子用例不是全包通过证明。最终非端口集合单独重跑通过，不删除或放宽端口用例。全量后端 unit/integration、真实数据库升级、完整部署/安全审计仍由外层验证，本阶段不将这些执行环境事项列为产品风险。早期文本融合编译故障、夹具依赖、缓存时机及容量亲和失败均已修正，以上只引用最终实际结果。

最终排除/标记/空白及 SQL/checksum 检查继续使用临时索引与对象目录；真实索引的 87 条 :1/:2/:3 原样保留，临时前端依赖链接已清理。没有执行 fetch、git add、提交、推送、标签、发布或服务重启。完整结构化审查输出按仓库 schema 验证，累计剩余产品边界见上节。

## 2026-12-04 第二上游集中冲突审查（第 1/3 轮）

本阶段接手 `HEAD=62a9e3701e`、`MERGE_HEAD=overdraft/sub2api-custom=841b6af129`，真实索引有 68 个未合并路径、202 条 stages。主上游 `eb413d9b39` 已在 HEAD；项目远端基线为 `origin/main=faa9331510`。依照本轮明确授权，只修改工作树，不 fetch、不 git add、不提交、不推送、不打标签、不发布、不重启服务；真实索引与原 `:1/:2/:3` 保持不变。

审查三上游本地日志、共同祖先到双方的改动、当前自动合并及从 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起的累计窗口。本阶段合入第二上游三个非合并提交：`88d2baafc1` 的 QQ 运营、支付和帮助菜单，`d805c7d482` 的查询卡片、私有用量和成员名称，`841b6af129` 的长查询时间保留。候选历史累计 5,119 个非合并提交；与三个上游来源交集为 5,111 个，不把本项目修复算作上游发布阈值。第三上游当前引用 `48fb5803fb` 相对 HEAD 的 29 个提交尚未进入本阶段候选，交由外层后续第三上游合并，不能把它们写成已经合入。

### 本阶段冲突融合

- 68 个路径的文本冲突逐段解决。版本仍为 `2026.10.23`；`FORK_VERSION` 更新第二上游来源标记。Wire 保留本项目的认证、配额、通知、定时测试、历史查询和支付依赖，在 PaymentService 之后仅构造一次 QQ 服务，并接入充值、用量及隔离渲染器。
- 网关保留主上游和本项目已融合的 WS 等待、API Key/用户/分组逐轮准入、权限快照、Live 槽位所有权、严格分层、分组隔离、真实代理出口、流已发送边界及计费用量。采用较小的用户/分组上限计算等待队列，不用 fork 的旧签名替换持有 request ID 的预约。保留 Gemini/Antigravity 的已检查错误观察器、已提交响应的费用证据和独立断连读取策略，消除自动合并带入的重复函数及不兼容闭包。普通 simple 模式账号池不是被排除的共享账号池。
- QQ 保留新的场景推荐、教程、报错诊断、按运营商查询的状态卡片、使用记录/今日用量私发卡片、成员昵称与群名解析，以及长查询的查询时间。HTML 报表截图属于本地非生成渲染，不调用任何图片生成模型；继续使用独立 UNIX socket 渲染服务、HTML 转义、禁网及大小上限，卡片模式关闭页面脚本。
- 余额、订单、付款链接和私有用量走私发，群里只给状态提示；查询后记账失败不泄漏已读取的个人结果。私发增加与群发送相同的回复时限、防刷屏和最终配置锁/策略快照检查。用量报告在渲染后重新核对 AppID、有效用户、绑定 ID 与绑定时间，并持有配置/绑定共享锁至发送完成；在已有锁内复用授权，避免重复开启数据库事务。新增直接回归验证停用、移群、换身份和群授权变更均阻断私发。
- QQ 充值使用现有支付金额、渠道、费用、优惠和订单限制；限权令牌绑定唯一余额订单及固定到账账号，支付材料按订单加密，令牌从 URL fragment 读取，API 响应禁止缓存。保留 Stripe、Airwallex、USDT 精确金额与既有验证结算，不根据“到账金额相同”复用其它订单。
- 第二上游同时退役群聊天授权成员、充值实时抽奖次数和“我的优惠券”，与本项目已有功能/权限/测试不变量冲突。本阶段保留这些功能、群授权与治理豁免、退款后资格重算、并发抽奖和幂等结算；恢复完整回归，只适配新卡片返回类型。没有采用 `381_qq_bot_retire_lottery_recharge.sql` 的配置清除和次数重分类，不启用其对应运行时代码。新运营总览与原成长工作区、活动链接、独立模块保存、草稿和权限历史并存。
- 对自动合并后的 QQ 测试补齐实际配置读取与最终发送锁的 SQL 预期、私发/群回复次数和显式本地网络夹具。没有取消生产锁、放宽原金额/归属/权限断言，也没有把缺少数据库当作成功授权。真正无相近命令的未知输入不查询业务配置；相近命令建议仍按保存的开关过滤。

### 图片、共享账号池与数据库来源核对

再次明确排除前文完整清单的 64 个 fork 生图专属路径，包含本轮删除的 `backend/internal/qqbot/image_output.go`。共用位置 `backend/internal/qqbot/help.go:commandRegistry/helpDisabledReason`、`service.go:message`、`service_guides.go:tutorialText`、`types.go:Config`、`config_sections.go`，以及前端 `QQBotView.vue`、`QQBotSetupView.vue`、`QQGroupPolicies.vue`、`api/qqbot.ts`、配置分区及中英文文案均清除 fork 的生图入口、模型连接、配额、生成/编辑帮助和生成测试。保留 quoted-image 存储、图片附带输入及视觉理解；普通图像输入的处理进度提示不是生成入口。`frontend/src/i18n/locales/en/index.ts`、`zh/index.ts` 仍不接入 imageUsage。

逐字节核对 79 个 Wei-Shaw 原生批量、异步及意图专属文件；普通图片共用 handler/service/Responses/尺寸选路相对本阶段 HEAD 无新增修改，沿用上一阶段已逐段核对的原生 generations、编辑、mask/markup、异步单图和批量生图，以及通用准入/健康/严格分层/Excel 端点限制。没有用 fork 图片实现覆盖主上游。

共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go` 再次明确排除且保持不存在。普通账号池、账号代理池及供应商钱包继续保留。

发布基准的 354 份 SQL 原文、runner 中 38 个历史 checksum 字面值和所有已发布迁移文件名继续保留。本阶段没有新增 SQL；既有累计 406–419 编号调和保持。批量历史 159–169/187/234 和 302 兼容路径保留，没有清理任务、记录或冻结余额。

### 累计保留与剩余产品边界

第二上游累计保留质量恢复、严格分层/利润控制、Codex/Excel/BPS/Mihomo 非生图、代理池、QQ 非生图、订单/发票/充值券/Binance USDT、签到资格、渠道监测来源聚合、自定义智商题库及按轮次/题型结果。第三上游累计保留既有 DeepSeek 工具/文件归属、视觉输入、多分组授权、区域签名快照、SLA/免费层统计、MCP OAuth、Grok 视频、BEpusdt/C2C、认证恢复、安全重放、错误分析和 AI 运维；管理员、受限 Key、预算、原子 outbox、余额与拓扑边界保持。

累计具体剩余边界沿用主上游阶段：旧摘要认证/槽位/outbox 节点不能混跑；已执行历史破坏性迁移且无备份的数据不能自动恢复；丢失队列与旧供应商任务需冻结余额对账；利润快照/视觉判定失败可放行；IPv6 状态回滚或重叠段可复用出口；USDT 冷却复用、跨库同地址、迟到错额需人工归属；充值券释放后被他单使用需核对，QQ 退款奖励不追回、游标前迟到资格不补；黑名单初读失败/传播窗口、最终 DNS 与视觉 URL 边界仍在；已发生上游费用不可撤销，断连迟到 usage 与 quota flusher 重置/补写竞态可遗漏镜像；通知满队列/关闭可丢弃，密钥丢失或跨节点不一致无法解密；AI 应急只确认调度缓存且历史不自动清理；分组探针数据库持续失败可丢监测/采购费用记录，但不扣客户余额。未把环境、工具或远程流程状态算作产品风险。

验证证据保存在 `/tmp/dec04-overdraft-review/`。最终 14 个前端套件共 182 项回归、完整 vue-tsc、变更文件 ESLint、后端完整 server 构建、QQ vet、服务层定向回归、QQ 私发撤权直接回归和 QQ integration 测试二进制编译通过。服务层使用全部 1,232 个生产文件及 204 个原测试/依赖文件，验证新支付订单隔离、令牌、用量归属、严格分层和 Gemini 费用错误。QQ 另使用仅位于 `/tmp` 的 Go overlay 将本地 HTTP 测试服务器替换为内存 HTTP handler/transport，保持原断言和生产 SQL 锁，完成协议定向回归；该结果不等同于真实 socket/数据库集成验收。需要真实连接中断/hijack 的原测试保留给外层，不删除或放宽断言。最终统计和临时索引结果另行补记。本阶段未发布新版本。

最终回归补记：QQ 内存 HTTP overlay 扩大到 276 个顶层用例、含子用例 922 项，通过（19.752s）；仅两个依赖真实拨号/hijack 的 `TestRepairF1*` 未在该 overlay 中运行，原测试保持不变。服务层最终集合为 39 个顶层、含子用例 107 项，通过（0.731s）；直接私发撤权/时限与原抽奖只读用例通过（0.030s）。扩大检查发现的菜单配置读取、支付/余额私发和群提示的锁预期、保留优惠券入口的测试冲突均已修复；这些测试仍检查真实生产锁路径，没有放宽隐私断言。前端 14 套件 182 项通过；最终类型检查发现的推荐条目接口缺失及重复活动类型声明已修复，只调整类型定义，未更改运行逻辑。

累计窗口另补齐上一轮全量审查已记录、而主上游阶段摘要未展开的产品边界：模型指纹依赖既有参考集；调度缓存非 CAS 更新存在并发覆盖窗口。原生 `securityaudit/prompt_inline_data.go` 只按图片签名与尾标识别内嵌图片，伪造图片封装可隐藏 base64 文本，结构化图片本身不执行文字审计。这些既有边界仍保留在累计 risks 中，未误报为本轮修复。

累计风险范围同时包含部分历史 VM/代理出口状态需核对归档、USDT 超出扫描窗口到账的归属，以及 AI 应急不能证明所有节点已更新；结构化输出继续保留上一阶段十二条完整风险，再补充指纹/缓存和内嵌图片审计两项，避免缩写遗漏累计边界。

收尾验证：修复推荐接口后完整 vue-tsc 实际返回 0，变更文件 ESLint 无错误和警告；最终后端构建、QQ vet、integration 编译通过。临时前端依赖链接已清理。最终结构化输出按仓库完整 schema 校验；累计/增量空白和真实标记检查使用独立临时索引及对象目录，真实 202 条冲突 stages 保留，供外层核对双方实现。没有发布新版本。

## 2026-12-04 第三上游集中冲突审查（第 1/3 轮）

本阶段基于 `HEAD=48cc3b2b68`（已融合主上游 `eb413d9b39` 和第二上游 `841b6af129`），处理 `MERGE_HEAD=ranxi/production=48fb5803fb`。按明确授权仅修改临时工作树，未 fetch、git add、提交、推送、打标签、发布或重启服务；原 8 个未合并文件的 24 条 stages 保留供外层临时索引核对。

审查三上游已有引用的提交、共同祖先与双方差异、自动合并结果，以及 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 到候选的完整累计窗口。第三上游本阶段增加 29 个非合并提交；三上游累计去重 5,140 个非合并提交，加本项目修复后的候选共 5,148 个。第二上游的 QQ 卡片、私发用量、支付、运营菜单及长查询时间保留；第三上游本阶段增加以下非排除功能：

- Anthropic 显式真透传保留请求/响应原始载荷、压缩实体、未知帧和真实错误状态；旁路观察原生 usage，区分未知、部分、显式零值，检查数值溢出、缓存桶和合计一致性。
- 运维错误报表共用聚合、精确 UTC 时间窗与账号/分组/错误码/原因筛选；记录可证实的客户端 wire status，不推断历史流式状态。HTML、纯文本、SMTP 和 Resend 共用同一脱敏快照，保留管理员登录边界。
- WS 在获取连接令牌后淘汰接近上游寿命上限的未受保护连接，避免将普通新请求交给旧连接；已有活跃 turn、锚定/固定连接、强制续接归属仍受保护。
- DeepSeek 文件键预筛、OpenAI 原始客户端可移植性共用分析和影子恢复前置条件优化；转义字段、改写后的字节、文件归属、模型授权、epoch 与恢复开关检查保留。暂停调度账号的显式请求代理出口继续预热目录探测，禁止将其重新启用为推理账号。

### 本阶段冲突融合

8 个文本冲突均逐段处理。`.gitignore` 合并现有文档白名单与报表文档；新功能徽章仍遵守本项目不显示公告的现有行为。`body.go` 融合原始压缩实体保留、独立规范化视图、路由解压大小限制、已有 ingress 内存预算及释放责任，并新增真实载荷/预算边界回归。

`gateway_anthropic_passthrough.go` 将显式真透传与既有兼容传输分开。兼容实现迁至 `gateway_anthropic_compatibility.go` 时完整保留本项目的 429 预算、计费错误分类及重试标记、实际出口、协议身份复验、Claude 恢复、beta 过滤、头部变量、DeepSeek 文件归属和部分 usage。真透传走单次发送、禁重定向、禁重放及原始响应，不调用兼容重试；传入本项目有效并发，缺失或不合法计量不伪造免费成功。Gateway 源显式开关在发送前若被撤销，拒绝该次请求，不能在真透传准备后偷偷切换兼容模式。安全拒绝测试同时保留兼容模式的 safeguard 边界和真透传无重试行为。

`openai_ws_pool.go` 在同一获取循环融合取消、绑定复验、旧连接淘汰及有界 Codex 票据/握手兼容性复验。淘汰未发送的旧连接不消耗票据变更的重试预算。`openai_excel_bps_warm.go` 继续使用本项目全局开关和恢复探针投影，允许暂停账号的显式普通请求代理预热；停用账号与受全局开关禁用的旧 BPS 路径不被重新启用。扩大编译核对另发现两个既有 WS handler 测试夹具重复填写 `cfg`；只合并重复字段，保留逐轮准入和跨账号重放断言。

### 图片、共享账号池及数据库

本轮重新逐项明确排除前文完整清单的 64 个 fork 生图专属路径，全部仍不存在；共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql` 和 `backend/migrations/retire_shared_account_pool_integration_test.go` 仍不存在。QQ 生成/编辑入口、图片计费/额外模型/队列接线不恢复；共用 QQ 帮助/配置/前端分区与 imageUsage 本地化入口沿用第二上游阶段排除结果。保留普通账号池、代理池、供应商钱包、图片输入和视觉理解。

与 `upstream/main` 核对 79 个原生批量、异步单图、意图专属文件逐字节一致。本轮没有改写普通生图/编辑共用路径；累计主上游 generations、mask/markup、原生批量与异步单图和本项目通用准入/健康/严格分层继续保留。

第三上游新增的 `405_ops_error_report_metadata.sql` 与既有 `405_restore_account_multi_proxy.sql` 撞号；仅将新报表迁移改为未占用的 `420_ops_error_report_metadata.sql`，文档同步。DDL 只增加 nullable JSONB 列及说明，不回填猜测状态，不删表、历史记录、任务或冻结余额。发布基准的 354 份 SQL 原文和 runner 中 38 个历史 checksum 字面值全部保留；原有 406–419 调和和批量历史 159–169/187/234、302 兼容执行路径不变。

### 累计功能与剩余产品边界

除本轮外，继续保留第二上游质量恢复、严格分层/利润、Codex/Excel/BPS/Mihomo 非生图、代理池、QQ 非生图、订单/发票/充值券/Binance USDT、签到、渠道监测来源聚合及自定义智商题库；第三上游既有 DeepSeek 工具/文件归属、视觉输入、多分组、区域签名快照、SLA/免费层、MCP OAuth、Grok 视频、BEpusdt/C2C、认证恢复、安全重放、错误分析及 AI 运维。管理员、受限 Key、预算、原子 outbox、余额及拓扑边界保留。

前一阶段记录的十四项累计产品风险仍成立：旧摘要认证/槽位/outbox 混跑；历史破坏性迁移后的无备份数据与 VM/出口归档；遗留队列/供应商任务冻结余额对账；利润快照/视觉裁判失败放行；IPv6 状态回滚/重叠；USDT 冷却复用及迟到错额归属；充值券释放后复用及 QQ 退款/迟到奖励；黑名单初读/传播、DNS 和视觉 URL 边界；已发生上游费用、迟到 usage 与 quota flusher 镜像竞态；通知队列及密钥一致性；AI 应急只核对调度缓存和历史保留；分组探针持续数据库失败的监测/采购成本丢失；模型指纹参考集与调度缓存非 CAS；图片封装与结构化图片的文字审计盲区。

新增真透传的具体计费边界：供应商未返回完整合法原生 usage、压缩响应无法直接观察或单事件超过观察上限时，载荷仍转发，usage 不伪造成零费用成功，预留仅保留到 TTL 到期；已发生的供应商费用需要另外对账，不能由缺失计量自动推导。

验证证据在 `/tmp/dec04-ranxi-review/`，最终结果另行补记。版本仍为 `2026.10.23`，本阶段未发布新版本。

最终验证补记：服务层使用全部 1,239 个生产文件及 262 个原测试/依赖文件，86 个顶层用例、含子用例共 526 项通过（5.379s）。覆盖新增发送前撤权、原始错误不重放、暂停账号全局开关、WS 寿命、DeepSeek 文件归属/改写复查、影子恢复、兼容模式、计量完整性与双格式邮件。Handler 使用全部 138 个生产文件及 43 个原测试/依赖文件，Claude 初始安全拒绝、恢复预算、粘滞绑定等定向集合通过（10.301s）；扩大编译发现的两个重复 cfg 已修复，原断言保留。完整后端 server 构建、运维 admin 筛选、仓储错误报表及迁移 runner 回归、migrations 包通过。前端 6 套件共 56 项、完整类型检查和变更文件 ESLint 通过。请求体原始载荷、解压上限与内存预算定向回归通过。排除规则 12 项与审查输出 3 项回归通过；Go AST 语法/重复字段扫描、81 个变更 Go 文件的格式检查通过。

初次请求体扩大集合在一个本地 socket 用例受限处停止，该用例未删除或放宽；后续实际执行的非 socket 定向集合均通过。这些结果不替代外层完整后端、真实数据库空库/升级或远程发布验收。临时前端依赖链接已清除。最终排除、真实标记、累计/增量空白及结构化 schema 复核继续使用临时索引与对象目录，真实索引的 24 条冲突 stages 原样保留。版本仍为 2026.10.23，未发布新版本。

## 2026-12-04 最终三上游兼容审查（第 1/3 轮）

本阶段从干净候选 `188d9220d8` 接手，三个上游引用 `upstream/main=eb413d9b39`、`overdraft/sub2api-custom=841b6af129`、`ranxi/production=48fb5803fb` 均已在候选历史。真实索引没有未合并项；此前各阶段保留 stages 的记录是对应阶段的交付状态，不是本阶段的当前状态。本轮不操作真实索引，不 fetch、提交、推送、打标签、发布或重启服务。

累计范围仍从已发布稳定版 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起算。三上游去重后为 5,140 个非合并提交；审查接手树相对发布基准净变化 8,060 个文件、增加 1,106,965 行、删除 57,221 行，相对 `origin/main=faa9331510` 为 418 个文件。核对三上游提交记录、来源差异、前阶段冲突融合和累计产品边界，本阶段没有发现需要追加修改的生产代码或测试断言。

### 功能归属及最终接线

- 主上游普通生图、编辑、异步单图、批量生图均保留。79 个原生批量、异步及意图专属文件逐字节等于当前主上游。统一 generations 的 image/mask/markup 与空值校验来自主上游 `547c35acf5`、`c3f1b4bc75`；普通图片共用 handler/service/Responses/尺寸选路的差异保留本项目 Key 并发、通用准入/健康、HTTP2 已发送边界和严格分层/粘滞约束。
- 继续明确排除上一阶段完整清单的 64 个 fork 生图专属路径及两个共享账号池专属路径，逐项验证均不存在。共用文件排除位置仍为 QQ 的 `help.go:commandRegistry/helpDisabledReason`、`service.go`、`service_guides.go:tutorialText`、`types.go:Config`、`config_sections.go`，以及前端 `QQBotView.vue`、`QQBotSetupView.vue`、`QQGroupPolicies.vue`、`api/qqbot.ts`、配置分区及中英文文案；中英文 `locales/*/index.ts` 不接入 imageUsage。
- Excel/BPS 图片设置、附件中转及 `/api/bps-images/:token` 是视觉输入；原生 hosted 图片工具回退和不支持端点拒绝继续保留。QQ HTML 查询卡片是隔离渲染结果，私有余额、订单、付款材料与用量不回退到群聊；最终授权锁和绑定复验仍有效。普通账号池、账号代理池和供应商钱包不属于共享账号池。
- 保留第二上游新的 QQ 运营、教程、查询卡片、充值支付、私发用量和长查询时间，以及累计质量恢复、严格分层/利润、Codex/Excel/BPS/Mihomo 非生图、代理池、订单/发票/充值券/Binance USDT、签到、渠道监测来源及自定义智商题库。本项目群授权、充值抽奖和优惠券入口仍保留。
- 保留第三上游 Anthropic 真透传、运维报表与双格式邮件、WS 寿命、DeepSeek 文件预筛及请求分析，以及累计工具/视觉、多分组、区域签名快照、SLA/免费层、MCP OAuth、Grok 视频、BEpusdt/C2C、认证恢复及 AI 运维。真透传和兼容模式各自保留认证/模型策略、有效并发、计费和恢复边界；未知/非法 usage 不伪造零费用结算。

### 数据库及累计风险

再次逐字节核对发布基准的全部 354 份 SQL，38 个历史 checksum 字面值全部保留。批量历史 159–169/187/234 的迁移身份、历史表/记录和冻结余额未清理；302 的 runner 兼容执行仅为新库保留视觉来源字段，已执行数据库跳过而不删除旧表。既有迁移按完整 filename 标识执行，不因尚未发布稳定版而改名可能已经应用到数据库的历史迁移。相对本项目远端唯一新增的 `420_ops_error_report_metadata.sql` 无编号冲突，只增加 nullable JSONB 和注释；前阶段 406–419 的调和不变。

前一阶段的十五项累计风险继续成立，涵盖整个未发布窗口：旧摘要认证/槽位/outbox 节点混跑；旧破坏性迁移后无备份数据及 VM/出口归档；丢失队列/旧供应商任务的冻结余额对账；利润/视觉裁判失败放行；IPv6 回滚/重叠出口；USDT 冷却复用/跨库同地址/迟到错额及扫描窗口外到账；充值券释放后复用及 QQ 退款奖励/迟到资格；黑名单初读/传播与 DNS/视觉 URL 边界；已发生供应商费用及迟到 usage/quota 镜像竞态；通知丢失与凭据密钥一致性；AI 应急缓存确认及历史增长；分组探针持续数据库失败可丢监测/采购费用记录；模型指纹参考集及非 CAS 缓存；图片封装和结构化图片的文字审计盲区；真透传缺失/非法/不可观察 usage 无法自动结算。普通已验证支付回调的过期限制已解除，不再列作风险。运行环境与工具状态不列为产品风险。

本阶段证据位于 `/tmp/dec04-final-review/`。最终验证结果在下方补记；本轮只补充本报告，不改变生产行为、权限、账务、数据库或既有测试断言。版本仍为 `2026.10.23`，本轮未发布新版本。

最终验证补记：完整后端 server 构建通过。服务层使用全部 1,239 个生产文件及 262 个原测试/依赖文件，86 个顶层、含子用例 526 项通过（5.256s）；原生图片另使用全部生产文件及 265 个原测试/依赖文件，87 个顶层、含子用例 330 项通过（0.162s），覆盖 GPT Image 2.6 生成/编辑、统一输入、尺寸选路、严格分层与粘滞绑定、原生工具权限及计量。Handler 使用全部 138 个生产文件及 43 个原测试/依赖文件，权限复验、恢复和粘滞集合通过（10.520s）。迁移 runner checksum/事务/非事务/302 兼容、运维仓储、请求体载荷/预算、config 及提示审计的内嵌图片/恢复上下文定向回归通过。297 个变更 Go 文件 gofmt 检查通过。

前端 12 套件 136 项、国际化及 HTML 安全 3 套件 12 项、完整 vue-tsc、83 个变更文件 ESLint 和 Vite 生产构建通过。首次前端测试的结果缓存写入只读依赖目录失败，使用 `--cache=false` 原样重跑全部 12 套件后退出码为 0，未改测试或产品配置。图片扩大集合的 `TestCodexDirectImagesAccountTestAndWhitelist` 和安全扩大集合的 `TestPromptAuditProbeModelsFallbackAndResponseSafety` 在创建监听时被沙箱阻断，均未到达其断言；原测试保留，由外层执行。随后分别运行上述非 socket 定向集合通过，不将其计为完整后端或安全套件通过。

功能排除及 12 项规则回归、3 项输出回归通过。最终使用独立临时索引及对象目录验证累计/增量空白、真实冲突标记和完整 decision schema，真实索引条目保持不变。临时前端依赖链接已清除；完整本地验证和真实数据库空库/升级仍由外层执行，本轮未暂存或发布。

## 2026-12-06 第三上游冲突复核（20261206T163001Z-449686，第 1/3 轮）

基线为 `origin/main=33900cce2f`，主上游 `upstream/main=e0685ff08e`，第二上游 `overdraft/sub2api-custom=841b6af129`，第三上游 `ranxi/production=3ebc480071`。检查第三上游提交记录、三方差异、当前自动合并及发布基准 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 的累计窗口。逐段处理 106 个未合并文件中的 171 处文本冲突；语义复核覆盖共享账号池、生图接线、权限/计费、缓存投影和数据库迁移。

第三上游 230 个待审非合并提交的非排除改动继续保留：OAuth 首次登录静态代理分配与每日出口计数、QQ Connect 登录、上游声明倍率保护、QQ 关闭总开关时停止队列轮询、客户多分组导航与主题/图表、用户列表延迟采样、模型目录代理策略及错误详情脱敏。主上游 86 个提交及此前未发布累计变更继续在候选内；发布累计窗口为 5,236 个去重非合并提交。

按主上游代码重新核对路由别名：`backend/internal/server/middleware/gateway_path_index.go:isGatewayAliasRoute` 移除仅第三上游添加的根级 `/images/generations`、`/images/edits`、`/images/tasks` 别名，保留主上游 `/v1/...` 原生路径和其余通用协议别名。`frontend/src/i18n/locales/{en,zh}/console.ts` 将原生批量生图词条纳入懒加载目录；其内容与主上游全量 locale 中的批量词条映射一致。原生普通生图、编辑、异步单图及批量生图均保留。两个共享账号池退役迁移/测试仍排除；已有 fork 生图专属路径继续按上方机器清单排除，图片输入与视觉理解保留。

第三上游新增迁移与现有文件编号重叠处置：把 406–409 的 OAuth 首次代理保护、预约、每日用量、QQ provider 调和及成本扫描迁移顺延至 422–426；把 OAuth-only Fast/UltraFast 分组迁移从 406 顺延为 427。已发布迁移不改名、不删除，批量生图历史迁移、冻结余额及历史数据不变。迁移 runner 保留既有 `406_group_ultrafast_oauth_only.sql` checksum 兼容记录，并为新名称保留旧 checksum 对照。

冲突融合保留账号创建原子代理分配、持久出口校验、维护代理读取、IPv6/账号退休/票据约束、用户显示快照和自动垫付未结金额投影；分组 Fast/UltraFast 在显式档位、OAuth 范围、缓存快照和计费路径中共同生效。受限管理员接口仍不会返回债务或实时指标。历史发布累计风险继续由 decision 输出覆盖。

本轮只编辑临时工作树，真实索引的 316 条冲突 stages 保留供外层临时索引核对；未 fetch、暂存、提交、推送、打标签、发布或重启服务。版本仍为 `2026.10.23`。


## 2026-12-06 三上游最终兼容复核补记（20261206T163001Z-449686，第 1/3 轮）

当前候选 HEAD `818f1a4b86` 已包含 `upstream/main=e0685ff08e`、`overdraft/sub2api-custom=841b6af129`、`ranxi/production=3ebc480071`。本次修复只触及迁移身份/校验兼容与测试审查记录，真实 Git index 未改（本轮开始时 `git ls-files -u` 已为 0，没有可供保留的 :2/:3 stages），未执行 fetch、暂存、提交、推送、打标签、发布或服务重启。

逐源检查后，主上游 55 个异步/批量图片专属源文件与候选逐字节相同。保留普通 `/v1/images/generations`、`/v1/images/edits`、异步单图与主上游批量路由；移除第三上游仅添加到 `backend/internal/server/middleware/gateway_path_index.go` 的根级 `/images/generations`、`/images/edits`、`/images/tasks` 别名。两 fork 的 62 个生图二开专属路径仍不存在；`openai_images.go`、通用图片 handler/service 的共用改动保留用户/API key 并发、通用调度准入与健康记账、已发送 HTTP/2 错误边界，以及 OpenAI Excel OAuth 不支持端点的明确拒绝。QQ/BPS 图片输入与视觉理解保留。普通账号池/代理池不属于共享账号池；共享账号池退役专属的 `backend/migrations/255_retire_shared_account_pool.sql` 和对应 integration test 仍排除。

迁移再审发现此前遗漏的 fork-only `239_add_qq_provider_type.sql`。它与本项目 `239_*` 撞号，并会无条件重建 provider CHECK、丢弃更宽的 provider 范围。现将其原始 SQL 按字节保存在 `backend/migrations/historical/239_add_qq_provider_type.sql` 仅用于校验和/回归，不纳入根级迁移 glob；实际前向修复由 `425_reconcile_qq_provider_type.sql` 幂等扩展现存 CHECK，已存在 `qq` 时不重建，并保留未知的既有 provider。针对生产约束、预览库已执行旧迁移、空约束及额外 provider 的 PostgreSQL 测试覆盖此调和；已执行历史 239 在之后的 425 前向迁移补齐，不删除数据。

迁移 runner 同时识别迁移改名后的旧 journal 身份：421 Ollama monitor 从主上游 243 顺延，422–426 第三上游 OAuth 初始代理/QQ reconcile/成本扫描从 406–409 顺延，427 OAuth-only tier 从第三上游 406 顺延。对 239 QQ 收窄迁移及 406 OAuth-only tier 两个非等价历史文件，校验保留其旧名和 checksum 但要求对应的前向迁移已经记录，避免把旧 DDL 当成新迁移完成。修正已有 402/414 免费档位统计、242/270 平台 CHECK 与 327/331 余额预测历史映射；331 本地保留的批量图片 hold 排除版本 checksum 以候选实际文件为准。未改写发布基准 354 个 SQL、目标 607 个 SQL及 38 个历史 checksum 字面值。主上游 243 Ollama DDL 另顺延至 421，与已有 243 冲突消除。

第二上游非排除功能继续包括 QQ 运营/支付和私发用量、质量恢复与分组探针、严格分层/利润、Codex/Excel/BPS/Mihomo 非生图、普通代理池、订单/发票/充值券/Binance USDT、签到。第三上游本轮待合非排除改动包括 OAuth 首次登录持久静态代理和每日 IP 保护、QQ Connect、声明倍率保护、QQ 关闭时停止队列轮询、客户多分组导航/主题和图表、用户列表延迟采样、模型目录代理策略与错误详情脱敏；前序累计功能仍包含运维报表、Anthropic 真透传、WS 寿命、DeepSeek 文件/工具、SLA/MCP、Grok video、区域账务及恢复功能。

累计审查范围从 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 到候选 HEAD：候选包含 5,466 个去重非合并上游提交；候选相对该发布基准净变化为 8,415 个文件、增加 1,161,970 行、删除 59,638 行。它包含之前已合入但尚未发布的更新。当前候选非合并文本冲突和真实索引 unmerged stages 均为 0；真实索引在本轮修复过程中未改变。

## 2026-12-08 第三上游文本与语义冲突修复（20261208T163001Z-421526）

本轮使用已存在的本地引用：`origin/main=0e124a8ac7`、`upstream/main=fa5fcab5f0`、`overdraft/sub2api-custom=eb6d188fa4`、`ranxi/production=964880047e`。未 fetch、暂存、提交、推送、打标签、发布或重启服务。真实索引中 244 个冲突文件的 657 条 stages 保留；工作文件逐段处理 665 个文本冲突块并继续修复自动合并造成的重复声明和接口不一致。

累计范围从已发布的 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起算，三上游共有 5,823 个不同的非合并提交，包含前序已合入但未发布的更新。第三上游此次待审非合并提交为 257 个。主上游赞助者变更和第二上游 QQ 群宠、成长生效窗口、探针计量等前序合并继续保留。

### 合并行为

保留第三上游国模人民币默认价卡、逐工具和结构化工具结果缓存断点、缓存写入生命周期计量、Gemini Responses 按调用者与原账号恢复的续链、多分组平台筛选与倍率排序、Grok 5xx 可配置调度策略、流式渠道探测及完整流校验、币安 UID 收款和视频集中管理。兼容接口和移动端变更保留本项目一次性密钥、Step-up、非明文历史密钥以及供应商平台清单行为。

逐段保留本项目 API Key/用户/分组并发、发送前撤权、固定初始代理与 IPv6 约束、预留资金、订阅重取、区域账务、持久扣款、严格分层、利润门、质量暂停、影子账号和已发送不重放的约束。第三上游移除借票时涉及的本项目显式票据/网关、采集、代理和管理功能继续保留；它们不属于共享账号池交易/出租功能。原生网关和 SDK 兼容路径不因机械合并而改用原始请求生命周期提交账单。公告徽标继续遵守本项目既有隐藏行为。

### 生图与共享账号池排除

主上游普通生成、编辑、异步单图和批量生图均保留。对照主上游当前树检查专属文件及共同文件接线；`OpenAIImagesSVGOptions` 等原生 GPT Image 2.6 结构只保留一份。`handler/openai_images.go`、`service/openai_images.go`、`service/openai_images_responses.go` 继续保留既有通用并发、准入/健康、已发送 HTTP/2 保护与 Excel OAuth 不支持端点拒绝。

前文机器清单的 63 个 fork 生图专属路径继续明确排除，本轮重新清除合并带回的 `.github/scripts/image-header-timeout-screenshot.mjs` 和 `backend/internal/repository/batch_image_snapshot_roundtrip_integration_test.go`。共享账号池的 `255_retire_shared_account_pool.sql` 及对应 integration test 仍不存在；没有清理历史表、历史记录或冻结余额。

第三上游 `6085d10895` 的媒体管理按语义拆分：`frontend/src/views/admin/MediaGenerationView.vue`、`mediaInventory.ts`、对应测试、中英文 `mediaGeneration.ts` 和 `docs/media-generation.md` 只提供视频账号/分组/价卡管理；移除图片分类、图片专属创建入口和按张价卡编辑。`CreateAccountModal.vue` 仅接受 video 管理上下文，`GroupsView.vue` 仅处理 video 创建入口，`AppSidebar.vue` 使用普通图库图标且不新增批量图片接线。视频沿用既有共用权限字段，不添加 fork 图片能力。普通图片输入、视觉理解、群宠上传/本地合成和 BPS 附件继续保留。

### 数据库与支付兼容

发布基准全部 354 份 SQL 和 `origin/main` 全部 615 份 SQL 按字节保留，历史 checksum 兼容项保留，批量历史 159–169/187/234 及既有迁移执行兼容不变。

重复的第三上游 `243_ollama_cloud_channel_monitor_provider.sql` 由既有等价的 421 迁移及旧身份兼容覆盖，不再次执行。新的 `410_channel_monitor_stream_probe.sql` 顺延为 430，SQL 字节不变，runner 精确识别旧名及 checksum。新的 `410_binance_uid_payment.sql` 与现有 371 的 allocation 表结构不兼容，原始 DDL 留在 `historical/410_binance_uid_payment.sql`，新增 `431_reconcile_binance_uid_payment.sql` 建立独立的 `binance_uid_payment_allocations` 并兼容迁入预览版 reference 记录。runner 将旧 410 识别为非等价历史，仍要求执行前向调和。

旧八位 USDT 金额预约及历史订单继续从原表对账，新 UID 采用两位金额、随机备注、窗口与单库互斥，收据防重表保持共用。协议身份由冻结的币种/金额快照判定，不由备注是否存在判定；新订单缺失备注时拒绝结算，不能降级到旧协议。新建 UID 实例必须明确配置法币；旧实例仍可管理及对账，不能在未调整配置时静默切换新金额协议。原链上 USDT、退款限制、额度/优惠、原子用户锁及永久防重保留。新 UID 不开放自动退款或优惠券，不信任浏览器声称已付款；订单号必须经带认证的供应商收据验证。

### 累计风险边界

此前记录的混合版本认证/槽位/outbox、不可恢复历史数据、旧任务冻结余额、利润/视觉判定 fail-open、IPv6 状态回退、USDT 金额复用/迟到归属、充值券与 QQ 已发奖励、黑名单/DNS/视觉 URL、上游既发生成本与迟到用量、通知/密钥一致性、AI 应急缓存确认、探针 DB 故障、参考模型与非 CAS 缓存、图片文字审计盲区、真透传不可观察 usage、processing 幂等人工恢复仍覆盖整个未发布窗口。新增 UID 无备注归属只在同一数据库内排他，多站共用收款 UID 或超出查询窗口的收据仍需人工核对。收款二维码仅校验官方链接格式，不验证链接内部的 UID/固定金额与实例配置是否一致，配置不符的转账不能自动核销。版本仍为 `2026.10.23`，本轮没有发布新版本。

验证记录与临时索引位于 `/tmp/dec08-ranxi/`；最终验证结果在下方补记。

最终验证补记：后端完整 server 构建通过。服务层以全部 1,272 个生产文件和 265 个原始测试/依赖文件执行本轮 UID、国模定价与 Chat 缓存定向集合，通过（0.567s）；复用原始测试与夹具，补充了现代订单缺失备注不得降级为旧协议的回归。旧 UID 全面停用断言按本轮新协议显式启用作相应调整，旧实例禁止静默切换协议、旧款对账及禁止自动退款的约束继续保留。迁移 runner 以全部仓储生产文件和 5 个原始 runner 测试文件运行通过（0.703s）。付款协议的纯匹配/配置回归、平台目录和 Astra 配置回归通过。

前端相关 37 套件 460 项通过，随后独立密钥页/支付方式集合 129 项通过（含重叠用例）；最终视频清单 10 项通过。完整 vue-tsc、变更文件 ESLint 和 Vite 生产构建通过。后端 142 个 handler 生产文件及其单测集合编译通过；完整服务层/仓储/集成测试与实库升级验收留给外层完整验证，不将它们冒充本轮已通过。功能排除规则 12 项与集中协议运行器 4 项回归通过，193 个变更 Go 文件 gofmt 通过。临时索引核对真实冲突标记、相对 HEAD/origin/main/发布基准的空白错误与完整 decision schema；真实索引双方 stages 不变。临时前端依赖链接已清除，构建产物仅位于 `/tmp/dec08-ranxi/`。未发布新版本。

## 2026-12-08 三上游最终兼容审查补记

本次复核开始时候选为 `d1ae0cf725`，三个上游已由外层合并：主上游 `fa5fcab5f0`、第二上游 `eb6d188fa4`、第三上游 `964880047e`，项目比较基准为 `origin/main=0e124a8ac7`。此时工作树干净，真实索引没有未合并 stages；前文的 244 个冲突文件、657 条 stages 是前序修复阶段记录。本次不创建或改写真实索引，只用独立临时索引检查候选。

重新阅读三源提交记录、项目双方差异、前序修复记录及累计发布窗口。累计范围仍从已发布的 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起算，涵盖 5,823 个不同的非合并上游提交，包括前几轮已合并而尚未发布的协议、权限、账务、支付、运维与数据库更新，不仅是本日的赞助者、QQ 群宠/成长/探针及第三上游 257 个提交。

最终清理四处机械合并残留：`billing_service.go:getFallbackPricing` 删除重复 Ollama 价格匹配段，保留较早的同一段及国模精确价卡、原有家族回退与自定义覆盖；`chatcompletions_to_responses.go` 删除重复的 web_search 工具插入；`gateway_handler.go:Messages` 保留在 moderation 退出前的一次委派风控记录及先行委派计费，删除后面的重复调用和不可达计费分支；`gemini_responses_compat_service.go:ForwardAsResponses` 删除重复空账号检查，保留最早的检查、调用者/原账号归属、固定代理与权限复验。账号数据库刷新、平台切换、模型映射和价格文件重读前后的复验不是重复合并，继续保留。未修改或削弱测试断言。

按排除规则大小写一致的路径匹配范围，加上主上游异步/意图文件清单，共 80 个原生图片专属文件逐字节一致。普通生成、编辑、异步单图和批量任务路由及接线保留；三个共用图片 handler/service 文件仍只有本项目通用并发、准入/健康、已发送 HTTP/2 保护与 Excel OAuth 不支持端点拒绝等差异。63 个 fork 生图专属路径和两个共享账号池退役专属路径继续明确排除；本轮最终 decision 列出全部路径。群宠仅上传和本地合成，媒体工作区仅管理视频；普通账号/代理池、BPS 图片附件和视觉输入保留。

再次按字节核对发布基准的 354 份 SQL 与项目基准的 615 份 SQL，均未改写或删除；对应 38/111 个历史校验和值全部保留。428/429/430 仍采用顺延名称和精确旧名兼容，431 仍用独立 UID 预约表及非等价旧 410 的前向调和；不存在本次新增重号。历史批量任务迁移、校验兼容、历史数据和冻结余额均未清理，新旧币安协议、收据防重及旧订单对账继续保留。

本轮验证和最终 decision 证据写入 `/tmp/dec08-final/`。版本仍为 `2026.10.23`；未 fetch、暂存、提交、推送、打标签、发布或重启服务。前文累计的具体产品/代码/账务风险仍由最终 decision 完整列出；环境与工具限制不作为合并风险。

最终验证补记：最终工作文件的完整 backend server 构建通过；协议转换包通过；迁移 runner 及其原始校验/旧名/事务测试通过（另以全部 377 个仓储生产文件装配通过）。服务层以全部 1,272 个生产文件及 265 个原始测试/依赖文件运行 UID、国模与缓存定向集合通过；扩大到 267 个原始测试/依赖文件后，计价与 Gemini Responses 续链回归通过。Handler 以全部 142 个生产文件和 14 个原始测试/依赖文件运行 13 个委派/风控回归通过。前端 16 套件 89 项、完整 vue-tsc 均通过。原生文件比对、12 项排除规则、真实冲突标记、累计空白及完整 decision schema 检查通过；临时索引验证真实索引未变。未将定向验证或未设置实库连接的跳过项计作完整 unit/integration 或数据库升级验收；完整发布前验证由外层执行。


## 2026-12-08 候选全量验证集中修复（20261208T163001Z-421526，第 1/3 轮）

逐项读取本轮普通测试 `OB7lgL`、unit `k8j7Q7`、integration `SMuFcY`、golangci-lint `qUzx0b`、前端完整测试 `2vXpRx` 的独立日志，按共同原因集中修复：

- 三上游机械合并重复：删除重复的 Ollama 前端平台/顺序登记、白名单测试常量、用户最近使用时间集成测试和 Release 同名测试；后端平台目录保留原有 19 个平台，只修正重复的测试预期。用户历史扫描上界回归保留。
- Astra 与固定代理语义：按项目 `origin/main=0e124a8ac7` 恢复显式 SSE 目标验证、目标身份绑定和已验证票据复用，恢复设置持久化/失败保存不生效/重叠来源目标拒绝的原始回归。第三上游 `fa33acd90c` 的部分退役改动不覆盖本项目仍在用的 Astra 生命周期；内部票据池不是共享账号交易/出租功能。固定初始代理账号继续使用自己的原生会话，不进入采票或状态探针；HTTP/WS 保留绑定出口并验证代理有效性。异身份票据拒绝、全站 BPS 开关、账号票据开关、冷却、持久化和脱敏约束保留。
- 支付与价格：订单响应重新接入 `PaymentOrderUSDTDetails`，保留链上 CNY 冻结报价及其他支付子类型。新 UID 实例要求显式法币，允许未启用草稿，历史 USDT 实例继续可管理/对账；前端不把旧 USDT UID 暴露为新建订单入口，UID 与链上 USDT 都不进入订阅选择。补充缺失/非法/旧 USDT 币种拒绝与明确法币草稿回归。DeepSeek、Ollama 同名国模及 MiniMax M4 的旧测试预期对齐已审查的国内账本基线；显式供应商前缀路径继续使用独立的旧价卡，未修改生产价格或运营者覆盖逻辑。
- QQ 与权限：绑定任务预览使用与结算相同的生效窗口，新增旧任务/重建任务/生效后绑定的预览与结算回归；帮助夹具补充群宠只读查询，抽奖次数查询保留全历史充值的空时间边界和禁止结算断言。新增 7 个 Astra/群宠管理方法进入显式权限清单，不扩大观察者或受限 Key 权限。
- lint 与前端：事务清理显式忽略 Rollback 清理错误，群宠 handler 使用 method switch；复用可取消的 reload 锁、票据资格/测试夹具，删除无调用的重复辅助函数和未使用的报价字段。i18n mock 补齐 locale；新合入的公告测试遵守项目已退役 NEW 徽标约定，保留原已读偏好和实际控件。
- Release、归档与元数据：去除两组被 Python 同名方法静默覆盖的重复定义，仍保留提交版本必须匹配标签、明确手工重发例外、完整/简化矩阵、归档可执行位、校验和、来源提交绑定、更新清单镜像 digest 和 dry-run 禁止发布的全部验证。19 项 release-tools 回归通过，发布脚本语法检查通过；本轮不改版本、不创建标签、不发布。

本轮没有新增生图实现或修改图片专属文件。再次逐字节核对主上游 80 个原生图片专属文件，全部一致；普通生成、编辑、异步单图及原生批量功能保留。前文完整的 fork 生图与共享账号池排除清单继续有效，群宠只保留上传输入和本地合成。`check-upstream-exclusions.py --primary upstream/main` 通过。

项目基线的 615 份 SQL、已发布 `v2026.10.23` 的 354 份 SQL 全部逐字节保留；对应 111/38 个历史 checksum 字面值全部保留。428/429/430 的精确旧名兼容和 431 UID 前向调和不变；没有修改迁移、删除历史数据或冻结余额。

已通过前端相关 8 套件 266 项、完整 vue-tsc、变更文件 ESLint、QQ 帮助/抽奖只读/绑定生效窗口回归及管理路由权限覆盖回归。验证日志和 SQL/图片核对报告位于 `/tmp/sub2api-*-final.log`、`/tmp/sub2api-migration-preservation.json`；最终后端结果在下方补记。

本轮真实索引没有未合并 stages，变更文件没有真实冲突标记，`git diff --check` 通过。仅修改工作树，未 fetch、commit、push、打标签、发布、重启服务或访问密钥；完整验证交由外层重新执行。

扩大验证补记：修复原先被重复声明遮住的 `TestIssue1232AdminTestUsesSelectedGrantAndFinalFence` 构造器接线，代理仓储与网关共用同一个 Config；仓储完整 integration 测试二进制编译通过。支付 handler 的 `TestPublicOrderResultPreservesChainCNYAndStripeSubtype`、`TestGetMyOrdersIncludesOnlyOwnedUSDTDeposits` 回归通过。

扩大服务层回归发现 `GetMethodLimits` 对已过滤掉全部实例的方式仍返回默认 CNY/无限额项，导致旧 UID 被重新暴露。现对空实例集合直接跳过，保持与可用方式列表一致；UID 筛选复用既有配置兼容读取和币种规范化，明确法币的历史密文配置仍可读取，缺币种、旧 USDT（含小写）和非法币种不冒充新协议。新增明文/旧密文只读回归，不改写历史配置；未放宽新建 UID、退款、订单快照或收据防重规则。

最终验证补记：服务层扩大 unit 集合通过（1.049s），覆盖全部原服务层失败组，以及明确法币 UID 草稿、旧实例不可用于新单、明文/历史密文只读、币种一致性与可用方式回归。仓储 integration 编译通过，支付 handler 原失败回归通过（0.232s），QQ 帮助/抽奖只读/绑定生效窗口集合通过（0.073s）；前端 8 套件 266 项、完整 vue-tsc、变更文件 ESLint、Release 工具 19 项、发布脚本语法、gofmt、功能排除与 diff 检查均通过。

验证限制明确保留：`TestUnknownCommandSuggestionsRespectSavedSwitches`、`TestRegionalRoutingSurvivesAstraWrapper` 及额外选入的 `TestPR612DelayedHeadersFailoverToNextAccount` 在沙箱报 `httptest: failed to listen on a port: listen tcp6 [::1]:0: socket: operation not permitted`；沙箱外执行申请返回 `Rejected("approval request failed")`。没有改写监听测试、关闭生产保护或使用替代传输绕过限制。原 `TestPR612StaleReaderDisableControlsNextHTTPRequest`、`TestPR612RuntimeDisableRebuildsPoolAndPreservesActiveStream` 的测试内原生 transport 解包已按项目基线恢复，实际 HTTP 行为仍由外层验证。`TestGrowthRulesExcludeHistoryOnUpgradeAndRecreation` 因 `QQBOT_TEST_DSN is required` 被跳过，不冒充实库升级验收；对应绑定窗口的预览/结算单测已通过。完整 golangci-lint、安全、构建及全量 unit/integration 仍交外层重新执行，不把定向回归或编译通过冒充全量通过。本轮未发布新版本，原因是本轮仅授权候选工作树修复。


## 2026-12-08 候选全量验证集中修复（20261208T163001Z-421526，第 2/3 轮）

完整读取五项失败的独立日志：普通测试 `6sGXID`、unit `gnQQqK`、integration `9XmOcX`、golangci-lint `ju9MKe` 和前端完整测试 `rhr4Vd`，按以下共同原因集中修复：

- 普通、unit、integration 共用的固定初始代理探针断言残留：沿用上轮明确保留的固定代理原生会话保护，固定账号应在代理查询和网络发送前返回 unsupported，不为探针采票；覆盖可用/不可用代理及 ignoreBPS。普通账号仍验证持久绑定出口、两发请求、原票续接和新票降级判据，代理不可用时仍禁止直连回退。
- `TestUSDTCNYRounding` 揭示生产币种错误：链上 USDT 的输入和渠道限额恢复 CNY，实际成交币种仍由换算后的冻结订单快照明确保存为 USDT；不改历史订单、报价、到账额或收据归属。现有方式列表回归增加 CNY 币种及 10/100 限额断言。
- `TestOAuthDegradationReplacesDisjointModelSelection` 的旧交集暂停断言与当前“配置列表替换白名单”的实现不符；验证精确 identity whitelist、旧模型不可用、初始选择和 compact 别名清理、原生调度及重复评估。修复该测试把 settings 配置误当降级审计状态解码的问题，改读账号实际持久化的 action，不改变生产降级策略或手工恢复权限。
- `TestIssue1232AdminTestUsesSelectedGrantAndFinalFence` 的夹具在连接记录及合成授权密文中显式设置 Codex 公开 client_id，模拟完成授权后的状态；保留 UUID/账号/授权类型/subject 绑定及 selected T1、固定出口、401、禁用、撤权、版本变更发送前拒绝的全部原断言；生产客户端身份校验不放宽。
- `TestUIDCheckoutInstancesPreserveExplicitFiatConfigCompatibility` 保留真实旧密文读取回归，仅在刻意生成历史夹具的 Encrypt 调用处解释并抑制 SA1019，不关闭项目 lint 规则或删除历史兼容路径。
- MCP OAuth 下拉菜单的完整套件偶发失败来自固定 50 ms 等待不足以完成 jsdom 离场动画。局部 stub 动画并删除定时等待，继续使用真实 Select/Teleport、唯一面板断言和原权限/Step-up/重定向安全用例，不修改产品 UI。

Release 工作流、完整/简化归档、可执行位、校验和、标签与源码版本绑定和更新清单共 19 项回归通过，发布恢复 6 项通过，镜像发布脚本语法通过，本轮无需修改发布配置、打包或元数据。MCP OAuth 授权页 24 项及变更文件 ESLint 通过。后端定向验证及编译结果在下方补记，完整验证由外层重新执行。

使用已有本地引用复核：主上游 80 个图片专属文件逐字节一致，普通生成、编辑、异步单图和原生批量生图保留；前文 63 个 fork 生图及两个共享账号池排除路径均不存在，排除检查通过。本轮无新增排除路径或未解决文本冲突。项目基线 615 份 SQL、稳定发布 v2026.10.23 的 354 份 SQL 逐字节保留，各自 111/38 个历史 checksum 全部保留。核对报告在 `/tmp/sub2api-round2-preservation.json`。

仅修改工作树，未 fetch、commit、push、打标签、发布、重启服务或访问密钥。版本仍为 2026.10.23；本轮未发布新版本，原因是本轮仅授权候选工作树修复。

本轮最终验证补记：完整服务层包在 unit 标签下编译后，原失败组及固定代理、CNY 限额、明确法币 UID/旧密文兼容、USDT 自动报价冻结和 QQ 订单币种回归共 82 项（含子用例）通过，无跳过，运行耗时 0.342s，JSON 日志位于 `/tmp/sub2api-round2-service-final.jsonl`。仓储完整 integration 测试二进制在最终夹具修改后再次编译通过；`TestOAuthDegradationReplacesDisjointModelSelection` 和 `TestIssue1232AdminTestUsesSelectedGrantAndFinalFence` 的真实 PostgreSQL/Redis 执行交由外层全量复验，不把编译通过计作实库通过。完整 vue-tsc、MCP OAuth 24 项及其 ESLint、Release 工具 19 项、发布恢复 6 项和发布脚本语法通过。原 lint 唯一 SA1019 已在其历史密文夹具调用处处理，完整 golangci-lint 和全量安全/构建/普通/unit/integration 由外层执行。gofmt、真实冲突标记、空白和索引未暂存检查通过。

## 2026-12-09 第三上游集中冲突修复（20261209T163001Z-2737469，第 1/3 轮）

按本轮授权只使用已有本地引用：`upstream/main=87d122ded6`、`overdraft/sub2api-custom=eb6d188fa4`、`ranxi/production=779e1e85b7`，项目比较基准为 `origin/main`。阅读三源记录、冲突双方 stages、自动合并区域和此前未发布审查；累计窗口继续从稳定发布 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起算，覆盖三源 5,858 个不同的非合并提交。第二上游没有新增提交，保留既有 QQ 群宠图片上传/本地合成、成长生效窗口、探针计量和非生图运营功能。第三上游新增兼容供应商网关分派、普通账号池权重、4K 视频价格优先级、usage 可选统计共用预算、币安代理/数字 UID/收据缓存回收、OKX UID 及代理商分组定价和消费分润。普通账号池权重不属于共享账号出租/交易池。

逐段解决 31 个文本冲突文件和自动合并的语义问题。支付 DTO 同时保留链上 USDT、币安 UID 和 OKX UID；保留链上冻结报价、旧币安无备注协议对账、退款/优惠券限制、提前 pending 容量检查及事务内复核。币安数字 UID 解析采用新类型，旧订单备注兼容条件继续保留；敏感代理不回传且失败不直连。OKX 对账加入既有单实例领导锁和可取消生命周期，避免重复币安扫描。充值返佣只转余额，代理消费分润采用独立幂等账本和线下结算，不恢复停用提现入口。保留项目 BaseButton、导航开关、FallbackGroupID、细粒度权限和已退役 NEW 徽标约定。

网关保留完整项目鉴权/并发、分组回退、发送前权限复验、严格分层、利润门及已发送不重放保护；兼容供应商平台仍使用项目统一平台目录。代理商报价按请求/WS turn 冻结，最终鉴权刷新保留本 turn 报价；分组回退在上游发送前读取目标分组报价，读取失败拒绝转发，不沿用主分组报价。异步用量深拷贝代理报价并从最终用量快照恢复价格上下文；采购成本与客户扣费/代理分润分离。

两个新增迁移原名 `411_okx_uid_payment.sql`、`412_agent_group_reseller.sql` 与已有历史编号冲突，顺延为 `432_okx_uid_payment.sql`、`433_agent_group_reseller.sql`。DDL 内容保持来源原字节，runner 绑定精确原名、文件 SHA256 和 journal TrimSpace SHA256，只有等价已执行历史可替代本次执行。发布基准的 354 份 SQL、项目基准的 620 份 SQL 均逐字节保留；38/119 个历史校验和值均保留。既有批量生图迁移、兼容记录、历史任务及冻结余额没有清理。431 币安独立预约表的前向调和继续保留。

以主上游当前树逐段复核图片来源：92 个按大小写兼容清单匹配的批量/异步/意图图片专属文件逐字节一致，普通生成、编辑、异步单图及原生批量接线保留。清理 `backend/internal/service/agent_billing.go`、其测试及 `backend/internal/handler/model_plaza_handler.go` 自动合并带回的 fork 图片最低收费字段，保留其中非生图代理价格、视频倍率及普通客户计费。前文列出的 fork 图片二开与共享账号池路径本轮继续明确排除；共用图片处理器仅保留本项目通用准入/并发/健康与已发送保护，视觉输入、QQ 图片上传及本地合成继续可用。

累计风险继续覆盖前文整个未发布窗口：混合版本认证/槽位/outbox、不可恢复历史迁移、遗留任务冻结余额、利润/视觉 fail-open、IPv6 回退、链上/UID 迟到归属、充值券与 QQ 已发奖励、黑名单/DNS/视觉 URL、迟到用量和镜像、通知/密钥、AI 应急缓存确认、探针数据库故障、参考模型与非 CAS 缓存、图片文字审计、真透传 usage 和 processing 幂等人工恢复。新增 OKX 无备注付款也只在同一数据库内分配唯一金额，多站共用 UID 或窗口外付款须人工核对；凭据缓存上限和金额占用窗口影响可用性但不会放宽归属验证。

验证证据保存在 `/tmp/dec09-ranxi/`。使用独立临时 index 和 objects 验证真实冲突标记及相对 HEAD、origin/main、发布基准的空白；真实索引双方 stages 保留不变。版本仍为 `2026.10.23`；未发布新版本，因为本轮只授权审查与工作树修复。未 fetch、git add、提交、推送、打标签或重启服务。完整外层发布前验证不由定向测试代替。

本轮验证补记：前端 17 套件 210 项、完整 vue-tsc、全部本轮变更前端文件 ESLint、Vite 生产构建通过；后端完整 server 构建、WS 最终鉴权保留当轮报价回归、管理权限/兼容供应商路由回归、迁移 runner 原始校验/事务/旧名回归通过。服务层使用全部 1,280 个生产文件及 276 个原始测试/依赖文件验证代理倍率、采购隔离、分组回退报价、空报价清除、报价快照、币安与 OKX 协议；实库 DSN 缺失项明确跳过，不冒充数据库执行通过。币安收据缓存回收/并发及协议匹配定向集合通过。功能排除规则 12 项与主上游比对通过。完整包测试的监听限制或编译资源限制不计入产品风险；原始测试和生产保护均未削弱。临时 frontend/node_modules 依赖链接已清除，构建产物只在 /tmp。最终修复版本的服务层复验和构建记录以 /tmp/dec09-ranxi/ 对应日志为准。


## 2026-12-09 最终三上游兼容审查（20261209T163001Z-2737469，第 1/3 轮）

本轮接手 `HEAD=93eb8fbe8a`，三个已有本地引用 `upstream/main=87d122ded6`、`overdraft/sub2api-custom=eb6d188fa4`、`ranxi/production=779e1e85b7` 均为候选祖先；`origin/main=4649c1ca86` 为项目比较基准。真实索引接手时已无未合并 stages，不能将前一阶段“93 条双方 stages 保留”的描述当作当前状态。本轮不操作真实索引，不重新合并、不 fetch。

累计窗口仍从已发布稳定版本 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起算，三源去重为 5,858 个非合并提交。接手候选相对该发布树净变化为 8,576 个文件、增加 1,186,100 行、删除 69,807 行；此次审查记录的新增行单独计入最终工作树。已读取本轮三个来源记录、双方差异、合并结果及前序累计审查，来源日志和重新核对证据保存在 `/tmp/dec09-final/`。

逐段复核新代理商链路的入口鉴权、请求/WS turn 报价冻结、回退目标组重报价、异步深拷贝、最终授权刷新、客户扣费/采购成本隔离、幂等消费分润和线下结算；复核币安与 OKX 的实例修改锁、未就绪付款信息隐藏、固定法币报价、金额预约、时间窗口、收据防重、领导锁及可取消生命周期。优惠券限制和链上 CNY 输入/USDT 成交快照均保留。此前已修复的 31 个文本冲突及迁移、网关、支付语义冲突没有复现，不使用任一上游整文件覆盖。

第二上游没有本日新增提交，累计 QQ 成长生效窗口、群宠上传与本地合成、探针用量、严格分层/利润、Codex/Excel/BPS/Mihomo、充值券/发票/签到/运营功能继续保留。第三上游的普通账号池权重、兼容供应商分派、4K 视频定价、usage 共用查询预算、数字 UID/代理/缓存回收、OKX UID 与代理商分组定价继续保留；累计真透传、WS、DeepSeek 工具/文件、多分组、区域签名/SLA、MCP OAuth、BEpusdt/C2C 和运维恢复更新同样在审查范围内。

重新按字节检查主上游 92 个批量/异步/意图图片专属文件，全部一致。另扫描 74 个原生图片及视觉界面相关文件；生产差异仅为三个共用图片处理器内的本项目并发/准入、健康统计、Excel 不支持端点拒绝及 HTTP2 已发送保护，以及原生尺寸选择器/图片上传组件使用本项目通用 FormInput/BaseButton。其余测试差异为构造器/准入依赖、缓存计量和通用重试保护的适配，未削弱原生生成/编辑/异步/批量行为。前文完整的 63 个 fork 生图专属路径和两个共享账号池专属路径再次确认不存在；前文列出的共用代码段排除仍有效，包括 QQ 生成命令/配置、媒体工作区图片入口、图片最低收费及专属账单字段。BPS 视觉输入、群宠上传与本地合成、普通账号和代理池保持。

发布树全部 354 份 SQL 和项目基线全部 620 份 SQL 逐字节保持，各自 38/119 个历史 checksum 字面值完整保留。新增 432/433 无同号文件，DDL 与第三上游 411/412 原文及精确旧名/双 checksum 绑定保持；431 的非等价币安 UID 前向调和不变。历史批量 159–169/187/234 和已执行的旧 QQ 图片迁移身份/兼容记录继续保留，未删除表、记录、任务或冻结余额。

本轮没有发现新的运行时冲突，仅补充此最终审查记录。累计剩余风险仍以整个未发布窗口的具体代码/数据边界报告：混跑协议、历史不可恢复数据、旧任务冻结余额、利润/视觉判定失败放行、IPv6 地址复用、迟到付款与跨库归属、QQ 既发奖励、黑名单/DNS/视觉 URL、迟到用量及镜像竞态、通知/密钥、AI 应急缓存确认、探针 DB 故障、模型参考集/非 CAS 缓存、图片文字审计、真透传 usage、processing 幂等人工恢复，以及币安二维码内容未核验和 OKX 凭据缓存容量。没有把工具、端口、工作流或实库配置限制列作合并风险。

本轮新增验证：服务层使用全部 1,280 个生产文件及 282 个原始测试/依赖文件，相关 159 项（含子用例）通过，9 项实库用例因 DSN 缺失跳过；迁移 runner 原生产源码及原始校验/执行模式/旧名测试 749 项通过；完整 handler 包中用量查询及 WS 回退报价 12 项、路由 3 项、收据匹配/缓存 13 项通过。此前最终源码清单 166 个文件与当前候选全部一致，前一阶段前端 17 套件 210 项、完整 vue-tsc/ESLint/生产构建及后端完整构建证据仍对应此候选。全量 unit/integration、实库空库与升级、安全和发布前验收由外层运行，不以定向通过代替。

WS 逐轮性能准入的监听回归在沙箱拒绝创建端口；沙箱外申请被自动审批拒绝，未修改原测试或生产保护。仅在本工作树补记审查，未暂存、提交、推送、打标签、发布或重启服务。版本仍为 `2026.10.23`；本轮没有发布新版本，因为授权范围仅为候选审查与工作树修复。


## 2026-12-09 候选全量验证集中修复（20261209T163001Z-2737469，第 1/3 轮）

读取本轮完整失败清单及独立 unit 日志 `20261209T163001Z-2737469-check-_.log.km5QK4`，全部失败归为一项：`TestPaymentConfigKeepsLegacyUIDManageableButNotAvailable` 在 SQLite 单线程配置管理夹具中执行新增的 PostgreSQL 实例事务锁，报 `SQL logic error: no such function: hashtextextended (1)`。本轮仅为该用例增加事务驱动适配：精确匹配币安实例锁语句并记录锁定 ID，断言公共更新入口确实请求了目标实例锁；其他 SQL、事务提交/回滚及原有旧配置保留、限额和不可用于新单的断言继续执行。未修改生产锁、管理入口、权限、计费或调度；真实并发仍由既有 `TestBinancePostgresInstanceMutationFences` 验证。

Release 工作流、完整/简化归档、可执行位、校验和、源码版本绑定及更新清单 19 项回归、发布恢复 6 项回归和镜像脚本语法通过，无需修改发布配置或元数据。功能排除规则 12 项及 `check-upstream-exclusions.py --primary upstream/main` 通过。已有本地引用逐字节复核主上游 92 个图片专属文件全部一致；前文 63 个 fork 生图专属路径和两个共享账号池专属路径均不存在。发布基准 354 份 SQL、项目基准 620 份 SQL 及各自 38/119 个历史 checksum 全部保留；没有新排除路径或未解决冲突。核对报告位于 `/tmp/dec09-unit-repair-preservation.json`。

本轮仅修改工作树，不 fetch、暂存、提交、推送、打标签、发布、重启服务或访问密钥。版本仍为 `2026.10.23`；本轮未发布新版本，因为授权范围仅为候选集中修复。后端定向复验结果下方补记，完整验证交由外层脚本重新执行。

最终复验：使用项目要求的 Go 1.27.4 编译完整 service unit 测试包，运行原失败用例及 `TestCreateProviderInstanceRejectsIncompleteBinanceUID`、`TestCreateProviderInstanceAllowsExplicitFiatBinanceUIDDraft` 三项定向回归全部通过（0.179s，无跳过）；日志为 `/tmp/dec09-unit-repair-focused.log`。未将三项定向通过计作完整 unit/integration 通过。最终 gofmt、`git diff --check`、真实冲突标记及未暂存索引检查通过，仅有该测试文件与本修复记录两处工作树变更。


## 2026-12-10 主上游文本与语义冲突修复（20261210T163001Z-558712，第 1/3 轮）

本轮仅修改临时工作树，按明确授权不 fetch、暂存、提交、推送、打标签、发布或重启服务。接手 `HEAD=origin/main=0ecc092695`，正在合并 `upstream/main=741c287a78`；已有第二、第三上游引用分别为 `overdraft/sub2api-custom=eef892202b`、`ranxi/production=50f9fcd884`。三源相对项目与发布基准的非合并提交日志、双方差异及来源核对保存于 `/tmp/dec10-primary/`。使用当前三源引用、候选可达性和稳定发布 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 重新去重，累计涵盖 5,850 个非合并上游提交；不把仍在第二上游的 5 个、第三上游的 32 个后续非合并提交当作本轮已合入功能。本阶段只解决主上游合并，另外两源的后续合并仍由外层流程执行。

主上游新增 `98e6ae4a33` 的 5h/7d 自动用重置卡触发窗口选择，以及 `150f8af16f` 的调度、状态机和配置校验加固。逐段解决七个冲突文件：`service/openai_gateway_scheduling.go`、`service/openai_quota_auto_reset.go`、`service/openai_quota_auto_reset_config.go`（均在 `backend/internal/` 下）、`frontend/src/components/account/EditAccountModal.vue`、其 `__tests__/EditAccountModal.spec.ts`、中英文 `admin/accounts.ts`。共用语言文件保留全部项目键，仅加入三个窗口选择键，避免把大段格式差异误作功能替换。

独立禁用标记和原有“0 表示忽略窗口”同时生效：后台消费与调度均要求窗口未禁用且阈值大于零。原有双零配置仍然不消耗卡片；忽略的窗口继续遵守普通自动暂停规则，有另一窗口的可用卡不能绕过暂停。管理界面保留 FormInput、零阈值往返和采购成本/探针罚金/旧账号保护；只校验勾选窗口的草稿，允许禁用窗口保留有效旧阈值。切离 OpenAI OAuth 母账号时前后端剥离自动用卡配置和服务运行态，管理员不能回写旧运行态。两种禁用标记进入调度缓存投影。

保留主上游查询期间取消、失败冷却、checked_at 不虚假刷新、resetting/success 不被查询结果抹除及原卡/周期指纹保护。在幂等认领回调内补回最终账号/总开关/窗口/调度状态复验，防止写入 resetting 或认领期间的管理员变更被忽略；取消时幂等记录可重试，保留原卡指纹，不兑换、不切卡，不给已切离 OAuth 的账号恢复运行态。增加存储等待后取消和旧零阈值/新禁用标记交互回归。

累计非排除功能继续保留：第二上游的质量恢复、严格分层/利润门、Codex/Excel/BPS/Mihomo、普通账号/代理池、充值券/发票/签到、QQ 成长生效窗口、群宠图片上传与本地合成及探针计量；第三上游的真透传、WS 生命周期、DeepSeek 工具/文件归属、多分组/区域签名与账务、SLA/免费层、MCP OAuth、Grok 视频、BEpusdt/C2C、兼容供应商分派、普通池权重、4K 视频定价、usage 查询预算、币安数字 UID/代理/缓存回收、OKX UID、代理商分组定价与幂等消费分润。保留项目 API Key/用户并发、细粒度权限、发送前复验、严格回退、已发送请求不重放及采购成本与客户扣费隔离。

按当前主上游重新核对，92 个批量/异步/意图图片专属文件逐字节一致；扫描 149 个图片/视觉路径及共用处理器差异。普通生图、编辑、异步单图、主上游原生批量及其路由/计费/队列保持。共用 `handler/openai_images.go`、`service/openai_images.go`、`service/openai_images_responses.go` 仅保留项目通用并发/准入、健康统计、Excel 不支持端点拒绝及 HTTP2 已发送保护；`service/openai_image_size_routing.go` 保留严格分层与粘性绑定通用适配。图片输入、视觉理解、QQ 上传与本地合成继续可用，不引入 fork 生成请求或图片最低收费接线。

本轮再次明确排除的 63 个 fork 生图专属路径（均不存在；不是删除历史迁移）：

- `.github/scripts/image-header-timeout-screenshot.mjs`
- `backend/internal/handler/batch_image_error_message_test.go`
- `backend/internal/handler/image_billing_response.go`
- `backend/internal/handler/image_billing_response_test.go`
- `backend/internal/handler/image_task_error_message_test.go`
- `backend/internal/handler/moderation_upstream_images_test.go`
- `backend/internal/pkg/imageeditcompat/convert.go`
- `backend/internal/pkg/imageeditcompat/convert_test.go`
- `backend/internal/qqbot/chat_image_tool.go`
- `backend/internal/qqbot/chat_image_tool_integration_test.go`
- `backend/internal/qqbot/chat_image_tool_test.go`
- `backend/internal/qqbot/image_edit.go`
- `backend/internal/qqbot/image_edit_integration_test.go`
- `backend/internal/qqbot/image_edit_test.go`
- `backend/internal/qqbot/image_intent.go`
- `backend/internal/qqbot/image_intent_eval_test.go`
- `backend/internal/qqbot/image_intent_helpers_integration_test.go`
- `backend/internal/qqbot/image_intent_integration_test.go`
- `backend/internal/qqbot/image_intent_store.go`
- `backend/internal/qqbot/image_intent_test.go`
- `backend/internal/qqbot/image_output.go`
- `backend/internal/qqbot/image_output_integration_test.go`
- `backend/internal/qqbot/image_output_test.go`
- `backend/internal/qqbot/image_progress_integration_test.go`
- `backend/internal/qqbot/setup_image_integration_test.go`
- `backend/internal/repository/batch_image_money_integration_test.go`
- `backend/internal/repository/batch_image_owned_money.go`
- `backend/internal/repository/batch_image_receipt.go`
- `backend/internal/repository/batch_image_receipt_integration_test.go`
- `backend/internal/repository/batch_image_snapshot_roundtrip_integration_test.go`
- `backend/internal/service/batch_image_error_message_test.go`
- `backend/internal/service/batch_image_legacy_receipt_test.go`
- `backend/internal/service/batch_image_money_precision_test.go`
- `backend/internal/service/image_intent_prefilter_test.go`
- `backend/internal/service/image_task_error_message_test.go`
- `backend/internal/service/image_usage_billing.go`
- `backend/internal/service/image_usage_billing_test.go`
- `backend/internal/service/openai_excel_bps_images.go`
- `backend/internal/service/openai_excel_bps_images_e2e_test.go`
- `backend/internal/service/openai_excel_bps_images_test.go`
- `backend/internal/service/openai_image_routing.go`
- `backend/internal/service/openai_image_routing_test.go`
- `backend/internal/service/openai_images_allowlist.go`
- `backend/internal/service/openai_images_allowlist_test.go`
- `backend/internal/service/openai_images_billing_error_test.go`
- `backend/internal/service/openai_images_form_compat_test.go`
- `backend/internal/service/pr885_images_refresh_test.go`
- `backend/migrations/305_batch_image_owned_money.sql`
- `docs/OPENAI_IMAGE_ACCOUNT_ROUTING.md`
- `docs/extra-image-models.md`
- `docs/features/image-usage-billing.md`
- `docs/formal-verification/BatchImageHoldLifecycle.tla`
- `docs/formal-verification/BatchImageHoldLifecycle_Buggy.cfg`
- `docs/formal-verification/BatchImageHoldLifecycle_Fixed.cfg`
- `docs/image-edit-form-compat.md`
- `docs/screenshots/image-usage/README.md`
- `docs/screenshots/image-usage/manifest.json`
- `frontend/src/api/__tests__/batchImage.panel.spec.ts`
- `frontend/src/components/account/ExtraImageModelsField.vue`
- `frontend/src/components/admin/qqbot/QQBotImageAISettings.vue`
- `frontend/src/i18n/locales/en/imageUsage.ts`
- `frontend/src/i18n/locales/zh/imageUsage.ts`
- `frontend/src/utils/extraImageModels.ts`

本轮再次明确排除的共享账号池专属路径：

- `backend/migrations/255_retire_shared_account_pool.sql`
- `backend/migrations/retire_shared_account_pool_integration_test.go`

共用代码的既有排除继续有效：`backend/internal/qqbot/help.go:commandRegistry/helpDisabledReason`、`pet_adoption.go:reservePetPreview/PreviewPet`、`backend/internal/handler/qq_bot_pets_handler.go:GroupPet`、`frontend/src/api/qqbot.ts`、`QQGroupPetSettings.vue`、中英文 `qqbot.ts`、`docs/qq-bot.md` 不恢复模型生图命令/Key/额度/配置；`agent_billing.go`、`agent_billing_test.go`、`model_plaza_handler.go` 不恢复图片最低收费扩展。非生图的运营、群宠、代理报价、视频倍率与账务行为保持。

稳定发布全部 354 份 SQL、当前 origin/main 全部 622 份 SQL 均逐字节保留；对应 38/123 个历史 checksum 全部保留。没有新增或改号迁移，不引入重复编号/冲突 DDL；此前 428/429、430/431、432/433 的前向调和、精确旧名和双 checksum 兼容不变。批量历史 159–169/187/234 及 runner 兼容逻辑不变，不删除历史表、数据、任务或冻结余额。

累计剩余产品边界继续覆盖整个未发布窗口：新旧节点认证/槽位/outbox 混跑；旧破坏性迁移不可恢复数据及 VM/代理出口归档；旧队列任务冻结余额对账；利润/视觉判定 fail-open；IPv6 状态回退复用；链上/UID 金额复用、跨库共用收款地址或 UID 及迟到收据归属；充值券复用后迟到付款和 QQ 已发奖励不追回；黑名单传播/DNS/视觉 URL；迟到 usage、quota flusher 与镜像竞态；通知/密钥一致性；AI 应急确认只覆盖调度缓存及历史增长；探针持续 DB 故障丢记录；模型参考集/非 CAS 缓存；图片文字审计盲区；真透传不可观察 usage；processing 幂等异常退出后的人工恢复；币安二维码内部内容未核验；OKX 128 组历史凭据缓存上限。具体风险沿用前文记录，不将工具或执行环境限制计为产品风险。

验证：账号编辑完整套件及三项 i18n 检查共 261 项通过；自动用卡单独 14 项、完整 vue-tsc 通过；变更前端文件 ESLint、排除规则 12 项、审计输出 3 项通过。Go 回归尚未执行：现有 Go 1.27.4 在沙箱中报告标准库不存在，沙箱外执行申请被自动审批拒绝（approval request failed）；不把它计为产品风险或运行通过。新增后端用例保留给外层全量验证；原测试未删减，生产校验未关闭。完整 unit/integration、安全、构建及实库验收由外层执行，定向通过不代替全量通过。

真实索引及全部 :2/:3 保留。使用独立临时索引/对象目录核对候选冲突标记、空白与累计差异；版本仍为 `2026.10.23`，本轮没有发布新版本，原因是仅授权工作树审查与修复。


## 2026-12-10 第二上游最终冲突调和（20261210T163001Z-558712，第 3/3 轮）

沿用本轮已获取的引用，未 fetch：主上游 `741c287a78`、第二上游 `eef892202b`、第三上游 `50f9fcd884`。逐段继续审查前两轮工作树，不覆盖真实索引及 :2/:3。合并范围为当前 overdraft 阶段；第三上游相对当前 HEAD 的 32 个后续非合并提交尚待外层第三阶段处理，不冒充已合入功能。三个来源自稳定发布 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起共有 5,887 个去重非合并提交；当前阶段包含其中 5,855 个，报告继续覆盖此前全部未发布窗口。

已解决剩余文本标记及语义冲突：wire 保留本项目完整权威认证、调度、支付/抽奖和管理依赖，仅接入用户标签 handler；版本保持 `2026.10.23`。用户标签、成员管理、个人优先/标签最低价与稳定 tag ID 规则、标签来源展示及仅可绑定分组的价格查询合入。用户身份来源、观察组、安全审计和已有权限字段共存。标签修改不改写正在结算的请求：GroupPrice 随 request-local API Key 冻结、显式深拷贝并进入 queued usage，主/兜底分组和 invalid-request 兜底保留同一请求价格。无效请求换组会重新捕获该分组代理报价，再做资格检查与余额预留；不沿用旧组代理条款。WS 保留逐轮权限、账号资格、并发槽位、等待后复验与利润门，标签冻结价进入本轮授权快照。

用量仓储统一 73 个 INSERT 参数：列、类型、直接占位符、CTE、批写、Valuer 和 SELECT/Scan 的字段顺序一致，同时保留 queue_timing、平台、客户成本、采购成本、SLA 与 quality_usage。视频独立倍率与原有请求时长归一化共存，MiniMax H3 特殊预留使用冻结分组价格。主上游图片费用及倍率仍走原生实现，图片日志不引入 fork 的专属价格来源扩展。前端保留密钥并发、固定连接返回目标、日期范围、刷新版本隔离、标签草稿丢弃确认和个人倍率，修复自动合并造成的重复 matchTriggerWidth 声明与属性。

QQ 保留图片上传、解码重编码限制、本地衣物合成、喂食、训练、合作口令、聊天、群/机器人/环境隔离和去重；合入非生图的 DisablePet 群策略，并在最终发送的配置锁内复验；素材发送沿用本项目富媒体上传与文本 Markdown 路径。移除仍残留的 fork 模型编辑 worker pet_interaction、模型编辑调用、默认生成专属素材、形象生成/确认草稿 API、对应 UI/文案/测试，以及新引入的 outfit/portrait_draft 专属迁移。未删除任何本项目已发布的迁移、历史群宠或批量任务数据。排除仅为 fork 生图图文链路新增的 markdown_image.go 和 client.go 接线；恢复本项目发送分支后，该新增素材路径位于互斥的 img 条件内，实际不可达，不将未接通的代码冒充保留功能。

迁移只新增非生图 `435_user_tags.sql` 与 `436_usage_group_price.sql`。前者从 fork 385 顺延并保留精确旧名/checksum 兼容；后者从 386 顺延，以非等价前向迁移幂等增加 usage_logs.group_price，明确不添加 batch_image_jobs.group_price。384/387 及前两轮临时顺延的 434/437 属于本项目未发布的 fork 生图专属 DDL，均排除，已有数据库中的历史数据不删除。发布基准 354 份 SQL、origin/main 622 份 SQL 逐字节保留，对应 38/123 个历史 checksum 无缺失；批量历史 159–169/187/234 和既有兼容表保持。

主上游 44 个 batch_image/image_task/image_intent 专属 Go/SQL 文件逐字节一致；排除脚本按当前 upstream/main 通过。普通生成、编辑、异步单图、原生批量以及视觉输入继续保留。前文 63 个 fork 生图专属路径和两个共享账号池专属路径再次确认排除；本轮新增/恢复/逐段排除的位置如下（共用文件仅排除生图部分）：
- `backend/internal/qqbot/pet_interaction.go`
- `backend/internal/qqbot/markdown_image.go`
- `backend/internal/qqbot/client.go`
- `backend/internal/qqbot/pet_tuanzi.jpg`
- `backend/internal/qqbot/group_pet.go`
- `backend/internal/qqbot/group_pet_test.go`
- `backend/internal/qqbot/group_pet_integration_test.go`
- `backend/internal/qqbot/pet_adoption.go`
- `backend/internal/qqbot/pet_portrait.go`
- `backend/internal/handler/qq_bot_pets_handler.go`
- `backend/internal/qqbot/help.go`
- `backend/internal/repository/batch_image_repo.go`
- `backend/internal/repository/batch_image_repo_integration_test.go`
- `backend/internal/service/batch_image.go`
- `backend/internal/service/batch_image_processor_test.go`
- `backend/internal/service/batch_image_public.go`
- `backend/internal/service/batch_image_public_test.go`
- `backend/internal/service/batch_image_settlement.go`
- `backend/internal/service/batch_image_settlement_test.go`
- `backend/internal/service/gateway_usage_billing.go`
- `backend/internal/service/openai_gateway_usage.go`
- `backend/internal/service/user_tag_price_test.go`
- `backend/migrations/384_qq_bot_pet_looks.sql`
- `backend/migrations/386_usage_group_price.sql`
- `backend/migrations/387_qq_bot_pet_portrait_draft.sql`
- `backend/migrations/434_qq_bot_pet_looks.sql`
- `backend/migrations/436_usage_group_price.sql`
- `backend/migrations/437_qq_bot_pet_portrait_draft.sql`
- `frontend/src/api/qqbot.ts`
- `frontend/src/api/__tests__/qqbot.spec.ts`
- `frontend/src/components/admin/qqbot/QQGroupPetSettings.vue`
- `frontend/src/components/admin/qqbot/__tests__/QQGroupPetSettings.spec.ts`
- `frontend/src/i18n/locales/en/qqbot.ts`
- `frontend/src/i18n/locales/zh/qqbot.ts`
- `docs/qq-bot.md`

累计非排除行为继续保留：第二上游质量恢复、严格分层/利润门、Codex/Excel/BPS/Mihomo、普通账号/代理池、充值券/发票/签到、QQ 成长窗口、运营与探针计量；第三上游此前已合入的真透传、WS 生命周期、DeepSeek 工具与文件归属、多分组/区域签名账务、SLA/免费层、MCP OAuth、Grok 视频、BEpusdt/C2C、兼容供应商分派、普通池权重、4K 视频定价、usage 查询预算、Binance/OKX UID 与代理报价/幂等分润。当前第三上游新增的通道可用性排序、错误率保护、余额恢复、UID 说明等 32 个后续提交只做来源审查，后续阶段应按相同排除规则合并。

累计具体剩余风险沿用上一主上游审查末段记录，当前标签和 QQ 冲突调和未声称消除这些边界：新旧认证/槽位/outbox 混跑；旧破坏性迁移不可恢复数据、VM/代理出口归档；历史批量冻结余额对账；利润/视觉判定失败放行与图片文字审计盲区；IPv6 状态回退复用、黑名单传播/DNS/视觉 URL；链上或 UID 金额复用、共用收款身份及迟到付款归属；充值券迟到付款及 QQ 已发奖励不追回；迟到 usage、quota flusher/镜像竞态及真透传不可观察 usage；通知/密钥一致性；AI 应急只确认缓存及历史增长；持续 DB 故障丢探针记录；模型参考集/非 CAS 缓存；processing 幂等异常退出需人工恢复；Binance 二维码内容未核验与 OKX 128 组凭据缓存上限。执行环境限制不计为产品风险。

验证记录位于 `/tmp/dec10-overdraft-final/`：受影响前端 20 套件 249 项通过；模态框修复后再跑 4 套件 19 项通过；完整 vue-tsc 通过。Go AST 解析全部 7,401 文件并核对构造器参数，补齐一处本项目集成测试遗漏的 pricing 依赖；SQL 73 参数列序核对、临时索引真实冲突标记和空白检查通过。完整全量 unit/integration、安全与构建验收仍由外层执行，定向通过不冒充全量通过。

本轮仅修改当前临时工作树；没有 git add、提交、推送、tag、发布或重启服务。真实索引及 131 个冲突 stage 保留给外层暂存；临时索引/对象仅在 /tmp。未发布新版本，原因是授权仅为冲突审查和修复。

最终复验补记：service unit 完整测试包编译并运行标签冻结计价、兜底与扣费及 MiniMax H3 定向用例通过；仓储的迁移/checksum、用量列序/写入回归和 QQ 图片输入/本地群宠用例通过；handler/admin 的身份兼容、标签参数与权限回归通过。最后移除不可达素材分支、增加群宠发送复验后，QQ 定向复验及完整 cmd/server 生产构建通过（默认优化，GOFLAGS=-p=2，二进制仅在 /tmp）。QQ 管理/配置/继承恢复等 22 套件 165 项及 locale/HTML 安全 4 套件 14 项通过，新增 DisablePet 前端 API、默认值、开关、恢复与中英文文案完整接入；最终完整 vue-tsc 通过。


## 2026-12-10 最终三上游兼容审查（20261210T163001Z-558712，第 1/3 轮）

继续审查已完成三源合并的候选 `7e50ee87aa`，使用现有引用 `upstream/main=741c287a78`、`overdraft/sub2api-custom=eef892202b`、`ranxi/production=50f9fcd884`。稳定发布累计基准仍为 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5`：5,887 个去重非合并上游提交均已可达，不再有此前第二阶段尚未合入的 32 个 ranxi 提交。前述累计功能与风险记录继续适用。

逐段对照当前主上游和三源提交后，移除第三阶段重新引入的 fork 生图二开：`backend/internal/handler/openai_images.go` 的 `OpenAIImagesModelError`、`billingResponse`、专属流内拒绝/调度结算；`backend/internal/service/openai_images.go` 的 API-key 图片流拒绝/无成图失败扩展；`backend/internal/service/openai_images_responses.go` 的额外机器码/事件兼容；`backend/internal/handler/openai_images_safety_test.go` 新增的 fork 流内拒绝计费套件。保留主上游原有图片安全记录与测试、本项目构造器适配，以及共用文件中的 Key/用户并发、通用准入/健康、HTTP2 已发送保护和 Excel OAuth 非支持端点拒绝。44 个主上游 batch_image/image_task/image_intent 专属 Go/SQL 文件逐字节一致，普通生成、编辑、异步单图和原生批量继续保留。

前文列出的 63 个生图专属路径和 QQ 生成/编辑/形象草稿链路、384/387/434/437 专属迁移继续排除；本轮核对未恢复这些文件。共享账号池两条专属迁移/测试路径 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go` 继续不存在。普通账号池错误率保护及跨节点统计属于非排除功能，保留其采样完整性围栏、配置代际、手动恢复和 outbox；不把跨节点普通池统计误作共享账号池。

修复自动合并遗留：移除重复 CustomerCostDetails 字段和未使用 logger/sync import，补回 Wire 的 Codex harvest 两个 provider，恢复被误删的用量表 790 行既有回归；中英文账号/设置词典只接入 poolErrorGuard 与 balanceRecoveryHint，清除不完整重复片段并保留本项目全部原键。按来源提交 e0630713b7 补齐 UID 转账说明的完整动态文案。版本状态界面补齐只读轮询、重启状态及变量引用，保留宿主镜像更新、源码作业恢复、已发送更新不重放及显式重启；测试使用真实 Pinia 和状态 API，普通账号池测试遵守本项目已退役公告徽章行为。

非排除更新保留：主上游 5h/7d 自动用卡窗口和状态机；第二上游用户标签/成员、个人优先与标签最低计价、请求内价格冻结、QQ DisablePet 和上传/本地合成；第三上游普通账号池错误率阈值、CAS 余额恢复、通道可用性排序、OpenAI 视频创建别名和固定账号路径、UID 转账说明、版本更新生命周期及 CI runner 修复。此前未发布累计的质量恢复、严格分层/利润门、Codex/Excel/BPS/Mihomo、QQ 成长和探针、多分组/区域账务、真透传/WS、DeepSeek、MCP OAuth、视频、支付和幂等代理分润全部继续保留。

稳定基准 354 份 SQL、origin/main 622 份 SQL 逐字节保留，38/123 个历史校验和无缺失；435/436 非生图前向迁移与精确旧名兼容保持，436 仅增加 usage_logs.group_price。73 个用量参数及六处列清单一致，不删除历史批量表、任务、数据或冻结余额。没有新增迁移或数据库操作。

仅修改本工作树，真实索引与既有 stage 不变；没有 fetch 配置的远程、git add、提交、推送、打标签、发布或重启服务。未发布新版本，版本仍为 2026.10.23。验证和严格九字段报告保存在 `/tmp/dec10-final-review/`；外层仍须执行完整验证集，定向通过不代替全量通过。


最终验证补记：前端受影响 8 套件 176 项、完整 vue-tsc 与变更文件 ESLint 通过；生产 cmd/server 构建、普通池无端口策略/观察器、repository 的迁移/checksum/用量及 handler/admin 定向回归通过。排除及同步审计回归 125 项（2 项按夹具条件跳过）、Go CI 配置 7 项通过。修复 integration-test 未固定 runner 的合并遗漏；更新生命周期新夹具改为本项目日期版本与发布 manifest，并以 sync.Once 支持三上游并行查询，保留忙状态、下载期间读取及必须重启后才可继续更新的断言。完整依赖 Redis 监听的池保护套件在沙箱中不可执行，扩大权限申请被自动审批拒绝（approval request failed）；不计为产品风险，也不冒充全量通过。最终 service 回归结果以 /tmp/dec10-final-review/go-service-verified.log 为准。

余额恢复最终接线补记：原有 IsUpstreamBillingError 早退会让 insufficient_balance 机器码先变为永久认证错误，第三上游 handle403 内的恢复分支不可达。本轮在该账单分支保留 CN/OpenCodeZen 钱包优先，其余 relay 403 接入现有身份 CAS 恢复写入；旧身份或写入失败不落入永久认证状态，不放开官方/OAuth、普通池及自定义策略早退。既有检测夹具实际每账号发起价格/余额两次 HTTP，断言改为两次总调用和一次余额调用，继续证明只有一个合格账号被探测。最终服务结果见 go-service-complete.log，生产构建复验见 go-build-complete.log。

## 2026-12-10 候选全量验证集中修复（20261210T163001Z-558712，第 1/3 轮）

逐项读取普通测试 `cqkX2I`、unit `858sS8`、integration `sUeMt2` 与 lint `qnvZPP` 独立日志，归纳全部五项失败测试和四项原始 lint 违规，并修复复查发现的一项同类遗漏：

- `TestListDueUpstreamBillingRateLimitedProbeAccountsIgnoresOptionalProbeSwitch` 的 SQL mock 补齐第三参数 `UpstreamBalanceExhaustedError`，并断言错误账号仅在可调度 API-key 且余额耗尽时参与探测；保留忽略可选开关、数值校验、LIMIT 与 outbox 不变量，不回退第三上游余额恢复代码。
- 用户标签七条真实路由加入显式权限合同，修复 `TestAdminRoutePolicyCoverage`、`TestAdminRoutePolicyRejectsUnclassifiedRoutes` 和 `TestAdminRoutePolicyFullRouterParity`。逐项审查 List/Save/Delete/Members/Rate：保持管理认证、observer 与受限 Key 拒绝、既有全权 Key 准入，不改运行时授权或 step-up 策略。
- `TestOpenAIGatewayServiceRecordUsage_ImageIndependentMultiplierUsesImageRate` 中 `GroupPrice{Source:"image"}` 断言来源为第二上游 `0eefdd9358`，主上游 `741c287a78` 无此扩展。共用文件 `backend/internal/service/openai_gateway_record_usage_test.go` 仅将该断言改为明确验证无 fork 图片价格归因，保留主上游图片金额、独立倍率、计费模式及其他文本/视频标签价格测试；不恢复已排除的生图二开。
- 四处查询结果的延迟关闭显式处理返回值（含复查发现的 `user_tag_repo.go:EffectiveGroupPrices`），沿用仓储既有方式及 `rows.Err()` 传播；预留计费的模式分支改为等价 switch，保留文本、图片和视频各自倍率，修复全部 errcheck/staticcheck 报错，不禁用规则。

沿用已有三源引用，未 fetch。功能排除检查按 `upstream/main` 通过；本轮无新增专属排除路径，前文两路 fork 生图二开和共享账号池清单继续适用，无未解决冲突。稳定发布基准 354 份 SQL、`origin/main` 的 622 份 SQL 逐字节保留，38/123 个历史 checksum 无缺失；用量写入 73 个参数及六份列清单顺序一致。临时索引/对象位于 `/tmp/dec10-validation-repair/`，真实索引不变，冲突标记及空白检查通过。

Release 工作流、归档打包、来源提交/版本/校验和绑定及更新清单 19 项回归、发布恢复 6 项回归通过；Release actionlint 与镜像脚本语法检查通过，无需改动发布配置或元数据。完整验证由外层在修复后重跑。本轮仅修改工作树，未提交、推送、打标签、发布、重启服务或访问密钥；版本保持 `2026.10.23`，未发布新版本。

定向复验：`go-affected-final.log` 中 repository/service/server/routes 四包均通过，覆盖全部五个原失败测试及图片计费、标签价格冻结与排队扣费、预留估价、监控隐私回归。较宽的首次选择另触发 15 个 Redis 用例及 `TestScopedAdminRegisteredStatisticsAndOpenAIRoutes/accounts.stats.read/accounts/1/today-stats/默认拒绝` 的端口监听限制，分别报 miniredis/httptest `socket: operation not permitted`；沙箱外重跑被自动审批拒绝，返回 `approval request failed`，未更改测试或放宽生产约束。具体名单、错误和原因记录在 `/tmp/dec10-validation-repair/blocked-tests.md`，不计为通过；这些额外用例由外层在允许本地端口的环境重跑。

lint 最终复验：使用外层提供的 Go 1.27.4 / golangci-lint 2.14.0，对 repository/service 生产包执行原有 errcheck/staticcheck 规则并取消报告数量上限，返回 `0 issues`（`lint214-verified.log`）。旧版 2.13.0 的导出数据版本不兼容不作为源码错误处理；未降级项目工具链、修改 lint 配置或抑制新规则。完整 lint、安全、构建和集成验收仍由外层执行。


## 2026-12-10 候选全量验证集中修复（20261210T163001Z-558712，第 2/3 轮）

本轮完整失败清单只有后端漏洞检查（退出码 3）；逐项读取独立日志 `check-_.log.N7Mjrt` 的全部六项告警：GO-2026-7037、7038、7039、7049、7051、7052。共同原因为 Go 1.27.4 标准库及 x/net v0.62.0；升级到 Go 1.27.5、x/net v0.64.0，并按其真实模块约束同步 crypto v0.60.0、sys v0.50.0、term v0.48.0、text v0.44.0、mod v0.42.0、sync v0.25.0、tools v0.52.0。保留 go.mod 既有依赖、replace 及 go.sum 全部旧记录，新增 16 条校验和均匹配官方 sum.golang.org；临时工具链压缩包也逐文件计算 Go h1 并匹配官方记录。

四处 Go 构建镜像、IPv6 辅助工具模块与构建说明、多语言 README 和开发/贡献指南同步至 1.27.5。Release 的矩阵二进制及 updater 两处继续从选定源码 backend/go.mod 安装并精确校验工具链；打包、来源提交、版本、SHA256、更新 manifest 与发布恢复共 25 项既有回归通过，无需更改发布协议或元数据结构。工具链选择/CI/功能排除另 28 项回归通过；外层在同一进程内也会随修复后的 go.mod 改选镜像。

本轮没有改动生图、共享账号池、权限、计费、账号调度、日志隐私或迁移实现。使用现有三源引用而不 fetch；按 upstream/main 的功能排除检查通过，既有排除路径清单继续适用，无新增排除路径或未解决冲突。稳定基准 354 份 SQL 与 origin/main 622 份 SQL 逐字节保留，38/123 个历史 checksum 无缺失；用量 73 个参数及六份列清单保持一致。临时索引位于 /tmp/dec10-security-repair，冲突标记和空白检查通过，真实索引保持不变。

Go 1.27.5 下无需监听的 HTTP/JSON、日志隐私、请求预算、TLS 指纹等 112 项定向回归通过。额外现有测试 `TestNormalizeLenientJSONRequestBody_allows_http_requests_with_client_control_chars` 在 body_lenient_json_test.go:104 使用 httptest.NewServer，因 `listen tcp6 [::1]:0: socket: operation not permitted` 失败；沙箱外复验被自动审批拒绝（approval request failed），未改写测试或放宽生产约束。具体错误与原因记录在 /tmp/dec10-security-repair/blocked-tests.md，留给外层可监听环境复验。

本轮只修改工作树，不提交、推送、打标签、发布、重启服务或访问密钥。版本仍为 2026.10.23，未发布新版本；完整全量验证由外层继续执行。本轮证据统一保存在 /tmp/dec10-security-repair/。

构建复验：Go 1.27.5 下含前端 embed 的 cmd/server、cmd/source-updater、tools/ipv6-egress 三项构建全部通过；go version -m 核对产物工具链及后端/updater 的 x/net v0.64.0。产物仅存 /tmp，未运行服务。

安全复验：完整 govulncheck ./... 使用显式 -db 读取官方完整索引及当前模块对应全部 446 条记录（数据库更新时间 2026-12-10T21:46:02Z），退出码 0，报告代码受影响漏洞数为 0，原六项告警全部消除。仍报告一项导入包漏洞和一项所需模块漏洞未被代码调用，未将其隐去或加入忽略名单；日志见 govulncheck.log。首次使用环境变量 GOVULNDB 未生效而触发联网限制，后改用扫描器支持的 -db 参数完成相同 ./... 符号扫描，未修改生产扫描配置。

## 2026-12-10 候选全量验证集中修复（20261210T163001Z-558712，第 3/3 轮）

本轮完整失败清单仅有后端单元测试（退出码 1）。独立日志 `check-_.log.j5DVjz` 中唯一失败子测试是 `TestOpenAIVideoRejectsAmbiguousModerationMultipart/unicode_case_mask`，报 `openai_videos_test.go:187: An error is expected but got nil`。Go 1.27.5 不再使用 multipart 的扩展 `name*=` 参数作为字段名；测试构造器的 `mime.FormatMediaType` 将 Unicode 字段名编码为该形式，现有共享解析器在 `FormName()` 为空时直接跳过，导致视频字段未进入校验。

修复只在既有 OpenAI 视频字段校验回调启用时拒绝无有效表单字段名的 part，不恢复标准库已收紧的解码规则。新增九项请求级回归，覆盖缺失/空字段名、畸形/非表单 disposition、扩展 ASCII/Unicode 字段名、字面 Unicode 大小写混淆，以及正常 mask 上传和 Unicode 文件名的成功路径；保留原失败测试断言。其他共用媒体解析调用仍使用原有无回调路径。本轮不改变权限、计费、调度、日志或数据库实现。

使用现有引用核对来源：`upstream/main=741c287a78`、`overdraft/sub2api-custom=eef892202b`、`ranxi/production=50f9fcd884`，未 fetch。本轮共用 `service/grok_media.go` 的改动仅约束视频请求校验；主上游原生普通生成、编辑、异步单图及批量生图保持，两个 fork 的生图二开和共享账号池排除清单继续适用，无新增排除路径或未解决冲突。`check-upstream-exclusions.py . --primary upstream/main` 通过。稳定发布基准 354 份 SQL、`origin/main` 的 622 份 SQL 逐字节保留，对应 38/123 个 checksum 无缺失；用量写入 73 个参数及六份列清单保持一致。临时索引和对象仅位于 `/tmp/dec10-unit-repair/`，真实索引未改写。

Release 工作流/打包/来源提交及版本/SHA256/更新 manifest 的 19 项测试通过；上游同步、发布恢复、工具链选择等 125 项测试通过（其中两项按既有条件跳过）；镜像发布脚本语法检查通过，未发现需要修改的发布配置或元数据。本轮只修改工作树，未提交、推送、打标签、发布、重启服务或访问密钥；版本仍为 `2026.10.23`，未发布新版本。完整验证由外层重跑，定向验证证据保存在 `/tmp/dec10-unit-repair/`。

定向复验：Go 1.27.5 下以临时 `-overlay` 仅选择本文件的六个请求解析/审核测试，生产源码保持原样；共 80 个测试及子测试全部通过，包括原失败 `unicode_case_mask`、新增九种 disposition 情形和合法多图片输入。日志为 `requests.jsonl`，overlay 仅存 `/tmp`，未改变工作树中的测试、构建标签或外层验证命令。直接编译完整 service 单元测试包的首次复验报 `compile: signal: killed`；随后有内存上限的完整测试包编译长时间未完成，已停止，未计为通过。因此本轮确认请求解析定向回归通过，完整 service 及全量验证仍交外层执行。

## 2026-12-11 主上游文本与语义冲突修复（20261211T163002Z-2950742，第 1/3 轮）

使用已有引用审查 `HEAD=origin/main=b1f8381480`、`upstream/main=b87e267281`、`overdraft/sub2api-custom=eef892202b`、`ranxi/production=dd35083818` 的提交记录、双方差异和当前合并结果。按本轮明确授权没有 fetch、git add、提交、推送、打标签、发布或重启服务；工作树中七个文本冲突文件均已逐段处理，真实索引与全部 :2/:3 保留，UU 状态由外层最终暂存时清除。

主上游 `3406fe721e` 修复按实际出站模型写入冷却和后续选择。合并 `model_rate_limit.go` 的规范模型候选键及完整九种端到端回归；`openai_gateway_passthrough.go` 的流式与非流式处理器均接收每次 attempt 的 `actualModel`。保留项目图片计费参数、reasoning effort、客户端工具还原、最终准入、部分 usage、HTTP2 已发送不重放及 Copilot 状态保护。`handleStreamingResponsePassthroughWithImage` 和图片静默时间来自发布基准已包含的项目提交 `5228d2dfb9`，不是本轮 fork 生图接线，不用主上游精简调用覆盖它。

主上游 `a47c0f6450` 的 Go 1.27.5、x/net v0.64.0 及配套安全依赖已由前一候选安全修复完整接入。本轮核对双方 `go.mod` 和 `go.sum`，保留 Gin/validator/SQLite/BEpusdt 四项兼容 replace、全部项目依赖及全部历史校验和；主上游没有额外缺失的 checksum。三个 workflow 和 DEV_GUIDE 继续从选定源码 go.mod 读取版本并精确校验，保留单元测试分片、集成数据库/Redis、缓存隔离、race 回归、生产构建及发布元数据合同，不回退为硬编码 grep。

累计窗口仍从实际稳定发布 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 开始：本阶段候选可达 **5,889 个去重非合并上游提交**。三个当前引用的累计并集为 5,942 个；其中第三上游后续 53 个非合并提交尚未进入本阶段候选，负载均衡/排空、Gemini 协议、新视频任务页、团队资金及本日后续修复只完成来源审查，交后续第三上游合并阶段处理，不冒充本轮已合入。第二上游没有待合入提交。累计净差异和来源日志保存在 `/tmp/dec11-primary-review/`，不以本日增量代替发布窗口。

累计继续保留第二上游质量恢复、严格分层/利润、Codex/Excel/BPS/Mihomo、普通账号和代理池、订单/发票/充值券/签到、QQ 运营与成长窗口、群宠上传/本地合成、探针计量、用户标签与成员管理、个人优先及标签最低价格和请求内报价冻结；保留第三上游已合入的真透传、WS 生命周期、DeepSeek 工具/文件归属、多分组/区域签名账务、SLA/免费层、MCP OAuth、Grok 视频、BEpusdt/C2C、兼容供应商、普通池权重/错误率保护、CAS 余额恢复、通道排序、Binance/OKX UID、代理报价及幂等分润、版本更新恢复。项目细粒度权限、Key/用户并发、采购与客户计费隔离、发送前复验保持。

按主上游当前树检查：55 个 batch_image/image_task/image_intent 专属文件逐字节一致；普通生成、编辑、异步单图和原生批量运行时、路由、队列和计费保留。逐段复核共用 `handler/openai_images.go`、`service/openai_images.go`、`service/openai_images_responses.go`、`service/openai_image_size_routing.go` 和透传处理器，仅保留原有通用并发/权限/准入、严格层级和粘性绑定、健康统计、HTTP2 已发送保护、Excel 不支持端点拒绝及已发布项目生命周期适配。BPS 图片输入和中继、DeepSeek 视觉输入、QQ 上传与本地合成仍属非生成行为。

再次明确排除前文 2026-12-10 主上游审查列明的 **63 个** fork 生图专属路径，以及第二阶段已排除的 `backend/migrations/384_qq_bot_pet_looks.sql`、`387_qq_bot_pet_portrait_draft.sql`、`434_qq_bot_pet_looks.sql`、`437_qq_bot_pet_portrait_draft.sql`（后面三项同属 backend/migrations）；共 67 个路径逐项确认不存在。完整精确路径写入本轮 decision 的 `excluded_batch_image_paths`。共享账号池专属 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go` 同样确认不存在。共用 QQ 命令/配置、宠物预览/接口、前端 QQ API/设置/中英文文案、agent_billing 和 model_plaza 的生成 Key/额度/路由及图片最低收费二开继续排除；普通池和非生图价格冻结不受影响。

稳定基准 354 份 SQL、origin/main **624 份 SQL** 全部逐字节保留，38/127 个历史 checksum 无缺失。批量历史 159–169/187/234、已发布 QQ 302 历史表和 runner 的精确旧名/双 checksum 兼容保留；不恢复 QQ 生成运行时，不删除历史表、任务、记录或冻结余额。本轮没有新增/改号/改写迁移，不引入重复编号或冲突 DDL。用量写入仍为 73 参数，六处列清单顺序相同。

累计未消除的具体风险仍包括：摘要认证/槽位/outbox 的新旧节点混跑不兼容；旧破坏性迁移已删除数据及 VM/代理出口恢复依赖历史备份/归档；旧 fork 供应商任务或 Redis 队列丢失任务的冻结余额人工对账；利润快照故障放行和 HTML 视觉裁判不可用时默认通过；IPv6 状态回滚/重叠段复用；链上或 UID 金额冷却复用、跨库共用收款身份和迟到/错额/查询窗口外到账的人工归属；充值券复用后的迟到支付、QQ 退款已发奖励及游标前迟到资格；黑名单初读失败/传播窗口、最终 DNS 与视觉 URL 持有者边界；已发生上游费用、有限断连 usage 排水、quota flusher/镜像竞态及真透传不可观察 usage；有限通知队列丢弃与凭据加密密钥持久化/一致性；AI 应急只确认调度缓存且历史持续增长；持续数据库故障时探针记录/采购费用丢失；模型指纹参考集和非 CAS 缓存旧值覆盖；图片文字审计盲区；processing 幂等异常退出需人工恢复；Binance 二维码内部 UID/金额未校验及 OKX 128 组凭据缓存上限。没有把工具、端口或工作流状态列作产品风险。

验证证据在 `/tmp/dec11-primary-review/`：功能排除检查通过；CI 配置 7 项、同步/排除/安全工具链/输出/恢复 125 项（2 项既有条件跳过）、发布工具 19 项回归通过。独立临时索引和对象目录执行全树真实冲突标记与相对 HEAD 空白检查，均通过；真实索引保持不变。版本仍为 `2026.10.23`，本轮没有发布新版本，原因是仅授权工作树审查和修复。定向验证不替代外层完整普通/unit/integration、lint、安全和构建验收。

后端验证补记：使用已有 Go 1.27.5 安全工具链和精确依赖，完整 service unit 测试包编译后，模型冷却、别名映射及 compact 相关原始定向回归通过（`go-unit-focused.log`）；`cmd/server` 默认优化生产构建通过（`go-build.log`，二进制仅存 `/tmp`）。没有更改生产依赖、测试断言、构建标签或工具链要求来绕过验证。


## 2026-12-11 第三上游文本与语义冲突修复（20261211T163002Z-2950742，第 1/3 轮）

继续当前 `ranxi/production` 合并，读取已有引用与三源累计提交：`HEAD=29fae21d9b`、`origin/main=b1f8381480`、`upstream/main=b87e267281`、`overdraft/sub2api-custom=eef892202b`、`ranxi/production=dd35083818`。累计窗口仍从已发布稳定版 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 开始，覆盖 5,942 个去重非合并上游提交；本阶段新增 53 个 ranxi 非合并提交，前序未发布变化继续纳入审查和风险。只修改工作树，没有 fetch、git add、提交、推送、tag、发布或重启；真实索引与 :2/:3 保留，索引中的 UU 交外层最终暂存清除。

逐段处理 44 个文本冲突文件及自动合并遗漏：保留精确 Go 工具链、版本 2026.10.23、项目 README/安装身份、原权限与并发、兜底分组、严格分层/利润、冻结价格、多区域计量、请求内用量快照、发送前复验和已发送不重放。合并团队/分站/视频仓储与 Wire provider、Gemini 协议桥接、HTTP2 原始 body 完整性、排空及路由规范化；避免重复构造 AccountPerformanceService 和重复注册 system/version。Ent 根据合并后的 schema 重新生成，修复 APIKey team_id 与既有 fallback_group_id、User subsite_id 混合造成的 runtime descriptor panic 及外键/索引错位。go.sum 逐行集合覆盖双方且与 HEAD 完全相同，保持既有排序和全部历史校验和。认证缓存 schema 升为 39，同时保留兜底/强制层级与分站字段。

保留第三上游团队成员/邀请/独立钱包、并发预算与原子结算，白标分站域名/品牌/目录/主站统一收款及差价账本；功能默认关闭。团队 tk_ 凭据采用域分离 SHA256，只在仓储保留合法 tkh_ 摘要，公开认证拒绝直接提交 tkh_，避免与本项目个人摘要重复散列。个人轮换拒绝团队 Key，团队认证和 owner-auth 都重新检查成员、站点和资金归属；创建保留本项目兜底、映射、reasoning/context 等约束。团队不能使用个人订阅分组，包括新配置、旧数据、替代分组及兜底路径；按量兜底仍保留。个人资金围栏也进入逐命令结算路径，零金额请求在同一事务释放围栏，避免批量快路遗漏。

保留负载均衡控制面板、Unix socket 控制器、站点清单约束、维护/排空、只读迁移预检和恢复现场；目标与恢复 Release 来源改为本项目 `MIEnchating/sub2api`，支持日期版本并继续校验完整提交、版本和 SHA256，不能下载 ranxi 发布包覆盖本项目。保留 Gemini 多上游协议/自动分流、工具 ID 与思考签名、Responses 会话归属，新 API 同站授权复用，视频所有者隔离的任务历史/安全播放与不可验证耗时留空，中文运维告警、HTTP2 无重放保护、裸 400 切号与合并兑换入口。第二上游累计质量恢复、严格层级/利润、Codex/Excel/BPS/Mihomo、普通账号代理池、订单/发票/充值券/签到、用户标签冻结价格、QQ 非生图运营/上传群宠和探针仍保留；主上游实际模型冷却、安全依赖、原生普通/编辑/异步/批量图片和前文全部累计更新继续保留。

图片来源按当前主上游逐段核对。`handler/batch_image_handler.go`、`repository/batch_image_repo.go`、`service/batch_image.go`、`batch_image_billing_hold.go`、`batch_image_public.go` 恢复主上游字节；删除 ranxi 的 `repository/batch_image_agent_settlement.go`、`team_batch_money.go`、`handler/batch_image_team_owner_test.go`。共用 `repository/team_repo.go`、`team_runtime.go`、`usage_billing_repo.go`、`service/usage_billing.go`、`repository/team_billing_integration_test.go` 仅去除团队图片资金、冻结/收据/结算和对应专属测试，保留团队非图片结算及本项目原生个人图片 hold。`service/team_keys.go` 和统一准入阻止团队资金进入图片队列，图片输入/视觉理解保持；中英文 subsiteAdmin 删除 fork 图片能力和独立价格控制，保留视频价格。新团队迁移不添加 batch_image_jobs/team_id 或 batch_image_money_holds/team_id，不清理已有历史列或数据。

55 个主上游图片专属路径中 53 个逐字节相同；仅 `handler/image_task_handler.go` 和对应测试保留来源 `a2d371f6a6`、`15d8704405` 的通用业务排空和终态存储重试：最多三次只重试存储，先观察已持久化终态，绝不重放生成/结算，未完成持久化保留排空计数。该处不保留 ranxi 的图片错误语义或团队图片资金接线。普通图片共用 handler/service 的项目准入/健康/并发/HTTP2 保护与发布基准既有透传生命周期保持。QQ/BPS 生成编辑、额外图片模型、专属计费/收据、队列、界面、文档和测试按此前清单继续明确排除；本轮 86 条路径逐项证据在 `/tmp/dec11-ranxi-review/excluded-audit.json`。共享池专属 `backend/migrations/255_retire_shared_account_pool.sql`、`backend/migrations/retire_shared_account_pool_integration_test.go` 仍明确排除，DTO 不恢复共享池展示字段，普通账号/代理池不受影响。

新增 ranxi SQL 413–416 与本项目已发布编号冲突，分别移至 438_video_task_history、439_video_task_observations、440_white_label_subsites、441_company_teams。前三份 DDL 字节不改，441 仅剔除两条 fork 图片资金 DDL；runner 记录四个精确旧名及原始/TrimSpace 校验和。精确旧 416 已含全部团队核心 DDL，兼容登记后不重复执行非幂等 DDL；已有图片列、历史表/记录、冻结余额均不删改。稳定基准 354 份 SQL、origin/main 624 份 SQL 全部逐字节保留，对应 38/127 个历史 checksum 无缺失；用量写入 73 参数及六处列清单一致。没有执行数据库操作。

本轮新边界：请求/结算结果不明或进程崩溃时，team_request_leases/personal_transfer_leases 故意不自动过期，相关转账可能保持锁定，需要核对已发生用量后人工恢复；异步图片终态存储三次均失败时排空计数保持，恢复存储本身不会自动清除，强制重启可能丢失尚未存储的结果。新增团队/分站 schema 与旧节点混跑仍不保证资金/认证兼容，不能把旧版本回滚当作无损降级。前文累计的认证/槽位/outbox 混跑、历史破坏性数据与冻结余额对账、支付迟到归属、利润失败放行、usage/通知/探针丢失及审计边界等具体风险继续适用。

验证证据统一放在 `/tmp/dec11-ranxi-review/`。完整 vue-tsc、变更前端 10 套件 56 项、88 个变更文件 ESLint、生产前端构建、负载均衡离线 36 项、上游同步 125 项（两项既有跳过）和独立迁移 runner 回归通过；不将定向验证冒充完整普通/unit/integration、lint、安全和构建验收，完整验证仍由外层运行。本次未发布新版本，原因是授权仅为工作树冲突审查和修复。


资金生命周期复核补记：统一准入将已有资金围栏与通用 `RetainBusinessTask` 生命周期组合，原生异步图片只保留个人资金转账围栏的通用保护，不接入团队图片生成/队列/计费。WS 在一条连接内可连续多轮结算，`TeamRequest.RetainForConnection` 使每轮命令不删除连接级围栏，直至连接和全部用量 worker 结束；避免首轮 SQL 删除租约导致次轮预算失败或个人余额提前转出。普通单次请求继续采用结算事务内释放；不明结果继续保留围栏。新增团队按量/个人订阅路由隔离、共享分组不被修改、个人/团队连接围栏与异步引用回归。

较宽后端选择已完成全部测试包编译，原 Ent 初始化 panic 和重复路由 panic 消除；middleware/routes 两包通过。其余所选失败日志均为 miniredis/httptest 本地端口 `socket: operation not permitted`，未放宽生产约束或修改失败断言。沙箱外复验被自动审批拒绝（`approval request failed`）；这不是合并风险。改用无需端口的精确回归继续验证，完整端口相关验收交外层。


最终定向验证补记：`go-service-noport.log` 的完整 service unit 测试包编译及团队/分站/Gemini 协议回归通过，覆盖新增路由资金归属和 WS 围栏；`go-repository-noport.log` 的摘要查询、零费用围栏、HTTP2 body 反馈和迁移 runner/checksum 回归通过；`go-server-noport.log` 的完整管理路由权限合同、规范路径、排空和异步图片终态恢复通过；`go-nonservice-noport.log` 的 handler/server/middleware/routes 定向回归全部通过（其中 repository 无匹配项，不计为仓储验证，仓储以上述独立日志为准）。最终生产构建 `build-verified.log` 返回 0，`server-verified -version` 初始化正常且版本为 2026.10.23。前端最终两个文案修改的 ESLint 复验通过，临时 node_modules 链接已移除。最终真实索引仍与修复前 SHA256 一致；schema 九字段校验、临时索引冲突标记/空白及来源排除检查通过。


## 2026-12-11 最终三上游兼容审查（20261211T163002Z-2950742，第 1/3 轮）

继续前两阶段候选 `05d7d0b89d`，使用已有 `upstream/main=b87e267281`、`overdraft/sub2api-custom=eef892202b`、`ranxi/production=dd35083818`；三个引用均已成为候选祖先，第三上游没有尚未合入的提交。累计审查窗口仍从稳定发布 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 开始，覆盖 5,942 个去重非合并上游提交，包含前序已合入而尚未发布的全部变化。未 fetch、git add、提交、推送、打 tag、发布或重启服务；真实索引保持本轮开始时字节，前两阶段的双方实现仍可由候选父提交核对。

最终逐段复查发现 `6f43d5c0f1` 的 Gemini 多协议共用适配器仍包含 fork 新增的 `ImageCount/ImageSize/ImageOutputSizes/ImageSizeBreakdown` 等图片计费接线。删除 `backend/internal/service/forward_result_adapter.go:AdaptOpenAIForwardResult` 的该段，仅保留文本、缓存、工具、音频及通用观测字段。`backend/internal/service/gemini_upstream_protocol.go:forwardGeminiCompatible` 在选中原生 Gemini 分支之后、任何兼容上游发送之前拒绝生图声明/模型和图片输出 modalities；原生 OpenAI/Gemini 生图不经过该拒绝分支。`gemini_upstream_protocol_test.go` 新增发送前拒绝及视觉输入/普通函数成功转发回归，协议文档同步说明能力边界。以上四个共用路径补入生图二开排除记录，不删除共用文件中的非生图协议修复。

沿用并重新核对前两阶段 86 条图片删除/恢复/明确排除路径，保留主上游普通生成、编辑、异步单图及原生批量的路由、运行时、队列、hold 和计费；共享池两条专属迁移/测试继续不存在。主上游图片相关文件按更宽文件名集合核对 63 个，61 个逐字节相同；差异仍仅异步 handler 与测试的通用业务排空和终态存储重试，不重放生成或结算。既有机器规则的 55 个专属文件集合仍为 53 个相同和相同的两处通用差异。

稳定基准 354 份 SQL、origin/main 624 份 SQL 和对应 38/127 个历史 checksum 均保留；批量历史 159–169/187/234 及 QQ 历史迁移不改写，旧表、记录、任务和冻结余额不删除。438–441 的迁移重编号与精确旧名/checksum 兼容按前阶段保留；本阶段未修改 SQL。用量写入 73 参数及六处列清单一致，真实冲突标记和临时索引空白检查通过。

第二上游的严格分层/利润、质量恢复、普通账号/代理池、Codex/Excel/BPS/Mihomo、订单/发票/充值券/签到、QQ 非生图运营/上传群宠、用户标签冻结价格及探针继续保留。第三上游的团队/分站、负载均衡/排空、Gemini 文本工具/视觉多协议、视频任务、中文告警及前序真透传/WS、DeepSeek、多分组/区域账务、SLA/MCP、支付/UID、CAS 余额恢复及代理分润继续保留；团队图片资金、QQ/BPS 生图及共享账号池不恢复。细粒度权限、Key/用户并发、发送前复验、冻结报价与已发送不重放仍保留。

前文累计 18 项具体产品/数据风险继续适用，包括认证/资金 schema 混跑、历史数据与冻结余额人工对账、利润/视觉失败放行、迟到支付和奖励、用量/通知/探针丢失、审计边界、资金围栏与异步终态人工恢复；没有将工具、端口或远程工作流状态列入风险。最终证据集中于 `/tmp/dec11-final-review/`，完整普通/unit/integration、lint、安全及构建总验收仍由外层执行。本轮没有发布新版本，版本保持 2026.10.23。

最终验证补记：修复后完整 service unit 测试包编译及团队/分站/Gemini 协议和资金围栏定向回归通过，新增生图拒绝/视觉输入保留用例通过；默认优化后端生产构建通过，产物仅位于 `/tmp/dec11-final-review/server`。仓储迁移/checksum/摘要/围栏/HTTP2 定向回归、125 项上游同步回归（2 项既有跳过）、36 项负载均衡回归通过；来源排除检查、历史迁移保护、真实冲突标记、临时索引空白及九字段 decision schema 校验通过。前两阶段的前端类型/测试/lint/生产构建证据继续有效，本阶段没有修改前端。


## 2026-12-11 最终三上游兼容审查续修（20261211T163002Z-2950742，第 2/3 轮）

上一轮工作树修改完整保留；外层报告失败原因为 JSON 在 summary 字符串中截断，本轮不以该输出替代代码核对。继续使用已有三个上游引用，从 v2026.10.23 复核全部累计窗口：三个来源分别含 670/765/5171 个非合并提交，去重 5942 个，均已成为候选祖先。

再次逐段核对 Gemini 桥接发现别名绕过：只检查入参 OpenAI 生图意图会漏掉账号映射后的图片模型及 Gemini 图片模型。`backend/internal/service/gemini_upstream_protocol.go:forwardGeminiCompatible` 现在同时检查入参、账号映射后的 OpenAI/Gemini 模型及 Gemini 图片输出声明（复用主上游枚举解析，包含数字 IMAGE=2）。检查仍在原生 Gemini 分支之后，保留主上游原生图片能力；图片输入、普通函数工具、缓存/文本计费保持。对应测试覆盖原始 Gemini 图片模型、models/ 前缀、两种模型别名及数字枚举。`forward_result_adapter.go` 上轮去除 fork 图片数量/尺寸计费接线的修改继续保留，原生 token 遥测不删改。协议文档同步说明模型映射边界。

重新逐项核对 90 条图片排除/恢复路径和 2 条共享池专属路径；63 个主上游图片专属文件中 61 个字节一致，差异仍仅异步 handler/测试的通用排空和终态存储重试，不重放生成/结算。共用普通图片 handler/service/Responses 逐段核对，仅保留项目准入/并发/健康、严格层级/粘性与通用 HTTP2 无重放保护。441 与第三上游原 416 的 SQL 差异只有两条图片资金 ALTER，438–441 新编号互不重复；历史迁移和 checksum、旧表/任务/记录/冻结余额保持。无新增 SQL 或数据库操作。

累计功能和具体产品/数据风险沿用前文，包含前序已合入尚未发布的更新，不将环境限制列作产品风险。本轮证据位于 `/tmp/dec11-final-review-round2/`。仅修改工作树，真实索引保持字节不变；未 fetch、git add、提交、推送、打 tag、发布或重启。版本仍为 2026.10.23。

本轮验证补记：完整 service unit 测试包编译及团队/分站/Gemini 桥接、主上游图片门禁与资金围栏定向回归通过；仓储迁移/checksum/摘要/围栏/HTTP2 定向回归通过；默认优化后端生产构建及二进制版本初始化通过。功能排除、历史迁移保护、真实冲突标记、临时索引空白及完整九字段 decision 校验通过。前端未修改，完整总验收仍由外层执行。


## 2026-12-11 最终三上游兼容审查复核（20261211T163002Z-2950742，第 3/3 轮）

继续前两轮工作树逐文件复核，三个已有引用仍为 `upstream/main=b87e267281`、`overdraft/sub2api-custom=eef892202b`、`ranxi/production=dd35083818`，均为候选祖先。完整未发布窗口从 `v2026.10.23=23fd587350eb02645d5cac41796f837b2fb957a5` 起，三个来源分别 670/765/5171 个非合并提交，去重 5942 个。前两轮外层报告均在 summary 字符串处截断；本轮完整九字段 JSON 另存 `/tmp/dec11-final-review-round3/decision.json` 并校验，最终输出也保持完整对象。

保留前两轮 `forward_result_adapter.go:AdaptOpenAIForwardResult` 删除 fork 图片数量/尺寸计费接线，以及 `gemini_upstream_protocol.go:forwardGeminiCompatible` 的模型名、映射后模型、生图工具和数字 IMAGE 模态拒绝。扩充原回归为三种入站 × 三种兼容上游 × 十种生图声明的发送前拒绝；新增固定原生 Gemini 与自动模式选择原生 Gemini 时仍发送图片模型及 IMAGE 输出声明的回归。图片输入/普通函数工具的成功转发断言保留。主上游原生普通、编辑、异步单图与批量生图保持，63 个专属文件中 61 个字节一致，另两处仅通用排空与终态存储重试；共同文件中的并发/权限、准入/健康、HTTP2 不重放和 Excel 不支持端点拒绝保持。

重新核对 90 条 fork 生图删除/恢复/明确排除路径及两条共享池专属路径，完整清单写入 decision，专属路径不存在，共用文件只排除对应接线。团队/分站、负载均衡、Gemini 非生成多协议、视频历史、安全播放、告警、第二上游 QQ 非生成运营/上传群宠、标签冻结价格及前文全部累计非排除功能保持。

稳定基准 354 份 SQL、origin/main 的 624 份 SQL 逐字节保留，对应 38/127 个历史 checksum 无缺失。438–441 的 canonical 文件逐字节 hash 和旧名账本 TrimSpace hash 分别核对，438–440 保持来源 DDL，441 仅删去来源两条图片资金扩展 DDL；不重复执行已存在的核心 DDL，不删除旧图片列、历史数据或冻结余额。这里 `fileChecksum` 校验新文件原始字节，`checksum` 校验旧文件 TrimSpace 后的账本值，两个角色不混用。用量写入 73 参数与六处列清单一致。

前文 18 项累计具体产品/数据风险继续适用，未因报告重试而省略先前未发布变化；运行环境及工具状态不计为风险。证据位于 `/tmp/dec11-final-review-round3/`，真实索引字节保持不变，未执行 fetch、git add、commit、push、tag、发布或重启。版本仍为 2026.10.23，本次未发布新版本；完整总验收交外层执行。

验证补记：完整 service unit 测试包编译及团队/分站、Gemini 协议矩阵、图片拒绝/原生分支保留和资金围栏定向回归通过；仓储迁移/checksum/摘要/围栏/HTTP2 定向回归通过。报告输出回归 3 项和排除规则回归 12 项通过。增量及稳定基准以来累计空白检查、全树冲突标记、历史迁移保护、来源排除及完整九字段 schema 均通过；真实索引未变。未修改生产构建选项或测试断言来规避验证。


## 2026-12-11 候选全量验证集中修复（20261211T163002Z-2950742，第 1/3 轮）

逐份读取普通、unit、integration 三项失败检查的独立日志（`zq9R6b`、`DrqiOh`、`rQhLaR`），覆盖全部四个失败测试：DTO 团队 Key 脱敏、文本端点适配器图片计费预期、团队结算幂等与并发预算。团队生产创建/轮换写入合法 `tkh_` 摘要也被历史个人 Key 约束拒绝，因此新增 `442_team_api_key_digest_compat.sql`：只允许绑定团队的记录使用精确 64 位小写十六进制团队摘要，继续拒绝明文、畸形摘要及个人记录使用团队摘要，不修改 300、441 或其他历史迁移，不改写旧数据、任务或冻结余额。集成夹具改用合法摘要并经过生产仓储创建，保留原结算/幂等/并发/资金围栏断言；增加创建、轮换、迁移重跑保留数据和个人约束边界回归。

DTO 默认继续脱敏，团队摘要/历史存储值不回显。修正过期的明文断言；团队创建/轮换使用既有 `APIKeySecret` 一次性响应，避免新凭据被掩码后无法使用，默认列表/更新仍不泄露凭据，幂等存储表示继续去除原文。原权限、密码/TOTP 验证、团队/成员/站点检查和调度/计费边界保留。

`composite_generic_pool_text_endpoints_test.go` 原图片数量/尺寸映射断言来自 fork 生图二开，按 `forward_result_adapter.go` 已审查的排除边界改为明确验证这些字段不传递；保留搜索计数、文本与主上游原生图片 token 遥测断言及全部端点委派谓词。本轮该测试路径补入生图二开排除记录，共用适配器不恢复 fork 图片计费。主上游普通、编辑、异步和原生批量图片运行时均不修改，图片输入/视觉能力保留；无新增共享池功能或未解决冲突。

使用已有三上游引用核对，未 fetch。63 个主上游图片专属文件保持前序来源结果：61 个字节一致，仅异步 handler/测试保留已审查的通用排空与终态存储重试。稳定版 354 份 SQL、origin/main 的 624 份 SQL 逐字节保留，38/127 个历史 checksum 无缺失；用量 73 参数及六处列清单一致。真实索引不修改，冲突标记与空白使用临时索引检查。证据位于 `/tmp/dec11-concentrated-repair/`。本轮只修改工作树，未提交、推送、打标签、发布、重启服务或访问密钥；版本保持 `2026.10.23`，未发布新版本，完整验证交外层脚本重跑。

验证补记：DTO 原失败及一次性序列化、handler 端点委派原失败及凭据幂等存储回归通过；仓储 unit 摘要查询/零费用围栏/迁移 runner 定向回归通过。完整仓储 integration 测试包编译成功。Release 工作流/打包/来源提交及版本/SHA256/更新清单 19 项、发布恢复 6 项、同步自动化 125 项（2 项既有条件跳过）、排除规则 12 项通过；发布镜像脚本语法及来源排除检查通过，发布配置/元数据无需修改。

两项团队结算原失败（`TestCompanyTeamBillingFundsAndQuoteRemainIdempotent`、`TestCompanyTeamConcurrentReservationsShareBudget`）和新增迁移/轮换回归的实库运行未完成：原错误均为 `api_keys_digest_only` 拒绝非法 `tkh_UUID`，已修正夹具并新增生产兼容迁移；本轮实库执行命令被自动审批返回 `approval request failed`，不能把集成包编译当作实库通过。专用 PostgreSQL/Redis 测试容器已启动，但测试执行及清理命令均被自动审批拒绝，残留名称为 `sub2api-dec11-repair1-postgres`、`sub2api-dec11-repair1-redis`；未连接或重启现有服务。上述执行边界不作为产品风险，完整实库验证由外层重跑。

## 2026-12-11 候选全量验证集中修复（20261211T163002Z-2950742，第 2/3 轮）

读取完整失败清单及唯一失败检查的独立日志 `gXye43`，确认仅 `TestCompanyTeamCredentialMigrationPreservesDigestOnlyAndRotation` 失败：清空 `team_id` 时，441 的 `BEFORE UPDATE` 资金归属不可变触发器先于 442 的摘要 CHECK 约束拒绝操作，实际错误为 `api key funding scope is immutable`。修正测试的错误来源断言，并查询确认失败后团队 ID 和原摘要均未改变；保留摘要格式、个人 Key 不得使用团队摘要、迁移重跑、轮换、余额及结算/并发预算断言。不修改生产代码、历史迁移或 442 兼容迁移。

沿用已有三个上游引用，来源排除检查通过。扩大原生图片文件名核对范围，含生成的 ent 文件共 92 份，仅异步 handler 及其测试保持前文已审查的通用排空/终态存储重试差异；本轮没有图片运行时修改、新增排除路径、共享池实现或未解决冲突。稳定版 354 份、origin/main 的 624 份 SQL 原文及对应 38/127 个历史 checksum 全部保留；用量 73 参数与六处列清单一致。Release 工作流/打包/元数据 19 项及上游同步回归 125 项（2 项既有条件跳过）通过，发布镜像脚本语法通过，发布配置无需修改。证据位于 `/tmp/dec11-concentrated-repair2/`；完整验证由外层重跑，版本保持 `2026.10.23`，本轮未发布。

实库验证补记：使用 Go 1.27.5、Testcontainers 新建的一次性 PostgreSQL 18.1 / Redis 8.4，完整仓储 integration 包运行 `^TestCompanyTeam`，三项团队结算幂等、并发预算、迁移/摘要/轮换回归全部通过（45.313s），包括本轮唯一失败测试。源码只读挂载，不连接现有业务数据库，也不复用上一轮残留测试容器；未 fetch、提交、推送、打 tag、发布、重启服务或访问密钥。
