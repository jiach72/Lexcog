#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'
import { fileURLToPath } from 'node:url'

const scriptDir = path.dirname(fileURLToPath(import.meta.url))
const repoRoot = path.resolve(scriptDir, '..')

function usage() {
  console.log(`Usage: node scripts/lex-v2-migration-dry-run.mjs --source source.json --target target.json [options]

Options:
  --source PATH        Source SaaS tenant migration manifest
  --target PATH        Target dedicated-cloud tenant migration manifest
  --json              Emit JSON result
  --allow-newer       Allow target to contain extra KBs, members, data sources, connector sync states, knowledge items, memberships, policies, templates, generated agents, sample questions, feedback records, no-answer records, and audit logs
  -h, --help          Show this help

The manifest is a migration dry-run contract, not a raw database dump. It checks
tenant identity, subscription, tenant members, knowledge-space structure, data
sources, connector sync restart state, documents, manual knowledge, FAQ entries,
Wiki pages, permission subject memberships, policies, template enablements,
generated agent contracts, sample questions, answer feedback, no-answer records,
commercial audit logs, and core ops metrics.`)
}

function parseArgs(argv) {
  const args = {
    source: '',
    target: '',
    json: false,
    allowNewer: false,
  }

  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i]
    switch (arg) {
      case '--source':
        args.source = argv[++i] || ''
        break
      case '--target':
        args.target = argv[++i] || ''
        break
      case '--json':
        args.json = true
        break
      case '--allow-newer':
        args.allowNewer = true
        break
      case '-h':
      case '--help':
        args.help = true
        break
      default:
        throw new Error(`unknown option: ${arg}`)
    }
  }

  return args
}

function readJSON(filePath) {
  const fullPath = path.isAbsolute(filePath) ? filePath : path.join(repoRoot, filePath)
  try {
    return JSON.parse(fs.readFileSync(fullPath, 'utf8'))
  } catch (err) {
    throw new Error(`failed to read JSON ${filePath}: ${err.message}`)
  }
}

function norm(value) {
  if (value === null || value === undefined) return ''
  return String(value).trim()
}

function lower(value) {
  return norm(value).toLowerCase()
}

function asArray(value) {
  return Array.isArray(value) ? value : []
}

function stableString(value) {
  if (Array.isArray(value)) {
    return `[${value.map(stableString).join(',')}]`
  }
  if (value && typeof value === 'object') {
    return `{${Object.keys(value).sort().map((key) => `${JSON.stringify(key)}:${stableString(value[key])}`).join(',')}}`
  }
  return JSON.stringify(value)
}

function keyBy(rows, keyFn) {
  const out = new Map()
  const duplicates = []
  for (const row of rows) {
    const key = keyFn(row)
    if (!key) continue
    if (out.has(key)) duplicates.push(key)
    out.set(key, row)
  }
  return { map: out, duplicates }
}

function compareField({ issues, warnings, area, key, field, sourceValue, targetValue, required = true }) {
  const source = norm(sourceValue)
  const target = norm(targetValue)
  if (source === target) return

  const issue = {
    severity: required ? 'error' : 'warning',
    area,
    key,
    field,
    source,
    target,
    message: `${area} ${key} field ${field} differs`,
  }
  if (required) issues.push(issue)
  else warnings.push(issue)
}

function compareObjectField({ issues, warnings, area, key, field, sourceValue, targetValue, required = true }) {
  const source = stableString(sourceValue || {})
  const target = stableString(targetValue || {})
  if (source === target) return
  const issue = {
    severity: required ? 'error' : 'warning',
    area,
    key,
    field,
    source,
    target,
    message: `${area} ${key} object field ${field} differs`,
  }
  if (required) issues.push(issue)
  else warnings.push(issue)
}

function compareCollection({ sourceRows, targetRows, area, keyFn, compare, allowNewer, issues, warnings }) {
  const source = keyBy(sourceRows, keyFn)
  const target = keyBy(targetRows, keyFn)

  for (const duplicate of source.duplicates) {
    issues.push({ severity: 'error', area, key: duplicate, message: `${area} has duplicate key in source manifest` })
  }
  for (const duplicate of target.duplicates) {
    issues.push({ severity: 'error', area, key: duplicate, message: `${area} has duplicate key in target manifest` })
  }

  for (const [key, sourceRow] of source.map.entries()) {
    const targetRow = target.map.get(key)
    if (!targetRow) {
      issues.push({ severity: 'error', area, key, message: `${area} missing in target manifest` })
      continue
    }
    compare(sourceRow, targetRow, key)
  }

  if (!allowNewer) {
    for (const key of target.map.keys()) {
      if (!source.map.has(key)) {
        warnings.push({ severity: 'warning', area, key, message: `${area} exists only in target manifest` })
      }
    }
  }
}

