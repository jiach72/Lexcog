# LexCog-WeKnora 生产就绪交叉验证报告

**审计日期**: 2026-06-21  
**审计范围**: 当前工作区、`PRODUCTION_READINESS_AUDIT.md`、Docker Compose、Helm、Go 后端、Vue 前端、CI 与上线验收脚本  
**当前分支 / 提交**: `codex/lexcog-local-hardening-v1-v2-closure` / `af712c6`  
**结论**: 当前项目代码已有生产化基础，但当前工作区配置和验证证据不具备直接上生产条件。

---

## 1. 总体判断

项目可以进入受控 staging / 专属云验收准备阶段，但不能基于当前 `.env`、当前依赖状态和当前测试证据直接上线生产。

阻塞生产的核心原因不是单一代码缺陷，而是以下几类证据同时不满足：

1. 当前 `.env` 和 Compose 渲染结果仍包含示例密钥、默认密码和开放注册配置。
2. 专属云预检脚本失败，且失败项直接覆盖 RBAC、审计留存、备份、RPO/RTO、存储白名单等上线硬门槛。
3. 前端生产依赖存在可修复漏洞，包含 high 级别生产依赖漏洞。
4. 当前本机环境无法给出后端全量测试通过证明，原因包含 `CGO_ENABLED=0`、缺少 `gcc`、SQLite / pg_query / DuckDB 相关 CGO 依赖无法构建或运行。
5. 本地缺少 `govulncheck`、`helm`、`trivy`、`gosec` 等生产门禁工具；CI 里也没有覆盖主后端服务的全量测试、安全扫描、Helm 模板渲染和镜像扫描。

---

## 2. 与原报告交叉验证后的修正

原报告的总体“不具备直接上线条件”结论仍然成立，但若继续使用原报告，需要修正若干已经过期或需要降级表述的点。

| 原报告结论 | 当前交叉验证结论 | 证据 |
|---|---|---|
| CORS 存在通配符 + credentials 风险 | 当前不能这样表述。代码已通过 allowlist 控制来源，且当来源包含 `*` 时禁用 credentials | `internal/router/cors.go:16-27`、`internal/config/server_security.go:18-21`、`internal/config/server_security.go:193-202` |
| HTTP server 无超时 | 当前不能这样表述。`ReadHeaderTimeout`、`ReadTimeout`、`IdleTimeout`、`MaxHeaderBytes` 已由 `NewHTTPServer` 设置；但 `WriteTimeout` 仍是 opt-in，为流式接口保留 | `internal/config/server_security.go:14-26`、`internal/config/server_security.go:181-190`、`cmd/server/main.go:72` |
| 前端缺少 CSP / Permissions-Policy | 当前不能这样表述。nginx 已配置 CSP、X-Frame-Options、X-Content-Type-Options、Referrer-Policy、Permissions-Policy | `frontend/nginx.conf:18-23`、`frontend/nginx.conf:38-43`、`frontend/nginx.conf:51-56` |
| docreader Dockerfile root 运行 | 当前不能这样表述。`docker/Dockerfile.docreader` 创建 `docreader` 用户并 `USER docreader` | `docker/Dockerfile.docreader:153-161` |
| OIDC 缺少 state / nonce / id_token 验证 | 当前不能这样表述。OIDC 有内存 state store、consume 语义、nonce 校验、JWKS 拉取、RSA 方法校验、issuer/audience/时间类 claims 校验 | `internal/application/service/user.go:56-91`、`internal/application/service/user.go:421-484`、`internal/application/service/user.go:1255-1317` |
| PostgreSQL 连接池无 `MaxOpenConns` | 仍成立。PostgreSQL 路径只设置 `MaxIdleConns(10)` 和 `ConnMaxLifetime(10m)`；只有 SQLite 路径设置 `SetMaxOpenConns(1)` | `internal/container/container.go:604-618` |
| 已认证 API 基本无全局限流 | 需要改写为“只有少数高风险接口有限流，缺少 tenant/user 维度全局配额与高成本接口限流”。当前公开邀请接口和 chunker preview 有 IP 限流，但聊天、上传、embedding、解析等高成本接口没有统一租户/用户级预算 | `internal/router/router.go:732-745`、`internal/router/router.go:221-222`、`internal/middleware/auth_public_ratelimit.go:29-46` |
| Wiki 内容 Markdown 直接 `v-html`，未统一 DOMPurify | 仍成立，且不止一处。聊天引用抽屉和 Wiki Browser 的 wiki markdown 渲染返回 `marked.parse` 结果后直接绑定 `v-html` | `frontend/src/views/chat/components/AgentStreamDisplay.vue:439`、`:654-672`；`frontend/src/views/knowledge/wiki/WikiBrowser.vue:1260-1271` |
| Docker Compose 无资源限制 | 仍成立。未发现 Compose 服务使用 `deploy.resources.limits` / `mem_limit` / `cpus` | `docker-compose.yml` 搜索 `deploy/resources/limits/mem_limit/cpus` 无有效生产资源限制 |
| 部分镜像标签不固定 | 仍成立，但需具体化。`searxng/searxng:latest`、`dexidp/dex:latest`、`nginx:stable-alpine`、`python:3.11-slim` 仍存在滚动标签或未锁补丁版本 | `docker-compose.yml:339`、`docker-compose.yml:537`、`frontend/Dockerfile:3`、`mcp-server/Dockerfile:1` |

