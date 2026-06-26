<template>
  <div class="login-layout">
    <!-- Logo - Top Left -->
    <RouterLink class="header-logo" to="/" aria-label="LexCog 首页">
      <span class="brand-mark" aria-hidden="true">L</span>
      <span class="brand-name">LexCog</span>
    </RouterLink>

    <!-- Header Links - Top Right -->
    <div class="header-links">
      <RouterLink to="/" class="header-link home-link">首页</RouterLink>
      <div class="language-switch">
        <button @click="toggleLanguageMenu" class="header-link" :title="currentLangOption?.label">
          <span class="lang-flag-icon">{{ currentLangOption?.flag }}</span>
          <span class="link-text">{{ currentLangOption?.shortLabel }}</span>
          <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"
            stroke-linecap="round">
            <polyline points="6 9 12 15 18 9" />
          </svg>
        </button>

        <!-- Language Dropdown -->
        <div v-if="showLanguageMenu" class="language-dropdown">
          <div v-for="lang in languageOptions" :key="lang.value" @click="selectLanguage(lang.value)"
            class="language-option" :class="{ active: currentLanguage === lang.value }">
            <span class="lang-flag">{{ lang.flag }}</span>
            <span class="lang-label">{{ lang.label }}</span>
            <span v-if="currentLanguage === lang.value" class="check-icon">✓</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Left Showcase Section -->
    <div class="showcase-section">
      <div class="showcase-content">
        <p class="showcase-kicker">{{ $t('platform.subtitle') }}</p>
        <h1 class="showcase-title">可信的企业知识入口</h1>
        <p class="showcase-description">
          {{ $t('platform.description') }}
        </p>

        <div class="trust-list">
          <div class="trust-item">
            <span>01</span>
            <strong>{{ $t('platform.multimodalParsing') }}</strong>
          </div>
          <div class="trust-item">
            <span>02</span>
            <strong>{{ $t('platform.hybridSearchEngine') }}</strong>
          </div>
          <div class="trust-item">
            <span>03</span>
            <strong>{{ $t('platform.ragQandA') }}</strong>
          </div>
        </div>

        <div class="auth-visual" aria-hidden="true">
          <div class="auth-visual__bar">
            <span></span>
            <span></span>
            <span></span>
            <strong>Knowledge Audit</strong>
          </div>
          <div class="auth-visual__answer">
            <p>回答已生成，并附带 3 条授权引用来源。</p>
            <div>
              <span>制度库 / 流程手册</span>
              <span>合同库 / 责任条款</span>
              <span>审计记录 / 已留痕</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Right Form Section -->
    <div class="form-section">
      <div class="form-panel">
        <!-- Login Card -->
        <div class="form-card" v-if="!isRegisterMode">
          <div class="form-header">
            <h2 class="form-title">{{ $t('auth.login') }}</h2>
            <p class="form-welcome">{{ $t('auth.subtitle') }}</p>
            <p v-if="registrationEnabled" class="form-hint">{{ $t('auth.loginHint') }}</p>
          </div>

          <div class="form-content">
            <t-form ref="formRef" :data="formData" :rules="formRules" @submit="handleLogin" layout="vertical">
              <t-form-item :label="$t('auth.email')" name="email">
                <t-input v-model="formData.email" :placeholder="$t('auth.emailPlaceholder')" type="text"
                  autocomplete="email" size="large" :disabled="loading" />
              </t-form-item>

              <t-form-item :label="$t('auth.password')" name="password">
                <t-input v-model="formData.password" :placeholder="$t('auth.passwordPlaceholder')" type="password"
                  size="large" :disabled="loading" @enter="handleLogin" />
              </t-form-item>

              <t-button type="submit" theme="primary" size="large" block :loading="loading" class="submit-button">
                {{ loading ? $t('auth.loggingIn') : $t('auth.login') }}
              </t-button>

              <div class="register-cta" v-if="registrationEnabled">
                <div class="register-cta__divider">
                  <span>{{ $t('auth.firstTime') }}</span>
                </div>
                <t-button theme="default" variant="outline" size="large" block class="register-cta__button"
                  :disabled="loading" @click="toggleMode">
                  {{ $t('auth.createAccount') }}
                </t-button>
              </div>

              <div v-if="oidcEnabled" class="oidc-divider">
                <span>{{ $t('auth.orContinueWith') }}</span>
              </div>

              <t-button v-if="oidcEnabled" theme="default" size="large" block :loading="oidcLoading" :disabled="loading"
                class="oidc-button" @click="handleOIDCLogin">
                {{ oidcLoading ? $t('auth.redirectingToOIDC') : oidcLoginText }}
              </t-button>
            </t-form>

            <!-- Features list -->
            <div class="login-features">
              <div class="feature-item">
                <span class="feature-icon">✓</span>
                <span class="feature-text">{{ $t('platform.multimodalParsing') }}</span>
              </div>
              <div class="feature-item">
                <span class="feature-icon">✓</span>
                <span class="feature-text">{{ $t('platform.hybridSearchEngine') }}</span>
              </div>
              <div class="feature-item">
                <span class="feature-icon">✓</span>
                <span class="feature-text">{{ $t('platform.ragQandA') }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Register Card. Renders when the user is in register mode
             AND either self-service registration is enabled OR they
             arrived with a valid share-link token (which bypasses the
             invite_only gate). -->
        <div class="form-card" v-if="isRegisterMode && (registrationEnabled || inviteLookup)">
          <!-- Share-link banner: shown only when ?token= resolved to a
               real invitation row. Sits above the form header so the
               invitee instantly sees who invited them and into which
               workspace, without bumping the existing register UX. -->
          <div v-if="inviteLookup" class="invite-banner">
            <t-icon name="link" class="invite-banner__icon" />
            <div class="invite-banner__text">
              <div class="invite-banner__title">
                {{ $t('inviteRegister.bannerTitle', { tenant: inviteLookup.tenant_name || '' }) }}
              </div>
              <div class="invite-banner__hint">
                {{ $t('inviteRegister.bannerHint') }}
              </div>
            </div>
          </div>
          <div v-else-if="inviteLookupError" class="invite-banner invite-banner--error">
            {{ inviteLookupError }}
          </div>
          <div class="form-header">
            <h2 class="form-title">{{ $t('auth.createAccount') }}</h2>
            <p class="form-subtitle">{{ $t('auth.registerSubtitle') }}</p>
          </div>

          <div class="form-content">
            <t-form ref="registerFormRef" :data="registerData" :rules="registerRules" @submit="handleRegister"
              layout="vertical">
              <t-form-item :label="$t('auth.username')" name="username">
                <t-input v-model="registerData.username" :placeholder="$t('auth.usernamePlaceholder')" size="large"
                  :disabled="loading" />
              </t-form-item>

              <t-form-item :label="$t('auth.email')" name="email">
                <t-input v-model="registerData.email" :placeholder="$t('auth.emailPlaceholder')" type="text"
                  autocomplete="email" size="large" :disabled="loading" />
              </t-form-item>

              <t-form-item :label="$t('auth.password')" name="password">
                <t-input v-model="registerData.password" :placeholder="$t('auth.passwordPlaceholder')" type="password"
                  size="large" :disabled="loading" />
              </t-form-item>

              <t-form-item :label="$t('auth.confirmPassword')" name="confirmPassword">
                <t-input v-model="registerData.confirmPassword" :placeholder="$t('auth.confirmPasswordPlaceholder')"
                  type="password" size="large" :disabled="loading" @enter="handleRegister" />
              </t-form-item>

              <t-button type="submit" theme="primary" size="large" block :loading="loading" class="submit-button">
                {{ loading ? $t('auth.registering') : $t('auth.register') }}
              </t-button>
            </t-form>

            <div class="form-footer">
              <span>{{ $t('auth.haveAccount') }}</span>
              <a href="#" @click.prevent="toggleMode" class="link-button">
                {{ $t('auth.backToLogin') }}
              </a>
            </div>

            <!-- Features list for register -->
            <div class="login-features">
              <div class="feature-item">
                <span class="feature-icon">✓</span>
                <span class="feature-text">{{ $t('platform.independentTenant') }}</span>
              </div>
              <div class="feature-item">
                <span class="feature-icon">✓</span>
                <span class="feature-text">{{ $t('platform.fullApiAccess') }}</span>
              </div>
              <div class="feature-item">
                <span class="feature-icon">✓</span>
                <span class="feature-text">{{ $t('platform.knowledgeBaseManagement') }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, nextTick, onMounted, onBeforeUnmount, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import { useRoleLabel } from '@/composables/useRoleLabel'
import { notifyLoginSuccess } from '@/utils/loginNotify'
import {
  login,
  register,
  getOIDCAuthorizationURL,
  getOIDCConfig,
  autoSetup,
  getAuthConfig,
  userInfoFromApi,
  getInvitationByToken,
  registerByInvite,
  type InviteLookup,
} from '@/api/auth'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'
import { LEGACY_STORAGE_KEYS, STORAGE_KEYS, readStorage, writeStorage } from '@/utils/storageKeys'
import { resetClientSessionForLogin } from '@/stores/sessionLifecycle'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const { t, tm, locale } = useI18n()
const { formatRole, roleIcon } = useRoleLabel()

// Form references
const formRef = ref()
const registerFormRef = ref()

// State management
const loading = ref(false)
const oidcLoading = ref(false)
const isRegisterMode = ref(false)
const showLanguageMenu = ref(false)
const oidcEnabled = ref(false)
const oidcProviderName = ref('')
// registrationEnabled defaults to true so that on first paint the Register
// link is visible; the actual mode is fetched from /auth/config in onMounted.
// In invite_only mode the link/card are hidden.
const registrationEnabled = ref(true)

// invite-link state. When the URL carries ?token=xxx we resolve it to
// the originating tenant + role and switch the form into a "register
// via invitation" mode. The token bypasses the normal invite_only
// gate — possessing it IS the authorisation. Submitting the register
// form with this set hits /auth/register-by-invite (auto-login on
// success) instead of /auth/register.
const inviteToken = ref('')
const inviteLookup = ref<InviteLookup | null>(null)
const inviteLookupError = ref('')
const inviteLookupLoading = ref(false)

// Language options
const languageOptions = [
  { value: 'zh-CN', label: '简体中文', shortLabel: '中文', flag: '🇨🇳' },
  { value: 'en-US', label: 'English', shortLabel: 'EN', flag: '🇺🇸' },
  { value: 'ru-RU', label: 'Русский', shortLabel: 'RU', flag: '🇷🇺' },
  { value: 'ko-KR', label: '한국어', shortLabel: '한국어', flag: '🇰🇷' }
]

const currentLanguage = computed(() => locale.value)
const wantsRegisterMode = computed(() => String(route.query.mode || '').trim().toLowerCase() === 'register')
const oidcLoginText = computed(() => {
  if (oidcProviderName.value) {
    return t('auth.oidcLoginWithProvider', { provider: oidcProviderName.value })
  }
  return t('auth.oidcLogin')
})
const currentLangOption = computed(() => languageOptions.find(l => l.value === currentLanguage.value))

// Login form data
const formData = reactive<{ [key: string]: any }>({
  email: '',
  password: '',
})

// Register form data
const registerData = reactive<{ [key: string]: any }>({
  username: '',
  email: '',
  password: '',
  confirmPassword: ''
})

// Login form validation rules
const formRules = computed(() => ({
  email: [
    { required: true, message: t('auth.emailRequired'), type: 'error' },
    { email: true, message: t('auth.emailInvalid'), type: 'error' }
  ],
  password: [
    { required: true, message: t('auth.passwordRequired'), type: 'error' },
    { min: 8, message: t('auth.passwordMinLength'), type: 'error' },
    { max: 32, message: t('auth.passwordMaxLength'), type: 'error' },
    { pattern: /[a-zA-Z]/, message: t('auth.passwordMustContainLetter'), type: 'error' },
    { pattern: /\d/, message: t('auth.passwordMustContainNumber'), type: 'error' }
  ]
}))

// Register form validation rules
const registerRules = computed(() => ({
  username: [
    { required: true, message: t('auth.usernameRequired'), type: 'error' },
    { min: 2, message: t('auth.usernameMinLength'), type: 'error' },
    { max: 20, message: t('auth.usernameMaxLength'), type: 'error' },
    {
      pattern: /^[a-zA-Z0-9_\u4e00-\u9fa5]+$/,
      message: t('auth.usernameInvalid'),
      type: 'error'
    }
  ],
  email: [
    { required: true, message: t('auth.emailRequired'), type: 'error' },
    { email: true, message: t('auth.emailInvalid'), type: 'error' }
  ],
  password: [
    { required: true, message: t('auth.passwordRequired'), type: 'error' },
    { min: 8, message: t('auth.passwordMinLength'), type: 'error' },
    { max: 32, message: t('auth.passwordMaxLength'), type: 'error' },
    { pattern: /[a-zA-Z]/, message: t('auth.passwordMustContainLetter'), type: 'error' },
    { pattern: /\d/, message: t('auth.passwordMustContainNumber'), type: 'error' }
  ],
  confirmPassword: [
    { required: true, message: t('auth.confirmPasswordRequired'), type: 'error' },
    {
      validator: (val: string) => val === registerData.password,
      message: t('auth.passwordMismatch'),
      type: 'error'
    }
  ]
}))

// Toggle login/register mode
const toggleMode = () => {
  isRegisterMode.value = !isRegisterMode.value

  Object.keys(registerData).forEach(key => {
    (registerData as any)[key] = ''
  })
}

// Toggle language menu
const toggleLanguageMenu = () => {
  showLanguageMenu.value = !showLanguageMenu.value
}

// Select language
const selectLanguage = (lang: string) => {
  locale.value = lang
  localStorage.setItem('locale', lang)
  showLanguageMenu.value = false
  MessagePlugin.success(t('language.languageSaved'))
}

// Close language menu when clicking outside
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  if (!target.closest('.language-switch')) {
    showLanguageMenu.value = false
  }
}

// Add click outside listener
onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})

