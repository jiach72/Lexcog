import { get, getDown, patch, post, put } from '@/utils/request'

export type LexCommercialScope = 'admin' | 'ops' | 'me'

export type LexPlanCode = 'lite' | 'standard' | 'pro' | 'enterprise' | string
export type LexOrderType = 'addon' | 'plan_upgrade' | 'enterprise_contact' | string
export type LexLeadStatus = 'new' | 'contacted' | 'qualified' | 'converted' | 'lost' | string
export type LexSubscriptionStatus = 'trialing' | 'active' | 'paused' | 'expired' | 'cancelled' | string
export type LexAnswerFeedbackRating = 'helpful' | 'unhelpful' | string
export type LexAgentTemplateStatus = 'enabled' | 'disabled' | string

export interface LexPlan {
  id: number
  code: LexPlanCode
  name: string
  description: string
  monthly_price_cents: number
  annual_price_cents: number
  max_users: number
  max_knowledge_bases: number
  max_storage_bytes: number
  monthly_qa_quota: number
  monthly_model_calls: number
  features: Record<string, unknown> | null
  is_public: boolean
  sort_order: number
  created_at: string
  updated_at: string
}

export interface LexLead {
  id: number
  name: string
  company: string
  email: string
  phone: string
  interested_plan: string
  deploy_mode: string
  scenario: string
  message: string
  status: LexLeadStatus
  owner_user_id: string
  notes: string
  source: string
  created_at: string
  updated_at: string
}

export interface LexTenantSubscription {
  id: number
  tenant_id: number
  plan_code: LexPlanCode
  status: LexSubscriptionStatus
  started_at: string
  expires_at: string | null
  quota_json: Record<string, unknown> | null
  notes: string
  created_at: string
  updated_at: string
}

export interface LexUsageCounter {
  id: number
  tenant_id: number
  period: string
  metric: string
  used: number
  limit: number
  created_at: string
  updated_at: string
}

export interface LexTenantCapabilities {
  plan_code: LexPlanCode
  subscription_status: LexSubscriptionStatus
  expires_at: string | null
  max_users: number
  max_knowledge_bases: number
  max_storage_bytes: number
  monthly_qa_quota: number
  monthly_document_quota: number
  monthly_model_calls: number
  max_agents: number
  model_concurrent_requests: number
  model_queue_depth: number
  model_queue_priority: string
  batch_embedding_workers: number
  batch_embedding_chunks_per_minute: number
  enterprise_sharing_enabled: boolean
  platform_managed_models: boolean
  platform_managed_vector_store: boolean
  platform_managed_external_apis: boolean
  addon_products: LexAddonProduct[]
  plan_features: Record<string, unknown> | null
}

export interface LexAddonProduct {
  id: number
  code: string
  name: string
  metric: string
  unit_amount: number
  unit_label: string
  monthly_price_cents: number
  description: string
  features: Record<string, unknown> | null
  is_active: boolean
  sort_order: number
  created_at: string
  updated_at: string
}

export interface LexAddonOrder {
  id: number
  tenant_id: number
  order_type: LexOrderType
  product_code: string
  quantity: number
  status: string
  amount_cents: number
  current_plan_code: string
  target_plan_code: string
  starts_at: string | null
  expires_at: string | null
  confirmed_by_user_id: string
  confirmed_at: string | null
  cancelled_at: string | null
  rejected_at: string | null
  rejected_by_user_id: string
  rejection_reason: string
  refund_amount_cents: number
  refund_reason: string
  refunded_at: string | null
  refunded_by_user_id: string
  notes: string
  created_by_user_id: string
  created_at: string
  updated_at: string
}

export interface LexTenantQuotaAddon {
  id: number
  tenant_id: number
  source_order_id: number
  metric: string
  amount: number
  starts_at: string
  expires_at: string | null
  status: string
  created_at: string
  updated_at: string
}

export interface LexAnswerFeedback {
  id: number
  tenant_id: number
  session_id: string
  user_message_id: string
  assistant_message_id: string
  user_id: string
  rating: LexAnswerFeedbackRating
  reason: string
  comment: string
  is_fallback: boolean
  created_at: string
  updated_at: string
}

