<template>
  <section class="ops-cockpit">
    <div class="cockpit-hero">
      <div class="cockpit-title">
        <span class="cockpit-kicker">运营驾驶舱</span>
        <h2>知识运营概览</h2>
        <p>按统计周期监控问答、引用、解析、反馈与连接器健康。</p>
      </div>
      <div class="cockpit-controls">
        <t-input-number
          v-if="isPlatformOps"
          v-model="dashboardTenantId"
          theme="normal"
          :min="0"
          :step="1"
          placeholder="租户 ID"
          class="tenant-input"
        />
        <t-input v-model="period" class="period-input" placeholder="YYYY-MM" @enter="requestRefresh" />
        <t-button theme="primary" :loading="opsDashboardLoading" @click="requestRefresh">
          <template #icon><t-icon name="search" /></template>
          查询
        </t-button>
      </div>
    </div>

    <div class="summary-band">
      <div v-for="item in summaryItems" :key="item.key" class="summary-cell" :class="`summary-cell--${item.tone}`">
        <span class="summary-label">{{ item.label }}</span>
        <strong>{{ item.value }}</strong>
        <span class="summary-note">{{ item.note }}</span>
      </div>
    </div>

    <div class="command-grid">
      <section class="risk-command">
        <div class="panel-head">
          <div>
            <h3>风险指挥区</h3>
            <p>优先处理会影响答案可信度和数据同步的问题。</p>
          </div>
          <span class="health-badge" :class="`health-badge--${overallRiskTone}`">{{ overallRiskLabel }}</span>
        </div>
        <div class="risk-list">
          <button
            v-for="item in riskItems"
            :key="item.key"
            type="button"
            class="risk-row"
            :class="`risk-row--${item.tone}`"
            @click="emit('navigate', item.tab)"
          >
            <span class="risk-marker" />
            <span class="risk-main">
              <span class="risk-title">{{ item.label }}</span>
              <span class="risk-note">{{ item.note }}</span>
            </span>
            <strong>{{ item.value }}</strong>
            <t-icon name="chevron-right" />
          </button>
        </div>
      </section>

      <section class="action-command">
        <div class="panel-head">
          <div>
            <h3>行动入口</h3>
            <p>从看板直接进入对应运营动作。</p>
          </div>
        </div>
        <div class="action-grid">
          <button v-for="item in actionItems" :key="item.key" type="button" class="action-tile" @click="emit('navigate', item.tab)">
            <span class="action-icon"><t-icon :name="item.icon" /></span>
            <span>
              <strong>{{ item.label }}</strong>
              <small>{{ item.note }}</small>
            </span>
          </button>
        </div>
      </section>
    </div>

    <div class="insight-grid">
      <section class="insight-panel insight-panel--wide">
        <div class="panel-head">
          <div>
            <h3>问题趋势</h3>
            <p>{{ opsDashboard?.period || usagePeriod }}</p>
          </div>
          <strong>{{ formatNumber(opsSummary.question_count) }}</strong>
        </div>
        <div v-if="opsDashboard?.question_trends?.length" class="trend-list">
          <div v-for="row in opsDashboard.question_trends" :key="row.period" class="trend-row">
            <span class="mono">{{ row.period }}</span>
            <div class="trend-bars">
              <div class="trend-track">
                <span class="trend-fill" :style="{ width: trendWidth(row.question_count) }" />
              </div>
              <span>{{ formatNumber(row.question_count) }}</span>
              <span class="trend-no-answer">{{ formatNumber(row.no_answer_count) }} 无答案</span>
            </div>
          </div>
        </div>
        <t-empty v-else class="small-empty" description="暂无问题趋势" />
      </section>

      <section class="insight-panel">
        <div class="panel-head">
          <div>
            <h3>热门引用文档</h3>
            <p>Top {{ OPS_DASHBOARD_LIMIT }}</p>
          </div>
        </div>
        <div v-if="opsDashboard?.hot_documents?.length" class="rank-list">
          <div v-for="doc in opsDashboard.hot_documents" :key="doc.knowledge_id" class="rank-row">
            <div>
              <span class="rank-title">{{ doc.title || doc.knowledge_id }}</span>
              <span class="rank-meta">KB {{ doc.knowledge_base_id || '-' }}</span>
            </div>
            <strong>{{ formatNumber(doc.view_count) }}</strong>
          </div>
        </div>
        <t-empty v-else class="small-empty" description="暂无引用热文档" />
      </section>

      <section class="insight-panel">
        <div class="panel-head">
          <div>
            <h3>反馈问题</h3>
            <p>{{ formatNumber(opsSummary.unhelpful_feedback_count) }} 条需改进</p>
          </div>
        </div>
        <div v-if="opsDashboard?.feedback_issues?.length" class="rank-list">
          <div v-for="item in opsDashboard.feedback_issues" :key="`${item.reason}-${item.rating}`" class="rank-row">
            <div>
              <span class="rank-title">{{ item.reason || 'unspecified' }}</span>
              <span class="rank-meta">{{ answerFeedbackRatingLabel(item.rating) }}</span>
            </div>
            <strong>{{ formatNumber(item.count) }}</strong>
          </div>
        </div>
        <t-empty v-else class="small-empty" description="暂无负向反馈聚合" />
      </section>

      <section class="insight-panel">
        <div class="panel-head">
          <div>
            <h3>连接器状态</h3>
            <p>{{ formatNumber(opsSummary.connector_count) }} 个数据源</p>
          </div>
        </div>
        <div v-if="opsDashboard?.connector_metrics?.length" class="connector-list">
          <div v-for="item in opsDashboard.connector_metrics" :key="item.status" class="connector-row">
            <span>{{ connectorStatusLabel(item.status) }}</span>
            <t-progress
              :percentage="ratioPercent(item.count, opsSummary.connector_count)"
              :status="connectorProgressStatus(item.status)"
              :label="false"
              size="small"
            />
            <strong>{{ formatNumber(item.count) }}</strong>
          </div>
        </div>
        <t-empty v-else class="small-empty" description="暂无连接器状态" />
      </section>
    </div>

    <div class="ops-dashboard-foot">
      <span>范围：{{ formatLexOpsDateTime(opsDashboard?.started_at || '') }} - {{ formatLexOpsDateTime(opsDashboard?.ended_at || '') }}</span>
      <span>生成：{{ formatLexOpsDateTime(opsDashboard?.generated_at || '') }}</span>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { LexOpsDashboard, LexOpsDashboardSummary } from '@/api/lex-commercial'