const persistLoginResponse = async (response: any, options?: { keepLiteMode?: boolean }) => {
  // Backend renamed `tenant` to `active_tenant` and added `memberships`
  // when tenant-level RBAC landed (issue #1303). The two are otherwise
  // identical — `active_tenant` is the tenant whose ID is encoded in the
  // JWT, defaulting to the user's home tenant on a fresh login.
  const activeTenant = response.active_tenant || response.tenant
  if (response.user && activeTenant && response.token) {
    resetClientSessionForLogin({ keepLiteMode: options?.keepLiteMode === true })
    // user.tenant_id must be the user's HOME tenant (the immutable row
    // on the users table); useHomeTenant() and the home-badge logic both
    // assume so. The ACTIVE tenant (which can differ from home when the
    // server honoured a remembered last-active-tenant preference) is
    // expressed separately via setSelectedTenant below.
    const homeTenantIdRaw = response.user.tenant_id ?? activeTenant.id
    authStore.setUser(userInfoFromApi(response.user, homeTenantIdRaw))
    authStore.setToken(response.token)
    if (response.refresh_token) {
      authStore.setRefreshToken(response.refresh_token)
    }
    authStore.setTenant({
      id: String(activeTenant.id) || '',
      name: activeTenant.name || '',
      api_key: activeTenant.api_key || '',
      owner_id: response.user.id || '',
      created_at: activeTenant.created_at || new Date().toISOString(),
      updated_at: activeTenant.updated_at || new Date().toISOString()
    })
    if (Array.isArray(response.memberships)) {
      authStore.setMemberships(response.memberships)
    }
    // If the backend dropped us into a non-home tenant (honoured a
    // remembered "last active tenant" preference), set the override so
    // subsequent requests carry X-Tenant-ID and the UI stays consistent.
    // Otherwise clear any stale override left in localStorage by a
    // previous session for a different account.
    const activeIdNum = Number(activeTenant.id)
    const homeIdNum = Number(homeTenantIdRaw)
    if (Number.isFinite(activeIdNum) && Number.isFinite(homeIdNum) && activeIdNum !== homeIdNum) {
      authStore.setSelectedTenant(activeIdNum, activeTenant.name || null)
    } else {
      authStore.setSelectedTenant(null, null)
    }
  }

  await nextTick()
  router.replace('/platform/knowledge-bases')
}

