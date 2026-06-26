<template>
  <section class="ops-section tenant-context-section">
    <div class="section-bar section-bar--compact">
      <div>
        <h2>当前租户</h2>
        <p>从租户列表点“管理”后，这里会承接订阅、权限、用量和审计操作。</p>
      </div>
      <div class="tenant-context-actions" v-if="selectedTenant">
        <t-button size="small" variant="outline" @click="emit('navigate', 'subscription')">订阅</t-button>
        <t-button size="small" variant="outline" @click="emit('navigate', 'usage')">用量</t-button>
        <t-button size="small" variant="outline" @click="emit('navigate', 'permissions')">权限</t-button>
        <t-button size="small" variant="outline" @click="emit('navigate', 'templates')">模板</t-button>
        <t-button size="small" variant="outline" @click="emit('navigate', 'feedback')">反馈</t-button>
        <t-button size="small" variant="outline" @click="emit('navigate', 'audit')">审计</t-button>
      </div>
    </div>
    <div v-if="selectedTenant" class="tenant-context-grid">
      <div class="tenant-context-main">
        <div class="tenant-context-title">
          <span class="tenant-context-name">{{ selectedTenant.tenant_name || `租户 ${selectedTenant.tenant_id}` }}</span>
          <t-tag size="small" variant="light">{{ planLabel(selectedTenant.plan_code) }}</t-tag>
          <t-tag size="small" variant="light">{{ subscriptionStatusLabel(selectedTenant.subscription_status || selectedTenant.tenant_status) }}</t-tag>
        </div>
        <div class="tenant-context-meta">
          <span>ID {{ selectedTenant.tenant_id }}</span>
          <span>{{ selectedTenant.users_used }} 用户</span>
          <span>{{ selectedTenant.knowledge_spaces }} 空间</span>
          <span>{{ selectedTenant.documents_count || 0 }} 文档</span>
          <span>{{ selectedTenant.qa_count }} 问答</span>
          <span>{{ formatUsageValue('storage_bytes', selectedTenant.storage_bytes || selectedTenant.storage_used) }}</span>
        </div>
      </div>
      <div class="tenant-context-side">
        <span class="mono">更新于 {{ formatLexOpsDateTime(selectedTenant.updated_at) }}</span>
        <t-button size="small" variant="text" @click="emit('clearTenant')">清空</t-button>
        <t-button size="small" variant="text" @click="emit('reloadTenant')">刷新</t-button>
        <t-button size="small" variant="text" @click="emit('copyTenantLink')">
          <template #icon><t-icon :icon="LinkIcon" /></template>
          复制链接
        </t-button>
      </div>
    </div>
    <t-empty v-else class="small-empty" description="先从租户列表选一个租户" />
  </section>

  <div class="ops-layout ops-layout--workspace">
    <div class="ops-main">
      <section class="ops-section leads-section">
        <div class="section-bar">
          <div>
            <h2>租户列表</h2>
            <p>按当前统计周期查看租户套餐、状态和核心用量。</p>
          </div>
          <div class="tenant-filters">
            <t-input
              v-model="tenantKeyword"
              clearable
              placeholder="租户名称 / 描述"
              class="filter-input"
              @enter="emit('reloadTenants')"
              @clear="emit('reloadTenants')"
            />
            <t-select
              v-model="tenantPlan"
              clearable
              placeholder="套餐"
              class="filter-select"
              :options="planOptions"
              @change="emit('reloadTenants')"
            />
            <t-select
              v-model="tenantStatus"
              clearable
              placeholder="状态"
              class="filter-select"
              :options="subscriptionStatusOptions"
              @change="emit('reloadTenants')"
            />
            <t-input v-model="period" class="period-input" placeholder="YYYY-MM" @enter="emit('reloadTenants')" />
            <t-button theme="primary" :loading="tenantsLoading" @click="emit('reloadTenants')">
              查询
            </t-button>
          </div>
        </div>

        <div class="data-table-shell tenants-table-shell">
          <t-table
            row-key="tenant_id"
            :data="tenants"
            :columns="tenantColumns"
            :loading="tenantsLoading"
            :on-row-click="handleTenantRowClick"
            :row-class-name="tenantRowClassName"
            size="medium"
            hover
            :empty="'暂无租户'"
          >
            <template #tenant="{ row }">
              <div class="lead-cell">
                <span class="lead-name">{{ row.tenant_name || `租户 ${row.tenant_id}` }}</span>
                <span class="lead-meta">ID {{ row.tenant_id }}</span>
              </div>
            </template>
            <template #plan_code="{ row }">
              <t-tag size="small" variant="light">{{ planLabel(row.plan_code) }}</t-tag>
            </template>
            <template #subscription_status="{ row }">
              <t-tag size="small" variant="light">{{ subscriptionStatusLabel(row.subscription_status || row.tenant_status) }}</t-tag>
            </template>
            <template #usage="{ row }">
              <div class="tenant-usage-cell">
                <span>{{ row.users_used }} 用户</span>
                <span>{{ row.knowledge_spaces }} 空间</span>
                <span>{{ row.documents_count || 0 }} 文档</span>
                <span>{{ row.qa_count }} 问答</span>
                <span>{{ formatUsageValue('storage_bytes', row.storage_bytes || row.storage_used) }}</span>
              </div>
            </template>
            <template #updated_at="{ row }">
              <span class="mono">{{ formatLexOpsDateTime(row.updated_at) }}</span>
            </template>
            <template #operation="{ row }">
              <t-button size="small" variant="text" @click.stop="emit('selectTenant', row)">
                管理
              </t-button>
            </template>
          </t-table>
        </div>
        <div class="section-footer tenant-footer">
          <span v-if="tenantCursor">还有更早租户可继续加载。</span>
          <span v-else>已显示当前筛选下的最新租户。</span>
          <t-button
            size="small"
            variant="text"
            :disabled="!tenantCursor || tenantsLoading"
            :loading="loadingMoreTenants"
            @click="emit('loadMoreTenants')"
          >
            加载更多
          </t-button>
        </div>
      </section>
    </div>
    <aside class="ops-side ops-side--workspace">
      <section class="ops-section leads-section">
        <div class="section-bar">
          <div>
            <h2>线索管理</h2>
            <p>来自官网企业咨询入口的线索，支持状态、跟进人与备注更新。</p>
          </div>
          <div class="lead-filters">
            <t-input
              v-model="leadKeyword"
              clearable
              placeholder="公司 / 姓名 / 邮箱"
              class="filter-input"
              @enter="emit('reloadLeads')"
              @clear="emit('reloadLeads')"
            />
            <t-select
              v-model="leadStatus"
              clearable
              placeholder="状态"
              class="filter-select"
              :options="leadStatusOptions"
              @change="emit('reloadLeads')"
            />
            <t-select
              v-model="leadPlan"
              clearable
              placeholder="套餐"
              class="filter-select"
              :options="planOptions"
              @change="emit('reloadLeads')"
            />
            <t-button theme="primary" :loading="leadsLoading" @click="emit('reloadLeads')">
              查询
            </t-button>
          </div>
        </div>

        <div class="data-table-shell">
          <t-table
            row-key="id"
            :data="leads"
            :columns="leadColumns"
            :loading="leadsLoading"
            size="medium"
            hover
            :empty="'暂无线索'"
          >
            <template #lead="{ row }">
              <div class="lead-cell">
                <span class="lead-name">{{ row.name }}</span>
                <span class="lead-meta">{{ row.company }}</span>
                <span class="lead-meta">{{ row.email }}</span>
              </div>
            </template>
            <template #interested_plan="{ row }">
              <t-tag size="small" variant="light">{{ planLabel(row.interested_plan) }}</t-tag>
            </template>
            <template #status="{ row }">
              <t-select
                :model-value="row.status"
                size="small"
                class="inline-select"
                :options="leadStatusOptions"
                :loading="leadSavingId === row.id"
                @change="(value: string | number) => emit('saveLead', row, { status: String(value || '') })"
              />
            </template>
            <template #created_at="{ row }">
              <span class="mono">{{ formatLexOpsDateTime(row.created_at) }}</span>
            </template>
            <template #operation="{ row }">
              <t-button size="small" variant="text" @click="emit('openLead', row)">
                处理
              </t-button>
            </template>
          </t-table>
        </div>
        <div class="section-footer">
          <span v-if="leadCursor">还有更早线索可继续加载。</span>
          <span v-else>已显示当前筛选下的最新线索。</span>
          <t-button
            size="small"
            variant="text"
            :disabled="!leadCursor || leadsLoading"
            :loading="loadingMoreLeads"
            @click="emit('loadMoreLeads')"
          >
            加载更多
          </t-button>
        </div>
      </section>
    </aside>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { LinkIcon } from 'tdesign-icons-vue-next'
