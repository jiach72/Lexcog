import assert from 'node:assert/strict'
import test from 'node:test'

import {
  agentTemplateStatusLabel,
  answerFeedbackRatingLabel,
  addonOrderStatusLabel,
  addonOrderStatusTheme,
  addonProductDescription,
  auditOutcomeLabel,
  auditOutcomeTheme,
  buildPlanUpgradeCards,
  canCancelTenantBillingOrder,
  connectorStatusLabel,
  defaultUsagePeriod,
  findPendingPlanOrder,
  formatCurrency,
  formatLexOpsDateTime,
  formatAuditDetails,
  findTemplateEnablementFor,
  formatBytes,
  formatPercent,
  formatNumber,
  formatUsageValue,
  hasTenantBillingManagerRole,
  leadStatusLabel,
  lexAuditActionLabel,
  orderItemLabel,
  orderTypeLabel,
  orderTypeTheme,
  parseQuotaJSON,
  planLabel,
  ratioPercent,
  stringifyQuotaJSON,
  subscriptionStatusLabel,
  templateEnablementKey,
  usageMetricLabel,
  usagePercent,
  usageState,
} from './lexCommercialViewModel.ts'

test('formats plan and status labels with unknown values preserved', () => {
  assert.equal(planLabel('pro'), '专业版')
  assert.equal(planLabel('custom'), 'custom')
  assert.equal(leadStatusLabel('qualified'), '已确认')
  assert.equal(leadStatusLabel('waiting'), 'waiting')
  assert.equal(subscriptionStatusLabel('trialing'), '体验中')
  assert.equal(subscriptionStatusLabel('suspended'), 'suspended')
  assert.equal(lexAuditActionLabel('lex.plan_changed'), '套餐调整')
  assert.equal(lexAuditActionLabel('lex.answer_feedback_submitted'), '答案反馈')
  assert.equal(lexAuditActionLabel('lex.connector_synced'), '连接器同步')
  assert.equal(lexAuditActionLabel('lex.model_gateway_event'), '模型网关事件')
  assert.equal(lexAuditActionLabel('lex.agent_template_enabled'), '模板启用')
  assert.equal(lexAuditActionLabel('lex.addon_order_created'), '扩容下单')
  assert.equal(lexAuditActionLabel('lex.order_refunded'), '订单退款')
  assert.equal(lexAuditActionLabel('lex.plan_upgrade_confirmed'), '套餐升级确认')
  assert.equal(lexAuditActionLabel('lex.lead_submitted'), '企业咨询')
  assert.equal(lexAuditActionLabel('lex.unknown'), 'lex.unknown')
  assert.equal(answerFeedbackRatingLabel('helpful'), '有帮助')
  assert.equal(answerFeedbackRatingLabel('unhelpful'), '需改进')
  assert.equal(answerFeedbackRatingLabel('custom'), 'custom')
  assert.equal(auditOutcomeLabel('denied'), '拒绝')
  assert.equal(auditOutcomeLabel('unknown'), 'unknown')
  assert.equal(auditOutcomeTheme('success'), 'success')
  assert.equal(auditOutcomeTheme('denied'), 'danger')
  assert.equal(auditOutcomeTheme('failed'), 'warning')
  assert.equal(auditOutcomeTheme('unknown'), 'default')
  assert.equal(connectorStatusLabel('syncing'), '同步中')
  assert.equal(connectorStatusLabel('custom'), 'custom')
  assert.equal(agentTemplateStatusLabel('enabled'), '已启用')
  assert.equal(agentTemplateStatusLabel('custom'), 'custom')
})

