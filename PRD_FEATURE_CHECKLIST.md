# LexCog PRD 功能实现清单

**审计日期**: 2026-06-21  
**PRD 版本**: v0.1 (2026-06-11)  
**代码基线**: WeKnora v0.6.2

---

## 汇总统计

| 阶段 | 已实现 | 部分实现 | 未实现 | 合计 |
|------|--------|----------|--------|------|
| V0 | 4 | 0 | 1 | 5 |
| V1 (FR-01 ~ FR-12) | 12 | 0 | 0 | 12 |
| V2 | 6 | 3 | 0 | 9 |
| V3 | 2 | 5 | 3 | 10 |
| WeKnora 基线能力 | 6 | 0 | 0 | 6 |
| **合计** | **30** | **8** | **4** | **42** |

---

## 一、V0：品牌、方案与获客资产

| # | 功能 | 状态 | 关键证据 |
|---|------|------|----------|
| 1 | LexCog 品牌定位与客户方案 | ✅ 已实现 | `prd/` 目录下 4 份 PRD 文档，全部使用 LexCog 品牌 |
| 2 | Vercel-ready 中文落地页 | ✅ 已实现 | `frontend/src/views/public/LexTrialLanding.vue` — 完整落地页，含定位、能力、场景、部署路径、套餐、试用表单，移动端响应式 |
| 3 | SaaS 套餐与部署方式展示 | ✅ 已实现 | 落地页展示 Lite/Standard/Pro/Enterprise 四档 + SaaS/专属云/私有化三种部署路径 |
| 4 | 静态试用申请表单 | ✅ 已实现 | 表单含姓名、公司、邮箱、电话、意向套餐、部署方式、场景、留言，前端校验 + 后端 `/api/lex/commercial/leads` 入库 |
| 5 | 客户 PPT / 销售宣讲材料 | ❌ 未实现 | 仓库中无 .pptx 文件，无 sales/marketing 目录 |

---

## 二、V1：SaaS 在线版 MVP

| # | PRD 编号 | 功能 | 状态 | 关键证据 |
|---|----------|------|------|----------|
| 1 | FR-01 | 账号注册/登录/租户创建 | ✅ 已实现 | `internal/handler/auth.go`（Register/Login/Logout/RefreshToken）；`internal/handler/tenant.go`（CreateTenant + 每用户上限）；邀请系统（`tenant_invitation.go` + 邀请链接）；注册模式可配 `self_serve` / `invite_only` |
| 2 | FR-02 | 知识空间管理 | ✅ 已实现 | `internal/handler/knowledgebase.go` 完整 CRUD；Type 支持 document/faq/wiki；`creator_id` 所有权 + RBAC Guard；前端 `KnowledgeBaseList.vue` + `KBShareSettings.vue` |
| 3 | FR-03 | 文档上传、解析、索引 | ✅ 已实现 | `internal/handler/knowledge.go`（CreateKnowledgeFromFile/URL）；docreader gRPC 服务支持 PDF/Word/PPT/Excel/MD/HTML/图片 OCR；`storage_quota` 配额控制；文件夹上传 + 批量异步任务 |
| 4 | FR-04 | 文档解析可观测 | ✅ 已实现 | `ParseStatus` 7 种状态（pending/processing/finalizing/completed/failed/deleting/cancelled）；`ErrorMessage` 错误原因；`knowledge_processing_spans` 表 5 阶段时间线（DocReader→Chunking→Embedding→Multimodal→PostProcess）；重试/取消入口 |
| 5 | FR-05 | 检索问答与多轮追问 | ✅ 已实现 | `internal/handler/session/qa.go` 流式 QA；`KnowledgeBaseIDs` 知识空间选择；`Message.SessionID` 多轮；历史会话分页加载；`FallbackStrategy`（fixed/model）拒答策略 |
| 6 | FR-06 | 引用溯源 | ✅ 已实现 | `Message.KnowledgeReferences` JSON 字段存储引用；`Chunk.Content/StartAt/EndAt` 精确片段；`kb_access.go` 权限过滤；`policyEvaluator` 无权限引用不展示 |
| 7 | FR-07 | 场景模板（制度/产品/合同/客服） | ✅ 已实现 | `LexAgentTemplate` + `LexAgentTemplateEnablement` 类型；`kbScenarioTemplates.ts` 定义 4 种场景（policy/product/support/legal）；每种含索引策略、分块配置、问题生成设置 |
| 8 | FR-08 | 基础权限（四级角色） | ✅ 已实现 | `tenant_member.go` 定义 Owner(40)/Admin(30)/Contributor(20)/Viewer(10)；`RequireRole()` + `RequireOwnershipOrRole()` 中间件；`TenantMembers.vue` 成员管理 UI |
| 9 | FR-09 | 商业审计最小集 | ✅ 已实现 | `audit_logs` 表（migration 000044）；12 种 `lex.*` 审计动作（lead_submitted/plan_changed/qa_asked/citation_viewed/permission_changed/answer_feedback/document_downloaded/export_created/model_called/connector_synced/admin_impersonated/agent_template_enabled）；查询 API + 前端展示 |
| 10 | FR-10 | 用量控制 | ✅ 已实现 | `lex_plans` 定义 max_users/max_knowledge_bases/max_storage_bytes/monthly_qa_quota/monthly_model_calls；`lex_usage_counters` 追踪用量；`LexCommercialService` 注入 session handler 做超额检查 |
| 11 | FR-11 | 套餐管理 | ✅ 已实现 | `lex_tenant_subscriptions` 表（migration 000060）；4 档套餐 seed 数据（Lite: 10用户/3KB/10GB/1000QA → Enterprise: 无限制）；管理员后台调版接口 `PATCH /system/admin/tenants/:id/subscription` |
| 12 | FR-12 | 试用申请与线索管理 | ✅ 已实现 | `lex_leads` 表含 name/company/email/phone/interested_plan/deploy_mode/scenario/message/status；`LexTrialLanding.vue` 表单；管理后台列表 + CSV 导出 + 状态/负责人更新；线索提交限流 |

