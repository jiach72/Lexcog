# LexCog V1 开发启动包

> 文档属性：内部产品与研发启动材料  
> 版本：v0.1  
> 日期：2026-06-12  
> 适用对象：产品、研发、测试、交付、运营  
> 关联文档：`LexCog-企业文档知识与推理智能体系统PRD.md`  
> 口径说明：本文为内部开发材料，可出现 WeKnora、开源项目、二次开发等研发表述；官网、客户方案、客户 PPT、销售宣讲材料不得复用这些来源背景表述。

## 1. 启动结论

LexCog V1 的目标不是重做底层知识平台，而是在 WeKnora 基线能力上完成 SaaS 产品化最小闭环。V1 应聚焦“可免费注册、可创建租户、可入库文档、可问答溯源、可做基础权限隔离、可看套餐用量、可留商业审计、可进入运营后台”。

V1 开发原则：

- 复用基线：认证、租户、知识库、文档处理、检索问答、引用、会话、RBAC、Agent 基础能力优先复用。
- 产品化封装：面向客户隐藏底层来源，统一 LexCog 品牌、导航、页面文案和操作路径。
- 商业化补齐：补套餐、用量、线索、租户版本、商业审计和基础运营后台。
- 验收前置：每个复用能力必须经过运行级冒烟验证，不能只以“代码存在”作为完成依据。
- 范围收敛：V1 不做真实在线支付、复杂组织同步、深度连接器产品化、私有化自动交付和全量知识图谱产品化。

## 2. V1 范围冻结

### 2.1 V1 必做

| 模块 | V1 目标 | 基线关系 |
| --- | --- | --- |
| 账号与租户 | 支持注册/登录、默认租户初始化、成员邀请和基础角色 | 基线已有，做 LexCog 流程封装 |
| 知识空间 | 支持创建、编辑、归档、选择和基础权限配置 | 基线知识库能力复用 |
| 文档入库 | 支持常见办公文档、PDF、Markdown、HTML、图片扫描件入库，展示状态、失败原因和重试入口 | 基线文档处理链路复用，补体验与限制 |
| 检索问答 | 支持知识空间问答、多轮追问、历史会话、依据不足提示 | 基线会话、消息、检索和问答链路复用 |
| 引用溯源 | 答案展示引用来源，支持查看原文片段，无权限引用不泄露 | 基线引用结构复用，补 UI 和权限校验 |
| 场景模板 | 首批制度问答、产品资料、客服知识、合同法务 | 基线 Agent / 知识库能力包装 |
| 基础权限 | 平台管理员、租户管理员、知识管理员、普通成员 | 基线 Owner/Admin/Contributor/Viewer 映射 |
| 商业审计 | 记录企业咨询、套餐调整、问答、引用查看、权限变更 | 基线审计扩展 |
| 套餐用量 | 租户版本、用户数、知识空间数、容量、问答额度、模型调用统计、超额提示 | LexCog 新增商业能力 |
| 线索管理 | 官网企业咨询进入后台或可导出列表 | LexCog 新增获客能力 |
| 运营后台 | 租户、用户、套餐、用量、线索、审计最小后台 | LexCog 新增运营能力 |

### 2.2 V1 不做

- 真实在线支付和自动续费。
- 复杂企业组织同步和客户部门树同步。
- 深度连接器产品化。
- 私有化自动化交付。
- 全量知识图谱产品化。
- 大规模多区域 SaaS 运维体系。
- 完整 CRM、邮件、发票、合同和财务系统集成。

## 3. 当前资产与依赖

| 资产 | 路径 | 用途 |
| --- | --- | --- |
| PRD | `LexCog-企业文档知识与推理智能体系统PRD.md` | V1/V2/V3 蓝图、基线边界、功能矩阵、验收标准 |
| 客户方案 | `LexCog-企业文档知识与推理智能体系统解决方案.md` | 客户价值、场景、部署、安全口径 |
| 竞品研究 | `LexCog-市场竞品研究与差异化建议.md` | 差异化、市场痛点、产品取舍 |
| 落地页 | `web/` | Vercel-ready 官网与线索入口演示 |
| 参考代码 | `C:\Users\jiach\Documents\Codex\WeKnora-reference` | WeKnora 基线代码学习和二次开发基线 |

正式开发前必须冻结参考代码基线：

