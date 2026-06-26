<template>
  <div class="lex-ops-page">
    <div class="lex-ops-header">
      <div>
        <span class="ops-kicker">{{ activeTabMeta.group }}</span>
        <h1>{{ activeTabMeta.label }}</h1>
        <p>{{ activeTabMeta.description }}</p>
      </div>
      <div class="header-actions">
        <t-button variant="outline" :loading="opsDashboardLoading" @click="loadOpsDashboard">
          <template #icon><t-icon name="chart-bar" /></template>
          刷新看板
        </t-button>
        <t-button
          v-if="isPlatformOps && activeTab === 'workspace'"
          variant="outline"
          :loading="exportingLeads"
          @click="exportFilteredLeads"
        >
          <template #icon><t-icon name="download" /></template>
          导出线索
        </t-button>
        <t-button
          v-if="isPlatformOps && activeTab === 'workspace'"
          variant="outline"
          :loading="leadsLoading"
          @click="reloadLeads"
        >
          <template #icon><t-icon name="refresh" /></template>
          刷新线索
        </t-button>
      </div>
    </div>

    <div class="ops-statusbar">
      <div class="ops-status-main">
        <span class="ops-status-label">当前范围</span>
        <strong>{{ tenantContextLabel }}</strong>
        <span v-if="tenantContextMeta">{{ tenantContextMeta }}</span>
      </div>
      <div class="ops-status-actions">
        <span>周期 {{ usagePeriod }}</span>
        <template v-if="selectedTenant">
          <t-button size="small" variant="outline" @click="activeTab = 'subscription'">订阅</t-button>
          <t-button size="small" variant="outline" @click="activeTab = 'usage'">用量</t-button>
          <t-button size="small" variant="outline" @click="activeTab = 'modelGateway'">模型网关</t-button>
          <t-button size="small" variant="outline" @click="activeTab = 'permissions'">权限</t-button>
          <t-button size="small" variant="outline" @click="activeTab = 'templates'">模板</t-button>
          <t-button size="small" variant="outline" @click="activeTab = 'feedback'">反馈</t-button>
          <t-button size="small" variant="outline" @click="activeTab = 'audit'">审计</t-button>
          <t-button size="small" variant="text" @click="copyTenantLink">
            <template #icon><t-icon :icon="LinkIcon" /></template>
            复制链接
          </t-button>
        </template>
      </div>
    </div>

    <nav class="ops-nav-groups" aria-label="运营后台导航">
      <section v-for="group in visibleTabGroups" :key="group.label" class="ops-nav-group">
        <span>{{ group.label }}</span>
        <button
          v-for="item in group.items"
          :key="item.value"
          type="button"
          class="ops-nav-button"
          :class="{ 'ops-nav-button--active': activeTab === item.value }"
          @click="navigateOpsTab(item.value)"
        >
          {{ item.label }}
        </button>
      </section>
    </nav>

    <div class="ops-content">
    <section v-if="activeTab === 'overview'">
      <LexOpsOverviewPanel
        :is-platform-ops="isPlatformOps"
        :ops-dashboard-loading="opsDashboardLoading"
        :ops-dashboard-tenant-id="opsDashboardTenantId"
        :usage-period="usagePeriod"
        :ops-dashboard="opsDashboard"
        @update:ops-dashboard-tenant-id="opsDashboardTenantId = $event"
        @update:usage-period="usagePeriod = $event"
        @refresh="loadOpsDashboard"
        @navigate="navigateOpsTab"
      />
    </section>
    <section v-if="isPlatformOps && activeTab === 'workspace'">
      <LexOpsTenantWorkspacePanel
        :selected-tenant="selectedTenant"
        :tenants="tenants"
        :tenant-filters="tenantFilters"
        :tenant-cursor="tenantCursor"
        :tenants-loading="tenantsLoading"
        :loading-more-tenants="loadingMoreTenants"
        :leads="leads"
        :lead-filters="leadFilters"
        :lead-cursor="leadCursor"
        :leads-loading="leadsLoading"
        :loading-more-leads="loadingMoreLeads"
        :lead-saving-id="leadSavingId"
        :usage-period="usagePeriod"
        :plan-options="planOptions"
        :subscription-status-options="subscriptionStatusOptions"
        :lead-status-options="leadStatusOptions"
        :tenant-columns="tenantColumns"
        :lead-columns="leadColumns"
        :tenant-row-class-name="tenantRowClassName"
        @update:tenant-keyword="tenantFilters.keyword = $event"
        @update:tenant-plan="tenantFilters.plan = $event"
        @update:tenant-status="tenantFilters.status = $event"
        @update:lead-keyword="leadFilters.keyword = $event"
        @update:lead-status="leadFilters.status = $event"
        @update:lead-plan="leadFilters.plan = $event"
        @update:usage-period="usagePeriod = $event"
        @navigate="navigateOpsTab"
        @clear-tenant="clearSelectedTenant"
        @reload-tenant="loadTenantOps"
        @copy-tenant-link="copyTenantLink"
        @reload-tenants="reloadTenants"
        @load-more-tenants="loadMoreTenants"
        @tenant-row-click="handleTenantRowClick"
        @select-tenant="selectTenant"
        @reload-leads="reloadLeads"
        @load-more-leads="loadMoreLeads"
        @save-lead="saveLead"
        @open-lead="openLeadDrawer"
      />
    </section>
    <section v-if="canAccessTenantOps && activeTab === 'subscription'">
      <LexOpsSubscriptionPanel
        :is-platform-ops="isPlatformOps"
        :tenant-id-input="tenantIdInput"
        :tenant-loading="tenantLoading"
        :subscription="subscription"
        :subscription-form="subscriptionForm"
        :subscription-saving="subscriptionSaving"
        :active-tenant-ready="activeTenantReady"
        :plan-options="planOptions"
        :subscription-status-options="subscriptionStatusOptions"
        @update:tenant-id-input="tenantIdInput = $event"
        @load-tenant="loadTenantOps"
        @save="saveSubscription"
        @open-orders="activeTab = 'orders'"
      />
    </section>
    <section v-if="isPlatformOps && activeTab === 'orders'">
      <LexOpsOrdersPanel
        :orders="orders"
        :addon-products="addonProducts"
        :order-filters="orderFilters"
        :order-cursor="orderCursor"
        :orders-loading="ordersLoading"
        :loading-more-orders="loadingMoreOrders"
        :order-type-options="orderTypeOptions"
        :order-status-options="orderStatusOptions"
        :order-columns="orderColumns"
        @update:tenant-id="orderFilters.tenant_id = $event"
        @update:order-type="orderFilters.order_type = $event"
        @update:status="orderFilters.status = $event"
        @reload="reloadOrders"
        @load-more="loadMoreOrders"
        @open-order="openOrderDrawer"
      />
    </section>
    <section v-if="isPlatformOps && activeTab === 'permissions'">
      <LexOpsPermissionsPanel
        :is-platform-ops="isPlatformOps"
        :permissions-loading="permissionsLoading"
        :permission-saving="permissionSaving"
        :permission-tenant-id="permissionTenantId"
        :permission-membership-user-id="permissionMembershipUserId"
        :permission-departments="permissionDepartments"
        :permission-projects="permissionProjects"
        :permission-memberships="permissionMemberships"
        :permission-policies="permissionPolicies"
        :permission-department-form="permissionDepartmentForm"
        :permission-project-form="permissionProjectForm"
        :permission-membership-form="permissionMembershipForm"
        :permission-policy-form="permissionPolicyForm"
        @update:permission-tenant-id="permissionTenantId = $event"
        @update:permission-membership-user-id="permissionMembershipUserId = $event"
        @reload="loadPermissions"
        @save-department="savePermissionDepartment"
        @save-project="savePermissionProject"
        @save-membership="savePermissionMembership"
        @save-policy="savePermissionPolicy"
      />
    </section>
    <section v-if="isPlatformOps && activeTab === 'templates'">
      <LexOpsTemplatesPanel
        :is-platform-ops="isPlatformOps"
        :template-tenant-id="templateTenantId"
        :template-knowledge-base-id="templateKnowledgeBaseId"
        :templates-loading="templatesLoading"
        :template-enablements-loading="templateEnablementsLoading"
        :template-enabling-code="templateEnablingCode"
        :agent-templates="agentTemplates"
        :agent-template-enablements="agentTemplateEnablements"
        @update:template-tenant-id="templateTenantId = $event"
        @update:template-knowledge-base-id="templateKnowledgeBaseId = $event"
        @reload="loadTemplateEnablements"
        @enable="enableTemplate"
      />
    </section>
    <section v-if="canAccessTenantOps && activeTab === 'usage'">
      <LexOpsUsagePanel
        :usage-period="usagePeriod"
        :active-tenant-ready="activeTenantReady"
        :usage-counters="usageCounters"
        :usage-loading="usageLoading"
        :usage-recalculating="usageRecalculating"
        @update:usage-period="usagePeriod = $event"
        @load="loadUsage"
        @recalculate="recalculateUsage"
      />
    </section>
    <section v-if="canAccessTenantOps && activeTab === 'modelGateway'">
      <LexOpsModelGatewayPanel
        :active-tenant-ready="activeTenantReady"
        :capabilities="tenantCapabilities"
        :loading="capabilitiesLoading"
        :events-loading="gatewayEventsLoading"
        :gateway-events="gatewayEvents"
        @reload="loadModelGatewayWorkspace"
      />
    </section>
    <section v-if="isPlatformOps && activeTab === 'feedback'">
      <LexOpsFeedbackPanel
        :is-platform-ops="isPlatformOps"
        :feedback-tenant-id="feedbackFilters.tenant_id"
        :feedback-loading="feedbackLoading"
        :loading-more-feedback="loadingMoreFeedback"
        :feedback-cursor="feedbackCursor"
        :answer-feedback-rows="answerFeedbackRows"
        :feedback-rating="feedbackFilters.rating"
        :feedback-is-fallback="feedbackFilters.is_fallback"
        :feedback-session-id="feedbackFilters.session_id"
        :feedback-user-id="feedbackFilters.user_id"
        @update:feedback-tenant-id="feedbackFilters.tenant_id = $event"
        @update:feedback-rating="feedbackFilters.rating = $event"
        @update:feedback-is-fallback="feedbackFilters.is_fallback = $event"
        @update:feedback-session-id="feedbackFilters.session_id = $event"
        @update:feedback-user-id="feedbackFilters.user_id = $event"
        @reload="reloadAnswerFeedback"
        @load-more="loadMoreAnswerFeedback"
      />
    </section>
    <section v-if="isPlatformOps && activeTab === 'audit'">
      <LexOpsAuditPanel
        :is-platform-ops="isPlatformOps"
        :audit-tenant-id="auditFilters.tenant_id"
        :audit-action="auditFilters.action"
        :audit-outcome="auditFilters.outcome"
        :audit-actor="auditFilters.actor"
        :audit-target-type="auditFilters.target_type"
        :audit-target-id="auditFilters.target_id"
        :audit-loading="auditLoading"
        :loading-more-audit="loadingMoreAudit"
        :audit-cursor="auditCursor"
        :audit-logs="auditLogs"
        @update:audit-tenant-id="auditFilters.tenant_id = $event"
        @update:audit-action="auditFilters.action = $event"
        @update:audit-outcome="auditFilters.outcome = $event"
        @update:audit-actor="auditFilters.actor = $event"
        @update:audit-target-type="auditFilters.target_type = $event"
        @update:audit-target-id="auditFilters.target_id = $event"
        @gateway-shortcut="showModelGatewayAudit"
        @reload="reloadAudit"
        @load-more="loadMoreAudit"
      />
    </section>
    </div>


    <t-drawer
      v-model:visible="leadDrawerVisible"
      header="线索处理"
      size="520px"
      :footer="false"
      destroy-on-close
    >
      <div v-if="selectedLead" class="lead-drawer">
        <div class="drawer-summary">
          <h3>{{ selectedLead.company }}</h3>
          <p>{{ selectedLead.name }} · {{ selectedLead.email }}</p>
          <p v-if="selectedLead.phone">{{ selectedLead.phone }}</p>
        </div>
        <div class="drawer-grid">
          <div>
            <span class="field-label">意向套餐</span>
            <t-tag variant="light">{{ planLabel(selectedLead.interested_plan) }}</t-tag>
          </div>
          <div>
            <span class="field-label">部署方式</span>
            <span>{{ selectedLead.deploy_mode || '-' }}</span>
          </div>
          <div>
            <span class="field-label">来源</span>
            <span>{{ selectedLead.source || '-' }}</span>
          </div>
          <div>
            <span class="field-label">提交时间</span>
            <span class="mono">{{ formatLexOpsDateTime(selectedLead.created_at) }}</span>
          </div>
        </div>
        <div v-if="selectedLead.scenario || selectedLead.message" class="drawer-message">
          <span class="field-label">需求描述</span>
          <p>{{ selectedLead.scenario || selectedLead.message }}</p>
          <p v-if="selectedLead.scenario && selectedLead.message">{{ selectedLead.message }}</p>
        </div>
        <label class="field-label">状态</label>
        <t-select v-model="leadEdit.status" :options="leadStatusOptions" />
        <label class="field-label">跟进人 User ID</label>
        <t-input v-model="leadEdit.owner_user_id" clearable placeholder="可留空" />
        <label class="field-label">备注</label>
        <t-textarea v-model="leadEdit.notes" :autosize="{ minRows: 4, maxRows: 8 }" />
        <t-button theme="primary" block :loading="leadSavingId === selectedLead.id" @click="saveSelectedLead">
          保存线索
        </t-button>
      </div>
    </t-drawer>

    <t-drawer
      v-model:visible="orderDrawerVisible"
      header="订单详情"
      size="560px"
      :footer="false"
      destroy-on-close
    >
      <div v-if="selectedOrder" class="order-drawer">
        <div class="drawer-summary">
          <h3>#{{ selectedOrder.id }} {{ orderItemLabel(selectedOrder, addonProducts) }}</h3>
          <p>租户 {{ selectedOrder.tenant_id }} · {{ orderTypeLabel(selectedOrder.order_type) }}</p>
          <div class="drawer-tags">
            <t-tag size="small" variant="light" :theme="orderTypeTheme(selectedOrder.order_type)">
              {{ orderTypeLabel(selectedOrder.order_type) }}
            </t-tag>
            <t-tag size="small" variant="light" :theme="addonOrderStatusTheme(selectedOrder.status)">
              {{ addonOrderStatusLabel(selectedOrder.status) }}
            </t-tag>
          </div>
        </div>

        <div class="drawer-grid order-detail-grid">
          <div>
            <span class="field-label">商品 / 目标套餐</span>
            <span>{{ orderItemLabel(selectedOrder, addonProducts) }}</span>
          </div>
          <div>
            <span class="field-label">数量</span>
            <span>{{ selectedOrder.quantity || 1 }}</span>
          </div>
          <div>
            <span class="field-label">金额</span>
            <span>{{ formatCurrency(selectedOrder.amount_cents) }}</span>
          </div>
          <div>
            <span class="field-label">当前套餐</span>
            <span>{{ planLabel(selectedOrder.current_plan_code) }}</span>
          </div>
          <div>
            <span class="field-label">创建人</span>
            <span class="mono">{{ selectedOrder.created_by_user_id || '-' }}</span>
          </div>
          <div>
            <span class="field-label">创建时间</span>
            <span class="mono">{{ formatLexOpsDateTime(selectedOrder.created_at) }}</span>
          </div>
          <div>
            <span class="field-label">确认人</span>
            <span class="mono">{{ selectedOrder.confirmed_by_user_id || '-' }}</span>
          </div>
          <div>
            <span class="field-label">确认时间</span>
            <span class="mono">{{ selectedOrder.confirmed_at ? formatLexOpsDateTime(selectedOrder.confirmed_at) : '-' }}</span>
          </div>
          <div>
            <span class="field-label">拒绝人</span>
            <span class="mono">{{ selectedOrder.rejected_by_user_id || '-' }}</span>
          </div>
          <div>
            <span class="field-label">拒绝时间</span>
            <span class="mono">{{ selectedOrder.rejected_at ? formatLexOpsDateTime(selectedOrder.rejected_at) : '-' }}</span>
          </div>
          <div>
            <span class="field-label">退款人</span>
            <span class="mono">{{ selectedOrder.refunded_by_user_id || '-' }}</span>
          </div>
          <div>
            <span class="field-label">退款时间</span>
            <span class="mono">{{ selectedOrder.refunded_at ? formatLexOpsDateTime(selectedOrder.refunded_at) : '-' }}</span>
          </div>
        </div>

        <div v-if="selectedOrder.notes || selectedOrder.rejection_reason || selectedOrder.refund_reason" class="drawer-message">
          <div v-if="selectedOrder.notes">
            <span class="field-label">备注</span>
            <p>{{ selectedOrder.notes }}</p>
          </div>
          <div v-if="selectedOrder.rejection_reason">
            <span class="field-label">拒绝原因</span>
            <p>{{ selectedOrder.rejection_reason }}</p>
          </div>
          <div v-if="selectedOrder.refund_reason">
            <span class="field-label">退款原因</span>
            <p>{{ selectedOrder.refund_reason }}</p>
          </div>
        </div>

        <div v-if="selectedOrder.status === 'pending'" class="order-action-panel">
          <label class="field-label">拒绝原因</label>
          <t-textarea v-model="orderActionForm.rejectReason" :autosize="{ minRows: 2, maxRows: 4 }" placeholder="拒绝订单时填写" />
          <div class="drawer-action-row">
            <t-button theme="primary" :loading="orderMutatingId === selectedOrder.id" @click="confirmSelectedOrder">
              确认订单
            </t-button>
            <t-button theme="danger" variant="outline" :loading="orderMutatingId === selectedOrder.id" @click="rejectSelectedOrder">
              拒绝订单
            </t-button>
          </div>
        </div>

        <div v-else-if="selectedOrder.status === 'confirmed' && selectedOrder.order_type === 'addon'" class="order-action-panel">
          <div class="readonly-money-line">
            <span>退款金额</span>
            <strong>{{ formatCurrency(selectedOrder.amount_cents) }}</strong>
          </div>
          <span class="action-hint">
            当前版本只支持全额退款记录。扩容订单退款会同时撤销该订单产生的有效额度；不会删除已有成员、文档或知识空间。
          </span>
          <label class="field-label">退款原因</label>
          <t-textarea v-model="orderActionForm.refundReason" :autosize="{ minRows: 3, maxRows: 5 }" placeholder="线下退款完成后记录原因" />
          <t-button theme="danger" :loading="orderMutatingId === selectedOrder.id" @click="refundSelectedOrder">
            标记已退款
          </t-button>
        </div>

        <div v-else-if="selectedOrder.status === 'confirmed' && selectedOrder.order_type === 'plan_upgrade'" class="order-action-panel order-action-panel--readonly">
          <span>套餐升级订单不做自动退款回退。请先在“订阅与额度”中手动调整套餐和额度，再记录线下退款处理结果。</span>
          <t-button variant="outline" @click="openOrderTenantSubscription">打开租户订阅</t-button>
        </div>

        <div v-else class="order-action-panel order-action-panel--readonly">
          <span>该订单已进入终态，仅可查看记录。</span>
        </div>
      </div>
    </t-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { MessagePlugin } from 'tdesign-vue-next'