---

## 三、V2：企业版与专属云能力

| # | PRD 编号 | 功能 | 状态 | 关键证据 | 缺口说明 |
|---|----------|------|------|----------|----------|
| 1 | FR-07 扩展 | 更多场景模板（投标/研发/培训/专家经验） | ✅ 已实现 | `lex_commercial.go` 模板列表含 bid_assistant、training；Playwright 测试验证 UI 可见；`skills/preloaded/` 预装技能 | 模板以配置数据形式存在，非领域专用代码 |
| 2 | FR-08 扩展 | 企业组织/部门/角色/项目/文档级权限 | ✅ 已实现 | `lex_permission_policy.go` 中间件支持 DepartmentIDs/ProjectIDs 策略评估；`LexPermissionDepartment/Project/Policy` 类型；前端 `OrganizationSettingsModal.vue` 可视化配置 | 文档级权限通过 KB 成员资格间接覆盖，非单文档粒度 |
| 3 | FR-09 扩展 | 商业审计完整版 | ✅ 已实现 | 12 种 `lex.*` 审计动作全覆盖（下载/导出/模型调用/套餐调整/管理员代操作/连接器同步） | — |
| 4 | FR-14 | 运营看板 | ✅ 已实现 | `LexOpsDashboard.vue` 展示 QA 量、无答案、引用完整率、解析失败率、连接器健康度；按周期过滤；Playwright 测试验证 | — |
| 5 | FR-15 扩展 | 连接器产品化（飞书/钉钉/企微/网盘） | 🔶 部分实现 | 飞书数据源 ✅（完整同步 + 测试）；Notion ✅；语雀 ✅；WebCrawler ✅；文件系统 ✅；凭证 UI ✅；同步日志 + 重试 ✅ | **钉钉和企微仅作为 IM 适配器存在，不是数据源连接器**；PRD 要求的"钉钉/企微文档同步"未实现 |
| 6 | FR-13 | 部署管理（部署记录/环境/模型策略/验收状态） | 🔶 部分实现 | `LexCog-V2专属云交付与迁移验收.md` 文档驱动；`scripts/lex-v2-dedicated-cloud-check.sh` 自动化预检；`lex-v2-preflight-fixture-check.mjs` fixture 验证 | 无运行时"部署记录"数据库表或 API；模型策略仅文档记录 |
| 7 | — | 专属云部署包 | ✅ 已实现 | `docs/cloud-image/`（腾讯云完成，AWS/阿里等待贡献）；`helm/` 完整 Chart；`docker/` 配置；`deploy/weknora-lite.service` systemd 服务 |
| 8 | — | SaaS 到专属云迁移方案 | ✅ 已实现 | `docs/LexCog-V2专属云交付与迁移验收.md` 第 5 节；`scripts/lex-v2-migration-dry-run.mjs` 验证租户成员/数据源/文档/Wiki/权限/模板/审计等全链路 |
| 9 | — | 场景模板库 | ✅ 已实现 | `kbScenarioTemplates.ts` 4 种场景模板（制度/产品/客服/合同），含索引策略、分块、Wiki 抽取粒度配置 |

