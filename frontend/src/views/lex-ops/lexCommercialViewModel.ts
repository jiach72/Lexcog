import type {
  LexAgentTemplateEnablement,
  LexAnswerFeedbackRating,
  LexAddonOrder,
  LexAddonProduct,
  LexOrderType,
  LexLeadStatus,
  LexPlan,
  LexPlanCode,
  LexSubscriptionStatus,
  LexUsageCounter,
} from '@/api/lex-commercial'

export const PLAN_LABELS: Record<string, string> = {
  lite: '免费版',
  standard: '标准版',
  pro: '专业版',
  enterprise: '企业版',
}

export const LEAD_STATUS_LABELS: Record<string, string> = {
  new: '新线索',
  contacted: '已联系',
  qualified: '已确认',
  converted: '已转化',
  lost: '已流失',
}

export const SUBSCRIPTION_STATUS_LABELS: Record<string, string> = {
  trialing: '体验中',
  active: '生效中',
  paused: '已暂停',
  expired: '已过期',
  cancelled: '已取消',
}

export const USAGE_METRIC_LABELS: Record<string, string> = {
  users: '用户数',
  knowledge_spaces: '知识空间',
  storage_bytes: '文档容量',
  qa_count: '问答次数',
  model_calls: '模型调用',
  documents_count: '解析文档',
}

export const LEX_AUDIT_ACTION_LABELS: Record<string, string> = {
  'lex.lead_submitted': '企业咨询',
  'lex.plan_changed': '套餐调整',
  'lex.qa_asked': '发起问答',
  'lex.answer_feedback_submitted': '答案反馈',
  'lex.citation_viewed': '查看引用',
  'lex.permission_changed': '权限变更',
  'lex.document_downloaded': '文档下载',
  'lex.export_created': '导出创建',
  'lex.model_called': '模型调用',
  'lex.model_gateway_event': '模型网关事件',
  'lex.connector_synced': '连接器同步',
  'lex.admin_impersonated': '管理员代操作',
  'lex.agent_template_enabled': '模板启用',
  'lex.addon_order_created': '扩容下单',
  'lex.addon_order_confirmed': '扩容确认',
  'lex.addon_order_cancelled': '扩容取消',
  'lex.order_rejected': '订单拒绝',
  'lex.order_refunded': '订单退款',
  'lex.plan_upgrade_confirmed': '套餐升级确认',
}

export const ORDER_TYPE_LABELS: Record<string, string> = {
  addon: '扩容包',
  plan_upgrade: '套餐升级',
  enterprise_contact: '顾问处理',
}

export const ADDON_ORDER_STATUS_LABELS: Record<string, string> = {
  pending: '待确认',
  confirmed: '已确认',
  cancelled: '已取消',
  rejected: '已拒绝',
  refunded: '已退款',
}

export const ANSWER_FEEDBACK_RATING_LABELS: Record<string, string> = {
  helpful: '有帮助',
  unhelpful: '需改进',
}

export const AUDIT_OUTCOME_LABELS: Record<string, string> = {
  success: '成功',
  denied: '拒绝',
  failed: '失败',
}

export const CONNECTOR_STATUS_LABELS: Record<string, string> = {
  active: '正常',
  syncing: '同步中',
  error: '异常',
  paused: '已暂停',
  disabled: '已停用',
  pending: '待配置',
}

export const AGENT_TEMPLATE_STATUS_LABELS: Record<string, string> = {
  enabled: '已启用',
  disabled: '已停用',
}

const ZH_CN_NUMBER_FORMATTER = new Intl.NumberFormat('zh-CN')
const ZH_CN_LEX_OPS_DATETIME_FORMATTER = new Intl.DateTimeFormat('zh-CN', {
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
})

export function planLabel(code?: LexPlanCode | null): string {
  if (!code) return '-'
  const normalized = String(code).trim().toLowerCase()
  return PLAN_LABELS[normalized] || String(code)
}

