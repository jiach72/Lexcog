const legacyLowerPrefix = ['wek', 'nora'].join('')
const legacyTitlePrefix = ['We', 'Knora'].join('')

export const STORAGE_KEYS = {
  user: 'lexcog_user',
  tenant: 'lexcog_tenant',
  token: 'lexcog_token',
  refreshToken: 'lexcog_refresh_token',
  knowledgeBases: 'lexcog_knowledge_bases',
  currentKb: 'lexcog_current_kb',
  selectedTenantId: 'lexcog_selected_tenant_id',
  selectedTenantName: 'lexcog_selected_tenant_name',
  memberships: 'lexcog_memberships',
  liteMode: 'lexcog_lite_mode',
  liteLastPath: 'lexcog_lite_last_path',
  autoSetupFailed: 'lexcog_auto_setup_failed',
  lastChatModelId: 'lexcog_last_chat_model_id',
  settings: 'LexCog_settings',
  pendingTenantSwitchToast: 'lexcog_pending_tenant_switch_toast',
  commandPaletteRecentPrefix: 'lexcog_cmdk_recent',
  traceDrawerWidth: 'lexcog-trace-drawer-width',
  docDrawerWidth: 'lexcog-doc-drawer-width',
  kbDocsViewMode: 'lexcog.kb.docs.viewMode',
  globalUserGuideDone: 'lexcog:new-user-guide-done:v1',
  openNewUserGuideEvent: 'lexcog:open-new-user-guide',
  kbEditorFocusSectionEvent: 'lexcog:kb-editor-focus-section',
  agentEditorFocusSectionEvent: 'lexcog:agent-editor-focus-section',
  openKnowledgeEvent: 'lexcog:open-knowledge',
  chatFileDropEvent: 'lexcog:chat-file-drop',
} as const

export const LEGACY_STORAGE_KEYS = {
  user: legacyLowerKey('user'),
  tenant: legacyLowerKey('tenant'),
  token: legacyLowerKey('token'),
  refreshToken: legacyLowerKey('refresh_token'),
  knowledgeBases: legacyLowerKey('knowledge_bases'),
  currentKb: legacyLowerKey('current_kb'),
  selectedTenantId: legacyLowerKey('selected_tenant_id'),
  selectedTenantName: legacyLowerKey('selected_tenant_name'),
  memberships: legacyLowerKey('memberships'),
  liteMode: legacyLowerKey('lite_mode'),
  liteLastPath: legacyLowerKey('lite_last_path'),
  autoSetupFailed: legacyLowerKey('auto_setup_failed'),
  lastChatModelId: legacyLowerKey('last_chat_model_id'),
  settings: legacyTitleKey('settings'),
  pendingTenantSwitchToast: legacyLowerKey('pending_tenant_switch_toast'),
  commandPaletteRecentPrefix: `${legacyLowerPrefix}_cmdk_recent`,
  traceDrawerWidth: `${legacyLowerPrefix}-trace-drawer-width`,
  docDrawerWidth: `${legacyLowerPrefix}-doc-drawer-width`,
  kbDocsViewMode: `${legacyLowerPrefix}.kb.docs.viewMode`,
  globalUserGuideDone: `${legacyLowerPrefix}:new-user-guide-done:v1`,
  openNewUserGuideEvent: `${legacyLowerPrefix}:open-new-user-guide`,
  kbEditorFocusSectionEvent: `${legacyLowerPrefix}:kb-editor-focus-section`,
  agentEditorFocusSectionEvent: `${legacyLowerPrefix}:agent-editor-focus-section`,
  openKnowledgeEvent: `${legacyLowerPrefix}:open-knowledge`,
  chatFileDropEvent: `${legacyLowerPrefix}:chat-file-drop`,
} as const

export function legacyLowerKey(suffix: string): string {
  return `${legacyLowerPrefix}_${suffix}`
}

export function legacyTitleKey(suffix: string): string {
  return `${legacyTitlePrefix}_${suffix}`
}

export function appPreferenceKey(userId: string, suffix: string): string {
  return `LexCog_${userId}_${suffix}`
}

export function legacyPreferenceKey(userId: string, suffix: string): string {
  return `${legacyTitlePrefix}_${userId}_${suffix}`
}

export function legacyGlobalPreferenceKey(suffix: string): string {
  return `${legacyTitlePrefix}_${suffix}`
}

export function readStorage(key: string, legacyKeys: string[] = []): string | null {
  try {
    const value = localStorage.getItem(key)
    if (value !== null) return value

    for (const legacyKey of legacyKeys) {
      const legacyValue = localStorage.getItem(legacyKey)
      if (legacyValue !== null) {
        localStorage.setItem(key, legacyValue)
        localStorage.removeItem(legacyKey)
        return legacyValue
      }
    }
  } catch {
    return null
  }
  return null
}

export function writeStorage(key: string, value: string, legacyKeys: string[] = []): void {
  try {
    localStorage.setItem(key, value)
    legacyKeys.forEach((legacyKey) => localStorage.removeItem(legacyKey))
  } catch {
    /* ignore unavailable storage */
  }
}

export function removeStorage(key: string, legacyKeys: string[] = []): void {
  try {
    localStorage.removeItem(key)
    legacyKeys.forEach((legacyKey) => localStorage.removeItem(legacyKey))
  } catch {
    /* ignore unavailable storage */
  }
}

export function readSessionStorage(key: string, legacyKeys: string[] = []): string | null {
  try {
    const value = sessionStorage.getItem(key)
    if (value !== null) return value

    for (const legacyKey of legacyKeys) {
      const legacyValue = sessionStorage.getItem(legacyKey)
      if (legacyValue !== null) {
        sessionStorage.setItem(key, legacyValue)
        sessionStorage.removeItem(legacyKey)
        return legacyValue
      }
    }
  } catch {
    return null
  }
  return null
}

export function writeSessionStorage(key: string, value: string, legacyKeys: string[] = []): void {
  try {
    sessionStorage.setItem(key, value)
    legacyKeys.forEach((legacyKey) => sessionStorage.removeItem(legacyKey))
  } catch {
    /* ignore unavailable storage */
  }
}

export function removeSessionStorage(key: string, legacyKeys: string[] = []): void {
  try {
    sessionStorage.removeItem(key)
    legacyKeys.forEach((legacyKey) => sessionStorage.removeItem(legacyKey))
  } catch {
    /* ignore unavailable storage */
  }
}
