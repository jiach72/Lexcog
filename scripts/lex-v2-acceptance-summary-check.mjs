#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'

const defaultReportPath = 'output/lex-v2-acceptance-summary.json'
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

function requireArtifact(report, key) {
  const artifact = report.artifacts?.[key]
  if (!artifact || typeof artifact !== 'object') {
    fail(`missing artifact entry: ${key}`)
  }
  const fullPath = normalizePath(artifact.path)
  if (!fullPath || !fs.existsSync(fullPath)) {
    fail(`artifact ${key} path does not exist: ${artifact.path || '<missing>'}`)
  }
  if (artifact.required !== true) {
    fail(`artifact ${key} must be marked required`)
  }
  return { artifact, fullPath }
}

function requireCommand(report, name, expectedStatus = 'pass') {
  const command = report.commands?.find((entry) => entry.name === name)
  if (!command) {
    fail(`missing command evidence: ${name}`)
  }
  if (command.status !== expectedStatus) {
    fail(`command ${name} status=${command.status} expected ${expectedStatus}`)
  }
  if (!command.command || typeof command.command !== 'string') {
    fail(`command ${name} must include command text`)
  }
  return command
}

function requireFocusedTest(report, name) {
  const test = report.focused_tests?.find((entry) => entry.name === name)
  if (!test) {
    fail(`missing focused V2 test evidence: ${name}`)
  }
  if (test.status !== 'pass') {
    fail(`focused V2 test ${name} status=${test.status} expected pass`)
  }
  if (!test.command || typeof test.command !== 'string') {
    fail(`focused V2 test ${name} must include command text`)
  }
  const runs = Array.isArray(test.runs) ? test.runs : [test]
  for (const run of runs) {
    const output = `${run.stdout || ''}\n${run.stderr || ''}`
    if (/no tests to run/i.test(output)) {
      fail(`focused V2 test ${name} has weak evidence: ${run.name || name} reported no tests to run`)
    }
  }
  return test
}

const reportPath = normalizePath(argValue('--report', defaultReportPath))
const report = readJSON(reportPath)

if (!report || typeof report !== 'object') {
  fail('report root must be an object')
}
if (report.scope !== 'local-v2-acceptance') {
  fail(`report.scope=${report.scope} expected local-v2-acceptance`)
}
if (!report.generated_at || Number.isNaN(Date.parse(report.generated_at))) {
  fail('report.generated_at must be an ISO timestamp')
}
if (report.status !== 'local-pass-needs-live-evidence') {
  fail(`report.status=${report.status} expected local-pass-needs-live-evidence`)
}
if (!report.development_phase || typeof report.development_phase !== 'object') {
  fail('report.development_phase object is required')
}
if (report.development_phase.status !== 'local-development-pass') {
  fail(
    `report.development_phase.status=${report.development_phase.status} expected local-development-pass`,
  )
}
if (report.development_phase.blocks_current_development !== false) {
  fail('report.development_phase.blocks_current_development must be false')
}
if (!Array.isArray(report.development_phase.completed_local_gates)) {
  fail('report.development_phase.completed_local_gates must be an array')
}
for (const gate of [
  'preflight_fixture_check',
  'migration_fixture_check',
  'connector_report_check',
  'ops_report_check',
  'live_evidence_fixture_check',
  'live_evidence_template_check',
  'live_evidence_staging_pack_check',
  'live_evidence_artifact_check',
  'live_evidence_assemble_check',
]) {
  if (!report.development_phase.completed_local_gates.includes(gate)) {
    fail(`report.development_phase.completed_local_gates missing ${gate}`)
  }
}
if (!report.final_acceptance || typeof report.final_acceptance !== 'object') {
  fail('report.final_acceptance object is required')
}
if (report.final_acceptance.status !== 'pending-live-evidence') {
  fail(`report.final_acceptance.status=${report.final_acceptance.status} expected pending-live-evidence`)
}
if (report.final_acceptance.blocks_goal_completion !== true) {
  fail('report.final_acceptance.blocks_goal_completion must be true')
}
if (
  report.final_acceptance.live_evidence_required_path !== 'output/lex-v2-live-evidence.json'
) {
  fail('report.final_acceptance.live_evidence_required_path must point to output/lex-v2-live-evidence.json')
}