export interface LexTenantOverview {
  tenant_id: number
  tenant_name: string
  tenant_status: string
  plan_code: string
  subscription_status: string
  expires_at: string | null
  storage_quota: number
  storage_used: number
  users_used: number
  knowledge_spaces: number
  storage_bytes: number
  qa_count: number
  model_calls: number
  documents_count: number
  created_at: string
  updated_at: string
}

export interface LexAuditLog {
  id: number
  tenant_id: number
  actor_user_id: string
  actor_role: string
  action: string
  target_type: string
  target_id: string
  target_user_id: string
  request_path: string
  request_method: string
  outcome: string
  details: Record<string, unknown> | null
  created_at: string
}

export interface LexOpsDashboardSummary {
  tenant_count: number
  active_subscription_count: number
  question_count: number
  no_answer_count: number
  no_answer_rate: number
  answer_feedback_count: number
  unhelpful_feedback_count: number
  citation_completeness_rate: number
  knowledge_count: number
  parse_failed_count: number
  parse_failure_rate: number
  connector_count: number
  connector_failed_count: number
  connector_running_count: number
  enabled_agent_template_count: number
}

export interface LexOpsQuestionMetric {
  period: string
  question_count: number
  no_answer_count: number
}

export interface LexOpsDocumentMetric {
  knowledge_id: string
  knowledge_base_id: string
  title: string
  view_count: number
}

export interface LexOpsFeedbackMetric {
  reason: string
  rating: string
  count: number
}

export interface LexOpsConnectorMetric {
  status: string
  count: number
}

export interface LexOpsDashboard {
  period: string
  started_at: string
  ended_at: string
  summary: LexOpsDashboardSummary
  question_trends: LexOpsQuestionMetric[]
  hot_documents: LexOpsDocumentMetric[]
  feedback_issues: LexOpsFeedbackMetric[]
  connector_metrics: LexOpsConnectorMetric[]
  generated_at: string
}

export interface LexAgentTemplate {
  code: string
  name: string
  description: string
  category: string
  icon: string
  default_prompt: string
  recommended_kb_types: string[]
  acceptance_questions: string[]
}

export interface LexAgentTemplateEnablement {
  id: number
  tenant_id: number
  template_code: string
  knowledge_base_id: string
  agent_id: string
  enabled_by_user_id: string
  status: LexAgentTemplateStatus
  config: Record<string, unknown> | null
  created_at: string
  updated_at: string
}

export interface LexPermissionDepartment {
  id: number
  tenant_id: number
  parent_id: number
  name: string
  external_id: string
  created_at: string
  updated_at: string
}

export interface LexPermissionProject {
  id: number
  tenant_id: number
  name: string
  description: string
  created_at: string
  updated_at: string
}

export interface LexPermissionSubjectMembership {
  id: number
  tenant_id: number
  user_id: string
  subject_type: string
  subject_id: string
  created_at: string
  updated_at: string
}

export interface LexPermissionPolicy {
  id: number
  tenant_id: number
  subject_type: string
  subject_id: string
  resource_type: string
  resource_id: string
  permission: string
  effect: string
  inherit_from_type: string
  inherit_from_id: string
  created_by_user_id: string
  created_at: string
  updated_at: string
}

export interface ListLexLeadsParams {
  status?: string
  plan?: string
  keyword?: string
  after_id?: number
  limit?: number
}

export interface ListLexTenantOverviewsParams {
  tenant_id?: number
  keyword?: string
  plan?: string
  status?: string
  period?: string
  after_id?: number
  limit?: number
}

export interface ListLexTenantOverviewsResponse {
  success: boolean
  data?: LexTenantOverview[]
  next_cursor?: number
  period?: string
  message?: string
}

export interface ListLexLeadsResponse {
  success: boolean
  data?: LexLead[]
  next_cursor?: number
  message?: string
}

export interface ListLexAuditParams {
  tenant_id?: number
  action?: string
  outcome?: string
  actor?: string
  kb_id?: string
  target_type?: string
  target_id?: string
  started_at?: string
  ended_at?: string
  after_id?: number
  limit?: number
}

export interface ListLexAuditResponse {
  success: boolean
  data?: LexAuditLog[]
  next_cursor?: number
  message?: string
}

export interface ListLexAnswerFeedbackParams {
  tenant_id?: number
  session_id?: string
  user_id?: string
  rating?: string
  is_fallback?: boolean
  after_id?: number
  limit?: number
}

