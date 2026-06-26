import assert from 'node:assert/strict'
import test from 'node:test'

import { buildLexOpsRouteQuery, isLexOpsRouteQueryEqual, resolveLexOpsRouteState } from './lexOpsRouteState.ts'

test('resolves lex ops route state from query', () => {
  assert.deepEqual(resolveLexOpsRouteState({}), { tab: 'overview', tenantId: null })
  assert.deepEqual(resolveLexOpsRouteState({ tenant_id: '42' }), { tab: 'workspace', tenantId: 42 })
  assert.deepEqual(resolveLexOpsRouteState({ tab: 'audit', tenant_id: '42' }), { tab: 'audit', tenantId: 42 })
  assert.deepEqual(resolveLexOpsRouteState({ tab: 'usage', tenant_id: '42' }), { tab: 'usage', tenantId: 42 })
  assert.deepEqual(resolveLexOpsRouteState({ tab: 'modelGateway', tenant_id: '42' }), { tab: 'modelGateway', tenantId: 42 })
  assert.deepEqual(resolveLexOpsRouteState({ tab: 'invalid' }), { tab: 'overview', tenantId: null })
})

test('builds compact lex ops route queries', () => {
  assert.deepEqual(buildLexOpsRouteQuery('overview', null), { tab: 'overview' })
  assert.deepEqual(buildLexOpsRouteQuery('overview', 42), { tenant_id: '42', tab: 'overview' })
  assert.deepEqual(buildLexOpsRouteQuery('workspace', 42), { tenant_id: '42' })
  assert.deepEqual(buildLexOpsRouteQuery('workspace', null), { tab: 'workspace' })
  assert.deepEqual(buildLexOpsRouteQuery('usage', 42), { tenant_id: '42', tab: 'usage' })
  assert.deepEqual(buildLexOpsRouteQuery('modelGateway', 42), { tenant_id: '42', tab: 'modelGateway' })
  assert.deepEqual(buildLexOpsRouteQuery('audit', 42), { tenant_id: '42', tab: 'audit' })
  assert.equal(isLexOpsRouteQueryEqual({ tenant_id: '42' }, 'workspace', 42), true)
  assert.equal(isLexOpsRouteQueryEqual({ tab: 'workspace' }, 'workspace', null), true)
  assert.equal(isLexOpsRouteQueryEqual({ tenant_id: '42', tab: 'audit' }, 'audit', 42), true)
  assert.equal(isLexOpsRouteQueryEqual({ tenant_id: '42', tab: 'modelGateway' }, 'modelGateway', 42), true)
  assert.equal(isLexOpsRouteQueryEqual({ tenant_id: '42', tab: 'usage' }, 'audit', 42), false)
})
