<template>
  <section class="ops-section">
    <div class="section-bar section-bar--compact">
      <div>
        <h2>场景模板</h2>
        <p>启用投标、研发、培训和专家经验助手模板。</p>
      </div>
    </div>
    <div class="template-toolbar">
      <t-input-number
        v-if="isPlatformOps"
        v-model="tenantId"
        theme="normal"
        :min="0"
        :step="1"
        placeholder="租户 ID"
      />
      <t-input v-model="knowledgeBaseId" clearable placeholder="知识库 ID" />
      <t-button variant="outline" :loading="templateEnablementsLoading" @click="emit('reload')">
        <template #icon><t-icon name="refresh" /></template>
        读取
      </t-button>
    </div>
    <t-empty v-if="templatesLoading && !agentTemplates.length" class="small-empty" description="模板加载中" />
    <div v-else-if="agentTemplates.length" class="template-list template-list--grid">
      <div v-for="template in agentTemplates" :key="template.code" class="template-row">
        <div class="template-main">
          <div class="template-icon">
            <t-icon :name="template.icon || 'app'" />
          </div>
          <div>
            <div class="template-title-line">
              <span class="template-title">{{ template.name }}</span>
              <t-tag
                v-if="templateEnablementFor(template.code)"
                size="small"
                variant="light"
                theme="success"
              >
                {{ agentTemplateStatusLabel(templateEnablementFor(template.code)?.status) }}
              </t-tag>
            </div>
            <p>{{ template.description }}</p>
            <div class="template-meta">
              <span>{{ template.category || '-' }}</span>
              <span>{{ (template.recommended_kb_types || []).join(' / ') || '通用知识库' }}</span>
            </div>
            <div v-if="templateEnablementFor(template.code)?.agent_id" class="template-binding">
              <t-icon name="user-circle" />
              <span>智能体</span>
              <span class="mono">{{ templateEnablementFor(template.code)?.agent_id }}</span>
            </div>
            <div v-if="templateEnablementFor(template.code)?.knowledge_base_id" class="template-binding">
              <t-icon name="folder" />
              <span>知识库</span>
              <span class="mono">{{ templateEnablementFor(template.code)?.knowledge_base_id }}</span>
            </div>
          </div>
        </div>
        <div v-if="template.acceptance_questions?.length" class="template-questions">
          <span v-for="question in template.acceptance_questions.slice(0, 2)" :key="question">
            {{ question }}
          </span>
        </div>
        <t-button
          size="small"
          theme="primary"
          variant="outline"
          :loading="templateEnablingCode === template.code"
          @click="emit('enable', template.code)"
        >
          {{ templateEnablementFor(template.code)?.agent_id ? '重新启用' : '启用' }}
        </t-button>
      </div>
    </div>
    <t-empty v-else class="small-empty" description="暂无模板" />
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { LexAgentTemplate, LexAgentTemplateEnablement } from '@/api/lex-commercial'
import { agentTemplateStatusLabel, findTemplateEnablementFor } from './lexCommercialViewModel'

interface Props {
  isPlatformOps: boolean
  templateTenantId: number | null
  templateKnowledgeBaseId: string
  templatesLoading: boolean
  templateEnablementsLoading: boolean
  templateEnablingCode: string
  agentTemplates: LexAgentTemplate[]
  agentTemplateEnablements: LexAgentTemplateEnablement[]
}

const props = defineProps<Props>()

const emit = defineEmits<{
  'update:templateTenantId': [value: number | null]
  'update:templateKnowledgeBaseId': [value: string]
  reload: []
  enable: [templateCode: string]
}>()

const tenantId = computed({
  get: () => props.templateTenantId,
  set: (value: number | string | null | undefined) => {
    const num = Number(value)
    emit('update:templateTenantId', Number.isFinite(num) && num > 0 ? num : null)
  },
})

const knowledgeBaseId = computed({
  get: () => props.templateKnowledgeBaseId,
  set: (value: string) => emit('update:templateKnowledgeBaseId', value),
})

function templateEnablementFor(templateCode: string) {
  return findTemplateEnablementFor(templateCode, props.templateKnowledgeBaseId.trim(), props.agentTemplateEnablements)
}
</script>

<style scoped lang="less">
.ops-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);
}

.section-bar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 14px;

  h2 {
    margin: 0;
    font-size: 16px;
    font-weight: 650;
  }

  p {
    margin: 3px 0 0;
    color: var(--td-text-color-secondary);
    font-size: 13px;
  }
}

.section-bar--compact {
  margin-bottom: 0;
}

.template-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);

  :deep(.t-input),
  :deep(.t-input-number) {
    width: 180px;
  }
}

.template-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.template-list--grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.template-row {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 12px 13px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);
}

.template-main {
  display: grid;
  grid-template-columns: 34px minmax(0, 1fr);
  gap: 10px;
}

.template-icon {
  width: 34px;
  height: 34px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);
  color: var(--td-brand-color);
}

.template-title-line {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.template-title {
  color: var(--td-text-color-primary);
  font-size: 13px;
  font-weight: 600;
}

.template-main p {
  margin: 4px 0 0;
  color: var(--td-text-color-secondary);
  font-size: 12px;
  line-height: 1.5;
}

.template-meta,
.template-questions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  color: var(--td-text-color-placeholder);
  font-size: 12px;
}

.template-binding {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  margin-top: 6px;
  color: var(--td-text-color-secondary);
  font-size: 12px;

  .mono {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.template-questions span {
  padding: 4px 7px;
  border-radius: 6px;
  background: var(--td-bg-color-secondarycontainer);
  color: var(--td-text-color-secondary);
  line-height: 1.35;
}

.mono {
  font-family: var(--td-font-family-mono, ui-monospace, SFMono-Regular, Menlo, Consolas, monospace);
  font-size: 12px;
}

.small-empty {
  padding: 18px 0;
}

@media (max-width: 760px) {
  .template-toolbar {
    flex-direction: column;
    align-items: stretch;

    :deep(.t-input),
    :deep(.t-input-number),
    :deep(.t-button) {
      width: 100%;
    }
  }

  .template-list--grid {
    grid-template-columns: 1fr;
  }
}
</style>