const getBackendOIDCRedirectURI = () => `${window.location.origin}/api/v1/auth/oidc/callback`

const loadOIDCConfig = async () => {
  try {
    const response = await getOIDCConfig()
    oidcEnabled.value = !!response.success && !!response.enabled
    oidcProviderName.value = response.provider_display_name || ''
  } catch {
    oidcEnabled.value = false
    oidcProviderName.value = ''
  }
}

// loadAuthConfig fetches /auth/config and caches whether self-service
// registration is allowed. Failures fall back to "enabled" so a transient
// network glitch doesn't lock new users out of an open deployment.
const loadAuthConfig = async () => {
  try {
    const response = await getAuthConfig()
    registrationEnabled.value = response.registration_mode !== 'invite_only'
    if (wantsRegisterMode.value && registrationEnabled.value) {
      isRegisterMode.value = true
    }
  } catch {
    registrationEnabled.value = true
    if (wantsRegisterMode.value) {
      isRegisterMode.value = true
    }
  }
}

const handleOIDCLogin = async () => {
  try {
    oidcLoading.value = true
    const response = await getOIDCAuthorizationURL(getBackendOIDCRedirectURI())
    const authorizationURL = response.authorization_url

    if (!response.success || !authorizationURL) {
      MessagePlugin.error(response.message || t('auth.oidcLoginFailed'))
      return
    }

    window.location.href = authorizationURL
  } catch (error: any) {
    console.error('OIDC 登录跳转失败:', error)
    MessagePlugin.error(error.message || t('auth.oidcLoginFailed'))
  } finally {
    oidcLoading.value = false
  }
}