import type { PrimaryTableCol, RowEventContext, TableRowData } from 'tdesign-vue-next/es/table/type'
import type { LexLead, LexTenantOverview, UpdateLexLeadPayload } from '@/api/lex-commercial'
import type { LexOpsTab } from './useLexOpsWorkspace'
import {
  formatLexOpsDateTime,
  formatUsageValue,
  planLabel,
  subscriptionStatusLabel,
} from './lexCommercialViewModel'

interface LeadFiltersState {
  keyword: string
  status: string
  plan: string
}

interface TenantFiltersState {
  keyword: string
  plan: string
  status: string
}

interface Props {
  selectedTenant: LexTenantOverview | null
  tenants: LexTenantOverview[]
  tenantFilters: TenantFiltersState
  tenantCursor: number
  tenantsLoading: boolean
  loadingMoreTenants: boolean
  leads: LexLead[]
  leadFilters: LeadFiltersState
  leadCursor: number
  leadsLoading: boolean
  loadingMoreLeads: boolean
  leadSavingId: number | null
  usagePeriod: string
  planOptions: { label: string; value: string }[]
  subscriptionStatusOptions: { label: string; value: string }[]
  leadStatusOptions: { label: string; value: string }[]
  tenantColumns: PrimaryTableCol<TableRowData>[]
  leadColumns: PrimaryTableCol<TableRowData>[]
  tenantRowClassName: (ctx: { row: LexTenantOverview }) => string
}