- 确认使用的 WeKnora commit / release / tag。
- 保存基线审计记录：路由、数据模型、前端入口、部署依赖、许可证。
- 建议正式仓库单独创建，不直接在当前资料目录里混合开发。

## 4. 工程启动任务

### 4.1 仓库与分支

| 任务 | 输出 |
| --- | --- |
| 创建正式 LexCog 开发仓库 | 独立 git 仓库，包含 backend、frontend、deploy、docs |
| 引入 WeKnora 基线 | 明确引入方式：fork、subtree、直接导入或分层重构 |
| 建立分支策略 | `main`、`develop`、`feature/*`、`release/*` |
| 增加基础工程文档 | `README.md`、`.env.example`、`docs/dev-setup.md` |
| 建立口径隔离规则 | 公开材料禁用词扫描脚本和 CI 检查 |

### 4.2 本地最小启动

V1 正式开发前，需要先跑通 WeKnora 基线最小链路：

1. 后端服务启动。
2. 前端服务启动。
3. PostgreSQL / ParadeDB 可连接。
4. Redis 可连接。
5. 对象存储可用，至少本地存储或 MinIO。
6. 向量库可用，V1 建议优先使用基线默认或最小依赖组合。
7. 模型配置可用，至少具备一个知识问答模型和一个 embedding 模型。
8. 文档上传、解析、索引、问答、引用链路可完成。
9. RBAC 拦截可验证。

## 5. 复用 / 新增 / 改造清单

### 5.1 优先复用

| 能力 | 复用对象 | V1 处理方式 |
| --- | --- | --- |
| 认证与租户 | 用户、租户、成员、邀请、角色 | 改 LexCog 品牌与默认流程，保留核心机制 |
| 知识库 | document / FAQ / wiki 类型与配置 | V1 以 document 为主，FAQ/wiki 不作为首期强验收 |
| 文档处理 | 上传、解析、切分、索引、处理状态 | 补失败说明、重试入口、格式限制和用量计数 |
| 检索问答 | 会话、消息、引用、检索链路 | 补答案反馈、拒答提示、引用查看体验 |
| RBAC | Viewer / Contributor / Admin / Owner | 映射成 LexCog 业务角色 |
| Agent | 内置 Agent 与配置框架 | 首期只做模板包装，不开放复杂配置 |
| 模型配置 | 本地/远程/多厂商模型来源 | V1 暴露最小配置，复杂模型治理放 V2/V3 |
| 审计基线 | 现有审计表与管理 action | 增加商业审计 action |

### 5.2 V1 新增

| 能力 | 说明 |
| --- | --- |
| 套餐模型 | 免费版 / 标准版 / 专业版 / 企业版的租户版本字段、权益配置和展示（内部 code: lite / standard / pro / enterprise） |
| 用量统计 | 用户数、知识空间数、文档容量、问答额度、模型调用数 |
| 超额处理 | 超额提示、阻止或引导升级，后台人工调整额度 |
| 线索管理 | 官网企业咨询进入后台，可查询、标记状态、导出 |
| 商业审计 | 企业咨询、套餐调整、问答、引用查看、权限变更 |
| 运营后台 | 租户、套餐、用量、线索、基础审计查询 |
| LexCog 品牌层 | 登录、导航、工作台、后台、公开文案去来源化 |

### 5.3 V1 改造

| 改造项 | 目标 |
| --- | --- |
| 前端信息架构 | 从通用知识平台调整为 LexCog SaaS 工作台 |
| 默认知识空间流程 | 降低首次使用成本，支持场景模板初始化 |
| 问答体验 | 强化引用、依据不足、权限提示和反馈 |
| 管理后台入口 | 增加 SaaS 运营视角，而不是只保留系统设置 |
| 错误处理 | 文档处理、模型调用、额度超限、权限拦截可理解 |

## 6. 数据模型草案

以下为 V1 新增或扩展表草案，字段名称可在技术方案中按实际代码规范调整。

### 6.1 `lex_plans`

套餐定义表。

| 字段 | 类型建议 | 说明 |
| --- | --- | --- |
| `id` | string / uuid | 套餐 ID |
| `code` | string | `lite` / `standard` / `pro` / `enterprise` |
| `name` | string | 展示名称 |
| `monthly_price_cents` | integer nullable | 月付起售价，Enterprise 可为空 |
| `annual_price_cents` | integer nullable | 年付起售价，Enterprise 可为空 |
| `limits_json` | json | 用户、知识空间、容量、问答额度、模型调用等限制 |
| `features_json` | json | 套餐权益 |
| `is_public` | boolean | 是否在前台展示 |
| `created_at` / `updated_at` | datetime | 时间戳 |

