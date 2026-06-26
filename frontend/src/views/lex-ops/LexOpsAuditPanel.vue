<template>
  <section class="ops-section">
    <div class="section-bar section-bar--compact">
      <div>
        <h2>商业审计</h2>
        <p>查询企业咨询、套餐调整、问答、引用和权限变更事件。</p>
      </div>
    </div>
    <div class="ops-filterbar audit-filters">
      <t-input-number
        v-if="isPlatformOps"
        :model-value="auditTenantId"
        theme="normal"
        :min="0"
        :step="1"
        placeholder="租户 ID"
        @update:model-value="(value: string | number | undefined) => emit('update:auditTenantId', toPositiveNumberOrNull(value))"
      />
      <t-select
        :model-value="auditAction"
        clearable
        placeholder="动作"
        data-testid="lex-audit-action-filter"
        :options="auditActionOptions"
        @change="(value: string | number | boolean | undefined) => emit('update:auditAction', String(value || ''))"
      />
      <t-select
        :model-value="auditOutcome"
        clearable
        placeholder="结果"
        data-testid="lex-audit-outcome-filter"
        :options="auditOutcomeOptions"
        @change="(value: string | number | boolean | undefined) => emit('update:auditOutcome', String(value || ''))"
      />
      <t-input
        :model-value="auditActor"
        clearable
        placeholder="用户 ID"
        data-testid="lex-audit-actor-filter"
        @update:model-value="(value: string | number | undefined) => emit('update:auditActor', String(value || ''))"
      />
      <t-select
        :model-value="auditTargetType"
        clearable
        placeholder="目标类型"
        :options="auditTargetTypeOptions"
        @change="(value: string | number | boolean | undefined) => emit('update:auditTargetType', String(value || ''))"
      />
      <t-input
        :model-value="auditTargetId"
        clearable
        placeholder="目标 ID / 文档 ID"
        @update:model-value="(value: string | number | undefined) => emit('update:auditTargetId', String(value || ''))"
      />
      <t-button variant="outline" @click="emit('gatewayShortcut')">
        <template #icon><t-icon name="filter" /></template>
        模型网关异常
      </t-button>
      <t-button theme="primary" :loading="auditLoading" class="query-button" @click="emit('reload')">
        <template #icon><t-icon name="search" /></template>
        查询
      </t-button>
    </div>
    <div v-if="auditLogs.length" class="audit-list">
      <div v-for="entry in auditLogs" :key="entry.id" class="audit-row">
        <div class="audit-main">
          <span class="audit-action">{{ lexAuditActionLabel(entry.action) }}</span>
          <span class="audit-target">{{ entry.target_type || '-' }} #{{ entry.target_id || '-' }}</span>
          <span class="mono">{{ formatLexOpsDateTime(entry.created_at) }}</span>
        </div>
        <div class="audit-meta">
          <t-tag size="small" variant="light" :theme="auditOutcomeTheme(entry.outcome)">
            {{ auditOutcomeLabel(entry.outcome) }}
          </t-tag>
          <span>租户 {{ entry.tenant_id }}</span>
          <span>{{ entry.actor_user_id || 'system' }}</span>
        </div>
        <p v-if="formatAuditDetails(entry.details)" class="audit-details">
          {{ formatAuditDetails(entry.details) }}
        </p>
      </div>
      <div class="section-footer section-footer--compact">
        <span v-if="auditCursor">还有更早审计可继续加载。</span>
        <span v-else>已显示当前筛选下的最新审计。</span>
        <t-button
          size="small"
          variant="text"
          :disabled="!auditCursor || auditLoading"
          :loading="loadingMoreAudit"
          @click="emit('loadMore')"
        >
          加载更多
        </t-button>
      </div>
    </div>
    <t-empty v-else class="small-empty" description="暂无商业审计" />
  </section>
</template>

<script setup lang="ts">
import type { LexAuditLog } from '@/api/lex-commercial'
import { auditOutcomeLabel, auditOutcomeTheme, formatAuditDetails, lexAuditActionLabel, formatLexOpsDateTime, toPositiveNumberOrNull } from './lexCommercialViewModel'

