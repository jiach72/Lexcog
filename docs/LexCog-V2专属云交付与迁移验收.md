# LexCog V2 专属云交付与迁移验收

本文档用于补齐 LexCog V2 的专属云交付闭环：环境说明、部署步骤、客户级资源隔离、基础监控与备份、SaaS 到专属云迁移方案，以及验收检查表。

适用范围：

- V2 企业版客户的专属云部署。
- 从 SaaS 在线版升级到专属云的迁移评估和验收。
- 交付、运维、实施、客户 IT 和安全团队的联合验收。

不适用范围：

- 完全内网私有化、混合云多区域容灾和客户自建模型网关深度改造。这些属于 V3 交付范围。

## 1. 标准环境说明

### 1.1 部署拓扑

LexCog V2 专属云最小拓扑包含：

| 组件 | 用途 | V2 验收要求 |
| --- | --- | --- |
| `frontend` | LexCog 工作台、运营后台、知识空间配置、连接器凭证 UI | 可访问登录页、知识工作台和运营后台 |
| `app` | API、认证、RBAC、商业审计、套餐用量、知识库、会话问答、连接器调度 | 健康检查通过，核心 API 可用 |
| `docreader` | 文档解析和格式转换 | 可处理验收样本文档 |
| PostgreSQL / ParadeDB | 业务数据、知识索引、审计、LexCog V2 表 | 迁移完成，V2 表存在 |
| Redis | 异步任务、队列和缓存 | 任务队列可入队和消费 |
| 对象存储 | 原始文档、解析产物和附件 | 上传、下载、预览链路可用 |
| 向量库 | 语义检索 | 样例知识空间可检索 |
| Langfuse 或等效 tracing | 模型调用和链路观测 | 问答请求可产生 trace 或日志 |

### 1.2 推荐资源

| 规模 | 用户数 | 知识空间 | 文档量 | 推荐配置 |
| --- | ---: | ---: | ---: | --- |
| Pilot | 50 以下 | 10 以下 | 10 GB 以下 | 4 vCPU / 16 GB RAM / 200 GB SSD |
| Department | 200 以下 | 50 以下 | 100 GB 以下 | 8 vCPU / 32 GB RAM / 1 TB SSD |
| Enterprise | 1000 以下 | 200 以下 | 1 TB 以下 | 16 vCPU / 64 GB RAM / 独立数据库与对象存储 |

容量估算必须同时考虑：

- 原始文件体积。
- 解析后的文本和切片。
- 向量索引体积。
- 审计日志和问答历史留存周期。
- 备份保留副本数量。

### 1.3 必需配置

交付前必须确认以下配置项：

| 配置 | 验收口径 |
| --- | --- |
| `SYSTEM_AES_KEY` | 已设置且交付后不得随意轮换，否则历史凭证无法解密 |
| `WEKNORA_TENANT_ENABLE_RBAC` | 必须为 `true`，企业权限 enforcement 不得以 observe / bypass 模式交付 |
| 数据库连接 | 使用专属数据库或专属 schema，不与其他客户混用 |
| Redis 前缀 | 每个客户环境使用独立前缀或独立实例；`REDIS_PREFIX` 不得使用 `stream:`、demo / test / dev / local / default 等共享命名空间，必须以客户环境为标识并以 `:` 结尾 |
| 对象存储 bucket | 每个客户独立 bucket 或独立路径前缀 |
| 存储 allow list | `STORAGE_ALLOW_LIST` 必须包含当前 `STORAGE_TYPE`，避免主存储在交付配置中被禁用 |
| 模型服务 | 明确在线模型、本地模型或客户侧模型服务边界 |
| 审计留存 | 明确保留天数、查询权限和导出责任；`WEKNORA_AUDIT_RETENTION_DAYS` 必须为正整数 |
| 备份策略 | 明确 RPO、RTO、备份频率和恢复演练责任；`LEXCOG_BACKUP_POLICY` 必须描述真实备份策略，`LEXCOG_RPO` / `LEXCOG_RTO` 必须为正数时长，如 `15m`、`4h`、`1d` |

## 2. 部署步骤

### 2.1 交付前检查