// Handle login
const handleLogin = async () => {
  try {
    const valid = await formRef.value?.validate()
    if (valid !== true) return

    loading.value = true

    const response = await login({
      email: formData.email,
      password: formData.password,
    })

    if (response.success) {
      await persistLoginResponse(response)
      notifyLoginSuccess(response, t, tm, formatRole, roleIcon)
    } else {
      MessagePlugin.error(response.message || t('auth.loginError'))
    }
  } catch (error: any) {
    console.error('登录错误:', error)
    MessagePlugin.error(error.message || t('auth.loginErrorRetry'))
  } finally {
    loading.value = false
  }
}

// Handle registration. Dispatches based on whether the user arrived
// with a share-link token: with token -> register-by-invite (auto-
// login on success); without -> the normal self-service register
// (drops back to the login form for the user to sign in).
const handleRegister = async () => {
  try {
    const valid = await registerFormRef.value?.validate()
    if (valid !== true) return

    loading.value = true

    if (inviteToken.value) {
      const response = await registerByInvite({
        token: inviteToken.value,
        username: registerData.username,
        email: registerData.email,
        password: registerData.password,
      })
      if (!response.success) {
        MessagePlugin.error(response.message || t('auth.registerFailed'))
        return
      }
      MessagePlugin.success(t('auth.registerSuccess'))
      // register-by-invite returns the same shape as login (token +
      // active_tenant + memberships), so reuse the login persistence
      // path — same store writes, same redirect target.
      await persistLoginResponse(response)
      return
    }

    const response = await register({
      username: registerData.username,
      email: registerData.email,
      password: registerData.password
    })

    if (response.success) {
      MessagePlugin.success(t('auth.registerSuccess'))

      // Switch to login mode and fill in email
      isRegisterMode.value = false
      formData.email = registerData.email

      // Clear register form
      Object.keys(registerData).forEach(key => {
        (registerData as any)[key] = ''
      })
    } else {
      MessagePlugin.error(response.message || t('auth.registerFailed'))
    }
  } catch (error: any) {
    console.error('注册错误:', error)
    MessagePlugin.error(error.message || t('auth.registerError'))
  } finally {
    loading.value = false
  }
}

