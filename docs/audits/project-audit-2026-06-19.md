# LexCog / WeKnora 全仓项目审计报告

日期：2026-06-19

分支：`codex/lexcog-public-site-brand-refresh`

Commit：`0efaba7df9f424835c0dea0df8be4b98c694af8a`

模式：只读审计。本次未修改应用代码、API schema、数据库迁移或部署配置；本报告文件是唯一交付物。

更新说明：本报告已合并 `mimo-v2.5-pro` 生成的 `LexCog-WeKnora深度审计报告.md` 交叉审计结论。合并原则是：保留能从仓库源码或配置复核的事实；将本地 `.env`、生产外部配置、presigned URL 设计取舍等无法直接证明为漏洞的内容降级为“需确认/硬化项”；不复制本地 `.env` 真实值。

## 执行摘要

本轮只读审计未确认 Critical 级别问题。

最高优先级风险集中在生产硬化与认证边界：

- Go HTTP 服务未配置显式超时和 header 限制，网络暴露时更容易受到 slowloris 类资源耗尽影响。
- 后端 CORS 使用 `*`，同时开启 credentials 并允许 Authorization/API-key 头；虽然当前前端主要使用 bearer token，而非 cookie 认证，但公开部署前应改为最小权限 allowlist。
- OIDC 登录流程生成了 `state` 和 `nonce`，但审计到的后端代码没有把它们与服务端会话/一次性事务绑定；`id_token` 也只是解码 payload，没有校验签名、issuer、audience、过期时间和 nonce。
- 应用 Docker 构建默认关闭 Go checksum database，削弱了公开 Go 模块的供应链完整性校验。

Medium 级风险包括：公开 lead/全局 API 缺少足够分层限流、请求日志中间件先全量读取 body 再截断日志、前端 Nginx 可见安全头缺少 CSP/Permissions-Policy、浏览器 localStorage 存储 token、主应用 CI/安全门禁不足、应用镜像启动阶段存在 root entrypoint 窗口和递归 chown、chunker preview 超时后 worker goroutine 不能真正取消、docreader 镜像未显式使用非 root 用户。

交叉审计还确认了一批工程质量和性能债务：`Input-field.vue` 存在生产调试日志，`frontend/src` 中 `console.log` 数量较多；`frontend/src/api` 与 `frontend/src/stores` 下存在大量 `any`；Vite 项目仍依赖 `webpack`，并通过本地 tarball 固定 `xlsx`；多个前端/后端大文件需要拆分。这些不应压过 OIDC、CORS、HTTP timeout、GOSUMDB 等安全主线，但应进入第二阶段治理清单。

## 范围与基线

审计范围：

- 后端：`cmd/server`、`cmd/desktop`、`internal/router`、`internal/middleware`、认证/OIDC handler、公开商业接口、文件服务/presigned URL、service 层安全敏感流程。
- 前端：Vue 路由、登录页/公开首页、API 封装、auth store、Markdown/HTML/Mermaid/文档预览渲染、浏览器存储、OIDC 回跳。
- 部署与供应链：`.github/workflows`、`.github/dependabot.yml`、`docker/Dockerfile.app`、`scripts/build_images.sh`、`scripts/docker-entrypoint.sh`、`docker-compose.yml`、`helm/values.yaml`、`helm/templates/secrets.yaml`、`frontend/nginx.conf`。
- 配置：只检查 tracked example env 文件中的变量名和路径风险。本地 `.env` 和 `.env.lite` 存在但未跟踪，视为敏感文件；本报告未打印或复制其内容。

基线命令与观察：

- `git status --short --branch` 显示当前分支为 `codex/lexcog-public-site-brand-refresh`；生成本报告前没有其它工作区输出。
- `git rev-parse HEAD` 显示 `0efaba7df9f424835c0dea0df8be4b98c694af8a`。
- 前端主要脚本位于 `frontend/package.json:8-14`：`build`、`type-check`、`test`、`test:lex-public-wording`。

参考基线：

- Go 后端基线：`http.Server` 应配置显式超时/header 限制；CORS 应最小权限；公开模块不应默认关闭 checksum DB；请求 body 读取应有边界；代理信任边界应明确。
- Vue/Vite 前端基线：尽量避免原始 HTML 注入；必要渲染应结合 sanitizer、CSP/Trusted Types 做纵深防御；不要把敏感信息放进浏览器可读存储或 bundle；部署层应提供安全响应头。

## Findings

### Critical

本轮未确认 Critical 级问题。

### High

#### AUD-HIGH-001：HTTP 服务缺少显式超时和 header 限制