export function leadStatusLabel(status?: LexLeadStatus | null): string {
  if (!status) return '-'
  const normalized = String(status).trim().toLowerCase()
  return LEAD_STATUS_LABELS[normalized] || String(status)
}

export function subscriptionStatusLabel(status?: LexSubscriptionStatus | null): string {
  if (!status) return '-'
  const normalized = String(status).trim().toLowerCase()
  return SUBSCRIPTION_STATUS_LABELS[normalized] || String(status)
}

export function usageMetricLabel(metric?: string | null): string {
  if (!metric) return '-'
  const normalized = String(metric).trim().toLowerCase()
  return USAGE_METRIC_LABELS[normalized] || String(metric)
}

export function lexAuditActionLabel(action?: string | null): string {
  if (!action) return '-'
  const normalized = String(action).trim()
  return LEX_AUDIT_ACTION_LABELS[normalized] || normalized
}

export function answerFeedbackRatingLabel(rating?: LexAnswerFeedbackRating | null): string {
  if (!rating) return '-'
  const normalized = String(rating).trim().toLowerCase()
  return ANSWER_FEEDBACK_RATING_LABELS[normalized] || String(rating)
}

export function toPositiveNumberOrNull(value: unknown): number | null {
  const num = Number(value)
  return Number.isFinite(num) && num > 0 ? num : null
}

export function answerFeedbackTheme(rating?: LexAnswerFeedbackRating | null): 'default' | 'primary' | 'success' | 'warning' | 'danger' {
  const normalized = String(rating || '').trim().toLowerCase()
  if (normalized === 'helpful') return 'success'
  if (normalized === 'unhelpful') return 'warning'
  return 'default'
}

export function auditOutcomeLabel(outcome?: string | null): string {
  if (!outcome) return '-'
  const normalized = String(outcome).trim().toLowerCase()
  return AUDIT_OUTCOME_LABELS[normalized] || String(outcome)
}

export function auditOutcomeTheme(outcome?: string | null): 'default' | 'primary' | 'success' | 'warning' | 'danger' {
  const normalized = String(outcome || '').trim().toLowerCase()
  if (normalized === 'success') return 'success'
  if (normalized === 'denied') return 'danger'
  if (normalized === 'failed') return 'warning'
  return 'default'
}

export function connectorStatusLabel(status?: string | null): string {
  if (!status) return '-'
  const normalized = String(status).trim().toLowerCase()
  return CONNECTOR_STATUS_LABELS[normalized] || String(status)
}

export function agentTemplateStatusLabel(status?: string | null): string {
  if (!status) return '-'
  const normalized = String(status).trim().toLowerCase()
  return AGENT_TEMPLATE_STATUS_LABELS[normalized] || String(status)
}

export function addonOrderStatusLabel(status?: string | null): string {
  if (!status) return '-'
  const normalized = String(status).trim().toLowerCase()
  return ADDON_ORDER_STATUS_LABELS[normalized] || String(status)
}

export function addonOrderStatusTheme(status?: string | null): 'default' | 'primary' | 'success' | 'warning' | 'danger' {
  const normalized = String(status || '').trim().toLowerCase()
  if (normalized === 'pending') return 'warning'
  if (normalized === 'confirmed') return 'success'
  if (normalized === 'rejected') return 'danger'
  if (normalized === 'refunded') return 'primary'
  if (normalized === 'cancelled') return 'default'
  return 'default'
}

export function orderTypeLabel(type?: LexOrderType | null): string {
  if (!type) return '-'
  const normalized = String(type).trim().toLowerCase()
  return ORDER_TYPE_LABELS[normalized] || String(type)
}

export function orderTypeTheme(type?: LexOrderType | null): 'default' | 'primary' | 'success' | 'warning' | 'danger' {
  const normalized = String(type || '').trim().toLowerCase()
  if (normalized === 'addon') return 'primary'
  if (normalized === 'plan_upgrade') return 'success'
  if (normalized === 'enterprise_contact') return 'warning'
  return 'default'
}