test('formats billing orders for user and operator workspaces', () => {
  const products = [{ code: 'seat_1', name: '成员扩容包' }] as any[]
  const addonOrder = {
    order_type: 'addon',
    product_code: 'seat_1',
    current_plan_code: '',
    target_plan_code: '',
  }
  const planOrder = {
    order_type: 'plan_upgrade',
    product_code: '',
    current_plan_code: 'lite',
    target_plan_code: 'pro',
  }
  const enterpriseOrder = {
    order_type: 'enterprise_contact',
    product_code: '',
    current_plan_code: 'pro',
    target_plan_code: '',
  }

  assert.equal(orderTypeLabel('addon'), '扩容包')
  assert.equal(orderTypeLabel('plan_upgrade'), '套餐升级')
  assert.equal(orderTypeLabel('enterprise_contact'), '顾问处理')
  assert.equal(orderTypeTheme('addon'), 'primary')
  assert.equal(orderTypeTheme('plan_upgrade'), 'success')
  assert.equal(orderTypeTheme('enterprise_contact'), 'warning')
  assert.equal(addonOrderStatusLabel('pending'), '待确认')
  assert.equal(addonOrderStatusLabel('refunded'), '已退款')
  assert.equal(addonOrderStatusTheme('confirmed'), 'success')
  assert.equal(addonOrderStatusTheme('rejected'), 'danger')
  assert.equal(orderItemLabel(addonOrder, products), '成员扩容包')
  assert.equal(orderItemLabel(planOrder as any, products), '免费版 -> 专业版')
  assert.equal(orderItemLabel(enterpriseOrder as any, products), '专业版 -> 企业版')
  assert.equal(addonProductDescription({
    metric: 'storage_bytes',
    unit_amount: 10 * 1024 * 1024 * 1024,
    unit_label: 'GB',
    description: '按月购买',
  }), '文档容量 + 10 GB · 按月购买')
})

test('finds only matching pending plan orders for upgrade actions', () => {
  const orders = [
    { id: 1, order_type: 'plan_upgrade', target_plan_code: 'standard', status: 'confirmed' },
    { id: 2, order_type: 'plan_upgrade', target_plan_code: 'pro', status: 'pending' },
    { id: 3, order_type: 'enterprise_contact', target_plan_code: 'enterprise', status: 'pending' },
    { id: 4, order_type: 'plan_upgrade', target_plan_code: 'standard', status: 'cancelled' },
  ] as any[]

  assert.equal(findPendingPlanOrder(orders, 'plan_upgrade', ' pro ')?.id, 2)
  assert.equal(findPendingPlanOrder(orders, 'enterprise_contact', '')?.id, 3)
  assert.equal(findPendingPlanOrder(orders, 'plan_upgrade', 'standard'), undefined)
  assert.equal(findPendingPlanOrder(orders, 'plan_upgrade', 'enterprise'), undefined)
})

test('separates tenant billing cancellation from addon purchase eligibility', () => {
  const ownPendingOrder = {
    status: 'pending',
    created_by_user_id: 'u-owner',
  }
  const otherPendingOrder = {
    status: 'pending',
    created_by_user_id: 'u-other',
  }
  const confirmedOrder = {
    status: 'confirmed',
    created_by_user_id: 'u-owner',
  }

  assert.equal(hasTenantBillingManagerRole('owner'), true)
  assert.equal(hasTenantBillingManagerRole('admin'), true)
  assert.equal(hasTenantBillingManagerRole('viewer'), false)
  assert.equal(hasTenantBillingManagerRole('viewer', true), true)

  assert.equal(canCancelTenantBillingOrder(ownPendingOrder, 'u-owner', 'owner', false), true)
  assert.equal(canCancelTenantBillingOrder(ownPendingOrder, 'u-owner', 'admin', false), true)
  assert.equal(canCancelTenantBillingOrder(otherPendingOrder, 'u-owner', 'owner', false), false)
  assert.equal(canCancelTenantBillingOrder(ownPendingOrder, 'u-owner', 'viewer', false), false)
  assert.equal(canCancelTenantBillingOrder(confirmedOrder, 'u-owner', 'owner', false), false)
  assert.equal(canCancelTenantBillingOrder(otherPendingOrder, 'ops', 'viewer', true), true)
})

test('formats usage metrics and values for operator tables', () => {
  assert.equal(usageMetricLabel('storage_bytes'), '文档容量')
  assert.equal(usageMetricLabel('qa_count'), '问答次数')
  assert.equal(usageMetricLabel('custom_metric'), 'custom_metric')
  assert.equal(formatBytes(0), '0 B')
  assert.equal(formatBytes(1024), '1 KB')
  assert.equal(formatBytes(1536), '1.5 KB')
  assert.equal(formatNumber(12000), '12,000')
  assert.equal(formatCurrency(39900), '¥399')
  assert.equal(formatUsageValue('storage_bytes', 1024 * 1024), '1 MB')
  assert.equal(formatUsageValue('qa_count', 12000), '12,000')
})