---

## 3. 已验证的正向基础

这些能力说明项目不是“不能生产化”，而是还缺少生产配置、门禁和现场证据。

1. **部署资产存在且可解析**  
   `docker compose config --quiet` 通过；`docker compose -f docker-compose.dev.yml config --quiet` 通过。

2. **前端基础质量门禁通过**  
   `npm test` 通过，29/29；`npm run type-check` 通过；`npm run build` 单独重跑后通过。第一次并行构建曾遇到 Windows 文件句柄类 `EBADF`，单独重跑已恢复，按环境瞬时问题记录。

3. **网络入口已有基础加固**  
   HTTP server 使用统一 `config.NewHTTPServer`；默认 `ReadHeaderTimeout=10s`、`ReadTimeout=10m`、`IdleTimeout=2m`，并设置 header 上限。CORS 走 allowlist，默认包含本地开发源和 `https://lexcog.com` / `https://www.lexcog.com`。

4. **前端 nginx 已有安全响应头**  
   CSP、X-Frame-Options、X-Content-Type-Options、X-XSS-Protection、Referrer-Policy、Permissions-Policy 已配置在 server、SPA fallback 和 `/assets/` location。

5. **OIDC 登录链路有关键安全校验**  
   当前实现覆盖 state 生成与一次性消费、nonce 校验、id_token 必填、JWKS 拉取、RSA 签名方法限制、issuer/audience/时间类 claims 验证。

6. **RBAC、审计留存和企业权限已有代码基础**  
   路由层已大量接入角色门禁；审计留存 runner 已实现，支持 `audit.retention_days` / `WEKNORA_AUDIT_RETENTION_DAYS`。当前问题是 `.env` 未提供生产必填值，预检失败。

7. **Helm Secret 模板比 Compose 更接近生产要求**  
   Helm 在没有 `existingSecret` 时要求 `secrets.dbPassword`、`secrets.redisPassword`、`secrets.jwtSecret`，Neo4j 启用时要求 `neo4j.password`；AES key 首次可生成，升级时通过 `lookup` 复用旧 key，避免升级轮换导致密文不可读。

8. **敏感本地文件未被 Git 跟踪**  
   `git ls-files` 显示 `.env` / `.env.lite` 未跟踪；`.gitignore` 和 `.dockerignore` 均排除 `.env` / `.env.lite`。这降低了当前明文示例密钥进入版本库的风险，但不等于生产配置合格。

---

## 4. 阻塞上线项

### P0-1 当前 `.env` / Compose 渲染结果仍是示例或开发配置

当前 `.env` 包含：

- `DB_PASSWORD=postgres123!@#`
- `REDIS_PASSWORD=redis123!@#`
- `REDIS_PREFIX=stream:`
- `TENANT_AES_KEY=weknorarag-api-key-secret-secret`
- `SYSTEM_AES_KEY=weknora-system-aes-key-32bytes!!`
- `JWT_SECRET=weknora-jwt-secret`
- `LANGFUSE_SECRET_KEY=sk-lf-xxxxxxxx`
- `DISABLE_REGISTRATION=false`