import { useRoute, useRouter } from 'vue-router'
import { LinkIcon } from 'tdesign-icons-vue-next'
import type { PrimaryTableCol, RowEventContext, TableRowData } from 'tdesign-vue-next/es/table/type'
import { useAuthStore } from '@/stores/auth'
import { useCommercialCapabilitiesStore } from '@/stores/commercialCapabilities'
import type {
  LexAddonOrder,
  LexAddonProduct,
  LexAgentTemplate,
  LexAgentTemplateEnablement,
  LexAnswerFeedback,
  LexAuditLog,
  LexCommercialScope,
  LexLead,
  LexOpsDashboard,
  LexPermissionDepartment,
  LexPermissionPolicy,
  LexPermissionProject,
  LexPermissionSubjectMembership,
  LexPlan,
  LexTenantCapabilities,
  LexTenantSubscription,
  LexTenantOverview,
  LexUsageCounter,
  UpdateLexLeadPayload,
} from '@/api/lex-commercial'
import {
  confirmLexOrder,
  enableLexAgentTemplate,
  exportLexLeads,
  getCurrentLexOpsSubscription,
  getCurrentLexCapabilities,
  getLexTenantCapabilities,
  getLexTenantSubscription,
  getLexOpsDashboard,
  listCurrentLexOpsUsageCounters,
  listLexAddonProducts,
  listLexOrders,
  listLexAgentTemplateEnablements,
  listLexAgentTemplates,
  listLexAnswerFeedback,
  listLexCommercialAudit,
  listLexLeads,
  listLexPermissionDepartments,
  listLexPermissionPolicies,
  listLexPermissionProjects,
  listLexPermissionSubjectMemberships,
  listLexTenantOverviews,
  listLexUsageCounters,
  listPublicPlans,
  recalculateCurrentLexOpsUsage,
  recalculateLexUsage,
  refundLexOrder,
  rejectLexOrder,
  updateLexLead,
  updateLexTenantSubscription,
  upsertLexPermissionDepartment,
  upsertLexPermissionPolicy,
  upsertLexPermissionProject,
  upsertLexPermissionSubjectMembership,
} from '@/api/lex-commercial'
import {
  addonOrderStatusLabel,
  addonOrderStatusTheme,
  orderItemLabel,
  orderTypeLabel,
  orderTypeTheme,
  defaultUsagePeriod,
  formatUsageValue,
  formatLexOpsDateTime,
  formatNumber,
  leadStatusLabel,
  parseQuotaJSON,
  planLabel,
  lexAuditActionLabel,
  stringifyQuotaJSON,
  subscriptionStatusLabel,
  templateEnablementKey,
} from './lexCommercialViewModel'
import LexOpsOverviewPanel from './LexOpsOverviewPanel.vue'
import LexOpsFeedbackPanel from './LexOpsFeedbackPanel.vue'
import LexOpsAuditPanel from './LexOpsAuditPanel.vue'
import LexOpsOrdersPanel from './LexOpsOrdersPanel.vue'
import LexOpsModelGatewayPanel from './LexOpsModelGatewayPanel.vue'
import LexOpsPermissionsPanel from './LexOpsPermissionsPanel.vue'
import LexOpsSubscriptionPanel from './LexOpsSubscriptionPanel.vue'
import LexOpsTenantWorkspacePanel from './LexOpsTenantWorkspacePanel.vue'
import LexOpsTemplatesPanel from './LexOpsTemplatesPanel.vue'
import LexOpsUsagePanel from './LexOpsUsagePanel.vue'
import { buildLexOpsRouteHref, buildLexOpsRouteQuery, isLexOpsRouteQueryEqual, resolveLexOpsRouteState } from './lexOpsRouteState'
import { useLexOpsWorkspace, type LexOpsTab } from './useLexOpsWorkspace'