const props = defineProps<Props>()

const emit = defineEmits<{
  'update:tenantKeyword': [value: string]
  'update:tenantPlan': [value: string]
  'update:tenantStatus': [value: string]
  'update:leadKeyword': [value: string]
  'update:leadStatus': [value: string]
  'update:leadPlan': [value: string]
  'update:usagePeriod': [value: string]
  navigate: [tab: LexOpsTab]
  clearTenant: []
  reloadTenant: []
  copyTenantLink: []
  reloadTenants: []
  loadMoreTenants: []
  tenantRowClick: [ctx: RowEventContext<LexTenantOverview>]
  selectTenant: [tenant: LexTenantOverview]
  reloadLeads: []
  loadMoreLeads: []
  saveLead: [lead: LexLead, patch: UpdateLexLeadPayload]
  openLead: [lead: LexLead]
}>()

const tenantKeyword = computed({
  get: () => props.tenantFilters.keyword,
  set: (value: string) => emit('update:tenantKeyword', value),
})

const tenantPlan = computed({
  get: () => props.tenantFilters.plan,
  set: (value: string) => emit('update:tenantPlan', value || ''),
})

const tenantStatus = computed({
  get: () => props.tenantFilters.status,
  set: (value: string) => emit('update:tenantStatus', value || ''),
})

const leadKeyword = computed({
  get: () => props.leadFilters.keyword,
  set: (value: string) => emit('update:leadKeyword', value),
})

const leadStatus = computed({
  get: () => props.leadFilters.status,
  set: (value: string) => emit('update:leadStatus', value || ''),
})

const leadPlan = computed({
  get: () => props.leadFilters.plan,
  set: (value: string) => emit('update:leadPlan', value || ''),
})

const period = computed({
  get: () => props.usagePeriod,
  set: (value: string) => emit('update:usagePeriod', value),
})

function handleTenantRowClick(ctx: RowEventContext<LexTenantOverview>) {
  emit('tenantRowClick', ctx)
}
</script>

<style scoped lang="less">
.ops-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 390px;
  gap: 18px;
  align-items: start;
}

.ops-layout--workspace {
  grid-template-columns: minmax(520px, 1.05fr) minmax(420px, 0.95fr);
}

.ops-main,
.ops-side--workspace,
.leads-section {
  min-width: 0;
}

.tenant-context-section {
  margin-bottom: 18px;
}

.tenant-context-grid {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.tenant-context-main {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.tenant-context-title,
.tenant-context-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.tenant-context-name {
  color: var(--td-text-color-primary);
  font-size: 14px;
  font-weight: 650;
}

.tenant-context-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 12px;
  color: var(--td-text-color-secondary);
  font-size: 12px;
}

.tenant-context-side {
  flex: none;
  display: flex;
  align-items: center;
  gap: 8px;
  justify-content: flex-end;
  flex-wrap: wrap;
  color: var(--td-text-color-secondary);
  font-size: 12px;
}

.ops-side {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.ops-section {
  box-sizing: border-box;
  padding: 18px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);
}

.section-bar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 18px;
  margin-bottom: 16px;

  h2 {
    margin: 0 0 5px;
    font-size: 17px;
    font-weight: 600;
  }

  p {
    margin: 0;
    color: var(--td-text-color-secondary);
    font-size: 13px;
    line-height: 1.5;
  }
}

.section-bar--compact {
  margin-bottom: 14px;
}

.lead-filters,
.tenant-filters {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  flex-wrap: wrap;
  padding: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);
}

.filter-input {
  width: 210px;
}

.filter-select {
  width: 132px;
}

.period-input {
  width: 96px;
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

.data-table-shell :deep(.tenant-row--selected td) {
  background: var(--td-brand-color-1);
}

.data-table-shell :deep(.t-table tbody tr) {
  cursor: pointer;
}

.lead-cell {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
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

.tenant-usage-cell {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 10px;
  color: var(--td-text-color-secondary);
  font-size: 12px;
}

.inline-select {
  width: 116px;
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

.small-empty {
  padding: 18px 0;
}

@media (max-width: 1180px) {
  .ops-layout,
  .ops-layout--workspace {
    grid-template-columns: 1fr;
  }

  .ops-side {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 760px) {
  .section-bar,
  .tenant-context-grid {
    flex-direction: column;
  }

  .tenant-context-side {
    justify-content: flex-start;
  }

  .lead-filters,
  .tenant-filters,
  .filter-input,
  .filter-select,
  .ops-side {
    width: 100%;
  }

  .lead-filters,
  .tenant-filters,
  .ops-side {
    display: flex;
    flex-direction: column;
  }
}
</style>
