#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const scriptDir = path.dirname(fileURLToPath(import.meta.url))
const repoRoot = path.resolve(scriptDir, '..')
const runtimeProcess = globalThis.process
const injectedArgs = globalThis.__LEX_OPS_ARGS || {}

function argValue(name, fallback = '') {
  if (Object.prototype.hasOwnProperty.call(injectedArgs, name)) {
    return injectedArgs[name] || fallback
  }
  const argv = runtimeProcess?.argv || []
  const index = argv.indexOf(name)
  if (index === -1) return fallback
  return argv[index + 1] || fallback
}

const baseURL = argValue('--base-url', runtimeProcess?.env?.LEX_OPS_BASE_URL || 'http://127.0.0.1:5173')
const browserExecutable = argValue('--browser-executable', runtimeProcess?.env?.PLAYWRIGHT_CHROMIUM_EXECUTABLE || '')
const screenshotPath = path.resolve(
  repoRoot,
  argValue('--screenshot', 'output/playwright/lex-v2-ops-dashboard.png'),
)
const reportPath = path.resolve(
  repoRoot,
  argValue('--report', 'output/playwright/lex-v2-ops-dashboard-report.json'),
)

const now = new Date().toISOString()

function json(data) {
  return {
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(data),
  }
}

function ok(data, extra = {}) {
  return { success: true, data, ...extra }
}

async function loadPlaywright() {
  try {
    return await import('playwright')
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err)
    throw new Error(
      `Playwright is required for this browser check but could not be imported: ${message}. ` +
        'Install it in the current Node environment, or run this script from an environment that can import playwright.',
    )
  }
}