// Check if already logged in; for lite edition, attempt transparent auto-setup
onMounted(async () => {
  // Share-link landing: ?token=xxx switches the form into invite-
  // register mode before any other auto-flow (logged-in redirect /
  // auto-setup / OIDC) gets a chance to redirect. Resolution failure
  // surfaces inline; the user can still log in normally if they
  // already have an account. We check this BEFORE the isLoggedIn
  // redirect so an existing session doesn't bounce the user to
  // /platform (and possibly back to /login if the session is stale),
  // dropping the invite token along the way.
  const tokenFromQuery = String(route.query.token || '').trim()
  if (tokenFromQuery) {
    inviteToken.value = tokenFromQuery
    inviteLookupLoading.value = true
    try {
      const resp = await getInvitationByToken(tokenFromQuery)
      if (resp.success && resp.data) {
        inviteLookup.value = resp.data
        // Token bypasses invite_only — show the register card even
        // when self-service registration is otherwise disabled.
        registrationEnabled.value = true
        isRegisterMode.value = true
      } else {
        inviteLookupError.value = resp.message || t('inviteRegister.invalidBody')
      }
    } catch {
      inviteLookupError.value = t('inviteRegister.invalidBody')
    } finally {
      inviteLookupLoading.value = false
    }
    // Don't run auto-setup when the user came in via an invite link —
    // they're explicitly trying to register, not bootstrap a Lite
    // single-user instance.
    loadOIDCConfig()
    return
  }

  if (authStore.isLoggedIn) {
    router.replace('/platform/knowledge-bases')
    return
  }

  const AUTO_SETUP_FAILED_KEY = STORAGE_KEYS.autoSetupFailed
  if (readStorage(AUTO_SETUP_FAILED_KEY, [LEGACY_STORAGE_KEYS.autoSetupFailed]) !== 'true') {
    try {
      const response = await autoSetup()
      if (response.success) {
        await persistLoginResponse(response, { keepLiteMode: true })
        return
      } else {
        writeStorage(AUTO_SETUP_FAILED_KEY, 'true', [LEGACY_STORAGE_KEYS.autoSetupFailed])
      }
    } catch {
      writeStorage(AUTO_SETUP_FAILED_KEY, 'true', [LEGACY_STORAGE_KEYS.autoSetupFailed])
    }
  }

  await Promise.all([loadOIDCConfig(), loadAuthConfig()])
})
</script>

<style lang="less" scoped>
.login-layout {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(420px, 0.86fr);
  min-height: 100vh;
  overflow: hidden;
  color: var(--lex-public-ink);
  background:
    linear-gradient(118deg, rgba(251, 250, 246, 0.99) 0%, rgba(251, 250, 246, 0.96) 45%, rgba(231, 240, 234, 0.92) 100%),
    linear-gradient(90deg, rgba(15, 107, 92, 0.07), transparent 44%);

  &::before {
    content: '';
    position: absolute;
    inset: 0;
    pointer-events: none;
    background:
      linear-gradient(90deg, rgba(16, 33, 31, 0.045) 1px, transparent 1px),
      linear-gradient(180deg, rgba(16, 33, 31, 0.04) 1px, transparent 1px);
    background-size: 72px 72px;
    mask-image: linear-gradient(90deg, rgba(0, 0, 0, 0.26), rgba(0, 0, 0, 0.08) 48%, transparent 76%);
  }

  &::after {
    content: '';
    position: absolute;
    inset: 0 0 0 auto;
    width: 43%;
    pointer-events: none;
    background: linear-gradient(180deg, rgba(15, 107, 92, 0.1), rgba(183, 121, 31, 0.06));
    clip-path: polygon(24% 0, 100% 0, 100% 100%, 0 100%);
  }
}

.header-logo {
  position: fixed;
  top: 30px;
  left: 48px;
  z-index: 100;
  display: inline-flex;
  align-items: center;
  gap: 10px;
  color: var(--lex-public-ink);
  text-decoration: none;

  .brand-mark {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 34px;
    height: 34px;
    border-radius: 8px;
    color: #ffffff;
    background: var(--lex-public-green);
    box-shadow: 0 10px 24px rgba(15, 107, 92, 0.22);
    font-size: 18px;
    font-weight: 800;
    line-height: 1;
  }

  .brand-name {
    font-size: 22px;
    font-weight: 800;
    line-height: 1;
    letter-spacing: 0;
  }
}

.header-links {
  position: fixed;
  top: 26px;
  right: 28px;
  z-index: 100;
  display: flex;
  align-items: center;
  gap: 10px;
}

.header-link {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 38px;
  padding: 0 14px;
  border: 1px solid rgba(16, 33, 31, 0.1);
  border-radius: 8px;
  color: var(--lex-public-ink);
  background: rgba(255, 255, 255, 0.78);
  backdrop-filter: blur(14px);
  cursor: pointer;
  font-family: var(--app-font-family);
  font-size: 13px;
  font-weight: 650;
  letter-spacing: 0;
  text-decoration: none;
  transition: background 0.18s ease, border-color 0.18s ease, color 0.18s ease;

  svg {
    flex-shrink: 0;
  }

  .link-text {
    line-height: 1;
  }

  &:hover {
    color: var(--lex-public-green);
    background: #ffffff;
    border-color: rgba(15, 107, 92, 0.22);
  }
}

