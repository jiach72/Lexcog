# LexCog SaaS 权限矩阵

本文档是 LexCog SaaS 商业权限、平台托管能力和前后端隐藏规则的持续参考。修改套餐、菜单、模型/API 路由、知识库、智能体、共享空间、扩容包或解析链路前，先对照本文件。

## 核心原则

SaaS 租户购买和使用产品能力，不配置底层基础设施。

平台管理员统一维护：大模型、Embedding、Rerank、VLM、ASR、向量数据库、解析/OCR、联网搜索、存储引擎、MCP、数据源、IM 通道和外部服务凭证。

当前平台默认向量数据库为 pymilvus/Milvus。部署层可写 `RETRIEVE_DRIVER=pymilvus`，后端会归一到现有 `milvus` 引擎；即使部署环境漏传 `RETRIEVE_DRIVER`，后端也必须按平台默认 `pymilvus` 处理。主 Docker Compose 必须默认启动 `WeKnora-milvus` 并让 App 等待其健康后启动。

知识图谱数据库是可选增强链路，使用 Neo4j，不替代也不冲突 pymilvus/Milvus。启用时部署层应设置 `ENABLE_GRAPH_RAG=true`、`NEO4J_ENABLE=true`、`NEO4J_URI=neo4j://neo4j:7687`，App 仍通过 Docker 网络访问容器内 `neo4j:7687`；宿主机 Neo4j 控制台/Bolt 端口可通过 `NEO4J_HTTP_PORT`、`NEO4J_BOLT_PORT` 覆盖，避免 Windows 本机端口冲突。

Lite、Standard、Pro、Enterprise 租户侧请求即使携带历史字段或绕过前端传入模型/向量库/存储配置，也不能改变 SaaS 运行时策略。前端隐藏只是体验层，后端必须兜底。

## 角色

| 角色 | 作用域 | 底层 API/模型/向量库配置 | 租户业务管理 |
| --- | --- | --- | --- |
| SystemAdmin | 平台级 | 允许 | 可跨租户运营和排障 |
| Tenant Owner | 本租户 | 禁止 | 允许，受套餐限制 |
| Tenant Admin | 本租户 | 禁止 | 允许，受套餐限制 |
| Tenant Member | 本租户 | 禁止 | 只能使用已授权业务功能 |
| Tenant Viewer | 本租户 | 禁止 | 只读业务访问 |

## 套餐

| 能力 | Lite | Standard | Pro | Enterprise |
| --- | --- | --- | --- | --- |
| 公开价格 | 原价 ¥99/月，限时免费 3 个月 | 自助付费 | 自助付费 | 联系顾问 |
| 成员 | 1 | 套餐额度 + 统一扩容包 | 套餐额度 + 统一扩容包 | 自定义 |
| 知识空间 | 套餐额度 + 统一扩容包 | 套餐额度 + 统一扩容包 | 套餐额度 + 统一扩容包 | 自定义 |
| 存储 | 套餐额度 + 统一扩容包 | 套餐额度 + 统一扩容包 | 套餐额度 + 统一扩容包 | 自定义 |
| 月问答额度 | 套餐额度 + 统一扩容包 | 套餐额度 + 统一扩容包 | 套餐额度 + 统一扩容包 | 自定义 |
| 月解析文档数 | 套餐额度 | 套餐额度 | 套餐额度 | 自定义 |
| 智能体 | 1 个租户自建/模板启用智能体 | 3 个 | 10 个 | 自定义 |
| 共享空间 | 隐藏并后端禁止 | 隐藏并后端禁止 | 隐藏并后端禁止 | 开放 |
| KB/Agent 分享 | 隐藏并后端禁止 | 隐藏并后端禁止 | 隐藏并后端禁止 | 开放 |
| 模型/API/向量库配置 | 租户不可见不可配 | 租户不可见不可配 | 租户不可见不可配 | 租户不可见不可配，由平台代配置 |

## 运行时规则

