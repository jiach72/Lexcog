<template>
  <div class="operations-page">
    <div class="operations-shell">
      <header class="operations-header">
        <div>
          <h1>{{ t('operationsOverview.title') }}</h1>
          <p>{{ t('operationsOverview.subtitle') }}</p>
        </div>
        <div class="role-chip">
          <t-icon :name="authStore.isSystemAdmin ? 'secured' : 'usergroup'" />
          <span>{{ roleLabel }}</span>
        </div>
      </header>

      <section class="status-strip" aria-label="Operations status">
        <div v-for="item in statusItems" :key="item.key" class="status-item">
          <span class="status-label">{{ item.label }}</span>
          <strong>{{ item.value }}</strong>
        </div>
      </section>

      <section class="capability-section">
        <div class="section-heading">
          <h2>{{ t('operationsOverview.sections.capabilities') }}</h2>
          <p>{{ t('operationsOverview.sections.capabilitiesDesc') }}</p>
        </div>

        <div class="capability-list">
          <article
            v-for="item in capabilityRows"
            :key="item.key"
            class="capability-row"
            :class="{ 'is-locked': item.status === 'locked' }"
          >
            <div class="capability-icon">
              <t-icon :name="item.icon" />
            </div>
            <div class="capability-main">
              <div class="capability-title-row">
                <h3>{{ item.title }}</h3>
                <t-tag
                  size="small"
                  :theme="item.status === 'ready' ? 'success' : 'warning'"
                  variant="light"
                >
                  {{ item.statusLabel }}
                </t-tag>
              </div>
              <p>{{ item.description }}</p>
            </div>
            <div class="capability-action">
              <t-button
                v-if="item.status === 'ready'"
                size="small"
                theme="primary"
                variant="outline"
                @click="runAction(item)"
              >
                <template #icon><t-icon name="arrow-right" /></template>
                {{ item.actionLabel }}
              </t-button>
              <span v-else class="locked-note">
                <t-icon name="lock-on" />
                {{ t('operationsOverview.requiresSystemAdmin') }}
              </span>
            </div>
          </article>
        </div>
      </section>

      <section class="connector-section">
        <div class="section-heading">
          <h2>{{ t('operationsOverview.sections.connectors') }}</h2>
          <p>{{ t('operationsOverview.sections.connectorsDesc') }}</p>
        </div>
        <div class="connector-actions">
          <button type="button" class="connector-action" @click="openKnowledgeBases">
            <t-icon name="internet" />
            <span>{{ t('operationsOverview.connectorActions.web') }}</span>
          </button>
          <button type="button" class="connector-action" @click="openKnowledgeBases">
            <t-icon name="folder-open" />
            <span>{{ t('operationsOverview.connectorActions.file') }}</span>
          </button>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useUIStore } from '@/stores/ui'
import {
  getOperationsOverviewCapabilities,
  type OperationsCapability,
} from './operationsOverviewViewModel'

const router = useRouter()
const { t } = useI18n()
const authStore = useAuthStore()
const uiStore = useUIStore()

const capabilities = computed(() => getOperationsOverviewCapabilities({
  currentTenantRole: authStore.currentTenantRole,
  isSystemAdmin: authStore.isSystemAdmin,
  canAccessAllTenants: authStore.canAccessAllTenants,
}))

const statusItems = computed(() => [
  {
    key: 'ready',
    label: t('operationsOverview.status.ready'),
    value: capabilities.value.filter((item) => item.status === 'ready').length,
  },
  {
    key: 'locked',
    label: t('operationsOverview.status.locked'),
    value: capabilities.value.filter((item) => item.status === 'locked').length,
  },
  {
    key: 'role',
    label: t('operationsOverview.status.currentRole'),
    value: roleLabel.value,
  },
])

const roleLabel = computed(() => {
  if (authStore.isSystemAdmin) return t('operationsOverview.roles.systemAdmin')
  if (authStore.canAccessAllTenants) return t('operationsOverview.roles.crossTenantAdmin')
  return t(`tenantMember.role.${authStore.currentTenantRole || 'viewer'}`)
})

const iconByKey: Record<OperationsCapability['key'], string> = {
  knowledgeOps: 'dashboard',
  connectors: 'cloud-download',
  enterprisePermissions: 'usergroup',
  commercialAudit: 'history',
  scenarioTemplates: 'layers',
}

const capabilityRows = computed(() => capabilities.value.map((item) => ({
  ...item,
  icon: iconByKey[item.key],
  title: t(`operationsOverview.capabilities.${item.key}.title`),
  description: t(`operationsOverview.capabilities.${item.key}.desc`),
  statusLabel: item.status === 'ready'
    ? t('operationsOverview.statusLabel.ready')
    : t('operationsOverview.statusLabel.locked'),
  actionLabel: item.key === 'connectors'
    ? t('operationsOverview.actions.openKnowledgeBase')
    : item.route
      ? t('operationsOverview.actions.openConsole')
      : t('operationsOverview.actions.openSettings'),
})))

function openKnowledgeBases() {
  const currentKbId = authStore.currentKnowledgeBase?.id
  if (currentKbId) {
    uiStore.openKBSettings(String(currentKbId), 'datasource')
    router.push(`/platform/knowledge-bases/${currentKbId}`)
    return
  }
  MessagePlugin.info(t('operationsOverview.openKnowledgeBaseHint'))
  router.push('/platform/knowledge-bases')
}