import type { LexOpsTab } from './useLexOpsWorkspace'
import {
  answerFeedbackRatingLabel,
  connectorStatusLabel,
  formatLexOpsDateTime,
  formatPercent,
  formatNumber,
  ratioPercent,
} from './lexCommercialViewModel'

const OPS_DASHBOARD_LIMIT = 5

type Tone = 'good' | 'watch' | 'risk'

interface Props {
  isPlatformOps: boolean
  opsDashboardLoading: boolean
  opsDashboardTenantId: number | null
  usagePeriod: string
  opsDashboard: LexOpsDashboard | null
}

const props = defineProps<Props>()

const emit = defineEmits<{
  'update:opsDashboardTenantId': [value: number | null]
  'update:usagePeriod': [value: string]
  refresh: []
  navigate: [tab: LexOpsTab]
}>()

const dashboardTenantId = computed({
  get: () => props.opsDashboardTenantId,
  set: (value: number | null) => emit('update:opsDashboardTenantId', value ?? null),
})

const period = computed({
  get: () => props.usagePeriod,
  set: (value: string) => emit('update:usagePeriod', value),
})

const opsSummary = computed<LexOpsDashboardSummary>(() => props.opsDashboard?.summary || emptyOpsSummary)
const maxQuestionTrendCount = computed(() => {
  const rows = props.opsDashboard?.question_trends || []
  return rows.reduce((max, row) => Math.max(max, row.question_count), 0)
})

const emptyOpsSummary: LexOpsDashboardSummary = {
  tenant_count: 0,
  active_subscription_count: 0,
  question_count: 0,
  no_answer_count: 0,
  no_answer_rate: 0,
  answer_feedback_count: 0,
  unhelpful_feedback_count: 0,
  citation_completeness_rate: 0,
  knowledge_count: 0,
  parse_failed_count: 0,
  parse_failure_rate: 0,
  connector_count: 0,
  connector_failed_count: 0,
  connector_running_count: 0,
  enabled_agent_template_count: 0,
}