1. 新注册用户无需配置 API、模型、向量库、解析凭证或存储凭证，注册后即可创建知识空间、上传文档、问答。
2. 新建 KB 必须写入平台默认 embedding 和 summary 模型。SystemAdmin 新建 KB 若模型为空，也必须补默认模型。
3. 历史 KB 若模型字段为空，解析、摘要、问题生成、向量更新等运行时入口必须先补平台默认模型；无法补齐时要显式失败并写明原因，不能一直停在 `processing`。
4. 平台模型当前存放在租户 `10000`。SaaS 租户运行时必须能读取租户 `10000` 的平台模型，即使老数据没有标记 `is_builtin=true`。
5. Lite/Standard/Pro 请求中的 `model_id`、`summary_model_id`、`agent.model_id`、`rerank_model_id`、`vlm_model_id`、`asr_model_id`、`embedding_model_id`、`vector_store_id`、storage provider 等字段不能影响 SaaS 运行时策略。
6. SystemAdmin 可以显式配置平台模型、向量库和外部凭证；SystemAdmin 自己创建业务 KB 时，保留显式存储/向量库选择，但空模型字段仍补平台默认值。
7. 新建 SaaS KB 强制平台默认向量库/存储策略；已有 KB 的历史向量库绑定先保留，避免检索中断。
8. 文件上传、URL 导入、file URL 导入、手工知识、段落导入、重解析和 Asynq worker 入口都必须在构造 `KnowledgeProcessConfig` 或写入 `knowledges` 前应用平台默认模型，并把 resolved `embedding_model_id` 回写到知识记录。不能只在前端隐藏模型选择，也不能只在 embedding 阶段临时补内存值。
9. 成员新增必须统一经过 `TenantMemberService.AddMember`，直接添加、单人邀请接受、分享链接接受、邀请注册自动加入都必须受 `CheckUserQuota` 兜底。额度满时 HTTP 层必须把商业 `AppError` 原样返回，例如成员超额返回 429，而不是包装成 500 或“邀请链接失效”。
10. 重启时发现遗留 `processing` 任务，当前会通过启动恢复逻辑标记为失败并记录 `Task interrupted due to application restart`，避免页面无限解析中。用户可通过重解析重新入队。后续若要改成自动恢复，必须确保能重建真实 Asynq payload 并重新入队，不能只把数据库状态改回 `pending`。
11. Redis/Asynq 分布式模式下，启动恢复不能直接失败化 `finalizing` 文档；`finalizing` 后续可能还有 durable queue / `task_pending_ops` 中的 Wiki、摘要、问题生成等后处理任务。真正孤儿的 `finalizing` 文档交给 queue-aware housekeeping 结合任务队列和 span heartbeat 判断。
12. 历史 Wiki KB 即使 `wiki_config.synthesis_model_id`、`summary_model_id` 为空，Wiki ingest 运行时也必须先应用平台默认模型，不能因为历史字段缺失导致 `missing_synthesis_model`。
13. 后处理或 Wiki 成功推进文档完成态时必须清空旧的 `error_message`，避免 UI 在 `completed` 状态下仍显示历史失败原因。
14. 平台默认模型选择不能依赖数据库返回顺序。若没有 `is_default=true`，运行时必须按平台策略稳定优先租户 `10000` 下的智谱模型，例如 `embedding-3`、`glm-4.7*`、`rerank`，不能绑定到测试或临时 `codex-mimo-*` 模型。KB 创建/解析、问答、Agent rerank、知识搜索、Memory、Evaluation 等运行时入口必须共享同一个平台模型选择器。
15. 前端运行包必须和后端平台托管策略同步发布。旧前端会继续请求已收紧为 SystemAdmin-only 的 `/models`、`/im-channels`、`/web-search-providers`，可能在上传/创建前置链路造成 403 或页面卡住。前端容器启动时必须写入当前主 bundle 的 `BUILD_ID`，前端启动时若发现页面正在运行的 `/assets/index-*.js` 与 `BUILD_ID` 不一致，应单次强制刷新。
16. 应用启动后必须 best-effort 归一化历史数据：只填充空的 `knowledge_bases.embedding_model_id`、`knowledge_bases.summary_model_id` 和 `knowledges.embedding_model_id`，不得覆盖已有绑定。这样用户重新登录或旧前端刷新后不会因为历史空字段被误判为“未初始化”。
17. Wiki 生成是后台增强能力，不是文档解析完成的阻塞条件。开启 Wiki 的 KB 上传文档时，主解析、向量化、摘要/问题/图谱等计数型后处理完成后即可进入 `completed`；Wiki ingest 可以继续通过 `task_pending_ops` 重试或进入 dead-letter，不能因为智谱 429 或 Wiki LLM 失败让用户页面一直显示解析中。
18. Wiki ingest 单次 LLM 调用必须使用独立短超时，不能继承 Asynq 批任务的长 deadline。遇到智谱 `status code: 429`、`status: 429` 等限流错误时按 transient 处理并有界重试；同一 KB 已有 active lock 时，触发任务应调度 follow-up 后退出，避免纯锁冲突耗尽重试并进入 dead-letter。
19. 重新登录、OIDC 登录、Lite auto-setup 和邀请注册自动登录都必须先重置会话级前端状态。要清理旧租户的 Lite 标记、选中租户、成员快照、知识库缓存、上次模型选择、商业能力缓存、共享空间缓存和编辑资源缓存；旧账号请求晚到时不得写回新账号 store。
20. 前端必须区分 `pending/processing` 主解析阶段与 `finalizing` 后台增强阶段。`finalizing` 表示正文解析和基础索引已可用，UI 应展示“已可用，后台优化中/摘要生成中”，继续轮询状态但不能让用户误以为文档正文仍未解析出来。
21. 若前端请求因旧 `X-Tenant-ID` 返回 `Forbidden: insufficient permissions to access target tenant`，必须清理本地选中租户并在不携带租户头的情况下自动重试一次。该兜底只处理陈旧租户上下文，不能吞掉普通 403 或 SystemAdmin-only 权限错误。
22. Neo4j 图谱增强启用后，基础 RAG 仍走 pymilvus/Milvus；`/api/v1/system/info` 应同时显示 `vector_store_engine:"milvus"` 和 `graph_database_engine:"Neo4j"`。图谱开关只影响实体关系提取与图谱查询，不应改变既有文档向量化、问答和知识库默认向量库策略。