1. 确认客户部署方式为 V2 专属云。
2. 确认域名、证书、网络白名单和访问入口。
3. 确认数据库、Redis、对象存储、向量库和模型服务连接信息。
4. 确认 `SYSTEM_AES_KEY`、JWT、对象存储密钥、模型密钥和第三方连接器密钥的交付方式。
5. 确认客户首批业务场景、知识空间、管理员账号、验收问题集和权限边界。

自动化预检：

```powershell
# 静态预检：检查配置、V2 迁移、资源隔离和交付文档
bash scripts/lex-v2-dedicated-cloud-check.sh --env-file .env

# 带本机连通性预检：额外检查 Docker Compose、App health 和 PostgreSQL
bash scripts/lex-v2-dedicated-cloud-check.sh --env-file .env --live --app-url http://localhost:8080

# 严格模式：将 warning 也视为交付阻断
bash scripts/lex-v2-dedicated-cloud-check.sh --env-file .env --strict

# 静态 strict-positive fixture：使用合成配置验证 strict 规则可完全通过
bash scripts/lex-v2-dedicated-cloud-check.sh --env-file testdata/lex_v2_preflight/dedicated-cloud.env --strict

# 本地 fixture 自检：验证 strict-positive 通过，并验证缺 DB 密码 / 短 AES key 会被拦截
node scripts/lex-v2-preflight-fixture-check.mjs

# 现场 / 准生产证据包校验：交付验收时用真实证据替换 output/lex-v2-live-evidence.json
node scripts/lex-v2-live-evidence-template.mjs `
  --output output/lex-v2-live-evidence.json `
  --environment-name lexcog-v2-staging `
  --environment-type staging `
  --tenant-slug acme-legal `
  --owner delivery@example.com
node scripts/lex-v2-live-evidence-check.mjs --evidence output/lex-v2-live-evidence.json

# 已收集真实 artifact 后，也可以直接 assemble 并校验最终 evidence：
node scripts/lex-v2-live-evidence-assemble.mjs `
  --output output/lex-v2-live-evidence.json `
  --environment-name lexcog-v2-staging `
  --environment-type staging `
  --tenant-slug acme-legal `
  --owner delivery@example.com `
  --preflight-artifact output/live-evidence/live-preflight.txt `
  --migration-artifact output/live-evidence/migration-dry-run.json `
  --connector-artifact output/live-evidence/connector-sync-and-retry.json `
  --ops-artifact output/live-evidence/ops-reconciliation.json `
  --full-go-test-artifact output/live-evidence/full-go-test.txt
