import { createRouter, createWebHistory } from 'vue-router'
import type { RouteLocationNormalized } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useCommercialCapabilitiesStore } from '@/stores/commercialCapabilities'
import { resetClientSessionForLogin } from '@/stores/sessionLifecycle'
import { autoSetup, getCurrentUser, userInfoFromApi } from '@/api/auth'
import {
  canAccessApiInfoForContext,
  canManageTenantMembersForContext,
} from '@/stores/commercialCapabilityAccess'
import {
  LEGACY_STORAGE_KEYS,
  STORAGE_KEYS,
  readSessionStorage,
  readStorage,
  writeSessionStorage,
  writeStorage,
} from '@/utils/storageKeys'

/** Lite /桌面 WebView 硬刷新时可能只打开 `/`，用 session 记住上次页面以便恢复 */
const LITE_LAST_PATH_KEY = STORAGE_KEYS.liteLastPath
const AUTO_SETUP_FAILED_KEY = STORAGE_KEYS.autoSetupFailed

function shouldTryAutoSetup() {
  return readStorage(AUTO_SETUP_FAILED_KEY, [LEGACY_STORAGE_KEYS.autoSetupFailed]) !== 'true'
}

function markAutoSetupFailed() {
  writeStorage(AUTO_SETUP_FAILED_KEY, 'true', [LEGACY_STORAGE_KEYS.autoSetupFailed])
}

function isLiteEdition(authStore: ReturnType<typeof useAuthStore>) {
  return authStore.isLiteMode || readStorage(STORAGE_KEYS.liteMode, [LEGACY_STORAGE_KEYS.liteMode]) === 'true'
}

function isLiteSpaDefaultEntry(to: RouteLocationNormalized) {
  return (
    to.path === '/platform' ||
    to.path === '/platform/knowledge-bases' ||
    to.name === 'knowledgeBaseList'
  )
}

function isSafeLiteRestoreTarget(path: string) {
  return path.startsWith('/platform/') && !path.startsWith('/platform/organizations')
}

function hasPendingOIDCCallback() {
  if (typeof window === 'undefined') return false
  const hash = window.location.hash || ''
  return hash.includes('oidc_result=') || hash.includes('oidc_error=')
}

