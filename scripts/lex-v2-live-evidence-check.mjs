#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'

const repoRoot = process.cwd()
const defaultEvidencePath = 'output/lex-v2-live-evidence.json'
const defaultMaxAgeDays = 14

const requiredGates = {
  customer_or_staging_live_preflight: [
    'bash scripts/lex-v2-dedicated-cloud-check.sh',
    '--live',
    '--strict',
  ],
  real_tenant_migration_dry_run: [
    'node scripts/lex-v2-migration-dry-run.mjs',
    '--source',
    '--target',
  ],
  real_connector_sync_and_retry: [
    'real webcrawler sync',
    'real filesystem sync',
    'failed or partial retry',
  ],
  real_ops_dashboard_backend_reconciliation: [
    'ops dashboard',
    'backend reconciliation',
    'audit filter',
  ],
  full_cgo_docreader_platform_test_rerun: [
    'go test ./...',
    'CGO_ENABLED=1',
    'DocReader',
  ],
}

const requiredMigrationSummaryFields = [
  'tenant_members',
  'knowledge_bases',
  'data_sources',
  'connector_sync_states',
  'documents',
  'permission_policies',
  'template_enablements',
  'generated_agents',
  'answer_feedback_records',
  'no_answer_records',
  'commercial_audit_logs',
]

const requiredFullGoTestPackages = [
  './internal/application/repository',
  './internal/application/service',
  './internal/handler',
  './internal/handler/session',
  './internal/middleware',
  './internal/router',
  './internal/datasource/connector/webcrawler',
  './internal/datasource/connector/filesystem',
]