```

专属云正式交付前，客户或准生产环境脚本必须无 `FAIL`。`WARN` 项需要逐条确认；涉及示例密钥、未禁用开放注册等项，应在上线前消除或写入双方确认的风险接受记录。企业权限 enforcement 未开启、审计留存天数为空、为 0 或非数字、`REDIS_PREFIX` 缺失 / 使用共享示例前缀 / 不满足客户环境命名、`STORAGE_ALLOW_LIST` 不包含当前 `STORAGE_TYPE`、缺少真实备份策略或 RPO / RTO 格式非法，均为 `FAIL`，不能以风险接受替代。`testdata/lex_v2_preflight/dedicated-cloud.env` 只用于本地静态 strict-positive 验收，不可替代客户现场配置检查。

### 2.1.1 现场证据包

V2 最终验收需要在客户或准生产环境生成 `output/lex-v2-live-evidence.json`。该文件只记录证据索引和签收信息，不记录密钥、文件正文或客户敏感业务内容。

证据包必须覆盖五个 gate：

| Gate | 必需证据 |
| --- | --- |
| `customer_or_staging_live_preflight` | `bash scripts/lex-v2-dedicated-cloud-check.sh --env-file .env --live --strict` 的输出或日志归档 |
| `real_tenant_migration_dry_run` | 真实样本租户 source / target manifest 和 `node scripts/lex-v2-migration-dry-run.mjs --source ... --target ... --json` 结果 |
| `real_connector_sync_and_retry` | 真实 WebCrawler 与文件系统同步记录，以及 failed / partial 日志重试后的新同步日志和审计记录 |
| `real_ops_dashboard_backend_reconciliation` | 运营看板截图 / API trace 与后端审计、反馈、无答案和连接器指标抽样对账记录 |
| `full_cgo_docreader_platform_test_rerun` | `CGO_ENABLED=1 go test ./...` 在具备 C 编译器、DocReader、平台 bindings 和稳定 DNS 的环境中的完整输出 |

`lex-v2-live-evidence-check.mjs` 会读取 artifact 内容做最低限度校验：

- evidence JSON 和所有 artifact 不得包含明显 secret-like 值，例如 `JWT_SECRET=...`、`SYSTEM_AES_KEY=...`、`DB_PASSWORD=...`、`token=...`、`api_key=...` 或 private key 块；现场证据只能保留脱敏摘要、命令和可复查计数。
- evidence JSON 和所有 artifact 不得保留 `TODO`、`TBD`、`missing-live-evidence`、`<missing>`、`replace me` 等占位内容；模板必须在真实证据填充完成后才能改为 `pass`。
- preflight artifact 不得包含 `[FAIL]`，且必须体现 `--live`、`--strict` 和 `Preflight completed with 0 warning(s)`。
- migration dry-run artifact 必须是 JSON，且 `ok=true`、`issues=[]`，并包含正数的 `tenant_members`、`knowledge_bases`、`data_sources`、`connector_sync_states`、`documents`、`permission_policies`、`template_enablements`、`generated_agents`、`answer_feedback_records`、`no_answer_records`、`commercial_audit_logs` 计数，用于证明迁移覆盖 V2 企业权限、连接器、场景模板、生成 Agent、知识运营反馈和商业审计闭环。
- connector artifact 必须是 JSON，且 WebCrawler / 文件系统真实同步均为 `pass` 且 `synced_items > 0`；`synced_items` 只能来自真实创建 / 更新 / 删除数量或现场系统明确给出的已同步数量，不能把仅 `items_skipped > 0` 的增量检查当作同步落库证据；failed / partial 重试必须生成新的 `running` 同步日志和 `lex.connector_retry` 审计 marker。
- ops reconciliation artifact 必须是 JSON，且看板、后端对账和审计筛选均为 `pass`；后端对账至少覆盖 `qa_count`、`no_answer_count`、`answer_feedback_count`、`connector_metrics`，且这些字段必须同时匹配真实 `ops_dashboard_response` 和后端抽样结果。
- full Go test artifact 必须体现 `CGO_ENABLED=1 go test ./...`、`DocReader` 和 `PASS`，且不得包含 `FAIL`；输出中必须包含 V2 关键包的 `ok` 行：`./internal/application/repository`、`./internal/application/service`、`./internal/handler`、`./internal/handler/session`、`./internal/middleware`、`./internal/router`、`./internal/datasource/connector/webcrawler`、`./internal/datasource/connector/filesystem`。
- 默认 live checker 会拒绝 evidence 或 artifact 中的 `synthetic: true` / `fixture: true` 标记；只有本地校验器自检可以显式传 `--allow-synthetic-fixture`，正式交付验收不得使用该开关。
- 默认 live checker 要求 `environment.executed_at`、每个 gate 的 `executed_at` 和 `signoff.accepted_at` 都在最近 14 天内，且不得超过当前时间 5 分钟以上；正式验收如需调整窗口，只能使用 `--max-age-days <天数>` 明确记录，不得使用 `--skip-age-check`。`--skip-age-check` 仅用于本地 fixture 自检。

真实环境中，连接器和运营看板 artifact 可以先采集脱敏 observation JSON，再由脚本规范化为 live gate 要求的 artifact。observation 不得包含密钥、token、原始文档正文或客户敏感业务正文，只保留状态、计数、脱敏 ID 和审计 action：

```powershell
# 由真实 WebCrawler / filesystem 同步日志、重试日志和审计查询结果生成 connector artifact
node scripts/lex-v2-live-evidence-connector-artifact.mjs `
  --input output/live-evidence/raw-connector-observations.json `
  --output output/live-evidence/connector-sync-and-retry.json

# 由真实 ops-dashboard API、后端抽样对账和审计筛选响应生成 ops reconciliation artifact
node scripts/lex-v2-live-evidence-ops-artifact.mjs `
  --input output/live-evidence/raw-ops-observations.json `
  --output output/live-evidence/ops-reconciliation.json `
  --tenant-id 7 `
  --audit-action lex.permission_changed `
  --audit-outcome success `
  --audit-actor admin-1