const summaryItems = computed(() => [
  {
    key: 'tenants',
    label: '租户总数',
    value: formatNumber(opsSummary.value.tenant_count),
    note: `${formatNumber(opsSummary.value.active_subscription_count)} 个活跃订阅`,
    tone: 'good' as Tone,
  },
  {
    key: 'questions',
    label: '问答量',
    value: formatNumber(opsSummary.value.question_count),
    note: `无答案 ${formatPercent(opsSummary.value.no_answer_rate)}`,
    tone: riskTone(opsSummary.value.no_answer_rate, 0.03, 0.08),
  },
  {
    key: 'citations',
    label: '引用完整率',
    value: formatPercent(opsSummary.value.citation_completeness_rate),
    note: `${formatNumber(opsSummary.value.no_answer_count)} 条待补依据`,
    tone: riskTone(1 - opsSummary.value.citation_completeness_rate, 0.05, 0.12),
  },
  {
    key: 'templates',
    label: '场景模板',
    value: formatNumber(opsSummary.value.enabled_agent_template_count),
    note: '已启用模板',
    tone: opsSummary.value.enabled_agent_template_count > 0 ? 'good' as Tone : 'watch' as Tone,
  },
])

const riskItems = computed(() => [
  {
    key: 'no-answer',
    label: '无答案率',
    value: formatPercent(opsSummary.value.no_answer_rate),
    note: `${formatNumber(opsSummary.value.no_answer_count)} 条问题需要补齐依据`,
    tone: riskTone(opsSummary.value.no_answer_rate, 0.03, 0.08),
    tab: 'feedback' as LexOpsTab,
  },
  {
    key: 'parse',
    label: '解析失败',
    value: formatPercent(opsSummary.value.parse_failure_rate),
    note: `${formatNumber(opsSummary.value.parse_failed_count)} / ${formatNumber(opsSummary.value.knowledge_count)} 文档`,
    tone: riskTone(opsSummary.value.parse_failure_rate, 0.02, 0.08),
    tab: 'audit' as LexOpsTab,
  },
  {
    key: 'connector',
    label: '连接器异常',
    value: formatNumber(opsSummary.value.connector_failed_count),
    note: `${formatNumber(opsSummary.value.connector_running_count)} 个同步中`,
    tone: opsSummary.value.connector_failed_count > 0 ? 'risk' as Tone : opsSummary.value.connector_running_count > 0 ? 'watch' as Tone : 'good' as Tone,
    tab: 'audit' as LexOpsTab,
  },
  {
    key: 'feedback',
    label: '负向反馈',
    value: formatNumber(opsSummary.value.unhelpful_feedback_count),
    note: `${formatNumber(opsSummary.value.answer_feedback_count)} 条反馈样本`,
    tone: opsSummary.value.unhelpful_feedback_count > 0 ? 'watch' as Tone : 'good' as Tone,
    tab: 'feedback' as LexOpsTab,
  },
])

const actionItems = computed(() => [
  { key: 'workspace', label: '租户运营', note: '套餐、线索、用量', icon: 'dashboard', tab: 'workspace' as LexOpsTab },
  { key: 'usage', label: '用量核查', note: '额度与重算', icon: 'chart-bubble', tab: 'usage' as LexOpsTab },
  { key: 'permissions', label: '权限治理', note: '部门、项目、策略', icon: 'secured', tab: 'permissions' as LexOpsTab },
  { key: 'templates', label: '模板启用', note: '场景助手覆盖', icon: 'layers', tab: 'templates' as LexOpsTab },
])

const overallRiskTone = computed<Tone>(() => {
  if (riskItems.value.some((item) => item.tone === 'risk')) return 'risk'
  if (riskItems.value.some((item) => item.tone === 'watch')) return 'watch'
  return 'good'
})

const overallRiskLabel = computed(() => {
  if (overallRiskTone.value === 'risk') return '需要处理'
  if (overallRiskTone.value === 'watch') return '持续观察'
  return '运行稳定'
})

function requestRefresh() {
  emit('refresh')
}

function riskTone(value: number, watchAt: number, riskAt: number): Tone {
  if (!Number.isFinite(value) || value <= 0) return 'good'
  if (value >= riskAt) return 'risk'
  if (value >= watchAt) return 'watch'
  return 'good'
}