`docker compose config` 渲染后仍可看到：

- `DB_PASSWORD: postgres123!@#`
- `JWT_SECRET: weknora-jwt-secret`
- `SYSTEM_AES_KEY: weknora-system-aes-key-32bytes!!`
- `TENANT_AES_KEY: weknorarag-api-key-secret-secret`
- `LANGFUSE_PUBLIC_KEY: pk-lf-xxxxxxxx`
- `LANGFUSE_SECRET_KEY: sk-lf-xxxxxxxx`
- `MINIO_SECRET_ACCESS_KEY: minioadmin`
- `NEO4J_PASSWORD: password`
- `REDIS_PREFIX: stream:`
- `DISABLE_REGISTRATION: "false"`

生产前必须全部替换为现场生成的强随机值，并确认这些值只进入部署平台的 Secret 管理，不落入镜像、Git、日志和审计报告。

### P0-2 专属云预检失败

执行：

```powershell
bash scripts/lex-v2-dedicated-cloud-check.sh --env-file .env
```

结果：**7 errors / 9 warnings**。

失败项：

1. `REDIS_PREFIX` 使用共享示例前缀 `stream:`
2. 缺少 `WEKNORA_TENANT_ENABLE_RBAC`
3. 缺少 `WEKNORA_AUDIT_RETENTION_DAYS`
4. 缺少 `LEXCOG_BACKUP_POLICY`
5. 缺少 `LEXCOG_RPO`
6. 缺少 `LEXCOG_RTO`
7. 缺少 `STORAGE_ALLOW_LIST`

主要 warning：

- `REDIS_ADDR` 未在 env 文件中设置，依赖 Compose 注入
- `SYSTEM_AES_KEY`、`JWT_SECRET`、`TENANT_AES_KEY` 使用文档示例值
- local storage 需要备份和隔离说明
- `DISABLE_REGISTRATION` 不是 true
- `SSRF_WHITELIST`、`SSRF_WHITELIST_EXTRA`、`STORAGE_ALLOW_LIST` 未配置

根据 `docs/LexCog-V2专属云交付与迁移验收.md:115`，这些 FAIL 项不能以风险接受替代。

### P0-3 前端依赖漏洞未清零

执行：

```powershell
npm audit --omit=dev --audit-level=moderate
```

结果失败：3 个生产依赖漏洞。

- `form-data` high：CRLF injection
- `dompurify` moderate：多个 XSS / sanitizer bypass 相关 advisory
- `uuid` moderate：buffer bounds check

执行完整：

```powershell
npm audit --audit-level=moderate
```

结果失败：6 个漏洞，包含 `shell-quote` critical、`vite` high、`form-data` high、`dompurify` / `uuid` moderate、`@babel/core` low。

生产前至少需要清零 production dependency 的 moderate+ 漏洞；dev dependency 漏洞也需要在 CI / 构建机威胁模型下决定是否必须修复。

### P0-4 当前环境无法提供后端全量测试通过证据

执行：

```powershell
go env CGO_ENABLED GOOS GOARCH CC CXX
```

结果：

- `CGO_ENABLED=0`
- `GOOS=windows`
- `GOARCH=amd64`
- `CC=gcc`
- `CXX=g++`

执行：

```powershell
go test ./...
```

结果失败。主要原因：

- `go-sqlite3` 在 `CGO_ENABLED=0` 下是 stub，SQLite 测试失败。
- `pg_query` 依赖 CGO，SQL 解析测试失败。
- `sqlite-vec-go-bindings/cgo`、`duckdb-go-bindings` 在当前 Windows/CGO 组合下存在 build constraints 问题。
- SSRF 测试中 `example.com` 被当前网络/DNS 解析到 restricted IP，导致期望不稳定。

强制 `CGO_ENABLED=1` 后执行：

```powershell
$env:CGO_ENABLED='1'; go test ./internal/utils
```

仍失败：`cgo: C compiler "gcc" not found`。

