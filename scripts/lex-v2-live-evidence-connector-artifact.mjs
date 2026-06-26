#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'

const repoRoot = process.cwd()

function usage() {
  console.log(`Usage: node scripts/lex-v2-live-evidence-connector-artifact.mjs --input PATH --output PATH

Input is a sanitized JSON observation captured from a real customer or staging run:
{
  "webcrawler_sync": { "sync_log": { "status": "success|partial", "items_created": 1, "items_updated": 0 } },
  "filesystem_sync": { "sync_log": { "status": "success|partial", "items_created": 1, "items_updated": 0 } },
  "retry_flow": {
    "source_log": { "status": "failed|partial" },
    "retry_log": { "status": "running" },
    "audit_logs": [{ "action": "lex.connector_retry_requested" }]
  }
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

function numberValue(value) {
  return typeof value === 'number' && Number.isFinite(value) ? value : 0
}

function syncedItems(observation) {
  const log = observation?.sync_log || observation || {}
  return (
    numberValue(log.synced_items) ||
    numberValue(log.items_created) +
      numberValue(log.items_updated) +
      numberValue(log.items_deleted)
  )
}

function normalizeSync(name, observation, errors) {
  const log = observation?.sync_log || observation || {}
  const items = syncedItems(observation)
  if (!['success', 'partial'].includes(log.status)) {
    errors.push(`${name} sync_log.status must be success or partial`)
  }
  if (items <= 0) {
    errors.push(`${name} synced item count must be > 0`)
  }
  return {
    status: 'pass',
    synced_items: items,
  }
}

function normalizeRetryFlow(flow, errors) {
  const sourceStatus = flow?.source_log?.status || flow?.source_log_status
  const retryStatus = flow?.retry_log?.status || flow?.new_log_status
  const auditLogs = Array.isArray(flow?.audit_logs) ? flow.audit_logs : []
  const auditMarker =
    flow?.audit_marker ||
    auditLogs
      .map((entry) => entry?.action || entry?.audit_marker || '')
      .find((value) => String(value).includes('lex.connector_retry')) ||
    ''

  if (!['failed', 'partial'].includes(sourceStatus)) {
    errors.push('retry_flow source log status must be failed or partial')
  }
  if (retryStatus !== 'running') {
    errors.push('retry_flow retry log status must be running')
  }
  if (!String(auditMarker).includes('lex.connector_retry')) {
    errors.push('retry_flow must include a lex.connector_retry audit marker')
  }

  return {
    status: 'pass',
    source_log_status: sourceStatus || '',
    new_log_status: retryStatus || '',
    audit_marker: auditMarker,
  }
}

if (process.argv.includes('-h') || process.argv.includes('--help')) {
  usage()
  process.exit(0)
}

const inputPath = normalizePath(argValue('--input'))
const outputPath = normalizePath(argValue('--output'))
if (!inputPath) fail('--input is required')
if (!outputPath) fail('--output is required')
if (!fs.existsSync(inputPath)) fail(`--input does not exist: ${toRelativePath(inputPath)}`)

const input = readJSON(inputPath)
const errors = []
const artifact = {
  webcrawler_sync: normalizeSync('webcrawler', input.webcrawler_sync, errors),
  filesystem_sync: normalizeSync('filesystem', input.filesystem_sync, errors),
  retry_flow: normalizeRetryFlow(input.retry_flow, errors),
}

if (errors.length > 0) {
  for (const error of errors) console.error(`[FAIL] ${error}`)
  process.exit(1)
}

fs.mkdirSync(path.dirname(outputPath), { recursive: true })
fs.writeFileSync(outputPath, `${JSON.stringify(artifact, null, 2)}\n`, 'utf8')
console.log(`[PASS] LexCog V2 connector live artifact wrote ${toRelativePath(outputPath)}`)