## UI 隐藏规则

Lite/Standard/Pro 用户不展示：模型设置、向量库设置、存储引擎设置、解析/OCR 凭证、联网搜索供应商凭证、MCP/数据源外部凭证、共享空间、KB 分享、Agent 分享。

Tenant Owner/Admin 展示：套餐、用量、扩容包卡片、成员管理（仅套餐允许多人时）、知识空间、智能体、问答和业务设置。

Lite/Standard/Pro 左侧主菜单必须直接展示“套餐升级”入口，点击后进入租户套餐与用量页。升级入口不能只藏在系统设置深层；普通成员可查看当前套餐和用量，但购买按钮仍按 Owner/Admin 权限隐藏。

Tenant Member/Viewer 只展示与其角色和套餐相关的业务使用页。不能用的权限和功能应隐藏，避免普通用户看到不可操作入口。

SystemAdmin 展示：平台运营、系统设置、模型管理、向量库管理、解析/存储/搜索/MCP/数据源/IM 配置、商业运营后台和租户排障入口。

普通 SaaS 用户不应触发底层 IM、模型、联网搜索等配置接口。即使深层组件被旧入口、缓存状态或 deep link 挂载，组件内部也必须先按 `capabilities` 短路并清空本地缓存。

初始化配置接口 `/initialization/config/:kbId` 和 `/initialization/initialize/:kbId` 属于底层模型、解析、存储和多模态配置入口，必须仅限 SystemAdmin。Tenant Owner/Admin 即使拥有 KB，也不能通过旧页面或 deep link 修改这些字段。

共享空间动作（创建、加入、申请加入、设置、退出、删除）只对 Enterprise 当前租户 Owner/Admin 展示。Lite/Standard/Pro 的 Owner/Admin 也不能看到这些动作；SystemAdmin 或跨租户运营员可以在排障/运营上下文中保留操作入口。后端 `organization`、`kbshare`、`agent_share` 服务必须继续调用 `RequireEnterpriseSharing` 兜底。

## 扩容包

统一扩容包适用于 Lite、Standard、Pro：

| 扩容包 | 计量维度 |
| --- | --- |
| 成员扩容 | 增加成员数 |
| 知识空间扩容 | 增加知识空间数 |
| 存储扩容 | 增加存储字节数 |
| 问答扩容 | 增加月问答额度和相关模型调用额度 |

扩容包在租户侧以卡片 section 展示，只有当前租户 Owner/Admin 可直接点击购买；普通成员只看当前套餐和用量，不展示购买 section。SystemAdmin 或跨租户运营员不在租户自助页代购，统一走运营后台 `/lex/admin` 处理订单。Enterprise 扩容走顾问报价，不进入自助购买流。

## 当前已验证事项

