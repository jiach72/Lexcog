<template>
  <div class="billing-page">
    <div class="billing-header">
      <div>
        <h1>套餐与账单</h1>
        <p>查看当前套餐、购买更高套餐或扩容包，并跟踪订单确认状态。</p>
      </div>
      <div class="billing-header-actions">
        <t-button variant="outline" :loading="loading" @click="loadBilling">
          <template #icon><t-icon name="refresh" /></template>
          刷新
        </t-button>
      </div>
    </div>

    <t-loading :loading="loading && !initialLoaded" text="加载账单信息...">
      <div class="billing-grid">
        <section class="billing-section billing-section--summary">
          <div class="section-bar">
            <div>
              <h2>当前套餐</h2>
              <p>当前空间的订阅状态和本月核心用量。</p>
            </div>
            <t-button variant="text" @click="scrollToOrders">订单历史</t-button>
          </div>

          <div v-if="subscription" class="summary-layout">
            <div class="plan-state">
              <span class="plan-name">{{ currentPlanLabel }}</span>
              <t-tag size="small" variant="light" theme="primary">
                {{ subscriptionStatusLabel(subscription.status) }}
              </t-tag>
              <span class="plan-expiry">{{ subscriptionExpiresText }}</span>
            </div>
            <div v-if="runtimeSummary.length" class="runtime-grid">
              <div v-for="item in runtimeSummary" :key="item.label" class="runtime-item">
                <span>{{ item.label }}</span>
                <strong>{{ item.value }}</strong>
              </div>
            </div>
            <div v-if="usageCounters.length" class="usage-grid">
              <div v-for="counter in usageCounters" :key="counter.metric" class="usage-item">
                <div class="usage-item-head">
                  <span>{{ usageMetricLabel(counter.metric) }}</span>
                  <span>{{ formatUsageValue(counter.metric, counter.used) }} / {{ usageLimitText(counter) }}</span>
                </div>
                <t-progress
                  :percentage="usagePercent(counter)"
                  :status="usageProgressStatus(counter)"
                  :label="false"
                  size="small"
                />
              </div>
            </div>
            <t-empty v-else class="small-empty small-empty--tight" description="暂无本月用量记录" />
          </div>
          <t-empty v-else class="small-empty" :description="commercialError || '当前空间暂未配置商业套餐'" />
        </section>

        <section v-if="orderStatusSummary.length" class="billing-section billing-section--orders-status">
          <div class="section-bar">
            <div>
              <h2>订单处理状态</h2>
              <p>下单后先进入平台确认；扩容确认后额度生效，退款后额度停止继续叠加。</p>
            </div>
            <t-button variant="text" @click="scrollToOrders">查看全部</t-button>
          </div>

          <div class="status-summary-grid">
            <button
              v-for="item in orderStatusSummary"
              :key="item.status"
              class="status-summary-item"
              type="button"
              @click="scrollToOrders"
            >
              <span>{{ item.label }}</span>
              <strong>{{ item.count }}</strong>
              <small>{{ item.hint }}</small>
            </button>
          </div>
        </section>

        <section class="billing-section">
          <div class="section-bar">
            <div>
              <h2>套餐升级</h2>
              <p>仅支持升级到更高套餐；Enterprise 订单由平台顾问处理。</p>
            </div>
          </div>

          <div v-if="planUpgradeCards.length" class="plan-grid">
            <div
              v-for="card in planUpgradeCards"
              :key="card.code"
              class="plan-card"
              :class="{ 'is-current': card.isCurrent, 'is-disabled': !canBuyPlan(card) }"
            >
              <div class="plan-card-main">
                <div class="plan-title-row">
                  <span class="plan-title">{{ card.title }}</span>
                  <t-tag v-if="card.isCurrent" size="small" theme="primary" variant="light">当前套餐</t-tag>
                </div>
                <span class="plan-price">{{ card.priceLabel }}</span>
                <span v-if="card.annualPriceLabel" class="plan-meta">{{ card.annualPriceLabel }}</span>
                <p>{{ card.description }}</p>
                <div class="plan-quota">
                  <span v-for="item in card.quotaSummary.slice(0, 5)" :key="item">{{ item }}</span>
                </div>
                <div v-if="card.highlights.length" class="plan-highlights">
                  <span v-for="item in card.highlights" :key="item">{{ item }}</span>
                </div>
              </div>
              <div class="plan-action">
                <span v-if="card.isCurrent" class="muted">已在使用</span>
                <span v-else-if="!hasTenantBillingRole" class="muted">仅 Owner / Admin 可提交</span>
                <t-button
                  v-else-if="pendingOrderForPlan(card)"
                  variant="text"
                  theme="warning"
                  @click="scrollToOrders"
                >
                  待平台确认
                </t-button>
                <t-button
                  v-else-if="pendingPlanOrder"
                  variant="text"
                  theme="warning"
                  @click="scrollToOrders"
                >
                  先处理待确认升级订单
                </t-button>
                <t-button
                  v-else
                  theme="primary"
                  :variant="card.isContactSales ? 'outline' : 'base'"
                  :disabled="!canBuyPlan(card) || Boolean(submittingPlanCode)"
                  :loading="submittingPlanCode === card.code"
                  @click="submitPlanOrder(card)"
                >
                  {{ card.isContactSales ? '联系顾问' : `升级到${card.title}` }}
                </t-button>
              </div>
            </div>
          </div>
          <t-empty v-else class="small-empty" description="暂无可用套餐" />
        </section>

        <section class="billing-section">
          <div class="section-bar">
            <div>
              <h2>扩容包购买</h2>
              <p>提交后生成待确认订单，平台确认后叠加额度。</p>
            </div>
          </div>

          <div v-if="addonProducts.length" class="addon-grid">
            <div v-for="product in addonProducts" :key="product.code" class="addon-row">
              <div class="addon-main">
                <span class="addon-title">{{ product.name || product.code }}</span>
                <span class="addon-desc">{{ productDescription(product) }}</span>
                <span class="addon-meta">按月生效，确认后进入当前账期额度</span>
              </div>
              <div class="addon-action">
                <span class="addon-price">{{ formatCurrency(product.monthly_price_cents) }} / 月</span>
                <t-input-number
                  v-model="addonQuantities[product.code]"
                  theme="normal"
                  size="small"
                  :min="1"
                  :max="99"
                  :step="1"
                  class="quantity-input"
                  :disabled="!canBuyAddons"
                />
                <t-button
                  theme="primary"
                  variant="outline"
                  :disabled="!canBuyAddons"
                  @click="openAddonConfirm(product)"
                >
                  购买
                </t-button>
              </div>
            </div>
          </div>
          <t-empty v-else class="small-empty" description="暂无可购买扩容包" />

          <div v-if="purchaseUnavailableText" class="permission-note">
            {{ purchaseUnavailableText }}
          </div>
        </section>

        <section ref="ordersSectionRef" class="billing-section">
          <div class="section-bar">
            <div>
              <h2>订单历史</h2>
              <p>统一显示套餐升级、顾问处理和扩容订单。</p>
            </div>
          </div>

          <div class="data-table-shell">
            <t-table
              row-key="id"
              :data="orders"
              :columns="orderColumns"
              :loading="ordersLoading"
              size="medium"
              hover
              :empty="'暂无订单'"
            >
              <template #item="{ row }">
                <div class="order-item">
                  <span class="order-title">{{ orderItemLabel(row, addonProducts) }}</span>
                  <span class="order-meta">#{{ row.id }} · {{ orderTypeLabel(row.order_type) }}</span>
                </div>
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
                <div class="order-actions">
                  <t-button
                    v-if="canCancelOrder(row)"
                    size="small"
                    variant="text"
                    theme="danger"
                    :loading="mutatingOrderId === row.id"
                    @click="cancelOrder(row)"
                  >
                    取消
                  </t-button>
                  <span v-else-if="row.status === 'pending'" class="muted">待平台确认</span>
                  <span v-else-if="row.status === 'confirmed'" class="muted">退款请联系平台管理员</span>
                  <span v-else class="muted">-</span>
                </div>
              </template>
            </t-table>
          </div>
        </section>
      </div>
    </t-loading>

    <t-drawer
      v-model:visible="addonConfirmVisible"
      header="确认扩容订单"
      size="440px"
      :confirm-btn="{ content: '提交订单', loading: submittingAddon }"
      cancel-btn="取消"
      destroy-on-close
      @confirm="submitAddonOrder"
    >
      <div v-if="pendingAddon" class="confirm-drawer">
        <div class="confirm-summary">
          <span class="confirm-title">{{ pendingAddon.name || pendingAddon.code }}</span>
          <span>{{ productDescription(pendingAddon) }}</span>
        </div>
        <div class="confirm-lines">
          <div>
            <span>数量</span>
            <strong>{{ pendingAddonQuantity }}</strong>
          </div>
          <div>
            <span>单价</span>
            <strong>{{ formatCurrency(pendingAddon.monthly_price_cents) }} / 月</strong>
          </div>
          <div>
            <span>订单金额</span>
            <strong>{{ formatCurrency(pendingAddon.monthly_price_cents * pendingAddonQuantity) }}</strong>
          </div>
        </div>
        <label class="field-label">备注</label>
        <t-textarea v-model="addonNote" :autosize="{ minRows: 3, maxRows: 5 }" placeholder="可填写业务说明，便于平台确认" />
      </div>
    </t-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { MessagePlugin } from 'tdesign-vue-next'
