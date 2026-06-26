<template>
  <div class="operations-settings">
    <div class="section-header">
      <h2>{{ content.title }}</h2>
      <p class="section-description">{{ content.description }}</p>
    </div>

    <div class="settings-group">
      <div class="setting-row">
        <div class="setting-info">
          <label>{{ t('operationsSettings.status.title') }}</label>
          <p class="desc">{{ content.statusDesc }}</p>
        </div>
        <div class="setting-control">
          <t-tag :theme="sectionStatus.status === 'ready' ? 'success' : 'warning'" variant="light">
            {{ sectionStatus.status === 'ready'
              ? t('operationsSettings.status.ready')
              : t('operationsSettings.status.systemAdminOnly') }}
          </t-tag>
        </div>
      </div>

      <div class="setting-row">
        <div class="setting-info">
          <label>{{ content.primaryLabel }}</label>
          <p class="desc">{{ content.primaryDesc }}</p>
        </div>
        <div class="setting-control">
          <t-button
            v-if="sectionKey === 'enterprise-permissions'"
            theme="primary"
            variant="outline"
            size="small"
            @click="openMembers"
          >
            <template #icon><t-icon name="usergroup" /></template>
            {{ t('operationsSettings.actions.openMembers') }}
          </t-button>
          <t-button
            v-else-if="sectionStatus.status === 'ready'"
            theme="primary"
            variant="outline"
            size="small"
            @click="openLexOps"
          >
            <template #icon><t-icon name="dashboard" /></template>
            {{ t('operationsSettings.actions.openLexOps') }}
          </t-button>
          <span v-else class="locked-copy">
            <t-icon name="lock-on" />
            {{ t('operationsSettings.status.systemAdminHint') }}
          </span>
        </div>
      </div>

      <div class="setting-row">
        <div class="setting-info">
          <label>{{ t('operationsSettings.scope.title') }}</label>
          <p class="desc">{{ t('operationsSettings.scope.description') }}</p>
        </div>
        <div class="setting-control">
          <span class="info-value">{{ content.scope }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import {
  getOperationsSettingsSections,
  type OperationsSettingsSection,
} from '@/views/operations-overview/operationsOverviewViewModel'

const props = defineProps<{
  sectionKey: OperationsSettingsSection['key']
}>()

const router = useRouter()
const { t } = useI18n()
const authStore = useAuthStore()
const uiStore = useUIStore()

const sectionStatus = computed(() => {
  return getOperationsSettingsSections({
    currentTenantRole: authStore.currentTenantRole,
    isSystemAdmin: authStore.isSystemAdmin,
    canAccessAllTenants: authStore.canAccessAllTenants,
  }).find((item) => item.key === props.sectionKey) || {
    key: props.sectionKey,
    status: 'locked',
    requiresSystemAdmin: true,
  }
})

const content = computed(() => ({
  title: t(`operationsSettings.sections.${props.sectionKey}.title`),
  description: t(`operationsSettings.sections.${props.sectionKey}.description`),
  statusDesc: t(`operationsSettings.sections.${props.sectionKey}.statusDesc`),
  primaryLabel: t(`operationsSettings.sections.${props.sectionKey}.primaryLabel`),
  primaryDesc: t(`operationsSettings.sections.${props.sectionKey}.primaryDesc`),
  scope: t(`operationsSettings.sections.${props.sectionKey}.scope`),
}))

function openMembers() {
  window.dispatchEvent(new CustomEvent('settings-nav', { detail: { section: 'members' } }))
  router.replace({ path: '/platform/settings', query: { section: 'members' } })
}

function openLexOps() {
  uiStore.closeSettings()
  router.push('/platform/lex-ops')
}
</script>

<style scoped>
.operations-settings {
  color: var(--td-text-color-primary);
}

.section-header {
  margin-bottom: 20px;
}

.section-header h2 {
  margin: 0 0 8px;
  color: var(--td-text-color-primary);
  font-size: 20px;
  font-weight: 600;
  line-height: 28px;
}

.section-description {
  margin: 0;
  color: var(--td-text-color-secondary);
  font-size: 14px;
  line-height: 22px;
}

.locked-copy {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--td-text-color-placeholder);
  font-size: 13px;
  line-height: 20px;
}

.info-value {
  color: var(--td-text-color-secondary);
  font-size: 13px;
  line-height: 20px;
  text-align: right;
}
</style>