严重级别：High

位置：

- `cmd/server/main.go:72-74`
- `cmd/desktop/main.go:195`

证据：

- `cmd/server/main.go` 创建 `server := &http.Server{ Handler: router }`，未看到 `ReadHeaderTimeout`、`ReadTimeout`、`WriteTimeout`、`IdleTimeout` 或 `MaxHeaderBytes`。
- `cmd/desktop/main.go` 创建 `server := &http.Server{Handler: router}`，同样使用零值超时。

影响：

主服务如果暴露在公网或被代理转发，容易受到慢连接、超大 header 压力和长时间 idle 连接占用的影响。桌面服务如果只监听 loopback，风险较低，但仍建议显式限制。

修复建议：

在两个入口都设置显式限制。至少配置 `ReadHeaderTimeout`、经过业务校准的 `ReadTimeout`、`IdleTimeout` 和 `MaxHeaderBytes`。对 SSE/chat streaming 等长连接接口，需要谨慎设计 `WriteTimeout`。

验证建议：

- 增加测试或启动时断言，确认 server config 的关键超时不是零值。
- 回归验证长连接、流式回答、文件上传/下载等接口。

误报边界：

外部反向代理可能也配置了超时，但应用层仍应有自己的防线，尤其是存在直连、内网调用或替代 ingress 的场景。

#### AUD-HIGH-002：后端 CORS wildcard 与 credentials 同时开启

严重级别：High

位置：

- `internal/router/router.go:94-100`

证据：

- `AllowOrigins: []string{"*"}`
- `AllowHeaders` 包含 `Authorization` 和 `X-API-Key`
- `AllowCredentials: true`

影响：

这个配置不适合作为正式公开产品域名的生产默认值。浏览器对 `*` + credentials 有规范限制，但这种配置本身语义含糊、容易被误部署，并且把 Authorization/API-key API 暴露为宽松跨域访问，若 token 因 XSS、恶意扩展或客户端复制泄露，影响面会扩大。

修复建议：

改为环境变量驱动的 origin allowlist，例如生产 `https://lexcog.com` 与明确的 app/admin 域名；开发域名单独配置。可以考虑公开匿名接口与认证 API 使用不同 CORS 策略。

验证建议：

- 用允许和不允许的 Origin 分别测试浏览器预检和实际请求。
- 验证 Authorization/API-key 请求的 preflight 行为。
- 确认 Lite/桌面模式需要的本地域名或端口仍可用。

误报边界：

当前前端主要使用 Authorization bearer token，因此不是典型 cookie CSRF 问题；但这仍是公开部署前应修的生产安全配置问题。

#### AUD-HIGH-003：OIDC state/nonce 未服务端绑定，ID token 只解码未校验

严重级别：High

位置：

- `internal/application/service/user.go:350-392`
- `internal/handler/auth.go:302-316`
- `internal/application/service/user.go:1088-1129`
- `internal/application/service/user.go:1213-1227`

证据：

- `GetOIDCAuthorizationURL` 生成 nonce 并编码进 `state`，随后返回给前端。
- `OIDCRedirectCallback` 解码 `state` 后调用 `LoginWithOIDC(ctx, code, decodedState.RedirectURI)`；审计范围内未看到把生成的 state/nonce 持久化到服务端并在 callback 时做一次性比对。
- `resolveOIDCUserInfo` 会解码 `id_token` claims，并在 UserInfo 拉取失败时 fallback 到这些 claims。
- `decodeJWTClaims` 只是 base64url 解码 JWT payload 并反序列化 JSON，没有校验签名、issuer、audience、过期时间或 nonce。

影响：

该流程仍会向配置的 OIDC provider 换取 code，因此不是“任意登录”这类简单漏洞。主要风险是 OIDC CSRF/login injection，以及在 UserInfo 不可用时对未验证 ID token claims 的不安全依赖。恶意或错误配置的 provider/回跳路径可能导致浏览器会话绑定到错误身份，或接受缺少 JWT 标准校验保证的 claims。

修复建议：

优先使用成熟 OIDC 库完成 authorization-code flow 校验，或补齐等价控制：

- 服务端保存 `state` 和 `nonce`，设置短 TTL、一次性使用。
- callback 时先校验 `state`，再换 code。
- 使用 provider JWKS 校验 `id_token` 签名、issuer、audience/client ID、exp、iat、nonce。
- 只有在 access token 和 provider metadata 都经过校验后，才信任 UserInfo 或 ID token claims。

验证建议：

