#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'

const defaultReportPath = 'output/playwright/lex-v2-ops-dashboard-report.json'
const repoRoot = process.cwd()

function argValue(name, fallback = '') {
  const index = process.argv.indexOf(name)
  if (index === -1) return fallback
  return process.argv[index + 1] || fallback
}

function fail(message) {
  console.error(`[FAIL] ${message}`)
  process.exit(1)
}

function readJSON(filePath) {
  try {
    return JSON.parse(fs.readFileSync(filePath, 'utf8'))
  } catch (err) {
    fail(`could not read JSON report ${filePath}: ${err.message}`)
  }
}

function toRelativePath(filePath) {
  return path.relative(repoRoot, filePath).replaceAll('\\', '/')
}

function normalizePath(filePath) {
  if (!filePath || typeof filePath !== 'string') return ''
  return path.isAbsolute(filePath) ? filePath : path.resolve(repoRoot, filePath)
}

function requestMatches(entry, expected) {
  if (!entry || typeof entry !== 'object') return false
  if (expected.method && entry.method !== expected.method) return false
  if (expected.path && entry.path !== expected.path) return false
  if (expected.query) {
    for (const [key, value] of Object.entries(expected.query)) {
      if (String(entry.query?.[key] ?? '') !== String(value)) return false
    }
  }
  if (expected.body) {
    for (const [key, value] of Object.entries(expected.body)) {
      if (entry.body?.[key] !== value) return false
    }
  }
  return true
}

function requireRequest(requests, expected, label) {
  if (!requests.some((entry) => requestMatches(entry, expected))) {
    fail(`missing report request evidence: ${label}`)
  }
}

const reportPath = normalizePath(argValue('--report', defaultReportPath))
const tenantID = argValue('--tenant-id', '7')
const report = readJSON(reportPath)

if (!report || typeof report !== 'object') {
  fail('report root must be an object')
}
if (!report.generated_at || Number.isNaN(Date.parse(report.generated_at))) {
  fail('report.generated_at must be an ISO timestamp')
}
if (!report.base_url || typeof report.base_url !== 'string') {
  fail('report.base_url must be present')
}

const screenshotPath = normalizePath(report.screenshot)
if (!screenshotPath) {
  fail('report.screenshot must be present')
}
if (!fs.existsSync(screenshotPath)) {
  fail(`screenshot referenced by report does not exist: ${toRelativePath(screenshotPath)}`)
}
const screenshotStat = fs.statSync(screenshotPath)
if (!screenshotStat.isFile() || screenshotStat.size < 1024) {
  fail(`screenshot referenced by report is unexpectedly small: ${toRelativePath(screenshotPath)}`)
}
const pngSignature = fs.readFileSync(screenshotPath).subarray(0, 8).toString('hex')
if (pngSignature !== '89504e470d0a1a0a') {
  fail(`screenshot referenced by report is not a PNG: ${toRelativePath(screenshotPath)}`)
}

const requiredAssertions = [
  'selectedTenantLoaded',
  'permissionPolicySaved',
  'permissionMembershipSaved',
  'templateEnabled',
  'auditQueriedForTenant',
  'auditFilteredByActionOutcomeActor',
  'connectorMetricsVisible',
]
for (const assertion of requiredAssertions) {
  if (report.assertions?.[assertion] !== true) {
    fail(`report.assertions.${assertion} must be true`)
  }
}

const requests = Array.isArray(report.relevant_requests) ? report.relevant_requests : []
if (requests.length < 10) {
  fail('report.relevant_requests must contain the LexOpsDashboard API interaction trace')
}
if (!Number.isInteger(report.request_count) || report.request_count < requests.length) {
  fail('report.request_count must be an integer greater than or equal to relevant_requests.length')
}

requireRequest(
  requests,
  {
    method: 'GET',
    path: '/api/v1/lex/admin/ops-dashboard',
    query: { tenant_id: tenantID },
  },
  'tenant-scoped ops dashboard load',
)
requireRequest(
  requests,
  {
    method: 'GET',
    path: '/api/v1/lex/admin/agent-template-enablement',
    query: { tenant_id: tenantID },
  },
  'tenant-scoped template enablement load',
)
requireRequest(
  requests,
  {
    method: 'GET',
    path: '/api/v1/lex/admin/permissions/departments',
    query: { tenant_id: tenantID },
  },
  'tenant-scoped department permission load',
)
requireRequest(
  requests,
  {
    method: 'GET',
    path: '/api/v1/lex/admin/permissions/projects',
    query: { tenant_id: tenantID },
  },
  'tenant-scoped project permission load',
)
requireRequest(
  requests,
  {
    method: 'GET',
    path: '/api/v1/lex/admin/permissions/memberships',
    query: { tenant_id: tenantID, user_id: 'user-42' },
  },
  'tenant-scoped permission subject membership load',
)
requireRequest(
  requests,
  {
    method: 'POST',
    path: '/api/v1/lex/admin/permissions/memberships',
    body: {
      tenant_id: Number(tenantID),
      user_id: 'user-42',
      subject_type: 'department',
      subject_id: 'dept-legal',
    },
  },
  'saved user department permission membership',
)
requireRequest(
  requests,
  {
    method: 'GET',
    path: '/api/v1/lex/admin/permissions/policies',
    query: { tenant_id: tenantID },
  },
  'tenant-scoped permission policy load',
)
requireRequest(
  requests,
  {
    method: 'POST',
    path: '/api/v1/lex/admin/permissions/policies',
    body: {
      tenant_id: Number(tenantID),
      subject_type: 'user',
      subject_id: 'user-42',
      resource_type: 'knowledge_base',
      resource_id: 'kb-contract',
      permission: 'read',
      effect: 'allow',
    },
  },
  'saved user read permission policy',
)
requireRequest(
  requests,
  {
    method: 'POST',
    path: '/api/v1/lex/admin/agent-templates/enable',
    body: {
      tenant_id: Number(tenantID),
      template_code: 'training',
    },
  },
  'enabled training scenario template',
)

