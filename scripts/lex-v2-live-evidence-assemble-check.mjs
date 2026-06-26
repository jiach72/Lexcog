#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'
import { spawnSync } from 'node:child_process'

const repoRoot = process.cwd()
const assembler = 'scripts/lex-v2-live-evidence-assemble.mjs'
const stagingPackCheck = 'scripts/lex-v2-live-evidence-staging-pack-check.mjs'
const assembledPath = 'output/lex-v2-live-evidence.assembled-fixture.json'
const preserveDir = 'output/live-evidence-assemble-check'
const preservePath = `${preserveDir}/preserve-existing.json`

function fail(message, result) {
  console.error(`[FAIL] ${message}`)
  if (result) {
    console.error(result.stdout || '')
    console.error(result.stderr || '')
  }
  process.exit(1)
}

if (!fs.existsSync(path.join(repoRoot, assembler))) {
  fail(`assembler missing: ${assembler}`)
}

const stagingPack = spawnSync(process.execPath, [stagingPackCheck], {
  cwd: repoRoot,
  encoding: 'utf8',
})
if (stagingPack.status !== 0) {
  fail('expected staging pack fixture to be available for assembler check', stagingPack)
}

const assembled = spawnSync(
  process.execPath,
  [
    assembler,
    '--output',
    assembledPath,
    '--environment-name',
    'lexcog-v2-staging-fixture',
    '--environment-type',
    'staging',
    '--tenant-slug',
    'acme-legal',
    '--owner',
    'delivery@example.com',
    '--accepted-at',
    '2026-06-19T10:00:00.000Z',
    '--executed-at',
    '2026-06-19T10:00:00.000Z',
    '--notes',
    'Assembler packaging fixture with output-path artifacts.',
    '--preflight-artifact',
    'output/live-evidence-staging-fixture/live-preflight.txt',
    '--migration-artifact',
    'output/live-evidence-staging-fixture/migration-dry-run.json',
    '--connector-artifact',
    'output/live-evidence-staging-fixture/connector-sync-and-retry.json',
    '--ops-artifact',
    'output/live-evidence-staging-fixture/ops-reconciliation.json',
    '--full-go-test-artifact',
    'output/live-evidence-staging-fixture/full-go-test.txt',
  ],
  {
    cwd: repoRoot,
    encoding: 'utf8',
  },
)
if (assembled.status === 0) {
  fail('assembler must reject fixture-marked artifacts without explicit checker fixture allowance', assembled)
}

const assembledFullPath = path.join(repoRoot, assembledPath)
if (fs.existsSync(assembledFullPath)) {
  const assembledJson = JSON.parse(fs.readFileSync(assembledFullPath, 'utf8'))
  if (assembledJson.scope !== 'lex-v2-live-evidence') {
    fail('assembled evidence scope must be lex-v2-live-evidence')
  }
}

const missingArtifact = spawnSync(
  process.execPath,
  [
    assembler,
    '--output',
    'output/lex-v2-live-evidence.assembled-missing.json',
    '--environment-name',
    'lexcog-v2-staging-fixture',
    '--environment-type',
    'staging',
    '--tenant-slug',
    'acme-legal',
    '--owner',
    'delivery@example.com',
    '--preflight-artifact',
    'output/live-evidence-staging-fixture/missing.txt',
    '--migration-artifact',
    'output/live-evidence-staging-fixture/migration-dry-run.json',
    '--connector-artifact',
    'output/live-evidence-staging-fixture/connector-sync-and-retry.json',
    '--ops-artifact',
    'output/live-evidence-staging-fixture/ops-reconciliation.json',
    '--full-go-test-artifact',
    'output/live-evidence-staging-fixture/full-go-test.txt',
  ],
  {
    cwd: repoRoot,
    encoding: 'utf8',
  },
)
if (missingArtifact.status === 0) {
  fail('assembler must fail when an artifact path is missing', missingArtifact)
}

const preserveFullPath = path.join(repoRoot, preservePath)
fs.mkdirSync(path.dirname(preserveFullPath), { recursive: true })
const originalPreserve = {
  scope: 'lex-v2-live-evidence',
  sentinel: 'keep-existing-evidence-when-assemble-fails',
}
fs.writeFileSync(preserveFullPath, `${JSON.stringify(originalPreserve, null, 2)}\n`, 'utf8')
const failedOverExisting = spawnSync(
  process.execPath,
  [
    assembler,
    '--output',
    preservePath,
    '--environment-name',
    'lexcog-v2-staging-fixture',
    '--environment-type',
    'staging',
    '--tenant-slug',
    'acme-legal',
    '--owner',
    'delivery@example.com',
    '--preflight-artifact',
    'output/live-evidence-staging-fixture/live-preflight.txt',
    '--migration-artifact',
    'output/live-evidence-staging-fixture/migration-dry-run.json',
    '--connector-artifact',
    'output/live-evidence-staging-fixture/connector-sync-and-retry.json',
    '--ops-artifact',
    'output/live-evidence-staging-fixture/ops-reconciliation.json',
    '--full-go-test-artifact',
    'output/live-evidence-staging-fixture/full-go-test.txt',
  ],
  {
    cwd: repoRoot,
    encoding: 'utf8',
  },
)
if (failedOverExisting.status === 0) {
  fail('assembler must reject fixture-marked artifacts in overwrite preservation check', failedOverExisting)
}
const preservedJson = JSON.parse(fs.readFileSync(preserveFullPath, 'utf8'))
if (preservedJson.sentinel !== originalPreserve.sentinel) {
  fail('assembler must not overwrite an existing evidence file when live evidence check fails')
}
fs.rmSync(path.join(repoRoot, preserveDir), { recursive: true, force: true })

console.log('[PASS] LexCog V2 live evidence assemble check passed')
