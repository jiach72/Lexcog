export type CommercialPlanCode = 'lite' | 'standard' | 'pro' | 'enterprise' | string

export interface CommercialCapabilityAccessContext {
  isSystemAdmin?: boolean
  planCode?: CommercialPlanCode
  currentTenantRole?: string
  canAccessAllTenants?: boolean
  enterpriseSharingEnabled?: boolean
  maxUsers?: number
  apiAccessEnabled?: boolean
}

function normalizedPlanCode(planCode?: CommercialPlanCode): string {
  return String(planCode || '').trim().toLowerCase()
}

export function isLitePlan(planCode?: CommercialPlanCode): boolean {
  return normalizedPlanCode(planCode) === 'lite'
}

export function canManageTenantMembersForContext(ctx: CommercialCapabilityAccessContext): boolean {
  if (ctx.isSystemAdmin === true) return true
  if (isLitePlan(ctx.planCode)) return false
  if (ctx.currentTenantRole !== 'owner' && ctx.canAccessAllTenants !== true) return false
  return Number(ctx.maxUsers || 0) > 1
}

export function canPurchaseAddonsForContext(ctx: CommercialCapabilityAccessContext): boolean {
  const planCode = normalizedPlanCode(ctx.planCode)
  if (planCode === 'enterprise') return false
  if (!['lite', 'standard', 'pro'].includes(planCode)) return false
  return ctx.currentTenantRole === 'owner' || ctx.currentTenantRole === 'admin'
}

export function canAccessApiInfoForContext(ctx: CommercialCapabilityAccessContext): boolean {
  if (ctx.isSystemAdmin === true) return true
  if (ctx.apiAccessEnabled !== true) return false
  return ctx.currentTenantRole === 'owner' || ctx.canAccessAllTenants === true
}

export function canManageOrganizationActionsForContext(ctx: CommercialCapabilityAccessContext): boolean {
  if (ctx.isSystemAdmin === true || ctx.canAccessAllTenants === true) return true
  const sharingEnabled = ctx.enterpriseSharingEnabled === true || normalizedPlanCode(ctx.planCode) === 'enterprise'
  if (!sharingEnabled) return false
  return ctx.currentTenantRole === 'owner' || ctx.currentTenantRole === 'admin'
}

export function canAccessPlatformConfigForContext(ctx: CommercialCapabilityAccessContext): boolean {
  return ctx.isSystemAdmin === true
}

export function canAccessIMChannelsForContext(ctx: CommercialCapabilityAccessContext): boolean {
  return ctx.isSystemAdmin === true
}

export function canAccessTenantOpsForContext(ctx: CommercialCapabilityAccessContext): boolean {
  return ctx.isSystemAdmin === true
}

export function canAccessCommercialAuditForContext(ctx: CommercialCapabilityAccessContext): boolean {
  return ctx.isSystemAdmin === true
}

export function canAccessScenarioTemplatesForContext(ctx: CommercialCapabilityAccessContext): boolean {
  return ctx.isSystemAdmin === true
}