# 本地正反 observation fixture 自检，证明规范化脚本能拒绝零同步、未重试和未对账证据
node scripts/lex-v2-live-evidence-artifact-check.mjs
```

校验命令：

```powershell
node scripts/lex-v2-live-evidence-template.mjs `
  --output output/lex-v2-live-evidence.json `
  --environment-name lexcog-v2-staging `
  --environment-type staging `
  --tenant-slug acme-legal `
  --owner delivery@example.com

node scripts/lex-v2-live-evidence-check.mjs --evidence output/lex-v2-live-evidence.json

# 如客户交付窗口经双方确认超过默认 14 天，可显式调整最大证据年龄
node scripts/lex-v2-live-evidence-check.mjs `
  --evidence output/lex-v2-live-evidence.json `
  --max-age-days 30

# 已收集真实 artifact 后，也可以直接 assemble 并校验最终 evidence：
node scripts/lex-v2-live-evidence-assemble.mjs `
  --output output/lex-v2-live-evidence.json `
  --environment-name lexcog-v2-staging `
  --environment-type staging `
  --tenant-slug acme-legal `
  --owner delivery@example.com `
  --preflight-artifact output/live-evidence/live-preflight.txt `
  --migration-artifact output/live-evidence/migration-dry-run.json `
  --connector-artifact output/live-evidence/connector-sync-and-retry.json `
  --ops-artifact output/live-evidence/ops-reconciliation.json `
  --full-go-test-artifact output/live-evidence/full-go-test.txt

# checker 自身的合成正反 fixture，只用于证明校验规则有效，不可作为客户现场证据
node scripts/lex-v2-live-evidence-fixture-check.mjs
node scripts/lex-v2-live-evidence-template-check.mjs
node scripts/lex-v2-live-evidence-staging-pack-check.mjs
node scripts/lex-v2-live-evidence-artifact-check.mjs
node scripts/lex-v2-live-evidence-assemble-check.mjs
```

模板生成器只创建待填骨架，所有 gate 默认仍为 `missing-live-evidence`；生成后的空模板必须无法通过 `lex-v2-live-evidence-check.mjs`。`lex-v2-live-evidence-connector-artifact.mjs` 和 `lex-v2-live-evidence-ops-artifact.mjs` 只把真实脱敏 observation 规范化成最终 artifact，不会替代现场同步、重试、审计查询或后端对账。`lex-v2-live-evidence-assemble.mjs` 用真实 artifact 路径生成最终 evidence，并复用 `lex-v2-live-evidence-check.mjs` 立即校验输出；如果 artifact 带有 `fixture: true` 或 `synthetic: true`，assemble 会因严格 checker 失败。正式证据包默认必须在最近 14 天内完成采集、gate 执行和签收；`--max-age-days` 只能用于双方确认的更长交付窗口，`--skip-age-check` 只允许本地 fixture 自检使用。`lex-v2-live-evidence-staging-pack-check.mjs` 会把合成 artifact 复制到 `output/live-evidence-staging-fixture/`，生成 `output/lex-v2-live-evidence.staging-fixture.json`，用于验证非 `testdata` 路径的证据包 packaging；它仍然是本地合成 dry-run，不是客户或准生产 live evidence，且默认 checker 会拒绝，只有自检脚本内部显式传 `--allow-synthetic-fixture` 和 `--skip-age-check` 才能通过。只有真实证据包通过 `lex-v2-live-evidence-check.mjs`，才能把本地 `missing-live-evidence` 缺口关闭。`testdata/lex_v2_live_evidence/*` 是校验器 fixture，不得用于最终交付签收。

### 2.2 初始化

建议顺序：

```powershell
# 1. 检查配置文件
Get-Content .\config\config.yaml

# 2. 启动依赖服务
docker compose up -d postgres redis docreader

# 3. 启动 LexCog 服务
docker compose up -d app frontend

# 4. 查看服务状态
docker compose ps
```

验收标准：