function trendWidth(count: number): string {
  const max = maxQuestionTrendCount.value
  if (!Number.isFinite(count) || count <= 0 || max <= 0) return '0%'
  return `${Math.max(6, ratioPercent(count, max))}%`
}

function connectorProgressStatus(status: string): 'success' | 'warning' | 'error' | 'active' {
  if (status === 'error' || status === 'failed') return 'error'
  if (status === 'syncing' || status === 'running') return 'active'
  if (status === 'paused' || status === 'partial') return 'warning'
  return 'success'
}
</script>

<style scoped lang="less">
.ops-cockpit {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.cockpit-hero {
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 18px;
  padding: 22px;
  border: 1px solid color-mix(in srgb, var(--td-brand-color) 22%, var(--td-component-stroke));
  border-radius: 8px;
  background:
    linear-gradient(135deg, color-mix(in srgb, var(--td-brand-color) 9%, transparent), transparent 46%),
    linear-gradient(180deg, var(--td-bg-color-container), var(--td-bg-color-secondarycontainer));
  box-shadow: 0 18px 48px rgb(15 23 42 / 0.06);
}

.cockpit-hero::after {
  content: "";
  position: absolute;
  right: 24px;
  bottom: 0;
  width: 280px;
  height: 1px;
  background: linear-gradient(90deg, transparent, var(--td-brand-color), transparent);
  opacity: 0.48;
}

.cockpit-title {
  position: relative;
  min-width: 0;

  h2 {
    margin: 4px 0 6px;
    font-size: 25px;
    line-height: 1.2;
    font-weight: 700;
    color: var(--td-text-color-primary);
  }

  p {
    margin: 0;
    color: var(--td-text-color-secondary);
    font-size: 13px;
    line-height: 1.6;
  }
}

.cockpit-kicker {
  color: var(--td-brand-color);
  font-size: 12px;
  font-weight: 700;
}

.cockpit-controls {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  flex-wrap: wrap;

  .tenant-input {
    width: 122px;
  }

  .period-input {
    width: 108px;
  }
}

.summary-band {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  overflow: hidden;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);
}

.summary-cell {
  min-width: 0;
  padding: 16px 18px;
  border-right: 1px solid var(--td-component-stroke);
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.summary-cell:last-child {
  border-right: 0;
}

.summary-cell strong {
  color: var(--td-text-color-primary);
  font-size: 25px;
  line-height: 1.15;
  font-weight: 750;
  font-variant-numeric: tabular-nums;
}

.summary-label,
.summary-note {
  font-size: 12px;
  line-height: 1.4;
}

.summary-label {
  color: var(--td-text-color-placeholder);
  font-weight: 650;
}

.summary-note {
  color: var(--td-text-color-secondary);
}

.summary-cell--risk strong {
  color: var(--td-error-color);
}

.summary-cell--watch strong {
  color: var(--td-warning-color);
}

.command-grid,
.insight-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.25fr) minmax(320px, 0.75fr);
  gap: 14px;
}

.insight-grid {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.risk-command,
.action-command,
.insight-panel {
  min-width: 0;
  padding: 16px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);
}

.risk-command {
  background:
    linear-gradient(180deg, color-mix(in srgb, var(--td-brand-color) 4%, transparent), transparent 52%),
    var(--td-bg-color-container);
}

.panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 13px;

  h3 {
    margin: 0;
    font-size: 15px;
    line-height: 1.35;
    font-weight: 700;
  }

  p {
    margin: 3px 0 0;
    color: var(--td-text-color-secondary);
    font-size: 12px;
    line-height: 1.45;
  }

  strong {
    font-size: 20px;
    font-variant-numeric: tabular-nums;
  }
}

.health-badge {
  flex: none;
  padding: 3px 8px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 650;
}

.health-badge--good {
  background: var(--td-success-color-1);
  color: var(--td-success-color-7);
}

.health-badge--watch {
  background: var(--td-warning-color-1);
  color: var(--td-warning-color-7);
}

.health-badge--risk {
  background: var(--td-error-color-1);
  color: var(--td-error-color-7);
}