### 6.2 `lex_tenant_subscriptions`

租户版本与额度表。

| 字段 | 类型建议 | 说明 |
| --- | --- | --- |
| `id` | uuid | 记录 ID |
| `tenant_id` | uuid / string | 关联租户 |
| `plan_code` | string | 当前套餐 |
| `status` | string | trial / active / suspended / expired |
| `started_at` | datetime | 生效时间 |
| `expires_at` | datetime nullable | 到期时间 |
| `overrides_json` | json | 人工调整额度 |
| `notes` | text | 运营备注 |
| `created_by` | string nullable | 操作人 |
| `created_at` / `updated_at` | datetime | 时间戳 |

### 6.3 `lex_usage_counters`

用量统计表。

| 字段 | 类型建议 | 说明 |
| --- | --- | --- |
| `id` | uuid | 记录 ID |
| `tenant_id` | uuid / string | 租户 |
| `period` | string | 统计周期，如 `2026-06` |
| `metric` | string | users / knowledge_spaces / storage_bytes / qa_count / model_calls |
| `used` | integer | 已用量 |
| `limit` | integer nullable | 限额 |
| `last_calculated_at` | datetime | 最近计算时间 |

### 6.4 `lex_leads`

企业咨询线索表。

| 字段 | 类型建议 | 说明 |
| --- | --- | --- |
| `id` | uuid | 线索 ID |
| `name` | string | 姓名 |
| `company` | string | 公司 |
| `contact` | string | 手机号或邮箱 |
| `plan_interest` | string | 意向版本 |
| `deployment_interest` | string | 部署方式 |
| `scenario_interest` | string | 关注场景 |
| `source` | string | 来源，如 landing_page |
| `status` | string | new / contacted / qualified / invalid |
| `owner_user_id` | string nullable | 跟进人 |
| `notes` | text nullable | 备注 |
| `created_at` / `updated_at` | datetime | 时间戳 |

### 6.5 `lex_commercial_audit_logs`

商业审计扩展表。若基线审计表可扩展，也可合并到基线审计表。

| 字段 | 类型建议 | 说明 |
| --- | --- | --- |
| `id` | uuid | 审计 ID |
| `tenant_id` | uuid / string | 租户 |
| `actor_user_id` | string nullable | 操作人 |
| `actor_role` | string nullable | 操作角色 |
| `action` | string | lead_submitted / plan_changed / qa_asked / citation_viewed / permission_changed |
| `target_type` | string | lead / tenant / session / message / knowledge_base / user |
| `target_id` | string nullable | 目标 ID |
| `outcome` | string | success / denied / failed |
| `details_json` | json | 脱敏详情 |
| `created_at` | datetime | 时间戳 |

### 6.6 `lex_deployment_profiles`

V1 可先建档不做自动交付，服务 V2/V3。

| 字段 | 类型建议 | 说明 |
| --- | --- | --- |
| `id` | uuid | 部署档案 ID |
| `tenant_id` | uuid / string | 租户 |
| `deployment_type` | string | saas / dedicated_cloud / private / hybrid |
| `model_strategy` | string nullable | 模型策略 |
| `storage_strategy` | string nullable | 存储策略 |
| `integration_notes` | text nullable | 集成说明 |
| `status` | string | evaluating / planned / active / archived |
| `created_at` / `updated_at` | datetime | 时间戳 |

## 7. API 草案

### 7.1 公开与获客

| 方法 | 路径 | 用途 | 权限 |
| --- | --- | --- | --- |
| `POST` | `/api/lex/leads` | 提交企业咨询 | public + rate limit |
| `GET` | `/api/lex/plans/public` | 获取公开套餐 | public |

### 7.2 租户与套餐

| 方法 | 路径 | 用途 | 权限 |
| --- | --- | --- | --- |
| `GET` | `/api/lex/admin/tenants` | 租户列表 | platform_admin |
| `GET` | `/api/lex/admin/tenants/:tenantId/subscription` | 租户版本与额度 | platform_admin / tenant_admin |
| `PUT` | `/api/lex/admin/tenants/:tenantId/subscription` | 人工调整版本和额度 | platform_admin |
| `GET` | `/api/lex/admin/tenants/:tenantId/usage` | 查询用量 | platform_admin / tenant_admin |
| `POST` | `/api/lex/admin/usage/recalculate` | 重新计算用量 | platform_admin |

