# WeKnora v0.6.2 生产环境就绪评估报告

**审计日期**: 2026-06-21  
**仓库**: `github.com/Tencent/WeKnora`  
**技术栈**: Go 1.26 + Vue 3.5 + PostgreSQL (pgvector) + Redis  
**代码规模**: 898 Go 源文件 / 249 Go 测试文件 / 90+ Vue 组件 / 70+ TS 文件

---

## 结论：当前不具备直接上生产的条件

项目在功能完整度、架构设计、API 文档和可观测性（Langfuse）方面表现出色，但在安全加固、运维保障和质量门禁方面存在 **5 项阻塞性问题** 和 **12 项高优先级问题**，需要在生产部署前解决。

---

## 一、阻塞性问题（必须解决才能上线）

### 1. 弱密码/密钥硬编码在 .env 中

`.env` 文件包含生产可用的默认凭据，且部分密钥为可猜测值：

| 变量 | 当前值 | 风险 |
|------|--------|------|
| `DB_PASSWORD` | `postgres123!@#` | 数据库被未授权访问 |
| `REDIS_PASSWORD` | `redis123!@#` | Redis 被劫持 |
| `JWT_SECRET` | `weknora-jwt-secret` | 任何人可伪造 JWT 令牌 |
| `TENANT_AES_KEY` | `weknorarag-api-key-secret-secret` | API 密钥加密被破解 |
| `SYSTEM_AES_KEY` | `weknora-system-aes-key-32bytes!!` | 系统级加密失效 |
| `LANGFUSE_SECRET_KEY` | `sk-lf-xxxxxxxx` | Langfuse 追踪数据泄露 |

此外 `.env` 中包含个人邮箱 `21166559@qq.com`，暗示这是开发者本地配置而非模板。

**需要人工操作**：
- 生成所有密钥的强随机值（AES key 须恰好 32 字节）
- 确认 `.env` 已被 `.gitignore` 排除（当前 `.gitignore` 的 `.*` 规则需验证）
- 检查 git 历史中是否已泄露这些密钥，如已泄露则全面轮换

### 2. 生产代码中存在 panic()

以下位置的 `panic()` 会导致服务在遇到配置错误或瞬时故障时直接崩溃：

| 文件 | 行号 | 触发条件 |
|------|------|----------|
| `internal/application/service/tenant.go` | 267-277 | AES 密钥长度错误 → 创建租户时崩溃 |
| `internal/application/service/dataset.go` | 58-74 | parquet 文件缺失 → 查询数据集时崩溃 |
| `internal/application/service/user.go` | 111 | crypto/rand 失败（极端情况） |
| `internal/container/container.go` | 421 | DI 容器任一依赖解析失败 → 启动崩溃 |
| `internal/im/command_registry.go` | 20 | IM 命令重复注册 |

**建议**：将所有 `panic()` 替换为 `error` 返回 + 优雅降级。DI 容器启动阶段的 panic 可接受（fail-fast），但运行时 panic 必须消除。

### 3. 已认证 API 无速率限制

当前速率限制仅覆盖 3 个未认证端点（公开分享链接、邀请注册、分块预览），而 **150+ 个已认证端点完全无限制**。已认证用户可以：
- 无限调用 LLM 推理（烧毁 API 额度和计算资源）
- 无限上传文档（磁盘和内存耗尽）
- 无限发起 embedding 请求

**建议**：在 `internal/middleware/` 中添加基于 tenant/user 的全局 API 速率限制中间件。

### 4. Docker Compose 无资源限制

`docker-compose.yml` 中所有服务均未设置 `deploy.resources.limits`（CPU/内存），生产环境中容器可耗尽主机全部资源。Helm chart 已有资源配置（app: 100m-1 CPU, 256Mi-1Gi），但 Docker Compose 部署缺失。

### 5. 无数据库备份策略