- `app`、`frontend`、`docreader` 处于 running 状态。
- 服务日志没有数据库迁移失败、凭证解密失败、对象存储连接失败或模型配置失败。
- 服务启动后已执行最新数据库迁移，包含 `000062_lex_v2_product_loop`。

### 2.3 V2 表与路由检查

必须验证以下 V2 能力可访问：

| 能力 | 后端证据 | 前端证据 |
| --- | --- | --- |
| 企业权限策略 | `lex_permission_departments`、`lex_permission_projects`、`lex_permission_subject_memberships`、`lex_permission_policies` | 运营后台可配置部门、项目、用户主体绑定、策略 |
| 场景模板启用 | `lex_agent_template_enablements` | 运营后台可查看并启用模板 |
| 知识运营看板 | `/api/v1/lex/admin/ops-dashboard` | 运营后台展示问答、反馈、引用、解析、连接器指标 |
| 商业审计 | `/api/v1/lex/admin/audit-logs` | 可按租户、用户、动作、结果查询 |
| 连接器产品化 | `/api/v1/data-sources` 与同步日志接口；`POST /api/v1/datasource/logs/:log_id/retry` 支持 failed / partial 日志重试 | 数据源编辑器可配置 WebCrawler / 文件系统参数；管理员可在同步日志抽屉中重试 failed / partial 日志 |

## 3. 客户级资源隔离

V2 专属云必须同时满足运行环境隔离和业务数据隔离。

| 层级 | 隔离要求 | 验收方式 |
| --- | --- | --- |
| 入口 | 客户独立域名或独立路径入口 | 访问日志只出现该客户入口 |
| 认证 | 客户独立租户、管理员和成员列表 | 跨租户账号不能读取客户知识空间 |
| 数据库 | 独立数据库、schema 或专属实例 | 查询租户数据只返回客户范围 |
| 对象存储 | 独立 bucket 或客户前缀 | 文档下载 URL 不暴露其他客户路径 |
| Redis | 独立实例或前缀 | 队列 key 不与其他客户混用 |
| 向量索引 | 独立 collection / index / store group | 检索结果只来自授权知识空间 |
| 审计 | 客户审计日志按租户隔离 | 审计查询不返回其他租户记录 |

企业权限映射：

| 客户概念 | LexCog V2 映射 |
| --- | --- |
| 部门 | `lex_permission_departments` |
| 项目 | `lex_permission_projects` |
| 用户 / 角色 / 部门成员 | `subject_type` + `subject_id`，用户到部门 / 项目的绑定记录在 `lex_permission_subject_memberships` |
| 知识空间 / 文档 | `resource_type` + `resource_id` |
| 可读 / 可编辑 / 管理 | `permission` |
| 显式拒绝 | `effect = deny`，优先于 allow |

## 4. 基础监控与备份

### 4.1 监控

V2 专属云至少监控：

- API 可用性、P95 响应时间、5xx 错误率。
- 文档解析任务成功率、失败率和积压数。
- 问答请求量、无答案率、引用完整率。
- 模型调用次数、失败率、耗时和成本指标。
- 连接器同步状态、失败原因和重试次数。
- 数据库、Redis、对象存储和向量库容量。

### 4.2 备份

| 对象 | 建议频率 | 恢复验收 |
| --- | --- | --- |
| PostgreSQL / ParadeDB | 每日全量 + 关键客户可加 WAL / PITR | 恢复后租户、知识空间、审计、模板配置存在 |
| 对象存储 | 每日快照或版本保留 | 恢复后样本文档可下载、预览和重新解析 |
| 向量索引 | 优先重建，必要时快照 | 恢复后样例问题检索命中一致 |
| 配置和密钥 | 每次变更后备份 | 恢复环境可解密连接器凭证 |

恢复演练至少包含：

1. 恢复数据库。
2. 恢复对象存储样本文档。
3. 重建或恢复向量索引。
4. 使用验收问题集执行问答。
5. 查询审计日志确认恢复后的操作被记录。

## 5. SaaS 到专属云迁移方案

### 5.1 迁移对象

默认迁移：

- 租户基础信息和套餐状态。
- 用户、成员、角色和企业权限策略。
- 知识空间结构、配置和场景模板启用记录。
- 原始文档、手工知识、FAQ、Wiki 页面和解析配置。
- 样例问题、答案反馈、无答案问题和运营指标。
- 商业审计策略和必要审计记录。