const LEAD_PAGE_SIZE = 20
const TENANT_PAGE_SIZE = 20

const authStore = useAuthStore()
const capabilitiesStore = useCommercialCapabilitiesStore()
const route = useRoute()
const router = useRouter()
const isPlatformOps = computed(() => authStore.isSystemAdmin)
const canAccessTenantOps = computed(() => capabilitiesStore.canAccessTenantOps)
const opsScope = computed<LexCommercialScope>(() => (isPlatformOps.value ? 'admin' : 'ops'))
const currentTenantNumericId = computed(() => {
  const tenantId = Number(authStore.effectiveTenantId || authStore.currentTenantId || 0)
  return Number.isFinite(tenantId) && tenantId > 0 ? tenantId : null
})

const plans = ref<LexPlan[]>([])
const addonProducts = ref<LexAddonProduct[]>([])
const orders = ref<LexAddonOrder[]>([])
const orderCursor = ref(0)
const ordersLoading = ref(false)
const loadingMoreOrders = ref(false)
const selectedOrder = ref<LexAddonOrder | null>(null)
const orderDrawerVisible = ref(false)
const orderMutatingId = ref<number | null>(null)
const tenants = ref<LexTenantOverview[]>([])
const tenantCursor = ref(0)
const tenantsLoading = ref(false)
const loadingMoreTenants = ref(false)
const leads = ref<LexLead[]>([])
const leadCursor = ref(0)
const leadsLoading = ref(false)
const loadingMoreLeads = ref(false)
const exportingLeads = ref(false)
const leadSavingId = ref<number | null>(null)
const leadDrawerVisible = ref(false)
const selectedLead = ref<LexLead | null>(null)
const selectedTenant = ref<LexTenantOverview | null>(null)

const tenantIdInput = ref<number | null>(null)
const activeTenantId = ref<number | null>(null)
const tenantLoading = ref(false)
const subscription = ref<LexTenantSubscription | null>(null)
const subscriptionSaving = ref(false)
const tenantCapabilities = ref<LexTenantCapabilities | null>(null)
const capabilitiesLoading = ref(false)
const gatewayEvents = ref<LexAuditLog[]>([])
const gatewayEventsLoading = ref(false)
const usagePeriod = ref(defaultUsagePeriod())
const usageCounters = ref<LexUsageCounter[]>([])
const usageLoading = ref(false)
const usageRecalculating = ref(false)
const AUDIT_PAGE_SIZE = 20
const auditLogs = ref<LexAuditLog[]>([])
const auditCursor = ref(0)
const auditLoading = ref(false)
const loadingMoreAudit = ref(false)
const FEEDBACK_PAGE_SIZE = 20
const answerFeedbackRows = ref<LexAnswerFeedback[]>([])
const feedbackCursor = ref(0)
const feedbackLoading = ref(false)
const loadingMoreFeedback = ref(false)
const opsDashboard = ref<LexOpsDashboard | null>(null)
const opsDashboardLoading = ref(false)
const opsDashboardTenantId = ref<number | null>(null)
const opsDashboardLimit = 5
const agentTemplates = ref<LexAgentTemplate[]>([])
const agentTemplateEnablements = ref<LexAgentTemplateEnablement[]>([])
const templateTenantId = ref<number | null>(null)
const templateKnowledgeBaseId = ref('')
const templatesLoading = ref(false)
const templateEnablementsLoading = ref(false)
const templateEnablingCode = ref('')
const permissionTenantId = ref<number | null>(null)
const permissionMembershipUserId = ref('user-42')
const permissionDepartments = ref<LexPermissionDepartment[]>([])
const permissionProjects = ref<LexPermissionProject[]>([])
const permissionMemberships = ref<LexPermissionSubjectMembership[]>([])
const permissionPolicies = ref<LexPermissionPolicy[]>([])
const permissionsLoading = ref(false)
const permissionSaving = ref(false)

const leadFilters = reactive({
  keyword: '',
  status: '',
  plan: '',
})

const tenantFilters = reactive({
  keyword: '',
  plan: '',
  status: '',
})

const orderFilters = reactive<{
  tenant_id: number | null
  order_type: string
  status: string
}>({
  tenant_id: null,
  order_type: '',
  status: '',
})

const auditFilters = reactive<{
  tenant_id: number | null
  action: string
  outcome: string
  actor: string
  target_type: string
  target_id: string
}>({
  tenant_id: null,
  action: '',
  outcome: '',
  actor: '',
  target_type: '',
  target_id: '',
})

const feedbackFilters = reactive<{
  tenant_id: number | null
  session_id: string
  user_id: string
  rating: string
  is_fallback: boolean | undefined
}>({
  tenant_id: null,
  session_id: '',
  user_id: '',
  rating: '',
  is_fallback: undefined,
})

const leadEdit = reactive({
  status: '',
  owner_user_id: '',
  notes: '',
})

const orderActionForm = reactive({
  rejectReason: '',
  refundReason: '',
})

const routeState = resolveLexOpsRouteState(route.query)
const routeSyncReady = ref(false)
function normalizeActiveTab(tab: LexOpsTab): LexOpsTab {
  if (isPlatformOps.value) return tab
  if (tab === 'workspace' || tab === 'orders' || tab === 'permissions' || tab === 'templates' || tab === 'feedback' || tab === 'audit') {
    return 'subscription'
  }
  return tab
}

const activeTab = ref<LexOpsTab>(normalizeActiveTab(routeState.tab))

const subscriptionForm = reactive({
  plan_code: '',
  status: 'active',
  expires_at: '',
  notes: '',
  quota_json: '',
})

const permissionDepartmentForm = reactive({
  name: '',
  parent_id: 0,
  external_id: '',
})

const permissionProjectForm = reactive({
  name: '',
  description: '',
})

const permissionMembershipForm = reactive({
  subject_type: 'department',
  subject_id: '',
})

const permissionPolicyForm = reactive({
  subject_type: 'user',
  subject_id: '',
  resource_type: 'knowledge_base',
  resource_id: '',
  permission: 'read',
  effect: 'allow',
})

const leadStatusOptions = [
  { label: leadStatusLabel('new'), value: 'new' },
  { label: leadStatusLabel('contacted'), value: 'contacted' },
  { label: leadStatusLabel('qualified'), value: 'qualified' },
  { label: leadStatusLabel('converted'), value: 'converted' },
  { label: leadStatusLabel('lost'), value: 'lost' },
]

const subscriptionStatusOptions = [
  { label: subscriptionStatusLabel('trialing'), value: 'trialing' },
  { label: subscriptionStatusLabel('active'), value: 'active' },
  { label: subscriptionStatusLabel('paused'), value: 'paused' },
  { label: subscriptionStatusLabel('expired'), value: 'expired' },
  { label: subscriptionStatusLabel('cancelled'), value: 'cancelled' },
]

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
  { label: lexAuditActionLabel('lex.addon_order_created'), value: 'lex.addon_order_created' },
  { label: lexAuditActionLabel('lex.addon_order_confirmed'), value: 'lex.addon_order_confirmed' },
  { label: lexAuditActionLabel('lex.addon_order_cancelled'), value: 'lex.addon_order_cancelled' },
  { label: lexAuditActionLabel('lex.order_rejected'), value: 'lex.order_rejected' },
  { label: lexAuditActionLabel('lex.order_refunded'), value: 'lex.order_refunded' },
  { label: lexAuditActionLabel('lex.plan_upgrade_confirmed'), value: 'lex.plan_upgrade_confirmed' },
]

const orderTypeOptions = [
  { label: orderTypeLabel('addon'), value: 'addon' },
  { label: orderTypeLabel('plan_upgrade'), value: 'plan_upgrade' },
  { label: orderTypeLabel('enterprise_contact'), value: 'enterprise_contact' },
]

const orderStatusOptions = ['pending', 'confirmed', 'rejected', 'cancelled', 'refunded'].map((status) => ({
  label: addonOrderStatusLabel(status),
  value: status,
}))

interface OpsTabItem {
  value: LexOpsTab
  label: string
  description: string
  group: string
}

const opsTabItems: OpsTabItem[] = [
  { value: 'overview', label: '运营概览', description: '查看平台健康、风险事项和关键运营入口。', group: '平台经营' },
  { value: 'workspace', label: '租户运营', description: '管理租户列表、企业咨询线索和客户处理上下文。', group: '客户处理' },
  { value: 'orders', label: '订单管理', description: '处理套餐升级、顾问处理和扩容包订单。', group: '客户处理' },
  { value: 'subscription', label: '订阅与额度', description: '读取和调整租户套餐、状态、到期时间与额度覆盖。', group: '客户处理' },
  { value: 'usage', label: '用量核查', description: '按统计周期查看核心用量并重算额度消耗。', group: '客户处理' },
  { value: 'modelGateway', label: '模型网关', description: '查看租户套餐生效的模型并发、等待队列和批量速度。', group: '客户处理' },
  { value: 'permissions', label: '企业权限', description: '维护部门、项目、用户绑定和知识空间访问策略。', group: '产品能力' },
  { value: 'templates', label: '场景模板', description: '启用场景助手模板并检查智能体、知识库绑定。', group: '产品能力' },
  { value: 'feedback', label: '答案反馈', description: '定位低满意度、兜底回答和会话级反馈线索。', group: '质量审计' },
  { value: 'audit', label: '商业审计', description: '查询咨询、订阅、问答、权限和系统操作记录。', group: '质量审计' },
]