export interface ListLexAnswerFeedbackResponse {
  success: boolean
  data?: LexAnswerFeedback[]
  next_cursor?: number
  message?: string
}

export interface ListLexUsageResponse {
  success: boolean
  data?: LexUsageCounter[]
  period: string
  message?: string
}

export interface ListLexAddonOrdersParams {
  tenant_id?: number
  order_type?: string
  product_code?: string
  status?: string
  after_id?: number
  limit?: number
}

export interface ListLexAddonProductsResponse {
  success: boolean
  data?: LexAddonProduct[]
  message?: string
}

export interface ListLexAddonOrdersResponse {
  success: boolean
  data?: LexAddonOrder[]
  next_cursor?: number
  message?: string
}

export interface ListLexTenantQuotaAddonsResponse {
  success: boolean
  data?: LexTenantQuotaAddon[]
  message?: string
}

export interface GetLexOpsDashboardParams {
  tenant_id?: number
  period?: string
  limit?: number
}

export interface GetLexOpsDashboardResponse {
  success: boolean
  data?: LexOpsDashboard
  message?: string
}

export interface ListLexAgentTemplatesResponse {
  success: boolean
  data?: LexAgentTemplate[]
  message?: string
}

export interface ListLexAgentTemplateEnablementsResponse {
  success: boolean
  data?: LexAgentTemplateEnablement[]
  message?: string
}

export interface ListLexPermissionDepartmentsResponse {
  success: boolean
  data?: LexPermissionDepartment[]
  message?: string
}

export interface ListLexPermissionProjectsResponse {
  success: boolean
  data?: LexPermissionProject[]
  message?: string
}

export interface ListLexPermissionSubjectMembershipsResponse {
  success: boolean
  data?: LexPermissionSubjectMembership[]
  message?: string
}

export interface ListLexPermissionPoliciesResponse {
  success: boolean
  data?: LexPermissionPolicy[]
  message?: string
}

export interface UpdateLexLeadPayload {
  status?: string
  owner_user_id?: string
  notes?: string
}

export interface UpdateLexSubscriptionPayload {
  plan_code: string
  status?: string
  expires_at?: string | null
  quota_json?: Record<string, unknown> | null
  notes?: string
}

export interface CreateLexAddonOrderPayload {
  tenant_id?: number
  product_code: string
  quantity?: number
  notes?: string
}

export interface CreateLexOrderPayload {
  tenant_id?: number
  order_type: LexOrderType
  product_code?: string
  quantity?: number
  current_plan_code?: string
  target_plan_code?: string
  notes?: string
}

export interface SubmitLexPlanUpgradeRequestPayload {
  target_plan_code: string
  current_plan_code?: string
  notes?: string
}

export interface SubmitLexLeadPayload {
  name: string
  company: string
  email: string
  phone?: string
  interested_plan?: string
  deploy_mode?: string
  scenario?: string
  message?: string
  source?: string
}

export interface SubmitLexAnswerFeedbackPayload {
  session_id: string
  user_message_id?: string
  assistant_message_id: string
  rating: 'helpful' | 'unhelpful'
  reason?: string
  comment?: string
}

export interface EnableLexAgentTemplatePayload {
  tenant_id?: number
  template_code: string
  knowledge_base_id?: string
  agent_id?: string
  config?: Record<string, unknown> | null
}

export interface UpsertLexPermissionDepartmentPayload {
  id?: number
  tenant_id?: number
  parent_id?: number
  name: string
  external_id?: string
}

export interface UpsertLexPermissionProjectPayload {
  id?: number
  tenant_id?: number
  name: string
  description?: string
}

export interface UpsertLexPermissionSubjectMembershipPayload {
  id?: number
  tenant_id?: number
  user_id: string
  subject_type: string
  subject_id: string
}

export interface UpsertLexPermissionPolicyPayload {
  id?: number
  tenant_id?: number
  subject_type: string
  subject_id: string
  resource_type: string
  resource_id: string
  permission: string
  effect?: string
  inherit_from_type?: string
  inherit_from_id?: string
}

interface LexCommercialScopeOptions {
  scope?: LexCommercialScope
}