export function hasTenantBillingManagerRole(currentTenantRole?: string | null, isSystemAdmin = false): boolean {
  if (isSystemAdmin) return true
  const normalized = String(currentTenantRole || '').trim().toLowerCase()
  return normalized === 'owner' || normalized === 'admin'
}

export function canCancelTenantBillingOrder(
  order: Pick<LexAddonOrder, 'status' | 'created_by_user_id'>,
  currentUserId?: string | null,
  currentTenantRole?: string | null,
  isSystemAdmin = false,
): boolean {
  if (!hasTenantBillingManagerRole(currentTenantRole, isSystemAdmin)) return false
  if (String(order.status || '').trim().toLowerCase() !== 'pending') return false
  if (isSystemAdmin) return true
  const creator = String(order.created_by_user_id || '').trim()
  const actor = String(currentUserId || '').trim()
  return Boolean(creator && actor && creator === actor)
}

export function findPendingPlanOrder(
  orders: Pick<LexAddonOrder, 'order_type' | 'target_plan_code' | 'status'>[],
  orderType?: LexOrderType | null,
  targetPlanCode?: LexPlanCode | null,
): LexAddonOrder | undefined {
  const normalizedType = String(orderType || '').trim().toLowerCase()
  const normalizedTarget = String(targetPlanCode || '').trim().toLowerCase() || (normalizedType === 'enterprise_contact' ? 'enterprise' : '')
  return orders.find((order) => {
    const type = String(order.order_type || '').trim().toLowerCase()
    const target = String(order.target_plan_code || '').trim().toLowerCase() || (type === 'enterprise_contact' ? 'enterprise' : '')
    const status = String(order.status || '').trim().toLowerCase()
    return status === 'pending' && type === normalizedType && target === normalizedTarget
  }) as LexAddonOrder | undefined
}

export function findAnyPendingPlanOrder(
  orders: Pick<LexAddonOrder, 'order_type' | 'status'>[],
): LexAddonOrder | undefined {
  return orders.find((order) => {
    const type = String(order.order_type || '').trim().toLowerCase()
    const status = String(order.status || '').trim().toLowerCase()
    return status === 'pending' && (type === 'plan_upgrade' || type === 'enterprise_contact')
  }) as LexAddonOrder | undefined
}

export function templateEnablementKey(templateCode: string, knowledgeBaseId?: string | null): string {
  return `${String(templateCode || '').trim()}::${String(knowledgeBaseId || '').trim()}`
}

export function findTemplateEnablementFor(
  templateCode: string,
  knowledgeBaseId: string | null | undefined,
  enablements: LexAgentTemplateEnablement[],
): LexAgentTemplateEnablement | undefined {
  const key = templateEnablementKey(templateCode, knowledgeBaseId)
  return enablements.find((row) => templateEnablementKey(row.template_code, row.knowledge_base_id) === key)
}

export function formatPercent(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return '0%'
  const normalized = value > 1 ? value / 100 : value
  const percent = normalized * 100
  const precision = percent >= 10 || Number.isInteger(percent) ? 0 : 1
  return `${percent.toFixed(precision)}%`
}

export function ratioPercent(part: number, total: number): number {
  if (!Number.isFinite(part) || !Number.isFinite(total) || part <= 0 || total <= 0) return 0
  return Math.min(100, Math.round((part / total) * 100))
}

export function formatBytes(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let current = value
  let unitIndex = 0
  while (current >= 1024 && unitIndex < units.length - 1) {
    current /= 1024
    unitIndex += 1
  }
  const precision = current % 1 === 0 || current >= 10 || unitIndex === 0 ? 0 : 1
  return `${current.toFixed(precision)} ${units[unitIndex]}`
}

export function formatUsageValue(metric: string, value: number): string {
  if (metric === 'storage_bytes') {
    return formatBytes(value)
  }
  return formatNumber(value)
}

export function formatNumber(value: number): string {
  return ZH_CN_NUMBER_FORMATTER.format(Number.isFinite(value) ? value : 0)
}

