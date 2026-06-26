#!/usr/bin/env node
import { spawnSync } from 'node:child_process'
import process from 'node:process'

const dryRunScript = 'scripts/lex-v2-migration-dry-run.mjs'
const source = 'testdata/lex_v2_migration/source.json'
const targetOK = 'testdata/lex_v2_migration/target-ok.json'
const targetBad = 'testdata/lex_v2_migration/target-bad.json'

function runDryRun(args) {
  return spawnSync(process.execPath, [dryRunScript, ...args], {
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

const okHuman = runDryRun(['--source', source, '--target', targetOK])
if (okHuman.status !== 0) {
  fail('expected target-ok fixture to pass', okHuman)
}
if (!okHuman.stdout.includes('[PASS] Migration manifest dry-run passed')) {
  fail('target-ok fixture did not print PASS marker', okHuman)
}

const okJSON = runDryRun(['--source', source, '--target', targetOK, '--json'])
if (okJSON.status !== 0) {
  fail('expected target-ok JSON fixture to pass', okJSON)
}
let parsed
try {
  parsed = JSON.parse(okJSON.stdout)
} catch (err) {
  fail(`target-ok JSON output is not parseable: ${err.message}`, okJSON)
}
if (!parsed.ok || parsed.issues.length !== 0) {
  fail('target-ok JSON output should be ok with no issues', okJSON)
}
for (const [field, expected] of Object.entries({
  knowledge_bases: 2,
  tenant_members: 2,
  data_sources: 2,
  connector_sync_states: 2,
  documents: 2,
  manual_knowledge_items: 2,
  faq_entries: 2,
  wiki_pages: 2,
  permission_subject_memberships: 2,
  permission_policies: 2,
  template_enablements: 2,
  generated_agents: 2,
  sample_questions: 2,
  answer_feedback_records: 2,
  no_answer_records: 2,
  commercial_audit_logs: 2,
})) {
  if (parsed.summary?.[field] !== expected) {
    fail(`target-ok JSON summary ${field}=${parsed.summary?.[field]} expected ${expected}`, okJSON)
  }
}

const badHuman = runDryRun(['--source', source, '--target', targetBad])
if (badHuman.status === 0) {
  fail('expected target-bad fixture to fail', badHuman)
}
for (const marker of [
  'knowledge_bases missing in target manifest',
  'tenant_members missing in target manifest',
  'data_sources missing in target manifest',
  'connector_sync_states missing in target manifest',
  'documents missing in target manifest',
  'manual_knowledge_items missing in target manifest',
  'faq_entries missing in target manifest',
  'wiki_pages missing in target manifest',
  'permission_subject_memberships missing in target manifest',
  'permission_policies missing in target manifest',
  'template_enablements missing in target manifest',
  'generated_agents missing in target manifest',
  'sample_questions missing in target manifest',
  'answer_feedback_records missing in target manifest',
  'no_answer_records missing in target manifest',
  'commercial_audit_logs missing in target manifest',
]) {
  if (!badHuman.stdout.includes(marker)) {
    fail(`target-bad fixture missing expected marker: ${marker}`, badHuman)
  }
}

console.log('[PASS] LexCog V2 migration fixture check passed')