type ListLexAuditOptions = LexCommercialScopeOptions
type GetLexOpsDashboardOptions = LexCommercialScopeOptions
type ListLexAnswerFeedbackOptions = LexCommercialScopeOptions
type ListLexAgentTemplatesOptions = LexCommercialScopeOptions
type TenantScopedReadOptions = LexCommercialScopeOptions
type TenantScopedWriteOptions = LexCommercialScopeOptions
type ListLexAddonOrdersOptions = LexCommercialScopeOptions
type ListLexOrdersOptions = LexCommercialScopeOptions

function lexCommercialBase(options: LexCommercialScopeOptions = {}) {
  if (options.scope === 'me') return '/api/v1/lex/me'
  return options.scope === 'ops' ? '/api/v1/lex/ops' : '/api/v1/lex/admin'
}

function appendTenantID(qs: URLSearchParams, tenantId: number | undefined, options: LexCommercialScopeOptions = {}) {
  if (options.scope !== 'ops' && options.scope !== 'me' && tenantId) {
    qs.append('tenant_id', String(tenantId))
  }
}

function tenantScopedPayload<T extends { tenant_id?: number }>(payload: T, options: TenantScopedWriteOptions = {}): T {
  if (options.scope !== 'ops' && options.scope !== 'me') return payload
  const { tenant_id: _tenantID, ...rest } = payload
  return rest as T
}

export async function listPublicPlans(): Promise<{ success: boolean; data?: LexPlan[]; message?: string }> {
  return (await get('/api/v1/lex/plans/public')) as unknown as {
    success: boolean
    data?: LexPlan[]
    message?: string
  }
}

export async function listLexAddonProducts(): Promise<ListLexAddonProductsResponse> {
  return (await get('/api/v1/lex/addons/products')) as unknown as ListLexAddonProductsResponse
}

export async function createLexAddonOrder(
  payload: CreateLexAddonOrderPayload,
  options: TenantScopedWriteOptions = {},
): Promise<{ success: boolean; data?: LexAddonOrder; message?: string }> {
  return (await post(
    `${lexCommercialBase(options)}/addon-orders`,
    tenantScopedPayload(payload, options),
  )) as unknown as {
    success: boolean
    data?: LexAddonOrder
    message?: string
  }
}

export async function createLexOrder(
  payload: CreateLexOrderPayload,
  options: TenantScopedWriteOptions = {},
): Promise<{ success: boolean; data?: LexAddonOrder; message?: string }> {
  return (await post(
    `${lexCommercialBase(options)}/orders`,
    tenantScopedPayload(payload, options),
  )) as unknown as {
    success: boolean
    data?: LexAddonOrder
    message?: string
  }
}

export async function listLexAddonOrders(
  params: ListLexAddonOrdersParams = {},
  options: ListLexAddonOrdersOptions = {},
): Promise<ListLexAddonOrdersResponse> {
  const qs = new URLSearchParams()
  appendTenantID(qs, params.tenant_id, options)
  if (params.order_type) qs.append('order_type', params.order_type)
  if (params.product_code) qs.append('product_code', params.product_code)
  if (params.status) qs.append('status', params.status)
  if (params.after_id) qs.append('after_id', String(params.after_id))
  if (params.limit) qs.append('limit', String(params.limit))
  const tail = qs.toString()
  return (await get(`${lexCommercialBase(options)}/addon-orders${tail ? '?' + tail : ''}`)) as unknown as ListLexAddonOrdersResponse
}

export async function listLexOrders(
  params: ListLexAddonOrdersParams = {},
  options: ListLexOrdersOptions = {},
): Promise<ListLexAddonOrdersResponse> {
  const qs = new URLSearchParams()
  appendTenantID(qs, params.tenant_id, options)
  if (params.order_type) qs.append('order_type', params.order_type)
  if (params.product_code) qs.append('product_code', params.product_code)
  if (params.status) qs.append('status', params.status)
  if (params.after_id) qs.append('after_id', String(params.after_id))
  if (params.limit) qs.append('limit', String(params.limit))
  const tail = qs.toString()
  return (await get(`${lexCommercialBase(options)}/orders${tail ? '?' + tail : ''}`)) as unknown as ListLexAddonOrdersResponse
}

export async function listLexTenantQuotaAddons(
  tenantId?: number,
  options: TenantScopedReadOptions = {},
): Promise<ListLexTenantQuotaAddonsResponse> {
  const qs = new URLSearchParams()
  appendTenantID(qs, tenantId, options)
  const tail = qs.toString()
  return (await get(`${lexCommercialBase(options)}/quota-addons${tail ? '?' + tail : ''}`)) as unknown as ListLexTenantQuotaAddonsResponse
}