function runAction(item: OperationsCapability) {
  if (item.route) {
    router.push(item.route)
    return
  }
  if (item.settingsSection) {
    if (item.settingsSection === 'datasource') {
      openKnowledgeBases()
      return
    }
    uiStore.openSettings(item.settingsSection)
    router.push({ path: '/platform/settings', query: { section: item.settingsSection } })
  }
}
</script>

<style scoped>
.operations-page {
  flex: 1;
  min-height: 0;
  overflow: auto;
  background: var(--td-bg-color-container);
}

.operations-shell {
  width: min(1120px, calc(100% - 56px));
  margin: 0 auto;
  padding: 32px 0 48px;
}

.operations-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24px;
  padding-bottom: 20px;
  border-bottom: 1px solid var(--td-border-level-1-color);
}

.operations-header h1 {
  margin: 0 0 8px;
  color: var(--td-text-color-primary);
  font-size: 24px;
  font-weight: 650;
  line-height: 32px;
  letter-spacing: 0;
}

.operations-header p {
  max-width: 680px;
  margin: 0;
  color: var(--td-text-color-secondary);
  font-size: 14px;
  line-height: 22px;
}

.role-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 32px;
  padding: 0 11px;
  border: 1px solid var(--td-border-level-2-color);
  border-radius: 6px;
  color: var(--td-text-color-secondary);
  font-size: 13px;
  white-space: nowrap;
}

.status-strip {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  border: 1px solid var(--td-border-level-1-color);
  border-radius: 8px;
  margin: 20px 0 28px;
  overflow: hidden;
}

.status-item {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 16px 18px;
  border-right: 1px solid var(--td-border-level-1-color);
}

.status-item:last-child {
  border-right: 0;
}

.status-label {
  color: var(--td-text-color-placeholder);
  font-size: 12px;
  line-height: 18px;
}

.status-item strong {
  color: var(--td-text-color-primary);
  font-size: 20px;
  font-weight: 650;
  line-height: 26px;
}

.capability-section,
.connector-section {
  margin-top: 28px;
}

.section-heading {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 24px;
  margin-bottom: 12px;
}

.section-heading h2 {
  margin: 0;
  color: var(--td-text-color-primary);
  font-size: 16px;
  font-weight: 650;
  line-height: 24px;
}

.section-heading p {
  max-width: 620px;
  margin: 0;
  color: var(--td-text-color-placeholder);
  font-size: 13px;
  line-height: 20px;
  text-align: right;
}

.capability-list {
  display: flex;
  flex-direction: column;
  border: 1px solid var(--td-border-level-1-color);
  border-radius: 8px;
  overflow: hidden;
}

.capability-row {
  display: grid;
  grid-template-columns: 40px minmax(0, 1fr) auto;
  gap: 16px;
  align-items: center;
  min-height: 96px;
  padding: 16px 18px;
  border-bottom: 1px solid var(--td-border-level-1-color);
  transition: background 0.15s ease;
}

.capability-row:last-child {
  border-bottom: 0;
}

.capability-row:hover {
  background: var(--td-bg-color-container-hover);
}

.capability-row.is-locked {
  background: var(--td-bg-color-secondarycontainer);
}

.capability-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 8px;
  background: var(--td-brand-color-light);
  color: var(--td-brand-color);
  font-size: 20px;
}

.capability-row.is-locked .capability-icon {
  background: var(--td-bg-color-component);
  color: var(--td-text-color-placeholder);
}

.capability-title-row {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.capability-title-row h3 {
  margin: 0;
  color: var(--td-text-color-primary);
  font-size: 15px;
  font-weight: 650;
  line-height: 22px;
}

.capability-main p {
  margin: 5px 0 0;
  color: var(--td-text-color-secondary);
  font-size: 13px;
  line-height: 20px;
}

.capability-action {
  display: flex;
  justify-content: flex-end;
  min-width: 168px;
}

.locked-note {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--td-text-color-placeholder);
  font-size: 13px;
  line-height: 20px;
  white-space: nowrap;
}

.connector-actions {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.connector-action {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 58px;
  padding: 0 16px;
  border: 1px solid var(--td-border-level-1-color);
  border-radius: 8px;
  background: var(--td-bg-color-container);
  color: var(--td-text-color-primary);
  font: inherit;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: border-color 0.15s ease, background 0.15s ease, color 0.15s ease;
}

.connector-action:hover {
  border-color: var(--td-brand-color);
  background: var(--td-brand-color-light);
  color: var(--td-brand-color);
}

.connector-action :deep(.t-icon) {
  font-size: 20px;
}

@media (max-width: 760px) {
  .operations-shell {
    width: calc(100% - 28px);
    padding-top: 20px;
  }

  .operations-header,
  .section-heading {
    display: block;
  }

  .role-chip {
    margin-top: 14px;
  }

  .section-heading p {
    margin-top: 4px;
    text-align: left;
  }

  .status-strip,
  .connector-actions {
    grid-template-columns: 1fr;
  }

  .status-item {
    border-right: 0;
    border-bottom: 1px solid var(--td-border-level-1-color);
  }

  .status-item:last-child {
    border-bottom: 0;
  }

  .capability-row {
    grid-template-columns: 40px minmax(0, 1fr);
  }

  .capability-action {
    grid-column: 1 / -1;
    justify-content: flex-start;
    min-width: 0;
  }
}
</style>
