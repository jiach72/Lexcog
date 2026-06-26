import { listModels, type ModelConfig } from '@/api/model'

export interface TenantModelReadiness {
  platformManaged: boolean
  chatCount: number
  embeddingCount: number
  hasChat: boolean
  hasEmbedding: boolean
  /** 文档库默认开启向量/关键词检索时所需的模型是否齐备 */
  isReadyForDocumentKb: boolean
  /** 创建智能体至少需要对话模型 */
  isReadyForAgent: boolean
}

export function evaluateTenantModelReadiness(
  models: ModelConfig[],
  options?: { platformManaged?: boolean },
): TenantModelReadiness {
  const platformManaged = options?.platformManaged === true
  if (platformManaged) {
    return {
      platformManaged: true,
      chatCount: 1,
      embeddingCount: 1,
      hasChat: true,
      hasEmbedding: true,
      isReadyForDocumentKb: true,
      isReadyForAgent: true,
    }
  }
  const chatCount = models.filter((m) => m.type === 'KnowledgeQA').length
  const embeddingCount = models.filter((m) => m.type === 'Embedding').length
  const hasChat = chatCount > 0
  const hasEmbedding = embeddingCount > 0
  return {
    platformManaged: false,
    chatCount,
    embeddingCount,
    hasChat,
    hasEmbedding,
    isReadyForDocumentKb: hasChat && hasEmbedding,
    isReadyForAgent: hasChat,
  }
}

export async function fetchTenantModelReadiness(
  options?: { platformManaged?: boolean },
): Promise<TenantModelReadiness> {
  if (options?.platformManaged === true) {
    return evaluateTenantModelReadiness([], { platformManaged: true })
  }
  try {
    const models = await listModels()
    return evaluateTenantModelReadiness(models || [])
  } catch {
    return evaluateTenantModelReadiness([])
  }
}
