import {
  LEGACY_STORAGE_KEYS,
  STORAGE_KEYS,
  removeSessionStorage,
  removeStorage,
} from '../utils/storageKeys.ts'

export function clearSessionScopedStorage(): void {
  removeStorage(STORAGE_KEYS.knowledgeBases, [LEGACY_STORAGE_KEYS.knowledgeBases])
  removeStorage(STORAGE_KEYS.currentKb, [LEGACY_STORAGE_KEYS.currentKb])
  removeStorage(STORAGE_KEYS.selectedTenantId, [LEGACY_STORAGE_KEYS.selectedTenantId])
  removeStorage(STORAGE_KEYS.selectedTenantName, [LEGACY_STORAGE_KEYS.selectedTenantName])
  removeStorage(STORAGE_KEYS.memberships, [LEGACY_STORAGE_KEYS.memberships])
  removeStorage(STORAGE_KEYS.liteMode, [LEGACY_STORAGE_KEYS.liteMode])
  removeStorage(STORAGE_KEYS.lastChatModelId, [LEGACY_STORAGE_KEYS.lastChatModelId])
  removeStorage(STORAGE_KEYS.pendingTenantSwitchToast, [LEGACY_STORAGE_KEYS.pendingTenantSwitchToast])
  removeSessionStorage(STORAGE_KEYS.liteLastPath, [LEGACY_STORAGE_KEYS.liteLastPath])
}