const PLATFORM_CONFIG_SECTIONS = new Set([
  'models',
  'ollama',
  'cloudParsing',
  'weknora-cloud',
  'websearch',
  'vectorstore',
  'parser',
  'storage',
  'mcp',
  'system-global',
])

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: "/",
      name: "publicHome",
      component: () => import("../views/public/LexTrialLanding.vue"),
      meta: { requiresAuth: false, requiresInit: false }
    },
    {
      path: "/trial",
      name: "lexTrial",
      component: () => import("../views/public/LexTrialLanding.vue"),
      meta: { requiresAuth: false, requiresInit: false }
    },
    {
      path: "/login",
      name: "login",
      component: () => import("../views/auth/Login.vue"),
      meta: { requiresAuth: false, requiresInit: false }
    },
    {
      path: "/register",
      name: "registerByInvite",
      // Share-link landing page reuses the Login form: the same Vue
      // component renders both modes and detects ?token=xxx on mount
      // to switch into invite-register flow. Avoids a parallel page
      // that would duplicate the OIDC / language-switch / styling
      // surface for one extra field.
      component: () => import("../views/auth/Login.vue"),
      meta: { requiresAuth: false, requiresInit: false }
    },
    {
      path: "/join",
      name: "joinOrganization",
      // 重定向到组织列表页，并将 code 参数转换为 invite_code
      redirect: (to) => {
        const code = to.query.code as string
        return {
          path: '/platform/organizations',
          query: code ? { invite_code: code } : {}
        }
      },
      meta: { requiresInit: true, requiresAuth: true }
    },
    {
      path: "/knowledgeBase",
      name: "home",
      component: () => import("../views/knowledge/KnowledgeBase.vue"),
      meta: { requiresInit: true, requiresAuth: true }
    },
    {
      path: "/platform",
      name: "Platform",
      redirect: "/platform/knowledge-bases",
      component: () => import("../views/platform/index.vue"),
      meta: { requiresInit: true, requiresAuth: true },
      children: [
        {
          path: "tenant",
          redirect: "/platform/settings"
        },
        {
          path: "settings",
          name: "settings",
          component: () => import("../views/settings/Settings.vue"),
          meta: { requiresInit: true, requiresAuth: true }
        },
        {
          path: "knowledge-bases",
          name: "knowledgeBaseList",
          component: () => import("../views/knowledge/KnowledgeBaseList.vue"),
          meta: { requiresInit: true, requiresAuth: true }
        },
        {
          path: "billing",
          name: "billing",
          component: () => import("../views/billing/BillingDashboard.vue"),
          meta: { requiresInit: true, requiresAuth: true }
        },
        {
          path: "knowledge-bases/:kbId",
          name: "knowledgeBaseDetail",
          component: () => import("../views/knowledge/KnowledgeBase.vue"),
          meta: { requiresInit: true, requiresAuth: true }
        },
        {
          path: "knowledge-search",
          // 旧路径保留为重定向，打开全局命令面板（⌘K），带上可选的 q 参数
          redirect: (to) => {
            const q = to.query.q
            return {
              path: '/platform/knowledge-bases',
              query: typeof q === 'string' ? { cmdk: q } : { cmdk: '' },
            }
          },
        },
        {
          path: "agents",
          name: "agentList",
          component: () => import("../views/agent/AgentList.vue"),
          meta: { requiresInit: true, requiresAuth: true }
        },
        {
          path: "creatChat",
          name: "globalCreatChat",
          component: () => import("../views/creatChat/creatChat.vue"),
          meta: { requiresInit: true, requiresAuth: true }
        },
        {
          path: "knowledge-bases/:kbId/creatChat",
          name: "kbCreatChat",
          component: () => import("../views/creatChat/creatChat.vue"),
          meta: { requiresInit: true, requiresAuth: true }
        },
        {
          path: "chat/:chatid",
          name: "chat",
          component: () => import("../views/chat/index.vue"),
          meta: { requiresInit: true, requiresAuth: true }
        },
        {
          path: "organizations",
          name: "organizationList",
          component: () => import("../views/organization/OrganizationList.vue"),
          meta: { requiresInit: true, requiresAuth: true }
        },
        {
          path: "lex-ops",
          name: "lexOps",
          component: () => import("../views/lex-ops/LexOpsDashboard.vue"),
          meta: { requiresInit: true, requiresAuth: true, requiresTenantAdmin: true }
        },
        // Compatibility redirects for legacy /platform/system/* URLs.
        // The whole system administration surface — global settings
        // and the system-admin roster — now lives as a single section
        // inside the standard Settings modal. We keep the routes
        // around so old bookmarks / external links don't 404.
        {
          path: "system",
          redirect: { path: "/platform/settings", query: { section: "system-global" } },
          meta: { requiresInit: true, requiresAuth: true, requiresSystemAdmin: true },
        },
        {
          path: "system/settings",
          name: "systemSettings",
          redirect: { path: "/platform/settings", query: { section: "system-global" } },
          meta: { requiresInit: true, requiresAuth: true, requiresSystemAdmin: true },
        },
        {
          path: "system/admins",
          name: "systemAdmins",
          redirect: { path: "/platform/settings", query: { section: "system-global" } },
          meta: { requiresInit: true, requiresAuth: true, requiresSystemAdmin: true },
        },
      ],
    },
    // Dev-only markdown rendering test page
    ...(import.meta.env.DEV ? [{
      path: '/platform/dev/markdown',
      name: 'markdownTest',
      component: () => import('../views/dev/MarkdownTestPage.vue'),
      meta: { requiresAuth: false, requiresInit: false }
    }] : []),
  ],
});

