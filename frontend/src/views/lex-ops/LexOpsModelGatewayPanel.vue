<template>
  <section class="ops-section">
    <div class="section-bar section-bar--compact">
      <div>
        <h2>模型网关</h2>
        <p>查看选中租户的模型调用并发、队列和批量处理运行权益。</p>
      </div>
      <t-button variant="outline" :loading="loading" :disabled="!activeTenantReady" @click="emit('reload')">
        <template #icon><t-icon name="refresh" /></template>
        刷新
      </t-button>
    </div>

    <t-loading :loading="loading" text="加载模型网关权益...">
      <div v-if="capabilities && activeTenantReady" class="gateway-layout">
        <div class="gateway-summary">
          <div>
            <span class="field-label">当前套餐</span>
            <strong>{{ planLabel(capabilities.plan_code) }}</strong>
            <span>{{ subscriptionStatusLabel(capabilities.subscription_status) }}</span>
          </div>
          <div>
            <span class="field-label">运行策略</span>
            <strong>{{ modelQueuePriorityLabel(capabilities.model_queue_priority) }}队列</strong>
            <span>同一租户按 provider / model 独立排队</span>
          </div>
        </div>

        <div class="runtime-grid">
          <div v-for="item in runtimeItems" :key="item.label" class="runtime-item">
            <span>{{ item.label }}</span>
            <strong>{{ item.value }}</strong>
            <small>{{ item.hint }}</small>
          </div>
        </div>

        <div class="gateway-state">
          <div>
            <span class="field-label">平台托管模型</span>
            <t-tag size="small" variant="light" :theme="capabilities.platform_managed_models ? 'success' : 'warning'">
              {{ capabilities.platform_managed_models ? '已启用' : '未启用' }}
            </t-tag>
          </div>
          <div>
            <span class="field-label">平台托管向量库</span>
            <t-tag size="small" variant="light" :theme="capabilities.platform_managed_vector_store ? 'success' : 'warning'">
              {{ capabilities.platform_managed_vector_store ? '已启用' : '未启用' }}
            </t-tag>
          </div>
          <div>
            <span class="field-label">外部 API 托管</span>
            <t-tag size="small" variant="light" :theme="capabilities.platform_managed_external_apis ? 'success' : 'warning'">
              {{ capabilities.platform_managed_external_apis ? '已启用' : '未启用' }}
            </t-tag>
          </div>
        </div>

        <div class="gateway-note">
          <strong>处理 429 的运行逻辑</strong>
          <span>远程模型调用会按租户套餐进入并发门控和等待队列；遇到 429、网关错误或临时服务异常时按 Retry-After / 指数退避重试，连续失败后短路冷却，并在可用时切换同类备用模型。</span>
        </div>

        <div class="gateway-events">
          <div class="gateway-events__bar">
            <div>
              <strong>最近模型网关事件</strong>
              <span>包含问答和文档解析里的 429、队列满、重试、熔断和备用模型切换。</span>
            </div>
            <t-tag size="small" variant="light">{{ gatewayEvents.length }} 条</t-tag>
          </div>
          <t-loading :loading="eventsLoading" size="small" text="加载网关事件...">
            <div v-if="gatewayEvents.length" class="gateway-event-list">
              <div v-for="event in gatewayEvents" :key="event.id" class="gateway-event-row">
                <div class="gateway-event-row__head">
                  <t-tag size="small" variant="light" :theme="auditOutcomeTheme(event.outcome)">
                    {{ auditOutcomeLabel(event.outcome) }}
                  </t-tag>
                  <span>{{ event.target_type || '-' }} #{{ event.target_id || '-' }}</span>
                  <time>{{ formatLexOpsDateTime(event.created_at) }}</time>
                </div>
                <p>{{ formatAuditDetails(event.details) || '无详情' }}</p>
              </div>
            </div>
            <t-empty v-else class="small-empty" description="当前租户暂无模型网关事件记录" />
          </t-loading>
        </div>
      </div>
      <t-empty
        v-else
        class="small-empty"
        description="请先在租户运营中选择租户，或输入租户 ID 后读取。"
      />
    </t-loading>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { LexAuditLog, LexTenantCapabilities } from '@/api/lex-commercial'