这不是足够的“代码一定不可运行”证据，但它明确说明当前工作区无法给出后端生产通过证明。上线前必须在 Linux 或具备完整 C toolchain 的 CI/staging 环境重跑全量 Go 测试，并保留输出。

### P0-5 生产安全门禁缺失或未运行

本机检查：

- `govulncheck ./...`：命令不存在
- `helm version --short`：命令不存在
- `trivy --version`：命令不存在
- `gosec -version`：命令不存在
- `semgrep --version`：可用，版本 `1.165.0`，但先前 broad scan 超时，未形成完整 SAST 结果

CI 检查：

- `.github/workflows/cli.yml` 只覆盖 `cli/**` 模块。
- `.github/workflows/docker-image.yml` 构建并推送镜像，但未看到主后端 `go test ./...`、`govulncheck`、`gosec`、`trivy`、Helm template/lint 的生产阻断门禁。
- `.github/workflows/release-lite.yml` 偏 Lite / Desktop release，不等价于主服务生产发布门禁。

生产前必须把安全扫描、依赖审计、后端测试、前端测试/构建、Compose/Helm 渲染、镜像扫描纳入 CI 且作为阻断条件。

### P0-6 备份 / RPO / RTO 仍缺现场方案

仓库有专属云验收文档和预检脚本，但当前 `.env` 未提供：

- `LEXCOG_BACKUP_POLICY`
- `LEXCOG_RPO`
- `LEXCOG_RTO`

这意味着当前项目缺少可验收的数据库、对象存储、向量索引、Langfuse/ClickHouse/MinIO 等数据面的备份恢复承诺。生产上线前必须完成恢复演练，而不是只写配置值。

---

## 5. 高优先级风险

### P1-1 Wiki Markdown 渲染存在未统一净化的 `v-html`

`AgentStreamDisplay.vue` 的 `wikiDrawerContent` 将 wiki link 预处理后直接 `marked.parse` 并绑定到 `v-html`。`WikiBrowser.vue` 也有类似逻辑。其他聊天内容路径已有 `DOMPurify.sanitize`，但 wiki drawer / browser 未统一使用同一安全路径。

建议：wiki markdown 渲染统一走 `sanitizeHTML` 或等价 DOMPurify 配置，并确保自定义 wiki link 的 `data-slug`、display text、href 均经过 HTML attribute 安全编码。

### P1-2 PostgreSQL 连接池缺少 `MaxOpenConns`

当前 Postgres 路径未设置 `SetMaxOpenConns`。高并发或任务积压时可能耗尽数据库连接，或者与数据库侧连接上限发生不可控竞争。

建议：按部署规模提供 `DB_MAX_OPEN_CONNS` / `DB_MAX_IDLE_CONNS` / `DB_CONN_MAX_LIFETIME`，并纳入压测。

### P1-3 高成本已认证接口缺少统一 tenant/user 级限流与配额

当前已有：

- `/auth/register-by-invite` 和 `/auth/invitations/lookup` IP 限流
- `/chunker/preview` IP 限流
- IM 消息内部 Redis/local fallback 限流

但主 API 高成本路径，如聊天、上传、解析、embedding、rerank、网页搜索、数据源同步等，未看到统一租户/用户级请求预算和成本预算。

建议：按 tenant/user/model/API key 维度增加全局 rate limit、并发限制和 LLM token / 文件解析成本配额。

### P1-4 `scripts/migrate.sh` 不适合作为生产迁移入口

脚本会打印 `DB_URL` 和 `DB_PASSWORD`，并在本地开发语义下追加或替换 `sslmode=disable`。这对生产日志和 TLS 连接策略不安全。

建议：生产迁移使用独立入口，至少做到：

- 不打印完整 DSN / password
- 不自动降级 TLS
- 支持 dry-run / version / lock / rollback 操作记录
- 迁移执行前后写入审计日志或部署记录

### P1-5 Docker Compose 仍缺资源限制和部分健康检查

Compose 未发现生产资源限制。已有 healthcheck 的服务包括 app、docreader、postgres、minio、milvus、Langfuse clickhouse/minio 等；但 frontend、redis、searxng、neo4j、qdrant、weaviate、doris-fe/be、dex、mcp 等仍未见统一健康检查。

