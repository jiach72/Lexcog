export interface TenantHeaderDecisionInput {
  token?: string | null
  selectedTenantId?: string | null
  userJson?: string | null
  membershipsJson?: string | null
}

import {
  LEGACY_STORAGE_KEYS,
  STORAGE_KEYS,
  readStorage,
  removeStorage,
} from './storageKeys.ts'

interface JwtPayload {
  user_id?: string
  tenant_id?: number | string
}

function parseJsonObject(raw?: string | null): Record<string, any> | null {
  if (!raw) return null
  try {
    const parsed = JSON.parse(raw)
    return parsed && typeof parsed === 'object' && !Array.isArray(parsed) ? parsed : null
  } catch {
    return null
  }
}

function parseJsonArray(raw?: string | null): any[] {
  if (!raw) return []
  try {
    const parsed = JSON.parse(raw)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function parseJwtPayload(token?: string | null): JwtPayload | null {
  if (!token) return null
  const parts = token.split('.')
  if (parts.length < 2) return null
  try {
    const normalized = parts[1].replace(/-/g, '+').replace(/_/g, '/')
    const padded = normalized + '='.repeat((4 - normalized.length % 4) % 4)
    const json = globalThis.atob(padded)
    const parsed = JSON.parse(json)
    return parsed && typeof parsed === 'object' ? parsed : null
  } catch {
    return null
  }
}

function sameTenant(a?: string | number | null, b?: string | number | null): boolean {
  const left = String(a ?? '').trim()
  const right = String(b ?? '').trim()
  return left !== '' && left === right
}

export function shouldAttachSelectedTenantHeader(input: TenantHeaderDecisionInput): boolean {
  const selectedTenantId = String(input.selectedTenantId || '').trim()
  if (!selectedTenantId) return false

  const payload = parseJwtPayload(input.token)
  if (!payload) return false

  if (sameTenant(selectedTenantId, payload.tenant_id)) return true

  const storedUser = parseJsonObject(input.userJson)
  const tokenUserId = String(payload.user_id || '').trim()
  const storedUserId = String(storedUser?.id || '').trim()
  if (!tokenUserId || !storedUserId || tokenUserId !== storedUserId) {
    return false
  }

  if (sameTenant(selectedTenantId, storedUser?.tenant_id)) return true
  if (storedUser?.can_access_all_tenants === true) return true

  return parseJsonArray(input.membershipsJson).some((membership) => (
    sameTenant(selectedTenantId, membership?.tenant_id)
  ))
}

export function readValidSelectedTenantHeader(options?: { clearInvalid?: boolean }): string | null {
  const selectedTenantId = readStorage(STORAGE_KEYS.selectedTenantId, [LEGACY_STORAGE_KEYS.selectedTenantId])
  const normalized = String(selectedTenantId || '').trim()
  if (!normalized) return null

  const allowed = shouldAttachSelectedTenantHeader({
    token: readStorage(STORAGE_KEYS.token, [LEGACY_STORAGE_KEYS.token]),
    selectedTenantId: normalized,
    userJson: readStorage(STORAGE_KEYS.user, [LEGACY_STORAGE_KEYS.user]),
    membershipsJson: readStorage(STORAGE_KEYS.memberships, [LEGACY_STORAGE_KEYS.memberships]),
  })
  if (allowed) return normalized

  if (options?.clearInvalid !== false) {
    removeStorage(STORAGE_KEYS.selectedTenantId, [LEGACY_STORAGE_KEYS.selectedTenantId])
    removeStorage(STORAGE_KEYS.selectedTenantName, [LEGACY_STORAGE_KEYS.selectedTenantName])
  }
  return null
}

export function clearSelectedTenantHeaderState(): void {
  removeStorage(STORAGE_KEYS.selectedTenantId, [LEGACY_STORAGE_KEYS.selectedTenantId])
  removeStorage(STORAGE_KEYS.selectedTenantName, [LEGACY_STORAGE_KEYS.selectedTenantName])
}