默认不直接迁移：

- 运行中异步任务。
- 临时缓存。
- 可在目标环境重建的向量索引。
- 已失效或无法解密的连接器凭证。

### 5.2 迁移步骤

1. 冻结迁移窗口，暂停源 SaaS 租户的大批量导入和连接器同步。
2. 导出源租户清单：租户、成员、知识空间、文档、FAQ、Wiki、模板、权限策略、样例问题和反馈数据。
3. 导出原始文件和对象存储引用。
4. 在专属云创建目标租户，写入套餐、成员、权限、模板和知识空间结构。
5. 导入原始文件和知识内容。
6. 在目标环境重新解析和重建向量索引。
7. 配置 WebCrawler / 文件系统等优先连接器凭证。
8. 运行验收问题集，对比核心问答、引用来源、权限拦截和审计记录。
9. 客户确认后切换入口，解冻连接器同步。

### 5.3 迁移 dry-run manifest

迁移前后各生成一份 manifest，用于自动比较关键业务对象。manifest 不是数据库 dump，不包含密钥和文件正文，只记录验收所需的稳定字段：

| 字段 | 说明 |
| --- | --- |
| `tenant` | 租户 slug、名称和迁移识别信息 |
| `subscription` | 套餐、配额和有效期 |
| `tenant_members` | 租户成员、邮箱、角色和状态 |
| `knowledge_bases` | 知识空间 ID、名称、类型、说明和关键配置 |
| `data_sources` | WebCrawler / 文件系统等数据源的知识空间、类型、同步策略、范围指纹和凭证配置状态 |
| `connector_sync_states` | 数据源最近同步状态、游标指纹、最近日志状态、是否可重试和失败摘要，用于确认迁移后可从正确位置恢复增量同步 |
| `documents` | 文档 ID、所属知识空间、标题、来源类型、校验和、解析状态 |
| `manual_knowledge_items` | 手工知识 ID、所属知识空间、标题、内容指纹、标签指纹和解析状态 |
| `faq_entries` | FAQ 条目 ID、所属知识空间、标准问题、答案指纹、相似问指纹、标签指纹、启用和推荐状态 |
| `wiki_pages` | Wiki 页面 ID、所属知识空间、slug、标题、页面类型、发布状态、内容指纹和来源引用指纹 |
| `permission_subject_memberships` | 用户到部门 / 项目的企业权限主体绑定 |
| `permission_policies` | 企业权限策略，包含主体、资源、权限和 allow / deny |
| `template_enablements` | 场景模板启用记录，包含模板、知识空间、Agent 和状态 |
| `generated_agents` | 场景模板生成的 Agent 摘要，包含名称、运行模式、Agent 类型、模板、知识空间、提示词 / 工具 / 推荐问题指纹、Viewer 可运行状态和启用状态；不记录原始提示词或完整配置 |
| `sample_questions` | 验收问题、期望引用和最近一次结果 |
| `answer_feedback_records` | 答案反馈记录摘要，包含用户、会话、助手消息、知识空间、评分、原因、评论指纹和是否兜底；不记录评论正文 |
| `no_answer_records` | 无答案记录摘要，包含用户、会话、助手消息、知识空间、问题指纹、兜底原因和处理状态；不记录问题或回答正文 |
| `commercial_audit_logs` | 必要商业审计记录摘要，包含动作、结果、操作者、目标和知识空间 |
| `ops_metrics` | 无答案、反馈、启用模板等运营指标摘要 |

校验命令：

```powershell
# 通过样例
node scripts/lex-v2-migration-dry-run.mjs `
  --source testdata/lex_v2_migration/source.json `
  --target testdata/lex_v2_migration/target-ok.json

# 失败样例，验证脚本能识别缺失知识空间、权限、模板和文档差异
node scripts/lex-v2-migration-dry-run.mjs `
  --source testdata/lex_v2_migration/source.json `
  --target testdata/lex_v2_migration/target-bad.json

# 输出 JSON，便于 CI 或交付系统采集
node scripts/lex-v2-migration-dry-run.mjs `
  --source source-manifest.json `
  --target target-manifest.json `
  --json