建议：生产优先使用 K8s/Helm 并设置 requests/limits、probe、PDB/HPA/NetworkPolicy；若坚持 Compose 生产部署，需要补齐 CPU/memory/pids/ulimits、健康检查、restart 策略和日志轮转。

### P1-6 部分镜像标签和基础镜像不可复现

仍存在 `latest`、`stable`、`slim` 这类滚动标签。生产镜像应使用不可变 digest 或至少精确版本，并建立镜像漏洞扫描和重建策略。

### P1-7 生产可观测性不完整

项目有 Langfuse 链路追踪和业务 trace tree，但未看到完整的基础设施监控闭环：

- Prometheus metrics endpoint
- Grafana dashboard
- 服务可用性、错误率、延迟、队列积压、数据库连接、磁盘容量、LLM 成本告警
- 日志聚合和日志保留策略

Langfuse 不能替代服务健康和资源告警。

---

## 6. 可以进入生产前必须补齐的人工资料

### 安全与身份

1. 生产域名、TLS 证书或证书托管方案。
2. 所有生产 Secret：DB、Redis、JWT、TENANT_AES_KEY、SYSTEM_AES_KEY、MinIO/S3、Neo4j、Langfuse、OIDC、LLM provider。
3. Secret 生成、保管、轮换和应急吊销流程。
4. 初始系统管理员邮箱和账号开通方式。
5. 注册策略：self-serve、invite-only 或完全关闭公开注册。
6. 企业 SSO / OIDC 配置：issuer、client id、client secret、redirect URI、JWKS/discovery URL、用户字段映射。
7. WAF / VPN / 内网访问 / IP allowlist / 管理后台访问策略。
8. SSRF allowlist：允许访问的内部 connector、vector、search、storage 主机和端口。
9. `STORAGE_ALLOW_LIST`：允许启用的存储后端列表。

### 数据与恢复

1. PostgreSQL 备份方案：快照、WAL/PITR、pg_dump、保留周期、异地存储。
2. Redis 持久化和恢复策略。
3. 对象存储 / MinIO / S3 / COS / OSS 的备份和跨区策略。
4. 向量库选型及其备份恢复方案：pgvector、Qdrant、Milvus、Weaviate、Doris 等。
5. Neo4j 是否启用，以及图数据库备份方案。
6. Langfuse 是否启用，以及 Postgres / ClickHouse / MinIO 的备份策略。
7. 明确 RPO 和 RTO，并提供恢复演练记录。
8. 数据迁移范围和脱敏规则：租户、成员、知识库、数据源、文档、权限、模板、审计、反馈等。

### 容量与运维

1. 预期租户数、用户数、并发、日问答量、日上传文件量、平均文件大小。
2. 模型供应商、模型列表、embedding/rerank/VLM/ASR 配置和额度。
3. 部署方式：K8s/Helm、Docker Compose、云托管、专属云。
4. 资源规格：应用副本数、DB/Redis/对象存储/向量库规格。
5. 监控方案：Prometheus/Grafana/云监控、告警通道、SLO。
6. 日志方案：结构化日志、采集器、索引字段、保留周期。
7. 发布、回滚、数据库迁移、故障演练、值班升级流程。

### 验收证据

1. 专属云预检 strict 通过输出。
2. Linux/CI 环境 `CGO_ENABLED=1 go test ./...` 完整通过输出。
3. `npm test`、`npm run type-check`、`npm run build` 输出。
4. `npm audit --omit=dev --audit-level=moderate` 清零或风险接受记录。
5. `govulncheck`、`gosec`、`semgrep`、`trivy`、Helm template/lint 输出。
6. Staging E2E / 浏览器验收 / 关键业务路径截图或报告。
7. 备份恢复演练记录。
8. 压测报告：并发、延迟、错误率、DB 连接、队列积压、资源峰值。

---

## 7. 推荐上线前整改顺序

### 第一阶段：先消除配置阻塞