.language-switch {
  position: relative;

  button {
    border: 1px solid rgba(16, 33, 31, 0.1);
    color: var(--lex-public-ink);
    background: rgba(255, 255, 255, 0.78);

    .lang-flag-icon {
      flex-shrink: 0;
      font-size: 16px;
      line-height: 1;
    }

    svg:last-child {
      flex-shrink: 0;
      margin-left: 2px;
    }
  }
}

.language-dropdown {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  z-index: 1000;
  min-width: 160px;
  overflow: hidden;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.97);
  box-shadow: 0 18px 48px rgba(16, 33, 31, 0.14);
}

.language-option {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  color: var(--td-text-color-primary);
  cursor: pointer;
  font-family: var(--app-font-family);
  font-size: 13px;

  .lang-flag {
    flex-shrink: 0;
    font-size: 16px;
  }

  .lang-label {
    flex: 1;
  }

  .check-icon {
    flex-shrink: 0;
    color: var(--td-success-color);
    font-size: 14px;
    font-weight: 700;
  }

  &:hover {
    background: var(--td-bg-color-secondarycontainer);
  }

  &.active {
    color: var(--td-brand-color-active);
    background: var(--td-success-color-light);
  }
}

.showcase-section,
.form-section {
  position: relative;
  z-index: 2;
  box-sizing: border-box;
}

.showcase-section {
  display: flex;
  align-items: center;
  min-width: 0;
  padding: 118px 48px 80px 72px;
}

.showcase-content {
  width: 100%;
  max-width: 650px;
}

.showcase-kicker {
  margin: 0 0 16px;
  color: var(--lex-public-green);
  font-family: var(--app-font-family);
  font-size: 13px;
  font-weight: 760;
  line-height: 1.4;
}

.showcase-title {
  max-width: 560px;
  margin: 0;
  color: var(--lex-public-ink);
  font-size: 64px;
  font-weight: 820;
  line-height: 1.04;
  letter-spacing: 0;
}

.showcase-description {
  max-width: 540px;
  margin: 22px 0 0;
  color: var(--lex-public-muted);
  font-family: var(--app-font-family);
  font-size: 17px;
  line-height: 1.7;
}

.trust-list {
  display: grid;
  gap: 10px;
  max-width: 520px;
  margin-top: 34px;
}

.trust-item {
  display: grid;
  grid-template-columns: 42px minmax(0, 1fr);
  align-items: center;
  gap: 12px;
  min-height: 52px;
  padding: 0 18px;
  border: 1px solid rgba(16, 33, 31, 0.1);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.68);
}

.trust-item span {
  color: var(--lex-public-blue);
  font-size: 12px;
  font-weight: 780;
}

.trust-item strong {
  min-width: 0;
  color: var(--lex-public-ink);
  font-size: 15px;
  font-weight: 720;
  line-height: 1.4;
}

.auth-visual {
  max-width: 560px;
  margin-top: 36px;
  padding: 22px;
  border: 1px solid rgba(15, 107, 92, 0.15);
  border-radius: 8px;
  background: #ffffff;
  box-shadow: 0 24px 70px rgba(16, 33, 31, 0.1);
}

.auth-visual__bar {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--lex-public-muted);
  font-size: 12px;
}

.auth-visual__bar span {
  width: 8px;
  height: 8px;
  border-radius: 999px;
  background: rgba(15, 107, 92, 0.24);
}

.auth-visual__bar strong {
  margin-left: 8px;
  font-weight: 700;
}

.auth-visual__answer {
  margin-top: 18px;
  padding: 18px;
  border-radius: 8px;
  background: #f7faf8;
}

.auth-visual__answer p {
  margin: 0;
  color: var(--lex-public-ink);
  font-size: 16px;
  font-weight: 720;
  line-height: 1.5;
}

.auth-visual__answer div {
  display: grid;
  gap: 9px;
  margin-top: 14px;
}

.auth-visual__answer span {
  min-width: 0;
  padding: 10px 12px;
  border: 1px solid rgba(16, 33, 31, 0.08);
  border-radius: 8px;
  color: var(--lex-public-muted);
  background: #ffffff;
}

.form-section {
  display: flex;
  align-items: center;
  justify-content: center;
  min-width: 0;
  padding: 118px 72px 80px 30px;
}

.form-panel {
  position: relative;
  z-index: 2;
  width: 100%;
  max-width: 480px;
}

.form-card {
  width: 100%;
  box-sizing: border-box;
  padding: 40px;
  border: 1px solid rgba(16, 33, 31, 0.09);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.98);
  box-shadow: 0 28px 80px rgba(16, 33, 31, 0.14);
}

.invite-banner {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 12px 14px;
  margin-bottom: 20px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  color: var(--td-text-color-primary);
  background: var(--td-bg-color-container-hover, rgba(0, 0, 0, 0.03));
}