export async function confirmLexAddonOrder(
  orderId: number,
): Promise<{ success: boolean; data?: LexAddonOrder; message?: string }> {
  return (await post(`/api/v1/lex/admin/addon-orders/${orderId}/confirm`)) as unknown as {
    success: boolean
    data?: LexAddonOrder
    message?: string
  }
}

export async function confirmLexOrder(
  orderId: number,
): Promise<{ success: boolean; data?: LexAddonOrder; message?: string }> {
  return (await post(`/api/v1/lex/admin/orders/${orderId}/confirm`)) as unknown as {
    success: boolean
    data?: LexAddonOrder
    message?: string
  }
}

export async function cancelLexAddonOrder(
  orderId: number,
): Promise<{ success: boolean; data?: LexAddonOrder; message?: string }> {
  return (await post(`/api/v1/lex/admin/addon-orders/${orderId}/cancel`)) as unknown as {
    success: boolean
    data?: LexAddonOrder
    message?: string
  }
}

export async function cancelLexOrder(
  orderId: number,
  options: TenantScopedWriteOptions = { scope: 'me' },
): Promise<{ success: boolean; data?: LexAddonOrder; message?: string }> {
  return (await post(`${lexCommercialBase(options)}/orders/${orderId}/cancel`)) as unknown as {
    success: boolean
    data?: LexAddonOrder
    message?: string
  }
}

export async function rejectLexOrder(
  orderId: number,
  payload: { reason?: string } = {},
): Promise<{ success: boolean; data?: LexAddonOrder; message?: string }> {
  return (await post(`/api/v1/lex/admin/orders/${orderId}/reject`, payload)) as unknown as {
    success: boolean
    data?: LexAddonOrder
    message?: string
  }
}

export async function refundLexOrder(
  orderId: number,
  payload: { refund_amount_cents?: number; reason?: string } = {},
): Promise<{ success: boolean; data?: LexAddonOrder; message?: string }> {
  return (await post(`/api/v1/lex/admin/orders/${orderId}/refund`, payload)) as unknown as {
    success: boolean
    data?: LexAddonOrder
    message?: string
  }
}

export async function submitLexLead(
  payload: SubmitLexLeadPayload,
): Promise<{ success: boolean; data?: LexLead; message?: string }> {
  return (await post('/api/v1/lex/leads', payload)) as unknown as {
    success: boolean
    data?: LexLead
    message?: string
  }
}

export async function submitLexPlanUpgradeRequest(
  payload: SubmitLexPlanUpgradeRequestPayload,
): Promise<{ success: boolean; data?: LexLead; message?: string }> {
  return (await post('/api/v1/lex/ops/upgrade-requests', payload)) as unknown as {
    success: boolean
    data?: LexLead
    message?: string
  }
}

export async function listLexLeads(params: ListLexLeadsParams = {}): Promise<ListLexLeadsResponse> {
  const qs = new URLSearchParams()
  if (params.status) qs.append('status', params.status)
  if (params.plan) qs.append('plan', params.plan)
  if (params.keyword) qs.append('keyword', params.keyword)
  if (params.after_id) qs.append('after_id', String(params.after_id))
  if (params.limit) qs.append('limit', String(params.limit))
  const tail = qs.toString()
  return (await get(`/api/v1/lex/admin/leads${tail ? '?' + tail : ''}`)) as unknown as ListLexLeadsResponse
}

export async function listLexTenantOverviews(
  params: ListLexTenantOverviewsParams = {},
): Promise<ListLexTenantOverviewsResponse> {
  const qs = new URLSearchParams()
  if (params.tenant_id) qs.append('tenant_id', String(params.tenant_id))
  if (params.keyword) qs.append('keyword', params.keyword)
  if (params.plan) qs.append('plan', params.plan)
  if (params.status) qs.append('status', params.status)
  if (params.period) qs.append('period', params.period)
  if (params.after_id) qs.append('after_id', String(params.after_id))
  if (params.limit) qs.append('limit', String(params.limit))
  const tail = qs.toString()
  return (await get(`/api/v1/lex/admin/tenants${tail ? '?' + tail : ''}`)) as unknown as ListLexTenantOverviewsResponse
}