interface Props {
  isPlatformOps: boolean
  auditTenantId: number | null
  auditAction: string
  auditOutcome: string
  auditActor: string
  auditTargetType: string
  auditTargetId: string
  auditLoading: boolean
  loadingMoreAudit: boolean
  auditCursor: number
  auditLogs: LexAuditLog[]
}

defineProps<Props>()

const emit = defineEmits<{
  'update:auditTenantId': [value: number | null]
  'update:auditAction': [value: string]
  'update:auditOutcome': [value: string]
  'update:auditActor': [value: string]
  'update:auditTargetType': [value: string]
  'update:auditTargetId': [value: string]
  gatewayShortcut: []
  reload: []
  loadMore: []
}>()

const auditActionOptions = [
  { label: lexAuditActionLabel('lex.lead_submitted'), value: 'lex.lead_submitted' },
  { label: lexAuditActionLabel('lex.plan_changed'), value: 'lex.plan_changed' },
  { label: lexAuditActionLabel('lex.qa_asked'), value: 'lex.qa_asked' },
  { label: lexAuditActionLabel('lex.answer_feedback_submitted'), value: 'lex.answer_feedback_submitted' },
  { label: lexAuditActionLabel('lex.citation_viewed'), value: 'lex.citation_viewed' },
  { label: lexAuditActionLabel('lex.permission_changed'), value: 'lex.permission_changed' },
  { label: lexAuditActionLabel('lex.document_downloaded'), value: 'lex.document_downloaded' },
  { label: lexAuditActionLabel('lex.export_created'), value: 'lex.export_created' },
  { label: lexAuditActionLabel('lex.model_called'), value: 'lex.model_called' },
  { label: lexAuditActionLabel('lex.model_gateway_event'), value: 'lex.model_gateway_event' },
  { label: lexAuditActionLabel('lex.connector_synced'), value: 'lex.connector_synced' },
  { label: lexAuditActionLabel('lex.admin_impersonated'), value: 'lex.admin_impersonated' },
  { label: lexAuditActionLabel('lex.agent_template_enabled'), value: 'lex.agent_template_enabled' },
]

const auditOutcomeOptions = [
  { label: auditOutcomeLabel('success'), value: 'success' },
  { label: auditOutcomeLabel('denied'), value: 'denied' },
  { label: auditOutcomeLabel('failed'), value: 'failed' },
]

const auditTargetTypeOptions = [
  { label: '文档', value: 'knowledge' },
  { label: '知识空间', value: 'knowledge_base' },
  { label: '会话', value: 'session' },
  { label: '订单', value: 'addon_order' },
  { label: '租户', value: 'tenant' },
]

</script>

<style scoped lang="less">
.ops-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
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

.ops-filterbar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 2px;
  padding: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);

  :deep(.t-input),
  :deep(.t-select),
  :deep(.t-input-number) {
    width: 172px;
  }
}

.query-button {
  min-width: 84px;
}

.audit-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.audit-row {
  padding: 14px 15px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);
}

.audit-main {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.audit-action {
  font-size: 13px;
  font-weight: 600;
  color: var(--td-text-color-primary);
}

.audit-target,
.audit-details {
  color: var(--td-text-color-secondary);
  font-size: 12px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.audit-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
  color: var(--td-text-color-secondary);
  font-size: 12px;
}

.audit-details {
  margin: 8px 0 0;
}

.mono {
  font-family: var(--td-font-family-mono, ui-monospace, SFMono-Regular, Menlo, Consolas, monospace);
  font-size: 12px;
}

.section-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding-top: 12px;
  color: var(--td-text-color-secondary);
  font-size: 12px;
}

.section-footer--compact {
  padding-top: 4px;
}

.small-empty {
  padding: 18px 0;
}

@media (max-width: 760px) {
  .ops-filterbar {
    flex-direction: column;
    align-items: stretch;

    :deep(.t-input),
    :deep(.t-select),
    :deep(.t-input-number),
    .query-button {
      width: 100%;
    }
  }
}
</style>

