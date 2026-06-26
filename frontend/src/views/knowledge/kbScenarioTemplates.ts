export type KnowledgeBaseScenarioTemplateId = 'policy' | 'product' | 'support' | 'legal'
export type WikiExtractionGranularity = 'focused' | 'standard' | 'exhaustive'

type IndexingPatch = {
  vectorEnabled: boolean
  keywordEnabled: boolean
  wikiEnabled: boolean
  graphEnabled: boolean
}

type ChunkingPatch = {
  chunkSize: number
  chunkOverlap: number
  enableParentChild: boolean
  parentChunkSize?: number
  childChunkSize?: number
  strategy?: string
}

export type KnowledgeBaseScenarioTemplate = {
  id: KnowledgeBaseScenarioTemplateId
  title: string
  summary: string
  description: string
  icon: string
  defaults: {
    name: string
    description: string
    indexingStrategy: IndexingPatch
    chunkingConfig: ChunkingPatch
    questionGeneration: {
      enabled: boolean
      questionCount: number
    }
    wikiGranularity: WikiExtractionGranularity
  }
}

type MutableKnowledgeBaseForm = {
  type?: string
  name?: string
  description?: string
  indexingStrategy?: Partial<IndexingPatch>
  chunkingConfig?: Record<string, unknown>
  questionGenerationConfig?: {
    enabled?: boolean
    questionCount?: number
  }
  wikiConfig?: {
    extractionGranularity?: WikiExtractionGranularity | string
    [key: string]: unknown
  }
  [key: string]: unknown
}

export const KB_SCENARIO_TEMPLATES: KnowledgeBaseScenarioTemplate[] = [
  {
    id: 'policy',
    title: '制度问答',
    summary: '规章制度、流程手册、内控规范',
    description: '适合需要快速定位制度条款并保留答案来源的内部问答场景。',
    icon: 'file-search',
    defaults: {
      name: '制度问答知识空间',
      description: '用于沉淀制度、流程、内控规范等资料，回答时优先给出可核对来源。',
      indexingStrategy: {
        vectorEnabled: true,
        keywordEnabled: true,
        wikiEnabled: false,
        graphEnabled: false,
      },
      chunkingConfig: {
        chunkSize: 512,
        chunkOverlap: 80,
        enableParentChild: true,
        parentChunkSize: 4096,
        childChunkSize: 384,
        strategy: 'auto',
      },
      questionGeneration: {
        enabled: true,
        questionCount: 3,
      },
      wikiGranularity: 'standard',
    },
  },
  {
    id: 'product',
    title: '产品资料',
    summary: '产品手册、参数表、解决方案',
    description: '适合跨资料检索产品能力、参数差异和方案口径。',
    icon: 'layers',
    defaults: {
      name: '产品资料知识空间',
      description: '用于集中管理产品手册、参数表、方案材料和交付资料，支持跨资料问答与对比。',
      indexingStrategy: {
        vectorEnabled: true,
        keywordEnabled: true,
        wikiEnabled: false,
        graphEnabled: false,
      },
      chunkingConfig: {
        chunkSize: 640,
        chunkOverlap: 96,
        enableParentChild: true,
        parentChunkSize: 4096,
        childChunkSize: 384,
        strategy: 'auto',
      },
      questionGeneration: {
        enabled: true,
        questionCount: 5,
      },
      wikiGranularity: 'standard',
    },
  },
  {
    id: 'support',
    title: '客服知识',
    summary: '高频问题、处理口径、服务标准',
    description: '适合把服务标准和高频问题整理成统一答复依据，仍按文档空间承载资料。',
    icon: 'chat',
    defaults: {
      name: '客服知识空间',
      description: '用于沉淀高频问题、服务流程、处理口径和升级标准，帮助团队统一答复。',
      indexingStrategy: {
        vectorEnabled: true,
        keywordEnabled: true,
        wikiEnabled: false,
        graphEnabled: false,
      },
      chunkingConfig: {
        chunkSize: 480,
        chunkOverlap: 72,
        enableParentChild: true,
        parentChunkSize: 3072,
        childChunkSize: 320,
        strategy: 'auto',
      },
      questionGeneration: {
        enabled: true,
        questionCount: 5,
      },
      wikiGranularity: 'standard',
    },
  },
  {
    id: 'legal',
    title: '合同法务',
    summary: '合同条款、审批资料、责任边界',
    description: '适合需要精确引用条款、核对责任边界和保留来源证据的资料场景。',
    icon: 'file-copy',
    defaults: {
      name: '合同法务知识空间',
      description: '用于管理合同条款、审批资料、法务意见和责任边界，回答时强调引用溯源。',
      indexingStrategy: {
        vectorEnabled: true,
        keywordEnabled: true,
        wikiEnabled: true,
        graphEnabled: false,
      },
      chunkingConfig: {
        chunkSize: 384,
        chunkOverlap: 64,
        enableParentChild: true,
        parentChunkSize: 3072,
        childChunkSize: 320,
        strategy: 'auto',
      },
      questionGeneration: {
        enabled: true,
        questionCount: 3,
      },
      wikiGranularity: 'focused',
    },
  },
]

export function getKnowledgeBaseScenarioTemplate(id: string | null | undefined) {
  return KB_SCENARIO_TEMPLATES.find((template) => template.id === id)
}

export function applyKnowledgeBaseScenarioTemplate<T extends MutableKnowledgeBaseForm>(
  form: T,
  templateId: KnowledgeBaseScenarioTemplateId,
): T {
  const template = getKnowledgeBaseScenarioTemplate(templateId)
  if (!template) return form

  const defaults = template.defaults
  return {
    ...form,
    type: 'document',
    name: defaults.name,
    description: defaults.description,
    indexingStrategy: {
      ...form.indexingStrategy,
      ...defaults.indexingStrategy,
    },
    chunkingConfig: {
      ...form.chunkingConfig,
      ...defaults.chunkingConfig,
    },
    questionGenerationConfig: {
      ...form.questionGenerationConfig,
      enabled: defaults.questionGeneration.enabled,
      questionCount: defaults.questionGeneration.questionCount,
    },
    wikiConfig: {
      ...form.wikiConfig,
      extractionGranularity: defaults.wikiGranularity,
    },
  }
}
