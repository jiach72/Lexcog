#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'

const repoRoot = process.cwd()
const defaultOutput = 'output/lex-v2-live-evidence.template.json'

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

function usage() {
  console.log(`Usage: node scripts/lex-v2-live-evidence-template.mjs [options]

Options:
  --output PATH             Template output path (default: output/lex-v2-live-evidence.template.json)
  --environment-name NAME   Customer or staging environment name
  --environment-type TYPE   customer or staging (default: staging)
  --tenant-slug SLUG        Tenant slug used for live acceptance
  --owner EMAIL_OR_NAME     Delivery owner for signoff skeleton
  -h, --help                Show this help
`)
}

if (process.argv.includes('-h') || process.argv.includes('--help')) {
  usage()
  process.exit(0)
}

const outputPath = normalizePath(argValue('--output', defaultOutput))
const environmentName = argValue('--environment-name', 'TODO-env-name')
const environmentType = argValue('--environment-type', 'staging')
const tenantSlug = argValue('--tenant-slug', 'TODO-tenant-slug')
const owner = argValue('--owner', 'TODO-owner')
const now = new Date().toISOString()

if (!['customer', 'staging'].includes(environmentType)) {
  console.error('[FAIL] --environment-type must be customer or staging')
  process.exit(2)
}

function missingGate(command, summary, artifactPath) {
  return {
    status: 'missing-live-evidence',
    command,
    executed_at: '',
    summary,
    artifacts: [
      {
        path: artifactPath,
        required: true,
      },
    ],
  }
}

const template = {
  scope: 'lex-v2-live-evidence',
  environment: {
    name: environmentName,
    type: environmentType,
    tenant_slug: tenantSlug,
    executed_at: now,
  },
  gates: {
    customer_or_staging_live_preflight: missingGate(
      'bash scripts/lex-v2-dedicated-cloud-check.sh --env-file .env --live --strict',
      'TODO: include --live --strict preflight output with no [FAIL] and 0 warning(s).',
      'output/live-evidence/live-preflight.txt',
    ),
    real_tenant_migration_dry_run: missingGate(
      'node scripts/lex-v2-migration-dry-run.mjs --source source-manifest.json --target target-manifest.json --json',
      'TODO: include real tenant migration dry-run JSON with ok=true and no issues.',
      'output/live-evidence/migration-dry-run.json',
    ),
    real_connector_sync_and_retry: missingGate(
      'delivery-runbook connector sync validation',
      'TODO: include real WebCrawler sync, real filesystem sync, and failed or partial retry evidence.',
      'output/live-evidence/connector-sync-and-retry.json',
    ),
    real_ops_dashboard_backend_reconciliation: missingGate(
      'delivery-runbook ops dashboard reconciliation',
      'TODO: include ops dashboard, backend reconciliation, and audit filter evidence.',
      'output/live-evidence/ops-reconciliation.json',
    ),
    full_cgo_docreader_platform_test_rerun: missingGate(
      'CGO_ENABLED=1 go test ./...',
      'TODO: include CGO_ENABLED=1 go test ./... output with DocReader and PASS.',
      'output/live-evidence/full-go-test.txt',
    ),
  },
  signoff: {
    owner,
    accepted_at: '',
    notes: 'TODO: replace every missing-live-evidence gate with pass after attaching real customer/staging artifacts.',
  },
}

fs.mkdirSync(path.dirname(outputPath), { recursive: true })
fs.writeFileSync(outputPath, `${JSON.stringify(template, null, 2)}\n`, 'utf8')

console.log(`[PASS] LexCog V2 live evidence template wrote ${toRelativePath(outputPath)}`)
