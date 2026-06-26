#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'
import { spawnSync } from 'node:child_process'

const repoRoot = process.cwd()
const connectorScript = 'scripts/lex-v2-live-evidence-connector-artifact.mjs'
const opsScript = 'scripts/lex-v2-live-evidence-ops-artifact.mjs'
const connectorOkInput = 'testdata/lex_v2_live_evidence/raw-connector-observations-ok.json'
const connectorBadInput = 'testdata/lex_v2_live_evidence/raw-connector-observations-bad.json'
const connectorSkippedOnlyInput =
  'testdata/lex_v2_live_evidence/raw-connector-observations-skipped-only.json'
const opsOkInput = 'testdata/lex_v2_live_evidence/raw-ops-observations-ok.json'
const opsBadInput = 'testdata/lex_v2_live_evidence/raw-ops-observations-bad.json'
const opsDashboardMismatchInput =
  'testdata/lex_v2_live_evidence/raw-ops-observations-dashboard-mismatch.json'
const connectorOutput = 'output/live-evidence-artifact-fixture/connector-sync-and-retry.json'
const opsOutput = 'output/live-evidence-artifact-fixture/ops-reconciliation.json'

function fail(message, result) {
  console.error(`[FAIL] ${message}`)
  if (result) {
    console.error(result.stdout || '')
    console.error(result.stderr || '')
  }
  process.exit(1)
}

function run(args) {
  return spawnSync(process.execPath, args, {
    cwd: repoRoot,
    encoding: 'utf8',
  })
}

function readJSON(filePath) {
  return JSON.parse(fs.readFileSync(path.join(repoRoot, filePath), 'utf8'))
}

let result = run([connectorScript, '--input', connectorOkInput, '--output', connectorOutput])
if (result.status !== 0) fail('expected connector artifact generation to pass', result)
const connectorArtifact = readJSON(connectorOutput)
if (
  connectorArtifact.webcrawler_sync?.status !== 'pass' ||
  connectorArtifact.webcrawler_sync?.synced_items !== 7 ||
  connectorArtifact.filesystem_sync?.status !== 'pass' ||
  connectorArtifact.filesystem_sync?.synced_items !== 4 ||
  connectorArtifact.retry_flow?.status !== 'pass' ||
  connectorArtifact.retry_flow?.source_log_status !== 'failed' ||
  connectorArtifact.retry_flow?.new_log_status !== 'running' ||
  !String(connectorArtifact.retry_flow?.audit_marker || '').includes('lex.connector_retry')
) {
  fail('connector artifact did not normalize required live evidence fields')
}

result = run([connectorScript, '--input', connectorBadInput, '--output', connectorOutput])
if (result.status === 0) fail('expected bad connector observations to fail')

result = run([connectorScript, '--input', connectorSkippedOnlyInput, '--output', connectorOutput])
if (result.status === 0) fail('expected skipped-only connector observations to fail')

result = run([
  opsScript,
  '--input',
  opsOkInput,
  '--output',
  opsOutput,
  '--tenant-id',
  '7',
  '--audit-action',
  'lex.permission_changed',
  '--audit-outcome',
  'success',
  '--audit-actor',
  'admin-1',
])
if (result.status !== 0) fail('expected ops artifact generation to pass', result)
const opsArtifact = readJSON(opsOutput)
const matched = opsArtifact.backend_reconciliation?.matched_fields || []
for (const field of ['qa_count', 'no_answer_count', 'answer_feedback_count', 'connector_metrics']) {
  if (!matched.includes(field)) fail(`ops artifact missing matched field ${field}`)
}
if (
  opsArtifact.ops_dashboard?.status !== 'pass' ||
  opsArtifact.ops_dashboard?.tenant_id !== 7 ||
  opsArtifact.backend_reconciliation?.status !== 'pass' ||
  opsArtifact.audit_filter?.status !== 'pass'
) {
  fail('ops artifact did not normalize required live evidence fields')
}

result = run([
  opsScript,
  '--input',
  opsBadInput,
  '--output',
  opsOutput,
  '--tenant-id',
  '7',
  '--audit-action',
  'lex.permission_changed',
  '--audit-outcome',
  'success',
  '--audit-actor',
  'admin-1',
])
if (result.status === 0) fail('expected bad ops observations to fail')

result = run([
  opsScript,
  '--input',
  opsDashboardMismatchInput,
  '--output',
  opsOutput,
  '--tenant-id',
  '7',
  '--audit-action',
  'lex.permission_changed',
  '--audit-outcome',
  'success',
  '--audit-actor',
  'admin-1',
])
if (result.status === 0) fail('expected dashboard-mismatch ops observations to fail')

console.log('[PASS] LexCog V2 live evidence artifact check passed')