项目中完全没有自动化备份方案：
- 无 `pg_dump` 脚本或 CronJob
- 无 WAL 归档配置
- 无 pgBackRest / barman 配置
- Helm chart 中无备份 Job
- 无 RPO/RTO 文档

**需要人工操作**：
- 确定备份方案（pg_dump 定时任务 / WAL 流式备份 / 云数据库快照）
- 确定备份保留周期和异地存储位置
- 编写备份恢复操作手册并定期演练

---

## 二、高优先级问题（上线前应解决）

### 6. SQL 注入风险

`internal/application/repository/retriever/doris/repository.go` 第 169、211、273 行使用 `fmt.Sprintf` 拼接表名到 SQL 中。虽然当前表名来自配置而非用户输入，但该模式很脆弱。`internal/agent/tools/data_analysis.go` 中的 `DROP TABLE` 和 `SELECT COUNT` 也使用字符串拼接，表名源于 LLM 生成的内容。

**建议**：对表名增加白名单校验或 `regexp.MatchString("^[a-zA-Z0-9_]+$", tableName)` 严格验证。

### 7. PostgreSQL 连接池无 MaxOpenConns

`internal/container/container.go` 第 609-618 行，PostgreSQL 连接池设置了 `MaxIdleConns(10)` 和 `ConnMaxLifetime(10m)`，但 **未设置 `MaxOpenConns`**。高并发下可能耗尽数据库连接数。

### 8. 无 CI 安全扫描

`.github/workflows/` 中没有 SAST（gosec）、依赖漏洞扫描（Trivy/Snyk）或容器镜像扫描步骤。仅有 CLI 模块在 CI 中运行测试，主 Go 服务和前端均无 CI 测试流水线。

### 9. 三个 Dockerfile 以 root 运行

| Dockerfile | 问题 |
|------------|------|
| `docker/Dockerfile.odl-hybrid` | 无 USER 指令，单阶段构建 |
| `frontend/Dockerfile` | nginx 以 root 运行，`nginx:stable-alpine` 使用滚动标签 |
| `mcp-server/Dockerfile` | 无 USER 指令，`python:3.11-slim` 未锁定补丁版本 |

### 10. 多个服务缺少健康检查

Docker Compose 中以下服务没有 HEALTHCHECK：Redis、SearXNG、Neo4j、Qdrant、Weaviate、Frontend。`depends_on: condition: service_healthy` 无法用于这些服务，故障检测缺失。

### 11. 无生产部署流水线

`docker-image.yml` 在 tag 推送时构建并推送镜像到 Docker Hub，但没有到任何环境（staging/production）的自动部署步骤。

### 12. HTTP 无 TLS

nginx 仅监听 80 端口，无 HTTPS。gRPC TLS（app ↔ docreader）和 Helm Ingress TLS 均默认关闭。生产环境必须在负载均衡器/Ingress 层配置 TLS。

### 13. 无基础设施监控

仅有 Langfuse（LLM 调用追踪），缺少：
- Prometheus 指标端点（`/metrics`）
- Grafana 仪表盘
- 告警规则（服务宕机、错误率飙升、数据库连接耗尽等）
- 日志聚合方案文档

### 14. 前端 91 个文件使用 `any` 类型

`utils/request.ts` 中所有 HTTP 方法默认泛型为 `T = any`，使得整个 API 层丧失类型安全。91 个 `.ts`/`.vue` 文件包含 `: any` 注解。

### 15. 前端测试覆盖率极低

160+ 源文件仅有 7 个测试文件。后端 Handler 层（HTTP 请求/响应）也完全没有测试。

### 16. WriteTimeout 默认为 0

`internal/config/server_security.go` 第 26 行，`WriteTimeout` 默认为 0（无超时）。非流式端点也无写超时保护，易受 slowloris 攻击。

### 17. 前端 Wiki 内容未经过 DOMPurify 处理