function canSeeOpsTab(tab: LexOpsTab): boolean {
  if (tab === 'overview') return true
  if (tab === 'workspace' || tab === 'orders' || tab === 'permissions' || tab === 'templates' || tab === 'feedback' || tab === 'audit') {
    return isPlatformOps.value
  }
  return canAccessTenantOps.value
}

const activeTabMeta = computed(() => opsTabItems.find((item) => item.value === activeTab.value) || opsTabItems[0])

const visibleTabGroups = computed(() => {
  const groups: { label: string; items: OpsTabItem[] }[] = []
  for (const item of opsTabItems) {
    if (!canSeeOpsTab(item.value)) continue
    const group = groups.find((entry) => entry.label === item.group)
    if (group) {
      group.items.push(item)
    } else {
      groups.push({ label: item.group, items: [item] })
    }
  }
  return groups
})

const tenantContextLabel = computed(() => {
  if (selectedTenant.value) return selectedTenant.value.tenant_name || `租户 ${selectedTenant.value.tenant_id}`
  if (activeTenantId.value) return `租户 ${activeTenantId.value}`
  if (isPlatformOps.value) return '全平台'
  return '当前空间'
})

const tenantContextMeta = computed(() => {
  if (selectedTenant.value) {
    return `${planLabel(selectedTenant.value.plan_code)} · ${subscriptionStatusLabel(selectedTenant.value.subscription_status || selectedTenant.value.tenant_status)}`
  }
  if (activeTenantId.value) return '已带入租户上下文'
  return isPlatformOps.value ? '未选择租户时展示平台级数据' : ''
})

const permissionSubjectOptions = [
  { label: '用户', value: 'user' },
  { label: '角色', value: 'role' },
  { label: '部门', value: 'department' },
  { label: '项目', value: 'project' },
]

const permissionMembershipSubjectOptions = [
  { label: '部门', value: 'department' },
  { label: '项目', value: 'project' },
]

const permissionResourceOptions = [
  { label: '知识空间', value: 'knowledge_base' },
  { label: '文档', value: 'knowledge' },
  { label: '智能体', value: 'agent' },
]

const permissionOptions = [
  { label: '读取', value: 'read' },
  { label: '写入', value: 'write' },
  { label: '管理', value: 'manage' },
]

const permissionEffectOptions = [
  { label: '允许', value: 'allow' },
  { label: '拒绝', value: 'deny' },
]

const planOptions = computed(() => {
  const fromApi = plans.value.map((plan) => ({ label: plan.name || planLabel(plan.code), value: plan.code }))
  if (fromApi.length) return fromApi
  return ['lite', 'standard', 'pro', 'enterprise'].map((code) => ({ label: planLabel(code), value: code }))
})

const activeTenantReady = computed(() => {
  return isPlatformOps.value ? Boolean(activeTenantId.value) : Boolean(activeTenantId.value || currentTenantNumericId.value)
})

const enforcedPermissionSubjectTypes = new Set(['user', 'role', 'department', 'project'])

function isPolicySubjectEnforced(subjectType?: string) {
  return enforcedPermissionSubjectTypes.has(String(subjectType || '').toLowerCase())
}

function policySubjectStatus(subjectType?: string) {
  return isPolicySubjectEnforced(subjectType) ? '已生效' : '未接入'
}

function syncCurrentTenantContext() {
  if (isPlatformOps.value) return
  const tenantId = currentTenantNumericId.value
  if (!tenantId) return
  tenantIdInput.value = tenantId
  activeTenantId.value = tenantId
  opsDashboardTenantId.value = tenantId
  templateTenantId.value = tenantId
  permissionTenantId.value = tenantId
  orderFilters.tenant_id = tenantId
  feedbackFilters.tenant_id = tenantId
}

function applyTenantContext(tenantId: number) {
  if (!Number.isFinite(tenantId) || tenantId <= 0) return
  tenantIdInput.value = tenantId
  activeTenantId.value = tenantId
  opsDashboardTenantId.value = tenantId
  templateTenantId.value = tenantId
  permissionTenantId.value = tenantId
  orderFilters.tenant_id = tenantId
  auditFilters.tenant_id = tenantId
  feedbackFilters.tenant_id = tenantId
}

function requireTenantContext(message = '当前账号缺少租户上下文') {
  if (!activeTenantId.value) {
    syncCurrentTenantContext()
  }
  const tenantId = Number(activeTenantId.value)
  if (!Number.isFinite(tenantId) || tenantId <= 0) {
    MessagePlugin.warning(message)
    return null
  }
  return tenantId
}

const tenantColumns: PrimaryTableCol<TableRowData>[] = [
  { colKey: 'tenant', title: '租户', width: 220 },
  { colKey: 'plan_code', title: '套餐', width: 120 },
  { colKey: 'subscription_status', title: '状态', width: 120 },
  { colKey: 'usage', title: '核心用量', minWidth: 260 },
  { colKey: 'updated_at', title: '更新时间', width: 170 },
  { colKey: 'operation', title: '操作', width: 96, fixed: 'right' },
]

const leadColumns: PrimaryTableCol<TableRowData>[] = [
  { colKey: 'lead', title: '线索', width: 260 },
  { colKey: 'interested_plan', title: '套餐', width: 120 },
  { colKey: 'status', title: '状态', width: 140 },
  { colKey: 'created_at', title: '提交时间', width: 170 },
  { colKey: 'operation', title: '操作', width: 96, fixed: 'right' },
]

const orderColumns: PrimaryTableCol<TableRowData>[] = [
  { colKey: 'order', title: '订单', minWidth: 260 },
  { colKey: 'order_type', title: '类型', width: 120 },
  { colKey: 'quantity', title: '数量', width: 80 },
  { colKey: 'amount', title: '金额', width: 110 },
  { colKey: 'status', title: '状态', width: 110 },
  { colKey: 'created_at', title: '创建时间', width: 170 },
  { colKey: 'operation', title: '操作', width: 96, fixed: 'right' },
]

async function loadPlans() {
  try {
    const resp = await listPublicPlans()
    if (resp.success) {
      plans.value = resp.data || []
    }
  } catch (err: any) {
    MessagePlugin.error(err?.message || '套餐列表加载失败')
  }
}

async function loadAddonProducts() {
  try {
    const resp = await listLexAddonProducts()
    if (!resp.success) {
      MessagePlugin.error(resp.message || '扩容包加载失败')
      return false
    }
    addonProducts.value = resp.data || []
    return true
  } catch (err: any) {
    MessagePlugin.error(err?.message || '扩容包加载失败')
    return false
  }
}

function formatCurrency(cents: number): string {
  return `¥${new Intl.NumberFormat('zh-CN').format(Math.round((Number(cents) || 0) / 100))}`
}

function upsertTenantOverview(row: LexTenantOverview) {
  tenants.value = [row, ...tenants.value.filter((item) => item.tenant_id !== row.tenant_id)]
}

async function loadTenantOverview(tenantId: number) {
  if (!Number.isFinite(tenantId) || tenantId <= 0) return false
  if (selectedTenant.value?.tenant_id === tenantId) return true
  const existing = tenants.value.find((item) => item.tenant_id === tenantId)
  if (existing) {
    selectedTenant.value = existing
    return true
  }
  try {
    const resp = await listLexTenantOverviews({
      tenant_id: tenantId,
      period: usagePeriod.value.trim() || undefined,
      limit: 1,
    })
    if (!resp.success || !resp.data?.length) {
      return false
    }
    const row = resp.data[0]
    upsertTenantOverview(row)
    selectedTenant.value = row
    return true
  } catch (err: any) {
    MessagePlugin.error(err?.message || '租户详情加载失败')
    return false
  }
}

function syncTenantRouteState(tenantId: number | null) {
  if (!routeSyncReady.value) return
  void router.replace({ path: route.path, query: buildLexOpsRouteQuery(activeTab.value, tenantId) }).catch(() => {})
}

async function copyTenantLink() {
  if (!selectedTenant.value) {
    MessagePlugin.warning('先选择一个租户')
    return
  }
  const href = buildLexOpsRouteHref(route.path, activeTab.value, selectedTenant.value.tenant_id)
  const text = `${window.location.origin}${href}`
  try {
    await navigator.clipboard.writeText(text)
    MessagePlugin.success('链接已复制')
  } catch {
    const textArea = document.createElement('textarea')
    textArea.value = text
    textArea.style.position = 'fixed'
    textArea.style.opacity = '0'
    document.body.appendChild(textArea)
    textArea.select()
    document.execCommand('copy')
    document.body.removeChild(textArea)
    MessagePlugin.success('链接已复制')
  }
}

async function fetchTenants(reset: boolean) {
  if (!isPlatformOps.value) return
  if (reset) {
    tenantsLoading.value = true
  } else {
    loadingMoreTenants.value = true
  }
  try {
    const resp = await listLexTenantOverviews({
      keyword: tenantFilters.keyword.trim() || undefined,
      plan: tenantFilters.plan || undefined,
      status: tenantFilters.status || undefined,
      period: usagePeriod.value.trim() || undefined,
      limit: TENANT_PAGE_SIZE,
      after_id: reset ? undefined : tenantCursor.value || undefined,
    })
    if (!resp.success) {
      MessagePlugin.error(resp.message || '租户列表加载失败')
      return
    }
    const rows = resp.data || []
    tenants.value = reset ? rows : [...tenants.value, ...rows]
    tenantCursor.value = rows.length >= TENANT_PAGE_SIZE ? resp.next_cursor || 0 : 0
    if (resp.period) usagePeriod.value = resp.period
    const tenantId = activeTenantId.value || selectedTenant.value?.tenant_id || null
    if (tenantId) {
      const nextSelected = tenants.value.find((item) => item.tenant_id === tenantId)
      if (nextSelected) {
        selectedTenant.value = nextSelected
      } else {
        void loadTenantOverview(tenantId)
      }
    }
  } catch (err: any) {
    MessagePlugin.error(err?.message || '租户列表加载失败')
  } finally {
    tenantsLoading.value = false
    loadingMoreTenants.value = false
  }
}