const secretPatterns = [
  /\b(JWT_SECRET|SYSTEM_AES_KEY|TENANT_AES_KEY|DB_PASSWORD|REDIS_PASSWORD|API_KEY|SECRET_KEY|ACCESS_KEY|PRIVATE_KEY)\s*[:=]\s*["']?[^"'\s,}]{8,}/i,
  /\b(password|secret|token|api[_-]?key)\s*[:=]\s*["']?[^"'\s,}]{12,}/i,
  /-----BEGIN [A-Z ]*PRIVATE KEY-----/,
]

const placeholderPatterns = [
  /\bTODO\b/i,
  /\bTBD\b/i,
  /missing-live-evidence/i,
  /<missing>/i,
  /replace me/i,
]

function argValue(name, fallback = '') {
  const index = process.argv.indexOf(name)
  if (index === -1) return fallback
  return process.argv[index + 1] || fallback
}

function hasArg(name) {
  return process.argv.includes(name)
}

function normalizePath(filePath) {
  if (!filePath || typeof filePath !== 'string') return ''
  return path.isAbsolute(filePath) ? filePath : path.resolve(repoRoot, filePath)
}

function toRelativePath(filePath) {
  return path.relative(repoRoot, filePath).replaceAll('\\', '/')
}

function fail(messages) {
  for (const message of messages) {
    console.error(`[FAIL] ${message}`)
  }
  process.exit(1)
}

function readJSON(filePath) {
  try {
    return JSON.parse(fs.readFileSync(filePath, 'utf8'))
  } catch (err) {
    fail([`could not read live evidence JSON ${filePath}: ${err.message}`])
  }
}

function readArtifactJSON(filePath, errors, gateId) {
  try {
    return JSON.parse(fs.readFileSync(filePath, 'utf8'))
  } catch (err) {
    errors.push(`${gateId} artifact content is not valid JSON: ${toRelativePath(filePath)}`)
    return null
  }
}

function readArtifactText(filePath, errors, gateId) {
  try {
    return fs.readFileSync(filePath, 'utf8')
  } catch (err) {
    errors.push(`${gateId} artifact content could not be read: ${toRelativePath(filePath)}`)
    return ''
  }
}

function scanTextForSecrets(text, errors, label) {
  if (secretPatterns.some((pattern) => pattern.test(String(text || '')))) {
    errors.push(`${label} must not contain secret-like value`)
  }
}

function scanTextForPlaceholders(text, errors, label) {
  if (placeholderPatterns.some((pattern) => pattern.test(String(text || '')))) {
    errors.push(`${label} must not contain placeholder value`)
  }
}

function includesAll(text, markers) {
  const haystack = String(text || '').toLowerCase()
  return markers.every((marker) => haystack.includes(marker.toLowerCase()))
}

function firstArtifact(gate, errors, gateId) {
  const artifact = Array.isArray(gate.artifacts) ? gate.artifacts[0] : null
  const fullPath = normalizePath(artifact?.path)
  if (!fullPath || !fs.existsSync(fullPath)) {
    errors.push(`${gateId} artifact content cannot be checked because the first artifact is missing`)
    return ''
  }
  return fullPath
}

function requirePositiveNumber(value) {
  return typeof value === 'number' && Number.isFinite(value) && value > 0
}

function parsePositiveNumber(raw, fallback) {
  if (!raw) return fallback
  const value = Number(raw)
  if (!Number.isFinite(value) || value <= 0) return fallback
  return value
}

function requireFreshTimestamp(label, value, errors, nowMs, maxAgeMs) {
  const timestampMs = Date.parse(value || '')
  if (Number.isNaN(timestampMs)) return
  if (timestampMs - nowMs > 5 * 60 * 1000) {
    errors.push(`${label} must not be in the future`)
    return
  }
  if (nowMs - timestampMs > maxAgeMs) {
    errors.push(`${label} is older than ${Math.round(maxAgeMs / 86400000)} day(s)`)
  }
}

function validatePreflightArtifact(gate, errors, gateId) {
  const text = readArtifactText(firstArtifact(gate, errors, gateId), errors, gateId)
  if (!text) return
  if (text.includes('[FAIL]')) {
    errors.push(`${gateId} artifact content must not contain [FAIL]`)
  }
  if (!includesAll(text, ['--live', '--strict', 'Preflight completed with 0 warning(s)'])) {
    errors.push(`${gateId} artifact content must show --live --strict preflight completed with 0 warning(s)`)
  }
}

function validateMigrationArtifact(gate, errors, gateId) {
  const json = readArtifactJSON(firstArtifact(gate, errors, gateId), errors, gateId)
  if (!json) return
  if (json.ok !== true) {
    errors.push(`${gateId} artifact content must have ok=true`)
  }
  if (Array.isArray(json.issues) && json.issues.length > 0) {
    errors.push(`${gateId} artifact content must have no dry-run issues`)
  }
  for (const field of requiredMigrationSummaryFields) {
    if (!requirePositiveNumber(json.summary?.[field])) {
      errors.push(`${gateId} artifact content summary.${field} must be a positive number`)
    }
  }
}

function validateConnectorArtifact(gate, errors, gateId) {
  const json = readArtifactJSON(firstArtifact(gate, errors, gateId), errors, gateId)
  if (!json) return
  if (json.webcrawler_sync?.status !== 'pass' || !requirePositiveNumber(json.webcrawler_sync?.synced_items)) {
    errors.push(`${gateId} artifact content must show successful real WebCrawler sync with synced_items > 0`)
  }
  if (json.filesystem_sync?.status !== 'pass' || !requirePositiveNumber(json.filesystem_sync?.synced_items)) {
    errors.push(`${gateId} artifact content must show successful real filesystem sync with synced_items > 0`)
  }
  if (
    json.retry_flow?.status !== 'pass' ||
    !['failed', 'partial'].includes(json.retry_flow?.source_log_status) ||
    json.retry_flow?.new_log_status !== 'running' ||
    !String(json.retry_flow?.audit_marker || '').includes('lex.connector_retry')
  ) {
    errors.push(`${gateId} artifact content must show failed/partial retry created a running log and audit marker`)
  }
}

function validateOpsArtifact(gate, errors, gateId) {
  const json = readArtifactJSON(firstArtifact(gate, errors, gateId), errors, gateId)
  if (!json) return
  if (json.ops_dashboard?.status !== 'pass') {
    errors.push(`${gateId} artifact content must show ops dashboard status pass`)
  }
  const matched = Array.isArray(json.backend_reconciliation?.matched_fields)
    ? json.backend_reconciliation.matched_fields
    : []
  for (const field of ['qa_count', 'no_answer_count', 'answer_feedback_count', 'connector_metrics']) {
    if (!matched.includes(field)) {
      errors.push(`${gateId} artifact content backend reconciliation missing ${field}`)
    }
  }
  if (json.backend_reconciliation?.status !== 'pass' || json.audit_filter?.status !== 'pass') {
    errors.push(`${gateId} artifact content must show backend reconciliation and audit filter status pass`)
  }
}

function validateFullGoTestArtifact(gate, errors, gateId) {
  const text = readArtifactText(firstArtifact(gate, errors, gateId), errors, gateId)
  if (!text) return
  if (!includesAll(text, ['CGO_ENABLED=1', 'go test ./...', 'DocReader', 'PASS'])) {
    errors.push(`${gateId} artifact content must show CGO_ENABLED=1 go test ./..., DocReader, and PASS`)
  }
  for (const packageName of requiredFullGoTestPackages) {
    if (!new RegExp(`\\bok\\s+${packageName.replaceAll('/', '\\/')}(\\s|$)`).test(text)) {
      errors.push(`${gateId} artifact content must include ok result for ${packageName}`)
    }
  }
  if (text.includes('FAIL')) {
    errors.push(`${gateId} artifact content must not contain FAIL`)
  }
}

const artifactValidators = {
  customer_or_staging_live_preflight: validatePreflightArtifact,
  real_tenant_migration_dry_run: validateMigrationArtifact,
  real_connector_sync_and_retry: validateConnectorArtifact,
  real_ops_dashboard_backend_reconciliation: validateOpsArtifact,
  full_cgo_docreader_platform_test_rerun: validateFullGoTestArtifact,
}

function artifactExists(entry, errors, gateId, fixtureMode, allowSyntheticFixture) {
  const artifacts = Array.isArray(entry.artifacts) ? entry.artifacts : []
  if (artifacts.length === 0) {
    errors.push(`${gateId} must include at least one artifact`)
    return false
  }

  let anyExists = false
  for (const artifact of artifacts) {
    if (!artifact || typeof artifact !== 'object') {
      errors.push(`${gateId} artifact entries must be objects`)
      continue
    }
    const fullPath = normalizePath(artifact.path)
    if (!fullPath || !fs.existsSync(fullPath)) {
      errors.push(`${gateId} artifact does not exist: ${artifact.path || '<missing>'}`)
      continue
    }
    if (!fixtureMode && toRelativePath(fullPath).startsWith('testdata/lex_v2_live_evidence/')) {
      errors.push(`${gateId} artifact must not reference synthetic fixture data: ${artifact.path}`)
    }
    if (fs.statSync(fullPath).size === 0) {
      errors.push(`${gateId} artifact content must not be empty: ${artifact.path}`)
    }
    const artifactText = fs.readFileSync(fullPath, 'utf8')
    scanTextForSecrets(artifactText, errors, `${gateId} artifact content`)
    scanTextForPlaceholders(artifactText, errors, `${gateId} artifact content`)
    if (!fixtureMode && !allowSyntheticFixture && /"fixture"\s*:\s*true/i.test(artifactText)) {
      errors.push(`${gateId} artifact content fixture marker requires --allow-synthetic-fixture`)
    }
    if (!fixtureMode && !allowSyntheticFixture && /"synthetic"\s*:\s*true/i.test(artifactText)) {
      errors.push(`${gateId} artifact content synthetic marker requires --allow-synthetic-fixture`)
    }
    if (artifact.required !== true) {
      errors.push(`${gateId} artifact ${artifact.path} must be marked required`)
    }
    anyExists = true
  }
  return anyExists
}

const evidencePath = normalizePath(argValue('--evidence', defaultEvidencePath))
const evidence = readJSON(evidencePath)
const errors = []
const fixtureMode = toRelativePath(evidencePath).startsWith('testdata/lex_v2_live_evidence/')
const allowSyntheticFixture = hasArg('--allow-synthetic-fixture')
const skipAgeCheck = hasArg('--skip-age-check')
const maxAgeDays = parsePositiveNumber(argValue('--max-age-days'), defaultMaxAgeDays)
const maxAgeMs = maxAgeDays * 24 * 60 * 60 * 1000
const nowMs = Date.now()
const evidenceText = JSON.stringify(evidence)
scanTextForSecrets(evidenceText, errors, 'live evidence JSON')
scanTextForPlaceholders(evidenceText, errors, 'live evidence JSON')

if (!evidence || typeof evidence !== 'object') {
  errors.push('evidence root must be an object')
} else {
  if (evidence.scope !== 'lex-v2-live-evidence') {
    errors.push(`scope=${evidence.scope} expected lex-v2-live-evidence`)
  }
  if (!fixtureMode && !allowSyntheticFixture && evidence.synthetic === true) {
    errors.push('synthetic live evidence requires --allow-synthetic-fixture')
  }
  if (!fixtureMode && !allowSyntheticFixture && evidence.fixture === true) {
    errors.push('fixture live evidence requires --allow-synthetic-fixture')
  }
  if (!evidence.environment || typeof evidence.environment !== 'object') {
    errors.push('environment object is required')
  } else {
    for (const field of ['name', 'type', 'tenant_slug', 'executed_at']) {
      if (!evidence.environment[field]) errors.push(`environment.${field} is required`)
    }
    if (!['customer', 'staging'].includes(evidence.environment.type)) {
      errors.push('environment.type must be customer or staging')
    }
    if (Number.isNaN(Date.parse(evidence.environment.executed_at || ''))) {
      errors.push('environment.executed_at must be an ISO timestamp')
    } else if (!skipAgeCheck) {
      requireFreshTimestamp('environment.executed_at', evidence.environment.executed_at, errors, nowMs, maxAgeMs)
    }
  }

  const gates = evidence.gates && typeof evidence.gates === 'object' ? evidence.gates : {}
  for (const [gateId, markers] of Object.entries(requiredGates)) {
    const gate = gates[gateId]
    if (!gate || typeof gate !== 'object') {
      errors.push(`${gateId} gate is required`)
      continue
    }
    if (gate.status !== 'pass') {
      errors.push(`${gateId} status must be pass, got ${gate.status || '<missing>'}`)
    }
    if (!gate.command || typeof gate.command !== 'string') {
      errors.push(`${gateId} command is required`)
    }
    if (!gate.executed_at || Number.isNaN(Date.parse(gate.executed_at))) {
      errors.push(`${gateId} executed_at must be an ISO timestamp`)
    } else if (!skipAgeCheck) {
      requireFreshTimestamp(`${gateId} executed_at`, gate.executed_at, errors, nowMs, maxAgeMs)
    }
    if (!gate.summary || !includesAll(gate.summary, markers)) {
      errors.push(`${gateId} summary must mention: ${markers.join(', ')}`)
    }
    if (artifactExists(gate, errors, gateId, fixtureMode, allowSyntheticFixture)) {
      artifactValidators[gateId]?.(gate, errors, gateId)
    }
  }

  if (!evidence.signoff || typeof evidence.signoff !== 'object') {
    errors.push('signoff object is required')
  } else {
    for (const field of ['owner', 'accepted_at', 'notes']) {
      if (!evidence.signoff[field]) errors.push(`signoff.${field} is required`)
    }
    if (Number.isNaN(Date.parse(evidence.signoff.accepted_at || ''))) {
      errors.push('signoff.accepted_at must be an ISO timestamp')
    } else if (!skipAgeCheck) {
      requireFreshTimestamp('signoff.accepted_at', evidence.signoff.accepted_at, errors, nowMs, maxAgeMs)
    }
  }
}

if (errors.length > 0) {
  fail(errors)
}

console.log(`[PASS] LexCog V2 live evidence check passed: ${toRelativePath(evidencePath)}`)
