import { defineStore } from 'pinia'
import { ref } from 'vue'
import { useCommercialCapabilitiesStore } from '@/stores/commercialCapabilities'
import {
  getStorageEngineConfig,
  getStorageEngineStatus,
  getPromptTemplates,
  getParserEngines,
  getSystemInfo,
  type PromptTemplatesConfig,
  type StorageEngineStatusItem,
  type ParserEngineInfo,
  type SystemInfo,
} from '@/api/system'
import { listMCPServices, type MCPService } from '@/api/mcp-service'
import { listSkills, type SkillInfo } from '@/api/skill'
import {
  getAgentTypePresets,
  getPlaceholders,
  type AgentTypePreset,
  type PlaceholdersResponse,
} from '@/api/agent'
import { getTenantRetrievalConfig } from '@/api/retrieval'

const CACHE_TTL_MS = 60_000

type EditorResourceKey =
  | 'storageEngine'
  | 'mcpServices'
  | 'skills'
  | 'agentTypePresets'
  | 'promptTemplates'
  | 'placeholders'
  | 'tenantRetrievalConfig'
  | 'parserEngines'
  | 'systemInfo'

export const useEditorResourcesStore = defineStore('editorResources', () => {
  const storageConfig = ref<Awaited<ReturnType<typeof getStorageEngineConfig>>['data'] | null>(null)
  const storageStatus = ref<StorageEngineStatusItem[]>([])
  const storageAllowedProviders = ref<string[]>([])
  const mcpServices = ref<MCPService[]>([])
  const skills = ref<SkillInfo[]>([])
  const skillsAvailable = ref(true)
  const agentTypePresets = ref<AgentTypePreset[]>([])
  const promptTemplates = ref<PromptTemplatesConfig | null>(null)
  const placeholders = ref<PlaceholdersResponse>({
    all: [],
    system_prompt: [],
    agent_system_prompt: [],
    context_template: [],
    rewrite_system_prompt: [],
    rewrite_prompt: [],
    fallback_prompt: [],
  })
  const tenantRetrievalConfig = ref<Record<string, unknown> | null>(null)
  const parserEngines = ref<ParserEngineInfo[]>([])
  const systemInfo = ref<SystemInfo | null>(null)

  const loadedAt = ref<Partial<Record<EditorResourceKey, number>>>({})
  const inflight = new Map<EditorResourceKey, Promise<void>>()
  let cacheGeneration = 0

  function isFresh(key: EditorResourceKey): boolean {
    const at = loadedAt.value[key]
    return !!at && Date.now() - at < CACHE_TTL_MS
  }

  async function runOnce(key: EditorResourceKey, force: boolean, loader: () => Promise<void>): Promise<void> {
    if (!force && isFresh(key)) return
    const existing = inflight.get(key)
    if (existing) return existing
    const p = loader().finally(() => inflight.delete(key))
    inflight.set(key, p)
    return p
  }

  async function ensureStorageEngine(force = false): Promise<void> {
    const capabilitiesStore = useCommercialCapabilitiesStore()
    await capabilitiesStore.fetchCapabilities({ force })
    if (!capabilitiesStore.canManagePlatformConfig) {
      storageConfig.value = null
      storageStatus.value = []
      storageAllowedProviders.value = []
      loadedAt.value.storageEngine = Date.now()
      return
    }
    return runOnce('storageEngine', force, async () => {
      const cacheGen = cacheGeneration
      const [configRes, statusRes] = await Promise.all([
        getStorageEngineConfig(),
        getStorageEngineStatus(),
      ])
      if (cacheGen !== cacheGeneration) return
      storageConfig.value = configRes?.data ?? null
      storageStatus.value = statusRes?.data?.engines ?? []
      storageAllowedProviders.value = statusRes?.data?.allowed_providers ?? []
      loadedAt.value.storageEngine = Date.now()
    })
  }

  async function ensureMcpServices(force = false): Promise<void> {
    const capabilitiesStore = useCommercialCapabilitiesStore()
    await capabilitiesStore.fetchCapabilities({ force })
    if (!capabilitiesStore.canManagePlatformConfig) {
      mcpServices.value = []
      loadedAt.value.mcpServices = Date.now()
      return
    }
    return runOnce('mcpServices', force, async () => {
      const cacheGen = cacheGeneration
      const list = await listMCPServices()
      if (cacheGen !== cacheGeneration) return
      mcpServices.value = Array.isArray(list) ? list : []
      loadedAt.value.mcpServices = Date.now()
    })
  }

  async function ensureSkills(force = false): Promise<void> {
    return runOnce('skills', force, async () => {
      const cacheGen = cacheGeneration
      try {
        const skillsRes = await listSkills()
        if (cacheGen !== cacheGeneration) return
        skillsAvailable.value = skillsRes.skills_available !== false
        skills.value = skillsRes.data && skillsRes.data.length > 0 ? skillsRes.data : []
      } catch {
        if (cacheGen !== cacheGeneration) return
        skillsAvailable.value = false
        skills.value = []
      }
      loadedAt.value.skills = Date.now()
    })
  }

  async function ensureAgentTypePresets(force = false): Promise<void> {
    return runOnce('agentTypePresets', force, async () => {
      const cacheGen = cacheGeneration
      const presetsRes: any = await getAgentTypePresets()
      if (cacheGen !== cacheGeneration) return
      agentTypePresets.value = presetsRes?.data && Array.isArray(presetsRes.data) ? presetsRes.data : []
      loadedAt.value.agentTypePresets = Date.now()
    })
  }

  async function ensurePromptTemplates(force = false): Promise<void> {
    return runOnce('promptTemplates', force, async () => {
      const cacheGen = cacheGeneration
      const tmplRes = await getPromptTemplates()
      if (cacheGen !== cacheGeneration) return
      promptTemplates.value = tmplRes?.data ?? null
      loadedAt.value.promptTemplates = Date.now()
    })
  }

  async function ensurePlaceholders(force = false): Promise<void> {
    return runOnce('placeholders', force, async () => {
      const cacheGen = cacheGeneration
      const placeholdersRes = await getPlaceholders()
      if (cacheGen !== cacheGeneration) return
      placeholders.value = placeholdersRes?.data ?? {
        all: [],
        system_prompt: [],
        agent_system_prompt: [],
        context_template: [],
        rewrite_system_prompt: [],
        rewrite_prompt: [],
        fallback_prompt: [],
      }
      loadedAt.value.placeholders = Date.now()
    })
  }

  async function ensureTenantRetrievalConfig(force = false): Promise<void> {
    return runOnce('tenantRetrievalConfig', force, async () => {
      const cacheGen = cacheGeneration
      const retrievalRes: any = await getTenantRetrievalConfig()
      if (cacheGen !== cacheGeneration) return
      tenantRetrievalConfig.value = retrievalRes?.data ?? null
      loadedAt.value.tenantRetrievalConfig = Date.now()
    })
  }

  async function ensureParserEngines(force = false): Promise<void> {
    const capabilitiesStore = useCommercialCapabilitiesStore()
    await capabilitiesStore.fetchCapabilities({ force })
    if (!capabilitiesStore.canManagePlatformConfig) {
      parserEngines.value = []
      loadedAt.value.parserEngines = Date.now()
      return
    }
    return runOnce('parserEngines', force, async () => {
      const cacheGen = cacheGeneration
      const resp = await getParserEngines()
      if (cacheGen !== cacheGeneration) return
      parserEngines.value = resp?.data && Array.isArray(resp.data) ? resp.data : []
      loadedAt.value.parserEngines = Date.now()
    })
  }

  async function ensureSystemInfo(force = false): Promise<void> {
    return runOnce('systemInfo', force, async () => {
      const cacheGen = cacheGeneration
      const response = await getSystemInfo()
      if (cacheGen !== cacheGeneration) return
      systemInfo.value = response?.data ?? null
      loadedAt.value.systemInfo = Date.now()
    })
  }

  /** 智能体编辑器打开时预取的依赖（不含 IM channels / 单 KB shares） */
  async function prefetchAgentEditorDeps(force = false): Promise<void> {
    const capabilitiesStore = useCommercialCapabilitiesStore()
    await capabilitiesStore.fetchCapabilities({ force })
    const tasks: Promise<void>[] = [
      ensureSkills(force),
      ensureAgentTypePresets(force),
      ensurePromptTemplates(force),
      ensurePlaceholders(force),
      ensureTenantRetrievalConfig(force),
    ]
    if (capabilitiesStore.canAccessPlatformManagedExternalApis) {
      tasks.push(ensureMcpServices(force))
    }
    if (capabilitiesStore.canManagePlatformConfig) {
      tasks.push(ensureStorageEngine(force))
    }
    await Promise.all(tasks)
  }

  function invalidate(...keys: EditorResourceKey[]) {
    if (keys.length === 0) {
      loadedAt.value = {}
      cacheGeneration += 1
      inflight.clear()
      storageConfig.value = null
      storageStatus.value = []
      storageAllowedProviders.value = []
      mcpServices.value = []
      skills.value = []
      agentTypePresets.value = []
      promptTemplates.value = null
      placeholders.value = {
        all: [],
        system_prompt: [],
        agent_system_prompt: [],
        context_template: [],
        rewrite_system_prompt: [],
        rewrite_prompt: [],
        fallback_prompt: [],
      }
      tenantRetrievalConfig.value = null
      parserEngines.value = []
      systemInfo.value = null
      return
    }
    keys.forEach((k) => delete loadedAt.value[k])
    keys.forEach((k) => inflight.delete(k))
  }

  return {
    storageConfig,
    storageStatus,
    storageAllowedProviders,
    mcpServices,
    skills,
    skillsAvailable,
    agentTypePresets,
    promptTemplates,
    placeholders,
    tenantRetrievalConfig,
    parserEngines,
    systemInfo,
    ensureStorageEngine,
    ensureMcpServices,
    ensureSkills,
    ensureAgentTypePresets,
    ensurePromptTemplates,
    ensurePlaceholders,
    ensureTenantRetrievalConfig,
    ensureParserEngines,
    ensureSystemInfo,
    prefetchAgentEditorDeps,
    invalidate,
  }
})