export async function exportLexLeads(params: ListLexLeadsParams = {}): Promise<Blob> {
  const qs = new URLSearchParams()
  if (params.status) qs.append('status', params.status)
  if (params.plan) qs.append('plan', params.plan)
  if (params.keyword) qs.append('keyword', params.keyword)
  if (params.after_id) qs.append('after_id', String(params.after_id))
  if (params.limit) qs.append('limit', String(params.limit))
  const tail = qs.toString()
  return (await getDown(`/api/v1/lex/admin/leads/export${tail ? '?' + tail : ''}`)) as unknown as Blob
}

export async function listLexCommercialAudit(
  params: ListLexAuditParams = {},
  options: ListLexAuditOptions = {},
): Promise<ListLexAuditResponse> {
  const qs = new URLSearchParams()
  appendTenantID(qs, params.tenant_id, options)
  if (params.action) qs.append('action', params.action)
  if (params.outcome) qs.append('outcome', params.outcome)
  if (params.actor) qs.append('actor', params.actor)
  if (params.kb_id) qs.append('kb_id', params.kb_id)
  if (params.target_type) qs.append('target_type', params.target_type)
  if (params.target_id) qs.append('target_id', params.target_id)
  if (params.started_at) qs.append('started_at', params.started_at)
  if (params.ended_at) qs.append('ended_at', params.ended_at)
  if (params.after_id) qs.append('after_id', String(params.after_id))
  if (params.limit) qs.append('limit', String(params.limit))
  const tail = qs.toString()
  return (await get(`${lexCommercialBase(options)}/audit-logs${tail ? '?' + tail : ''}`)) as unknown as ListLexAuditResponse
}

export async function getLexOpsDashboard(
  params: GetLexOpsDashboardParams = {},
  options: GetLexOpsDashboardOptions = {},
): Promise<GetLexOpsDashboardResponse> {
  const qs = new URLSearchParams()
  appendTenantID(qs, params.tenant_id, options)
  if (params.period) qs.append('period', params.period)
  if (params.limit) qs.append('limit', String(params.limit))
  const tail = qs.toString()
  return (await get(`${lexCommercialBase(options)}/ops-dashboard${tail ? '?' + tail : ''}`)) as unknown as GetLexOpsDashboardResponse
}

export async function listLexAgentTemplates(
  options: ListLexAgentTemplatesOptions = {},
): Promise<ListLexAgentTemplatesResponse> {
  return (await get(`${lexCommercialBase(options)}/agent-templates`)) as unknown as ListLexAgentTemplatesResponse
}

export async function enableLexAgentTemplate(
  payload: EnableLexAgentTemplatePayload,
  options: TenantScopedWriteOptions = {},
): Promise<{ success: boolean; data?: LexAgentTemplateEnablement; message?: string }> {
  return (await post(
    `${lexCommercialBase(options)}/agent-templates/enable`,
    tenantScopedPayload(payload, options),
  )) as unknown as {
    success: boolean
    data?: LexAgentTemplateEnablement
    message?: string
  }
}

export async function listLexAgentTemplateEnablements(
  tenantId?: number,
  options: TenantScopedReadOptions = {},
): Promise<ListLexAgentTemplateEnablementsResponse> {
  const qs = new URLSearchParams()
  appendTenantID(qs, tenantId, options)
  const tail = qs.toString()
  return (await get(`${lexCommercialBase(options)}/agent-template-enablement${tail ? '?' + tail : ''}`)) as unknown as ListLexAgentTemplateEnablementsResponse
}

export async function listLexPermissionDepartments(
  tenantId?: number,
  options: TenantScopedReadOptions = {},
): Promise<ListLexPermissionDepartmentsResponse> {
  const qs = new URLSearchParams()
  appendTenantID(qs, tenantId, options)
  const tail = qs.toString()
  return (await get(`${lexCommercialBase(options)}/permissions/departments${tail ? '?' + tail : ''}`)) as unknown as ListLexPermissionDepartmentsResponse
}