test('classifies usage state from quota thresholds', () => {
  assert.equal(usagePercent({ used: 0, limit: 100 }), 0)
  assert.equal(usagePercent({ used: 79, limit: 100 }), 79)
  assert.equal(usagePercent({ used: 80, limit: 100 }), 80)
  assert.equal(usageState({ used: 79, limit: 100 }), 'normal')
  assert.equal(usageState({ used: 80, limit: 100 }), 'warning')
  assert.equal(usageState({ used: 100, limit: 100 }), 'danger')
  assert.equal(usageState({ used: 10, limit: 0 }), 'unlimited')
})

test('formats rates for ops dashboard', () => {
  assert.equal(formatPercent(0), '0%')
  assert.equal(formatPercent(0.056), '5.6%')
  assert.equal(formatPercent(0.82), '82%')
  assert.equal(formatPercent(82), '82%')
  assert.equal(ratioPercent(2, 5), 40)
  assert.equal(ratioPercent(1, 0), 0)
})

test('matches template enablements by template and knowledge base scope', () => {
  const enablements = [
    { template_code: 'rd_assistant', knowledge_base_id: 'kb-rd', agent_id: 'agent-kb-rd' },
    { template_code: 'rd_assistant', knowledge_base_id: '', agent_id: 'agent-global' },
    { template_code: 'bid_assistant', knowledge_base_id: 'kb-bid', agent_id: 'agent-kb-bid' },
  ] as any[]

  assert.equal(templateEnablementKey('rd_assistant', ' kb-rd '), 'rd_assistant::kb-rd')
  assert.equal(findTemplateEnablementFor('rd_assistant', 'kb-rd', enablements)?.agent_id, 'agent-kb-rd')
  assert.equal(findTemplateEnablementFor('rd_assistant', '', enablements)?.agent_id, 'agent-global')
  assert.equal(findTemplateEnablementFor('bid_assistant', '', enablements), undefined)
})

test('parses and stringifies quota JSON as an object only', () => {
  assert.deepEqual(parseQuotaJSON('').value, null)
  assert.deepEqual(parseQuotaJSON('{ "users": 10 }').value, { users: 10 })
  assert.equal(parseQuotaJSON('[]').error, '额度配置必须是 JSON 对象')
  assert.equal(parseQuotaJSON('{oops').error, '额度配置不是合法 JSON')
  assert.equal(stringifyQuotaJSON({ users: 10 }), '{\n  "users": 10\n}')
  assert.equal(stringifyQuotaJSON({}), '')
})

test('returns YYYY-MM default usage period from a Date', () => {
  assert.equal(defaultUsagePeriod(new Date('2026-06-12T08:00:00Z')), '2026-06')
})

test('formats lex ops date time consistently', () => {
  assert.equal(formatLexOpsDateTime(''), '-')
  assert.equal(formatLexOpsDateTime('not-a-date'), 'not-a-date')
  assert.equal(formatLexOpsDateTime('2026-06-12T08:05:00Z'), '2026/06/12 16:05')
})

test('formats audit details into a compact key-value string', () => {
  assert.equal(formatAuditDetails(null), '')
  assert.equal(formatAuditDetails({}), '')
  assert.equal(formatAuditDetails({ foo: 1, bar: null }), 'foo: 1 · bar: ')
})

test('formats model gateway audit details for operator triage', () => {
  assert.equal(
    formatAuditDetails({
      event: 'queue_full',
      gateway_key: 'zhipu:embedding-3',
      stage: 'embedding',
      plan_code: 'lite',
      concurrency: 1,
      queue_depth: 0,
      attempt: 1,
      max_retries: 3,
      retry_after_ms: 250,
      knowledge_title: '合同.docx',
      error: 'model gateway queue is full',
    }),
    '队列已满 · 模型 zhipu:embedding-3 · 阶段 向量化 · 套餐 免费版 · 并发 1 · 队列 0 · 重试 1/3 · 等待 250ms · 文档 合同.docx · 错误 model gateway queue is full',
  )
})

