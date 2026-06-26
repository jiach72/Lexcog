# LexCog V2 验收证据矩阵

本文档把 PRD 中 V2 产品闭环要求映射到当前仓库的实现、测试命令和剩余缺口。它用于后续 completion audit，不替代真实环境验收。

## 1. 范围

V2 目标来自 `prd/LexCog-企业文档知识与推理智能体系统PRD.md`：

- 企业组织、部门、角色、项目、知识空间和文档级权限。
- 商业审计扩展。
- Web + 文件连接器产品化。
- 场景模板库。
- 知识运营看板。
- 专属云部署说明、基础监控、备份和验收清单。
- SaaS 到专属云迁移方案。
- 客户或准生产 live 证据包 gate。

## 2. 当前证据

| V2 要求 | 当前实现证据 | 当前测试证据 | 状态 |
| --- | --- | --- | --- |
| 企业权限 | `internal/types/lex_commercial.go` 中的 `LexPermissionDepartment`、`LexPermissionProject`、`LexPermissionSubjectMembership`、`LexPermissionPolicy`；`internal/types/interfaces/lex_commercial.go` 的部门 / 项目评估输入；`internal/application/service/lex_commercial.go` 的主体绑定 upsert / list、策略 upsert / evaluate、按用户解析部门 / 项目绑定；`internal/handler/lex_commercial.go` 的权限管理 API；`internal/middleware/lex_permission_policy.go` 的策略拦截和部门 / 项目上下文透传 | `go test ./internal/application/service -run Enterprise`；`go test ./internal/application/service -run LexCommercialServiceEvaluatePermissionPolicy`；`go test ./internal/application/repository -run EnterprisePermission`；`go test ./internal/application/repository -run LexCommercialRepositoryPermissionSubjectMembershipScopesByTenant`；`go test ./internal/handler -run LexCommercialHandler_Permissions`；`go test ./internal/middleware -run Lex` | 已有代码、用户 / 角色 / 部门 / 项目策略判定、用户主体绑定持久化、绑定租户隔离、deny 优先、审计、当前租户权限配置流和单测覆盖，仍需真实租户 UI 流程验收 |
| 商业审计 | `internal/types/audit_log.go` 的 LexCog action；`internal/application/service/lex_commercial.go` 的线索、套餐、反馈、模板、权限、连接器审计；`internal/application/repository/lex_commercial.go` 的商业审计查询；`internal/handler/lex_v2_audit_test.go` 和 `internal/handler/session/lex_v2_audit_test.go` 覆盖 V2 操作 | `go test ./internal/application/service -run Lex`；`go test ./internal/application/repository -run LexCommercialRepositoryListCommercialAudit`；`go test ./internal/application/repository -run LexCommercialRepositoryListCommercialAuditCombinesOpsFilters`；`go test ./internal/handler -run Lex`；`go test ./internal/handler/session -run Lex` | 已有聚焦测试和商业审计查询租户隔离、知识空间精确过滤、时间窗口、动作、结果、操作者、目标类型 / ID 组合过滤验收，仍需真实后端审计记录端到端对账 |
| Web + 文件连接器 | `internal/datasource/connector/webcrawler`；`internal/datasource/connector/filesystem`；`internal/application/service/datasource_service.go` 的 ManualSync / RetrySyncLog / ProcessSync；`internal/handler/datasource.go` 的同步日志和失败重试 API；`frontend/src/views/knowledge/settings/DataSourceEditorDialog.vue`、`DataSourceSettings.vue`、`DataSourceSyncLogs.vue` 的连接器配置、日志和 Admin-only 重试入口；`cmd/lex-v2-connector-check` | `go test ./internal/datasource/connector/webcrawler`；`go test ./internal/datasource/connector/filesystem`；`go test ./internal/application/service -run DataSource`；`go test ./internal/application/service -run DataSourceRetrySyncLog`；`go test ./internal/application/service -run DataSourceProcessSyncPersistsFailedItemResultAndAudit`；`go test ./internal/handler -run DataSource`；`go test ./internal/handler -run DataSourceRetrySyncLog`；`npm test -- --test-reporter=spec`；`go run ./cmd/lex-v2-connector-check --output output/lex-v2-connector-check.json`；`node scripts/lex-v2-connector-report-check.mjs` 校验连接器验收报告可复查 | 已有抓取、安全边界、增量、本地样本验收、报告完整性校验、worker 同步成功 / 失败结果、cursor、数据源状态和审计持久化，以及同步日志 API 租户隔离 / 分页 / 失败重试、前端重试入口和本地报告中的 failed / partial 重试链路证据，仍需接入真实客户数据源并验证同步结果落库和现场失败重试 |
| 场景模板库 | `internal/application/service/lex_commercial.go` 的 V2 模板；`internal/types/lex_commercial.go` 的 `LexAgentTemplate`；`frontend/src/views/lex-ops/LexOpsDashboard.vue` 的模板启用 UI | `go test ./internal/application/service -run Lex`；`go test ./internal/handler -run LexCommercialHandler_AgentTemplates`；`npm test -- --test-reporter=spec`；`scripts/lex-v2-ops-playwright-check.mjs` 浏览器验收断言 `投标助手` 可见，并在交互报告中验证 `POST /api/v1/lex/admin/agent-templates/enable` 启用 `training` 模板；`node scripts/lex-v2-ops-report-check.mjs` 校验交互报告可复查 | 已有模板列表、启用行为、当前租户模板启用 API、浏览器交互验收和报告完整性校验，仍需真实租户启用演练 |
| 知识运营看板 | `internal/application/repository/lex_commercial.go` 的 ops dashboard 聚合；`internal/application/service/lex_commercial.go` 的 period 归一；`frontend/src/views/lex-ops/LexOpsDashboard.vue` | `go test ./internal/application/repository -run LexCommercial`；`go test ./internal/application/repository -run LexCommercialRepositoryOpsDashboard`；`go test ./internal/application/service -run Lex`；`npm test -- --test-reporter=spec`；浏览器验收截图 `output/playwright/lex-v2-ops-dashboard.png`；交互报告 `output/playwright/lex-v2-ops-dashboard-report.json`；`node scripts/lex-v2-ops-report-check.mjs` 校验截图、断言、租户级 API trace、权限保存、模板启用、审计查询、连接器指标可见性和 `connector_metrics` 响应证据 | 已有聚合、租户隔离、前端格式化、mock 数据填充、运营后台交互验收和报告完整性校验；报告校验器现在强制验证连接器状态卡片和 `active/syncing/error` 指标响应，仍需真实生产数据抽样 |
| 专属云部署与验收清单 | `docs/LexCog-V2专属云交付与迁移验收.md`；`scripts/lex-v2-dedicated-cloud-check.sh`；`scripts/lex-v2-preflight-fixture-check.mjs`；`testdata/lex_v2_preflight/dedicated-cloud.env`；`scripts/lex-v2-acceptance-summary.mjs`；`scripts/lex-v2-live-evidence-check.mjs` | 文档关键词检查：`rg -n "标准环境说明|部署步骤|验收清单|SaaS 到专属云|迁移方案" docs/LexCog-V2专属云交付与迁移验收.md`；脚本预检：`bash scripts/lex-v2-dedicated-cloud-check.sh --env-file .env`；strict fixture：`bash scripts/lex-v2-dedicated-cloud-check.sh --env-file testdata/lex_v2_preflight/dedicated-cloud.env --strict`；正反 fixture 自检：`node scripts/lex-v2-preflight-fixture-check.mjs`；本地验收汇总：`node scripts/lex-v2-acceptance-summary.mjs` 和 `node scripts/lex-v2-acceptance-summary-check.mjs`；live 证据包 gate：`node scripts/lex-v2-live-evidence-check.mjs --evidence output/lex-v2-live-evidence.json` | 已有交付文档、静态预检脚本、strict-positive fixture、坏配置拦截自检，以及企业权限 RBAC enforcement 必须启用、审计留存天数正整数、Redis 隔离前缀不得使用共享示例 / demo / dev 命名空间且必须按客户环境命名、主存储必须在 `STORAGE_ALLOW_LIST` 内、真实备份策略和 RPO / RTO 正数时长格式的硬校验；`output/lex-v2-acceptance-summary.json` 汇总本地 preflight / migration / connector / ops 证据并显式标记 live 缺口；`output/lex-v2-live-evidence.json` 通过 live gate 后才能关闭客户或准生产验收缺口 |
| SaaS 到专属云迁移方案 | `docs/LexCog-V2专属云交付与迁移验收.md` 第 5 节；`scripts/lex-v2-migration-dry-run.mjs`；`scripts/lex-v2-migration-fixture-check.mjs`；`testdata/lex_v2_migration/*.json` | `node scripts/lex-v2-migration-fixture-check.mjs`；`node scripts/lex-v2-migration-dry-run.mjs --source testdata/lex_v2_migration/source.json --target testdata/lex_v2_migration/target-ok.json`；失败路径：`node scripts/lex-v2-migration-dry-run.mjs --source testdata/lex_v2_migration/source.json --target testdata/lex_v2_migration/target-bad.json` | 已有 manifest dry-run 校验器、租户成员 / 数据源 / 连接器同步恢复状态 / 文档 / 手工知识 / FAQ / Wiki 页面 / 权限主体绑定 / 策略 / 模板 / 生成 Agent 摘要 / 样例问题 / 答案反馈记录 / 无答案记录 / 必要商业审计记录 JSON 输出自检、失败 fixture 关键缺失项自检；生成 Agent 校验覆盖模板、知识空间、运行模式、Agent 类型、提示词 / 工具 / 推荐问题指纹、Viewer 运行权限和启用状态，反馈 / 无答案记录校验覆盖会话、消息、用户、知识空间、评分 / 原因 / 指纹和处理状态，仍需真实样本租户导出 / 导入演练 |

