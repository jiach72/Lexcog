#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'
import { spawnSync } from 'node:child_process'

const repoRoot = process.cwd()
const checker = 'scripts/lex-v2-live-evidence-check.mjs'
const stagingPackCheck = 'scripts/lex-v2-live-evidence-staging-pack-check.mjs'
const goodFixture = 'testdata/lex_v2_live_evidence/live-evidence-ok.json'
const badFixture = 'testdata/lex_v2_live_evidence/live-evidence-bad.json'
const expiredFixture = 'testdata/lex_v2_live_evidence/live-evidence-expired.json'
const shallowMigrationFixture = 'testdata/lex_v2_live_evidence/live-evidence-shallow-migration.json'
const shallowFullGoTestFixture =
  'testdata/lex_v2_live_evidence/live-evidence-shallow-full-go-test.json'

function fail(message, result) {
  console.error(`[FAIL] ${message}`)
  if (result) {
    console.error(result.stdout || '')
    console.error(result.stderr || '')
  }
  process.exit(1)
}

function runChecker(args) {
  return spawnSync(process.execPath, [checker, ...args], {
    cwd: repoRoot,
    encoding: 'utf8',
  })
}

if (!fs.existsSync(path.join(repoRoot, checker))) {
  fail(`checker missing: ${checker}`)
}

const stagingPack = spawnSync(process.execPath, [stagingPackCheck], {
  cwd: repoRoot,
  encoding: 'utf8',
})
if (stagingPack.status !== 0) {
  fail('expected staging pack fixture to be regenerated before output synthetic check', stagingPack)
}

const good = runChecker(['--evidence', goodFixture, '--skip-age-check'])
if (good.status !== 0) {
  fail('expected live evidence positive fixture to pass', good)
}
if (!good.stdout.includes('[PASS] LexCog V2 live evidence check passed')) {
  fail('positive fixture did not report PASS', good)
}

const bad = runChecker(['--evidence', badFixture, '--skip-age-check'])
if (bad.status === 0) {
  fail('expected live evidence negative fixture to fail', bad)
}

const expired = runChecker(['--evidence', expiredFixture])
if (expired.status === 0) {
  fail('expected expired live evidence fixture to fail age check', expired)
}
if (!String(expired.stderr || expired.stdout).includes('older than')) {
  fail('expired fixture output missing age marker', expired)
}

const expiredAllowed = runChecker(['--evidence', expiredFixture, '--skip-age-check'])
if (expiredAllowed.status !== 0) {
  fail('expected expired live evidence fixture to pass when age check is skipped', expiredAllowed)
}

const shallowMigration = runChecker(['--evidence', shallowMigrationFixture, '--skip-age-check'])
if (shallowMigration.status === 0) {
  fail('expected shallow migration live evidence fixture to fail V2 object coverage', shallowMigration)
}
if (!String(shallowMigration.stderr || shallowMigration.stdout).includes('summary.documents')) {
  fail('shallow migration fixture output missing documents coverage marker', shallowMigration)
}

const shallowFullGoTest = runChecker(['--evidence', shallowFullGoTestFixture, '--skip-age-check'])
if (shallowFullGoTest.status === 0) {
  fail('expected shallow full Go test live evidence fixture to fail V2 package coverage', shallowFullGoTest)
}
if (!String(shallowFullGoTest.stderr || shallowFullGoTest.stdout).includes('internal/application/repository')) {
  fail('shallow full Go test fixture output missing repository package marker', shallowFullGoTest)
}

const outputSynthetic = runChecker(['--evidence', 'output/lex-v2-live-evidence.staging-fixture.json'])
if (outputSynthetic.status === 0) {
  fail('expected output synthetic evidence to require explicit fixture allowance', outputSynthetic)
}
const allowedOutputSynthetic = runChecker([
  '--evidence',
  'output/lex-v2-live-evidence.staging-fixture.json',
  '--allow-synthetic-fixture',
  '--skip-age-check',
])
if (allowedOutputSynthetic.status !== 0) {
  fail('expected explicitly allowed output synthetic evidence to pass', allowedOutputSynthetic)
}
for (const marker of [
  'customer_or_staging_live_preflight',
  'real_tenant_migration_dry_run',
  'real_connector_sync_and_retry',
  'real_ops_dashboard_backend_reconciliation',
  'full_cgo_docreader_platform_test_rerun',
  'artifact content',
  'secret-like value',
  'placeholder value',
]) {
  if (!String(bad.stderr || bad.stdout).includes(marker)) {
    fail(`negative fixture output missing marker: ${marker}`, bad)
  }
}

console.log('[PASS] LexCog V2 live evidence fixture check passed')