// 持久化 auto-setup / login 返回的认证信息到 store
function persistLoginResponse(authStore: ReturnType<typeof useAuthStore>, response: any, options?: { keepLiteMode?: boolean }) {
  if (response.user && response.tenant && response.token) {
    resetClientSessionForLogin({ keepLiteMode: options?.keepLiteMode === true })
    authStore.setUser(userInfoFromApi(response.user, response.tenant.id))
    authStore.setToken(response.token)
    if (response.refresh_token) {
      authStore.setRefreshToken(response.refresh_token)
    }
    authStore.setTenant({
      id: String(response.tenant.id) || '',
      name: response.tenant.name || '',
      api_key: response.tenant.api_key || '',
      owner_id: response.user.id || '',
      created_at: response.tenant.created_at || new Date().toISOString(),
      updated_at: response.tenant.updated_at || new Date().toISOString()
    })
  }
}

async function hydrateSessionFromToken(authStore: ReturnType<typeof useAuthStore>) {
  const token = readStorage(STORAGE_KEYS.token, [LEGACY_STORAGE_KEYS.token])
  if (!token) return false

  if (!authStore.token) {
    authStore.setToken(token)
  }

  const storedRefreshToken = readStorage(STORAGE_KEYS.refreshToken, [LEGACY_STORAGE_KEYS.refreshToken])
  if (storedRefreshToken && !authStore.refreshToken) {
    authStore.setRefreshToken(storedRefreshToken)
  }

  try {
    const response = await getCurrentUser()
    const user = response.data?.user
    if (!response.success || !user) {
      return false
    }

    authStore.setUser(userInfoFromApi(user, response.data?.tenant?.id))

    const tenant = response.data?.tenant
    if (tenant) {
      authStore.setTenant({
        id: String(tenant.id) || '',
        name: tenant.name || '',
        api_key: tenant.api_key || '',
        owner_id: tenant.owner_id || user.id || '',
        description: tenant.description,
        status: tenant.status,
        business: tenant.business,
        storage_quota: tenant.storage_quota,
        storage_used: tenant.storage_used,
        created_at: tenant.created_at || new Date().toISOString(),
        updated_at: tenant.updated_at || new Date().toISOString(),
      })
    }

    // Refresh memberships on every page load — same reason as
    // App.vue's syncOIDCUserContext: without this the auth store
    // would only ever see the snapshot from the original /auth/login
    // call, so role changes (and tenant-switch role lookups) would
    // be silently stale until the user logged out and back in.
    const memberships = response.data?.memberships
    if (Array.isArray(memberships)) {
      authStore.setMemberships(memberships)
    }

    return true
  } catch {
    return false
  }
}

let autoSetupAttempted = false
let liteDeepLinkRestoreDone = false