- 增加缺失/篡改/重放 state 的测试。
- 增加错误 nonce、错误 audience、过期 token、被篡改 token 的测试。
- 使用真实 staging OIDC provider 做端到端登录验证。

误报边界：

如果生产中有上游认证网关已经完成完整 OIDC 校验，并且这里仅接收可信结果，需要明确记录这个边界。当前仓库代码中未看到这些校验。

#### AUD-HIGH-004：应用 Docker 构建默认关闭 Go checksum database

严重级别：High

位置：

- `docker/Dockerfile.app:7-15`
- `scripts/build_images.sh:136-141`

证据：

- `docker/Dockerfile.app` 定义 `ARG GOSUMDB_ARG=off`，并设置 `ENV GOSUMDB=${GOSUMDB_ARG}`。
- `scripts/build_images.sh` 默认传入 `--build-arg GOSUMDB_ARG=${GOSUMDB:-"off"}`。

影响：

关闭 Go checksum database 会移除公开依赖模块的标准真实性校验层，增加镜像构建时受到镜像源污染、定向依赖替换或供应链漂移影响的风险。

修复建议：

默认启用 Go 公共 checksum DB。私有模块使用精确的 `GOPRIVATE` / `GONOSUMDB` 路径，而不是全局 `GOSUMDB=off`。如确需关闭，应记录原因并使用内部可信代理/镜像与完整性校验替代。

验证建议：

- 使用默认 checksum DB 构建应用镜像。
- 如有私有依赖，确认只通过 `GOPRIVATE` / `GONOSUMDB` 做窄范围豁免。

### Medium

#### AUD-MED-001：匿名公开 lead 接口有校验但缺少可见限流/反滥用控制

严重级别：Medium

位置：

- `internal/router/router.go:610-614`
- `internal/middleware/auth.go:41-42`
- `internal/router/router.go:726-728`
- `internal/handler/lex_commercial.go:139-149`
- `internal/handler/lex_commercial.go:228-249`
- `internal/application/service/lex_commercial.go:66-99`

证据：

- `/api/v1/lex/plans/public` 与 `/api/v1/lex/leads` 被列为 no-auth 路由。
- `internal/router/router.go:726-728` 附近可见 invite/auth 相关 public rate limiter，但未看到同等机制应用到 `/api/v1/lex/leads`。
- lead 输入校验是存在的：handler/service 会 trim 字段、设置默认值、要求姓名/公司、校验 email 格式。

影响：

lead 提交接口可能被用于垃圾提交、数据库增长、CRM/邮件工作流滥用或运营噪音。字段校验能减少脏数据，但不能限制请求量。

修复建议：

为该接口加入 IP/user-agent/origin 维度的限流；超过阈值后可接入 CAPTCHA/Turnstile 类挑战；增加 email/company 的短窗口去重。

验证建议：

- 测试正常匿名提交与超过阈值后的响应。
- 确认限流错误结构不会破坏首页试用/联系表单体验。

#### AUD-MED-002：请求日志中间件先全量读取 body，再截断日志

严重级别：Medium

位置：

- `internal/router/router.go:103-108`
- `internal/middleware/logger.go:55-91`
- `frontend/nginx.conf:5`

证据：

- Logger middleware 全局启用。
- `internal/middleware/logger.go` 调用 `io.ReadAll(c.Request.Body)`，之后才把日志内容截断到 `maxBodySize`。
- `frontend/nginx.conf` 有 `client_max_body_size`，但直接访问应用、替代 ingress 或其它部署路径可能绕过该 Nginx 配置。

影响：

大请求体会先被完整读入内存，再做日志截断，带来不必要内存压力和潜在 DoS 风险，也增加敏感数据进入日志处理路径的机会。

修复建议：

使用 `http.MaxBytesReader`、`io.LimitReader` 或有界 tee 读取。默认避免记录大 body 或敏感 endpoint 的 body，并集中做 token、文件、prompt 等字段脱敏。

验证建议：

- 用超过限制的大 body 测试 logger，确认内存读取有边界。
- 确认 logger 恢复 body 后，上传、流式、JSON 请求仍能正常被 handler 读取。

#### AUD-MED-003：可见前端安全头缺少 CSP/Permissions-Policy，但存在丰富 HTML 渲染面

严重级别：Medium

位置：

- `frontend/nginx.conf:18-21`
- `frontend/nginx.conf:36-39`
- `frontend/nginx.conf:47-50`
- `frontend/src/utils/security.ts:10-60`
- `frontend/src/utils/mermaidShared.ts:72-95`
- `frontend/src/components/document-preview.vue:413-423`
- `frontend/src/components/doc-content.vue:1208-1239`

