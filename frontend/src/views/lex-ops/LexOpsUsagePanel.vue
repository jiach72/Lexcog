<template>
  <section class="ops-section">
    <div class="section-bar section-bar--compact">
      <div>
        <h2>用量核查</h2>
        <p>按月查看用户、知识空间、容量和问答额度。</p>
      </div>
    </div>
    <div class="usage-toolbar">
      <t-input v-model="period" class="period-input" placeholder="YYYY-MM" />
      <t-button variant="outline" :disabled="!activeTenantReady" :loading="usageLoading" @click="emit('load')">
        <template #icon><t-icon name="search" /></template>
        查看
      </t-button>
      <t-button theme="primary" :disabled="!activeTenantReady" :loading="usageRecalculating" @click="emit('recalculate')">
        <template #icon><t-icon name="refresh" /></template>
        重算
      </t-button>
    </div>
    <div v-if="usageCounters.length" class="usage-list">
      <div v-for="counter in usageCounters" :key="counter.metric" class="usage-row">
        <div class="usage-head">
          <span>{{ usageMetricLabel(counter.metric) }}</span>
          <span class="usage-value">
            {{ formatUsageValue(counter.metric, counter.used) }} /
            {{ counter.limit > 0 ? formatUsageValue(counter.metric, counter.limit) : '不限' }}
          </span>
        </div>
        <t-progress
          :percentage="usagePercent(counter)"
          :status="progressStatus(counter)"
          :label="false"
          size="small"
        />
      </div>
    </div>
    <t-empty v-else class="small-empty" description="暂无用量记录" />
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { LexUsageCounter } from '@/api/lex-commercial'
import { formatUsageValue, usageMetricLabel, usagePercent, usageState } from './lexCommercialViewModel'

interface Props {
  usagePeriod: string
  activeTenantReady: boolean
  usageCounters: LexUsageCounter[]
  usageLoading: boolean
  usageRecalculating: boolean
}

const props = defineProps<Props>()

const emit = defineEmits<{
  'update:usagePeriod': [value: string]
  load: []
  recalculate: []
}>()

const period = computed({
  get: () => props.usagePeriod,
  set: (value: string) => emit('update:usagePeriod', value),
})

function progressStatus(counter: LexUsageCounter): 'success' | 'warning' | 'error' | 'active' {
  const state = usageState(counter)
  if (state === 'danger') return 'error'
  if (state === 'warning') return 'warning'
  return 'success'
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

.usage-toolbar {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);
}

.period-input {
  width: 108px;
}

.usage-list {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.usage-row {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding: 13px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);
}

.usage-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  font-size: 13px;
}

.usage-value {
  color: var(--td-text-color-secondary);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.small-empty {
  padding: 18px 0;
}

@media (max-width: 760px) {
  .usage-toolbar,
  .usage-list {
    grid-template-columns: 1fr;
  }

  .usage-toolbar {
    display: flex;
    flex-direction: column;
    align-items: stretch;
  }

  .period-input {
    width: 100%;
  }
}
</style>