function reloadTenants() {
  tenantCursor.value = 0
  void fetchTenants(true)
}

function loadMoreTenants() {
  if (!tenantCursor.value) return
  void fetchTenants(false)
}

async function loadOpsDashboard() {
  opsDashboardLoading.value = true
  try {
    const tenantId = Number(opsDashboardTenantId.value)
    const resp = await getLexOpsDashboard({
      tenant_id: Number.isFinite(tenantId) && tenantId > 0 ? tenantId : undefined,
      period: usagePeriod.value.trim() || undefined,
      limit: opsDashboardLimit,
    }, { scope: opsScope.value })
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '运营看板加载失败')
      return
    }
    opsDashboard.value = resp.data
    if (resp.data.period) usagePeriod.value = resp.data.period
  } catch (err: any) {
    MessagePlugin.error(err?.message || '运营看板加载失败')
  } finally {
    opsDashboardLoading.value = false
  }
}

async function loadAgentTemplates() {
  templatesLoading.value = true
  try {
    const resp = await listLexAgentTemplates({ scope: opsScope.value })
    if (!resp.success) {
      MessagePlugin.error(resp.message || '场景模板加载失败')
      return false
    }
    agentTemplates.value = resp.data || []
    return true
  } catch (err: any) {
    MessagePlugin.error(err?.message || '场景模板加载失败')
    return false
  } finally {
    templatesLoading.value = false
  }
}

async function loadTemplateEnablements() {
  const tenantId = Number(templateTenantId.value || activeTenantId.value || currentTenantNumericId.value)
  if (!Number.isFinite(tenantId) || tenantId <= 0) {
    agentTemplateEnablements.value = []
    MessagePlugin.warning('请先选择或输入租户 ID')
    return false
  }
  templateTenantId.value = tenantId
  templateEnablementsLoading.value = true
  try {
    const resp = await listLexAgentTemplateEnablements(tenantId, { scope: opsScope.value })
    if (!resp.success) {
      MessagePlugin.error(resp.message || '模板启用记录加载失败')
      return false
    }
    agentTemplateEnablements.value = resp.data || []
    return true
  } catch (err: any) {
    MessagePlugin.error(err?.message || '模板启用记录加载失败')
    return false
  } finally {
    templateEnablementsLoading.value = false
  }
}

async function enableTemplate(templateCode: string) {
  const tenantId = Number(templateTenantId.value || activeTenantId.value || currentTenantNumericId.value)
  if (!Number.isFinite(tenantId) || tenantId <= 0) {
    MessagePlugin.warning('请先选择或输入租户 ID')
    return
  }
  templateTenantId.value = tenantId
  templateEnablingCode.value = templateCode
  try {
    const resp = await enableLexAgentTemplate({
      tenant_id: tenantId,
      template_code: templateCode,
      knowledge_base_id: templateKnowledgeBaseId.value.trim() || undefined,
    }, { scope: opsScope.value })
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '模板启用失败')
      return
    }
    const idx = agentTemplateEnablements.value.findIndex(
      (row) =>
        templateEnablementKey(row.template_code, row.knowledge_base_id) ===
        templateEnablementKey(resp.data?.template_code || '', resp.data?.knowledge_base_id),
    )
    if (idx >= 0) {
      agentTemplateEnablements.value.splice(idx, 1, resp.data)
    } else {
      agentTemplateEnablements.value.unshift(resp.data)
    }
    MessagePlugin.success('场景模板已启用')
    void loadOpsDashboard()
  } catch (err: any) {
    MessagePlugin.error(err?.message || '模板启用失败')
  } finally {
    templateEnablingCode.value = ''
  }
}

async function loadPermissions() {
  const tenantId = Number(permissionTenantId.value || activeTenantId.value || currentTenantNumericId.value)
  if (!Number.isFinite(tenantId) || tenantId <= 0) {
    permissionDepartments.value = []
    permissionProjects.value = []
    permissionMemberships.value = []
    permissionPolicies.value = []
    MessagePlugin.warning('请先选择或输入租户 ID')
    return false
  }
  permissionTenantId.value = tenantId
  permissionsLoading.value = true
  try {
    const membershipUserId = permissionMembershipUserId.value.trim()
    const emptyMembershipsResponse = { success: true, data: [], message: '' }
    const [departments, projects, memberships, policies] = await Promise.all([
      listLexPermissionDepartments(tenantId, { scope: opsScope.value }),
      listLexPermissionProjects(tenantId, { scope: opsScope.value }),
      membershipUserId
        ? listLexPermissionSubjectMemberships(tenantId, membershipUserId, { scope: opsScope.value })
        : Promise.resolve(emptyMembershipsResponse),
      listLexPermissionPolicies(tenantId, { scope: opsScope.value }),
    ])
    if (!departments.success || !projects.success || !memberships.success || !policies.success) {
      MessagePlugin.error(
        departments.message || projects.message || memberships.message || policies.message || '权限记录加载失败',
      )
      return false
    }
    permissionDepartments.value = departments.data || []
    permissionProjects.value = projects.data || []
    permissionMemberships.value = memberships.data || []
    permissionPolicies.value = policies.data || []
    return true
  } catch (err: any) {
    MessagePlugin.error(err?.message || '权限记录加载失败')
    return false
  } finally {
    permissionsLoading.value = false
  }
}

async function savePermissionDepartment() {
  const tenantId = Number(permissionTenantId.value || activeTenantId.value || currentTenantNumericId.value)
  if (!Number.isFinite(tenantId) || tenantId <= 0) {
    MessagePlugin.warning('请先选择或输入租户 ID')
    return
  }
  const name = permissionDepartmentForm.name.trim()
  if (!name) {
    MessagePlugin.warning('请输入部门名称')
    return
  }
  permissionSaving.value = true
  try {
    const resp = await upsertLexPermissionDepartment({
      tenant_id: tenantId,
      name,
      parent_id: Number(permissionDepartmentForm.parent_id) || 0,
      external_id: permissionDepartmentForm.external_id.trim() || undefined,
    }, { scope: opsScope.value })
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '部门保存失败')
      return
    }
    permissionDepartmentForm.name = ''
    permissionDepartmentForm.external_id = ''
    await loadPermissions()
    MessagePlugin.success('部门已保存')
  } catch (err: any) {
    MessagePlugin.error(err?.message || '部门保存失败')
  } finally {
    permissionSaving.value = false
  }
}

async function savePermissionProject() {
  const tenantId = Number(permissionTenantId.value || activeTenantId.value || currentTenantNumericId.value)
  if (!Number.isFinite(tenantId) || tenantId <= 0) {
    MessagePlugin.warning('请先选择或输入租户 ID')
    return
  }
  const name = permissionProjectForm.name.trim()
  if (!name) {
    MessagePlugin.warning('请输入项目名称')
    return
  }
  permissionSaving.value = true
  try {
    const resp = await upsertLexPermissionProject({
      tenant_id: tenantId,
      name,
      description: permissionProjectForm.description.trim() || undefined,
    }, { scope: opsScope.value })
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '项目保存失败')
      return
    }
    permissionProjectForm.name = ''
    permissionProjectForm.description = ''
    await loadPermissions()
    MessagePlugin.success('项目已保存')
  } catch (err: any) {
    MessagePlugin.error(err?.message || '项目保存失败')
  } finally {
    permissionSaving.value = false
  }
}

async function savePermissionMembership() {
  const tenantId = Number(permissionTenantId.value || activeTenantId.value || currentTenantNumericId.value)
  if (!Number.isFinite(tenantId) || tenantId <= 0) {
    MessagePlugin.warning('请先选择或输入租户 ID')
    return
  }
  const userId = permissionMembershipUserId.value.trim()
  const subjectId = permissionMembershipForm.subject_id.trim()
  if (!userId || !subjectId) {
    MessagePlugin.warning('请输入用户 ID 和部门 / 项目 ID')
    return
  }
  permissionSaving.value = true
  try {
    const resp = await upsertLexPermissionSubjectMembership({
      tenant_id: tenantId,
      user_id: userId,
      subject_type: permissionMembershipForm.subject_type,
      subject_id: subjectId,
    }, { scope: opsScope.value })
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '用户绑定保存失败')
      return
    }
    permissionMembershipForm.subject_id = ''
    await loadPermissions()
    MessagePlugin.success('用户绑定已保存')
  } catch (err: any) {
    MessagePlugin.error(err?.message || '用户绑定保存失败')
  } finally {
    permissionSaving.value = false
  }
}

async function savePermissionPolicy() {
  const tenantId = Number(permissionTenantId.value || activeTenantId.value || currentTenantNumericId.value)
  if (!Number.isFinite(tenantId) || tenantId <= 0) {
    MessagePlugin.warning('请先选择或输入租户 ID')
    return
  }
  if (!permissionPolicyForm.subject_id.trim() || !permissionPolicyForm.resource_id.trim()) {
    MessagePlugin.warning('请输入主体 ID 和资源 ID')
    return
  }
  permissionSaving.value = true
  try {
    const resp = await upsertLexPermissionPolicy({
      tenant_id: tenantId,
      subject_type: permissionPolicyForm.subject_type,
      subject_id: permissionPolicyForm.subject_id.trim(),
      resource_type: permissionPolicyForm.resource_type,
      resource_id: permissionPolicyForm.resource_id.trim(),
      permission: permissionPolicyForm.permission,
      effect: permissionPolicyForm.effect,
    }, { scope: opsScope.value })
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '策略保存失败')
      return
    }
    permissionPolicyForm.subject_id = ''
    permissionPolicyForm.resource_id = ''
    await loadPermissions()
    MessagePlugin.success('策略已保存')
  } catch (err: any) {
    MessagePlugin.error(err?.message || '策略保存失败')
  } finally {
    permissionSaving.value = false
  }
}

function selectTenant(row: LexTenantOverview) {
  selectedTenant.value = row
  applyTenantContext(row.tenant_id)
  invalidateSections('subscription', 'orders', 'modelGateway', 'permissions', 'templates', 'usage', 'feedback', 'audit')
  activeTab.value = isPlatformOps.value ? 'workspace' : 'subscription'
  void loadTenantOps()
  void ensureSectionsLoaded(activeTab.value)
  syncTenantRouteState(row.tenant_id)
}

function handleTenantRowClick({ row }: RowEventContext<LexTenantOverview>) {
  selectTenant(row)
}

function clearSelectedTenant() {
  selectedTenant.value = null
  tenantIdInput.value = null
  activeTenantId.value = null
  opsDashboardTenantId.value = null
  templateTenantId.value = null
  permissionTenantId.value = null
  orderFilters.tenant_id = null
  auditFilters.tenant_id = null
  feedbackFilters.tenant_id = null
  subscription.value = null
  tenantCapabilities.value = null
  usageCounters.value = []
  orders.value = []
  orderCursor.value = 0
  auditLogs.value = []
  auditCursor.value = 0
  answerFeedbackRows.value = []
  feedbackCursor.value = 0
  syncTenantRouteState(null)
}