.invite-banner__icon {
  flex-shrink: 0;
  margin-top: 2px;
  color: var(--td-text-color-secondary);
  font-size: 18px;
}

.invite-banner__text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.invite-banner__title {
  color: var(--td-text-color-primary);
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
}

.invite-banner__hint {
  color: var(--td-text-color-secondary);
  font-size: 12px;
  line-height: 1.5;
}

.invite-banner--error {
  color: var(--td-error-color, #b91c1c);
  border-color: var(--td-error-color-3, rgba(220, 38, 38, 0.2));
  background: var(--td-error-color-1, rgba(220, 38, 38, 0.06));
  font-size: 13px;
}

.form-header {
  margin-bottom: 32px;
  text-align: center;
}

.form-title {
  margin: 0 0 6px;
  color: var(--td-text-color-primary);
  font-family: var(--app-font-family);
  font-size: 24px;
  font-weight: 600;
}

.form-welcome,
.form-subtitle {
  margin: 0;
  color: var(--td-text-color-secondary);
  font-family: var(--app-font-family);
  font-size: 13px;
}

.form-hint {
  margin: 10px 0 0;
  padding: 8px 12px;
  border-radius: 8px;
  color: var(--td-brand-color-active);
  background: var(--td-success-color-light, rgba(7, 192, 95, 0.08));
  font-family: var(--app-font-family);
  font-size: 12.5px;
  line-height: 1.5;
}

.register-cta {
  margin-top: 8px;

  &__divider {
    position: relative;
    margin: 4px 0 14px;
    color: var(--td-text-color-secondary);
    font-family: var(--app-font-family);
    font-size: 13px;
    text-align: center;

    span {
      position: relative;
      z-index: 1;
      padding: 0 12px;
      background: rgba(255, 255, 255, 0.97);
    }

    &::before {
      content: '';
      position: absolute;
      top: 50%;
      right: 0;
      left: 0;
      border-top: 1px solid var(--td-component-stroke);
    }
  }

  &__button {
    height: 46px;
    border-radius: 8px;
    color: var(--td-brand-color);
    border-color: var(--td-brand-color);
    font-size: 15px;
    font-weight: 500;

    &:hover {
      color: var(--td-brand-color-active);
      border-color: var(--td-brand-color-active);
      background: var(--td-success-color-light, rgba(7, 192, 95, 0.08));
    }
  }
}

.form-content {
  :deep(.t-form-item__label) {
    display: block;
    margin-bottom: 8px;
    color: var(--td-text-color-primary);
    font-family: var(--app-font-family);
    font-size: 14px;
    font-weight: 500;
    text-align: left;
  }

  :deep(.t-input) {
    border: 1px solid var(--td-component-stroke);
    border-radius: 8px;
    background: var(--td-bg-color-container);
    transition: border-color 0.2s, box-shadow 0.2s;

    &:focus-within {
      border-color: var(--td-brand-color);
      box-shadow: 0 0 0 3px rgba(7, 192, 95, 0.1);
    }

    &:hover {
      border-color: var(--td-brand-color);
    }

    .t-input__inner {
      border: none !important;
      outline: none !important;
      background: transparent;
      box-shadow: none !important;
      font-family: var(--app-font-family);
      font-size: 15px;

      &:focus {
        border: none !important;
        outline: none !important;
        box-shadow: none !important;
      }
    }

    .t-input__wrap {
      border: none !important;
      box-shadow: none !important;
    }
  }

  :deep(.t-form-item) {
    margin-bottom: 18px;

    &:last-child {
      margin-bottom: 0;
    }
  }

  :deep(.t-form-item__control) {
    width: 100%;
  }
}

.submit-button,
.oidc-button {
  height: 46px;
  border-radius: 8px;
  font-family: var(--app-font-family);
}

.submit-button {
  margin: 20px 0 16px;
  font-size: 16px;
  font-weight: 500;
}

.oidc-divider {
  position: relative;
  margin: 4px 0 6px;
  color: var(--td-text-color-placeholder);
  font-size: 12px;
  text-align: center;

  span {
    position: relative;
    z-index: 1;
    padding: 0 12px;
    background: rgba(255, 255, 255, 0.95);
  }

  &::before {
    content: '';
    position: absolute;
    top: 50%;
    right: 0;
    left: 0;
    border-top: 1px solid var(--td-component-stroke);
  }
}

.oidc-button {
  font-size: 15px;
  font-weight: 500;
}

.form-footer {
  margin-top: 16px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--td-component-stroke);
  color: var(--td-text-color-secondary);
  font-family: var(--app-font-family);
  font-size: 14px;
  text-align: center;

  .link-button {
    margin-left: 4px;
    color: var(--td-brand-color);
    font-weight: 500;
    text-decoration: none;
    transition: color 0.2s;

    &:hover {
      color: var(--td-brand-color-active);
      text-decoration: underline;
    }
  }
}

.login-form-footer {
  padding-bottom: 8px;
  margin-top: 12px;
  border-bottom: none;
}

