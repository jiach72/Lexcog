#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'
import { spawnSync } from 'node:child_process'

const repoRoot = process.cwd()
const generator = 'scripts/lex-v2-live-evidence-template.mjs'
const checker = 'scripts/lex-v2-live-evidence-check.mjs'
const templatePath = 'output/lex-v2-live-evidence.template.json'

function fail(message, result) {
  console.error(`[FAIL] ${message}`)
  if (result) {
    console.error(result.stdout || '')
    console.error(result.stderr || '')
  }
  process.exit(1)
}

function runNode(args) {
  return spawnSync(process.execPath, args, {
    cwd: repoRoot,
    encoding: 'utf8',
  })
}

if (!fs.existsSync(path.join(repoRoot, generator))) {
  fail(`template generator missing: ${generator}`)
}

const generated = runNode([
  generator,
  '--output',
  templatePath,
  '--environment-name',
  'lexcog-v2-staging',
  '--environment-type',
  'staging',
  '--tenant-slug',
  'acme-legal',
  '--owner',
  'delivery@example.com',
])
if (generated.status !== 0) {
  fail('expected live evidence template generator to pass', generated)
}

const fullTemplatePath = path.join(repoRoot, templatePath)
if (!fs.existsSync(fullTemplatePath)) {
  fail(`template was not written: ${templatePath}`)
}

const template = JSON.parse(fs.readFileSync(fullTemplatePath, 'utf8'))
if (template.scope !== 'lex-v2-live-evidence') {
  fail('template.scope must be lex-v2-live-evidence')
}
if (template.environment?.type !== 'staging' || template.environment?.tenant_slug !== 'acme-legal') {
  fail('template environment fields were not populated from args')
}
for (const gateId of [
  'customer_or_staging_live_preflight',
  'real_tenant_migration_dry_run',
  'real_connector_sync_and_retry',
  'real_ops_dashboard_backend_reconciliation',
  'full_cgo_docreader_platform_test_rerun',
]) {
  if (template.gates?.[gateId]?.status !== 'missing-live-evidence') {
    fail(`template gate ${gateId} must start as missing-live-evidence`)
  }
}

const checked = runNode([checker, '--evidence', templatePath])
if (checked.status === 0) {
  fail('empty generated template must not pass live evidence check', checked)
}
if (!String(checked.stderr || checked.stdout).includes('missing-live-evidence')) {
  fail('generated template failure must mention missing-live-evidence', checked)
}

console.log('[PASS] LexCog V2 live evidence template check passed')