const requiredArtifacts = [
  'dedicated_cloud_preflight_fixture',
  'migration_source_manifest',
  'migration_target_ok_manifest',
  'connector_report',
  'ops_dashboard_report',
  'ops_dashboard_screenshot',
  'live_connector_artifact_fixture',
  'live_ops_artifact_fixture',
]
for (const key of requiredArtifacts) {
  requireArtifact(report, key)
}

const { fullPath: connectorReportPath } = requireArtifact(report, 'connector_report')
const connectorReport = readJSON(connectorReportPath)
if (connectorReport.summary?.passed !== 5 || connectorReport.summary?.failed !== 0) {
  fail('connector report artifact must show 5 passed and 0 failed')
}
if (!connectorReport.checks?.some((check) => check.name === 'connector_retry_flow_evidence')) {
  fail('connector report artifact must include connector_retry_flow_evidence')
}

const { fullPath: opsReportPath } = requireArtifact(report, 'ops_dashboard_report')
const opsReport = readJSON(opsReportPath)
if (opsReport.assertions?.connectorMetricsVisible !== true || opsReport.assertions?.templateEnabled !== true) {
  fail('ops dashboard artifact must include connector metrics and template enablement assertions')
}

const { fullPath: liveConnectorArtifactPath } = requireArtifact(report, 'live_connector_artifact_fixture')
const liveConnectorArtifact = readJSON(liveConnectorArtifactPath)
if (
  liveConnectorArtifact.webcrawler_sync?.status !== 'pass' ||
  liveConnectorArtifact.filesystem_sync?.status !== 'pass' ||
  liveConnectorArtifact.retry_flow?.status !== 'pass'
) {
  fail('live connector artifact fixture must normalize sync and retry statuses to pass')
}

const { fullPath: liveOpsArtifactPath } = requireArtifact(report, 'live_ops_artifact_fixture')
const liveOpsArtifact = readJSON(liveOpsArtifactPath)
if (
  liveOpsArtifact.ops_dashboard?.status !== 'pass' ||
  liveOpsArtifact.backend_reconciliation?.status !== 'pass' ||
  liveOpsArtifact.audit_filter?.status !== 'pass'
) {
  fail('live ops artifact fixture must normalize dashboard, reconciliation, and audit statuses to pass')
}

const requiredCommands = [
  'preflight_fixture_check',
  'migration_fixture_check',
  'connector_report_check',
  'ops_report_check',
  'live_evidence_fixture_check',
  'live_evidence_template_check',
  'live_evidence_staging_pack_check',
  'live_evidence_artifact_check',
  'live_evidence_assemble_check',
]
for (const name of requiredCommands) {
  requireCommand(report, name)
}

const requiredFocusedTests = [
  'enterprise_permissions_go_tests',
  'commercial_audit_go_tests',
  'connector_productization_go_tests',
  'template_and_ops_dashboard_go_tests',
  'frontend_v2_unit_tests',
]
if (!Array.isArray(report.focused_tests)) {
  fail('report.focused_tests must be an array')
}
for (const name of requiredFocusedTests) {
  requireFocusedTest(report, name)
}
for (const name of requiredFocusedTests) {
  if (!report.development_phase.completed_local_gates.includes(name)) {
    fail(`report.development_phase.completed_local_gates missing focused test ${name}`)
  }
}

const remaining = Array.isArray(report.remaining_live_gaps) ? report.remaining_live_gaps : []
for (const gap of [
  'customer_or_staging_live_preflight',
  'real_tenant_migration_dry_run',
  'real_connector_sync_and_retry',
  'real_ops_dashboard_backend_reconciliation',
  'full_cgo_docreader_platform_test_rerun',
]) {
  if (!remaining.some((entry) => entry.id === gap && entry.status === 'missing-live-evidence')) {
    fail(`remaining live gap missing or incorrectly marked: ${gap}`)
  }
}

console.log(`[PASS] LexCog V2 acceptance summary check passed: ${toRelativePath(reportPath)}`)