function navigateOpsTab(tab: LexOpsTab) {
  activeTab.value = normalizeActiveTab(tab)
}

function tenantRowClassName({ row }: { row: LexTenantOverview }) {
  return row.tenant_id === selectedTenant.value?.tenant_id ? 'tenant-row--selected' : ''
}

async function fetchLeads(reset: boolean) {
  if (!isPlatformOps.value) return
  if (reset) {
    leadsLoading.value = true
  } else {
    loadingMoreLeads.value = true
  }
  try {
    const resp = await listLexLeads({
      keyword: leadFilters.keyword.trim() || undefined,
      status: leadFilters.status || undefined,
      plan: leadFilters.plan || undefined,
      limit: LEAD_PAGE_SIZE,
      after_id: reset ? undefined : leadCursor.value || undefined,
    })
    if (!resp.success) {
      MessagePlugin.error(resp.message || '线索加载失败')
      return
    }
    const rows = resp.data || []
    leads.value = reset ? rows : [...leads.value, ...rows]
    leadCursor.value = rows.length >= LEAD_PAGE_SIZE ? resp.next_cursor || 0 : 0
  } catch (err: any) {
    MessagePlugin.error(err?.message || '线索加载失败')
  } finally {
    leadsLoading.value = false
    loadingMoreLeads.value = false
  }
}

function reloadLeads() {
  leadCursor.value = 0
  void fetchLeads(true)
}

function loadMoreLeads() {
  if (!leadCursor.value) return
  void fetchLeads(false)
}

async function exportFilteredLeads() {
  if (!isPlatformOps.value) return
  exportingLeads.value = true
  try {
    const blob = await exportLexLeads({
      keyword: leadFilters.keyword.trim() || undefined,
      status: leadFilters.status || undefined,
      plan: leadFilters.plan || undefined,
      limit: 1000,
    })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `lex-leads-${new Date().toISOString().slice(0, 10)}.csv`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)
    MessagePlugin.success('线索导出已开始')
  } catch (err: any) {
    MessagePlugin.error(err?.message || '线索导出失败')
  } finally {
    exportingLeads.value = false
  }
}

function replaceLead(updated: LexLead) {
  const idx = leads.value.findIndex((item) => item.id === updated.id)
  if (idx >= 0) {
    leads.value.splice(idx, 1, updated)
  }
  if (selectedLead.value?.id === updated.id) {
    selectedLead.value = updated
  }
}

async function saveLead(row: LexLead, patch: UpdateLexLeadPayload) {
  leadSavingId.value = row.id
  try {
    const resp = await updateLexLead(row.id, patch)
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '线索保存失败')
      return
    }
    replaceLead(resp.data)
    MessagePlugin.success('线索已更新')
  } catch (err: any) {
    MessagePlugin.error(err?.message || '线索保存失败')
  } finally {
    leadSavingId.value = null
  }
}

function openLeadDrawer(row: LexLead) {
  selectedLead.value = row
  leadEdit.status = row.status
  leadEdit.owner_user_id = row.owner_user_id || ''
  leadEdit.notes = row.notes || ''
  leadDrawerVisible.value = true
}

function saveSelectedLead() {
  if (!selectedLead.value) return
  void saveLead(selectedLead.value, {
    status: leadEdit.status,
    owner_user_id: leadEdit.owner_user_id.trim(),
    notes: leadEdit.notes.trim(),
  })
}

async function loadTenantOps() {
  const targetTenantId = isPlatformOps.value ? Number(tenantIdInput.value) : requireTenantContext()
  if (!Number.isFinite(targetTenantId) || targetTenantId === null || targetTenantId <= 0) {
    MessagePlugin.warning('请输入有效租户 ID')
    return false
  }
  const tenantId = targetTenantId
  activeTenantId.value = tenantId
  tenantLoading.value = true
  try {
    const resp = isPlatformOps.value
      ? await getLexTenantSubscription(tenantId)
      : await getCurrentLexOpsSubscription()
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '订阅读取失败')
      subscription.value = null
      usageCounters.value = []
      return false
    }
    subscription.value = resp.data
    hydrateSubscriptionForm(resp.data)
    void loadModelGatewayWorkspace()
    return true
  } catch (err: any) {
    if (err?.status === 404) {
      MessagePlugin.warning('该租户暂无订阅，请先保存套餐')
      subscription.value = {
        id: 0,
        tenant_id: tenantId,
        plan_code: 'standard',
        status: 'active',
        started_at: '',
        expires_at: null,
        quota_json: null,
        notes: '',
        created_at: '',
        updated_at: '',
      }
      hydrateSubscriptionForm(subscription.value)
      usageCounters.value = []
      tenantCapabilities.value = null
      return true
    }
    MessagePlugin.error(err?.message || '订阅读取失败')
    return false
  } finally {
    tenantLoading.value = false
  }
}

async function loadTenantCapabilities() {
  const targetTenantId = isPlatformOps.value ? Number(activeTenantId.value || tenantIdInput.value) : requireTenantContext()
  if (!Number.isFinite(targetTenantId) || targetTenantId === null || targetTenantId <= 0) {
    MessagePlugin.warning('请先选择或读取租户')
    return false
  }
  capabilitiesLoading.value = true
  try {
    const resp = isPlatformOps.value
      ? await getLexTenantCapabilities(targetTenantId)
      : await getCurrentLexCapabilities()
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '模型网关权益读取失败')
      tenantCapabilities.value = null
      return false
    }
    tenantCapabilities.value = resp.data
    return true
  } catch (err: any) {
    MessagePlugin.error(err?.message || '模型网关权益读取失败')
    tenantCapabilities.value = null
    return false
  } finally {
    capabilitiesLoading.value = false
  }
}

async function loadModelGatewayEvents() {
  const targetTenantId = isPlatformOps.value ? Number(activeTenantId.value || tenantIdInput.value) : requireTenantContext()
  if (!Number.isFinite(targetTenantId) || targetTenantId === null || targetTenantId <= 0) {
    return false
  }
  gatewayEventsLoading.value = true
  try {
    const resp = await listLexCommercialAudit({
      tenant_id: Number(targetTenantId),
      action: 'lex.model_gateway_event',
      limit: 5,
    }, { scope: opsScope.value })
    if (!resp.success) {
      console.warn('[LexOps] 模型网关事件加载失败', resp.message)
      gatewayEvents.value = []
      return false
    }
    gatewayEvents.value = resp.data || []
    return true
  } catch (err: any) {
    console.warn('[LexOps] 模型网关事件加载失败', err?.message)
    gatewayEvents.value = []
    return false
  } finally {
    gatewayEventsLoading.value = false
  }
}

async function loadModelGatewayWorkspace() {
  const [capabilitiesLoaded] = await Promise.all([
    loadTenantCapabilities(),
    loadModelGatewayEvents(),
  ])
  return Boolean(capabilitiesLoaded)
}

function hydrateSubscriptionForm(data: LexTenantSubscription) {
  subscriptionForm.plan_code = data.plan_code || 'standard'
  subscriptionForm.status = data.status || 'active'
  subscriptionForm.expires_at = data.expires_at || ''
  subscriptionForm.notes = data.notes || ''
  subscriptionForm.quota_json = stringifyQuotaJSON(data.quota_json)
}

async function saveSubscription() {
  if (!isPlatformOps.value) {
    MessagePlugin.warning('当前空间订阅只读，请联系平台管理员调整套餐')
    return
  }
  if (!activeTenantId.value) {
    MessagePlugin.warning('请先读取租户')
    return
  }
  const quota = parseQuotaJSON(subscriptionForm.quota_json)
  if (quota.error) {
    MessagePlugin.warning(quota.error)
    return
  }
  subscriptionSaving.value = true
  try {
    const resp = await updateLexTenantSubscription(activeTenantId.value, {
      plan_code: subscriptionForm.plan_code,
      status: subscriptionForm.status,
      expires_at: subscriptionForm.expires_at.trim() || null,
      quota_json: quota.value,
      notes: subscriptionForm.notes.trim(),
    })
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '订阅保存失败')
      return
    }
    subscription.value = resp.data
    hydrateSubscriptionForm(resp.data)
    MessagePlugin.success('订阅已保存')
    await Promise.all([loadUsage(), loadTenantCapabilities()])
    if (isPlatformOps.value) reloadTenants()
  } catch (err: any) {
    MessagePlugin.error(err?.message || '订阅保存失败')
  } finally {
    subscriptionSaving.value = false
  }
}

function replaceOrder(order: LexAddonOrder) {
  const idx = orders.value.findIndex((item) => item.id === order.id)
  if (idx >= 0) {
    orders.value.splice(idx, 1, order)
  } else {
    orders.value.unshift(order)
  }
  if (selectedOrder.value?.id === order.id) {
    selectedOrder.value = order
  }
}

async function fetchOrders(reset: boolean) {
  if (!isPlatformOps.value) return false
  if (reset) {
    ordersLoading.value = true
  } else {
    loadingMoreOrders.value = true
  }
  try {
    const tenantId = Number(orderFilters.tenant_id)
    const resp = await listLexOrders({
      tenant_id: Number.isFinite(tenantId) && tenantId > 0 ? tenantId : undefined,
      order_type: orderFilters.order_type || undefined,
      status: orderFilters.status || undefined,
      limit: 20,
      after_id: reset ? undefined : orderCursor.value || undefined,
    }, { scope: 'admin' })
    if (!resp.success) {
      MessagePlugin.error(resp.message || '订单加载失败')
      return false
    }
    const rows = resp.data || []
    orders.value = reset ? rows : [...orders.value, ...rows]
    orderCursor.value = rows.length >= 20 ? resp.next_cursor || 0 : 0
    return true
  } catch (err: any) {
    MessagePlugin.error(err?.message || '订单加载失败')
    return false
  } finally {
    ordersLoading.value = false
    loadingMoreOrders.value = false
  }
}

function reloadOrders() {
  orderCursor.value = 0
  return fetchOrders(true)
}

function loadMoreOrders() {
  if (!orderCursor.value) return
  void fetchOrders(false)
}

function openOrderDrawer(order: LexAddonOrder) {
  selectedOrder.value = order
  orderActionForm.rejectReason = ''
  orderActionForm.refundReason = ''
  orderDrawerVisible.value = true
}