function validateManifest(manifest, label, issues) {
  if (!manifest || typeof manifest !== 'object') {
    issues.push({ severity: 'error', area: label, message: `${label} manifest must be an object` })
    return
  }
  if (!manifest.tenant || typeof manifest.tenant !== 'object') {
    issues.push({ severity: 'error', area: label, message: `${label} manifest missing tenant object` })
  }
  for (const field of ['tenant_members', 'knowledge_bases', 'data_sources', 'connector_sync_states', 'documents', 'manual_knowledge_items', 'faq_entries', 'wiki_pages', 'permission_subject_memberships', 'permission_policies', 'template_enablements', 'generated_agents', 'sample_questions', 'answer_feedback_records', 'no_answer_records', 'commercial_audit_logs']) {
    if (manifest[field] !== undefined && !Array.isArray(manifest[field])) {
      issues.push({ severity: 'error', area: label, field, message: `${label}.${field} must be an array` })
    }
  }
}

function compareManifests(source, target, options) {
  const issues = []
  const warnings = []

  validateManifest(source, 'source', issues)
  validateManifest(target, 'target', issues)
  if (issues.length > 0) return { ok: false, issues, warnings, summary: {} }

  compareField({
    issues,
    warnings,
    area: 'tenant',
    key: norm(source.tenant?.slug || source.tenant?.id || 'tenant'),
    field: 'slug',
    sourceValue: source.tenant?.slug,
    targetValue: target.tenant?.slug,
  })
  compareField({
    issues,
    warnings,
    area: 'tenant',
    key: norm(source.tenant?.slug || source.tenant?.id || 'tenant'),
    field: 'name',
    sourceValue: source.tenant?.name,
    targetValue: target.tenant?.name,
  })
  compareField({
    issues,
    warnings,
    area: 'subscription',
    key: norm(source.tenant?.slug || source.tenant?.id || 'tenant'),
    field: 'plan_code',
    sourceValue: source.subscription?.plan_code,
    targetValue: target.subscription?.plan_code,
  })
  compareObjectField({
    issues,
    warnings,
    area: 'subscription',
    key: norm(source.tenant?.slug || source.tenant?.id || 'tenant'),
    field: 'quota_json',
    sourceValue: source.subscription?.quota_json,
    targetValue: target.subscription?.quota_json,
    required: false,
  })

  compareCollection({
    sourceRows: asArray(source.tenant_members),
    targetRows: asArray(target.tenant_members),
    area: 'tenant_members',
    keyFn: (member) => norm(member.user_id || member.email),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      compareField({ issues, warnings, area: 'tenant_members', key, field: 'user_id', sourceValue: a.user_id, targetValue: b.user_id })
      compareField({ issues, warnings, area: 'tenant_members', key, field: 'email', sourceValue: lower(a.email), targetValue: lower(b.email) })
      compareField({ issues, warnings, area: 'tenant_members', key, field: 'role', sourceValue: lower(a.role), targetValue: lower(b.role) })
      compareField({ issues, warnings, area: 'tenant_members', key, field: 'status', sourceValue: lower(a.status || 'active'), targetValue: lower(b.status || 'active') })
      compareField({ issues, warnings, area: 'tenant_members', key, field: 'name', sourceValue: a.name, targetValue: b.name, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.knowledge_bases),
    targetRows: asArray(target.knowledge_bases),
    area: 'knowledge_bases',
    keyFn: (kb) => norm(kb.id || kb.external_id || kb.name),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['name', 'type', 'description']) {
        compareField({ issues, warnings, area: 'knowledge_bases', key, field, sourceValue: a[field], targetValue: b[field] })
      }
      compareField({ issues, warnings, area: 'knowledge_bases', key, field: 'vector_store_id', sourceValue: a.vector_store_id, targetValue: b.vector_store_id, required: false })
      compareObjectField({ issues, warnings, area: 'knowledge_bases', key, field: 'chunking_config', sourceValue: a.chunking_config, targetValue: b.chunking_config, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.data_sources),
    targetRows: asArray(target.data_sources),
    area: 'data_sources',
    keyFn: (ds) => norm(ds.id || `${ds.knowledge_base_id}:${ds.type}:${ds.name}`),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['knowledge_base_id', 'name', 'type', 'sync_mode', 'status', 'scope_fingerprint', 'credentials_configured']) {
        compareField({ issues, warnings, area: 'data_sources', key, field, sourceValue: a[field], targetValue: b[field] })
      }
      compareField({ issues, warnings, area: 'data_sources', key, field: 'sync_schedule', sourceValue: a.sync_schedule, targetValue: b.sync_schedule, required: false })
      compareObjectField({ issues, warnings, area: 'data_sources', key, field: 'config_public', sourceValue: a.config_public, targetValue: b.config_public, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.connector_sync_states),
    targetRows: asArray(target.connector_sync_states),
    area: 'connector_sync_states',
    keyFn: (state) => norm(state.data_source_id),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['data_source_id', 'last_sync_status', 'cursor_fingerprint', 'latest_log_status', 'latest_log_retryable', 'total_items_synced']) {
        compareField({ issues, warnings, area: 'connector_sync_states', key, field, sourceValue: a[field], targetValue: b[field] })
      }
      compareObjectField({ issues, warnings, area: 'connector_sync_states', key, field: 'latest_failure', sourceValue: a.latest_failure, targetValue: b.latest_failure })
      compareField({ issues, warnings, area: 'connector_sync_states', key, field: 'last_success_at', sourceValue: a.last_success_at, targetValue: b.last_success_at, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.documents),
    targetRows: asArray(target.documents),
    area: 'documents',
    keyFn: (doc) => norm(doc.id || `${doc.knowledge_base_id}:${doc.title}`),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['knowledge_base_id', 'title', 'source_type', 'checksum', 'parse_status']) {
        compareField({ issues, warnings, area: 'documents', key, field, sourceValue: a[field], targetValue: b[field] })
      }
      compareField({ issues, warnings, area: 'documents', key, field: 'storage_provider', sourceValue: a.storage_provider, targetValue: b.storage_provider, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.manual_knowledge_items),
    targetRows: asArray(target.manual_knowledge_items),
    area: 'manual_knowledge_items',
    keyFn: (item) => norm(item.id || `${item.knowledge_base_id}:${item.title}`),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['knowledge_base_id', 'title', 'content_fingerprint', 'parse_status']) {
        compareField({ issues, warnings, area: 'manual_knowledge_items', key, field, sourceValue: a[field], targetValue: b[field] })
      }
      compareField({ issues, warnings, area: 'manual_knowledge_items', key, field: 'tag_fingerprint', sourceValue: a.tag_fingerprint, targetValue: b.tag_fingerprint, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.faq_entries),
    targetRows: asArray(target.faq_entries),
    area: 'faq_entries',
    keyFn: (entry) => norm(entry.id || `${entry.knowledge_base_id}:${entry.standard_question}`),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['knowledge_base_id', 'standard_question', 'answer_fingerprint', 'enabled', 'recommended']) {
        compareField({ issues, warnings, area: 'faq_entries', key, field, sourceValue: a[field], targetValue: b[field] })
      }
      compareField({ issues, warnings, area: 'faq_entries', key, field: 'similar_question_fingerprint', sourceValue: a.similar_question_fingerprint, targetValue: b.similar_question_fingerprint, required: false })
      compareField({ issues, warnings, area: 'faq_entries', key, field: 'tag_fingerprint', sourceValue: a.tag_fingerprint, targetValue: b.tag_fingerprint, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.wiki_pages),
    targetRows: asArray(target.wiki_pages),
    area: 'wiki_pages',
    keyFn: (page) => norm(page.id || `${page.knowledge_base_id}:${page.slug}`),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['knowledge_base_id', 'slug', 'title', 'page_type', 'status', 'content_fingerprint']) {
        compareField({ issues, warnings, area: 'wiki_pages', key, field, sourceValue: a[field], targetValue: b[field] })
      }
      compareField({ issues, warnings, area: 'wiki_pages', key, field: 'source_ref_fingerprint', sourceValue: a.source_ref_fingerprint, targetValue: b.source_ref_fingerprint, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.permission_subject_memberships),
    targetRows: asArray(target.permission_subject_memberships),
    area: 'permission_subject_memberships',
    keyFn: (m) => [
      norm(m.user_id),
      lower(m.subject_type),
      norm(m.subject_id),
    ].join(':'),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['user_id', 'subject_type', 'subject_id']) {
        compareField({
          issues,
          warnings,
          area: 'permission_subject_memberships',
          key,
          field,
          sourceValue: field === 'subject_type' ? lower(a[field]) : a[field],
          targetValue: field === 'subject_type' ? lower(b[field]) : b[field],
        })
      }
    },
  })

  compareCollection({
    sourceRows: asArray(source.permission_policies),
    targetRows: asArray(target.permission_policies),
    area: 'permission_policies',
    keyFn: (p) => [
      lower(p.subject_type),
      norm(p.subject_id),
      lower(p.resource_type),
      norm(p.resource_id),
      lower(p.permission),
      lower(p.effect || 'allow'),
    ].join(':'),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['subject_type', 'subject_id', 'resource_type', 'resource_id', 'permission', 'effect']) {
        compareField({ issues, warnings, area: 'permission_policies', key, field, sourceValue: lower(a[field]), targetValue: lower(b[field]) })
      }
    },
  })

  compareCollection({
    sourceRows: asArray(source.template_enablements),
    targetRows: asArray(target.template_enablements),
    area: 'template_enablements',
    keyFn: (t) => `${norm(t.template_code)}:${norm(t.knowledge_base_id)}`,
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['template_code', 'knowledge_base_id', 'status']) {
        compareField({ issues, warnings, area: 'template_enablements', key, field, sourceValue: a[field], targetValue: b[field] })
      }
      compareField({ issues, warnings, area: 'template_enablements', key, field: 'agent_id', sourceValue: a.agent_id, targetValue: b.agent_id, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.generated_agents),
    targetRows: asArray(target.generated_agents),
    area: 'generated_agents',
    keyFn: (agent) => `${norm(agent.template_code)}:${norm(agent.knowledge_base_id)}`,
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['name', 'agent_mode', 'agent_type', 'template_code', 'knowledge_base_id', 'prompt_fingerprint', 'allowed_tools_fingerprint', 'suggested_prompt_fingerprint', 'runnable_by_viewer', 'status']) {
        compareField({ issues, warnings, area: 'generated_agents', key, field, sourceValue: a[field], targetValue: b[field] })
      }
      compareField({ issues, warnings, area: 'generated_agents', key, field: 'id', sourceValue: a.id, targetValue: b.id, required: false })
      compareField({ issues, warnings, area: 'generated_agents', key, field: 'created_by', sourceValue: a.created_by, targetValue: b.created_by, required: false })
      compareField({ issues, warnings, area: 'generated_agents', key, field: 'knowledge_base_fingerprint', sourceValue: a.knowledge_base_fingerprint, targetValue: b.knowledge_base_fingerprint, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.sample_questions),
    targetRows: asArray(target.sample_questions),
    area: 'sample_questions',
    keyFn: (q) => `${norm(q.knowledge_base_id)}:${norm(q.question)}`,
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      compareField({ issues, warnings, area: 'sample_questions', key, field: 'expected_citation_id', sourceValue: a.expected_citation_id, targetValue: b.expected_citation_id, required: false })
      compareField({ issues, warnings, area: 'sample_questions', key, field: 'last_result', sourceValue: a.last_result, targetValue: b.last_result, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.answer_feedback_records),
    targetRows: asArray(target.answer_feedback_records),
    area: 'answer_feedback_records',
    keyFn: (feedback) => [
      norm(feedback.session_id),
      norm(feedback.assistant_message_id),
      norm(feedback.tenant_user_id || feedback.user_id),
      norm(feedback.knowledge_base_id),
      lower(feedback.rating),
    ].join(':'),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['tenant_user_id', 'session_id', 'assistant_message_id', 'knowledge_base_id', 'rating', 'reason', 'comment_fingerprint', 'is_fallback']) {
        compareField({ issues, warnings, area: 'answer_feedback_records', key, field, sourceValue: a[field], targetValue: b[field] })
      }
      compareField({ issues, warnings, area: 'answer_feedback_records', key, field: 'id', sourceValue: a.id, targetValue: b.id, required: false })
      compareField({ issues, warnings, area: 'answer_feedback_records', key, field: 'created_at', sourceValue: a.created_at, targetValue: b.created_at, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.no_answer_records),
    targetRows: asArray(target.no_answer_records),
    area: 'no_answer_records',
    keyFn: (record) => [
      norm(record.session_id),
      norm(record.assistant_message_id),
      norm(record.tenant_user_id || record.user_id),
      norm(record.knowledge_base_id),
      norm(record.question_fingerprint),
    ].join(':'),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['tenant_user_id', 'session_id', 'assistant_message_id', 'knowledge_base_id', 'question_fingerprint', 'fallback_reason', 'status']) {
        compareField({ issues, warnings, area: 'no_answer_records', key, field, sourceValue: a[field], targetValue: b[field] })
      }
      compareField({ issues, warnings, area: 'no_answer_records', key, field: 'id', sourceValue: a.id, targetValue: b.id, required: false })
      compareField({ issues, warnings, area: 'no_answer_records', key, field: 'created_at', sourceValue: a.created_at, targetValue: b.created_at, required: false })
    },
  })

  compareCollection({
    sourceRows: asArray(source.commercial_audit_logs),
    targetRows: asArray(target.commercial_audit_logs),
    area: 'commercial_audit_logs',
    keyFn: (log) => [
      log.occurred_at || log.created_at,
      log.action,
      log.actor_id,
      log.target_type,
      log.target_id,
      log.knowledge_base_id,
    ].map(norm).join(':'),
    allowNewer: options.allowNewer,
    issues,
    warnings,
    compare: (a, b, key) => {
      for (const field of ['action', 'outcome', 'actor_id', 'target_type', 'target_id', 'knowledge_base_id']) {
        compareField({ issues, warnings, area: 'commercial_audit_logs', key, field, sourceValue: a[field], targetValue: b[field] })
      }
      compareField({
        issues,
        warnings,
        area: 'commercial_audit_logs',
        key,
        field: 'occurred_at',
        sourceValue: a.occurred_at || a.created_at,
        targetValue: b.occurred_at || b.created_at,
        required: false,
      })
    },
  })

  const sourceMetrics = source.ops_metrics || {}
  const targetMetrics = target.ops_metrics || {}
  for (const field of ['no_answer_count', 'answer_feedback_count', 'unhelpful_feedback_count', 'enabled_agent_template_count']) {
    compareField({
      issues,
      warnings,
      area: 'ops_metrics',
      key: field,
      field,
      sourceValue: sourceMetrics[field],
      targetValue: targetMetrics[field],
      required: false,
    })
  }

  return {
    ok: issues.length === 0,
    issues,
    warnings,
    summary: {
      tenant_members: asArray(source.tenant_members).length,
      knowledge_bases: asArray(source.knowledge_bases).length,
      data_sources: asArray(source.data_sources).length,
      connector_sync_states: asArray(source.connector_sync_states).length,
      documents: asArray(source.documents).length,
      manual_knowledge_items: asArray(source.manual_knowledge_items).length,
      faq_entries: asArray(source.faq_entries).length,
      wiki_pages: asArray(source.wiki_pages).length,
      permission_subject_memberships: asArray(source.permission_subject_memberships).length,
      permission_policies: asArray(source.permission_policies).length,
      template_enablements: asArray(source.template_enablements).length,
      generated_agents: asArray(source.generated_agents).length,
      sample_questions: asArray(source.sample_questions).length,
      answer_feedback_records: asArray(source.answer_feedback_records).length,
      no_answer_records: asArray(source.no_answer_records).length,
      commercial_audit_logs: asArray(source.commercial_audit_logs).length,
    },
  }
}