.risk-list {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.risk-row {
  width: 100%;
  min-width: 0;
  min-height: 74px;
  display: grid;
  grid-template-columns: 4px minmax(0, 1fr) auto 16px;
  align-items: center;
  gap: 10px;
  padding: 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.16s ease, background 0.16s ease, transform 0.16s ease;
}

.risk-row:hover {
  border-color: color-mix(in srgb, var(--td-brand-color) 38%, var(--td-component-stroke));
  background: var(--td-bg-color-container-hover);
  transform: translateY(-1px);
}

.risk-marker {
  width: 4px;
  height: 42px;
  border-radius: 999px;
  background: var(--td-success-color);
}

.risk-row--watch .risk-marker {
  background: var(--td-warning-color);
}

.risk-row--risk .risk-marker {
  background: var(--td-error-color);
}

.risk-main {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.risk-title {
  color: var(--td-text-color-primary);
  font-size: 13px;
  font-weight: 650;
}

.risk-note {
  overflow: hidden;
  color: var(--td-text-color-secondary);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.risk-row strong {
  color: var(--td-text-color-primary);
  font-size: 18px;
  font-variant-numeric: tabular-nums;
}

.action-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.action-tile {
  min-width: 0;
  min-height: 76px;
  display: grid;
  grid-template-columns: 34px minmax(0, 1fr);
  gap: 10px;
  align-items: center;
  padding: 12px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.16s ease, background 0.16s ease;
}

.action-tile:hover {
  border-color: color-mix(in srgb, var(--td-brand-color) 42%, var(--td-component-stroke));
  background: var(--td-brand-color-light);
}

.action-icon {
  width: 34px;
  height: 34px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  background: var(--td-bg-color-container);
  color: var(--td-brand-color);
  font-size: 18px;
}

.action-tile strong,
.action-tile small {
  display: block;
  min-width: 0;
}

.action-tile strong {
  color: var(--td-text-color-primary);
  font-size: 13px;
}

.action-tile small {
  margin-top: 3px;
  color: var(--td-text-color-secondary);
  font-size: 12px;
}

.trend-list,
.rank-list,
.connector-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.trend-row {
  display: grid;
  grid-template-columns: 82px minmax(0, 1fr);
  gap: 10px;
  align-items: center;
  font-size: 12px;
}

.trend-bars {
  min-width: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 7px;
  align-items: center;
}

.trend-track {
  height: 8px;
  border-radius: 999px;
  background: var(--td-bg-color-secondarycontainer);
  overflow: hidden;
}

.trend-fill {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, var(--td-brand-color), color-mix(in srgb, var(--td-brand-color) 58%, #0f172a));
}

.trend-no-answer {
  grid-column: 1 / -1;
  color: var(--td-text-color-secondary);
}

.rank-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  padding-bottom: 9px;
  border-bottom: 1px solid var(--td-component-stroke);
  font-size: 12px;
}

.rank-row:last-child {
  padding-bottom: 0;
  border-bottom: 0;
}

.rank-row strong {
  font-variant-numeric: tabular-nums;
}

.rank-title {
  display: block;
  max-width: 260px;
  overflow: hidden;
  color: var(--td-text-color-primary);
  font-weight: 650;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rank-meta {
  display: block;
  margin-top: 3px;
  color: var(--td-text-color-secondary);
}

.connector-row {
  display: grid;
  grid-template-columns: 58px minmax(0, 1fr) 34px;
  align-items: center;
  gap: 8px;
  font-size: 12px;
}

.connector-row strong {
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.ops-dashboard-foot {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  color: var(--td-text-color-placeholder);
  font-size: 12px;
}

.mono {
  font-family: var(--td-font-family-mono, ui-monospace, SFMono-Regular, Menlo, Consolas, monospace);
  font-size: 12px;
}

.small-empty {
  padding: 18px 0;
}

@media (max-width: 1180px) {
  .command-grid,
  .insight-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 760px) {
  .cockpit-hero,
  .panel-head {
    flex-direction: column;
  }

  .cockpit-controls,
  .cockpit-controls .tenant-input,
  .cockpit-controls .period-input {
    width: 100%;
  }

  .summary-band,
  .command-grid,
  .insight-grid,
  .risk-list,
  .action-grid {
    grid-template-columns: 1fr;
  }

  .summary-cell {
    border-right: 0;
    border-bottom: 1px solid var(--td-component-stroke);
  }

  .summary-cell:last-child {
    border-bottom: 0;
  }

  .ops-dashboard-foot {
    flex-direction: column;
  }
}
</style>
