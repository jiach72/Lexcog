import assert from 'node:assert/strict'
import test from 'node:test'

import {
  KB_SCENARIO_TEMPLATES,
  applyKnowledgeBaseScenarioTemplate,
  getKnowledgeBaseScenarioTemplate,
} from './kbScenarioTemplates.ts'

function baseForm() {
  return {
    type: 'document',
    name: '',
    description: '',
    modelConfig: {
      llmModelId: 'llm-current',
      embeddingModelId: 'embedding-current',
      wikiSynthesisModelId: 'wiki-current',
    },
    storageProvider: 'cos',
    vectorStoreId: 'vs-current',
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
      tokenLimit: 0,
      languages: [],
    },
    questionGenerationConfig: {
      enabled: true,
      questionCount: 3,
    },
    wikiConfig: {
      synthesisModelId: '',
      maxPagesPerIngest: 0,
      extractionGranularity: 'standard',
    },
  }
}

test('exposes the four fixed knowledge-space scenario templates', () => {
  assert.deepEqual(
    KB_SCENARIO_TEMPLATES.map((template) => template.id),
    ['policy', 'product', 'support', 'legal'],
  )
  assert.equal(getKnowledgeBaseScenarioTemplate('support')?.title, '客服知识')
})

test('applies support template as a document knowledge space, not a FAQ type switch', () => {
  const result = applyKnowledgeBaseScenarioTemplate(baseForm(), 'support')

  assert.equal(result.type, 'document')
  assert.equal(result.name, '客服知识空间')
  assert.equal(result.indexingStrategy.vectorEnabled, true)
  assert.equal(result.indexingStrategy.keywordEnabled, true)
  assert.equal(result.questionGenerationConfig.enabled, true)
})

test('applies legal template with source-friendly wiki extraction and preserves external bindings', () => {
  const result = applyKnowledgeBaseScenarioTemplate(baseForm(), 'legal')

  assert.equal(result.name, '合同法务知识空间')
  assert.equal(result.indexingStrategy.wikiEnabled, true)
  assert.equal(result.wikiConfig.extractionGranularity, 'focused')
  assert.equal(result.modelConfig.llmModelId, 'llm-current')
  assert.equal(result.modelConfig.embeddingModelId, 'embedding-current')
  assert.equal(result.storageProvider, 'cos')
  assert.equal(result.vectorStoreId, 'vs-current')
})