export function formatCurrency(cents: number): string {
  const value = Math.round((Number(cents) || 0) / 100)
  return `¥${formatNumber(value)}`
}

export function addonProductDescription(product: Pick<LexAddonProduct, 'metric' | 'unit_amount' | 'unit_label' | 'description'>): string {
  const unit = product.unit_label || usageMetricLabel(product.metric)
  const amount = product.metric === 'storage_bytes'
    ? formatUsageValue(product.metric, product.unit_amount)
    : `${formatUsageValue(product.metric, product.unit_amount)} ${unit}`.trim()
  const base = `${usageMetricLabel(product.metric)} + ${amount}`
  return product.description ? `${base} · ${product.description}` : base
}

export function orderItemLabel(
  order: Pick<LexAddonOrder, 'order_type' | 'product_code' | 'target_plan_code' | 'current_plan_code'>,
  products: Pick<LexAddonProduct, 'code' | 'name'>[] = [],
): string {
  const type = String(order.order_type || 'addon').trim().toLowerCase()
  if (type === 'plan_upgrade') {
    return `${planLabel(order.current_plan_code)} -> ${planLabel(order.target_plan_code)}`
  }
  if (type === 'enterprise_contact') {
    return `${planLabel(order.current_plan_code)} -> ${planLabel(order.target_plan_code || 'enterprise')}`
  }
  return products.find((item) => item.code === order.product_code)?.name || order.product_code || '-'
}

const PLAN_ORDER: Record<string, number> = {
  lite: 10,
  standard: 20,
  pro: 30,
  enterprise: 40,
}

const FALLBACK_PUBLIC_PLANS: LexPlan[] = [
  {
    id: 0,
    code: 'lite',
    name: 'Lite',
    description: '原价 ¥99/月，限时免费送三个月；适合个人体验和小团队试水。',
    monthly_price_cents: 9900,
    annual_price_cents: 0,
    max_users: 1,
    max_knowledge_bases: 1,
    max_storage_bytes: 100 * 1024 * 1024,
    monthly_qa_quota: 200,
    monthly_model_calls: 600,
    features: {
      highlights: ['可信问答', '引用溯源', '基础文档解析'],
      monthly_documents: 50,
      original_monthly_price_cents: 9900,
      billing_after_trial: '第四个月开始收费',
      model_concurrent_requests: 1,
      model_queue_depth: 3,
      model_queue_priority: 'low',
      batch_embedding_workers: 1,
      batch_embedding_chunks_per_minute: 30,
    },
    is_public: true,
    sort_order: 10,
    created_at: '',
    updated_at: '',
  },
  {
    id: 0,
    code: 'standard',
    name: 'Standard',
    description: '适合 5 人以内团队开展日常知识协作和可信问答。',
    monthly_price_cents: 39900,
    annual_price_cents: 399000,
    max_users: 5,
    max_knowledge_bases: 5,
    max_storage_bytes: 5 * 1024 * 1024 * 1024,
    monthly_qa_quota: 2000,
    monthly_model_calls: 6000,
    features: {
      highlights: ['基础 RBAC', 'API 接入', '30 天审计留存'],
      monthly_documents: 1000,
      model_concurrent_requests: 3,
      model_queue_depth: 20,
      model_queue_priority: 'normal',
      batch_embedding_workers: 2,
      batch_embedding_chunks_per_minute: 120,
    },
    is_public: true,
    sort_order: 20,
    created_at: '',
    updated_at: '',
  },
  {
    id: 0,
    code: 'pro',
    name: 'Pro',
    description: '适合部门级共享、审计治理和高频知识问答场景。',
    monthly_price_cents: 149900,
    annual_price_cents: 1499000,
    max_users: 20,
    max_knowledge_bases: 20,
    max_storage_bytes: 50 * 1024 * 1024 * 1024,
    monthly_qa_quota: 20000,
    monthly_model_calls: 60000,
    features: {
      highlights: ['高级权限', '180 天审计留存', '图片理解能力', '优先支持'],
      monthly_documents: 10000,
      model_concurrent_requests: 8,
      model_queue_depth: 80,
      model_queue_priority: 'high',
      batch_embedding_workers: 5,
      batch_embedding_chunks_per_minute: 500,
    },
    is_public: true,
    sort_order: 30,
    created_at: '',
    updated_at: '',
  },
  {
    id: 0,
    code: 'enterprise',
    name: '企业版',
    description: '面向更高额度、统一身份、专属 SLA 和定制集成的企业版本。',
    monthly_price_cents: 0,
    annual_price_cents: 0,
    max_users: 0,
    max_knowledge_bases: 0,
    max_storage_bytes: 0,
    monthly_qa_quota: 0,
    monthly_model_calls: 0,
    features: {
      contact_sales: true,
      price_label: '联系顾问',
      highlights: ['更高额度', 'SSO', '专属 SLA', '定制集成'],
      monthly_documents: 0,
      model_concurrent_requests: 16,
      model_queue_depth: 200,
      model_queue_priority: 'dedicated',
      batch_embedding_workers: 8,
      batch_embedding_chunks_per_minute: 1000,
    },
    is_public: true,
    sort_order: 40,
    created_at: '',
    updated_at: '',
  },
]