## 3. 最新本地验证记录

已执行并通过：

```powershell
go test ./internal/application/service -run Lex
go test ./internal/application/service -run Enterprise
go test ./internal/application/service -run LexCommercialServiceEvaluatePermissionPolicy
go test ./internal/application/repository -run EnterprisePermission
go test ./internal/handler -run LexCommercialHandler_Permissions
go test ./internal/handler -run LexCommercialHandler_AgentTemplates
npm test -- --test-reporter=spec
```

已执行并通过或无匹配业务测试：

```powershell
go test ./internal/application/repository -run LexCommercial
go test ./internal/application/repository -run LexCommercialRepositoryOpsDashboard
go test ./internal/application/repository -run LexCommercialRepositoryListCommercialAudit
go test ./internal/application/repository -run LexCommercialRepositoryListCommercialAuditCombinesOpsFilters
go test ./internal/datasource/connector/filesystem
go test ./internal/datasource/connector/webcrawler
go test ./internal/application/service -run DataSource
go test ./internal/application/service -run DataSourceRetrySyncLog
go test ./internal/application/service -run DataSourceProcessSyncPersistsFailedItemResultAndAudit
go test ./internal/handler -run DataSource
go test ./internal/handler -run DataSourceRetrySyncLog
go test ./internal/types -run Lex
go test ./internal/handler ./internal/handler/session ./internal/middleware ./internal/router -run Lex
bash scripts/lex-v2-dedicated-cloud-check.sh --env-file .env
bash scripts/lex-v2-dedicated-cloud-check.sh --env-file testdata/lex_v2_preflight/dedicated-cloud.env --strict
node scripts/lex-v2-preflight-fixture-check.mjs
node scripts/lex-v2-migration-dry-run.mjs --source testdata/lex_v2_migration/source.json --target testdata/lex_v2_migration/target-ok.json
node scripts/lex-v2-migration-fixture-check.mjs
go run ./cmd/lex-v2-connector-check --output output/lex-v2-connector-check.json
node scripts/lex-v2-connector-report-check.mjs
node scripts/lex-v2-ops-report-check.mjs
node scripts/lex-v2-live-evidence-fixture-check.mjs
node scripts/lex-v2-live-evidence-template-check.mjs
node scripts/lex-v2-live-evidence-staging-pack-check.mjs
node scripts/lex-v2-live-evidence-artifact-check.mjs
node scripts/lex-v2-live-evidence-assemble-check.mjs
node scripts/lex-v2-acceptance-summary.mjs
node scripts/lex-v2-acceptance-summary-check.mjs
```

