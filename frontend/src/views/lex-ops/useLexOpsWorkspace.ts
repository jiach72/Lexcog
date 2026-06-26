import { reactive, ref } from 'vue'

export type LexOpsTab = 'overview' | 'workspace' | 'orders' | 'subscription' | 'usage' | 'modelGateway' | 'permissions' | 'templates' | 'feedback' | 'audit'
export type LexOpsSection = Exclude<LexOpsTab, 'overview' | 'workspace'>

const TAB_SECTION_MAP: Record<LexOpsTab, LexOpsSection[]> = {
  overview: [],
  workspace: [],
  orders: ['orders'],
  subscription: ['subscription'],
  usage: ['usage'],
  modelGateway: ['modelGateway'],
  permissions: ['permissions'],
  templates: ['templates'],
  feedback: ['feedback'],
  audit: ['audit'],
}

export function sectionsToLoadForTab(tab: LexOpsTab): LexOpsSection[] {
  return TAB_SECTION_MAP[tab] || []
}

export function useLexOpsWorkspace(loaders: Record<LexOpsSection, () => boolean | void | Promise<boolean | void>>) {
  const activeTab = ref<LexOpsTab>('overview')
  const sectionLoaded = reactive<Record<LexOpsSection, boolean>>({
    subscription: false,
    orders: false,
    modelGateway: false,
    permissions: false,
    templates: false,
    usage: false,
    feedback: false,
    audit: false,
  })
  const sectionGeneration = reactive<Record<LexOpsSection, number>>({
    subscription: 0,
    orders: 0,
    modelGateway: 0,
    permissions: 0,
    templates: 0,
    usage: 0,
    feedback: 0,
    audit: 0,
  })
  const sectionLoading = reactive<Record<LexOpsSection, boolean>>({
    subscription: false,
    orders: false,
    modelGateway: false,
    permissions: false,
    templates: false,
    usage: false,
    feedback: false,
    audit: false,
  })
  const sectionLoadingGeneration = reactive<Record<LexOpsSection, number>>({
    subscription: 0,
    orders: 0,
    modelGateway: 0,
    permissions: 0,
    templates: 0,
    usage: 0,
    feedback: 0,
    audit: 0,
  })

  async function loadSection(section: LexOpsSection) {
    const generation = sectionGeneration[section]
    if (sectionLoaded[section] || (sectionLoading[section] && sectionLoadingGeneration[section] === generation)) {
      return sectionLoaded[section]
    }
    sectionLoading[section] = true
    sectionLoadingGeneration[section] = generation
    try {
      const loaded = await loaders[section]()
      if (sectionGeneration[section] !== generation) return false
      if (loaded === false) return false
      sectionLoaded[section] = true
      return true
    } finally {
      if (sectionLoadingGeneration[section] === generation) {
        sectionLoading[section] = false
      }
    }
  }

  function ensureSectionsLoaded(tab: LexOpsTab) {
    for (const section of sectionsToLoadForTab(tab)) {
      void loadSection(section)
    }
  }

  function invalidateSections(...sections: LexOpsSection[]) {
    for (const section of sections) {
      sectionGeneration[section] += 1
      sectionLoaded[section] = false
      if (sectionLoadingGeneration[section] !== sectionGeneration[section]) {
        sectionLoading[section] = false
      }
    }
  }

  return {
    activeTab,
    sectionLoaded,
    ensureSectionsLoaded,
    invalidateSections,
  }
}
