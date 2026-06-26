#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'

const repoRoot = process.cwd()
const requiredFields = ['qa_count', 'no_answer_count', 'answer_feedback_count', 'connector_metrics']
const dashboardSummaryFields = {
  qa_count: 'question_count',
  no_answer_count: 'no_answer_count',
  answer_feedback_count: 'answer_feedback_count',
}

function usage() {
  console.log(`Usage: node scripts/lex-v2-live-evidence-ops-artifact.mjs --input PATH --output PATH [options]

Required options:
  --tenant-id ID
  --audit-action ACTION
  --audit-outcome OUTCOME
  --audit-actor USER_ID

Input is a sanitized JSON observation captured from real customer or staging APIs:
{
  "ops_dashboard_response": { "success": true, "data": { "summary": {}, "connector_metrics": [] } },
  "backend_reconciliation": {
    "qa_count": { "dashboard": 1, "backend": 1 },
    "no_answer_count": { "dashboard": 0, "backend": 0 },
    "answer_feedback_count": { "dashboard": 2, "backend": 2 },
    "connector_metrics": { "dashboard": [{"status":"active","count":1}], "backend": [{"status":"active","count":1}] }
  },
  "audit_filter_response": { "success": true, "data": [{ "action": "...", "outcome": "...", "actor_user_id": "..." }] }
}
`)
}

function argValue(name, fallback = '') {
  const index = process.argv.indexOf(name)
  if (index === -1) return fallback
  return process.argv[index + 1] || fallback
}

function normalizePath(filePath) {
  if (!filePath || typeof filePath !== 'string') return ''
  return path.isAbsolute(filePath) ? filePath : path.resolve(repoRoot, filePath)
}

function toRelativePath(filePath) {
  return path.relative(repoRoot, filePath).replaceAll('\\', '/')
}

function fail(message) {
  console.error(`[FAIL] ${message}`)
  process.exit(1)
}

function readJSON(filePath) {
  try {
    return JSON.parse(fs.readFileSync(filePath, 'utf8'))
  } catch (err) {
    fail(`could not read JSON ${toRelativePath(filePath)}: ${err.message}`)
  }
}

function stableConnectorMetrics(metrics) {
  if (!Array.isArray(metrics)) return []
  return metrics
    .map((entry) => ({
      status: String(entry?.status || ''),
      count: Number(entry?.count || 0),
    }))
    .sort((a, b) => a.status.localeCompare(b.status))
}

function sameJSON(left, right) {
  return JSON.stringify(left) === JSON.stringify(right)
}

function fieldMatches(field, reconciliation, dashboardData) {
  const entry = reconciliation?.[field]
  if (!entry || typeof entry !== 'object') return false
  if (field === 'connector_metrics') {
    const dashboardMetrics = stableConnectorMetrics(dashboardData?.connector_metrics)
    return (
      sameJSON(stableConnectorMetrics(entry.dashboard), stableConnectorMetrics(entry.backend)) &&
      sameJSON(stableConnectorMetrics(entry.dashboard), dashboardMetrics)
    )
  }
  const dashboardField = dashboardSummaryFields[field]
  return entry.dashboard === entry.backend && entry.dashboard === dashboardData?.summary?.[dashboardField]
}

function auditMatches(entry, action, outcome, actor) {
  return (
    entry?.action === action &&
    entry?.outcome === outcome &&
    (entry?.actor_user_id === actor || entry?.actor === actor)
  )
}

if (process.argv.includes('-h') || process.argv.includes('--help')) {
  usage()
  process.exit(0)
}

const inputPath = normalizePath(argValue('--input'))
const outputPath = normalizePath(argValue('--output'))
const tenantID = Number(argValue('--tenant-id'))
const auditAction = argValue('--audit-action')
const auditOutcome = argValue('--audit-outcome')
const auditActor = argValue('--audit-actor')
if (!inputPath) fail('--input is required')
if (!outputPath) fail('--output is required')
if (!Number.isFinite(tenantID) || tenantID <= 0) fail('--tenant-id must be a positive number')
if (!auditAction) fail('--audit-action is required')
if (!auditOutcome) fail('--audit-outcome is required')
if (!auditActor) fail('--audit-actor is required')
if (!fs.existsSync(inputPath)) fail(`--input does not exist: ${toRelativePath(inputPath)}`)

const input = readJSON(inputPath)
const errors = []
const dashboard = input.ops_dashboard_response
if (dashboard?.success !== true || !dashboard?.data?.summary) {
  errors.push('ops_dashboard_response must be successful and include data.summary')
}
if (!Array.isArray(dashboard?.data?.connector_metrics) || dashboard.data.connector_metrics.length === 0) {
  errors.push('ops_dashboard_response must include non-empty data.connector_metrics')
}

const matchedFields = []
for (const field of requiredFields) {
  if (fieldMatches(field, input.backend_reconciliation, dashboard?.data)) {
    matchedFields.push(field)
  } else {
    errors.push(`backend_reconciliation ${field} must match ops dashboard response and backend values`)
  }
}

const auditRows = Array.isArray(input.audit_filter_response?.data) ? input.audit_filter_response.data : []
if (input.audit_filter_response?.success !== true) {
  errors.push('audit_filter_response must be successful')
}
if (!auditRows.some((entry) => auditMatches(entry, auditAction, auditOutcome, auditActor))) {
  errors.push('audit_filter_response must include an entry matching action, outcome, and actor')
}

if (errors.length > 0) {
  for (const error of errors) console.error(`[FAIL] ${error}`)
  process.exit(1)
}

const artifact = {
  ops_dashboard: {
    status: 'pass',
    tenant_id: tenantID,
  },
  backend_reconciliation: {
    status: 'pass',
    matched_fields: matchedFields,
  },
  audit_filter: {
    status: 'pass',
    action: auditAction,
    outcome: auditOutcome,
    actor: auditActor,
  },
}

fs.mkdirSync(path.dirname(outputPath), { recursive: true })
fs.writeFileSync(outputPath, `${JSON.stringify(artifact, null, 2)}\n`, 'utf8')
console.log(`[PASS] LexCog V2 ops live artifact wrote ${toRelativePath(outputPath)}`)
