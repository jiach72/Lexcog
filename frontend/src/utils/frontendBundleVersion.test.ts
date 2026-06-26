import assert from 'node:assert/strict'
import test from 'node:test'

import {
  detectFrontendEntryAsset,
  normalizeFrontendBuildId,
  shouldReloadForFrontendEntry,
} from './frontendBundleVersion.ts'

test('accepts only hashed Vite entry assets as frontend build ids', () => {
  assert.equal(normalizeFrontendBuildId('/assets/index-new.js'), '/assets/index-new.js')
  assert.equal(normalizeFrontendBuildId('/assets/vendor.js'), '')
  assert.equal(normalizeFrontendBuildId('/config.js'), '')
  assert.equal(normalizeFrontendBuildId('unknown'), '')
  assert.equal(normalizeFrontendBuildId(undefined), '')
})

test('reloads only when the running entry differs from the expected entry', () => {
  assert.equal(shouldReloadForFrontendEntry('/assets/index-old.js', '/assets/index-new.js'), true)
  assert.equal(shouldReloadForFrontendEntry('/assets/index-new.js', '/assets/index-new.js'), false)
  assert.equal(shouldReloadForFrontendEntry('', '/assets/index-new.js'), false)
  assert.equal(shouldReloadForFrontendEntry('/assets/index-old.js', ''), false)
})

test('detects Vite entry asset from resource URLs', () => {
  assert.equal(detectFrontendEntryAsset([
    'http://127.0.0.1/assets/vendor.js',
    'http://127.0.0.1/assets/index-BE7oqV6m.js',
  ], 'http://127.0.0.1'), '/assets/index-BE7oqV6m.js')
  assert.equal(detectFrontendEntryAsset([
    '/assets/KnowledgeBase-DZ1mEAc4.js',
    'not a url',
  ], 'http://127.0.0.1'), '')
})