import type { PrimaryTableCol, TableRowData } from 'tdesign-vue-next/es/table/type'
import { useAuthStore } from '@/stores/auth'
import { canPurchaseAddonsForContext } from '@/stores/commercialCapabilityAccess'
import {
  cancelLexOrder,
  createLexOrder,
  getCurrentLexCapabilities,
  getCurrentLexSubscription,
  listCurrentLexUsageCounters,
  listLexAddonProducts,
  listLexOrders,
  listPublicPlans,
  type LexAddonOrder,
  type LexAddonProduct,
  type LexTenantCapabilities,
  type LexTenantSubscription,
  type LexUsageCounter,
} from '@/api/lex-commercial'
import {
  addonOrderStatusLabel,
  addonOrderStatusTheme,
  addonProductDescription,
  buildPlanUpgradeCards,
  canCancelTenantBillingOrder,
  defaultUsagePeriod,
  formatCurrency,
  formatLexOpsDateTime,
  formatNumber,
  formatUsageValue,
  findAnyPendingPlanOrder,
  findPendingPlanOrder,
  hasTenantBillingManagerRole,
  orderItemLabel,
  orderTypeLabel,
  planLabel,
  subscriptionStatusLabel,
  usageMetricLabel,
  usagePercent,
  usageState,
  type PlanUpgradeCard,
} from '@/views/lex-ops/lexCommercialViewModel'

