<template>
  <section class="ops-section">
    <div class="section-bar section-bar--compact">
      <div>
        <h2>订单管理</h2>
        <p>统一处理套餐升级、顾问处理和扩容包订单，确认、拒绝、退款都会留下商业审计记录。</p>
      </div>
      <t-button size="small" variant="outline" :loading="ordersLoading" @click="emit('reload')">
        <template #icon><t-icon name="refresh" /></template>
        刷新订单
      </t-button>
    </div>

    <div class="order-filters">
      <t-input-number
        v-model="tenantId"
        theme="normal"
        :min="1"
        :step="1"
        clearable
        placeholder="租户 ID"
        class="tenant-input"
        @enter="emit('reload')"
      />
      <t-select
        v-model="orderType"
        clearable
        placeholder="订单类型"
        class="filter-select"
        :options="orderTypeOptions"
        @change="emit('reload')"
      />
      <t-select
        v-model="status"
        clearable
        placeholder="订单状态"
        class="filter-select"
        :options="orderStatusOptions"
        @change="emit('reload')"
      />
      <t-button theme="primary" :loading="ordersLoading" @click="emit('reload')">查询</t-button>
    </div>

    <div class="data-table-shell orders-table-shell">
      <t-table
        row-key="id"
        :data="orders"
        :columns="orderColumns"
        :loading="ordersLoading"
        size="medium"
        hover
        :empty="'暂无订单'"
      >
        <template #order="{ row }">
          <button type="button" class="lead-cell lead-cell-button" @click="emit('openOrder', row)">
            <span class="lead-name">#{{ row.id }} {{ orderItemLabel(row, addonProducts) }}</span>
            <span class="lead-meta">租户 {{ row.tenant_id }}</span>
          </button>
        </template>
        <template #order_type="{ row }">
          <t-tag size="small" variant="light" :theme="orderTypeTheme(row.order_type)">
            {{ orderTypeLabel(row.order_type) }}
          </t-tag>
        </template>
        <template #amount="{ row }">
          <span>{{ formatCurrency(row.amount_cents) }}</span>
        </template>
        <template #status="{ row }">
          <t-tag size="small" variant="light" :theme="addonOrderStatusTheme(row.status)">
            {{ addonOrderStatusLabel(row.status) }}
          </t-tag>
        </template>
        <template #created_at="{ row }">
          <span class="mono">{{ formatLexOpsDateTime(row.created_at) }}</span>
        </template>
        <template #operation="{ row }">
          <t-button size="small" variant="text" @click="emit('openOrder', row)">
            详情
          </t-button>
        </template>
      </t-table>
    </div>
    <div class="section-footer">
      <span v-if="orderCursor">还有更早订单可继续加载。</span>
      <span v-else>已显示当前筛选下的最新订单。</span>
      <t-button
        size="small"
        variant="text"
        :disabled="!orderCursor || ordersLoading"
        :loading="loadingMoreOrders"
        @click="emit('loadMore')"
      >
        加载更多
      </t-button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { PrimaryTableCol, TableRowData } from 'tdesign-vue-next/es/table/type'
import type { LexAddonOrder, LexAddonProduct } from '@/api/lex-commercial'
import {
  addonOrderStatusLabel,
  addonOrderStatusTheme,
  formatCurrency,
  formatLexOpsDateTime,
  orderItemLabel,
  orderTypeLabel,
  orderTypeTheme,
} from './lexCommercialViewModel'

interface OrderFiltersState {
  tenant_id: number | null
  order_type: string
  status: string
}

interface Props {
  orders: LexAddonOrder[]
  addonProducts: LexAddonProduct[]
  orderFilters: OrderFiltersState
  orderCursor: number
  ordersLoading: boolean
  loadingMoreOrders: boolean
  orderTypeOptions: { label: string; value: string }[]
  orderStatusOptions: { label: string; value: string }[]
  orderColumns: PrimaryTableCol<TableRowData>[]
}

const props = defineProps<Props>()

const emit = defineEmits<{
  'update:tenantId': [value: number | null]
  'update:orderType': [value: string]
  'update:status': [value: string]
  reload: []
  loadMore: []
  openOrder: [order: LexAddonOrder]
}>()

const tenantId = computed({
  get: () => props.orderFilters.tenant_id,
  set: (value: number | string | null | undefined) => {
    const num = Number(value)
    emit('update:tenantId', Number.isFinite(num) && num > 0 ? num : null)
  },
})

const orderType = computed({
  get: () => props.orderFilters.order_type,
  set: (value: string) => emit('update:orderType', value || ''),
})

const status = computed({
  get: () => props.orderFilters.status,
  set: (value: string) => emit('update:status', value || ''),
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

.section-bar--compact {
  margin-bottom: 0;
}

.order-filters {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);
}

.tenant-input {
  flex: 1;
}

.filter-select {
  width: 132px;
}

.data-table-shell {
  overflow-x: auto;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);

  &:deep(thead th) {
    background: var(--td-bg-color-secondarycontainer) !important;
    font-size: 13px;
    font-weight: 600;
  }

  &:deep(.t-table td),
  &:deep(.t-table th) {
    vertical-align: middle;
  }
}

.orders-table-shell {
  margin-top: 0;
}

.lead-cell {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.lead-cell-button {
  width: 100%;
  padding: 0;
  color: inherit;
  text-align: left;
  background: transparent;
  border: 0;
  cursor: pointer;
}

.lead-cell-button:hover .lead-name {
  color: var(--td-brand-color);
}

.lead-name {
  color: var(--td-text-color-primary);
  font-weight: 600;
}

.lead-meta {
  overflow: hidden;
  color: var(--td-text-color-secondary);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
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
  color: var(--td-text-color-secondary);
  font-size: 12px;
}

@media (max-width: 760px) {
  .section-bar,
  .order-filters {
    flex-direction: column;
    align-items: stretch;
  }

  .tenant-input,
  .filter-select {
    width: 100%;
  }
}
</style>
