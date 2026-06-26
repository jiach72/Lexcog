import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import {
  getCurrentLexCapabilities,
  type LexTenantCapabilities,
} from '@/api/lex-commercial'
import { useAuthStore } from '@/stores/auth'
import {
  canAccessCommercialAuditForContext,
  canAccessIMChannelsForContext,
  canAccessPlatformConfigForContext,
  canAccessScenarioTemplatesForContext,
  canAccessTenantOpsForContext,
  canAccessApiInfoForContext,
  canManageTenantMembersForContext,
} from '@/stores/commercialCapabilityAccess'

const CAPABILITIES_TTL_MS = 60_000

export const useCommercialCapabilitiesStore = defineStore('commercialCapabilities', () => {
  const capabilities = ref<LexTenantCapabilities | null>(null)
  const loading = ref(false)
  const loadedAt = ref(0)
  const loadedTenantId = ref<number | null>(null)
  const error = ref('')
  let inFlight: Promise<LexTenantCapabilities | null> | null = null
  let inFlightTenantId: number | null = null
  let requestGeneration = 0

  const authStore = useAuthStore()
  const currentTenantId = computed(() => {
    const raw = authStore.effectiveTenantId || authStore.currentTenantId || authStore.tenant?.id || 0
    const id = Number(raw)
    return Number.isFinite(id) && id > 0 ? id : null
  })

  const isFresh = computed(() => (
    loadedAt.value > 0 &&
    loadedTenantId.value === currentTenantId.value &&
    Date.now() - loadedAt.value < CAPABILITIES_TTL_MS
  ))

  const activeCapabilities = computed(() => (
    loadedTenantId.value === currentTenantId.value ? capabilities.value : null
  ))

  const planCode = computed(() => (
    String(activeCapabilities.value?.plan_code || '').trim().toLowerCase()
  ))
  const planFeatures = computed<Record<string, unknown>>(() => {
    const raw = activeCapabilities.value?.plan_features
    return raw && typeof raw === 'object' ? raw : {}
  })
  const maxUsers = computed(() => Number(activeCapabilities.value?.max_users || 0))
  const maxAgents = computed(() => Number(activeCapabilities.value?.max_agents || 0))
  const enterpriseSharingEnabled = computed(() => (
    authStore.isSystemAdmin || activeCapabilities.value?.enterprise_sharing_enabled === true
  ))

  const platformManagedModels = computed(() => activeCapabilities.value?.platform_managed_models !== false)
  const platformManagedVectorStore = computed(() => activeCapabilities.value?.platform_managed_vector_store !== false)
  const platformManagedExternalApis = computed(() => activeCapabilities.value?.platform_managed_external_apis !== false)
  const isCommercialLitePlan = computed(() => planCode.value === 'lite')
  const apiAccessEnabled = computed(() => planFeatures.value.api_access === true)

  const accessContext = computed(() => ({
    isSystemAdmin: authStore.isSystemAdmin,
    planCode: planCode.value,
    currentTenantRole: authStore.currentTenantRole,
    canAccessAllTenants: authStore.canAccessAllTenants,
    enterpriseSharingEnabled: enterpriseSharingEnabled.value,
    maxUsers: maxUsers.value,
    apiAccessEnabled: apiAccessEnabled.value,
  }))

  const canManagePlatformConfig = computed(() => canAccessPlatformConfigForContext(accessContext.value))
  const canManageTenantMembers = computed(() => canManageTenantMembersForContext(accessContext.value))
  const canAccessTenantOrganizations = computed(() => enterpriseSharingEnabled.value)
  const canAccessPlatformManagedModels = computed(() => canManagePlatformConfig.value)
  const canAccessPlatformManagedExternalApis = computed(() => canManagePlatformConfig.value)
  const canAccessIMChannels = computed(() => canAccessIMChannelsForContext(accessContext.value))
  const canAccessTenantOps = computed(() => canAccessTenantOpsForContext(accessContext.value))
  const canAccessScenarioTemplates = computed(() => canAccessScenarioTemplatesForContext(accessContext.value))
  const canAccessCommercialAudit = computed(() => canAccessCommercialAuditForContext(accessContext.value))
  const canAccessApiInfo = computed(() => canAccessApiInfoForContext(accessContext.value))

  async function fetchCapabilities(options?: { force?: boolean }) {
    const force = options?.force ?? false
    if (!force && capabilities.value && isFresh.value) return capabilities.value
    if (inFlight && inFlightTenantId === currentTenantId.value) return inFlight

    loading.value = true
    error.value = ''
    const tenantId = currentTenantId.value
    const generation = requestGeneration
    inFlightTenantId = tenantId
    inFlight = (async () => {
      try {
        const resp = await getCurrentLexCapabilities()
        if (generation !== requestGeneration || tenantId !== currentTenantId.value) {
          return null
        }
        if (resp.success && resp.data) {
          capabilities.value = resp.data
          loadedAt.value = Date.now()
          loadedTenantId.value = tenantId
          return capabilities.value
        }
        error.value = resp.message || 'capabilities load failed'
        return null
      } catch (err: any) {
        if (generation !== requestGeneration || tenantId !== currentTenantId.value) {
          return null
        }
        error.value = err?.message || 'capabilities load failed'
        return null
      } finally {
        if (generation === requestGeneration) {
          loading.value = false
        }
        if (inFlightTenantId === tenantId) {
          inFlight = null
          inFlightTenantId = null
        }
      }
    })()
    return inFlight
  }

  function clear() {
    requestGeneration += 1
    capabilities.value = null
    loadedAt.value = 0
    loadedTenantId.value = null
    error.value = ''
    loading.value = false
    inFlight = null
    inFlightTenantId = null
  }

  return {
    capabilities,
    loading,
    error,
    currentTenantId,
    activeCapabilities,
    planCode,
    planFeatures,
    maxUsers,
    maxAgents,
    enterpriseSharingEnabled,
    platformManagedModels,
    platformManagedVectorStore,
    platformManagedExternalApis,
    isCommercialLitePlan,
    apiAccessEnabled,
    canManagePlatformConfig,
    canManageTenantMembers,
    canAccessTenantOrganizations,
    canAccessPlatformManagedModels,
    canAccessPlatformManagedExternalApis,
    canAccessIMChannels,
    canAccessTenantOps,
    canAccessScenarioTemplates,
    canAccessCommercialAudit,
    canAccessApiInfo,
    fetchCapabilities,
    clear,
  }
})