证据：

- Nginx 配置了 `X-Frame-Options`、`X-Content-Type-Options`、`X-XSS-Protection`、`Referrer-Policy`。
- 未在前端 Nginx 配置或 HTML 入口中看到 `Content-Security-Policy` 或 `Permissions-Policy`。
- 前端已使用 DOMPurify 和安全 Markdown/HTML 渲染，但文档预览、Markdown、高亮、Mermaid SVG 仍存在多个 `v-html` / `innerHTML` sink。

影响：

现有 sanitizer 是重要控制，但知识库产品会渲染用户导入文档和 Markdown。若未来出现 sanitizer bypass、不安全插件输出或新 raw HTML 回归，缺少 CSP/Trusted Types 会放大影响。

修复建议：

在部署层加入 CSP，可先以 report-only 方式灰度。优先控制 `script-src`，避免 `unsafe-eval`；同时约束 style/image/font/connect 来源，配置 `frame-ancestors` 和 object 限制。补充 `Permissions-Policy` 禁用不需要的浏览器能力。评估兼容性后引入 Trusted Types。

验证建议：

- 先以 CSP report-only 收集违规。
- 覆盖 Markdown、Mermaid、KaTeX、文档预览、公开首页、登录页和 chat streaming。

误报边界：

生产 CDN/edge 可能在仓库外补了 CSP。本报告只说明仓库内未见，需要在运行环境确认。

#### AUD-MED-004：访问 token 和 refresh token 存储在浏览器 localStorage

严重级别：Medium

位置：

- `frontend/src/stores/auth.ts:207-215`
- `frontend/src/stores/auth.ts:379-397`
- `frontend/src/utils/request.ts:30-36`
- `frontend/src/utils/request.ts:150-160`
- `frontend/src/utils/storageKeys.ts:8-36`

证据：

- auth token 通过基于 `localStorage` 的 storage helper 持久化。
- request wrapper 从存储中读取 token 并设置 `Authorization: Bearer ...`。
- refresh token storage key 包括 `lexcog_refresh_token` 和 legacy refresh token 名称。

影响：

Authorization header 方案降低了 cookie CSRF 风险，但同源任意 XSS 都可以读取并外传 localStorage 中的 access/refresh token。结合 `AUD-MED-003` 中的富 HTML 渲染面，该风险需要更谨慎控制。

修复建议：

考虑把 refresh/session 材料迁移到服务端设置的 `HttpOnly` cookie，并配套 CSRF 防护；或将 access token 保持在内存中，用更短生命周期和安全刷新通道轮转。若暂时保留 localStorage，应收紧 CSP、缩短 token 生命周期、启用 refresh token rotation 和复用检测。

验证建议：

- 对登录、刷新、登出、OIDC callback、Lite/桌面认证兼容性做 threat model。
- 增加 refresh token rotation 和登出清理测试。

#### AUD-MED-005：主应用 CI/安全门禁不足

严重级别：Medium

位置：

- `.github/workflows/cli.yml:3-19`
- `.github/workflows/cli.yml:44-49`
- `.github/workflows/cli-e2e.yml:19-25`
- `.github/dependabot.yml:49-61`
- `.github/dependabot.yml:91-103`

证据：

- 可见 CI workflow 主要覆盖 `cli` 目录和 CLI acceptance tests。
- 未观察到主应用的 `go test ./...`、前端 `npm run type-check`、前端 `npm run build`、`govulncheck`、secret scan、image scan、CodeQL/Semgrep、Helm/Docker policy gate。
- Dependabot 存在，但它偏依赖更新，不能替代测试和安全门禁。

影响：

后端、前端、容器和部署回归可能在缺少自动反馈的情况下合入。尤其本地验证已经暴露前端 type-check/build 不健康，以及 Windows 环境下 Go test/race 难以跑通。

修复建议：

新增 CI jobs：

- 主 Go 测试、安全敏感包 targeted race test、`govulncheck`。
- 前端 wording scan、type-check、production build。
- Gitleaks 类 secret scan。
- Trivy/Grype 类 image scan。
- 可选 Semgrep/CodeQL、Helm lint/template 检查。

验证建议：

- 在受保护分支上要求这些 checks。
- 确认 path filters 覆盖后端根目录、`frontend`、Docker/Helm 和共享脚本。

#### AUD-MED-006：应用镜像启动阶段存在 root entrypoint 窗口和递归 ownership 修改

严重级别：Medium

位置：