export interface PlanUpgradeCard {
  code: string
  title: string
  description: string
  priceLabel: string
  annualPriceLabel: string
  quotaSummary: string[]
  highlights: string[]
  isCurrent: boolean
  isContactSales: boolean
}

export function buildPlanUpgradeCards(plans: LexPlan[], currentPlanCode: string): PlanUpgradeCard[] {
  const normalizedCurrent = String(currentPlanCode || '').trim().toLowerCase() || 'lite'
  const currentRank = PLAN_ORDER[normalizedCurrent] || 0
  const sourcePlans = plans.length > 0 ? plans : FALLBACK_PUBLIC_PLANS
  return [...sourcePlans]
    .filter((plan) => {
      const code = String(plan.code || '').trim().toLowerCase()
      if (!code) return false
      const rank = PLAN_ORDER[code] || 0
      return rank >= currentRank && rank > 0
    })
    .sort((a, b) => {
      const left = PLAN_ORDER[String(a.code || '').trim().toLowerCase()] || a.sort_order || 0
      const right = PLAN_ORDER[String(b.code || '').trim().toLowerCase()] || b.sort_order || 0
      return left - right
    })
    .map((plan) => {
      const code = String(plan.code || '').trim().toLowerCase()
      return {
        code,
        title: planLabel(code),
        description: plan.description || '',
        priceLabel: planPriceLabel(plan),
        annualPriceLabel: planAnnualPriceLabel(plan),
        quotaSummary: planQuotaSummary(plan),
        highlights: planHighlights(plan),
        isCurrent: code === normalizedCurrent,
        isContactSales: code === 'enterprise' || isContactSalesPlan(plan),
      }
    })
}

export function planPriceLabel(plan: Pick<LexPlan, 'code' | 'monthly_price_cents' | 'features'>): string {
  const features = asRecord(plan.features)
  const custom = typeof features.price_label === 'string' ? features.price_label.trim() : ''
  if (custom) return custom
  const code = String(plan.code || '').trim().toLowerCase()
  if (code === 'lite') {
    const original = toPositiveNumberOrNull(features.original_monthly_price_cents) || plan.monthly_price_cents
    return `限时免费（原价 ${formatCurrency(original)} / 月）`
  }
  if (!Number.isFinite(plan.monthly_price_cents) || plan.monthly_price_cents <= 0) return '联系顾问'
  return `${formatCurrency(plan.monthly_price_cents)} / 月`
}

export function planAnnualPriceLabel(plan: Pick<LexPlan, 'annual_price_cents' | 'features'>): string {
  const features = asRecord(plan.features)
  if (typeof features.billing_after_trial === 'string' && features.billing_after_trial.trim()) {
    return features.billing_after_trial.trim()
  }
  if (!Number.isFinite(plan.annual_price_cents) || plan.annual_price_cents <= 0) return ''
  return `${formatCurrency(plan.annual_price_cents)} / 年`
}

