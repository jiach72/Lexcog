import assert from 'node:assert/strict'
import test from 'node:test'

import {
  canAccessApiInfoForContext,
  canAccessCommercialAuditForContext,
  canAccessIMChannelsForContext,
  canManageOrganizationActionsForContext,
  canAccessPlatformConfigForContext,
  canAccessScenarioTemplatesForContext,
  canAccessTenantOpsForContext,
  canPurchaseAddonsForContext,
  canManageTenantMembersForContext,
} from './commercialCapabilityAccess.ts'

test('keeps tenant ops hidden for Lite, Standard, and Pro tenant roles', () => {
  for (const planCode of ['lite', 'standard', 'pro']) {
    assert.equal(canAccessTenantOpsForContext({ planCode, currentTenantRole: 'owner' }), false)
    assert.equal(canAccessTenantOpsForContext({ planCode, currentTenantRole: 'admin' }), false)
    assert.equal(canAccessTenantOpsForContext({ planCode, canAccessAllTenants: true }), false)
  }
})

test('allows SystemAdmin into tenant ops regardless of active plan', () => {
  for (const planCode of ['lite', 'standard', 'pro', 'enterprise']) {
    assert.equal(canAccessTenantOpsForContext({ planCode, isSystemAdmin: true }), true)
  }
})

test('keeps platform-managed runtime configuration visible only to SystemAdmin', () => {
  for (const planCode of ['lite', 'standard', 'pro', 'enterprise']) {
    assert.equal(canAccessPlatformConfigForContext({ planCode, currentTenantRole: 'owner' }), false)
    assert.equal(canAccessPlatformConfigForContext({ planCode, currentTenantRole: 'admin' }), false)
    assert.equal(canAccessPlatformConfigForContext({ planCode, canAccessAllTenants: true }), false)
    assert.equal(canAccessPlatformConfigForContext({ planCode, isSystemAdmin: true }), true)
  }
})

test('keeps platform provider API preloads behind SystemAdmin permission', () => {
  const tenantOwner = { planCode: 'pro', currentTenantRole: 'owner' }
  const tenantAdmin = { planCode: 'enterprise', currentTenantRole: 'admin' }
  const crossTenantOperator = { planCode: 'enterprise', canAccessAllTenants: true }
  const systemAdmin = { planCode: 'lite', isSystemAdmin: true }

  assert.equal(canAccessPlatformConfigForContext(tenantOwner), false)
  assert.equal(canAccessPlatformConfigForContext(tenantAdmin), false)
  assert.equal(canAccessPlatformConfigForContext(crossTenantOperator), false)
  assert.equal(canAccessPlatformConfigForContext(systemAdmin), true)
})

test('keeps IM and operations-only sections visible only to SystemAdmin', () => {
  const tenantOwner = { planCode: 'pro', currentTenantRole: 'owner' }
  const systemAdmin = { planCode: 'lite', isSystemAdmin: true }

  assert.equal(canAccessIMChannelsForContext(tenantOwner), false)
  assert.equal(canAccessCommercialAuditForContext(tenantOwner), false)
  assert.equal(canAccessScenarioTemplatesForContext(tenantOwner), false)

  assert.equal(canAccessIMChannelsForContext(systemAdmin), true)
  assert.equal(canAccessCommercialAuditForContext(systemAdmin), true)
  assert.equal(canAccessScenarioTemplatesForContext(systemAdmin), true)
})

test('blocks Lite member management but allows Standard and Pro owners within seat-bearing plans', () => {
  assert.equal(canManageTenantMembersForContext({
    planCode: 'lite',
    currentTenantRole: 'owner',
    maxUsers: 1,
  }), false)
  assert.equal(canManageTenantMembersForContext({
    planCode: 'standard',
    currentTenantRole: 'owner',
    maxUsers: 5,
  }), true)
  assert.equal(canManageTenantMembersForContext({
    planCode: 'pro',
    currentTenantRole: 'owner',
    maxUsers: 20,
  }), true)
  assert.equal(canManageTenantMembersForContext({
    planCode: 'standard',
    currentTenantRole: 'admin',
    maxUsers: 5,
  }), false)
  assert.equal(canManageTenantMembersForContext({
    planCode: 'lite',
    isSystemAdmin: true,
    maxUsers: 1,
  }), true)
})

