#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'
import { spawnSync } from 'node:child_process'

const repoRoot = process.cwd()
const checker = 'scripts/lex-v2-live-evidence-check.mjs'
const defaultOutput = 'output/lex-v2-live-evidence.json'

const gateSpecs = {
  customer_or_staging_live_preflight: {
    arg: '--preflight-artifact',
    command: 'bash scripts/lex-v2-dedicated-cloud-check.sh --env-file .env --live --strict',
    summary:
      'bash scripts/lex-v2-dedicated-cloud-check.sh completed with --live and --strict on staging.',
  },
  real_tenant_migration_dry_run: {
    arg: '--migration-artifact',
    command:
      'node scripts/lex-v2-migration-dry-run.mjs --source source-manifest.json --target target-manifest.json --json',
    summary:
      'node scripts/lex-v2-migration-dry-run.mjs compared real tenant manifests with --source and --target.',
  },
  real_connector_sync_and_retry: {
    arg: '--connector-artifact',
    command: 'delivery-runbook connector sync validation',
    summary:
      'real WebCrawler sync, real filesystem sync, and failed or partial retry were validated on staging.',
  },
  real_ops_dashboard_backend_reconciliation: {
    arg: '--ops-artifact',
    command: 'delivery-runbook ops dashboard reconciliation',
    summary: 'ops dashboard, backend reconciliation, and audit filter evidence matched staging records.',
  },
  full_cgo_docreader_platform_test_rerun: {
    arg: '--full-go-test-artifact',
    command: 'CGO_ENABLED=1 go test ./...',
    summary:
      'CGO_ENABLED=1 go test ./... completed with DocReader running in the platform test environment.',
  },
}

function usage() {
  console.log(`Usage: node scripts/lex-v2-live-evidence-assemble.mjs [options]

Required:
  --environment-name NAME
  --environment-type customer|staging
  --tenant-slug SLUG
  --owner EMAIL_OR_NAME
  --preflight-artifact PATH
  --migration-artifact PATH
  --connector-artifact PATH
  --ops-artifact PATH
  --full-go-test-artifact PATH

Optional:
  --output PATH          Output evidence JSON (default: output/lex-v2-live-evidence.json)
  --accepted-at ISO_TIME Signoff time (default: current time)
  --executed-at ISO_TIME Environment execution time (default: current time)
  --notes TEXT           Signoff notes
  -h, --help             Show this help
`)
}

function argValue(name, fallback = '') {
  const index = process.argv.indexOf(name)
  if (index === -1) return fallback
  return process.argv[index + 1] || fallback
}

function toRelativePath(filePath) {
  return path.relative(repoRoot, filePath).replaceAll('\\', '/')
}

function normalizePath(filePath) {
  if (!filePath || typeof filePath !== 'string') return ''
  return path.isAbsolute(filePath) ? filePath : path.resolve(repoRoot, filePath)
}

function fail(message, code = 2) {
  console.error(`[FAIL] ${message}`)
  process.exit(code)
}

if (process.argv.includes('-h') || process.argv.includes('--help')) {
  usage()
  process.exit(0)
}

const output = argValue('--output', defaultOutput)
const outputPath = normalizePath(output)
const environmentName = argValue('--environment-name')
const environmentType = argValue('--environment-type')
const tenantSlug = argValue('--tenant-slug')
const owner = argValue('--owner')
const acceptedAt = argValue('--accepted-at', new Date().toISOString())
const executedAt = argValue('--executed-at', acceptedAt)
const notes = argValue('--notes', 'Live evidence assembled from customer or staging artifacts.')

for (const [name, value] of Object.entries({
  '--environment-name': environmentName,
  '--environment-type': environmentType,
  '--tenant-slug': tenantSlug,
  '--owner': owner,
})) {
  if (!value) fail(`${name} is required`)
}
if (!['customer', 'staging'].includes(environmentType)) {
  fail('--environment-type must be customer or staging')
}

const gates = {}
for (const [gateId, spec] of Object.entries(gateSpecs)) {
  const artifactPath = argValue(spec.arg)
  if (!artifactPath) fail(`${spec.arg} is required`)
  const fullArtifactPath = normalizePath(artifactPath)
  if (!fs.existsSync(fullArtifactPath)) {
    fail(`${spec.arg} does not exist: ${artifactPath}`)
  }
  gates[gateId] = {
    status: 'pass',
    command: spec.command,
    executed_at: executedAt,
    summary: spec.summary,
    artifacts: [
      {
        path: toRelativePath(fullArtifactPath),
        required: true,
      },
    ],
  }
}

const evidence = {
  scope: 'lex-v2-live-evidence',
  environment: {
    name: environmentName,
    type: environmentType,
    tenant_slug: tenantSlug,
    executed_at: executedAt,
  },
  gates,
  signoff: {
    owner,
    accepted_at: acceptedAt,
    notes,
  },
}

fs.mkdirSync(path.dirname(outputPath), { recursive: true })
const tempOutputPath = `${outputPath}.${process.pid}.tmp`
fs.writeFileSync(tempOutputPath, `${JSON.stringify(evidence, null, 2)}\n`, 'utf8')

const checked = spawnSync(process.execPath, [checker, '--evidence', toRelativePath(tempOutputPath)], {
  cwd: repoRoot,
  encoding: 'utf8',
})
if (checked.status !== 0) {
  try {
    fs.rmSync(tempOutputPath, { force: true })
  } catch {
    // Preserve the original output path even if temp cleanup fails.
  }
  console.error(checked.stdout || '')
  console.error(checked.stderr || '')
  fail(`assembled evidence failed live evidence check: ${toRelativePath(tempOutputPath)}`, 1)
}

fs.renameSync(tempOutputPath, outputPath)

console.log(`[PASS] LexCog V2 live evidence assembled and checked: ${toRelativePath(outputPath)}`)