---

## 四、V3：私有化与混合云能力

| # | PRD 编号 | 功能 | 状态 | 关键证据 | 缺口说明 |
|---|----------|------|------|----------|----------|
| 1 | FR-15 扩展 | 私有化部署脚本/环境检查/依赖检查 | 🔶 部分实现 | `cli/cmd/doctor/doctor.go` 基础自检（连接/版本/认证）；`scripts/lex-v2-dedicated-cloud-check.sh` 环境预检；Helm chart + systemd | 无专用"私有化部署脚本"（区别于 Helm）；无依赖版本检查（PG/Redis/Node 版本） |
| 2 | — | 本地/国产/客户模型网关 | ✅ 已实现 | `OllamaChat` 本地推理；`RemoteAPIChat` OpenAI 兼容 API（支持智谱/DeepSeek/Qwen 等）；`AnthropicChat`；前端 `ModelSettings.vue` 配置 UI | — |
| 3 | — | 统一身份认证（LDAP/OIDC/SAML） | ❌ 未实现 | 代码中无 LDAP bind、OIDC callback、SAML assertion 处理；登录仅有用户名密码 + JWT；无 SSO 重定向流程 | PRD 提到"基线已有 Dex / OIDC 部署线索"，但代码中未找到实际实现 |
| 4 | — | 备份恢复 | 🔶 部分实现 | `audit_log_retention.go` 审计日志自动清理（可配保留天数）；V2 交付文档提及备份策略 | **无自动化 pg_dump 脚本、WAL 归档、备份 CronJob 或恢复 API** |
| 5 | — | 日志留存 | ✅ 已实现 | `AuditLogRetentionRunner` 后台定时清理 + `Purge()` 方法；`PurgeOlderThanDays` 可配 | — |
| 6 | — | 监控告警 | 🔶 部分实现 | `/health` 健康检查端点；`vectorstore_healthcheck.go` 向量库检查；Langfuse LLM 追踪 | 无 Prometheus `/metrics`；无 Grafana 仪表盘；无告警规则 |
| 7 | — | 升级回滚 | 🔶 部分实现 | Helm chart 支持 K8s 滚动更新；`cli/cmd/doctor/doctor.go` 版本兼容检查；`golang-migrate` 内置 down 回滚 | 无专用回滚脚本或操作手册 |
| 8 | — | 故障排查手册 | ✅ 已实现 | `docs/migration-troubleshooting.md`（182 行，5 种故障模式）；`docs/QA.md`（20 条 FAQ）；Helm README 排障章节 |
| 9 | FR-16 | 迁移工具 | 🔶 部分实现 | `scripts/lex-v2-migration-dry-run.mjs` 干跑验证器覆盖：租户成员/数据源/文档/Wiki/权限/模板/样例问题/反馈/审计 | **仅为 dry-run 校验器，非完整导出/导入工具**；实际迁移需手动数据库操作 |
| 10 | — | 交付验收清单 | ✅ 已实现 | `LexCog-V2专属云交付与迁移验收.md` 验收清单；`LexCog-V2验收证据矩阵.md` 证据矩阵；`lex-v2-acceptance-summary.mjs` 自动化验收 |
| 11 | — | 安全白皮书 | ❌ 未实现 | `SECURITY.md` 仅含漏洞报告流程，无安全架构文档/渗透测试/合规报告 |
| 12 | — | 运维责任边界 | 🔶 部分实现 | V2 交付文档隐式定义了运维边界，但无独立 RACI 矩阵或责任边界文档 |

---

## 五、WeKnora 基线能力（PRD 第 5 章复用范围）

| # | 能力 | 状态 | 关键证据 |
|---|------|------|----------|
| 1 | 文档解析与切分 | ✅ 已实现 | docreader gRPC 服务 + MarkItDown/MinerU 解析引擎；父子切片；多模态（VLM/ASR）；`knowledge_processing_spans` 可观测 |
| 2 | RAG 快速问答 | ✅ 已实现 | 会话 + 消息 + 引用 + 流式响应 + 混合检索（BM25 + Dense + GraphRAG + Rerank） |
| 3 | Agent 推理（ReAct） | ✅ 已实现 | `internal/agent/` 完整引擎；14 种内置工具（知识搜索/网页搜索/Wiki/数据分析/MCP 等）；5 种预装技能 |
| 4 | Wiki 知识沉淀 | ✅ 已实现 | Wiki 页面/图谱/统计/Issue/日志；Wiki 浏览器 + 知识图谱可视化；任务队列 + 死信队列 |
| 5 | 多源数据接入 | ✅ 已实现 | 飞书/Notion/语雀/WebCrawler/文件系统 5 种连接器（含凭证 UI + 同步日志 + 重试）；钉钉/企微/Slack/Telegram/Mattermost IM 适配器 |
| 6 | 多模型/多向量库适配 | ✅ 已实现 | 15+ 模型厂商；8 种向量库（pgvector/ES/OpenSearch/Milvus/Qdrant/Weaviate/Doris/腾讯 VectorDB）；Ollama 本地推理 |