# 本地 fixture 自检：同时验证 target-ok 通过、JSON 可解析、target-bad 失败且包含关键缺失项
node scripts/lex-v2-migration-fixture-check.mjs
```

校验结果说明：

- 缺失租户成员、知识空间、数据源、连接器同步恢复状态、文档、手工知识、FAQ、Wiki 页面、权限主体绑定、权限策略、模板启用、生成 Agent 摘要、样例问题、答案反馈记录、无答案记录、必要商业审计记录，或套餐降级，均为 `FAIL`。
- 专属云重建向量库、迁移对象存储、重新创建 Agent 或重新写入运营记录导致的 `vector_store_id`、`storage_provider`、`template_enablements.agent_id`、`generated_agents.id`、`answer_feedback_records.id` 或 `no_answer_records.id` 差异为 `WARN`，需交付人员确认。
- `generated_agents.prompt_fingerprint`、`allowed_tools_fingerprint`、`suggested_prompt_fingerprint`、`agent_mode`、`agent_type`、`knowledge_base_id`、`runnable_by_viewer` 或 `status` 差异为 `FAIL`；这些字段用于证明模板生成的 Agent 仍保留提示词契约、知识空间绑定、工具边界和运行权限。
- `answer_feedback_records.comment_fingerprint`、`rating`、`reason`、`is_fallback` 或 `no_answer_records.question_fingerprint`、`fallback_reason`、`status` 差异为 `FAIL`；这些字段用于证明迁移后知识运营看板的反馈和无答案闭环可追溯到同一批业务问题。
- `connector_sync_states.cursor_fingerprint` 和 `latest_failure` 差异为 `FAIL`；若目标环境需要主动清空游标并全量重扫，必须在正式迁移计划中显式移除该数据源的增量恢复要求，而不是让 dry-run 静默通过。
- `WARN` 不阻断 dry-run 通过，但必须在迁移记录中说明原因。

### 5.4 迁移一致性验收

迁移后必须逐项确认：

| 项目 | 验收标准 |
| --- | --- |
| 知识空间结构 | 名称、类型、说明、配置和数量与源租户一致 |
| 文档 | 样本文档可下载、预览、重新解析和检索 |
| 权限策略 | 授权用户可访问，未授权用户不可检索、查看或引用 |
| 场景模板 | 已启用模板仍绑定目标知识空间和 Agent |
| 样例问题 | 核心问题能给出可引用答案 |
| 运营数据 | 无答案问题、反馈问题和热门文档可在看板展示 |
| 商业审计 | 迁移后登录、问答、引用查看、下载、导出和权限变更有记录 |

## 6. V2 验收清单

### 6.1 企业权限

- [ ] 管理员可创建部门、项目和文档级权限策略。
- [ ] `deny` 策略优先于 `allow` 策略。
- [ ] 无权限用户无法检索、查看或引用未授权文档。
- [ ] 权限变更写入商业审计。

### 6.2 商业审计

- [ ] 可按租户、用户、知识空间、时间、操作类型和结果查询审计记录。
- [ ] 问答、引用查看、下载、导出、套餐调整、管理员代操作和连接器同步写入审计。
- [ ] 审计查询不会跨租户泄露。

### 6.3 Web + 文件连接器

- [ ] WebCrawler 只抓取允许域名，阻止内网、危险协议和越权重定向。
- [ ] 文件系统连接器只读取 allowlist 根目录，跳过越权软链接。
- [ ] 增量同步能跳过未变化资源。
- [ ] 同步失败原因可在同步日志中查看。
- [ ] 管理员可从 failed / partial 同步日志触发重试，Viewer 只能查看日志。

### 6.4 场景模板库

- [ ] 管理员可查看投标、研发、培训、专家经验助手模板。
- [ ] 管理员可将模板绑定到指定知识空间。
- [ ] 启用后生成的 Agent 保留提示词、知识空间绑定和验收问题集。

### 6.5 知识运营看板

- [ ] 看板展示问答量、无答案率、引用完整率、解析失败率和连接器状态。
- [ ] 看板展示热门文档和反馈问题。
- [ ] 管理员能基于看板定位知识缺口并补充资料。

### 6.6 专属云部署

- [ ] 环境说明、部署步骤、监控、备份和责任边界已交付。
- [ ] 客户级资源隔离通过抽样检查。
- [ ] 备份恢复演练至少通过一次。
- [ ] SaaS 到专属云迁移流程通过样本租户验证。

## 7. 本地验证命令

当前仓库可用以下命令验证 V2 代码路径：

```powershell
# V2 专属云环境静态预检
bash scripts/lex-v2-dedicated-cloud-check.sh --env-file .env