// 路由守卫：检查认证状态和系统初始化状态
router.beforeEach(async (to, from, next) => {
  const authStore = useAuthStore()
  const capabilitiesStore = useCommercialCapabilitiesStore()

  // OIDC 回跳登录结果依赖 App.vue 在挂载后消费 URL hash。
  // 如果这里先按“未登录”拦截到 /login，会导致回调结果没有机会落盘。
  if (hasPendingOIDCCallback()) {
    next()
    return
  }

  // Lite：硬刷新后若落在默认首页，恢复本次会话中最后访问的 /platform 子路径
  if (!liteDeepLinkRestoreDone) {
    liteDeepLinkRestoreDone = true
    if (isLiteEdition(authStore)) {
      const saved = readSessionStorage(LITE_LAST_PATH_KEY, [LEGACY_STORAGE_KEYS.liteLastPath])
      if (saved && isSafeLiteRestoreTarget(saved) && isLiteSpaDefaultEntry(to)) {
        if (saved !== to.fullPath) {
          next(saved)
          return
        }
      }
    }
  }

  // 如果访问的是登录页面或初始化页面，直接放行
  if (to.meta.requiresAuth === false || to.meta.requiresInit === false) {
    // 如果已登录用户访问登录页面，重定向到知识库列表页面
    if (to.path === '/login' && authStore.isLoggedIn) {
      next('/platform/knowledge-bases')
      return
    }
    next()
    return
  }

  // 检查用户认证状态
  if (to.meta.requiresAuth !== false) {
    if (!authStore.isLoggedIn) {
      const restored = await hydrateSessionFromToken(authStore)
      if (restored) {
        next(to.fullPath)
        return
      }

      if (!autoSetupAttempted && shouldTryAutoSetup()) {
        autoSetupAttempted = true
        try {
          const response = await autoSetup()
          if (response.success) {
            persistLoginResponse(authStore, response, { keepLiteMode: true })
            next(to.fullPath)
            return
          } else {
            markAutoSetupFailed()
          }
        } catch {
          markAutoSetupFailed()
        }
      }
      next('/login')
      return
    }
  }

  if (authStore.isLoggedIn) {
    void capabilitiesStore.fetchCapabilities()
  }

  // SystemAdmin gate — checked AFTER auth so a non-admin who's logged
  // out gets redirected to /login first (consistent with how the rest
  // of the auth flow works), and only an authenticated non-admin sees
  // the bounce. This is UI-only; the server enforces the real check.
  if (to.meta.requiresSystemAdmin === true) {
    if (!authStore.isSystemAdmin) {
      next('/platform/knowledge-bases')
      return
    }
  }

  // Tenant ops is a platform-operations surface in SaaS mode. The menu hides it,
  // and this guard closes direct /platform/lex-ops deep links for Lite/Standard/Pro.
  if (to.meta.requiresTenantAdmin === true) {
    const caps = await capabilitiesStore.fetchCapabilities()
    if (!caps) {
      next('/platform/knowledge-bases')
      return
    }
    if (!capabilitiesStore.canAccessTenantOps) {
      next('/platform/knowledge-bases')
      return
    }
  }

  if (to.path.startsWith('/platform/organizations')) {
    const caps = await capabilitiesStore.fetchCapabilities()
    if (!authStore.isSystemAdmin && caps?.enterprise_sharing_enabled !== true) {
      next('/platform/knowledge-bases')
      return
    }
  }

  if (to.path === '/platform/settings' && typeof to.query.section === 'string') {
    const caps = await capabilitiesStore.fetchCapabilities()
    if (PLATFORM_CONFIG_SECTIONS.has(to.query.section) && !authStore.isSystemAdmin) {
      next({ path: '/platform/settings', query: { section: 'tenant' } })
      return
    }
    const accessContext = {
      isSystemAdmin: authStore.isSystemAdmin,
      planCode: capabilitiesStore.planCode,
      currentTenantRole: authStore.currentTenantRole,
      canAccessAllTenants: authStore.canAccessAllTenants,
      maxUsers: caps?.max_users,
      apiAccessEnabled: capabilitiesStore.apiAccessEnabled,
    }
    if (to.query.section === 'members' && !canManageTenantMembersForContext(accessContext)) {
      next({ path: '/platform/settings', query: { section: 'tenant' } })
      return
    }
    if (to.query.section === 'api' && !canAccessApiInfoForContext(accessContext)) {
      next({ path: '/platform/settings', query: { section: 'tenant' } })
      return
    }
    if (to.query.section === 'chathistory' &&
      !authStore.isSystemAdmin &&
      !authStore.canAccessAllTenants &&
      authStore.currentTenantRole !== 'owner' &&
      authStore.currentTenantRole !== 'admin') {
      next({ path: '/platform/settings', query: { section: 'tenant' } })
      return
    }
    if ((to.query.section === 'commercial-audit' || to.query.section === 'scenario-templates') &&
      !authStore.isSystemAdmin) {
      next({ path: '/platform/settings', query: { section: 'tenant' } })
      return
    }
    if (to.query.section === 'enterprise-permissions' && !authStore.isSystemAdmin) {
      next({ path: '/platform/settings', query: { section: 'tenant' } })
      return
    }
  }

  next()
})

router.afterEach((to) => {
  if (!isLiteEdition(useAuthStore())) return
  if (to.path === '/login') return
  if (!to.path.startsWith('/platform')) return
  writeSessionStorage(LITE_LAST_PATH_KEY, to.fullPath, [LEGACY_STORAGE_KEYS.liteLastPath])
})

export default router
