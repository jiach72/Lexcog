import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { listKnowledgeBases, getKnowledgeBaseById } from '@/api/knowledge-base'
import { listAgents, type CustomAgent } from '@/api/agent'
import { listModels, type ModelConfig } from '@/api/model'
import { listWebSearchProviders, type WebSearchProviderEntity } from '@/api/web-search-provider'
import { useOrganizationStore } from '@/stores/organization'
import { useCommercialCapabilitiesStore } from '@/stores/commercialCapabilities'

/** 租户级资源缓存 TTL */
const CACHE_TTL_MS = 60_000

type ResourceKey = 'knowledgeBases' | 'agents' | 'models' | 'webSearchProviders'

export type ListCreatorFilter = 'all' | 'mine' | 'others'

const LITE_BUILTIN_AGENT_IDS = new Set(['builtin-quick-answer', 'builtin-smart-reasoning'])
const STANDARD_BUILTIN_AGENT_IDS = new Set([
  'builtin-quick-answer',
  'builtin-smart-reasoning',
  'builtin-document-assistant',
])

function isAgentAllowedForCurrentPlan(agent: CustomAgent): boolean {
  if (!agent?.is_builtin) return true
  const capabilitiesStore = useCommercialCapabilitiesStore()
  const planCode = capabilitiesStore.planCode || 'lite'
  if (planCode === 'pro' || planCode === 'enterprise') return true
  if (planCode === 'standard') return STANDARD_BUILTIN_AGENT_IDS.has(agent.id)
  return LITE_BUILTIN_AGENT_IDS.has(agent.id)
}

function isKbModelReady(kb: any): boolean {
  const capabilitiesStore = useCommercialCapabilitiesStore()
  if (capabilitiesStore.platformManagedModels) return true
  if (!capabilitiesStore.canManagePlatformConfig) return true
  if (!kb.summary_model_id || kb.summary_model_id === '') return false
  const strategy = kb.indexing_strategy
  const needsEmbedding = !strategy || strategy.vector_enabled || strategy.keyword_enabled
  if (needsEmbedding && (!kb.embedding_model_id || kb.embedding_model_id === '')) return false
  return true
}