test('keeps SaaS API info separate from platform API configuration', () => {
  assert.equal(canAccessApiInfoForContext({
    planCode: 'lite',
    currentTenantRole: 'owner',
    apiAccessEnabled: false,
  }), false)
  assert.equal(canAccessApiInfoForContext({
    planCode: 'standard',
    currentTenantRole: 'owner',
    apiAccessEnabled: true,
  }), true)
  assert.equal(canAccessApiInfoForContext({
    planCode: 'standard',
    currentTenantRole: 'admin',
    apiAccessEnabled: true,
  }), false)
  assert.equal(canAccessApiInfoForContext({
    planCode: 'lite',
    isSystemAdmin: true,
    apiAccessEnabled: false,
  }), true)
})

test('shows addon purchase only to Lite through Pro tenant managers', () => {
  for (const planCode of ['lite', 'standard', 'pro']) {
    assert.equal(canPurchaseAddonsForContext({ planCode, currentTenantRole: 'owner' }), true)
    assert.equal(canPurchaseAddonsForContext({ planCode, currentTenantRole: 'admin' }), true)
    assert.equal(canPurchaseAddonsForContext({ planCode, currentTenantRole: 'contributor' }), false)
    assert.equal(canPurchaseAddonsForContext({ planCode, currentTenantRole: 'viewer' }), false)
    assert.equal(canPurchaseAddonsForContext({ planCode, canAccessAllTenants: true }), false)
    assert.equal(canPurchaseAddonsForContext({ planCode, isSystemAdmin: true }), false)
  }
  assert.equal(canPurchaseAddonsForContext({ planCode: 'enterprise', currentTenantRole: 'owner' }), false)
  assert.equal(canPurchaseAddonsForContext({ planCode: 'enterprise', currentTenantRole: 'admin' }), false)
  assert.equal(canPurchaseAddonsForContext({ planCode: 'enterprise', isSystemAdmin: true }), false)
})

test('hides shared-space management actions outside Enterprise tenant managers', () => {
  for (const planCode of ['lite', 'standard', 'pro']) {
    assert.equal(canManageOrganizationActionsForContext({ planCode, currentTenantRole: 'owner' }), false)
    assert.equal(canManageOrganizationActionsForContext({ planCode, currentTenantRole: 'admin' }), false)
    assert.equal(canManageOrganizationActionsForContext({ planCode, currentTenantRole: 'contributor' }), false)
    assert.equal(canManageOrganizationActionsForContext({ planCode, currentTenantRole: 'viewer' }), false)
    assert.equal(canManageOrganizationActionsForContext({ planCode, currentTenantRole: 'member' }), false)
  }
  assert.equal(canManageOrganizationActionsForContext({ planCode: 'enterprise', currentTenantRole: 'owner' }), true)
  assert.equal(canManageOrganizationActionsForContext({ planCode: 'enterprise', currentTenantRole: 'admin' }), true)
  assert.equal(canManageOrganizationActionsForContext({ planCode: 'enterprise', currentTenantRole: 'contributor' }), false)
  assert.equal(canManageOrganizationActionsForContext({ planCode: 'enterprise', currentTenantRole: 'viewer' }), false)
  assert.equal(canManageOrganizationActionsForContext({ planCode: 'enterprise', currentTenantRole: 'member' }), false)
  assert.equal(canManageOrganizationActionsForContext({
    enterpriseSharingEnabled: true,
    currentTenantRole: 'owner',
  }), true)
})

test('allows platform operators to manage shared-space actions for support', () => {
  assert.equal(canManageOrganizationActionsForContext({
    planCode: 'standard',
    canAccessAllTenants: true,
  }), true)
  assert.equal(canManageOrganizationActionsForContext({
    planCode: 'lite',
    isSystemAdmin: true,
  }), true)
})
