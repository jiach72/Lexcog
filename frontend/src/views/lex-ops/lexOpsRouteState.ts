import type { LocationQuery } from 'vue-router'

import type { LexOpsTab } from './useLexOpsWorkspace'

const LEX_OPS_TABS: LexOpsTab[] = ['overview', 'workspace', 'orders', 'subscription', 'usage', 'modelGateway', 'permissions', 'templates', 'feedback', 'audit']
const LEX_OPS_TAB_SET = new Set<LexOpsTab>(LEX_OPS_TABS)

export interface LexOpsRouteState {
  tab: LexOpsTab
  tenantId: number | null
}

function queryText(value: unknown): string {
  if (Array.isArray(value)) return queryText(value[0])
  if (typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean') {
    return String(value).trim()
  }
  return ''
}

export function parseLexOpsTab(value: unknown): LexOpsTab {
  const tab = queryText(value)
  return LEX_OPS_TAB_SET.has(tab as LexOpsTab) ? (tab as LexOpsTab) : 'overview'
}

export function parseLexOpsTenantId(value: unknown): number | null {
  const raw = queryText(value)
  if (!raw) return null
  const tenantId = Number(raw)
  return Number.isInteger(tenantId) && tenantId > 0 ? tenantId : null
}

export function resolveLexOpsRouteState(query: LocationQuery): LexOpsRouteState {
  const tenantId = parseLexOpsTenantId(query.tenant_id)
  const hasTabQuery = queryText(query.tab).length > 0
  const parsedTab = parseLexOpsTab(query.tab)
  const tab = hasTabQuery ? parsedTab : (tenantId ? 'workspace' : 'overview')
  return { tab, tenantId }
}

export function buildLexOpsRouteQuery(tab: LexOpsTab, tenantId: number | null): Record<string, string> {
  const query: Record<string, string> = {}
  if (tenantId) query.tenant_id = String(tenantId)
  if (tab === 'workspace') {
    if (!tenantId) query.tab = tab
  } else {
    query.tab = tab
  }
  return query
}

export function isLexOpsRouteQueryEqual(
  query: LocationQuery,
  tab: LexOpsTab,
  tenantId: number | null,
): boolean {
  const next = buildLexOpsRouteQuery(tab, tenantId)
  return queryText(next.tab) === queryText(query.tab) && queryText(next.tenant_id) === queryText(query.tenant_id)
}

export function buildLexOpsRouteHref(
  basePath: string,
  tab: LexOpsTab,
  tenantId: number | null,
): string {
  const query = buildLexOpsRouteQuery(tab, tenantId)
  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(query)) {
    params.set(key, value)
  }
  const tail = params.toString()
  return tail ? `${basePath}?${tail}` : basePath
}