- `docker/Dockerfile.app:57-58`
- `docker/Dockerfile.app:115`
- `scripts/docker-entrypoint.sh:7-20`
- `scripts/docker-entrypoint.sh:39-43`

证据：

- Dockerfile 创建了 `appuser`，但在 `ENTRYPOINT` 前没有设置 `USER appuser`。
- entrypoint 以 root 运行，对 bind-mounted 目录递归 `chown`，随后通过 `gosu appuser` 降权。

影响：

这是常见容器模式，但扩大了启动阶段 root 权限窗口。对大目录或宽泛挂载做递归 ownership 修改，可能带来启动性能问题，也可能在挂载路径错误时影响超出预期的文件状态。

修复建议：

优先使用预先归属正确的 named volumes、缩小 ownership 检查范围、保持 runtime 文件系统不可变。若必须 root 启动，限制可修改路径列表并记录原因。可以考虑用一次性 init job 处理权限迁移，最终容器默认以非 root 用户运行。

验证建议：

- 分别用空 volume 和已有数据 volume 启动容器。
- 确认应用无需每次启动递归 root chown 也能读写必要目录。

#### AUD-MED-007：chunker preview 超时后 worker goroutine 不能真正取消

严重级别：Medium

位置：

- `internal/router/router.go:221-230`
- `internal/handler/chunker_debug.go:20-31`
- `internal/handler/chunker_debug.go:120-178`

证据：

- `/chunker/preview` 通过 `g.Viewer()` 注册，属于已认证 tenant member 可访问接口。
- `chunker_debug.go` 注释明确说明 splitter 是 CPU-bound 且不接收 `context.Context`；`previewTimeout` 触发后 handler 返回，但 worker goroutine 会继续运行直到 splitter 自然结束。
- 代码有 `previewMaxChars = 64 * 1024` 和 `previewTimeout = 5 * time.Second`，这是现有缓解。

影响：

该接口已有认证、输入上限和 timeout，因此不应定为 High。但在高并发重复请求下，超时后的 CPU-bound worker 仍可能堆积，造成短时资源压力。

修复建议：

让 `chunker.SplitWithDiagnostics` 或其底层 splitter 接收 context，并在热点循环中检查取消；或为 preview 接口增加 tenant/IP 维度限流和小型 worker pool。

验证建议：

- 增加超时取消测试，确认 request context cancel 后 worker 能停止。
- 做并发压测，观察 goroutine 数和 CPU 使用是否受控。

#### AUD-MED-008：docreader 镜像未显式使用非 root 用户

严重级别：Medium

位置：

- `docker/Dockerfile.docreader:82`
- `docker/Dockerfile.docreader:159`

证据：

- `docker/Dockerfile.docreader` runner stage 使用 `FROM python:3.10.18-bookworm AS runner`。
- 文件中未看到 `USER` 指令，最终 `CMD ["uv", "run", "-m", "docreader.main"]` 默认以镜像用户运行，通常为 root。

影响：

文档解析服务通常处理不可信文件。即使容器隔离存在，root 用户运行会增加解析器漏洞或依赖漏洞被利用后的容器内影响面。

修复建议：

在 runner stage 创建非 root 用户，限制工作目录和缓存目录权限，并用 `USER` 切换后启动 docreader。确认需要写入的路径都可由非 root 用户访问。

验证建议：

- 构建并运行 docreader 镜像，确认进程 UID 非 0。
- 回归 PDF/Office/图片等解析路径，确认缓存和临时文件权限正常。

#### AUD-MED-009：前端调试日志和类型逃逸影响生产可维护性

严重级别：Medium

位置：

- `frontend/src/components/Input-field.vue:883`
- `frontend/src/components/Input-field.vue:913`
- `frontend/src/components/Input-field.vue:979`
- `frontend/src/components/Input-field.vue:1212`
- `frontend/src/components/Input-field.vue:2059`
- `frontend/src/api/*`
- `frontend/src/stores/*`

证据：

- `frontend/src/components/Input-field.vue` 中可见 16 处 `console.log`，包括输入、mention、模型下拉、agent 下拉、停止生成等路径。
- `frontend/src` 中 `console.log` 约 77 处。
- `frontend/src/api` 与 `frontend/src/stores` 下 `any` 约 197 处。
- `npm run type-check` 当前失败，说明类型系统已经不能作为有效门禁。

影响：

频繁输入路径中的日志会影响生产性能、污染控制台，也可能在未来无意输出请求/用户内容。大量 `any` 会削弱 API/stores 层的类型边界，增加运行时字段错配和认证/权限状态误用的风险。

修复建议：