# 合成专属云配置 strict 验收样例
bash scripts/lex-v2-dedicated-cloud-check.sh --env-file testdata/lex_v2_preflight/dedicated-cloud.env --strict
node scripts/lex-v2-preflight-fixture-check.mjs

# 前端 V2 view model 和运营台相关单测
cd frontend
npm test -- --test-reporter=spec

# 后端 V2 商业服务、企业权限、连接器产品化聚焦测试。
# DataSource service 覆盖 ManualSync 入队审计和 ProcessSync worker 成功同步结果 / cursor / 审计持久化。
# DataSource handler / frontend 覆盖同步日志租户隔离、失败重试 API 和 Admin-only 前端重试入口。
cd ..
go test ./internal/application/service -run Lex
go test ./internal/application/service -run Enterprise
go test ./internal/application/service -run LexCommercialServiceEvaluatePermissionPolicy
go test ./internal/application/repository -run EnterprisePermission
go test ./internal/handler -run LexCommercialHandler_Permissions
go test ./internal/handler -run LexCommercialHandler_AgentTemplates
go test ./internal/application/service -run DataSource
go test ./internal/application/service -run DataSourceRetrySyncLog
go test ./internal/application/service -run DataSourceProcessSyncPersistsFailedItemResultAndAudit
go test ./internal/handler ./internal/handler/session ./internal/middleware ./internal/router -run Lex
go test ./internal/handler -run DataSource
go test ./internal/handler -run DataSourceRetrySyncLog
go test ./internal/application/repository -run LexCommercial
go test ./internal/application/repository -run LexCommercialRepositoryOpsDashboard
go test ./internal/application/repository -run LexCommercialRepositoryListCommercialAudit
go test ./internal/application/repository -run LexCommercialRepositoryListCommercialAuditCombinesOpsFilters
go test ./internal/datasource/connector/filesystem
go test ./internal/datasource/connector/webcrawler
go test ./internal/types -run Lex
node scripts/lex-v2-migration-fixture-check.mjs

# 本地样本连接器验收：覆盖 WebCrawler sitemap / 增量 / 失败可观测，
# 以及文件系统 allowlist / 扩展名过滤 / 增量游标。
go run ./cmd/lex-v2-connector-check --output output/lex-v2-connector-check.json

# 连接器验收报告完整性校验：
# 校验四项必需 check、pass summary 和关键 details marker。
node scripts/lex-v2-connector-report-check.mjs

# 知识运营后台浏览器报告完整性校验：
# 校验截图、四项交互断言、租户级看板 / 权限 / 模板 / 审计 API trace。
node scripts/lex-v2-ops-report-check.mjs

# 现场 / 准生产 live 证据包校验：
node scripts/lex-v2-live-evidence-template.mjs --output output/lex-v2-live-evidence.json
node scripts/lex-v2-live-evidence-check.mjs --evidence output/lex-v2-live-evidence.json
node scripts/lex-v2-live-evidence-fixture-check.mjs
node scripts/lex-v2-live-evidence-template-check.mjs
node scripts/lex-v2-live-evidence-staging-pack-check.mjs
node scripts/lex-v2-live-evidence-artifact-check.mjs
node scripts/lex-v2-live-evidence-assemble-check.mjs
```

注意：

- 本地完整 sqlite / pg_query 相关测试需要 `CGO_ENABLED=1` 且 PATH 中存在可用 C 编译器。
- `go test ./...` 还依赖 DocReader 服务、匹配当前平台的 sqlite-vec / duckdb bindings，以及稳定 DNS / 网络解析。
- 如果当前环境缺少 C 编译器、未启动 DocReader 或平台绑定不可用，相关失败属于环境失败，不代表 V2 业务聚焦测试失败。
