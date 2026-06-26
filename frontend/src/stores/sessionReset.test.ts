import assert from 'node:assert/strict'
import test from 'node:test'

import { LEGACY_STORAGE_KEYS, STORAGE_KEYS } from '../utils/storageKeys.ts'
import { clearSessionScopedStorage } from './sessionReset.ts'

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

  clear(): void {
    this.values.clear()
  }
}

test('clears tenant-scoped state that can leak across login sessions', () => {
  const local = new MemoryStorage()
  const session = new MemoryStorage()
  Object.defineProperty(globalThis, 'localStorage', { value: local, configurable: true })
  Object.defineProperty(globalThis, 'sessionStorage', { value: session, configurable: true })

  const localKeys = [
    STORAGE_KEYS.knowledgeBases,
    STORAGE_KEYS.currentKb,
    STORAGE_KEYS.selectedTenantId,
    STORAGE_KEYS.selectedTenantName,
    STORAGE_KEYS.memberships,
    STORAGE_KEYS.liteMode,
    STORAGE_KEYS.lastChatModelId,
    STORAGE_KEYS.pendingTenantSwitchToast,
    LEGACY_STORAGE_KEYS.knowledgeBases,
    LEGACY_STORAGE_KEYS.currentKb,
    LEGACY_STORAGE_KEYS.selectedTenantId,
    LEGACY_STORAGE_KEYS.selectedTenantName,
    LEGACY_STORAGE_KEYS.memberships,
    LEGACY_STORAGE_KEYS.liteMode,
    LEGACY_STORAGE_KEYS.lastChatModelId,
    LEGACY_STORAGE_KEYS.pendingTenantSwitchToast,
  ]
  for (const key of localKeys) {
    local.setItem(key, 'stale')
  }
  session.setItem(STORAGE_KEYS.liteLastPath, '/platform/knowledge-bases/stale')
  session.setItem(LEGACY_STORAGE_KEYS.liteLastPath, '/platform/knowledge-bases/stale')

  clearSessionScopedStorage()

  for (const key of localKeys) {
    assert.equal(local.getItem(key), null, key)
  }
  assert.equal(session.getItem(STORAGE_KEYS.liteLastPath), null)
  assert.equal(session.getItem(LEGACY_STORAGE_KEYS.liteLastPath), null)
})