test('builds tenant plan upgrade cards from public plan data', () => {
  const plans = [
    {
      code: 'lite',
      description: 'Lite desc',
      monthly_price_cents: 9900,
      annual_price_cents: 0,
      max_users: 1,
      max_knowledge_bases: 1,
      max_storage_bytes: 100 * 1024 * 1024,
      monthly_qa_quota: 200,
      features: { monthly_documents: 50, original_monthly_price_cents: 9900 },
      sort_order: 10,
    },
    {
      code: 'standard',
      description: 'Standard desc',
      monthly_price_cents: 39900,
      annual_price_cents: 399000,
      max_users: 5,
      max_knowledge_bases: 5,
      max_storage_bytes: 5 * 1024 * 1024 * 1024,
      monthly_qa_quota: 2000,
      features: {
        monthly_documents: 1000,
        highlights: ['基础 RBAC', 'API 接入'],
        model_concurrent_requests: 3,
        model_queue_depth: 20,
        model_queue_priority: 'normal',
        batch_embedding_chunks_per_minute: 120,
      },
      sort_order: 20,
    },
    {
      code: 'pro',
      description: 'Pro desc',
      monthly_price_cents: 149900,
      annual_price_cents: 1499000,
      max_users: 20,
      max_knowledge_bases: 20,
      max_storage_bytes: 50 * 1024 * 1024 * 1024,
      monthly_qa_quota: 20000,
      features: { monthly_documents: 10000 },
      sort_order: 30,
    },
    {
      code: 'enterprise',
      description: 'Enterprise desc',
      monthly_price_cents: 0,
      annual_price_cents: 0,
      max_users: 0,
      max_knowledge_bases: 0,
      max_storage_bytes: 0,
      monthly_qa_quota: 0,
      features: { contact_sales: true, price_label: '联系顾问' },
      sort_order: 40,
    },
  ] as any[]

  assert.deepEqual(buildPlanUpgradeCards(plans, 'lite').map((card) => card.code), ['lite', 'standard', 'pro', 'enterprise'])
  assert.deepEqual(buildPlanUpgradeCards(plans, 'standard').map((card) => card.code), ['standard', 'pro', 'enterprise'])
  assert.deepEqual(buildPlanUpgradeCards(plans, 'pro').map((card) => card.code), ['pro', 'enterprise'])

  const lite = buildPlanUpgradeCards(plans, 'lite')[0]
  assert.equal(lite.isCurrent, true)
  assert.equal(lite.priceLabel, '限时免费（原价 ¥99 / 月）')

  const standard = buildPlanUpgradeCards(plans, 'lite')[1]
  assert.equal(standard.priceLabel, '¥399 / 月')
  assert.equal(standard.annualPriceLabel, '¥3,990 / 年')
  assert.equal(standard.quotaSummary.includes('5 用户'), true)
  assert.equal(standard.quotaSummary.includes('问答并发 3 · 标准队列 · 排队 20 · 批量 120 chunks/min'), true)
  assert.equal(standard.quotaSummary.includes('1,000 份文档解析/月'), true)
  assert.equal(standard.highlights.join(','), '基础 RBAC,API 接入')

  const enterprise = buildPlanUpgradeCards(plans, 'pro')[1]
  assert.equal(enterprise.isContactSales, true)
  assert.equal(enterprise.priceLabel, '联系顾问')
})

test('keeps tenant plan upgrade cards visible when public plans are temporarily unavailable', () => {
  const cards = buildPlanUpgradeCards([], 'lite')

  assert.deepEqual(cards.map((card) => card.code), ['lite', 'standard', 'pro', 'enterprise'])
  assert.equal(cards[0].priceLabel, '限时免费（原价 ¥99 / 月）')
  assert.equal(cards[1].priceLabel, '¥399 / 月')
  assert.equal(cards[2].priceLabel, '¥1,499 / 月')
  assert.equal(cards[3].isContactSales, true)
})