function openOrderTenantSubscription() {
  if (!selectedOrder.value) return
  const tenantId = Number(selectedOrder.value.tenant_id)
  if (!Number.isFinite(tenantId) || tenantId <= 0) {
    MessagePlugin.warning('订单缺少有效租户 ID')
    return
  }
  applyTenantContext(tenantId)
  activeTab.value = 'subscription'
  orderDrawerVisible.value = false
  void loadTenantOps()
}

async function confirmSelectedOrder() {
  if (!selectedOrder.value) return
  const orderId = selectedOrder.value.id
  orderMutatingId.value = orderId
  try {
    const resp = await confirmLexOrder(orderId)
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '订单确认失败')
      return
    }
    replaceOrder(resp.data)
    await Promise.all([reloadOrders(), loadUsage(), loadTenantCapabilities()])
    reloadTenants()
    MessagePlugin.success('订单已确认')
  } catch (err: any) {
    MessagePlugin.error(err?.message || '订单确认失败')
  } finally {
    orderMutatingId.value = null
  }
}

async function rejectSelectedOrder() {
  if (!selectedOrder.value) return
  const reason = orderActionForm.rejectReason.trim()
  if (!reason) {
    MessagePlugin.warning('请填写拒绝原因')
    return
  }
  const orderId = selectedOrder.value.id
  orderMutatingId.value = orderId
  try {
    const resp = await rejectLexOrder(orderId, { reason })
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '订单拒绝失败')
      return
    }
    replaceOrder(resp.data)
    await reloadOrders()
    MessagePlugin.success('订单已拒绝')
  } catch (err: any) {
    MessagePlugin.error(err?.message || '订单拒绝失败')
  } finally {
    orderMutatingId.value = null
  }
}

async function refundSelectedOrder() {
  if (!selectedOrder.value) return
  const reason = orderActionForm.refundReason.trim()
  if (!reason) {
    MessagePlugin.warning('请填写退款原因')
    return
  }
  const orderId = selectedOrder.value.id
  orderMutatingId.value = orderId
  try {
    const resp = await refundLexOrder(orderId, {
      refund_amount_cents: selectedOrder.value.amount_cents,
      reason,
    })
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '退款记录失败')
      return
    }
    replaceOrder(resp.data)
    await Promise.all([reloadOrders(), loadUsage(), loadTenantCapabilities()])
    reloadTenants()
    MessagePlugin.success('退款已记录，关联扩容额度已失效')
  } catch (err: any) {
    MessagePlugin.error(err?.message || '退款记录失败')
  } finally {
    orderMutatingId.value = null
  }
}

async function loadUsage() {
  if (!activeTenantReady.value) return false
  usageLoading.value = true
  try {
    const resp = isPlatformOps.value
      ? await listLexUsageCounters(Number(activeTenantId.value), usagePeriod.value.trim())
      : await listCurrentLexOpsUsageCounters(usagePeriod.value.trim())
    if (!resp.success) {
      MessagePlugin.error(resp.message || '用量读取失败')
      return false
    }
    usageCounters.value = resp.data || []
    if (resp.period) usagePeriod.value = resp.period
    return true
  } catch (err: any) {
    MessagePlugin.error(err?.message || '用量读取失败')
    return false
  } finally {
    usageLoading.value = false
  }
}

async function recalculateUsage() {
  if (!activeTenantReady.value) return
  usageRecalculating.value = true
  try {
    const resp = isPlatformOps.value
      ? await recalculateLexUsage(Number(activeTenantId.value), usagePeriod.value.trim())
      : await recalculateCurrentLexOpsUsage(usagePeriod.value.trim())
    if (!resp.success) {
      MessagePlugin.error(resp.message || '用量重算失败')
      return
    }
    usageCounters.value = resp.data || []
    if (resp.period) usagePeriod.value = resp.period
    MessagePlugin.success('用量已重算')
    if (isPlatformOps.value) reloadTenants()
  } catch (err: any) {
    MessagePlugin.error(err?.message || '用量重算失败')
  } finally {
    usageRecalculating.value = false
  }
}

async function fetchAudit(reset: boolean) {
  if (reset) {
    auditLoading.value = true
  } else {
    loadingMoreAudit.value = true
  }
  try {
    const tenantId = Number(auditFilters.tenant_id)
    const resp = await listLexCommercialAudit({
      tenant_id: Number.isFinite(tenantId) && tenantId > 0 ? tenantId : undefined,
      action: auditFilters.action || undefined,
      outcome: auditFilters.outcome || undefined,
      actor: auditFilters.actor.trim() || undefined,
      target_type: auditFilters.target_type || undefined,
      target_id: auditFilters.target_id.trim() || undefined,
      limit: AUDIT_PAGE_SIZE,
      after_id: reset ? undefined : auditCursor.value || undefined,
    }, { scope: opsScope.value })
    if (!resp.success) {
      MessagePlugin.error(resp.message || '审计加载失败')
      return false
    }
    const rows = resp.data || []
    auditLogs.value = reset ? rows : [...auditLogs.value, ...rows]
    auditCursor.value = rows.length >= AUDIT_PAGE_SIZE ? resp.next_cursor || 0 : 0
    return true
  } catch (err: any) {
    MessagePlugin.error(err?.message || '审计加载失败')
    return false
  } finally {
    auditLoading.value = false
    loadingMoreAudit.value = false
  }
}

function reloadAudit() {
  auditCursor.value = 0
  return fetchAudit(true)
}

function loadMoreAudit() {
  if (!auditCursor.value) return
  void fetchAudit(false)
}

function showModelGatewayAudit() {
  auditFilters.action = 'lex.model_gateway_event'
  auditFilters.target_type = ''
  auditFilters.target_id = ''
  auditCursor.value = 0
  void fetchAudit(true)
}

async function loadTemplateSection() {
  const [templatesLoaded, enablementsLoaded] = await Promise.all([loadAgentTemplates(), loadTemplateEnablements()])
  return Boolean(templatesLoaded && enablementsLoaded)
}

async function fetchAnswerFeedback(reset: boolean) {
  if (reset) {
    feedbackLoading.value = true
  } else {
    loadingMoreFeedback.value = true
  }
  try {
    const tenantId = Number(feedbackFilters.tenant_id)
    const resp = await listLexAnswerFeedback({
      tenant_id: Number.isFinite(tenantId) && tenantId > 0 ? tenantId : undefined,
      session_id: feedbackFilters.session_id.trim() || undefined,
      user_id: feedbackFilters.user_id.trim() || undefined,
      rating: feedbackFilters.rating || undefined,
      is_fallback: typeof feedbackFilters.is_fallback === 'boolean' ? feedbackFilters.is_fallback : undefined,
      limit: FEEDBACK_PAGE_SIZE,
      after_id: reset ? undefined : feedbackCursor.value || undefined,
    }, { scope: opsScope.value })
    if (!resp.success) {
      MessagePlugin.error(resp.message || '答案反馈加载失败')
      return false
    }
    const rows = resp.data || []
    answerFeedbackRows.value = reset ? rows : [...answerFeedbackRows.value, ...rows]
    feedbackCursor.value = rows.length >= FEEDBACK_PAGE_SIZE ? resp.next_cursor || 0 : 0
    return true
  } catch (err: any) {
    MessagePlugin.error(err?.message || '答案反馈加载失败')
    return false
  } finally {
    feedbackLoading.value = false
    loadingMoreFeedback.value = false
  }
}

function reloadAnswerFeedback() {
  feedbackCursor.value = 0
  return fetchAnswerFeedback(true)
}

function loadMoreAnswerFeedback() {
  if (!feedbackCursor.value) return
  void fetchAnswerFeedback(false)
}

const { ensureSectionsLoaded, invalidateSections } = useLexOpsWorkspace({
  orders: async () => {
    return (await reloadOrders()) !== false
  },
  subscription: async () => {
    const tenantId = isPlatformOps.value ? Number(tenantIdInput.value) : requireTenantContext()
    if (!Number.isFinite(tenantId) || tenantId === null || tenantId <= 0) return false
    return (await loadTenantOps()) !== false
  },
  permissions: async () => {
    const tenantId = Number(permissionTenantId.value || activeTenantId.value || currentTenantNumericId.value)
    if (!Number.isFinite(tenantId) || tenantId <= 0) return false
    return (await loadPermissions()) !== false
  },
  audit: async () => {
    return (await reloadAudit()) !== false
  },
  templates: async () => {
    const tenantId = Number(templateTenantId.value || activeTenantId.value || currentTenantNumericId.value)
    if (!Number.isFinite(tenantId) || tenantId <= 0) {
      return false
    }
    return (await loadTemplateSection()) !== false
  },
  usage: async () => {
    if (!activeTenantReady.value) return false
    return (await loadUsage()) !== false
  },
  modelGateway: async () => {
    if (!activeTenantReady.value) return false
    return (await loadModelGatewayWorkspace()) !== false
  },
  feedback: async () => {
    return (await reloadAnswerFeedback()) !== false
  },
})

watch(
  () => route.query,
  (query) => {
    const next = resolveLexOpsRouteState(query)
    const normalizedTab = normalizeActiveTab(next.tab)
    if (activeTab.value !== normalizedTab) {
      activeTab.value = normalizedTab
    }
    if (next.tenantId !== null && next.tenantId !== activeTenantId.value) {
      selectedTenant.value = tenants.value.find((item) => item.tenant_id === next.tenantId) || selectedTenant.value
      tenantIdInput.value = next.tenantId
      activeTenantId.value = next.tenantId
      opsDashboardTenantId.value = next.tenantId
      templateTenantId.value = next.tenantId
      permissionTenantId.value = next.tenantId
      auditFilters.tenant_id = next.tenantId
      feedbackFilters.tenant_id = next.tenantId
      invalidateSections('subscription', 'orders', 'modelGateway', 'permissions', 'templates', 'usage', 'feedback', 'audit')
      void loadTenantOverview(next.tenantId)
    }
  },
  { immediate: true },
)

watch(
  [activeTab, activeTenantId, routeSyncReady],
  () => {
    if (!routeSyncReady.value) return
    const nextQuery = buildLexOpsRouteQuery(activeTab.value, activeTenantId.value)
    if (isLexOpsRouteQueryEqual(route.query, activeTab.value, activeTenantId.value)) return
    router.replace({ path: route.path, query: nextQuery }).catch(() => {})
  },
)

onMounted(() => {
  syncCurrentTenantContext()
  void loadPlans()
  void loadAddonProducts()
  void loadOpsDashboard()
  if (isPlatformOps.value) {
    reloadTenants()
    reloadLeads()
  }
  ensureSectionsLoaded(activeTab.value)
  routeSyncReady.value = true
})

watch(activeTab, (tab) => {
  ensureSectionsLoaded(tab)
})
</script>