`AgentStreamDisplay.vue` 第 672 行的 `wikiDrawerContent` 使用 `marked.parse()` 输出直接绑定到 `v-html`，未经过 sanitizeHTML()。如果服务端返回恶意 Markdown，存在 XSS 风险。

---

## 三、中优先级问题

| # | 问题 | 位置 | 说明 |
|---|------|------|------|
| 18 | 混用 fmt.Printf 和结构化日志 | `internal/config/config.go`（15+处）、`internal/middleware/auth.go` | 日志聚合器无法索引非结构化输出 |
| 19 | 251 处 context.Background() | 整个后端 | 打断了 trace ID、tenant ID 的传播链 |
| 20 | 前端 console.log 残留 | `streame.ts`、`initialization/index.ts` 等 50+ 处 | TTFB 计时日志等不应出现在生产环境 |
| 21 | TDesign 全量导入 | `frontend/src/main.ts` | `app.use(TDesign)` 导入全部组件，未做按需引入，显著增大 bundle |
| 22 | 前端 silent catch 吞错误 | `auth.ts`、`preferenceStorage.ts`、`doc-content.vue` 等 | 空 catch 块无日志，生产问题排查困难 |
| 23 | Docker 基础镜像标签未完全锁定 | `node:20-slim`、`python:3.11-slim`、`searxng:latest`、`dexidp/dex:latest` | 构建不可重现 |
| 24 | Helm 缺少 PDB/HPA/NetworkPolicy | `helm/` | 无法支持滚动更新保护、自动扩缩和网络隔离 |
| 25 | 秘钥仅通过环境变量管理 | 全局 | 无 Vault/AWS Secrets Manager 集成（K8s 可在编排层管理） |
| 26 | xlsx 使用本地 tarball (v0.20.2) | `frontend/package.json` | SheetJS 旧版本可能存在已知漏洞 |
| 27 | JWT 令牌存储在 localStorage | `frontend/src/stores/auth.ts` | 易受 XSS 攻击，httpOnly cookie 更安全 |
| 28 | 内存缓存通过 localStorage 实现 | `preferenceStorage.ts` | localStorage 中存储偏好设置，无加密 |

---

## 四、低优先级问题

| # | 问题 |
|---|------|
| 29 | `go.mod` 中 otelgrpc 通过 replace 钉在 v0.59.0（最新 v0.68.0） |
| 30 | `GetMigrationVersion()` 每次调用重建 migrate 实例 |
| 31 | `dataset.go` 中有 fmt.Println 调试输出 |
| 32 | Helm Chart 的 postgresql 镜像版本与 Docker Compose 不一致（v0.18.9 vs v0.22.2） |
| 33 | `vue-virtual-scroller` 使用 beta 版本 (2.0.0-beta.8) |
| 34 | `composables/` 和 `hooks/` 目录功能重叠 |
| 35 | 前端缺少系统性无障碍（a11y）支持 |
| 36 | ROADMAP 无时间线和优先级 |
| 37 | 4 个 TODO 标记的未完成项（其中 Wiki 入库 fire-and-forget 最值得关注） |

---

## 五、项目亮点（做得好的部分）

在评估问题的同时，以下方面表现出色：

1. **项目架构**：标准 Go `cmd/` + `internal/` 布局，内部包严格隔离，前端 Vue 3 + Pinia 结构清晰
2. **API 文档**：Swagger/OpenAPI + 18 个领域的 Markdown 文档，生产环境正确关闭 Swagger UI
3. **认证鉴权**：JWT + API Key（常量时间比较）+ RBAC 四级角色矩阵 + 审计日志
4. **沙箱隔离**：Docker 沙箱去除所有 capability、非 root 运行、只读根文件系统；本地沙箱有命令白名单
5. **数据库迁移**：63 个版本化迁移文件，支持自动恢复 dirty 状态，使用 `IF NOT EXISTS` 确保幂等
6. **可观测性**：Langfuse 集成文档极为详尽（309 行），覆盖 5 种部署方式和 12 个环境变量
7. **优雅关闭**：信号监听 → 端口释放 → graceful shutdown（30s 超时）→ 资源清理 → 二次信号强制退出
8. **XSS 防护**：前端有专门的 `security.ts` 模块，基于 DOMPurify 3.4.2，配置了完整的标签和属性白名单
9. **SQL 注入防护工具**：`internal/utils/inject.go` 提供基于 pg_query_go 的 SQL 解析验证
10. **Helm Chart**：资源限制、探针、安全上下文、AES 密钥升级时保留逻辑均已实现