const authStore = useAuthStore()

const loading = ref(false)
const ordersLoading = ref(false)
const initialLoaded = ref(false)
const commercialError = ref('')
const subscription = ref<LexTenantSubscription | null>(null)
const capabilities = ref<LexTenantCapabilities | null>(null)
const usageCounters = ref<LexUsageCounter[]>([])
const plans = ref<any[]>([])
const addonProducts = ref<LexAddonProduct[]>([])
const orders = ref<LexAddonOrder[]>([])
const addonQuantities = ref<Record<string, number>>({})
const submittingPlanCode = ref('')
const mutatingOrderId = ref<number | null>(null)
const submittingAddon = ref(false)
const addonConfirmVisible = ref(false)
const pendingAddon = ref<LexAddonProduct | null>(null)
const addonNote = ref('')
const usagePeriod = ref(defaultUsagePeriod())
const ordersSectionRef = ref<HTMLElement | null>(null)

const currentTenantRole = computed(() => authStore.currentTenantRole || '')
const currentPlanCode = computed(() => String(subscription.value?.plan_code || '').trim().toLowerCase())
const currentPlanLabel = computed(() => subscription.value ? planLabel(subscription.value.plan_code) : '未配置套餐')
const hasTenantBillingRole = computed(() => hasTenantBillingManagerRole(currentTenantRole.value, authStore.isSystemAdmin))
const canBuyAddons = computed(() => canPurchaseAddonsForContext({
  planCode: currentPlanCode.value,
  currentTenantRole: currentTenantRole.value,
  canAccessAllTenants: authStore.canAccessAllTenants,
  isSystemAdmin: authStore.isSystemAdmin,
}))
const purchaseUnavailableText = computed(() => {
  if (!hasTenantBillingRole.value) return 'Viewer 账号只能查看订单和用量，购买或取消订单需要 Owner / Admin 权限。'
  if (!canBuyAddons.value && currentPlanCode.value === 'enterprise') return '企业版扩容由平台顾问报价处理，后台确认后再调整额度。'
  if (!canBuyAddons.value) return '当前套餐暂不支持自助购买扩容包。'
  return ''
})
const currentUserId = computed(() => authStore.currentUserId || authStore.user?.id || '')
const planUpgradeCards = computed<PlanUpgradeCard[]>(() => buildPlanUpgradeCards(plans.value, currentPlanCode.value))
const pendingPlanOrder = computed(() => findAnyPendingPlanOrder(orders.value))
const pendingAddonQuantity = computed(() => {
  if (!pendingAddon.value) return 1
  return Math.max(1, Math.floor(Number(addonQuantities.value[pendingAddon.value.code] || 1)))
})
const orderStatusSummary = computed(() => {
  const counts = orders.value.reduce<Record<string, number>>((acc, order) => {
    const status = String(order.status || '').trim().toLowerCase()
    if (!status) return acc
    acc[status] = (acc[status] || 0) + 1
    return acc
  }, {})
  return [
    { status: 'pending', label: '待平台确认', count: counts.pending || 0, hint: '可取消自己提交的待确认订单' },
    { status: 'confirmed', label: '已生效', count: counts.confirmed || 0, hint: '套餐或扩容已由平台确认' },
    { status: 'rejected', label: '已拒绝', count: counts.rejected || 0, hint: '查看原因后可重新提交' },
    { status: 'refunded', label: '已退款', count: counts.refunded || 0, hint: '扩容额度已停止叠加' },
  ].filter((item) => item.count > 0)
})