浏览器级验收已执行并通过：

```powershell
# 当前普通 shell 未安装 playwright 包；本次在 Codex Node REPL 中使用同等逻辑执行，
# 绑定本机 Chrome，并输出截图：
# C:\Users\jiach\Documents\Codex\LexCog-WeKnora\output\playwright\lex-v2-ops-dashboard.png
# C:\Users\jiach\Documents\Codex\LexCog-WeKnora\output\playwright\lex-v2-ops-dashboard-report.json
node scripts/lex-v2-ops-playwright-check.mjs `
  --base-url http://127.0.0.1:5173 `
  --browser-executable "C:\Program Files\Google\Chrome\Application\chrome.exe" `
  --report output/playwright/lex-v2-ops-dashboard-report.json
```

断言覆盖：`V2 知识运营闭环`、`企业权限`、`场景模板库`、`商业审计`、租户 `Acme Legal`、热门文档 `Contract Approval Policy.pdf`、模板 `投标助手`、部门 `Legal`、审计动作 `权限变更`、连接器状态卡片和连接器异常 / 同步中状态，并检查 `.lex-ops-page` 布局尺寸和浏览器控制台无 error。交互报告额外验证：选择租户后按 `tenant_id=7` 加载权限和审计；保存 `user-42` 到 `kb-contract` 的 read/allow 策略；启用 `training` 场景模板；按租户查询商业审计；按 `action=lex.permission_changed`、`outcome=success`、`actor=admin-1` 组合筛选商业审计；运营看板响应包含 `connector_metrics` 中的 `active=1`、`syncing=1`、`error=1` 指标。