export const useChatResourcesStore = defineStore('chatResources', () => {
  const rawKnowledgeBases = ref<any[]>([])
  const agents = ref<CustomAgent[]>([])
  const disabledOwnAgentIds = ref<string[]>([])
  const allModels = ref<ModelConfig[]>([])
  const webSearchProviders = ref<WebSearchProviderEntity[]>([])

  const loadedAt = ref<Partial<Record<ResourceKey, number>>>({})
  const inflight = new Map<ResourceKey, Promise<void>>()
  // creator==='all' 的列表请求单独去重：首屏 platform 预取与对话页 onMounted
  // 可能并发触发，缓存尚未写入时不去重会重复打 listKnowledgeBases / listAgents。
  let kbAllInflight: Promise<any[]> | null = null
  let agentsAllInflight: Promise<{ data: CustomAgent[]; disabled_own_agent_ids: string[] }> | null = null
  // 代际计数：force 与非 force 并发时句柄会被后来者覆盖，旧请求结束时凭此判断
  // 自己是否仍是最新的那次，避免误清正在飞行的句柄。
  let kbAllGen = 0
  let agentsAllGen = 0
  let cacheGeneration = 0

  const agentKbCache = new Map<string, { at: number; data: any[] }>()
  const agentKbInflight = new Map<string, Promise<any[]>>()
  const kbDetailCache = new Map<string, { at: number; data: any }>()
  const kbDetailInflight = new Map<string, Promise<any | null>>()

  const validKnowledgeBases = computed(() => rawKnowledgeBases.value.filter(isKbModelReady))
  const chatModels = computed(() => allModels.value.filter((m) => m.type === 'KnowledgeQA'))

  function isFresh(key: ResourceKey): boolean {
    const at = loadedAt.value[key]
    return !!at && Date.now() - at < CACHE_TTL_MS
  }

  async function runOnce(key: ResourceKey, force: boolean, loader: () => Promise<void>): Promise<void> {
    if (!force && isFresh(key)) return
    const existing = inflight.get(key)
    if (existing) return existing
    const p = loader().finally(() => {
      inflight.delete(key)
    })
    inflight.set(key, p)
    return p
  }

  /**
   * 知识库列表（支持 creator 筛选）。creator=all 时写入缓存供对话页复用。
   */
  async function fetchKnowledgeBasesForList(
    params?: { creator?: ListCreatorFilter },
    force = false,
  ): Promise<any[]> {
    const creator = params?.creator ?? 'all'
    // 带 creator 过滤的列表是列表页专用、不进缓存，直接透传请求。
    if (creator !== 'all') {
      const res: any = await listKnowledgeBases({ creator })
      return res?.data && Array.isArray(res.data) ? res.data : []
    }

    if (!force && isFresh('knowledgeBases')) {
      return rawKnowledgeBases.value
    }
    if (!force && kbAllInflight) return kbAllInflight

    const gen = ++kbAllGen
    const cacheGen = cacheGeneration
    kbAllInflight = (async () => {
      try {
        const res: any = await listKnowledgeBases()
        const data = res?.data && Array.isArray(res.data) ? res.data : []
        if (cacheGen !== cacheGeneration) return data
        rawKnowledgeBases.value = data
        loadedAt.value.knowledgeBases = Date.now()
        const orgStore = useOrganizationStore()
        const capabilitiesStore = useCommercialCapabilitiesStore()
        await capabilitiesStore.fetchCapabilities({ force })
        if (capabilitiesStore.enterpriseSharingEnabled) {
          await orgStore.fetchSharedKnowledgeBases({ force })
        } else {
          orgStore.clearSharedState()
        }
        return data
      } finally {
        if (kbAllGen === gen) kbAllInflight = null
      }
    })()
    return kbAllInflight
  }

  async function ensureKnowledgeBases(force = false): Promise<void> {
    await fetchKnowledgeBasesForList({ creator: 'all' }, force)
  }

  /**
   * 智能体列表（支持 creator 筛选）。creator=all 时写入缓存。
   */
  async function fetchAgentsForList(
    params?: { creator?: ListCreatorFilter },
    force = false,
  ): Promise<{ data: CustomAgent[]; disabled_own_agent_ids: string[] }> {
    const creator = params?.creator ?? 'all'
    const orgStore = useOrganizationStore()
    const capabilitiesStore = useCommercialCapabilitiesStore()
    await capabilitiesStore.fetchCapabilities({ force })

    // 带 creator 过滤的列表不进缓存，但仍需刷新共享智能体（与全量路径保持一致）。
    if (creator !== 'all') {
      const [agentsRes] = await Promise.all([
        listAgents({ creator }),
        capabilitiesStore.enterpriseSharingEnabled ? orgStore.fetchSharedAgents({ force }) : Promise.resolve([]),
      ])
        const res = agentsRes as { data?: CustomAgent[]; disabled_own_agent_ids?: string[] }
      return {
        data: (res.data || []).filter(isAgentAllowedForCurrentPlan),
        disabled_own_agent_ids: res.disabled_own_agent_ids || [],
      }
    }

    if (!force && isFresh('agents')) {
      return { data: agents.value, disabled_own_agent_ids: disabledOwnAgentIds.value }
    }
    if (!force && agentsAllInflight) return agentsAllInflight

    const gen = ++agentsAllGen
    const cacheGen = cacheGeneration
    agentsAllInflight = (async () => {
      try {
        const [agentsRes] = await Promise.all([
          listAgents(),
          capabilitiesStore.enterpriseSharingEnabled ? orgStore.fetchSharedAgents({ force }) : Promise.resolve([]),
        ])
        const res = agentsRes as { data?: CustomAgent[]; disabled_own_agent_ids?: string[] }
        const data = (res.data || []).filter(isAgentAllowedForCurrentPlan)
        if (cacheGen !== cacheGeneration) {
          return { data, disabled_own_agent_ids: res.disabled_own_agent_ids || [] }
        }
        agents.value = data
        disabledOwnAgentIds.value = res.disabled_own_agent_ids || []
        loadedAt.value.agents = Date.now()
        return { data, disabled_own_agent_ids: res.disabled_own_agent_ids || [] }
      } finally {
        if (agentsAllGen === gen) agentsAllInflight = null
      }
    })()
    return agentsAllInflight
  }

  async function ensureAgents(force = false): Promise<void> {
    await fetchAgentsForList({ creator: 'all' }, force)
  }

  async function ensureModels(force = false): Promise<void> {
    const capabilitiesStore = useCommercialCapabilitiesStore()
    await capabilitiesStore.fetchCapabilities({ force })
    if (!capabilitiesStore.canAccessPlatformManagedModels) {
      allModels.value = []
      loadedAt.value.models = Date.now()
      return
    }
    return runOnce('models', force, async () => {
      const cacheGen = cacheGeneration
      const models = await listModels()
      if (cacheGen !== cacheGeneration) return
      allModels.value = Array.isArray(models) ? models : []
      loadedAt.value.models = Date.now()
    })
  }

  /** @deprecated 使用 ensureModels；保留别名供对话输入栏调用 */
  async function ensureChatModels(force = false): Promise<void> {
    return ensureModels(force)
  }

  async function ensureWebSearchProviders(force = false): Promise<void> {
    const capabilitiesStore = useCommercialCapabilitiesStore()
    await capabilitiesStore.fetchCapabilities({ force })
    if (!capabilitiesStore.canAccessPlatformManagedExternalApis) {
      webSearchProviders.value = []
      loadedAt.value.webSearchProviders = Date.now()
      return
    }
    return runOnce('webSearchProviders', force, async () => {
      const cacheGen = cacheGeneration
      const response = await listWebSearchProviders()
      if (cacheGen !== cacheGeneration) return
      const providers = (response as any)?.data
      webSearchProviders.value = Array.isArray(providers) ? providers : []
      loadedAt.value.webSearchProviders = Date.now()
    })
  }

  /** 并行预取对话输入栏及列表页常用的租户级资源 */
  async function prefetchChatInput(force = false): Promise<void> {
    const orgStore = useOrganizationStore()
    const capabilitiesStore = useCommercialCapabilitiesStore()
    await capabilitiesStore.fetchCapabilities({ force })
    const tasks: Promise<void>[] = [
      ensureKnowledgeBases(force),
      ensureAgents(force),
    ]
    if (capabilitiesStore.enterpriseSharingEnabled) {
      tasks.push(orgStore.fetchOrganizations({ force }))
    } else {
      orgStore.clearSharedState()
    }
    if (capabilitiesStore.canAccessPlatformManagedModels) {
      tasks.push(ensureModels(force))
    }
    if (capabilitiesStore.canAccessPlatformManagedExternalApis) {
      tasks.push(ensureWebSearchProviders(force))
    }
    await Promise.all(tasks)
  }

  async function ensureAgentKnowledgeBases(agentId: string, force = false): Promise<any[]> {
    const cached = agentKbCache.get(agentId)
    if (!force && cached && Date.now() - cached.at < CACHE_TTL_MS) {
      return cached.data
    }
    const existing = agentKbInflight.get(agentId)
    if (existing) return existing

    const p = (async () => {
      try {
        const res: any = await listKnowledgeBases({ agent_id: agentId })
        const list = res?.data && Array.isArray(res.data) ? res.data : []
        agentKbCache.set(agentId, { at: Date.now(), data: list })
        return list
      } finally {
        agentKbInflight.delete(agentId)
      }
    })()
    agentKbInflight.set(agentId, p)
    return p
  }

  /** 单个知识库详情（侧栏 + 详情页共用，去重并发请求） */
  async function fetchKnowledgeBaseById(kbId: string, force = false): Promise<any | null> {
    if (!kbId) return null
    const cached = kbDetailCache.get(kbId)
    if (!force && cached && Date.now() - cached.at < CACHE_TTL_MS) {
      return cached.data
    }
    const existing = kbDetailInflight.get(kbId)
    if (existing) return existing

    const p = (async () => {
      try {
        const res: any = await getKnowledgeBaseById(kbId)
        const data = res?.data ?? null
        if (data) {
          kbDetailCache.set(kbId, { at: Date.now(), data })
        }
        return data
      } catch {
        return null
      } finally {
        kbDetailInflight.delete(kbId)
      }
    })()
    kbDetailInflight.set(kbId, p)
    return p
  }

  function invalidateKnowledgeBaseDetail(kbId?: string) {
    if (kbId) {
      kbDetailCache.delete(kbId)
      kbDetailInflight.delete(kbId)
    } else {
      kbDetailCache.clear()
      kbDetailInflight.clear()
    }
  }

  function invalidate(...keys: ResourceKey[]) {
    if (keys.length === 0) {
      loadedAt.value = {}
      cacheGeneration += 1
      rawKnowledgeBases.value = []
      agents.value = []
      disabledOwnAgentIds.value = []
      allModels.value = []
      webSearchProviders.value = []
      agentKbCache.clear()
      // 同时丢弃所有 inflight 句柄，否则失效后仍在飞行的请求会把旧数据写回缓存。
      inflight.clear()
      agentKbInflight.clear()
      kbAllInflight = null
      agentsAllInflight = null
      invalidateKnowledgeBaseDetail()
      return
    }
    keys.forEach((k) => {
      delete loadedAt.value[k]
      inflight.delete(k)
    })
    if (keys.includes('knowledgeBases')) {
      agentKbCache.clear()
      agentKbInflight.clear()
      kbAllInflight = null
      invalidateKnowledgeBaseDetail()
    }
    if (keys.includes('agents')) {
      agentsAllInflight = null
    }
  }

  return {
    rawKnowledgeBases,
    validKnowledgeBases,
    agents,
    disabledOwnAgentIds,
    allModels,
    chatModels,
    webSearchProviders,
    isFresh,
    fetchKnowledgeBasesForList,
    fetchAgentsForList,
    ensureKnowledgeBases,
    ensureAgents,
    ensureModels,
    ensureChatModels,
    ensureWebSearchProviders,
    ensureAgentKnowledgeBases,
    prefetchChatInput,
    fetchKnowledgeBaseById,
    invalidateKnowledgeBaseDetail,
    invalidate,
  }
})