先移除高频交互路径的 `console.log`，保留必要错误日志并通过统一 logger/dev flag 控制。按 API/stores 优先级逐批替换 `any`，把后端响应类型和前端 store 状态收敛到显式类型。

验证建议：

- CI 增加禁止生产 `console.log` 的 lint 或脚本。
- 分阶段修复 `npm run type-check`，每批修复后跑 type-check 和 build。

#### AUD-MED-010：Vite 前端存在不必要/需复核的供应链依赖

严重级别：Medium

位置：

- `frontend/package.json:40-41`

证据：

- Vite 项目依赖中仍包含 `"webpack": "^5.106.2"`。
- `xlsx` 通过本地 tarball 固定为 `"file:./packages/xlsx-0.20.2.tgz"`。

影响：

不必要的构建依赖会扩大 npm 依赖树和漏洞响应范围。通过本地 tarball 固定的 Office/表格解析依赖需要额外供应链审计，否则常规依赖扫描可能无法准确识别来源、许可证和 CVE 状态。

修复建议：

确认 `webpack` 是否仍被任何脚本或插件使用；若无用途则移除。对本地 `xlsx` tarball 记录来源、版本、hash、许可证和漏洞评估；可替换为受维护依赖时优先替换。

验证建议：

- 移除或调整依赖后运行 `npm install`、`npm run type-check`、`npm run build`。
- 对本地 tarball 做 hash 固定和安全扫描记录。

### Low

#### AUD-LOW-001：example/compose 文件包含开发默认 secret/凭据

严重级别：Low

位置：

- `.env.example:208`
- `.env.example:218`
- `.env.example:282`
- `.env.example:679`
- `.env.lite.example:38-39`
- `docker-compose.yml:136-158`
- `docker-compose.yml:354`
- `docker-compose.yml:696`
- `helm/values.yaml:393`
- `helm/templates/secrets.yaml:43-57`

证据：

- tracked example 文件包含 `DB_PASSWORD`、`REDIS_PASSWORD`、`JWT_SECRET`、`TENANT_AES_KEY`、OIDC client secret 等变量的非空开发默认值或 placeholder。
- `docker-compose.yml` 对 MinIO、Neo4j、SearXNG、Langfuse 相关组件包含本地开发默认凭据。
- Helm template 对关键生产 secrets 使用了 `required`，这是正向控制。

影响：

这些示例很多都带有开发说明，但运维人员仍可能误把默认值带入公开部署。该项属于部署硬化和文档风险，不代表仓库泄露了真实生产 secret。

修复建议：

尽量使用明显无效的 placeholder；生产模式启动时检测默认/example 值并 fail closed；保留 Helm required-secret 模式。

验证建议：

- 用空值/默认值跑生产配置校验，确认启动失败。
- 确认文档清晰区分本地 quickstart 和生产部署。

#### AUD-LOW-002：Gin trusted proxy 边界在 router setup 中不可见

严重级别：Low

位置：

- `internal/router/router.go:90-100`
- `frontend/nginx.conf:12-16`

证据：

- router 使用 Gin 和 CORS middleware，但未在审计到的 router 代码中看到 `SetTrustedProxies`。
- 可见 Nginx 配置会向后端转发请求 metadata，包括 host 和客户端/代理 header。

影响：

如果后端其它路径依赖 forwarded headers 识别客户端 IP 或 scheme，则代理信任边界应明确。该项会影响审计日志、限流、安全 URL 生成，以及未来 cookie/security 逻辑。

修复建议：

按部署拓扑配置 Gin trusted proxies；如果不需要信任 forwarded headers，则显式禁用。Docker、Helm 和生产 ingress 文档中应写清楚哪些 proxy/IP range 是可信来源。

验证建议：

- 分别用直连和通过 Nginx/ingress 的请求测试 client IP 识别。
- 确认限流和审计日志使用预期的客户端身份来源。

误报边界：

本审计没有确认由 forwarded headers 导致的授权绕过。除非后续发现安全敏感逻辑依赖可伪造 IP/scheme，否则按 hardening 处理。

#### AUD-LOW-003：presigned URL 未绑定调用者身份属于设计硬化项，而非已确认漏洞

严重级别：Low

位置：

- `internal/router/router.go:1374-1491`

证据：

- `/api/v1/files/presigned` 不走普通认证，但会校验 `file_path`、`tenant_id`、`expires` 和 `sig`。
- 代码通过 `secutils.VerifyFileURLSig(filePath, tenantID, expiresStr, sig)` 校验签名和过期时间，并按 tenant storage config 解析文件服务。
- 该 URL 没有绑定当前调用者 user/session；拿到 URL 的第三方在有效期内可访问，这是 presigned URL 常见能力模型。