1. 重建 `.env.production` 或部署平台 Secret，替换所有示例密钥。
2. 设置 `WEKNORA_TENANT_ENABLE_RBAC=true`。
3. 设置正整数 `WEKNORA_AUDIT_RETENTION_DAYS`。
4. 设置唯一且带客户/环境命名的 `REDIS_PREFIX`。
5. 设置 `STORAGE_ALLOW_LIST`，至少包含当前 `STORAGE_TYPE`。
6. 设置 `LEXCOG_BACKUP_POLICY`、`LEXCOG_RPO`、`LEXCOG_RTO`。
7. 确认 `DISABLE_REGISTRATION=true` 或 `auth.registration_mode=invite_only`，除非业务明确要求公开注册。
8. 重新执行 `bash scripts/lex-v2-dedicated-cloud-check.sh --env-file <production-env> --strict`。

### 第二阶段：补齐质量和安全门禁

1. 修复 production dependency 漏洞，重跑 `npm audit --omit=dev --audit-level=moderate`。
2. 在 Linux/CI 上安装 CGO toolchain，执行 `CGO_ENABLED=1 go test ./...`。
3. 接入 `govulncheck`、`gosec`、`semgrep`、`trivy`。
4. 增加 Helm lint/template、Compose config、镜像扫描门禁。
5. 将上述门禁纳入 PR / release blocking CI。

### 第三阶段：修复高风险代码与运维缺口

1. 修复 wiki markdown 未净化的 `v-html`。
2. 为 Postgres 设置 `MaxOpenConns` 等连接池参数。
3. 增加 tenant/user/model/API key 级限流、并发控制和成本配额。
4. 替换生产迁移脚本或增加生产安全模式。
5. 为 Compose 或 Helm 补齐资源限制、探针、网络隔离和日志轮转。
6. 固定镜像 digest 或精确版本。

### 第四阶段：staging 验收和生产准入

1. 使用生产等价配置部署 staging。
2. 跑核心 E2E：注册/邀请、登录/OIDC、租户/RBAC、上传解析、问答、数据源同步、审计查询、备份恢复。
3. 跑压测和故障演练。
4. 形成上线签核包：配置 diff、测试输出、扫描报告、恢复演练、回滚方案、人工风险接受项。

---

## 8. 本次实际执行的验证命令

| 命令 | 结果 |
|---|---|
| `docker compose config --quiet` | 通过 |
| `docker compose -f docker-compose.dev.yml config --quiet` | 通过 |
| `bash scripts/lex-v2-dedicated-cloud-check.sh --env-file .env` | 失败，7 errors / 9 warnings |
| `npm test` | 通过，29/29 |
| `npm run type-check` | 通过 |
| `npm run build` | 单独重跑通过；第一次并行执行遇到 Windows `EBADF` |
| `npm audit --omit=dev --audit-level=moderate` | 失败，3 个生产依赖漏洞 |
| `npm audit --audit-level=moderate` | 失败，6 个漏洞 |
| `go env CGO_ENABLED GOOS GOARCH CC CXX` | `0 / windows / amd64 / gcc / g++` |
| `go test ./...` | 失败，主要受 CGO / Windows toolchain / DNS 影响 |
| `$env:CGO_ENABLED='1'; go test ./internal/utils` | 失败，`gcc` 不在 PATH |
| `govulncheck ./...` | 命令不存在 |
| `helm version --short` | 命令不存在 |
| `trivy --version` | 命令不存在 |
| `gosec -version` | 命令不存在 |
| `semgrep --version` | 可用，`1.165.0`；未形成完整扫描通过证据 |

---

## 9. 最终准入结论

当前状态：**不建议上生产**。

最低生产准入线：

1. 专属云预检 strict 无 FAIL。
2. 所有示例密钥和默认密码全部替换，并有 Secret 管理方案。
3. production dependency 漏洞清零或有正式风险接受。
4. Linux/CI 环境后端全量测试通过。
5. 前端测试、类型检查、构建通过。
6. `govulncheck`、SAST、镜像扫描、Helm/Compose 渲染进入 CI 门禁。
7. 备份恢复、RPO/RTO、监控告警、日志、回滚方案完成并演练。
8. 修复 wiki markdown XSS 风险、连接池上限、全局限流/配额等 P1 风险，或形成明确的上线前豁免单。

若以上条件满足，项目可以进入生产发布评审；在当前工作区证据下，只能判断为“可继续生产化整改，不可直接上线”。