import {
  auditOutcomeLabel,
  auditOutcomeTheme,
  formatAuditDetails,
  formatLexOpsDateTime,
  formatNumber,
  modelQueuePriorityLabel,
  planLabel,
  subscriptionStatusLabel,
} from './lexCommercialViewModel'

const props = defineProps<{
  activeTenantReady: boolean
  capabilities: LexTenantCapabilities | null
  loading: boolean
  eventsLoading: boolean
  gatewayEvents: LexAuditLog[]
}>()

const emit = defineEmits<{
  reload: []
}>()

const runtimeItems = computed(() => {
  const caps = props.capabilities
  if (!caps) return []
  return [
    {
      label: '问答并发',
      value: caps.model_concurrent_requests > 0 ? `${formatNumber(caps.model_concurrent_requests)} 路` : '未配置',
      hint: '同租户同时进入远程模型的请求数',
    },
    {
      label: '等待队列',
      value: caps.model_queue_depth >= 0 ? `${formatNumber(caps.model_queue_depth)} 条` : '不限制',
      hint: '并发满载后的可等待请求数',
    },
    {
      label: '队列优先级',
      value: modelQueuePriorityLabel(caps.model_queue_priority),
      hint: '用于后续分布式队列调度排序',
    },
    {
      label: '批量速度',
      value: caps.batch_embedding_chunks_per_minute > 0
        ? `${formatNumber(caps.batch_embedding_chunks_per_minute)} chunks/min`
        : '未配置',
      hint: `${formatNumber(caps.batch_embedding_workers || 0)} 个批量 worker`,
    },
  ]
})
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

.gateway-layout {
  display: grid;
  gap: 14px;
}

.gateway-summary,
.gateway-state {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.gateway-summary > div,
.gateway-state > div,
.runtime-item {
  display: grid;
  gap: 5px;
  min-width: 0;
  padding: 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);
}

.gateway-summary strong,
.runtime-item strong {
  font-size: 20px;
  line-height: 1.2;
}

.gateway-summary span,
.runtime-item small,
.gateway-note span {
  color: var(--td-text-color-secondary);
  font-size: 12px;
}

.runtime-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.field-label {
  display: block;
  color: var(--td-text-color-secondary);
  font-size: 12px;
  font-weight: 600;
}

.gateway-note {
  display: grid;
  gap: 4px;
  padding-top: 14px;
  border-top: 1px solid var(--td-component-stroke);
}

.gateway-events {
  display: grid;
  gap: 10px;
  padding-top: 14px;
  border-top: 1px solid var(--td-component-stroke);
}

.gateway-events__bar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;

  div {
    display: grid;
    gap: 3px;
  }

  span {
    color: var(--td-text-color-secondary);
    font-size: 12px;
  }
}

.gateway-event-list {
  display: grid;
  gap: 8px;
}

.gateway-event-row {
  display: grid;
  gap: 7px;
  padding: 11px 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);

  p {
    margin: 0;
    color: var(--td-text-color-secondary);
    font-size: 12px;
    line-height: 1.5;
    overflow-wrap: anywhere;
  }
}

.gateway-event-row__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  color: var(--td-text-color-secondary);
  font-size: 12px;
}

.small-empty {
  padding: 28px 0;
}

@media (max-width: 980px) {
  .runtime-grid,
  .gateway-summary,
  .gateway-state {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .section-bar {
    flex-direction: column;
    align-items: stretch;
  }

  .runtime-grid,
  .gateway-summary,
  .gateway-state {
    grid-template-columns: 1fr;
  }
}
</style>