报告完整性自检已执行并通过：

```powershell
node --check scripts\lex-v2-ops-report-check.mjs
node scripts\lex-v2-ops-report-check.mjs
```

该脚本校验 `output/playwright/lex-v2-ops-dashboard-report.json` 中的生成时间、截图 PNG 文件、浏览器断言、请求总数，以及租户级看板、模板启用记录、部门 / 项目 / 策略、权限保存、模板启用、审计查询、商业审计动作 / 结果 / 操作者组合筛选、连接器指标响应和用量加载 trace。它用于防止浏览器验收报告缺少关键证据，但不替代真实租户 UI 验收。

连接器验收报告完整性自检已执行并通过：

```powershell
node --check scripts\lex-v2-connector-report-check.mjs
node scripts\lex-v2-connector-report-check.mjs
```

该脚本校验 `output/lex-v2-connector-check.json` 中的五项必需检查：WebCrawler sitemap 展开、WebCrawler 增量同步和失败元数据可见性、文件系统全量 / 增量同步与游标、文件系统 allowlist 边界拒绝、failed / partial 同步日志可重试且生成新 running log / 保留原失败摘要 / 写入重试审计 marker。它用于防止本地样本连接器验收报告缺项，但不替代客户或准生产数据源同步验收。

本地 V2 验收汇总已执行并通过：

```powershell
node --check scripts\lex-v2-acceptance-summary.mjs
node --check scripts\lex-v2-acceptance-summary-check.mjs
node scripts\lex-v2-acceptance-summary.mjs
node scripts\lex-v2-acceptance-summary-check.mjs
```

