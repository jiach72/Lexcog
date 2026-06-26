import assert from 'node:assert/strict'
import test from 'node:test'

import { LEGACY_STORAGE_KEYS, STORAGE_KEYS } from './storageKeys.ts'
import {
  clearSelectedTenantHeaderState,
  readValidSelectedTenantHeader,
  shouldAttachSelectedTenantHeader,
} from './tenantHeader.ts'

class MemoryStorage {
  private values = new Map<string, string>()

  getItem(key: string): string | null {
    return this.values.has(key) ? this.values.get(key)! : null
  }

  setItem(key: string, value: string): void {
    this.values.set(key, value)
  }

  removeItem(key: string): void {
    this.values.delete(key)
  }
}

function token(payload: Record<string, unknown>): string {
  const encoded = Buffer.from(JSON.stringify(payload), 'utf8')
    .toString('base64url')
  return `header.${encoded}.sig`
}

test('does not carry a stale Lite tenant header into a different admin login', () => {
  assert.equal(shouldAttachSelectedTenantHeader({
    token: token({ user_id: 'admin-user', tenant_id: 10000 }),
    selectedTenantId: '10003',
    userJson: JSON.stringify({
      id: 'admin-user',
      tenant_id: '10000',
      is_system_admin: true,
      can_access_all_tenants: false,
    }),
    membershipsJson: JSON.stringify([{ tenant_id: 10000, role: 'owner' }]),
  }), false)
})

test('allows the token home tenant without requiring stored membership', () => {
  assert.equal(shouldAttachSelectedTenantHeader({
    token: token({ user_id: 'admin-user', tenant_id: 10000 }),
    selectedTenantId: '10000',
    userJson: JSON.stringify({ id: 'admin-user', tenant_id: '10000' }),
    membershipsJson: '[]',
  }), true)
})

test('allows a selected tenant that belongs to the current token user membership', () => {
  assert.equal(shouldAttachSelectedTenantHeader({
    token: token({ user_id: 'user-a', tenant_id: 10000 }),
    selectedTenantId: '10003',
    userJson: JSON.stringify({ id: 'user-a', tenant_id: '10000' }),
    membershipsJson: JSON.stringify([{ tenant_id: 10003, role: 'admin' }]),
  }), true)
})

test('rejects selected tenant when stored user belongs to an old login session', () => {
  assert.equal(shouldAttachSelectedTenantHeader({
    token: token({ user_id: 'new-user', tenant_id: 10000 }),
    selectedTenantId: '10003',
    userJson: JSON.stringify({ id: 'old-user', tenant_id: '10003' }),
    membershipsJson: JSON.stringify([{ tenant_id: 10003, role: 'owner' }]),
  }), false)
})

test('readValidSelectedTenantHeader clears stale tenant left by a previous account', () => {
  const local = new MemoryStorage()
  Object.defineProperty(globalThis, 'localStorage', { value: local, configurable: true })
  local.setItem(STORAGE_KEYS.token, token({ user_id: 'admin-user', tenant_id: 10000 }))
  local.setItem(STORAGE_KEYS.selectedTenantId, '10003')
  local.setItem(STORAGE_KEYS.selectedTenantName, 'stale-lite')
  local.setItem(STORAGE_KEYS.user, JSON.stringify({
    id: 'admin-user',
    tenant_id: '10000',
    can_access_all_tenants: false,
  }))
  local.setItem(STORAGE_KEYS.memberships, JSON.stringify([{ tenant_id: 10000, role: 'owner' }]))

  assert.equal(readValidSelectedTenantHeader(), null)
  assert.equal(local.getItem(STORAGE_KEYS.selectedTenantId), null)
  assert.equal(local.getItem(STORAGE_KEYS.selectedTenantName), null)
  assert.equal(local.getItem(LEGACY_STORAGE_KEYS.selectedTenantId), null)
})

test('readValidSelectedTenantHeader keeps a legitimate selected tenant', () => {
  const local = new MemoryStorage()
  Object.defineProperty(globalThis, 'localStorage', { value: local, configurable: true })
  local.setItem(STORAGE_KEYS.token, token({ user_id: 'user-a', tenant_id: 10000 }))
  local.setItem(STORAGE_KEYS.selectedTenantId, '10003')
  local.setItem(STORAGE_KEYS.selectedTenantName, 'team-space')
  local.setItem(STORAGE_KEYS.user, JSON.stringify({
    id: 'user-a',
    tenant_id: '10000',
    can_access_all_tenants: false,
  }))
  local.setItem(STORAGE_KEYS.memberships, JSON.stringify([{ tenant_id: 10003, role: 'admin' }]))

  assert.equal(readValidSelectedTenantHeader(), '10003')
  assert.equal(local.getItem(STORAGE_KEYS.selectedTenantId), '10003')
})

test('clearSelectedTenantHeaderState removes current and legacy tenant selection', () => {
  const local = new MemoryStorage()
  Object.defineProperty(globalThis, 'localStorage', { value: local, configurable: true })
  local.setItem(STORAGE_KEYS.selectedTenantId, '10003')
  local.setItem(STORAGE_KEYS.selectedTenantName, 'stale-lite')
  local.setItem(LEGACY_STORAGE_KEYS.selectedTenantId, '10003')
  local.setItem(LEGACY_STORAGE_KEYS.selectedTenantName, 'stale-lite')

  clearSelectedTenantHeaderState()

  assert.equal(local.getItem(STORAGE_KEYS.selectedTenantId), null)
  assert.equal(local.getItem(STORAGE_KEYS.selectedTenantName), null)
  assert.equal(local.getItem(LEGACY_STORAGE_KEYS.selectedTenantId), null)
  assert.equal(local.getItem(LEGACY_STORAGE_KEYS.selectedTenantName), null)
})