const fixtures = {
  plans: [
    { id: 1, code: 'enterprise', name: 'Enterprise', description: 'Dedicated cloud', max_users: 200, max_knowledge_bases: 80, max_storage_bytes: 1099511627776, monthly_qa_quota: 50000, monthly_model_calls: 100000, features: { dedicated_cloud: true }, is_public: true, sort_order: 4 },
  ],
  tenants: [
    { tenant_id: 7, tenant_name: 'Acme Legal', tenant_status: 'active', plan_code: 'enterprise', subscription_status: 'active', storage_quota: 1099511627776, storage_used: 21474836480, users_used: 48, knowledge_spaces: 12, storage_bytes: 21474836480, qa_count: 1280, model_calls: 2400, created_at: now, updated_at: now },
  ],
  leads: [
    { id: 10, name: 'Lin Chen', company: 'Acme Legal', email: 'lin@example.com', phone: '13800000000', interested_plan: 'enterprise', deploy_mode: 'dedicated_cloud', scenario: 'contract assistant', message: 'Need audit and permissions', status: 'qualified', owner_user_id: 'sales-1', notes: 'Pilot ready', source: 'web', created_at: now, updated_at: now },
  ],
  opsDashboard: {
    period: '2026-06',
    started_at: '2026-06-01T00:00:00Z',
    ended_at: '2026-06-30T23:59:59Z',
    generated_at: now,
    summary: {
      tenant_count: 1,
      active_subscription_count: 1,
      question_count: 1280,
      no_answer_count: 32,
      no_answer_rate: 0.025,
      answer_feedback_count: 87,
      unhelpful_feedback_count: 9,
      citation_completeness_rate: 0.94,
      knowledge_count: 238,
      parse_failed_count: 4,
      parse_failure_rate: 0.017,
      connector_count: 3,
      connector_failed_count: 1,
      connector_running_count: 1,
      enabled_agent_template_count: 4,
    },
    question_trends: [
      { period: '2026-06-17', question_count: 430, no_answer_count: 12 },
      { period: '2026-06-18', question_count: 410, no_answer_count: 9 },
      { period: '2026-06-19', question_count: 440, no_answer_count: 11 },
    ],
    hot_documents: [
      { knowledge_id: 'doc-contract-policy', knowledge_base_id: 'kb-contract', title: 'Contract Approval Policy.pdf', view_count: 68 },
      { knowledge_id: 'doc-rnd-release', knowledge_base_id: 'kb-rnd', title: 'Release Checklist.md', view_count: 31 },
    ],
    feedback_issues: [
      { reason: 'citation_missing', rating: 'unhelpful', count: 5 },
      { reason: 'outdated', rating: 'unhelpful', count: 4 },
    ],
    connector_metrics: [
      { status: 'active', count: 1 },
      { status: 'syncing', count: 1 },
      { status: 'error', count: 1 },
    ],
  },
  templates: [
    { code: 'bid', name: '投标助手', description: 'RFP and bid response assistant', category: 'sales', icon: 'file', default_prompt: 'Help with bid documents', recommended_kb_types: ['document'], acceptance_questions: ['Can it cite the RFP?'] },
    { code: 'research', name: '研发助手', description: 'Engineering knowledge assistant', category: 'rnd', icon: 'code', default_prompt: 'Help R&D teams', recommended_kb_types: ['document'], acceptance_questions: ['What changed before release?'] },
    { code: 'training', name: '培训助手', description: 'Training assistant', category: 'hr', icon: 'education', default_prompt: 'Train employees', recommended_kb_types: ['document'], acceptance_questions: ['What should new hires learn?'] },
    { code: 'expert', name: '专家经验助手', description: 'Expert memory assistant', category: 'knowledge', icon: 'user', default_prompt: 'Preserve expert knowledge', recommended_kb_types: ['document'], acceptance_questions: ['Who owns this practice?'] },
  ],
  enablements: [
    { id: 1, tenant_id: 7, template_code: 'bid', knowledge_base_id: 'kb-bid', agent_id: 'agent-bid', enabled_by_user_id: 'admin-1', status: 'enabled', config: {}, created_at: now, updated_at: now },
    { id: 2, tenant_id: 7, template_code: 'research', knowledge_base_id: 'kb-rnd', agent_id: 'agent-rnd', enabled_by_user_id: 'admin-1', status: 'enabled', config: {}, created_at: now, updated_at: now },
  ],
  departments: [
    { id: 1, tenant_id: 7, parent_id: 0, name: 'Legal', external_id: 'dept-legal', created_at: now, updated_at: now },
  ],
  projects: [
    { id: 2, tenant_id: 7, name: 'Project Phoenix', description: 'Confidential release', created_at: now, updated_at: now },
  ],
  memberships: [
    { id: 1, tenant_id: 7, user_id: 'user-42', subject_type: 'department', subject_id: 'dept-legal', created_at: now, updated_at: now },
  ],
  policies: [
    { id: 3, tenant_id: 7, subject_type: 'department', subject_id: 'dept-legal', resource_type: 'knowledge_base', resource_id: 'kb-contract', permission: 'read', effect: 'allow', created_by_user_id: 'admin-1', created_at: now, updated_at: now },
  ],
  usage: [
    { id: 1, tenant_id: 7, period: '2026-06', metric: 'qa_count', used: 1280, limit: 50000, created_at: now, updated_at: now },
    { id: 2, tenant_id: 7, period: '2026-06', metric: 'model_calls', used: 2400, limit: 100000, created_at: now, updated_at: now },
  ],
  feedback: [
    { id: 1, tenant_id: 7, session_id: 'sess-1', assistant_message_id: 'msg-a1', user_id: 'u1', rating: 'unhelpful', reason: 'citation_missing', comment: 'Need source', is_fallback: false, created_at: now, updated_at: now },
  ],
  audits: [
    { id: 1, tenant_id: 7, actor_user_id: 'admin-1', actor_role: 'system_admin', action: 'lex.permission_changed', target_type: 'knowledge_base', target_id: 'kb-contract', target_user_id: '', request_path: '/api/v1/lex/admin/permissions/policies', request_method: 'POST', outcome: 'success', details: { permission: 'read' }, created_at: now },
    { id: 2, tenant_id: 7, actor_user_id: 'u1', actor_role: 'owner', action: 'lex.citation_viewed', target_type: 'knowledge', target_id: 'doc-contract-policy', target_user_id: '', request_path: '/api/v1/knowledge/doc-contract-policy', request_method: 'GET', outcome: 'success', details: {}, created_at: now },
  ],
}