- 新自注册租户创建 KB 时会写入平台默认 `embedding_model_id` 和 `summary_model_id`。
- 新建 SaaS KB 会忽略租户传入的 `vector_store_id` 和显式 storage provider。
- SystemAdmin 新建 KB 若模型字段为空，会补平台默认模型，同时保留显式存储选择。
- 历史空模型 KB 在解析、摘要、问题生成、向量更新入口会运行时补默认模型。
- 文件上传、URL 导入、file URL 导入、手工知识、段落导入、重解析和 Asynq worker 入口会在处理前应用平台默认模型，并把 resolved `embedding_model_id` 写回 `knowledges`。
- 若平台默认模型缺失，文档处理会显式失败，不再长时间停留在 `processing`。
- 历史 Wiki KB 在 `wiki_config.synthesis_model_id` 为空时，Wiki ingest 会先补平台默认 summary/synthesis 模型再执行。
- Redis/Asynq 分布式启动恢复已改为不失败化 `finalizing` 文档，避免重启后把仍可恢复的 Wiki 后处理文档误标为 `failed`。
- `FinalizeSubtask` 推进文档到 `completed` 时会清空历史 `error_message`。
- 无 `is_default` 平台模型时，默认模型选择会稳定优先智谱平台模型，不再因数据库顺序绑定到 `codex-mimo-*` 临时验证模型。
- QA、Agent rerank、知识搜索、Memory 和 Evaluation 已接入同一个平台模型选择器，避免重新登录或启用旁路能力后落回数据库首条模型。
- 启动归一化会把历史空模型 KB 和历史空模型文档回填到平台默认模型，解决管理员或老租户重新登录后旧知识库被前端/运行时误判为不可解析的问题。
- 启动归一化会收口旧版本遗留的 Wiki-only `finalizing` 文档：仅当文档只剩 1 个 pending 槽、摘要已完成/无需摘要，并且 `task_pending_ops` 或 `task_dead_letters` 存在对应 `wiki:ingest` 证据时，才把文档标记为 `completed`，避免误伤真正还在后处理的文档。
- Wiki ingest worker 不再调用 `FinalizeSubtask`，避免后台 Wiki 成功/失败误扣摘要、问题生成或图谱的计数槽。
- 成员邀请和分享链接接受路径会通过 `TenantMemberService.AddMember` 检查套餐成员额度；HTTP 层已验证成员超额时返回 429，避免 Lite 用户通过邀请链路静默扩员。
- IM 通道概览组件内部已加 `capabilities` 短路；非 SystemAdmin 即使组件被挂载也不会请求 `/im-channels`。
- Agent 编辑器资源预取已按 `capabilities` 收紧；非 SystemAdmin 不预取 MCP、存储引擎和解析器配置，避免普通 SaaS 页面触发平台配置接口 403。
- IM 通道编辑面板内部已加 `capabilities` 短路；非 SystemAdmin 即使通过旧入口或 deep link 挂载组件，也不会请求、创建、更新、删除或切换 `/im-channels`。
- 2026-06-24 当前运行前端镜像为 `sha256:5f14ddfebea6f5b0a616014b00d9428c335961b1e6ef227aa9908ed2e2f5f94d`，容器内 `index.html` 主 bundle 与 `/config.js` 的 `BUILD_ID` 均为 `/assets/index-p93_Me-L.js`。旧浏览器日志里的 `index-CbJHHz12.js` 属于旧 bundle，会继续触发已收紧为 SystemAdmin-only 的 `/models` 等接口 403。前端已加入运行时 BUILD_ID 检查，发现旧 bundle 仍在运行时会单次强制刷新。
- 2026-06-24 使用 SystemAdmin `21166559@qq.com` 的有效 token 直接请求 `/api/v1/auth/me`、`/api/v1/models`、`/api/v1/lex/me/capabilities` 均返回 200，后端 SystemAdmin 身份和模型配置链路正常。
- 2026-06-24 SystemAdmin 在 `合同法务知识空间` 上传 txt 冒烟文件，接口层从 `pending/finalizing` 推进到 `completed` 并可删除；期间智谱摘要/问题生成出现过 429，但当前后处理会 fallback 并最终完成主解析。
- 2026-06-24 管理员重新登录场景复查：无痕 Chrome 注入同一管理员登录态访问 `合同法务知识空间`，页面运行 bundle 与 `BUILD_ID` 一致，`/auth/me`、`/models`、`/lex/me/capabilities`、KB 详情、文档列表接口均返回 200，无 403 或控制台错误。
- 2026-06-24 管理员页面中 `储能BMS算法深度调研.md` 显示“解析失败”的直接原因是应用重启残留：`error_message = Task interrupted due to application restart`。已通过 `/api/v1/knowledge/{id}/reparse` 重新解析，状态从 `processing` 推进到 `completed/completed`，页面复查不再出现“解析失败”。
- 2026-06-24 Lite 租户重启中断残留复查：租户 `10001` 的 DOCX 文档和租户 `10003` 的 PDF 文档均因 `Task interrupted due to application restart` 停在 `failed`。分别用各自 Lite Owner 登录态调用 `/api/v1/knowledge/{id}/reparse` 后，均推进到 `completed/completed`。当前数据库内未删除知识文档的 `parse_status` 全部为 `completed`。
- 2026-06-24 重新登录/切账号前端修复：普通登录、邀请注册自动登录、OIDC 登录和 Lite auto-setup 都接入统一会话重置；非 Lite 登录会清掉旧 `lexcog_lite_mode`、`X-Tenant-ID` 选择、成员和上次模型选择；资源 store 增加代际保护，防止旧请求晚到后把旧账号模型/知识库/智能体/外部 API 数据写回新会话。已新增 `sessionReset` 回归测试，并通过前端 `npm run test`、`npm run type-check`、`npm run build`。
- 2026-06-24 管理员重新登录后上传 txt 冒烟文件，后端证据显示主解析和向量入库约 1 秒完成，随后摘要/问题生成阶段因智谱 429 短暂进入 `finalizing`，最终推进到 `completed/completed`。前端已改为把 `finalizing` 展示为“正文已可用，后台优化中”，上传后详情页和知识库列表页会短轮询直到状态收敛，避免用户把后台增强误判为“解析不出来”。
- 2026-06-24 管理员重新登录后页面解析复查：重新打包 `wechatopenai/weknora-ui:latest` 并强制重建 `WeKnora-frontend`，运行镜像 ID 与本地最新镜像一致，`/config.js` 和 `index.html` 均指向 `/assets/index-BqigL-wu.js`。使用 SystemAdmin `21166559@qq.com` 的有效 token 直接上传 txt 到 `合同法务知识空间`，状态从 `pending/processing` 推进到 `completed/completed/enabled`，删除临时冒烟文件后未删除文档均为 `completed`。日志中仍可见智谱 429，但只影响 Wiki ingest 后台增强重试，不阻塞主解析。
- 2026-06-24 10:58 管理员重新登录后解析链路复验：强制重建 `WeKnora-app` 和 `WeKnora-frontend`，运行镜像分别为 `wechatopenai/weknora-app:latest@sha256:563f53bca189b34f0f598f97df2121b7ef29468a34b5a9f911c00e942bda8297` 与 `wechatopenai/weknora-ui:latest@sha256:a97071796ae085ef81634b2f5ccdd081a3184584362a6770b0a2ff52643d02a7`，`/config.js` 与 `index.html` 均指向 `/assets/index-BE7oqV6m.js`。使用 SystemAdmin `21166559@qq.com` 上传 txt 冒烟文件 `766d4549-d121-4550-9c89-66462c9bc45b`，状态在约 2 秒内进入 `completed/enabled/completed`，所有 span 均为 `done`。日志中智谱摘要与问题生成返回 429，但摘要阶段使用正文 fallback 生成 summary chunk 并释放 `finalizing`，未删除文档最终全部为 `completed`；临时冒烟文件已提交删除任务。
- 2026-06-24 11:12 平台托管接口复查：重建并重启 `WeKnora-app` 后，运行镜像为 `wechatopenai/weknora-app:latest@sha256:6e81cc9fa68403f4ccbbc8ab894a9684e6ae512b113687798ecd1a90758fb1ce`。使用 Lite Owner `liteueser@qq.com` 的有效 token 请求 `/initialization/config/:kbId`、`POST /initialization/initialize/:kbId`、`PUT /initialization/config/:kbId`、`/models`、`/vector-stores`、`/system/parser-engines`、`/cloud-parsing/status` 均返回 403；使用 SystemAdmin `21166559@qq.com` 请求 `/models`、`/vector-stores`、`/system/parser-engines` 返回 200。路由层已补测试覆盖初始化配置读写必须 SystemAdmin。
- 2026-06-24 12:07 管理员重新登录后的 403 根因复盘：后端日志显示管理员 token 属于租户 `10000`，但浏览器旧本地状态仍向 `/api/v1/models` 和 `/api/v1/auth/me` 携带 `X-Tenant-ID: 10003`，导致 `Forbidden: insufficient permissions to access target tenant`。前端普通 axios 请求、SSE 问答、初始化手写 fetch、受保护文件 fetch 均必须统一调用租户头校验；旧租户 ID 不属于当前 token 用户 home tenant、membership 或跨租户权限时要移除 `lexcog_selected_tenant_id` 和 `lexcog_selected_tenant_name`。
- 2026-06-24 12:25 重新打包前端并重启 `WeKnora-frontend`，本地 `wechatopenai/weknora-ui:latest` 镜像为 `sha256:01fa1b31b3760415fe7744c340adbba6b079a7a0f89884cd3aa567226371160c`，`index.html` 主 bundle 为 `/assets/index-BnBchfyi.js`。新增 `tenantHeader` 回归测试覆盖旧 Lite/Standard/Pro 租户 ID 不会带入管理员新登录，同时合法租户切换仍会保留；前端 `npm run test -- src\utils\tenantHeader.test.ts src\stores\sessionReset.test.ts`、`npm run type-check`、`npm run build` 均通过。前端重启后 5 分钟 app 日志未再出现 `tenant 10003` 或 `Forbidden: insufficient permissions`。
- 2026-06-24 12:39 针对“管理员重新登录后页面不能解析”追加前端请求层兜底：axios 收到旧租户上下文导致的 `Forbidden: insufficient permissions to access target tenant` 时，会清除 `lexcog_selected_tenant_id` / `lexcog_selected_tenant_name` 并自动重试一次无租户头请求。重新构建并替换 `WeKnora-frontend` 后，运行镜像为 `wechatopenai/weknora-ui:latest@sha256:971ea16d0eadd9007d31117bb0c16da686443404d336785bb75bdb1b22ee94f6`，`index.html` 与 `/config.js` 均指向 `/assets/index-CpYai527.js`。当前未删除文档状态汇总为 13 个 `completed/completed/enabled`，重启后日志未再出现 `tenant 10003` 或 `insufficient permissions to access target tenant`。
- 2026-06-24 12:54 文件内容预览崩溃根因确认并修复：`getDown()` 走项目级 axios 实例时，响应拦截器已经把下载响应解包成 `Blob`；旧实现继续读取 `res.data`，会返回 `undefined`，导致 `DocumentPreview.ensureBlobType` 读取 `blob.type` 时抛出 `Cannot read properties of undefined (reading 'type')`。已新增 `unwrapDownloadResponse` 回归测试，修复 `getDown()` 同时兼容已解包 `Blob` 和原始 axios response，并给文档/音频预览入口加 Blob 防御校验。前端 `npm run test -- src\utils\downloadResponse.test.ts src\utils\tenantHeader.test.ts src\stores\sessionReset.test.ts`、`npm run type-check`、`npm run build` 均通过。Docker Hub 拉取 `nginx:stable-alpine` 元数据 EOF，故本次使用当前前端备份镜像重新打包 dist，并显式恢复 `ENTRYPOINT ["/docker-entrypoint.sh"]`；运行镜像为 `wechatopenai/weknora-ui:latest@sha256:ab4c296a1f256714db54df209dd15c6960d877120a0d228516d9b093f69ac9e4`，`/config.js` 和页面入口均指向 `/assets/index-BkcSCOmC.js`。
- 2026-06-24 14:50 PDF 预览被 Chrome 内置 PDF 查看器提示“该内容被屏蔽”根因确认并修复：`document-preview.vue` 对 PDF 使用 `iframe src=blob:`，但前端 Nginx CSP 只有 `worker-src blob:` / `script-src blob:`，没有 `frame-src blob:`，导致浏览器阻止 blob iframe 导航。已在 `frontend/nginx.conf` 的所有 CSP 位置添加 `frame-src 'self' blob:`，保持 `object-src 'none'` 不变。验证：`npm run build` 通过，重建并重启 `WeKnora-frontend` 后，`/` 与 `/config.js` 响应头均包含 `frame-src 'self' blob:`，运行 `BUILD_ID` 为 `/assets/index-D0MnuhIl.js`。
- 2026-06-24 Lite 用户 `liteuser2` 的 KB `222` 主解析、向量化和摘要均已完成，但 Wiki 页显示 4 个待处理任务。证据显示 `wiki:active:<kbID>` 锁持续续租，后续 `wiki:ingest` 因锁冲突进入 dead-letter；根因是 Wiki LLM 调用继承 60 分钟 Asynq deadline，智谱 429 文本未被 transient 识别，且锁冲突会消耗 Asynq 重试。已收紧为每次 Wiki LLM 调用独立短超时、识别 `status code: 429` / `status: 429`，锁冲突有 pending 时调度 follow-up 并退出。
- 2026-06-24 左侧菜单新增“套餐升级”入口，直接打开 `/platform/settings?section=tenant`，让 Lite/Standard/Pro 用户能从主导航进入套餐与用量、统一扩容包卡片。购买动作仍由租户页按 Owner/Admin 和非 Enterprise 自助购买规则控制。
- 2026-06-24 13:21 平台默认向量库确认：`docker-compose.yml` 默认 `RETRIEVE_DRIVER=${RETRIEVE_DRIVER:-pymilvus}`，后端通过 `NormalizeRetrieveDrivers` 归一为 `milvus` 并成功注册 `Register milvus retrieve engine success`。`WeKnora-milvus` 已作为默认服务启动并健康；宿主机只暴露 `19530`，`9091` 仅保留为容器内部健康检查端口，避免 Windows 端口冲突导致 Milvus/App/Frontend 停在 `Created` 状态。
- 2026-06-24 13:45 共享空间前端隐藏复查：组织空间入口仍只对 Enterprise 开放；在 Enterprise 内，创建空间、加入/申请加入、空间设置、退出空间、删除空间等管理动作仅对当前租户 Owner/Admin、跨租户运营员或 SystemAdmin 渲染。Contributor/Viewer/Member 只看共享资源，不再看到不可点击的创建/加入按钮或设置菜单。新增 `canManageOrganizationActionsForContext` 覆盖 Lite/Standard/Pro/Enterprise 的 owner/admin/member/viewer 矩阵；前端 `npm run test -- src\stores\commercialCapabilityAccess.test.ts`、`npm run type-check`、`npm run build` 均通过。
- 2026-06-24 13:37 后端平台默认向量库兜底：新增 `DefaultRetrieveDriver=pymilvus`，`NormalizeRetrieveDrivers("")` 和 `BuildEnvVectorStores("")` 都会得到 Milvus 默认引擎/虚拟 store，避免非 compose 部署漏传 `RETRIEVE_DRIVER` 时退化成无向量引擎。已通过 `go test ./internal/types`。
- 2026-06-24 13:41 App 镜像已重建并重启：运行镜像为 `wechatopenai/weknora-app@sha256:360ab2ee8807f913e0a6223adcebccc8e372f433a22bdb62492836045ae1ed1e`，容器内 `RETRIEVE_DRIVER=pymilvus`，启动日志确认 `Register milvus retrieve engine success`，`WeKnora-app` 与 `WeKnora-milvus` 均为 healthy。
- 2026-06-24 13:53 扩容购买入口复查：租户信息页的“统一扩容包”购买入口只对 Lite/Standard/Pro 的当前租户 Owner/Admin 展示；Tenant Member/Viewer/Contributor 隐藏购买 section，Enterprise 隐藏自助购买，SystemAdmin/跨租户运营员改走运营后台。后端 `CreateAddonOrder` 已校验当前订阅套餐，Enterprise 返回 `enterprise addons require advisor quote`，非适用 scope 返回 `addon product is not available for current plan`。已通过 `npm run test -- src\stores\commercialCapabilityAccess.test.ts`、`npm run type-check`、`go test ./internal/application/service -run TestLexCommercialService`。
- 2026-06-24 14:05 共享空间动作入口复查：`canManageOrganizationActionsForContext` 已从单纯角色判断收紧为 Enterprise sharing + Owner/Admin，Lite/Standard/Pro Owner/Admin 不再显示组织创建、加入、设置、退出、删除动作；SystemAdmin/跨租户运营员保留运营支持能力。组织页调用方已传入 `capabilities.enterpriseSharingEnabled`。已通过 `npm run test -- src\stores\commercialCapabilityAccess.test.ts`、`npm run type-check`。