const templateEnableRequest = requests.find((entry) => requestMatches(entry, {
  method: 'POST',
  path: '/api/v1/lex/admin/agent-templates/enable',
  body: {
    tenant_id: Number(tenantID),
    template_code: 'training',
  },
}))
const generatedAgent = templateEnableRequest?.response?.data?.generated_agent_contract
if (!generatedAgent || typeof generatedAgent !== 'object') {
  fail('template enablement trace must include generated_agent_contract response evidence')
}
for (const [field, expected] of Object.entries({
  template_code: 'training',
  knowledge_base_id: 'kb-training',
  agent_mode: 'smart-reasoning',
  agent_type: 'rag-qa',
  prompt_fingerprint: 'sha256:training-template-prompt-v1',
  allowed_tools_fingerprint: 'sha256:training-template-tools-v1',
  suggested_prompt_fingerprint: 'sha256:training-template-suggestions-v1',
  runnable_by_viewer: true,
  status: 'enabled',
})) {
  if (generatedAgent[field] !== expected) {
    fail(`generated_agent_contract ${field}=${generatedAgent[field]} expected ${expected}`)
  }
}

requireRequest(
  requests,
  {
    method: 'GET',
    path: '/api/v1/lex/admin/audit-logs',
    query: { tenant_id: tenantID },
  },
  'tenant-scoped commercial audit query',
)
requireRequest(
  requests,
  {
    method: 'GET',
    path: '/api/v1/lex/admin/answer-feedback',
    query: { tenant_id: tenantID },
  },
  'tenant-scoped answer feedback query',
)
requireRequest(
  requests,
  {
    method: 'GET',
    path: '/api/v1/lex/admin/audit-logs',
    query: {
      tenant_id: tenantID,
      action: 'lex.permission_changed',
      outcome: 'success',
      actor: 'admin-1',
    },
  },
  'commercial audit action/outcome/actor filter query',
)
requireRequest(
  requests,
  {
    method: 'GET',
    path: `/api/v1/lex/admin/tenants/${tenantID}/usage`,
  },
  'selected tenant usage load',
)

const opsDashboardRequests = requests.filter((entry) => requestMatches(entry, {
  method: 'GET',
  path: '/api/v1/lex/admin/ops-dashboard',
  query: { tenant_id: tenantID },
}))
if (opsDashboardRequests.length === 0) {
  fail('missing tenant-scoped ops dashboard request for connector metrics evidence')
}

const opsDashboardPayload = opsDashboardRequests.find((entry) => entry.response?.data?.connector_metrics)
if (!opsDashboardPayload) {
  fail('tenant-scoped ops dashboard trace must include connector_metrics response evidence')
}
const connectorMetrics = opsDashboardPayload.response.data.connector_metrics
if (!Array.isArray(connectorMetrics) || connectorMetrics.length < 3) {
  fail('connector_metrics response evidence must include active, syncing, and error connector rows')
}
const expectedConnectorStatuses = new Map([
  ['active', 1],
  ['syncing', 1],
  ['error', 1],
])
for (const row of connectorMetrics) {
  if (!expectedConnectorStatuses.has(row?.status)) {
    fail(`connector_metrics row has unexpected status: ${row?.status || '<missing>'}`)
  }
  if (row.count !== expectedConnectorStatuses.get(row.status)) {
    fail(`connector_metrics ${row.status} count=${row.count} expected ${expectedConnectorStatuses.get(row.status)}`)
  }
}
for (const status of expectedConnectorStatuses.keys()) {
  if (!connectorMetrics.some((row) => row.status === status)) {
    fail(`connector_metrics response evidence missing ${status} row`)
  }
}

console.log(`[PASS] LexCog V2 ops dashboard report check passed: ${toRelativePath(reportPath)}`)