---

## 六、上线前需要人工提供的资料

### 安全相关
- [ ] 所有密钥的强随机生成值（DB/Redis/JWT/AES/Langfuse）
- [ ] TLS 证书（或确认使用云负载均衡器/Ingress Controller 的证书管理方案）
- [ ] 确认网络拓扑：服务部署在内网还是公网？是否需要 VPN/WAF？
- [ ] 外部 LLM API 的密钥（OpenAI/DeepSeek/Qwen 等）
- [ ] OIDC 配置信息（如果需要企业 SSO 对接）

### 运维相关
- [ ] 备份方案确认：使用 pg_dump 定时任务 / WAL 流式备份 / 云数据库自动快照？
- [ ] 备份存储位置：本地磁盘 / OSS / S3？
- [ ] 监控告警方案：是否已有 Prometheus + Grafana？告警通道（飞书/企微/邮件）？
- [ ] 日志聚合方案：ELK / Loki / 云日志服务？
- [ ] 容量规划：预期用户数、文档量、并发量（用于确定数据库/Redis/应用实例的资源配置）

### 部署相关
- [ ] 部署方式选择：Docker Compose / K8s (Helm) / 云托管服务？
- [ ] 域名和 DNS 配置
- [ ] 向量数据库选型（pgvector / Milvus / Elasticsearch / Qdrant 等）
- [ ] 对象存储选型（本地 / MinIO / COS / S3 / OSS）
- [ ] 是否需要对接 IM（企微/飞书/Slack/Telegram），如需要请提供应用凭据

### 功能配置
- [ ] LLM 模型选择和配置（聊天模型 / Embedding 模型 / Rerank 模型 / VLM 模型）
- [ ] 初始管理员账号信息
- [ ] 是否需要知识图谱（需 Neo4j）
- [ ] 是否需要 Langfuse 追踪（可选，自带 Docker Compose profile）
- [ ] 文档解析引擎选择（默认 / MinerU / PaddleOCR-VL / OpenDataLoader）

---

## 七、建议的上线步骤

```
阶段 1 — 安全加固（1-2 周）
├── 消除所有 panic()，改为 error 返回
├── 生成并替换所有密钥
├── 添加已认证 API 的速率限制
├── 修复 SQL 注入风险
├── 设置 PostgreSQL MaxOpenConns
└── 为 Docker Compose 添加资源限制

阶段 2 — 运维保障（1 周）
├── 编写数据库备份脚本并配置定时任务
├── 配置 TLS（负载均衡器/Ingress）
├── 添加缺失的 Docker 健康检查
├── 部署 Prometheus + Grafana 监控
└── 编写部署/回滚/恢复操作手册

阶段 3 — 质量门禁（1 周）
├── 添加 CI 安全扫描（gosec + Trivy）
├── 添加后端 Handler 层测试
├── 修复三个以 root 运行的 Dockerfile
└── 清理前端 console.log 和 any 类型

阶段 4 — 部署验证（3-5 天）
├── Staging 环境部署 + 端到端测试
├── 压力测试（确定连接池/速率限制/资源限制是否合理）
├── 备份恢复演练
└── 生产环境部署
```

---

*本报告基于代码静态审计，未运行实际服务。部分问题（如 panic 触发条件、连接池耗尽阈值）需要在 staging 环境中进行动态验证。*