export function planQuotaSummary(plan: LexPlan): string[] {
  const features = asRecord(plan.features)
  return [
    plan.max_users > 0 ? `${formatNumber(plan.max_users)} 用户` : '用户数联系顾问',
    plan.max_knowledge_bases > 0 ? `${formatNumber(plan.max_knowledge_bases)} 知识空间` : '知识空间联系顾问',
    plan.max_storage_bytes > 0 ? `${formatBytes(plan.max_storage_bytes)} 存储` : '存储联系顾问',
    plan.monthly_qa_quota > 0 ? `${formatNumber(plan.monthly_qa_quota)} 次问答/月` : '问答额度联系顾问',
    runtimeSummaryText(features),
    toPositiveNumberOrNull(features.monthly_documents)
      ? `${formatNumber(Number(features.monthly_documents))} 份文档解析/月`
      : '',
  ].filter((item): item is string => Boolean(item))
}

function runtimeSummaryText(features: Record<string, unknown>): string {
  const concurrency = toPositiveNumberOrNull(features.model_concurrent_requests)
  const queueDepth = toPositiveNumberOrNull(features.model_queue_depth)
  const chunksPerMinute = toPositiveNumberOrNull(features.batch_embedding_chunks_per_minute)
  const priority = modelQueuePriorityLabel(features.model_queue_priority)
  const parts = [
    concurrency ? `问答并发 ${formatNumber(concurrency)}` : '',
    priority ? `${priority}队列` : '',
    queueDepth ? `排队 ${formatNumber(queueDepth)}` : '',
    chunksPerMinute ? `批量 ${formatNumber(chunksPerMinute)} chunks/min` : '',
  ].filter(Boolean)
  return parts.join(' · ')
}

export function modelQueuePriorityLabel(value: unknown): string {
  const normalized = String(value || '').trim().toLowerCase()
  if (normalized === 'low') return '低优先级'
  if (normalized === 'normal') return '标准'
  if (normalized === 'high') return '高优先级'
  if (normalized === 'dedicated') return '专属'
  return ''
}

export function planHighlights(plan: Pick<LexPlan, 'features'>): string[] {
  const features = asRecord(plan.features)
  const raw = features.highlights
  if (!Array.isArray(raw)) return []
  return raw
    .map((item) => String(item || '').trim())
    .filter(Boolean)
    .slice(0, 4)
}

function isContactSalesPlan(plan: Pick<LexPlan, 'monthly_price_cents' | 'features'>): boolean {
  const features = asRecord(plan.features)
  return features.contact_sales === true || !Number.isFinite(plan.monthly_price_cents) || plan.monthly_price_cents <= 0
}

function asRecord(value: unknown): Record<string, unknown> {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return {}
  return value as Record<string, unknown>
}

export function usagePercent(counter: Pick<LexUsageCounter, 'used' | 'limit'>): number {
  if (!Number.isFinite(counter.limit) || counter.limit <= 0) return 0
  if (!Number.isFinite(counter.used) || counter.used <= 0) return 0
  return Math.min(999, Math.round((counter.used / counter.limit) * 100))
}

export function usageState(counter: Pick<LexUsageCounter, 'used' | 'limit'>): 'normal' | 'warning' | 'danger' | 'unlimited' {
  if (!Number.isFinite(counter.limit) || counter.limit <= 0) return 'unlimited'
  const percent = usagePercent(counter)
  if (percent >= 100) return 'danger'
  if (percent >= 80) return 'warning'
  return 'normal'
}

export function defaultUsagePeriod(now = new Date()): string {
  const year = now.getFullYear()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  return `${year}-${month}`
}

export function formatLexOpsDateTime(value: string): string {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return ZH_CN_LEX_OPS_DATETIME_FORMATTER.format(date)
}