export async function upsertLexPermissionDepartment(
  payload: UpsertLexPermissionDepartmentPayload,
  options: TenantScopedWriteOptions = {},
): Promise<{ success: boolean; data?: LexPermissionDepartment; message?: string }> {
  return (await post(
    `${lexCommercialBase(options)}/permissions/departments`,
    tenantScopedPayload(payload, options),
  )) as unknown as {
    success: boolean
    data?: LexPermissionDepartment
    message?: string
  }
}

export async function listLexPermissionProjects(
  tenantId?: number,
  options: TenantScopedReadOptions = {},
): Promise<ListLexPermissionProjectsResponse> {
  const qs = new URLSearchParams()
  appendTenantID(qs, tenantId, options)
  const tail = qs.toString()
  return (await get(`${lexCommercialBase(options)}/permissions/projects${tail ? '?' + tail : ''}`)) as unknown as ListLexPermissionProjectsResponse
}

export async function upsertLexPermissionProject(
  payload: UpsertLexPermissionProjectPayload,
  options: TenantScopedWriteOptions = {},
): Promise<{ success: boolean; data?: LexPermissionProject; message?: string }> {
  return (await post(
    `${lexCommercialBase(options)}/permissions/projects`,
    tenantScopedPayload(payload, options),
  )) as unknown as {
    success: boolean
    data?: LexPermissionProject
    message?: string
  }
}

export async function listLexPermissionSubjectMemberships(
  tenantId?: number,
  userId?: string,
  options: TenantScopedReadOptions = {},
): Promise<ListLexPermissionSubjectMembershipsResponse> {
  const qs = new URLSearchParams()
  appendTenantID(qs, tenantId, options)
  if (userId) qs.append('user_id', userId)
  const tail = qs.toString()
  return (await get(`${lexCommercialBase(options)}/permissions/memberships${tail ? '?' + tail : ''}`)) as unknown as ListLexPermissionSubjectMembershipsResponse
}

export async function upsertLexPermissionSubjectMembership(
  payload: UpsertLexPermissionSubjectMembershipPayload,
  options: TenantScopedWriteOptions = {},
): Promise<{ success: boolean; data?: LexPermissionSubjectMembership; message?: string }> {
  return (await post(
    `${lexCommercialBase(options)}/permissions/memberships`,
    tenantScopedPayload(payload, options),
  )) as unknown as {
    success: boolean
    data?: LexPermissionSubjectMembership
    message?: string
  }
}

export async function listLexPermissionPolicies(
  tenantId?: number,
  options: TenantScopedReadOptions = {},
): Promise<ListLexPermissionPoliciesResponse> {
  const qs = new URLSearchParams()
  appendTenantID(qs, tenantId, options)
  const tail = qs.toString()
  return (await get(`${lexCommercialBase(options)}/permissions/policies${tail ? '?' + tail : ''}`)) as unknown as ListLexPermissionPoliciesResponse
}

export async function upsertLexPermissionPolicy(
  payload: UpsertLexPermissionPolicyPayload,
  options: TenantScopedWriteOptions = {},
): Promise<{ success: boolean; data?: LexPermissionPolicy; message?: string }> {
  return (await post(
    `${lexCommercialBase(options)}/permissions/policies`,
    tenantScopedPayload(payload, options),
  )) as unknown as {
    success: boolean
    data?: LexPermissionPolicy
    message?: string
  }
}

export async function submitLexAnswerFeedback(
  payload: SubmitLexAnswerFeedbackPayload,
): Promise<{ success: boolean; data?: LexAnswerFeedback; message?: string }> {
  return (await post('/api/v1/lex/answer-feedback', payload)) as unknown as {
    success: boolean
    data?: LexAnswerFeedback
    message?: string
  }
}

export async function listLexAnswerFeedback(
  params: ListLexAnswerFeedbackParams = {},
  options: ListLexAnswerFeedbackOptions = {},
): Promise<ListLexAnswerFeedbackResponse> {
  const qs = new URLSearchParams()
  appendTenantID(qs, params.tenant_id, options)
  if (params.session_id) qs.append('session_id', params.session_id)
  if (params.user_id) qs.append('user_id', params.user_id)
  if (params.rating) qs.append('rating', params.rating)
  if (typeof params.is_fallback === 'boolean') qs.append('is_fallback', String(params.is_fallback))
  if (params.after_id) qs.append('after_id', String(params.after_id))
  if (params.limit) qs.append('limit', String(params.limit))
  const tail = qs.toString()
  return (await get(`${lexCommercialBase(options)}/answer-feedback${tail ? '?' + tail : ''}`)) as unknown as ListLexAnswerFeedbackResponse
}