const subscriptionExpiresText = computed(() => {
  if (!subscription.value) return '当前空间暂未配置商业套餐'
  if (!subscription.value.expires_at) return '长期有效'
  return `到期 ${formatDate(subscription.value.expires_at)}`
})
const runtimeSummary = computed(() => {
  const caps = capabilities.value
  if (!caps) return []
  return [
    { label: '问答并发', value: caps.model_concurrent_requests > 0 ? `${formatNumber(caps.model_concurrent_requests)} 路` : '联系顾问' },
    { label: '队列深度', value: caps.model_queue_depth > 0 ? `${formatNumber(caps.model_queue_depth)} 条` : '联系顾问' },
    { label: '队列优先级', value: modelQueuePriorityText(caps.model_queue_priority) },
    {
      label: '批量速度',
      value: caps.batch_embedding_chunks_per_minute > 0
        ? `${formatNumber(caps.batch_embedding_chunks_per_minute)} chunks/min`
        : '联系顾问',
    },
  ]
})

const orderColumns: PrimaryTableCol<TableRowData>[] = [
  { colKey: 'item', title: '订单内容', minWidth: 260 },
  { colKey: 'quantity', title: '数量', width: 90 },
  { colKey: 'amount', title: '金额', width: 110 },
  { colKey: 'status', title: '状态', width: 110 },
  { colKey: 'created_at', title: '创建时间', width: 170 },
  { colKey: 'operation', title: '操作', width: 170, fixed: 'right' },
]

function formatDate(value: string): string {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit' }).format(date)
}