---

## 六、功能缺口优先级排序

### 阻塞性缺口（影响 V1 上线）

| # | 缺口 | PRD 要求 | 当前状态 | 建议 |
|---|------|----------|----------|------|
| 1 | 无自动化备份 | V3 要求"备份恢复" | 仅有文档描述 | **V1 上线前必须配置 pg_dump 定时任务** |
| 2 | 无统一身份认证 | V3 要求 LDAP/OIDC/SAML | 完全未实现 | V1 可用 JWT + 邀请制，但企业客户会要求 SSO |

### 高优先级缺口（影响 V2 交付）

| # | 缺口 | PRD 要求 | 当前状态 | 建议 |
|---|------|----------|----------|------|
| 3 | 钉钉/企微数据源连接器 | V2 要求"优先连接器产品化" | 仅 IM 适配器，非数据源 | 需新建 `internal/datasource/connector/dingtalk/` 和 `wecom/` |
| 4 | 迁移工具仅 dry-run | V3 要求"完整迁移工具" | 仅校验 manifest 格式 | 需实现实际的 export/import 逻辑 |
| 5 | 无 Prometheus 监控 | V3 要求"监控告警" | 仅有 /health + Langfuse | 需添加 `/metrics` 端点 + Grafana 仪表盘 |
| 6 | 安全白皮书 | V3 要求"安全白皮书" | 完全未实现 | 需人工编写安全架构文档 |
| 7 | 部署管理无运行时追踪 | V2 要求"部署记录/验收状态" | 文档驱动，无数据库 | 需新增 deployment_records 表和 API |

### 中优先级缺口（影响 V3 交付）

| # | 缺口 | PRD 要求 | 当前状态 | 建议 |
|---|------|----------|----------|------|
| 8 | 私有化部署依赖检查 | V3 要求"环境检查/依赖检查" | doctor 命令仅基础连通性 | 需扩展为 PG/Redis/向量库版本检查 |
| 9 | 升级回滚手册 | V3 要求"升级回滚" | Helm 滚动更新，无回滚脚本 | 需编写回滚操作手册 |
| 10 | 运维责任边界文档 | V3 要求"运维责任边界" | 仅隐式定义 | 需编写独立 RACI 矩阵 |
| 11 | 客户 PPT/销售材料 | V0 要求"销售宣讲材料" | 完全未实现 | 需人工制作 |

---

## 七、与 WeKnora ROADMAP 的对比

WeKnora 官方 ROADMAP 中以下未完成项会影响 LexCog：

| ROADMAP 项 | 状态 | 对 LexCog 的影响 |
|------------|------|------------------|
| 轻量化部署（官方云服务/Lite 版） | 🔶 Lite 版已实现，云服务未实现 | LexCog SaaS 即自有云服务，不依赖 WeKnora 官方 |
| 语义分块/章节分块 | ❌ 未实现 | 影响 V1 文档解析质量，当前仅有规则分块 |
| 音视频文档支持 | ❌ 未实现 | 不阻塞 V1，V3 可规划 |
| 对话框上传附件 | ❌ 未实现（图片已支持） | 影响用户体验完整性 |
| @标签指定检索范围 | ❌ 未实现 | 不阻塞 V1 |
| 时序数据知识库 | ❌ 未实现 | 不阻塞当前版本 |
| Memory 结合 | ❌ 未实现 | 不阻塞当前版本 |
| JS SDK | ❌ 未实现 | V2 可规划嵌入式集成 |
| VSCode/Cursor 插件 | ❌ 未实现 | 不阻塞当前版本 |

**结论**：ROADMAP 中的未完成项均不阻塞 LexCog V1 上线，但**语义分块**会影响文档解析质量，建议在 V1 后优先推进。

---

*本清单基于代码静态审计生成。"已实现"指代码结构完整、有 API 和 UI，但不等于经过运行级集成测试。PRD 第 15 章验收标准要求"已复用的基线能力均完成运行级冒烟验证，不能只以代码存在作为验收依据"——这一点仍需人工在 staging 环境中逐项验证。*