function printHuman(result) {
  console.log('')
  console.log('LexCog V2 migration dry-run')
  console.log('========================================')
  for (const [key, value] of Object.entries(result.summary)) {
    console.log(`${key}: ${value}`)
  }
  console.log(`errors: ${result.issues.length}`)
  console.log(`warnings: ${result.warnings.length}`)
  console.log('')

  for (const issue of result.issues) {
    console.log(`[FAIL] ${issue.message}`)
    if (issue.field) console.log(`       field=${issue.field} source=${issue.source} target=${issue.target}`)
  }
  for (const warning of result.warnings) {
    console.log(`[WARN] ${warning.message}`)
    if (warning.field) console.log(`       field=${warning.field} source=${warning.source} target=${warning.target}`)
  }
  if (result.ok) {
    console.log('[PASS] Migration manifest dry-run passed')
  } else {
    console.log('[FAIL] Migration manifest dry-run failed')
  }
}

try {
  const args = parseArgs(process.argv.slice(2))
  if (args.help) {
    usage()
    process.exit(0)
  }
  if (!args.source || !args.target) {
    usage()
    process.exit(2)
  }

  const source = readJSON(args.source)
  const target = readJSON(args.target)
  const result = compareManifests(source, target, args)

  if (args.json) {
    console.log(JSON.stringify(result, null, 2))
  } else {
    printHuman(result)
  }
  process.exit(result.ok ? 0 : 1)
} catch (err) {
  console.error(`[ERROR] ${err.message}`)
  process.exit(2)
}