const requestLog = []

async function requestBody(route) {
  try {
    const raw = route.request().postData()
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}

function recordRequest(request, body = null) {
  const url = new URL(request.url())
  requestLog.push({
    method: request.method(),
    path: url.pathname,
    query: Object.fromEntries(url.searchParams.entries()),
    body,
  })
}

function attachResponseEvidence(pathname, response) {
  const entry = requestLog.at(-1)
  if (!entry || entry.path !== pathname) return
  if (pathname === '/api/v1/lex/admin/ops-dashboard') {
    entry.response = {
      data: {
        summary: {
          connector_count: response.data?.summary?.connector_count,
          connector_failed_count: response.data?.summary?.connector_failed_count,
          connector_running_count: response.data?.summary?.connector_running_count,
        },
        connector_metrics: response.data?.connector_metrics,
      },
    }
  }
  if (pathname === '/api/v1/lex/admin/agent-templates/enable') {
    entry.response = {
      data: {
        id: response.data?.id,
        tenant_id: response.data?.tenant_id,
        template_code: response.data?.template_code,
        knowledge_base_id: response.data?.knowledge_base_id,
        agent_id: response.data?.agent_id,
        status: response.data?.status,
        generated_agent_contract: response.data?.generated_agent_contract,
      },
    }
  }
}

async function fulfillAPI(route) {
  const request = route.request()
  const url = new URL(request.url())
  const pathname = url.pathname
  const method = request.method()
  const body = await requestBody(route)
  recordRequest(request, body)

  if (pathname === '/api/v1/auth/me') {
    return route.fulfill(json(ok({
      user: {
        id: 'admin-1',
        username: 'Admin',
        email: 'admin@example.com',
        is_system_admin: true,
        can_access_all_tenants: true,
      },
      tenant: { id: 7, name: 'Acme Legal', api_key: 'ak-test', owner_id: 'admin-1', created_at: now, updated_at: now },
      memberships: [{ tenant_id: 7, tenant_name: 'Acme Legal', role: 'owner' }],
    })))
  }

  if (pathname === '/api/v1/knowledge-bases') return route.fulfill(json(ok([])))
  if (pathname === '/api/v1/agents') {
    return route.fulfill(json({ success: true, data: [], disabled_own_agent_ids: [] }))
  }
  if (pathname === '/api/v1/shared-knowledge-bases') return route.fulfill(json(ok([])))
  if (pathname === '/api/v1/shared-agents') return route.fulfill(json(ok([])))
  if (pathname === '/api/v1/lex/plans/public') return route.fulfill(json(ok(fixtures.plans)))
  if (pathname === '/api/v1/lex/admin/tenants') return route.fulfill(json({ success: true, data: fixtures.tenants, next_cursor: 0, has_more: false }))
  if (pathname === '/api/v1/lex/admin/leads') return route.fulfill(json({ success: true, data: fixtures.leads, next_cursor: 0, has_more: false }))
  if (pathname === '/api/v1/lex/admin/ops-dashboard') {
    const response = ok(fixtures.opsDashboard)
    attachResponseEvidence(pathname, response)
    return route.fulfill(json(response))
  }
  if (pathname === '/api/v1/lex/admin/agent-templates') return route.fulfill(json(ok(fixtures.templates)))
  if (pathname === '/api/v1/lex/admin/agent-templates/enable' && method === 'POST') {
    const row = {
      id: fixtures.enablements.length + 1,
      tenant_id: Number(body?.tenant_id || 7),
      template_code: String(body?.template_code || ''),
      knowledge_base_id: String(body?.knowledge_base_id || 'kb-training'),
      agent_id: `agent-${String(body?.template_code || 'template')}-enabled`,
      enabled_by_user_id: 'admin-1',
      status: 'enabled',
      config: {},
      created_at: now,
      updated_at: now,
    }
    row.generated_agent_contract = {
      id: row.agent_id,
      name: 'Training Knowledge Assistant',
      agent_mode: 'smart-reasoning',
      agent_type: 'rag-qa',
      template_code: row.template_code,
      knowledge_base_id: row.knowledge_base_id,
      knowledge_base_fingerprint: 'sha256:kb-training-agent-binding',
      prompt_fingerprint: 'sha256:training-template-prompt-v1',
      allowed_tools_fingerprint: 'sha256:training-template-tools-v1',
      suggested_prompt_fingerprint: 'sha256:training-template-suggestions-v1',
      runnable_by_viewer: true,
      status: row.status,
    }
    fixtures.enablements.unshift(row)
    fixtures.audits.unshift({
      id: fixtures.audits.length + 1,
      tenant_id: row.tenant_id,
      actor_user_id: 'admin-1',
      actor_role: 'system_admin',
      action: 'lex.agent_template_enabled',
      target_type: 'agent_template',
      target_id: row.template_code,
      target_user_id: '',
      request_path: pathname,
      request_method: method,
      outcome: 'success',
      details: { template_code: row.template_code },
      created_at: now,
    })
    const response = ok(row)
    attachResponseEvidence(pathname, response)
    return route.fulfill(json(response))
  }
  if (pathname === '/api/v1/lex/admin/agent-template-enablement') return route.fulfill(json(ok(fixtures.enablements)))
  if (pathname === '/api/v1/lex/admin/permissions/departments' && method === 'POST') {
    const row = { id: fixtures.departments.length + 1, tenant_id: Number(body?.tenant_id || 7), parent_id: Number(body?.parent_id || 0), name: String(body?.name || ''), external_id: String(body?.external_id || ''), created_at: now, updated_at: now }
    fixtures.departments.unshift(row)
    return route.fulfill(json(ok(row)))
  }
  if (pathname === '/api/v1/lex/admin/permissions/projects' && method === 'POST') {
    const row = { id: fixtures.projects.length + 1, tenant_id: Number(body?.tenant_id || 7), name: String(body?.name || ''), description: String(body?.description || ''), created_at: now, updated_at: now }
    fixtures.projects.unshift(row)
    return route.fulfill(json(ok(row)))
  }
  if (pathname === '/api/v1/lex/admin/permissions/memberships' && method === 'POST') {
    const row = {
      id: fixtures.memberships.length + 1,
      tenant_id: Number(body?.tenant_id || 7),
      user_id: String(body?.user_id || ''),
      subject_type: String(body?.subject_type || ''),
      subject_id: String(body?.subject_id || ''),
      created_at: now,
      updated_at: now,
    }
    fixtures.memberships.unshift(row)
    fixtures.audits.unshift({
      id: fixtures.audits.length + 1,
      tenant_id: row.tenant_id,
      actor_user_id: 'admin-1',
      actor_role: 'system_admin',
      action: 'lex.permission_changed',
      target_type: 'lex_permission_subject_membership',
      target_id: row.user_id,
      target_user_id: row.user_id,
      request_path: pathname,
      request_method: method,
      outcome: 'success',
      details: { subject_type: row.subject_type, subject_id: row.subject_id },
      created_at: now,
    })
    return route.fulfill(json(ok(row)))
  }
  if (pathname === '/api/v1/lex/admin/permissions/policies' && method === 'POST') {
    const row = {
      id: fixtures.policies.length + 1,
      tenant_id: Number(body?.tenant_id || 7),
      subject_type: String(body?.subject_type || ''),
      subject_id: String(body?.subject_id || ''),
      resource_type: String(body?.resource_type || ''),
      resource_id: String(body?.resource_id || ''),
      permission: String(body?.permission || ''),
      effect: String(body?.effect || 'allow'),
      created_by_user_id: 'admin-1',
      created_at: now,
      updated_at: now,
    }
    fixtures.policies.unshift(row)
    fixtures.audits.unshift({
      id: fixtures.audits.length + 1,
      tenant_id: row.tenant_id,
      actor_user_id: 'admin-1',
      actor_role: 'system_admin',
      action: 'lex.permission_changed',
      target_type: row.resource_type,
      target_id: row.resource_id,
      target_user_id: row.subject_type === 'user' ? row.subject_id : '',
      request_path: pathname,
      request_method: method,
      outcome: 'success',
      details: { permission: row.permission, effect: row.effect },
      created_at: now,
    })
    return route.fulfill(json(ok(row)))
  }
  if (pathname === '/api/v1/lex/admin/permissions/departments') return route.fulfill(json(ok(fixtures.departments)))
  if (pathname === '/api/v1/lex/admin/permissions/projects') return route.fulfill(json(ok(fixtures.projects)))
  if (pathname === '/api/v1/lex/admin/permissions/memberships') {
    const userID = url.searchParams.get('user_id') || ''
    const rows = userID ? fixtures.memberships.filter((row) => row.user_id === userID) : fixtures.memberships
    return route.fulfill(json(ok(rows)))
  }
  if (pathname === '/api/v1/lex/admin/permissions/policies') return route.fulfill(json(ok(fixtures.policies)))
  if (pathname === '/api/v1/lex/admin/answer-feedback') return route.fulfill(json({ success: true, data: fixtures.feedback, next_cursor: 0, has_more: false }))
  if (pathname === '/api/v1/lex/admin/audit-logs') return route.fulfill(json({ success: true, data: fixtures.audits, next_cursor: 0, has_more: false }))
  if (pathname === '/api/v1/lex/admin/tenants/7/usage') return route.fulfill(json(ok(fixtures.usage)))
  if (pathname === '/api/v1/lex/admin/tenants/7/subscription') {
    return route.fulfill(json(ok({ id: 1, tenant_id: 7, plan_code: 'enterprise', status: 'active', quota_json: { users: 200 }, notes: 'Dedicated cloud pilot', started_at: now, created_at: now, updated_at: now })))
  }

  return route.fulfill(json(ok({})))
}

async function main() {
  fs.mkdirSync(path.dirname(screenshotPath), { recursive: true })

  const { chromium } = await loadPlaywright()
  const browser = await chromium.launch({
    headless: true,
    ...(browserExecutable ? { executablePath: browserExecutable } : {}),
  })
  const page = await browser.newPage({ viewport: { width: 1440, height: 1100 } })
  const consoleErrors = []
  page.on('console', (msg) => {
    if (msg.type() === 'error') consoleErrors.push(msg.text())
  })
  page.on('pageerror', (err) => {
    consoleErrors.push(err.message)
  })

  await page.route('**/api/v1/**', fulfillAPI)
  await page.goto(baseURL, { waitUntil: 'domcontentloaded' })
  await page.evaluate(() => {
    const user = {
      id: 'admin-1',
      username: 'Admin',
      email: 'admin@example.com',
      is_system_admin: true,
      can_access_all_tenants: true,
    }
    const tenant = { id: '7', name: 'Acme Legal', api_key: 'ak-test', owner_id: 'admin-1', created_at: new Date().toISOString(), updated_at: new Date().toISOString() }
    localStorage.setItem('lexcog_token', 'test-token')
    localStorage.setItem('lexcog_user', JSON.stringify(user))
    localStorage.setItem('lexcog_tenant', JSON.stringify(tenant))
    localStorage.setItem('lexcog_memberships', JSON.stringify([{ tenant_id: 7, tenant_name: 'Acme Legal', role: 'owner' }]))
    localStorage.setItem('lexcog:new-user-guide-done:v1', '1')
  })

  await page.goto(`${baseURL}/platform/lex-ops`, { waitUntil: 'networkidle' })
  await page.waitForSelector('.lex-ops-page', { timeout: 15000 })

  const requiredTexts = [
    'V2 知识运营闭环',
    '企业权限',
    '场景模板库',
    '商业审计',
    'Acme Legal',
    'Contract Approval Policy.pdf',
    '投标助手',
    'Legal',
    '权限变更',
  ]

  for (const text of requiredTexts) {
    const count = await page.getByText(text, { exact: false }).count()
    if (count === 0) {
      throw new Error(`expected visible text not found: ${text}`)
    }
  }

  const box = await page.locator('.lex-ops-page').boundingBox()
  if (!box || box.width < 900 || box.height < 700) {
    throw new Error(`unexpected dashboard layout bounds: ${JSON.stringify(box)}`)
  }

  await page.getByRole('button', { name: '管理' }).first().click()
  await page.waitForTimeout(500)

  await page.getByPlaceholder('部门或项目 ID').fill('dept-legal')
  await Promise.all([
    page.waitForResponse((resp) => resp.url().includes('/api/v1/lex/admin/permissions/memberships') && resp.request().method() === 'POST'),
    page.getByRole('button', { name: '保存绑定' }).click(),
  ])
  await page.waitForFunction(() => {
    const text = Array.from(document.querySelectorAll('.permission-policy-list'))
      .map((node) => node.textContent || '')
      .join(' ')
    return text.includes('user #user-42') && text.includes('#dept-legal')
  })

  await page.getByPlaceholder('主体 ID').fill('user-42')
  await page.getByPlaceholder('资源 ID').fill('kb-contract')
  await Promise.all([
    page.waitForResponse((resp) => resp.url().includes('/api/v1/lex/admin/permissions/policies') && resp.request().method() === 'POST'),
    page.getByRole('button', { name: '保存策略' }).click(),
  ])
  await page.waitForFunction(() => {
    const text = Array.from(document.querySelectorAll('.permission-policy-list'))
      .map((node) => node.textContent || '')
      .join(' ')
    return text.includes('user #user-42') && text.includes('knowledge_base #kb-contract')
  })
  const savedPolicyText = await page.locator('.permission-policy-list').allTextContents()
    .then((parts) => parts.join(' '))
  if (!savedPolicyText?.includes('user #user-42') || !savedPolicyText.includes('knowledge_base #kb-contract')) {
    throw new Error(`saved permission policy was not rendered after POST refresh: ${savedPolicyText || ''}`)
  }

  await page.getByPlaceholder('知识库 ID').fill('kb-training')
  const trainingRow = page.locator('.template-row').filter({ hasText: '培训助手' }).first()
  await Promise.all([
    page.waitForResponse((resp) => resp.url().includes('/api/v1/lex/admin/agent-templates/enable') && resp.request().method() === 'POST'),
    trainingRow.getByRole('button', { name: '启用' }).click(),
  ])
  const enabledTrainingVisible = await trainingRow.getByText('已启用', { exact: false }).count()
  if (enabledTrainingVisible === 0) {
    throw new Error('enabled template status was not rendered after POST')
  }

  await page.locator('[data-testid="lex-audit-action-filter"]').click()
  await page.locator('.t-select__list').getByText('权限变更', { exact: true }).click()
  await page.locator('[data-testid="lex-audit-outcome-filter"]').click()
  await page.locator('.t-select__list').getByText('成功', { exact: true }).click()
  await page.locator('[data-testid="lex-audit-actor-filter"] input').fill('admin-1')
  await Promise.all([
    page.waitForResponse((resp) => {
      const url = new URL(resp.url())
      return url.pathname === '/api/v1/lex/admin/audit-logs' &&
        resp.request().method() === 'GET' &&
        url.searchParams.get('tenant_id') === '7' &&
        url.searchParams.get('action') === 'lex.permission_changed' &&
        url.searchParams.get('outcome') === 'success' &&
        url.searchParams.get('actor') === 'admin-1'
    }),
    page.getByRole('button', { name: '查询审计' }).click(),
  ])

  const connectorMetricsVisible =
    await page.getByText('连接器状态', { exact: false }).count() > 0 &&
    await page.getByText('1 异常', { exact: false }).count() > 0 &&
    await page.getByText('1 同步中', { exact: false }).count() > 0 &&
    await page.getByText('正常', { exact: true }).count() > 0 &&
    await page.getByText('同步中', { exact: true }).count() > 0 &&
    await page.getByText('异常', { exact: true }).count() > 0

  const assertions = {
    selectedTenantLoaded: requestLog.some((entry) =>
      entry.method === 'GET' &&
      entry.path === '/api/v1/lex/admin/permissions/policies' &&
      entry.query.tenant_id === '7'
    ),
    permissionPolicySaved: requestLog.some((entry) =>
      entry.method === 'POST' &&
      entry.path === '/api/v1/lex/admin/permissions/policies' &&
      entry.body?.tenant_id === 7 &&
      entry.body?.subject_type === 'user' &&
      entry.body?.subject_id === 'user-42' &&
      entry.body?.resource_type === 'knowledge_base' &&
      entry.body?.resource_id === 'kb-contract' &&
      entry.body?.permission === 'read' &&
      entry.body?.effect === 'allow'
    ),
    permissionMembershipSaved: requestLog.some((entry) =>
      entry.method === 'POST' &&
      entry.path === '/api/v1/lex/admin/permissions/memberships' &&
      entry.body?.tenant_id === 7 &&
      entry.body?.user_id === 'user-42' &&
      entry.body?.subject_type === 'department' &&
      entry.body?.subject_id === 'dept-legal'
    ),
    templateEnabled: requestLog.some((entry) =>
      entry.method === 'POST' &&
      entry.path === '/api/v1/lex/admin/agent-templates/enable' &&
      entry.body?.tenant_id === 7 &&
      entry.body?.template_code === 'training'
    ),
    auditQueriedForTenant: requestLog.some((entry) =>
      entry.method === 'GET' &&
      entry.path === '/api/v1/lex/admin/audit-logs' &&
      entry.query.tenant_id === '7'
    ),
    auditFilteredByActionOutcomeActor: requestLog.some((entry) =>
      entry.method === 'GET' &&
      entry.path === '/api/v1/lex/admin/audit-logs' &&
      entry.query.tenant_id === '7' &&
      entry.query.action === 'lex.permission_changed' &&
      entry.query.outcome === 'success' &&
      entry.query.actor === 'admin-1'
    ),
    connectorMetricsVisible,
  }
  const failedAssertions = Object.entries(assertions)
    .filter(([, passed]) => !passed)
    .map(([name]) => name)
  if (failedAssertions.length > 0) {
    throw new Error(`interaction assertions failed: ${failedAssertions.join(', ')}`)
  }

  fs.mkdirSync(path.dirname(reportPath), { recursive: true })
  fs.writeFileSync(reportPath, `${JSON.stringify({
    generated_at: now,
    base_url: baseURL,
    screenshot: path.relative(repoRoot, screenshotPath).replaceAll('\\', '/'),
    assertions,
    request_count: requestLog.length,
    relevant_requests: requestLog.filter((entry) => entry.path.startsWith('/api/v1/lex/admin')),
  }, null, 2)}\n`)

  await page.screenshot({ path: screenshotPath, fullPage: true })
  await browser.close()

  if (consoleErrors.length > 0) {
    throw new Error(`browser console errors: ${consoleErrors.join(' | ')}`)
  }

  console.log(`LexOpsDashboard browser check passed: ${screenshotPath}`)
  console.log(`LexOpsDashboard interaction report: ${reportPath}`)
}

try {
  await main()
} catch (err) {
  console.error(`[FAIL] ${err instanceof Error ? err.message : String(err)}`)
  if (runtimeProcess?.exit) {
    runtimeProcess.exit(1)
  }
  throw err
}