该脚本生成 `output/lex-v2-acceptance-summary.json`，统一记录 preflight fixture、迁移 fixture、连接器报告、运营看板报告、live evidence checker 正反 fixture 自检、live evidence 待填模板自检、output 路径 staging pack 自检、连接器 / 运营看板现场 observation artifact 规范化自检和 evidence assembler 自检，并把 V2 业务聚焦测试写入 `focused_tests`：企业权限、商业审计、Web + 文件连接器、场景模板 / 知识运营看板相关 Go 测试，以及前端 V2 单测。汇总会把开发阶段和最终验收拆开：`development_phase.status=local-development-pass` 且 `development_phase.blocks_current_development=false` 表示当前开发阶段可以继续推进；`final_acceptance.status=pending-live-evidence` 且 `final_acceptance.blocks_goal_completion=true` 表示最终 V2 completion 仍需要 `output/lex-v2-live-evidence.json` 通过 live gate。剩余 live 缺口会继续以 `missing-live-evidence` 标记，避免把本地开发闭环误判为客户或准生产环境验收。

现场 / 准生产 live 证据包 gate 已新增并通过 checker 自检：

```powershell
node --check scripts\lex-v2-live-evidence-check.mjs
node --check scripts\lex-v2-live-evidence-fixture-check.mjs
node --check scripts\lex-v2-live-evidence-template.mjs
node --check scripts\lex-v2-live-evidence-template-check.mjs
node --check scripts\lex-v2-live-evidence-staging-pack-check.mjs
node --check scripts\lex-v2-live-evidence-connector-artifact.mjs
node --check scripts\lex-v2-live-evidence-ops-artifact.mjs
node --check scripts\lex-v2-live-evidence-artifact-check.mjs
node --check scripts\lex-v2-live-evidence-assemble.mjs
node --check scripts\lex-v2-live-evidence-assemble-check.mjs
node scripts\lex-v2-live-evidence-check.mjs --evidence testdata\lex_v2_live_evidence\live-evidence-ok.json
node scripts\lex-v2-live-evidence-fixture-check.mjs
node scripts\lex-v2-live-evidence-template-check.mjs
node scripts\lex-v2-live-evidence-staging-pack-check.mjs
node scripts\lex-v2-live-evidence-artifact-check.mjs
node scripts\lex-v2-live-evidence-assemble-check.mjs
```