### 7.3 线索后台

| 方法 | 路径 | 用途 | 权限 |
| --- | --- | --- | --- |
| `GET` | `/api/lex/admin/leads` | 线索列表 | platform_admin / sales_ops |
| `PATCH` | `/api/lex/admin/leads/:leadId` | 更新线索状态、备注、跟进人 | platform_admin / sales_ops |
| `GET` | `/api/lex/admin/leads/export` | 导出线索 | platform_admin |

### 7.4 商业审计

| 方法 | 路径 | 用途 | 权限 |
| --- | --- | --- | --- |
| `GET` | `/api/lex/admin/audit-logs` | 查询商业审计 | platform_admin / tenant_admin / auditor |
| `POST` | 内部服务调用 | 写入商业审计事件 | internal |

### 7.5 用量拦截

| 方法 | 路径 | 用途 | 权限 |
| --- | --- | --- | --- |
| 内部中间件 | knowledge upload / qa / model call | 写入用量并校验额度 | internal |

## 8. 页面清单

### 8.1 客户侧页面

| 页面 | V1 要求 |
| --- | --- |
| 登录 / 注册 | LexCog 品牌化，支持免费注册入口 |
| 首次进入引导 | 创建或进入默认租户，提示创建首个知识空间 |
| 知识空间列表 | 展示名称、场景、文档数、处理状态、权限范围 |
| 知识空间详情 | 文档列表、上传入口、解析状态、重试入口 |
| 问答工作台 | 问题输入、答案、引用、历史会话、依据不足提示 |
| 场景模板选择 | 制度问答、产品资料、客服知识、合同法务 |
| 套餐与用量 | 当前版本、额度、已用量、超额提示、升级咨询 |

### 8.2 运营后台页面

| 页面 | V1 要求 |
| --- | --- |
| 租户列表 | 租户、版本、状态、用户数、文档量、问答量 |
| 租户详情 | 套餐、用量、成员、知识空间、备注 |
| 套餐调整 | 手动调整版本、额度、有效期，写入审计 |
| 线索管理 | 企业咨询列表、状态、跟进人、备注、导出 |
| 商业审计 | 按租户、用户、动作、时间查询 |
| 系统配置最小页 | 模型配置入口、存储/向量库状态提示，不展开复杂配置 |

## 9. 开发顺序

### M0：基线启动与审计

- 冻结 WeKnora 基线 commit / release。
- 完成本地最小链路启动。
- 记录可直接复用、需封装、需新增模块。
- 输出 `docs/dev-setup.md` 和 `.env.example`。

验收：本地能完成登录、知识空间、上传、解析、问答、引用、权限拦截最小链路。

### M1：LexCog 品牌与信息架构

- 替换前端品牌、导航、登录页和工作台入口。
- 去除客户可见来源背景。
- 建立用户工作台和运营后台入口。

验收：客户侧页面不出现来源背景词；公开材料禁用词扫描通过。

### M2：SaaS 套餐与租户版本

- 新增套餐、租户版本、额度和用量表。
- 实现租户版本查询、后台调整和基础用量统计。
- 接入用户数、知识空间数、文档容量、问答次数统计。

验收：后台可查看和调整租户版本；超额提示可触发。

### M3：线索与企业咨询入口

- 官网表单接入真实 API。
- 线索进入运营后台。
- 支持状态更新、备注、导出。
- 写入商业审计。

验收：提交企业咨询后后台可见，状态可流转，审计可查询。

### M4：知识空间、文档与问答体验

- 封装知识空间默认配置。
- 补文档处理失败原因、重试入口、格式/容量提示。
- 问答工作台强化引用、依据不足、反馈和权限提示。

验收：授权用户可问答并查看引用；无权限用户不能检索或查看未授权文档。

### M5：商业审计与权限映射

- 建立 LexCog 角色映射。
- 扩展商业审计 action。
- 权限变更、问答、引用查看、套餐调整写入审计。

验收：V1 商业审计最小集可查询，字段包含租户、用户、动作、目标、结果、时间。

### M6：V1 验收与封版

- 编写端到端验收脚本。
- 补充用户手册和运维说明。
- 完成公开材料禁用词扫描。
- 完成 V1 验收清单。

验收：第 10 章的 V1 验收用例全部通过，并满足第 12 章的 V1 完成定义。