.login-features {
  margin-top: 20px;
  padding: 0;

  .feature-item {
    display: flex;
    align-items: center;
    margin-bottom: 12px;
    color: var(--td-text-color-secondary);
    font-family: var(--app-font-family);
    font-size: 13px;

    &:last-child {
      margin-bottom: 0;
    }
  }

  .feature-icon {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    width: 20px;
    height: 20px;
    margin-right: 10px;
    border-radius: 999px;
    color: var(--td-brand-color-active);
    background: var(--td-success-color-light);
    font-size: 12px;
    font-weight: 700;
  }

  .feature-text {
    min-width: 0;
    line-height: 1.4;
  }
}

@media (max-width: 1100px) {
  .login-layout {
    grid-template-columns: 1fr;
    overflow: auto;

    &::after {
      display: none;
    }
  }

  .showcase-section {
    padding: 104px 40px 24px;
  }

  .showcase-content {
    max-width: 760px;
  }

  .showcase-title {
    font-size: 48px;
  }

  .auth-visual {
    display: none;
  }

  .form-section {
    justify-content: flex-start;
    padding: 24px 40px 56px;
  }

  .form-panel {
    max-width: 520px;
  }
}

@media (max-width: 768px) {
  .header-logo {
    top: 20px;
    left: 24px;

    .brand-mark {
      width: 30px;
      height: 30px;
      font-size: 16px;
    }

    .brand-name {
      font-size: 18px;
    }
  }

  .header-links {
    top: 16px;
    right: 16px;
    gap: 8px;
  }

  .header-link {
    min-height: 36px;
    padding: 0 11px;
    font-size: 12px;
  }

  .showcase-section {
    padding: 86px 24px 20px;
  }

  .showcase-title {
    font-size: 36px;
  }

  .showcase-description {
    font-size: 15px;
  }

  .trust-list {
    margin-top: 24px;
  }

  .form-section {
    padding: 20px 24px 40px;
  }

  .form-card {
    padding: 32px 24px;
  }

  .form-title {
    font-size: 22px;
  }
}

@media (max-width: 520px) {
  .login-layout {
    min-height: 100dvh;
  }

  .header-logo {
    left: 18px;
  }

  .header-links {
    right: 12px;
    gap: 6px;
  }

  .home-link .link-text {
    display: none;
  }

  .language-switch .link-text {
    display: none;
  }

  .header-link {
    min-width: 36px;
    justify-content: center;
    padding: 0 10px;
  }

  .showcase-section {
    padding: 80px 18px 18px;
  }

  .showcase-title {
    font-size: 31px;
  }

  .trust-item {
    grid-template-columns: 34px minmax(0, 1fr);
    padding: 0 14px;
  }

  .form-section {
    padding: 18px 18px 34px;
  }

  .form-card {
    padding: 28px 20px;
  }

  .form-header {
    margin-bottom: 24px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .header-link,
  .form-content :deep(.t-input),
  .form-footer .link-button {
    transition: none !important;
  }
}
</style>

<style lang="less">
html[theme-mode="dark"] {
  .login-layout {
    color: rgba(255, 255, 255, 0.94);
    background:
      linear-gradient(118deg, rgba(24, 24, 24, 0.98) 0%, rgba(24, 24, 24, 0.94) 50%, rgba(15, 43, 36, 0.9) 100%),
      linear-gradient(90deg, rgba(15, 107, 92, 0.18), transparent 48%);
  }

  .header-logo,
  .showcase-title {
    color: rgba(255, 255, 255, 0.94);
  }

  .showcase-description,
  .trust-item strong,
  .auth-visual__bar,
  .auth-visual__answer span {
    color: rgba(255, 255, 255, 0.72);
  }

  .header-link,
  .language-switch button {
    color: rgba(255, 255, 255, 0.9);
    background: rgba(255, 255, 255, 0.1);
    border-color: rgba(255, 255, 255, 0.15);

    &:hover {
      color: var(--td-brand-color);
      background: rgba(255, 255, 255, 0.16);
    }
  }

  .trust-item,
  .auth-visual,
  .auth-visual__answer,
  .auth-visual__answer span {
    background: rgba(255, 255, 255, 0.08);
    border-color: rgba(255, 255, 255, 0.1);
  }

  .language-dropdown {
    background: rgba(36, 36, 36, 0.97) !important;
    border-color: var(--td-component-stroke) !important;
    box-shadow: 0 18px 48px rgba(0, 0, 0, 0.4) !important;
  }

  .form-card {
    background: rgba(36, 36, 36, 0.97) !important;
    border-color: rgba(255, 255, 255, 0.08) !important;
    box-shadow: 0 28px 80px rgba(0, 0, 0, 0.36) !important;
  }

  .register-cta__divider span,
  .oidc-divider span {
    background: rgba(36, 36, 36, 0.97);
  }

  .form-content .t-input {
    background: var(--td-bg-color-page) !important;
    border-color: rgba(255, 255, 255, 0.1) !important;

    &:hover,
    &:focus-within {
      border-color: var(--td-brand-color) !important;
    }
  }

  .login-features .feature-icon {
    background: rgba(6, 176, 77, 0.15);
  }
}
</style>