该 gate 要求 `output/lex-v2-live-evidence.json` 在 `customer` 或 `staging` 环境下同时提供 live strict preflight、真实租户迁移 dry-run、真实 WebCrawler / 文件系统同步与 failed / partial 重试、运营看板与后端对账、完整 CGO + DocReader 平台测试复跑五类证据和交付签收。checker 会读取 evidence JSON 和 artifact 内容，拒绝明显 secret-like 值、占位符、preflight `[FAIL]`、迁移 dry-run `ok=false` 或非空 `issues`、连接器零同步 / 缺重试审计、运营指标未对账、全量 Go 测试缺 `CGO_ENABLED=1` / `DocReader` / `PASS` 或包含 `FAIL` 的证据，并要求全量 Go 测试输出包含 V2 关键包 `./internal/application/repository`、`./internal/application/service`、`./internal/handler`、`./internal/handler/session`、`./internal/middleware`、`./internal/router`、`./internal/datasource/connector/webcrawler`、`./internal/datasource/connector/filesystem` 的 `ok` 行；checker 也默认拒绝 evidence 或 artifact 中的 `synthetic: true` / `fixture: true` 标记。migration dry-run summary 必须包含正数的 `tenant_members`、`knowledge_bases`、`data_sources`、`connector_sync_states`、`documents`、`permission_policies`、`template_enablements`、`generated_agents`、`answer_feedback_records`、`no_answer_records`、`commercial_audit_logs`，防止只验证基础租户和数据源而漏掉 V2 权限、模板、生成 Agent、知识运营和商业审计闭环。正式 live evidence 默认要求 `environment.executed_at`、每个 gate 的 `executed_at` 和 `signoff.accepted_at` 均在最近 14 天内，且不得超过当前时间 5 分钟以上；交付窗口经确认更长时可显式传 `--max-age-days`，`--skip-age-check` 只能用于本地 fixture 自检。connector artifact 的 `synced_items` 只能来自真实创建 / 更新 / 删除数量或现场系统明确给出的已同步数量，仅 `items_skipped > 0` 的增量检查不会被当作同步落库证据；ops artifact 的 `qa_count`、`no_answer_count`、`answer_feedback_count` 和 `connector_metrics` 必须同时匹配真实 ops dashboard 响应和后端抽样结果。`scripts/lex-v2-live-evidence-connector-artifact.mjs` 和 `scripts/lex-v2-live-evidence-ops-artifact.mjs` 可把现场脱敏 observation 规范化为 final artifact，并由 `scripts/lex-v2-live-evidence-artifact-check.mjs` 覆盖正反样例；这只减少现场 JSON 手写错误，不替代真实同步、重试、审计查询或后端对账。`scripts/lex-v2-live-evidence-assemble.mjs` 用真实 artifact 路径生成最终 evidence 并立即调用 checker；带 `fixture` / `synthetic` 标记的 artifact 会让 assemble 失败。`scripts/lex-v2-live-evidence-template.mjs` 只生成待填模板，模板默认不能通过 live gate；`scripts/lex-v2-live-evidence-staging-pack-check.mjs` 只验证本地合成 artifact 在 `output` 路径的 packaging 方式，内部显式传 `--allow-synthetic-fixture` 和 `--skip-age-check`，不替代客户或准生产 live evidence；`testdata/lex_v2_live_evidence/*` 只是校验器正反 fixture，不替代真实证据包。

失败同步路径已新增并通过自动化验收：

```powershell
go test ./internal/application/service -run DataSourceProcessSyncPersistsFailedItemResultAndAudit -count=1
go test ./internal/application/service -run DataSource -count=1
```

该测试覆盖连接器返回 error metadata 且全部 item 失败时，`ProcessSync` 会持久化失败 `SyncResult`，将 `SyncLog` 标记为 `failed`，将数据源状态更新为 `error`，不推进 `LastSyncCursor` / `LastSyncAt`，并写入 `lex.connector_synced` 的 failed 商业审计详情。

失败重试 API 已新增并通过自动化验收：

```powershell
go test ./internal/application/service -run DataSourceRetrySyncLog -count=1
go test ./internal/handler -run DataSourceRetrySyncLog -count=1
go test ./internal/application/service -run DataSource -count=1
go test ./internal/handler -run DataSource -count=1
```

该测试覆盖 `RetrySyncLog` 只允许重试 failed / partial 同步日志，基于原数据源创建新的 running `SyncLog` 并入队 `DataSourceSyncPayload`；HTTP `POST /api/v1/datasource/logs/:log_id/retry` 会先校验同步日志所属数据源的租户边界，跨租户失败日志不会触发重试。

同步日志前端重试入口已接入：

- `frontend/src/api/datasource/index.ts` 暴露 `retrySyncLog(logId)`。
- `frontend/src/views/knowledge/settings/DataSourceSyncLogs.vue` 在 failed / partial 日志详情中显示 Admin-only 重试按钮，成功后刷新日志并通知父级列表刷新。
- `frontend/src/views/knowledge/settings/DataSourceSettings.vue` 将当前用户是否可管理数据源传入日志抽屉，Viewer 仅保留只读日志。
- `frontend/src/views/knowledge/settings/DataSourceSyncLogsViewModel.test.ts` 覆盖只有 Admin 且日志为 failed / partial 时才允许显示重试入口。