function usageLimitText(counter: LexUsageCounter): string {
  return counter.limit > 0 ? formatUsageValue(counter.metric, counter.limit) : '不限'
}

function usageProgressStatus(counter: LexUsageCounter): 'success' | 'warning' | 'error' | 'active' {
  const state = usageState(counter)
  if (state === 'danger') return 'error'
  if (state === 'warning') return 'warning'
  return 'success'
}

function modelQueuePriorityText(value: string): string {
  const normalized = String(value || '').trim().toLowerCase()
  if (normalized === 'low') return '低优先级'
  if (normalized === 'normal') return '标准'
  if (normalized === 'high') return '高优先级'
  if (normalized === 'dedicated') return '专属'
  return normalized || '标准'
}

function productDescription(product: LexAddonProduct): string {
  return addonProductDescription(product)
}

function planOrderType(card: PlanUpgradeCard): 'enterprise_contact' | 'plan_upgrade' {
  return card.isContactSales ? 'enterprise_contact' : 'plan_upgrade'
}

function pendingOrderForPlan(card: PlanUpgradeCard): LexAddonOrder | undefined {
  return findPendingPlanOrder(orders.value, planOrderType(card), card.code)
}

function canBuyPlan(card: PlanUpgradeCard): boolean {
  return hasTenantBillingRole.value && !card.isCurrent && !pendingPlanOrder.value
}

function canCancelOrder(order: LexAddonOrder): boolean {
  return canCancelTenantBillingOrder(order, currentUserId.value, currentTenantRole.value, authStore.isSystemAdmin)
}

function hydrateAddonQuantities() {
  for (const product of addonProducts.value) {
    if (!addonQuantities.value[product.code]) addonQuantities.value[product.code] = 1
  }
}

async function loadBilling() {
  loading.value = true
  commercialError.value = ''
  try {
    const [subResp, capsResp, usageResp, plansResp, productsResp] = await Promise.all([
      getCurrentLexSubscription(),
      getCurrentLexCapabilities(),
      listCurrentLexUsageCounters(usagePeriod.value),
      listPublicPlans(),
      listLexAddonProducts(),
    ])
    subscription.value = subResp.data || null
    capabilities.value = capsResp.data || null
    usageCounters.value = usageResp.data || []
    plans.value = plansResp.data || []
    addonProducts.value = productsResp.data || []
    if (usageResp.period) usagePeriod.value = usageResp.period
    hydrateAddonQuantities()
  } catch (err: any) {
    subscription.value = null
    capabilities.value = null
    usageCounters.value = []
    plans.value = []
    addonProducts.value = []
    commercialError.value = err?.status === 404 ? '当前空间暂未配置商业套餐' : (err?.message || '账单信息加载失败')
  } finally {
    loading.value = false
    initialLoaded.value = true
  }
  await loadOrders()
}

async function loadOrders() {
  ordersLoading.value = true
  try {
    const resp = await listLexOrders({ limit: 50 }, { scope: 'me' })
    if (!resp.success) {
      MessagePlugin.error(resp.message || '订单加载失败')
      return
    }
    orders.value = resp.data || []
  } catch (err: any) {
    MessagePlugin.error(err?.message || '订单加载失败')
  } finally {
    ordersLoading.value = false
  }
}

async function submitPlanOrder(card: PlanUpgradeCard) {
  if (submittingPlanCode.value) return
  if (pendingOrderForPlan(card)) {
    MessagePlugin.info('该套餐已有待确认订单')
    scrollToOrders()
    return
  }
  if (pendingPlanOrder.value) {
    MessagePlugin.warning('已有待确认升级订单，请先取消或等待平台处理')
    scrollToOrders()
    return
  }
  if (!canBuyPlan(card)) return
  submittingPlanCode.value = card.code
  try {
    const resp = await createLexOrder({
      order_type: planOrderType(card),
      quantity: 1,
      current_plan_code: currentPlanCode.value,
      target_plan_code: card.code,
      notes: `${currentPlanLabel.value} -> ${card.title}`,
    }, { scope: 'me' })
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '订单提交失败')
      return
    }
    orders.value = [resp.data, ...orders.value.filter((item) => item.id !== resp.data?.id)]
    MessagePlugin.success(card.isContactSales ? '顾问处理订单已提交' : '升级订单已提交，待平台确认')
  } catch (err: any) {
    MessagePlugin.error(err?.message || '订单提交失败')
  } finally {
    submittingPlanCode.value = ''
  }
}

