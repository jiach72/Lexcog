#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'
import { spawnSync } from 'node:child_process'

const repoRoot = process.cwd()
const defaultReportPath = 'output/lex-v2-acceptance-summary.json'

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

function truncateOutput(value) {
  const text = String(value || '').trim()
  if (text.length <= 4000) return text
  return `${text.slice(0, 3800)}\n...<truncated>`
}

function runCommand(name, command, args, options = {}) {
  const cwd = options.cwd ? normalizePath(options.cwd) : repoRoot
  const executable =
    process.platform === 'win32' && ['npm', 'pnpm', 'yarn'].includes(command)
      ? `${command}.cmd`
      : command
  const result = spawnSync(executable, args, {
    cwd,
    encoding: 'utf8',
    shell: false,
  })
  const exitCode = typeof result.status === 'number' ? result.status : 1
  return {
    name,
    command: [command === process.execPath ? 'node' : command, ...args].join(' '),
    cwd: toRelativePath(cwd) || '.',
    status: exitCode === 0 ? 'pass' : 'fail',
    exit_code: exitCode,
    stdout: truncateOutput(result.stdout),
    stderr: truncateOutput(result.stderr || result.error?.message || ''),
  }
}

function runCommandGroup(name, steps) {
  const runs = []
  for (const step of steps) {
    const run = runCommand(`${name}:${step.label}`, step.command, step.args, { cwd: step.cwd })
    runs.push(run)
    if (run.status !== 'pass') break
  }
  return {
    name,
    command: runs.map((run) => run.command).join(' && '),
    cwd: [...new Set(runs.map((run) => run.cwd))].join(', '),
    status: runs.every((run) => run.status === 'pass') ? 'pass' : 'fail',
    exit_code: runs.every((run) => run.status === 'pass') ? 0 : 1,
    runs,
  }
}

const reportPath = normalizePath(argValue('--report', defaultReportPath))

const commands = [
  runCommand('preflight_fixture_check', process.execPath, [
    'scripts/lex-v2-preflight-fixture-check.mjs',
  ]),
  runCommand('migration_fixture_check', process.execPath, [
    'scripts/lex-v2-migration-fixture-check.mjs',
  ]),
  runCommand('connector_report_check', process.execPath, [
    'scripts/lex-v2-connector-report-check.mjs',
  ]),
  runCommand('ops_report_check', process.execPath, ['scripts/lex-v2-ops-report-check.mjs']),
  runCommand('live_evidence_fixture_check', process.execPath, [
    'scripts/lex-v2-live-evidence-fixture-check.mjs',
  ]),
  runCommand('live_evidence_template_check', process.execPath, [
    'scripts/lex-v2-live-evidence-template-check.mjs',
  ]),
  runCommand('live_evidence_staging_pack_check', process.execPath, [
    'scripts/lex-v2-live-evidence-staging-pack-check.mjs',
  ]),
  runCommand('live_evidence_artifact_check', process.execPath, [
    'scripts/lex-v2-live-evidence-artifact-check.mjs',
  ]),
  runCommand('live_evidence_assemble_check', process.execPath, [
    'scripts/lex-v2-live-evidence-assemble-check.mjs',
  ]),
]

const focusedTests = [
  runCommandGroup('enterprise_permissions_go_tests', [
    {
      label: 'service_enterprise',
      command: 'go',
      args: ['test', './internal/application/service', '-run', 'Enterprise', '-count=1'],
    },
    {
      label: 'service_policy_evaluator',
      command: 'go',
      args: [
        'test',
        './internal/application/service',
        '-run',
        'LexCommercialServiceEvaluatePermissionPolicy',
        '-count=1',
      ],
    },
    {
      label: 'repository_enterprise_permissions',
      command: 'go',
      args: ['test', './internal/application/repository', '-run', 'EnterprisePermission', '-count=1'],
    },
    {
      label: 'handler_permissions',
      command: 'go',
      args: ['test', './internal/handler', '-run', 'LexCommercialHandler_Permissions', '-count=1'],
    },
    {
      label: 'middleware_policy',
      command: 'go',
      args: ['test', './internal/middleware', '-run', 'Lex', '-count=1'],
    },
  ]),
  runCommandGroup('commercial_audit_go_tests', [
    {
      label: 'repository_audit_list',
      command: 'go',
      args: [
        'test',
        './internal/application/repository',
        '-run',
        'LexCommercialRepositoryListCommercialAudit',
        '-count=1',
      ],
    },
    {
      label: 'service_lex_audit',
      command: 'go',
      args: ['test', './internal/application/service', '-run', 'Lex', '-count=1'],
    },
    {
      label: 'handler_lex_audit',
      command: 'go',
      args: ['test', './internal/handler', '-run', 'Lex', '-count=1'],
    },
    {
      label: 'session_lex_audit',
      command: 'go',
      args: [
        'test',
        './internal/handler/session',
        '-run',
        'TestLogModelCalledWritesCommercialAudit',
        '-count=1',
      ],
    },
  ]),
  runCommandGroup('connector_productization_go_tests', [
    {
      label: 'webcrawler_connector',
      command: 'go',
      args: ['test', './internal/datasource/connector/webcrawler', '-count=1'],
    },
    {
      label: 'filesystem_connector',
      command: 'go',
      args: ['test', './internal/datasource/connector/filesystem', '-count=1'],
    },
    {
      label: 'datasource_service',
      command: 'go',
      args: ['test', './internal/application/service', '-run', 'DataSource', '-count=1'],
    },
    {
      label: 'datasource_handler',
      command: 'go',
      args: ['test', './internal/handler', '-run', 'DataSource', '-count=1'],
    },
  ]),
  runCommandGroup('template_and_ops_dashboard_go_tests', [
    {
      label: 'lex_service',
      command: 'go',
      args: ['test', './internal/application/service', '-run', 'Lex', '-count=1'],
    },
    {
      label: 'lex_repository',
      command: 'go',
      args: ['test', './internal/application/repository', '-run', 'LexCommercial', '-count=1'],
    },
    {
      label: 'template_handler',
      command: 'go',
      args: ['test', './internal/handler', '-run', 'LexCommercialHandler_AgentTemplates', '-count=1'],
    },
  ]),
  runCommand('frontend_v2_unit_tests', process.execPath, ['--test', '--test-reporter=spec'], {
    cwd: 'frontend',
  }),
]

