import assert from 'node:assert/strict'
import test from 'node:test'

import { canRetrySyncLog } from './DataSourceSyncLogsViewModel.ts'

test('allows retry only for admins on failed or partial sync logs', () => {
  assert.equal(canRetrySyncLog({ status: 'failed' }, true), true)
  assert.equal(canRetrySyncLog({ status: 'partial' }, true), true)
  assert.equal(canRetrySyncLog({ status: 'success' }, true), false)
  assert.equal(canRetrySyncLog({ status: 'running' }, true), false)
  assert.equal(canRetrySyncLog({ status: 'canceled' }, true), false)
})

test('keeps sync log retry hidden for read-only users', () => {
  assert.equal(canRetrySyncLog({ status: 'failed' }, false), false)
  assert.equal(canRetrySyncLog({ status: 'partial' }, false), false)
  assert.equal(canRetrySyncLog({ status: 'failed' }, undefined), false)
})