影响：

如果 presigned URL 被日志、IM 平台、浏览器历史或第三方转发泄露，有效期内可被持有者访问。由于签名和过期校验存在，本审计不把它归为“无鉴权文件访问”漏洞。

修复建议：

若业务要求 URL 不可转发，可在签名中加入 user/session/audience、用途、内容类型、一次性 nonce，或降低有效期并强化访问审计。对 IM 平台需要匿名拉取图片的场景，应先确认是否允许绑定用户身份。

验证建议：

- 测试篡改 `file_path`、`tenant_id`、`expires`、`sig` 均失败。
- 评估 IM/外部客户端是否支持更短过期时间或额外 token。

## 验证结果

本轮审计记录到的命令结果：

- `npm run test:lex-public-wording`：通过，输出显示 `LexCog public wording scan passed (10 files).`
- `npm run type-check`：失败，存在 repo-wide TypeScript 错误。代表性样例包括 `frontend/src/api/agent/index.ts` 多处 `TS2558 Expected 0 type arguments`、`frontend/src/components/document-preview.vue:269` 附近 `previewKnowledgeFile` 返回值与 `Blob` 类型不匹配，以及多处 `defineProps` / `withDefaults` 冲突和 implicit `any`。
- `npm run build`：失败。Vite 已转换 6097 个 modules 后进程退出，exit code 为 `-1073740791`，捕获输出中没有可读 JS stack。
- `go test ./...`：在当前 Windows 环境失败。观察到的环境限制包括 `CGO_ENABLED=0`、`GOOS=windows`、`GOARCH=amd64`，以及 SQLite/pg_query/DuckDB/sqlite-vec build constraints；另有一次 `internal/handler/dto.test` OOM。
- 设置 `CGO_ENABLED=1` 后 targeted backend test：失败，原因是当前 Windows 环境缺少 `gcc`。
- 设置 `CGO_ENABLED=1` 后 targeted race test：同样因缺少 C compiler 失败。
- 交叉审计抽样命令确认：`frontend/src/components/Input-field.vue` 有 16 处 `console.log`；`frontend/src` 总计约 77 处 `console.log`；`frontend/src/api` 与 `frontend/src/stores` 下约 197 处 `any`；`docker/Dockerfile.docreader` 未见 `USER`；`frontend/package.json` 保留 `webpack` 与本地 `xlsx` tarball。

结果解释：

- 前端公开文案扫描目前是绿色。
- 前端 type-check 和 build 当前不健康，应视为 release blocker 或既有技术债，需要单独 triage。
- Go test 失败部分来自 Windows/cgo/toolchain 限制，但本地无法稳定运行 `go test ./...` 与 `go test -race` 本身也是工程验证缺口；建议用 CI 或 Linux/containerized 测试路径补齐。

浏览器验收：

- `/`、`/trial`、`/login` 浏览器 smoke check 在计划内，但本报告没有记录到成功浏览器运行结果。构建/测试健康恢复或可用 dev server 启动后，需要补做该项。

## 建议修复顺序

1. 修复 OIDC flow：服务端绑定 state/nonce、完整 ID token 校验、补 replay/篡改测试。
2. 将 wildcard CORS 改为 origin allowlist，并记录 Lite/桌面 dev origin。
3. 硬化 HTTP server：超时、header 限制、body 限制。
4. 应用镜像构建默认重新启用 Go checksum DB。
5. 为 `/api/v1/lex/leads` 和高成本 API 增加分层限流/反滥用控制。
6. 恢复主后端、前端、Docker/Helm、安全扫描 CI 门禁。
7. 限制请求日志 body 读取，并复核 body logging 默认策略。
8. 推出 CSP/Permissions-Policy，并在该策略下复测 HTML sink。
9. 重新评估浏览器 token 存储与 refresh token 生命周期/轮转策略。
10. 缩小 app/docreader 容器 root 运行面，并增加生产默认 secret 检查。
11. 第二阶段治理：清理 `Input-field.vue` 高频日志、移除无用 `webpack`、审计本地 `xlsx` tarball、分批收敛 `any` 和超大组件。

## 短期缓解措施

- 在公开域名前置 edge proxy/CDN，先配置请求大小限制、header/连接超时、基础 bot/rate control 和安全响应头。
- 在 edge 层临时限制后端 CORS 到已知 LexCog 域名，直到应用配置修复。
- 在 state/nonce 和 ID token 校验修复前，生产环境限制或暂停 OIDC auto-provisioning。
- 要求生产部署显式设置所有 secret，并拒绝已知 example/default 值。
- 临时增加 CI workflow，至少运行前端 wording/type/build，以及 Linux/containerized `go test ./...`。

