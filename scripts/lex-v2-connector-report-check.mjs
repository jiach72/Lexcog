#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'

const defaultReportPath = 'output/lex-v2-connector-check.json'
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

const reportPath = path.resolve(repoRoot, argValue('--report', defaultReportPath))
const report = readJSON(reportPath)

if (!report || typeof report !== 'object') {
  fail('report root must be an object')
}
if (!report.generated_at || Number.isNaN(Date.parse(report.generated_at))) {
  fail('report.generated_at must be an ISO timestamp')
}
if (!Array.isArray(report.checks)) {
  fail('report.checks must be an array')
}

const requiredChecks = {
  webcrawler_sitemap_resources: ['expanded sitemap', 'guide', 'policy'],
  webcrawler_incremental_and_failure_visibility: [
    'incremental skips unchanged',
    'failed fetch metadata',
  ],
  filesystem_full_and_incremental_sync: [
    'filters file types',
    'newer than cursor',
  ],
  filesystem_allowlist_boundary: ['outside allowed_roots rejected'],
  connector_retry_flow_evidence: [
    'failed and partial logs are retryable',
    'new running sync log',
    'original failure preserved',
    'retry audit marker',
  ],
}

if (report.checks.length !== Object.keys(requiredChecks).length) {
  fail(`expected ${Object.keys(requiredChecks).length} checks, got ${report.checks.length}`)
}

const seen = new Set()
for (const check of report.checks) {
  if (!check || typeof check !== 'object') {
    fail('each report.checks entry must be an object')
  }
  const markers = requiredChecks[check.name]
  if (!markers) {
    fail(`unexpected connector check in report: ${check.name || '<missing name>'}`)
  }
  if (seen.has(check.name)) {
    fail(`duplicate connector check in report: ${check.name}`)
  }
  seen.add(check.name)
  if (check.status !== 'pass') {
    fail(`connector check ${check.name} must pass, got ${check.status || '<missing status>'}`)
  }
  if (check.error) {
    fail(`connector check ${check.name} must not include error: ${check.error}`)
  }
  for (const marker of markers) {
    if (!String(check.details || '').includes(marker)) {
      fail(`connector check ${check.name} details missing marker: ${marker}`)
    }
  }
}

for (const checkName of Object.keys(requiredChecks)) {
  if (!seen.has(checkName)) {
    fail(`missing connector check in report: ${checkName}`)
  }
}

if (report.summary?.passed !== Object.keys(requiredChecks).length || report.summary?.failed !== 0) {
  fail(
    `unexpected connector summary: passed=${report.summary?.passed} failed=${report.summary?.failed}`,
  )
}

console.log(`[PASS] LexCog V2 connector report check passed: ${toRelativePath(reportPath)}`)
