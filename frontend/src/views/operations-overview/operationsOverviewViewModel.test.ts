import assert from 'node:assert/strict'
import test from 'node:test'

import {
  canAccessLexOps,
  canAccessOperationsOverview,
  getOperationsOverviewCapabilities,
  getOperationsSettingsSections,
} from './operationsOverviewViewModel.ts'

test('allows Admin and SystemAdmin into the operations overview while hiding it from lower roles', () => {
  assert.equal(canAccessOperationsOverview({ currentTenantRole: 'viewer' }), false)
  assert.equal(canAccessOperationsOverview({ currentTenantRole: 'contributor' }), false)
  assert.equal(canAccessOperationsOverview({ currentTenantRole: 'admin' }), true)
  assert.equal(canAccessOperationsOverview({ currentTenantRole: 'owner' }), true)
  assert.equal(canAccessOperationsOverview({ isSystemAdmin: true }), true)
  assert.equal(canAccessOperationsOverview({ canAccessAllTenants: true }), true)
})

test('keeps LexOps SystemAdmin-only even when a tenant Admin can see the overview', () => {
  assert.equal(canAccessLexOps({ currentTenantRole: 'admin' }), false)
  assert.equal(canAccessLexOps({ currentTenantRole: 'owner' }), false)
  assert.equal(canAccessLexOps({ canAccessAllTenants: true }), false)
  assert.equal(canAccessLexOps({ isSystemAdmin: true }), true)
})

test('marks SystemAdmin-only operations capabilities as gated for tenant admins', () => {
  const rows = getOperationsOverviewCapabilities({ currentTenantRole: 'admin' })
  const statusByKey = new Map(rows.map((row) => [row.key, row.status]))

  assert.equal(statusByKey.get('knowledgeOps'), 'locked')
  assert.equal(statusByKey.get('commercialAudit'), 'locked')
  assert.equal(statusByKey.get('scenarioTemplates'), 'locked')
  assert.equal(statusByKey.get('connectors'), 'ready')
  assert.equal(statusByKey.get('enterprisePermissions'), 'ready')
})

test('exposes all operations capabilities to SystemAdmin users', () => {
  const rows = getOperationsOverviewCapabilities({ isSystemAdmin: true, currentTenantRole: 'viewer' })
  assert.deepEqual([...new Set(rows.map((row) => row.status))], ['ready'])
})

test('lists Admin-visible settings sections and flags SystemAdmin-only sections', () => {
  const adminSections = getOperationsSettingsSections({ currentTenantRole: 'admin' })
  assert.deepEqual(adminSections.map((section) => section.key), [
    'commercial-audit',
    'enterprise-permissions',
    'scenario-templates',
  ])
  assert.deepEqual(adminSections.map((section) => section.status), ['locked', 'ready', 'locked'])

  const systemSections = getOperationsSettingsSections({ isSystemAdmin: true })
  assert.deepEqual(systemSections.map((section) => section.status), ['ready', 'ready', 'ready'])
})
