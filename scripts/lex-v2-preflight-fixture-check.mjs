#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import { spawnSync } from 'node:child_process'
import process from 'node:process'

const preflightScript = 'scripts/lex-v2-dedicated-cloud-check.sh'
const positiveFixture = 'testdata/lex_v2_preflight/dedicated-cloud.env'

function runPreflight(args) {
  return spawnSync('bash', [preflightScript, ...args], {
    cwd: process.cwd(),
    encoding: 'utf8',
  })
}

function fail(message, result) {
  console.error(`[FAIL] ${message}`)
  if (result?.stdout) console.error(result.stdout.trim())
  if (result?.stderr) console.error(result.stderr.trim())
  process.exit(1)
}

const good = runPreflight(['--env-file', positiveFixture, '--strict'])
if (good.status !== 0) {
  fail('expected dedicated-cloud strict-positive fixture to pass', good)
}
if (!good.stdout.includes('Preflight completed with 0 warning(s)')) {
  fail('strict-positive fixture did not report zero warnings', good)
}

const source = fs.readFileSync(positiveFixture, 'utf8')
const bad = source
  .replace(/^DB_PASSWORD=.*$/m, 'DB_PASSWORD=')
  .replace(/^SYSTEM_AES_KEY=.*$/m, 'SYSTEM_AES_KEY=too-short')
  .replace(/^WEKNORA_AUDIT_RETENTION_DAYS=.*$/m, 'WEKNORA_AUDIT_RETENTION_DAYS=0')
  .replace(/^WEKNORA_TENANT_ENABLE_RBAC=.*$/m, 'WEKNORA_TENANT_ENABLE_RBAC=false')
  .replace(/^STORAGE_ALLOW_LIST=.*$/m, 'STORAGE_ALLOW_LIST=minio')
  .replace(/^REDIS_PREFIX=.*$/m, 'REDIS_PREFIX=stream:')
  .replace(/^LEXCOG_BACKUP_POLICY=.*$/m, 'LEXCOG_BACKUP_POLICY=todo')
  .replace(/^LEXCOG_RPO=.*$/m, 'LEXCOG_RPO=fifteen_minutes')
  .replace(/^LEXCOG_RTO=.*$/m, 'LEXCOG_RTO=0h')
const tempDirRelPath = `output/lex-v2-preflight-fixture-check/${process.pid}`
const badEnvRelPath = `${tempDirRelPath}/bad.env`
const badEnvPath = path.join(process.cwd(), badEnvRelPath)
fs.mkdirSync(path.dirname(badEnvPath), { recursive: true })
fs.writeFileSync(badEnvPath, bad)

try {
  const badResult = runPreflight(['--env-file', badEnvRelPath, '--strict'])
  if (badResult.status === 0) {
    fail('expected dedicated-cloud bad fixture to fail', badResult)
  }
  for (const marker of [
    'Database password missing: DB_PASSWORD',
    'System AES key invalid: SYSTEM_AES_KEY is 9 bytes, expected 32',
    'Tenant RBAC enforcement flag invalid: WEKNORA_TENANT_ENABLE_RBAC must be true',
    'Audit retention days invalid: WEKNORA_AUDIT_RETENTION_DAYS must be a positive integer',
    'Storage allow list invalid: STORAGE_ALLOW_LIST must include STORAGE_TYPE=s3',
    'Redis isolation prefix invalid: REDIS_PREFIX must not use the shared example prefix stream:',
    'Backup policy note invalid: LEXCOG_BACKUP_POLICY must describe a real backup policy',
    'Recovery point objective invalid: LEXCOG_RPO must be a positive duration such as 15m, 4h, or 1d',
    'Recovery time objective invalid: LEXCOG_RTO must be a positive duration such as 15m, 4h, or 1d',
  ]) {
    if (!badResult.stdout.includes(marker)) {
      fail(`bad fixture missing expected marker: ${marker}`, badResult)
    }
  }
} finally {
  fs.rmSync(path.join(process.cwd(), tempDirRelPath), { recursive: true, force: true })
}

if (fs.existsSync(path.join(process.cwd(), tempDirRelPath))) {
  fail(`preflight fixture check left temp directory: ${tempDirRelPath}`)
}

console.log('[PASS] LexCog V2 dedicated-cloud preflight fixture check passed')
