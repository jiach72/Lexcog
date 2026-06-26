#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'
import { spawnSync } from 'node:child_process'

const repoRoot = process.cwd()
const checker = 'scripts/lex-v2-live-evidence-check.mjs'
const generator = 'scripts/lex-v2-live-evidence-template.mjs'
const packDir = 'output/live-evidence-staging-fixture'
const evidencePath = 'output/lex-v2-live-evidence.staging-fixture.json'
const artifactSourceDir = 'testdata/lex_v2_live_evidence/artifacts'

const gates = {
  customer_or_staging_live_preflight: {
    source: 'live-preflight.txt',
    target: 'live-preflight.txt',
    executed_at: '2026-06-19T08:31:00.000Z',
    summary:
      'bash scripts/lex-v2-dedicated-cloud-check.sh completed with --live and --strict on staging.',
  },
  real_tenant_migration_dry_run: {
    source: 'migration-dry-run.json',
    target: 'migration-dry-run.json',
    executed_at: '2026-06-19T08:40:00.000Z',
    summary:
      'node scripts/lex-v2-migration-dry-run.mjs compared real tenant manifests with --source and --target.',
  },
  real_connector_sync_and_retry: {
    source: 'connector-sync-and-retry.json',
    target: 'connector-sync-and-retry.json',
    executed_at: '2026-06-19T08:50:00.000Z',
    summary:
      'real WebCrawler sync, real filesystem sync, and failed or partial retry were validated on staging.',
  },
  real_ops_dashboard_backend_reconciliation: {
    source: 'ops-reconciliation.json',
    target: 'ops-reconciliation.json',
    executed_at: '2026-06-19T09:00:00.000Z',
    summary: 'ops dashboard, backend reconciliation, and audit filter evidence matched staging records.',
  },
  full_cgo_docreader_platform_test_rerun: {
    source: 'full-go-test.txt',
    target: 'full-go-test.txt',
    executed_at: '2026-06-19T09:30:00.000Z',
    summary:
      'CGO_ENABLED=1 go test ./... completed with DocReader running in the platform test environment.',
  },
}

function fail(message, result) {
  console.error(`[FAIL] ${message}`)
  if (result) {
    console.error(result.stdout || '')
    console.error(result.stderr || '')
  }
  process.exit(1)
}

if (!fs.existsSync(path.join(repoRoot, checker))) {
  fail(`checker missing: ${checker}`)
}
if (!fs.existsSync(path.join(repoRoot, generator))) {
  fail(`generator missing: ${generator}`)
}

const packFullDir = path.join(repoRoot, packDir)
fs.mkdirSync(packFullDir, { recursive: true })
for (const gate of Object.values(gates)) {
  fs.copyFileSync(
    path.join(repoRoot, artifactSourceDir, gate.source),
    path.join(packFullDir, gate.target),
  )
}

const generated = spawnSync(
  process.execPath,
  [
    generator,
    '--output',
    evidencePath,
    '--environment-name',
    'lexcog-v2-staging-fixture',
    '--environment-type',
    'staging',
    '--tenant-slug',
    'acme-legal',
    '--owner',
    'delivery@example.com',
  ],
  {
    cwd: repoRoot,
    encoding: 'utf8',
  },
)
if (generated.status !== 0) {
  fail('expected staging fixture template generation to pass', generated)
}

const evidenceFullPath = path.join(repoRoot, evidencePath)
if (!fs.existsSync(evidenceFullPath)) {
  fail(`staging fixture evidence was not generated: ${evidencePath}`)
}

const evidence = JSON.parse(fs.readFileSync(evidenceFullPath, 'utf8'))
evidence.synthetic = true
for (const [gateId, gate] of Object.entries(gates)) {
  evidence.gates[gateId] = {
    ...evidence.gates[gateId],
    status: 'pass',
    executed_at: gate.executed_at,
    summary: gate.summary,
    artifacts: [
      {
        path: `${packDir}/${gate.target}`,
        required: true,
      },
    ],
  }
}
evidence.signoff.accepted_at = '2026-06-19T10:00:00.000Z'
evidence.signoff.notes =
  'Synthetic staging fixture generated under output/ to validate live evidence packaging; not customer evidence.'
fs.writeFileSync(evidenceFullPath, `${JSON.stringify(evidence, null, 2)}\n`, 'utf8')

const strictChecked = spawnSync(process.execPath, [checker, '--evidence', evidencePath, '--skip-age-check'], {
  cwd: repoRoot,
  encoding: 'utf8',
})
if (strictChecked.status === 0) {
  fail('synthetic staging fixture must require --allow-synthetic-fixture', strictChecked)
}

const checked = spawnSync(
  process.execPath,
  [checker, '--evidence', evidencePath, '--allow-synthetic-fixture', '--skip-age-check'],
  {
    cwd: repoRoot,
    encoding: 'utf8',
  },
)
if (checked.status !== 0) {
  fail('expected generated staging fixture evidence to pass live evidence check', checked)
}

console.log('[PASS] LexCog V2 live evidence staging pack check passed')