export function formatAuditDetails(details: Record<string, unknown> | null | undefined): string {
  if (!details || Object.keys(details).length === 0) return ''
  if (isModelGatewayAuditDetails(details)) return formatModelGatewayAuditDetails(details)
  return Object.entries(details).map(([key, value]) => `${key}: ${String(value ?? '')}`).join(' · ')
}

function isModelGatewayAuditDetails(details: Record<string, unknown>): boolean {
  if (details.gateway_key) return true
  return ['queue_full', 'retry_scheduled', 'retry_exhausted', 'circuit_open', 'circuit_changed', 'fallback_selected']
    .includes(String(details.event || '').trim())
}

function formatModelGatewayAuditDetails(details: Record<string, unknown>): string {
  const parts = [
    gatewayEventLabel(details.event),
    details.gateway_key ? `模型 ${String(details.gateway_key)}` : '',
    details.stage ? `阶段 ${gatewayStageLabel(details.stage)}` : '',
    details.plan_code ? `套餐 ${planLabel(String(details.plan_code))}` : '',
    numericDetail(details.concurrency, '并发'),
    numericDetail(details.queue_depth, '队列'),
    retryDetail(details),
    details.retry_after_ms ? `等待 ${formatRetryAfter(details.retry_after_ms)}` : '',
    details.knowledge_title ? `文档 ${String(details.knowledge_title)}` : '',
    details.error ? `错误 ${String(details.error)}` : '',
  ].filter((item): item is string => Boolean(item))
  return parts.join(' · ')
}

function gatewayEventLabel(value: unknown): string {
  const event = String(value || '').trim()
  if (event === 'queue_full') return '队列已满'
  if (event === 'retry_scheduled') return '已安排重试'
  if (event === 'retry_exhausted') return '重试耗尽'
  if (event === 'circuit_open') return '熔断开启'
  if (event === 'circuit_changed') return '熔断状态变化'
  if (event === 'fallback_selected') return '已切换备用模型'
  return event ? `事件 ${event}` : ''
}

function gatewayStageLabel(value: unknown): string {
  const stage = String(value || '').trim()
  if (stage === 'embedding') return '向量化'
  if (stage === 'docreader') return '文档解析'
  if (stage === 'chunking') return '分块'
  if (stage === 'postprocess') return '后处理'
  if (stage === 'multimodal') return '多模态'
  return stage
}

function numericDetail(value: unknown, label: string): string {
  const n = Number(value)
  if (!Number.isFinite(n)) return ''
  return `${label} ${formatNumber(n)}`
}

function retryDetail(details: Record<string, unknown>): string {
  const attempt = Number(details.attempt)
  const maxRetries = Number(details.max_retries)
  if (!Number.isFinite(attempt) || attempt <= 0) return ''
  if (!Number.isFinite(maxRetries) || maxRetries <= 0) return `第 ${formatNumber(attempt)} 次`
  return `重试 ${formatNumber(attempt)}/${formatNumber(maxRetries)}`
}

function formatRetryAfter(value: unknown): string {
  const ms = Number(value)
  if (!Number.isFinite(ms) || ms <= 0) return ''
  if (ms < 1000) return `${formatNumber(ms)}ms`
  return `${formatNumber(Math.round(ms / 1000))}s`
}

export function parseQuotaJSON(raw: string): { value: Record<string, unknown> | null; error: string } {
  const text = raw.trim()
  if (!text) return { value: null, error: '' }
  try {
    const parsed = JSON.parse(text)
    if (parsed === null || Array.isArray(parsed) || typeof parsed !== 'object') {
      return { value: null, error: '额度配置必须是 JSON 对象' }
    }
    return { value: parsed as Record<string, unknown>, error: '' }
  } catch {
    return { value: null, error: '额度配置不是合法 JSON' }
  }
}

export function stringifyQuotaJSON(value: Record<string, unknown> | null | undefined): string {
  if (!value || Object.keys(value).length === 0) return ''
  return JSON.stringify(value, null, 2)
}