## 10. 验收用例

### 10.1 核心链路

| 编号 | 用例 | 预期 |
| --- | --- | --- |
| A-01 | 提交企业咨询 | 后台生成线索，状态为 new |
| A-02 | 平台管理员创建租户并分配套餐 | 租户版本、额度和有效期可见 |
| A-03 | 租户管理员邀请成员 | 成员登录后只进入所属租户 |
| A-04 | 知识管理员创建知识空间 | 知识空间出现在列表，可配置场景 |
| A-05 | 上传文档并等待解析 | 文档状态可见，成功后参与问答 |
| A-06 | 文档解析失败 | 展示失败原因和重试入口 |
| A-07 | 普通成员发起问答 | 返回答案和引用来源 |
| A-08 | 查看引用片段 | 展示授权范围内原文片段 |
| A-09 | 提问依据不足的问题 | 返回依据不足提示，不编造答案 |
| A-10 | 无权限用户访问知识空间 | 被拒绝，且不泄露文档标题、片段或元数据 |

### 10.2 商业化链路

| 编号 | 用例 | 预期 |
| --- | --- | --- |
| B-01 | 超过知识空间数量限制 | 阻止创建或提示升级 |
| B-02 | 超过问答额度 | 给出超额提示并写入用量记录 |
| B-03 | 后台调整租户套餐 | 版本生效，写入审计 |
| B-04 | 查看租户用量 | 用户数、知识空间、容量、问答额度展示正确 |
| B-05 | 导出线索 | 仅平台管理员可导出 |

### 10.3 审计链路

| 编号 | 用例 | 预期 |
| --- | --- | --- |
| C-01 | 提交企业咨询 | 生成 lead_submitted 审计 |
| C-02 | 发起问答 | 生成 qa_asked 审计 |
| C-03 | 查看引用 | 生成 citation_viewed 审计 |
| C-04 | 修改权限 | 生成 permission_changed 审计 |
| C-05 | 修改套餐 | 生成 plan_changed 审计 |

### 10.4 口径链路

| 编号 | 用例 | 预期 |
| --- | --- | --- |
| D-01 | 扫描客户公开材料来源背景词 | 无命中 |
| D-02 | 扫描旧版试用、旧版活动命名和固定周期承诺 | 无命中 |
| D-03 | 扫描内部 PRD 和启动包 | 允许出现 WeKnora、开源项目、二次开发 |

## 11. 测试与质量门禁

V1 每次合并前至少需要通过：

- 后端单元测试：覆盖新增套餐、用量、线索、商业审计逻辑。
- 前端类型检查和构建。
- API 集成测试：线索、套餐、用量、审计。
- E2E 冒烟测试：登录、租户、知识空间、上传、问答、引用、权限、用量。
- 禁用词扫描：公开材料不出现来源背景和旧口径。
- 数据迁移回滚检查：新增表可迁移、可回滚、可重复执行。

## 12. V1 完成定义

V1 可以进入对外试运行的条件：

- SaaS 在线版可完成免费注册到租户开通，并支持企业咨询线索进入后台。
- 租户管理员可创建知识空间并上传文档。
- 文档可解析、索引并参与问答。
- 答案可展示引用来源，依据不足时有明确提示。
- 基础 RBAC 可阻止未授权访问和引用泄露。
- 免费版 / 标准版 / 专业版 / 企业版版本信息可展示，租户版本和基础用量可查询，且内部 code 映射正确。
- 超额提示可用。
- 商业审计最小集可查询。
- 运营后台可管理租户、套餐、用量和线索。
- 公开页面和客户材料禁用词扫描通过。
- 已复用的 WeKnora 基线能力完成运行级冒烟验证。

## 13. 需要单独输出的后续文档

| 文档 | 建议时机 | 内容 |
| --- | --- | --- |
| 技术方案 | 开发前 | 架构、模块边界、数据表、API、权限、用量、审计 |
| 接口设计 | M1 前 | 请求/响应、错误码、权限、分页、审计字段 |
| 数据迁移方案 | M2 前 | 新增表、索引、回滚、兼容策略 |
| 测试计划 | M3 前 | 单测、集成、E2E、禁用词扫描、验收脚本 |
| V1 用户手册 | M6 前 | 管理员和普通用户操作说明 |
| V1 运维说明 | M6 前 | 启动、配置、日志、备份、常见问题 |