商业审计组合筛选已新增并通过自动化验收：

```powershell
go test ./internal/application/repository -run LexCommercialRepositoryListCommercialAuditCombinesOpsFilters -count=1
go test ./internal/application/repository -run LexCommercialRepositoryListCommercialAudit -count=1
```

该测试覆盖运营后台常用组合筛选：租户、动作、结果、操作者、目标类型、目标 ID、知识空间 ID 和 `[started_at, ended_at)` 时间窗口同时生效，并排除跨租户、错知识空间、错结果、错操作者、错动作和窗口外审计记录。

企业权限部门 / 项目主体评估已新增并通过自动化验收：

```powershell
go test ./internal/application/service -run LexCommercialServiceEvaluatePermissionPolicy -count=1
go test ./internal/middleware -run Lex -count=1
```

该测试覆盖部门和项目策略主体参与企业权限评估、项目 `deny` 优先于部门 / 项目 `allow`、`manage` 可覆盖 `write`，并验证权限中间件会把 context 中的部门 / 项目 ID 传递给策略 evaluator。

当前环境限制：

- `go test ./...` 或包含 sqlite / pg_query 的完整包测试会因 `CGO_ENABLED=0` 出现 `go-sqlite3 requires cgo to work` 或 `pg_query parser requires cgo`。
- 设置 `CGO_ENABLED=1` 后当前 PATH 中没有可用 C 编译器，错误为 `cgo: C compiler "gcc" not found`。
- `docreader/client` 集成测试需要 `localhost:50051` 的 DocReader 服务，当前本机未启动该服务。
- Windows 当前依赖解析中，`sqlite-vec-go-bindings` 和 `duckdb-go-bindings` 相关包存在 build constraints，需在匹配的构建环境复跑。
- 当前网络 / DNS 环境会把 `example.com` 解析到 restricted IP，导致部分 SSRF 安全测试的期望原因与实际原因不同。
- 因此全量 Go 测试需要在安装 C 编译器、启用 CGO、启动必要服务并具备稳定 DNS 的验收环境中复跑，不能作为当前环境下的完成证据。

## 4. 剩余缺口

优先级从高到低：

1. 在具备 CGO 的环境复跑 sqlite 相关完整 Go 测试，确认迁移和 repository 聚合不受数据库方言影响。
2. 在客户或准生产环境执行 `scripts/lex-v2-dedicated-cloud-check.sh --live --strict`，确认数据库、Docker Compose、App health 和专属云隔离配置；当前仅有 `testdata/lex_v2_preflight/dedicated-cloud.env` 的静态 strict fixture 通过。
3. 用真实样本租户生成 source / target manifest，并通过 `scripts/lex-v2-migration-dry-run.mjs` 验证迁移一致性。
4. 用客户或准生产数据源执行 WebCrawler + 文件系统连接器的真实同步结果落库、现场失败重试和同步日志对账验收。
5. 在真实租户数据上补一轮 LexOpsDashboard 交互验收：租户筛选、权限配置、模板启用、看板切换、审计筛选，并与真实后端审计记录对账。
6. 将上述 live 证据写入 `output/lex-v2-live-evidence.json`，并通过 `node scripts/lex-v2-live-evidence-check.mjs --evidence output/lex-v2-live-evidence.json`。

## 5. 最终 completion audit 门槛

只有同时满足以下条件，才能把 V2 目标标记为完成：

- 本矩阵所有 V2 要求都有代码、测试或运行验收证据。
- 所有剩余缺口关闭或明确被用户调整出当前 V2 范围。
- 后端聚焦测试、前端测试、公开口径扫描和具备 CGO 的数据库相关测试通过。
- 至少完成一次浏览器级 LexCog V2 运营后台验收。
- 至少完成一次专属云部署检查和迁移 dry-run 或样本租户演练。
- `output/lex-v2-live-evidence.json` 通过 live 证据包 gate；合成 fixture 不能作为最终完成证据。