function openAddonConfirm(product: LexAddonProduct) {
  if (!canBuyAddons.value) {
    MessagePlugin.warning(purchaseUnavailableText.value || '当前不可购买扩容包')
    return
  }
  pendingAddon.value = product
  addonNote.value = ''
  addonConfirmVisible.value = true
}

async function submitAddonOrder() {
  if (!pendingAddon.value) return
  submittingAddon.value = true
  try {
    const resp = await createLexOrder({
      order_type: 'addon',
      product_code: pendingAddon.value.code,
      quantity: pendingAddonQuantity.value,
      notes: addonNote.value.trim() || '租户账单页自助提交，待平台确认',
    }, { scope: 'me' })
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '扩容订单提交失败')
      return
    }
    orders.value = [resp.data, ...orders.value.filter((item) => item.id !== resp.data?.id)]
    addonConfirmVisible.value = false
    MessagePlugin.success('扩容订单已提交，待平台确认')
  } catch (err: any) {
    MessagePlugin.error(err?.message || '扩容订单提交失败')
  } finally {
    submittingAddon.value = false
  }
}

async function cancelOrder(order: LexAddonOrder) {
  if (!canCancelOrder(order)) {
    MessagePlugin.warning('只能取消自己提交且仍待确认的订单')
    return
  }
  mutatingOrderId.value = order.id
  try {
    const resp = await cancelLexOrder(order.id)
    if (!resp.success || !resp.data) {
      MessagePlugin.error(resp.message || '订单取消失败')
      return
    }
    const idx = orders.value.findIndex((item) => item.id === resp.data?.id)
    if (idx >= 0) orders.value.splice(idx, 1, resp.data)
    MessagePlugin.success('订单已取消')
  } catch (err: any) {
    MessagePlugin.error(err?.message || '订单取消失败')
  } finally {
    mutatingOrderId.value = null
  }
}

function scrollToOrders() {
  ordersSectionRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

onMounted(() => {
  void loadBilling()
})
</script>

<style lang="less" scoped>
.billing-page {
  flex: 1;
  min-width: 0;
  min-height: 0;
  overflow: auto;
  padding: 26px 30px 34px;
  background: var(--td-bg-color-page);
  color: var(--td-text-color-primary);
}

.billing-header,
.section-bar,
.usage-item-head,
.plan-title-row,
.addon-row,
.addon-action,
.confirm-lines div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.billing-header {
  margin-bottom: 18px;

  h1 {
    margin: 0 0 6px;
    font-size: 24px;
    line-height: 32px;
    letter-spacing: 0;
  }

  p {
    margin: 0;
    color: var(--td-text-color-secondary);
  }
}

.billing-grid {
  display: grid;
  gap: 16px;
}

.billing-section {
  padding: 18px;
  background: var(--td-bg-color-container);
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
}

.billing-section--orders-status {
  border-color: var(--td-brand-color-light);
}

.section-bar {
  margin-bottom: 16px;

  h2 {
    margin: 0 0 4px;
    font-size: 17px;
    line-height: 24px;
  }

  p {
    margin: 0;
    color: var(--td-text-color-secondary);
    font-size: 13px;
  }
}

.summary-layout {
  display: grid;
  grid-template-columns: minmax(220px, 280px) 1fr;
  gap: 18px;
}

.plan-state {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
  padding: 16px;
  background: var(--td-bg-color-secondarycontainer);
  border-radius: 8px;
}

.plan-name {
  font-size: 24px;
  font-weight: 700;
  line-height: 30px;
}

.plan-expiry,
.muted,
.addon-meta,
.order-meta,
.plan-meta,
.permission-note {
  color: var(--td-text-color-secondary);
  font-size: 13px;
}

.usage-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.runtime-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.runtime-item {
  min-width: 0;
  padding: 10px 12px;
  background: var(--td-bg-color-secondarycontainer);
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;

  span {
    display: block;
    color: var(--td-text-color-secondary);
    font-size: 12px;
    line-height: 18px;
  }

  strong {
    display: block;
    margin-top: 4px;
    color: var(--td-text-color-primary);
    font-size: 14px;
    line-height: 20px;
  }
}

.usage-item {
  min-width: 0;
  padding: 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
}

.usage-item-head {
  margin-bottom: 8px;
  font-size: 13px;
}

.plan-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.plan-card {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  min-height: 320px;
  padding: 16px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);

  &.is-current {
    border-color: var(--td-brand-color);
    background: var(--td-brand-color-light);
  }

  &.is-disabled:not(.is-current) {
    opacity: 0.78;
  }

  p {
    min-height: 44px;
    margin: 10px 0 12px;
    color: var(--td-text-color-secondary);
    font-size: 13px;
    line-height: 22px;
  }
}