<style lang="less" scoped>
.lex-ops-page {
  flex: 1;
  min-width: 0;
  min-height: 0;
  overflow: auto;
  padding: 26px 30px 34px;
  background: var(--td-bg-color-page);
  color: var(--td-text-color-primary);
}

.lex-ops-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 14px;

  h1 {
    margin: 3px 0 6px;
    font-size: 24px;
    font-weight: 650;
    line-height: 1.25;
  }

  p {
    margin: 0;
    color: var(--td-text-color-secondary);
    font-size: 14px;
  }
}

.ops-kicker {
  display: inline-flex;
  color: var(--td-brand-color);
  font-size: 12px;
  font-weight: 700;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.ops-statusbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 14px;
  padding: 12px 14px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);
}

.ops-status-main {
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;

  strong {
    color: var(--td-text-color-primary);
    font-size: 14px;
  }

  span:last-child {
    color: var(--td-text-color-secondary);
    font-size: 12px;
  }
}

.ops-status-label {
  color: var(--td-text-color-placeholder);
  font-size: 12px;
  font-weight: 650;
}

.ops-status-actions {
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  flex-wrap: wrap;
  color: var(--td-text-color-secondary);
  font-size: 12px;
}

.ops-nav-groups {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 16px;
}

.ops-nav-group {
  min-width: 0;
  padding: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);

  > span {
    display: block;
    margin-bottom: 8px;
    color: var(--td-text-color-placeholder);
    font-size: 12px;
    font-weight: 700;
  }
}

.ops-nav-button {
  width: 100%;
  min-height: 34px;
  display: flex;
  align-items: center;
  padding: 0 10px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--td-text-color-secondary);
  font: inherit;
  font-size: 13px;
  text-align: left;
  cursor: pointer;
}

.ops-nav-button:hover {
  background: var(--td-bg-color-container-hover);
  color: var(--td-text-color-primary);
}

.ops-nav-button--active {
  background: var(--td-brand-color-light);
  color: var(--td-brand-color);
  font-weight: 650;
}

.ops-content {
  min-width: 0;
}

.ops-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 390px;
  gap: 18px;
  align-items: start;
}

.ops-layout--workspace {
  grid-template-columns: minmax(520px, 1.05fr) minmax(420px, 0.95fr);
}

.ops-main {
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

.tenant-context-title {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.tenant-context-name {
  font-size: 14px;
  font-weight: 650;
  color: var(--td-text-color-primary);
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

.tenant-context-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.ops-overview-section {
  margin-bottom: 18px;
}

.ops-dashboard-controls {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  flex-wrap: wrap;

  :deep(.t-input-number) {
    width: 120px;
  }
}

.ops-kpi-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 16px;
}

.ops-kpi {
  min-width: 0;
  padding: 12px 13px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);
  display: flex;
  flex-direction: column;
  gap: 5px;

  strong {
    font-size: 22px;
    line-height: 1.2;
    font-weight: 650;
    font-variant-numeric: tabular-nums;
  }

  span:last-child {
    color: var(--td-text-color-secondary);
    font-size: 12px;
    line-height: 1.4;
  }
}

.ops-kpi-label {
  color: var(--td-text-color-secondary);
  font-size: 12px;
  font-weight: 600;
}

.ops-insight-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.ops-panel {
  min-width: 0;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  padding: 13px;
  background: var(--td-bg-color-container);
}

.ops-panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 12px;

  h3 {
    margin: 0;
    font-size: 14px;
    font-weight: 600;
  }

  span {
    color: var(--td-text-color-secondary);
    font-size: 12px;
    white-space: nowrap;
  }
}

.trend-list,
.rank-list,
.connector-list {
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.trend-row {
  display: grid;
  grid-template-columns: 74px minmax(0, 1fr);
  gap: 8px;
  align-items: center;
  font-size: 12px;
}

.trend-bars {
  min-width: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 6px;
  align-items: center;
}

.trend-track {
  height: 7px;
  border-radius: 999px;
  background: var(--td-bg-color-secondarycontainer);
  overflow: hidden;
}

.trend-fill {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: var(--td-brand-color);
}

.trend-no-answer {
  grid-column: 1 / -1;
  color: var(--td-text-color-secondary);
}

.rank-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  font-size: 12px;

  strong {
    font-variant-numeric: tabular-nums;
  }
}

.rank-title {
  display: block;
  color: var(--td-text-color-primary);
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 210px;
}

.rank-meta {
  display: block;
  margin-top: 2px;
  color: var(--td-text-color-secondary);
}

.connector-row {
  display: grid;
  grid-template-columns: 56px minmax(0, 1fr) 32px;
  align-items: center;
  gap: 8px;
  font-size: 12px;

  strong {
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
}

.ops-dashboard-foot {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  margin-top: 12px;
  color: var(--td-text-color-placeholder);
  font-size: 12px;
}

.ops-side {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.ops-side--workspace {
  min-width: 0;
}

.ops-section {
  background: var(--td-bg-color-container);
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  padding: 18px;
  box-sizing: border-box;
}

.leads-section {
  min-width: 0;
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

.lead-filters {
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

.tenants-table-shell {
  margin-bottom: 0;
}

.lead-cell {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.lead-name {
  font-weight: 600;
  color: var(--td-text-color-primary);
}

.lead-meta {
  font-size: 12px;
  color: var(--td-text-color-secondary);
  overflow: hidden;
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

.tenant-query,
.usage-toolbar {
  display: flex;
  gap: 8px;
  align-items: center;
  margin-bottom: 14px;
  padding: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);
}

.template-toolbar,
.permission-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 14px;
  padding: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);

  :deep(.t-input),
  :deep(.t-input-number) {
    width: 180px;
  }
}

.tenant-input {
  flex: 1;
}

.period-input {
  width: 96px;
}

.subscription-form {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.subscription-order-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 18px;
  padding-top: 18px;
  border-top: 1px solid var(--td-component-stroke);

  > div {
    display: grid;
    gap: 4px;
    min-width: 0;
  }

  strong {
    font-size: 14px;
  }

  span {
    color: var(--td-text-color-secondary);
    font-size: 13px;
  }
}

.order-filters {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 14px;
  padding: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);
}

.orders-table-shell {
  margin-top: 0;
}

.order-drawer {
  display: grid;
  gap: 18px;
}

.drawer-tags {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 10px;
}

.order-detail-grid {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.order-action-panel {
  display: grid;
  gap: 12px;
  padding: 14px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);
}

.order-action-panel--readonly {
  color: var(--td-text-color-secondary);
}

.action-hint {
  color: var(--td-text-color-secondary);
  font-size: 12px;
  line-height: 20px;
}

.drawer-action-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.readonly-money-line {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border-radius: 8px;
  background: var(--td-bg-color-container);

  span {
    color: var(--td-text-color-secondary);
    font-size: 13px;
  }
}

.form-field {
  min-width: 0;
}

.form-field--wide,
.form-actions {
  grid-column: 1 / -1;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
}

.field-label {
  display: block;
  margin-top: 4px;
  margin-bottom: 2px;
  font-size: 12px;
  font-weight: 600;
  color: var(--td-text-color-secondary);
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

.small-empty--tight {
  padding: 6px 0;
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
  font-size: 13px;
  font-weight: 600;
  color: var(--td-text-color-primary);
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

.permission-form-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: 10px;
}

.permission-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px 13px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);

  h3 {
    margin: 0;
    font-size: 13px;
    font-weight: 600;
  }
}

.permission-policy-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.permission-policy-note {
  padding: 7px 9px;
  border-radius: 6px;
  background: var(--td-bg-color-secondarycontainer);
  color: var(--td-text-color-secondary);
  font-size: 12px;
  line-height: 1.45;
}

.permission-summary {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
  margin-top: 12px;

  div {
    padding: 9px 10px;
    border-radius: 8px;
    background: var(--td-bg-color-secondarycontainer);
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  strong {
    font-size: 18px;
    font-variant-numeric: tabular-nums;
  }

  span {
    color: var(--td-text-color-secondary);
    font-size: 12px;
  }
}

.permission-policy-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
  margin-top: 12px;
}

.permission-policy-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  gap: 8px;
  color: var(--td-text-color-secondary);
  font-size: 12px;
  overflow-wrap: anywhere;
}

.permission-policy-subject {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 4px;
  align-items: center;
}

.permission-policy-status {
  padding: 1px 5px;
  border-radius: 4px;
  background: var(--td-warning-color-1);
  color: var(--td-warning-color-7);
  white-space: nowrap;
}

.permission-policy-status--active {
  background: var(--td-success-color-1);
  color: var(--td-success-color-7);
}

.section-footer--compact {
  padding-top: 4px;
}

.lead-drawer {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.drawer-summary {
  padding: 14px 16px;
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);

  h3 {
    margin: 0 0 6px;
    font-size: 18px;
  }

  p {
    margin: 3px 0 0;
    color: var(--td-text-color-secondary);
    font-size: 13px;
  }
}

.drawer-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  font-size: 13px;
}

.drawer-message {
  padding: 12px 14px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;

  p {
    margin: 6px 0 0;
    color: var(--td-text-color-primary);
    line-height: 1.6;
  }
}

@media (max-width: 1180px) {
  .ops-layout,
  .ops-layout--workspace {
    grid-template-columns: 1fr;
  }

  .ops-kpi-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .ops-insight-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .ops-side {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .subscription-order-link {
    flex-direction: column;
    align-items: stretch;
  }
}

@media (max-width: 760px) {
  .lex-ops-page {
    padding: 18px 14px 24px;
  }

  .lex-ops-header,
  .section-bar {
    flex-direction: column;
  }

  .ops-dashboard-controls,
  .ops-dashboard-controls :deep(.t-input-number),
  .ops-kpi-grid,
  .ops-insight-grid {
    width: 100%;
  }

  .tenant-context-grid {
    flex-direction: column;
  }

  .tenant-context-side {
    justify-content: flex-start;
  }

  .ops-dashboard-controls,
  .lead-filters,
  .tenant-filters,
  .tenant-query,
  .usage-toolbar,
  .template-toolbar,
  .filter-input,
  .filter-select,
  .ops-side {
    width: 100%;
  }

  .lead-filters,
  .tenant-filters,
  .tenant-query,
  .usage-toolbar,
  .template-toolbar,
  .ops-side {
    display: flex;
    flex-direction: column;
  }

  .ops-kpi-grid,
  .ops-insight-grid,
  .subscription-form,
  .addon-create-box,
  .usage-list,
  .template-list--grid {
    grid-template-columns: 1fr;
  }

  .form-field--wide,
  .form-actions {
    grid-column: auto;
  }

  .ops-dashboard-foot {
    flex-direction: column;
  }
}
</style>