export async function updateLexLead(
  leadId: number,
  payload: UpdateLexLeadPayload,
): Promise<{ success: boolean; data?: LexLead; message?: string }> {
  return (await patch(`/api/v1/lex/admin/leads/${leadId}`, payload)) as unknown as {
    success: boolean
    data?: LexLead
    message?: string
  }
}

export async function getLexTenantSubscription(
  tenantId: number,
): Promise<{ success: boolean; data?: LexTenantSubscription; message?: string }> {
  return (await get(`/api/v1/lex/admin/tenants/${tenantId}/subscription`)) as unknown as {
    success: boolean
    data?: LexTenantSubscription
    message?: string
  }
}

export async function getLexTenantCapabilities(
  tenantId: number,
): Promise<{ success: boolean; data?: LexTenantCapabilities; message?: string }> {
  return (await get(`/api/v1/lex/admin/tenants/${tenantId}/capabilities`)) as unknown as {
    success: boolean
    data?: LexTenantCapabilities
    message?: string
  }
}

export async function updateLexTenantSubscription(
  tenantId: number,
  payload: UpdateLexSubscriptionPayload,
): Promise<{ success: boolean; data?: LexTenantSubscription; message?: string }> {
  return (await put(`/api/v1/lex/admin/tenants/${tenantId}/subscription`, payload)) as unknown as {
    success: boolean
    data?: LexTenantSubscription
    message?: string
  }
}

export async function listLexUsageCounters(tenantId: number, period?: string): Promise<ListLexUsageResponse> {
  const qs = new URLSearchParams()
  if (period) qs.append('period', period)
  const tail = qs.toString()
  return (await get(`/api/v1/lex/admin/tenants/${tenantId}/usage${tail ? '?' + tail : ''}`)) as unknown as ListLexUsageResponse
}

export async function recalculateLexUsage(tenantId: number, period?: string): Promise<ListLexUsageResponse> {
  const qs = new URLSearchParams()
  if (period) qs.append('period', period)
  const tail = qs.toString()
  return (await post(`/api/v1/lex/admin/tenants/${tenantId}/usage/recalculate${tail ? '?' + tail : ''}`)) as unknown as ListLexUsageResponse
}

export async function getCurrentLexSubscription(): Promise<{
  success: boolean
  data?: LexTenantSubscription
  message?: string
}> {
  return (await get('/api/v1/lex/me/subscription')) as unknown as {
    success: boolean
    data?: LexTenantSubscription
    message?: string
  }
}

export async function getCurrentLexCapabilities(): Promise<{
  success: boolean
  data?: LexTenantCapabilities
  message?: string
}> {
  return (await get('/api/v1/lex/me/capabilities')) as unknown as {
    success: boolean
    data?: LexTenantCapabilities
    message?: string
  }
}

export async function getCurrentLexOpsSubscription(): Promise<{
  success: boolean
  data?: LexTenantSubscription
  message?: string
}> {
  return (await get('/api/v1/lex/ops/subscription')) as unknown as {
    success: boolean
    data?: LexTenantSubscription
    message?: string
  }
}

export async function listCurrentLexUsageCounters(period?: string): Promise<ListLexUsageResponse> {
  const qs = new URLSearchParams()
  if (period) qs.append('period', period)
  const tail = qs.toString()
  return (await get(`/api/v1/lex/me/usage${tail ? '?' + tail : ''}`)) as unknown as ListLexUsageResponse
}

export async function listCurrentLexOpsUsageCounters(period?: string): Promise<ListLexUsageResponse> {
  const qs = new URLSearchParams()
  if (period) qs.append('period', period)
  const tail = qs.toString()
  return (await get(`/api/v1/lex/ops/usage${tail ? '?' + tail : ''}`)) as unknown as ListLexUsageResponse
}

export async function recalculateCurrentLexOpsUsage(period?: string): Promise<ListLexUsageResponse> {
  const qs = new URLSearchParams()
  if (period) qs.append('period', period)
  const tail = qs.toString()
  return (await post(`/api/v1/lex/ops/usage/recalculate${tail ? '?' + tail : ''}`)) as unknown as ListLexUsageResponse
}
