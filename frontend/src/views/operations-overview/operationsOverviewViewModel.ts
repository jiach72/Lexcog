export type TenantRole = 'viewer' | 'contributor' | 'admin' | 'owner' | string

export interface OperationsAccessContext {
  currentTenantRole?: TenantRole | null
  isSystemAdmin?: boolean
  canAccessAllTenants?: boolean
}

export type OperationsCapabilityStatus = 'ready' | 'locked'

export interface OperationsCapability {
  key: 'knowledgeOps' | 'connectors' | 'enterprisePermissions' | 'commercialAudit' | 'scenarioTemplates'
  status: OperationsCapabilityStatus
  route?: string
  settingsSection?: string
  requiresSystemAdmin?: boolean
}

export interface OperationsSettingsSection {
  key: 'commercial-audit' | 'enterprise-permissions' | 'scenario-templates'
  status: OperationsCapabilityStatus
  requiresSystemAdmin?: boolean
}

const ROLE_LEVEL: Record<string, number> = {
  viewer: 10,
  contributor: 20,
  admin: 30,
  owner: 40,
}

export function hasTenantRoleAtLeast(role: TenantRole | null | undefined, min: 'viewer' | 'contributor' | 'admin' | 'owner'): boolean {
  return (ROLE_LEVEL[String(role || '').toLowerCase()] || 0) >= ROLE_LEVEL[min]
}

export function canAccessOperationsOverview(ctx: OperationsAccessContext): boolean {
  return Boolean(ctx.isSystemAdmin || ctx.canAccessAllTenants || hasTenantRoleAtLeast(ctx.currentTenantRole, 'admin'))
}

export function canAccessLexOps(ctx: OperationsAccessContext): boolean {
  return ctx.isSystemAdmin === true
}

function systemAdminStatus(ctx: OperationsAccessContext): OperationsCapabilityStatus {
  return canAccessLexOps(ctx) ? 'ready' : 'locked'
}

export function getOperationsOverviewCapabilities(ctx: OperationsAccessContext): OperationsCapability[] {
  return [
    {
      key: 'knowledgeOps',
      status: systemAdminStatus(ctx),
      route: '/platform/lex-ops',
      requiresSystemAdmin: true,
    },
    {
      key: 'connectors',
      status: 'ready',
      settingsSection: 'datasource',
    },
    {
      key: 'enterprisePermissions',
      status: 'ready',
      settingsSection: 'enterprise-permissions',
    },
    {
      key: 'commercialAudit',
      status: systemAdminStatus(ctx),
      route: '/platform/lex-ops',
      settingsSection: 'commercial-audit',
      requiresSystemAdmin: true,
    },
    {
      key: 'scenarioTemplates',
      status: systemAdminStatus(ctx),
      route: '/platform/lex-ops',
      settingsSection: 'scenario-templates',
      requiresSystemAdmin: true,
    },
  ]
}

export function getOperationsSettingsSections(ctx: OperationsAccessContext): OperationsSettingsSection[] {
  const systemStatus = systemAdminStatus(ctx)
  return [
    { key: 'commercial-audit', status: systemStatus, requiresSystemAdmin: true },
    { key: 'enterprise-permissions', status: 'ready' },
    { key: 'scenario-templates', status: systemStatus, requiresSystemAdmin: true },
  ]
}