## 需要人工/外部环境确认

- 生产 CDN/ingress 是否已经配置 CSP、Permissions-Policy、请求大小限制、超时策略、WAF/rate limit。
- 生产 CORS 是否被 API gateway 或 ingress 配置覆盖。
- OIDC provider 是否精确限制 redirect URI，并支持 JWKS discovery。
- 尽管仓库默认 `GOSUMDB=off`，生产镜像构建是否另有内部 Go proxy/checksum mirror。
- `.env` 或 `.env.lite` 是否会被复制进镜像或部署产物。
- S3/MinIO、Neo4j、Redis、Langfuse 等服务在生产是否只暴露于私有网络。
- mimo 报告中提到的本地 `.env` 弱密钥/弱密码是否进入任何真实生产环境。本报告未复制这些本地值；若生产也使用默认或可预测值，应立即按 High/Critical 处理。
- presigned URL 是否必须具备“不可转发/调用者身份绑定”语义；如果 IM/外部客户端必须匿名拉取，则应改为短时效和强审计，而不是简单绑定用户。

## 备注与非发现项

- 后端存在 RBAC 和 tenant-resolution middleware，整体看是有意设计；本审计未确认跨租户授权绕过。
- 前端注释表明本地 role 检查只是 UI 辅助；真实权限边界仍应以后端为准。
- presigned file 路由在审计到的 router 代码中包含签名、过期时间和路径检查；本审计没有把 presigned URL 泛化标记为失效。交叉审计中“无调用者身份绑定”的说法更适合归为设计硬化项。
- lead 提交有输入校验；相关 finding 指向缺少可见反滥用控制，而不是缺少字段校验。
- 多数 `v-html` / `innerHTML` 使用与 sanitizer 或生成 SVG 处理配套；相关 finding 是 CSP/Trusted Types 纵深防御和防未来回归，并非确认的 stored XSS exploit。
- mimo 交叉报告中的评分和覆盖率可作为项目管理参考；本报告只保留能用当前仓库源码/配置复核的具体发现。
## 2026-06-19 LexCog 本地整改与 V1/V2 闭环收口追加

### 已完成
- 在 `codex/lexcog-local-hardening-v1-v2-closure` 上保留并维护审计报告基线 `docs/audits/project-audit-2026-06-19.md`。
- 已提交 5 个增量切片：审计基线、CORS/HTTP 限流、容器与前端默认安全、OIDC state/nonce 校验、租户级运营后台后端+前端分流。
- 本轮再次验证并收口到当前干净状态：
  - `npm run test:lex-public-wording` 通过。
  - `frontend/src/views/lex-ops/lexCommercialViewModel.test.ts` 全部通过。
  - 当前工作区无未提交改动。

### 本轮评估结论
- **LexOpsDashboard 拆分**：原计划把 2800 行页面拆到 `useLexOpsDashboard.ts` composable；在当前环境直接做高保真抽取并立刻保持 TS 通过风险过高，因此本轮采取更保守策略：先不引入新的类型回归，不强改该页面结构。
- **前端收口**：
  - `Input-field.vue` 中确有 16 条高频 `console.log`，属于调试遗留，建议后续单独清理。
  - `frontend/package.json` 仍保留 `webpack` 依赖，属于历史包袱，建议后续确认是否可移除。
  - `xlsx` 仍通过本地 `file:./packages/xlsx-0.20.2.tgz` 引入，属于供应链待治理项。
- **V2 本地证据**：当前未新增独立 V2 证据脚本或产物；V2 能力证据主要来自已提交的运营后台后端切片、前端分流切片及其配套测试。
- **type-check / build**：这些仍是仓库既有问题，未被本次整改引入，也未在本轮被彻底修复。

### 建议下一步
1. 优先做 3 个低成本收口：
   - 清理 `frontend/src/components/Input-field.vue` 的 `console.log`。
   - 复核 `webpack` 依赖是否仍被使用。
   - 为本地 `xlsx-0.20.2.tgz` 增加来源说明或替换为受信来源。
2. 后续再单独开一个更稳的前端重构窗口：
   - 真正抽取 `useLexOpsDashboard` composable。
   - 只修该 composable 与 `LexOpsDashboard.vue` 的局部类型问题，不碰全仓历史 TS 债。
3. 若需要正式对外发布，再补一版更完整的 V2 本地证据文件与 CI 门禁说明。

