#!/usr/bin/env node
import fs from 'node:fs'
import path from 'node:path'
import process from 'node:process'
import { fileURLToPath } from 'node:url'

const scriptDir = path.dirname(fileURLToPath(import.meta.url))
const repoRoot = path.resolve(scriptDir, '..')

const blockedTerms = [
  'WeKnora',
  '开源',
  '二开',
  '二次开发',
  'fork',
  '社区版',
]

const scanRoots = [
  'frontend/index.html',
  'frontend/src/views/public',
  'frontend/src/views/auth',
  'frontend/src/router',
  'frontend/src/i18n/locales',
  'frontend/src/components/menu.vue',
  'frontend/src/stores/menu.ts',
  'prd/LexCog-企业文档知识与推理智能体系统解决方案.md',
]

const allowedInternalDocs = [
  'prd/LexCog-V1开发启动包.md',
  'prd/LexCog-企业文档知识与推理智能体系统PRD.md',
]

const textExtensions = new Set([
  '.vue',
  '.ts',
  '.js',
  '.json',
  '.md',
])

function toRepoPath(filePath) {
  return path.relative(repoRoot, filePath).replaceAll(path.sep, '/')
}

function walk(entry) {
  const fullPath = path.join(repoRoot, entry)
  if (!fs.existsSync(fullPath)) {
    throw new Error(`scan path does not exist: ${entry}`)
  }

  const stat = fs.statSync(fullPath)
  if (stat.isFile()) return [fullPath]
  if (!stat.isDirectory()) return []

  const files = []
  for (const child of fs.readdirSync(fullPath)) {
    files.push(...walk(path.join(entry, child)))
  }
  return files
}

const scannedFiles = scanRoots
  .flatMap(walk)
  .filter((filePath) => textExtensions.has(path.extname(filePath)))
  .filter((filePath) => !allowedInternalDocs.includes(toRepoPath(filePath)))

const findings = []
for (const filePath of scannedFiles) {
  const text = fs.readFileSync(filePath, 'utf8')
  const lines = text.split(/\r?\n/)
  lines.forEach((line, index) => {
    for (const term of blockedTerms) {
      if (line.includes(term)) {
        findings.push({
          file: toRepoPath(filePath),
          line: index + 1,
          term,
          text: line.trim(),
        })
      }
    }
  })
}

if (findings.length > 0) {
  console.error('LexCog public wording scan failed.')
  console.error(`Blocked terms: ${blockedTerms.join(', ')}`)
  console.error('Internal PRD files intentionally allowed outside this scan:')
  for (const doc of allowedInternalDocs) {
    console.error(`  - ${doc}`)
  }
  for (const finding of findings) {
    console.error(`${finding.file}:${finding.line} [${finding.term}] ${finding.text}`)
  }
  process.exit(1)
}

console.log(`LexCog public wording scan passed (${scannedFiles.length} files).`)