.plan-title,
.addon-title,
.order-title,
.confirm-title {
  font-weight: 700;
}

.plan-price {
  display: block;
  margin-top: 12px;
  font-size: 20px;
  font-weight: 700;
}

.plan-quota,
.plan-highlights {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 10px;

  span {
    padding: 4px 7px;
    color: var(--td-text-color-secondary);
    font-size: 12px;
    background: var(--td-bg-color-secondarycontainer);
    border-radius: 6px;
  }
}

.plan-action {
  margin-top: 16px;
}

.addon-grid {
  display: grid;
  gap: 10px;
}

.addon-row {
  padding: 14px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
}

.addon-main,
.order-item,
.confirm-summary {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.addon-desc {
  color: var(--td-text-color-secondary);
  font-size: 13px;
}

.addon-price {
  min-width: 92px;
  text-align: right;
  font-weight: 700;
}

.quantity-input {
  width: 92px;
}

.permission-note {
  margin-top: 12px;
}

.status-summary-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.status-summary-item {
  display: grid;
  gap: 6px;
  min-width: 0;
  padding: 12px;
  text-align: left;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);
  cursor: pointer;

  &:hover {
    border-color: var(--td-brand-color);
  }

  span,
  small {
    color: var(--td-text-color-secondary);
    font-size: 12px;
    line-height: 18px;
  }

  strong {
    color: var(--td-text-color-primary);
    font-size: 22px;
    line-height: 28px;
  }
}

.data-table-shell {
  overflow: hidden;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
}

.order-actions {
  min-height: 24px;
  display: flex;
  align-items: center;
}

.small-empty {
  padding: 28px 0;
}

.small-empty--tight {
  padding: 16px 0;
}

.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace;
  font-size: 12px;
  color: var(--td-text-color-secondary);
}

.confirm-drawer {
  display: grid;
  gap: 18px;
}

.confirm-summary {
  padding: 14px;
  background: var(--td-bg-color-secondarycontainer);
  border-radius: 8px;
}

.confirm-lines {
  display: grid;
  gap: 10px;
}

.field-label {
  display: block;
  margin-bottom: 8px;
  color: var(--td-text-color-secondary);
  font-size: 13px;
  font-weight: 600;
}

@media (max-width: 1180px) {
  .summary-layout,
  .runtime-grid,
  .usage-grid,
  .plan-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .status-summary-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 760px) {
  .billing-page {
    padding: 18px 14px 24px;
  }

  .billing-header,
  .section-bar,
  .summary-layout,
  .runtime-grid,
  .usage-grid,
  .plan-grid,
  .addon-row,
  .addon-action {
    display: grid;
    grid-template-columns: 1fr;
    align-items: stretch;
  }

  .addon-action {
    justify-items: start;
  }

  .status-summary-grid {
    grid-template-columns: 1fr;
  }

  .addon-price {
    text-align: left;
  }
}
</style>