const artifacts = {
  dedicated_cloud_preflight_fixture: {
    path: 'testdata/lex_v2_preflight/dedicated-cloud.env',
    required: true,
  },
  migration_source_manifest: {
    path: 'testdata/lex_v2_migration/source.json',
    required: true,
  },
  migration_target_ok_manifest: {
    path: 'testdata/lex_v2_migration/target-ok.json',
    required: true,
  },
  connector_report: {
    path: 'output/lex-v2-connector-check.json',
    required: true,
  },
  ops_dashboard_report: {
    path: 'output/playwright/lex-v2-ops-dashboard-report.json',
    required: true,
  },
  ops_dashboard_screenshot: {
    path: 'output/playwright/lex-v2-ops-dashboard.png',
    required: true,
  },
  live_connector_artifact_fixture: {
    path: 'output/live-evidence-artifact-fixture/connector-sync-and-retry.json',
    required: true,
  },
  live_ops_artifact_fixture: {
    path: 'output/live-evidence-artifact-fixture/ops-reconciliation.json',
    required: true,
  },
}

const remainingLiveGaps = [
  {
    id: 'customer_or_staging_live_preflight',
    status: 'missing-live-evidence',
    evidence_needed: 'Run strict dedicated-cloud preflight against customer or staging infrastructure.',
  },
  {
    id: 'real_tenant_migration_dry_run',
    status: 'missing-live-evidence',
    evidence_needed: 'Export source and target manifests for a real sample tenant and compare them.',
  },
  {
    id: 'real_connector_sync_and_retry',
    status: 'missing-live-evidence',
    evidence_needed: 'Sync real WebCrawler and filesystem sources, then verify failed or partial retry on site.',
  },
  {
    id: 'real_ops_dashboard_backend_reconciliation',
    status: 'missing-live-evidence',
    evidence_needed: 'Reconcile LexOpsDashboard figures and audit filters with real backend records.',
  },
  {
    id: 'full_cgo_docreader_platform_test_rerun',
    status: 'missing-live-evidence',
    evidence_needed:
      'Rerun full Go tests in an environment with CGO, a C compiler, DocReader, platform bindings, and stable DNS.',
  },
]

const allCommandsPassed = commands.every((entry) => entry.status === 'pass')
const allFocusedTestsPassed = focusedTests.every((entry) => entry.status === 'pass')
const allArtifactsPresent = Object.values(artifacts).every((artifact) =>
  fs.existsSync(normalizePath(artifact.path)),
)
const completedLocalGates = [...commands, ...focusedTests]
  .filter((entry) => entry.status === 'pass')
  .map((entry) => entry.name)
const localDevelopmentPassed = allCommandsPassed && allFocusedTestsPassed && allArtifactsPresent

const report = {
  scope: 'local-v2-acceptance',
  generated_at: new Date().toISOString(),
  status: localDevelopmentPassed ? 'local-pass-needs-live-evidence' : 'local-failed',
  development_phase: {
    status: localDevelopmentPassed ? 'local-development-pass' : 'local-development-failed',
    blocks_current_development: !localDevelopmentPassed,
    completed_local_gates: completedLocalGates,
    evidence_level:
      'local fixtures, generated reports, browser report artifact, checker self-tests, focused Go tests, and frontend unit tests',
    next_development_action:
      localDevelopmentPassed
        ? 'continue product development or review remaining local gaps without waiting for live evidence'
        : 'fix failing local gates before using this summary as development-stage evidence',
  },
  final_acceptance: {
    status: 'pending-live-evidence',
    blocks_goal_completion: true,
    live_evidence_required_path: 'output/lex-v2-live-evidence.json',
    required_gate_command:
      'node scripts/lex-v2-live-evidence-check.mjs --evidence output/lex-v2-live-evidence.json',
    note:
      'live evidence is not required to keep development moving, but it is required before final V2 completion',
  },
  commands,
  focused_tests: focusedTests,
  artifacts,
  remaining_live_gaps: remainingLiveGaps,
}

fs.mkdirSync(path.dirname(reportPath), { recursive: true })
fs.writeFileSync(reportPath, `${JSON.stringify(report, null, 2)}\n`, 'utf8')

if (report.status !== 'local-pass-needs-live-evidence') {
  console.error(`[FAIL] LexCog V2 local acceptance summary wrote ${toRelativePath(reportPath)}`)
  process.exit(1)
}

console.log(`[PASS] LexCog V2 local acceptance summary wrote ${toRelativePath(reportPath)}`)
