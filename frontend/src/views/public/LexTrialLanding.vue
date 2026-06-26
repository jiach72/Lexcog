<template>
  <main class="lex-public-page">
    <header class="public-header">
      <RouterLink class="lex-brand-lockup" to="/" aria-label="LexCog">
        <span class="lex-brand-mark">L</span>
        <span class="lex-brand-name">LexCog</span>
      </RouterLink>
      <nav class="header-nav" aria-label="public navigation">
        <a href="#capabilities">能力</a>
        <a href="#scenarios">场景</a>
        <a href="#plans">套餐</a>
        <a href="#consult">企业咨询</a>
      </nav>
      <div class="header-actions">
        <RouterLink class="public-link" to="/login">登录</RouterLink>
        <RouterLink class="public-button public-button--primary" :to="registerRoute">免费注册</RouterLink>
      </div>
    </header>

    <section class="hero-section">
      <div class="hero-copy">
        <p class="eyebrow">企业文档知识与推理智能体系统</p>
        <h1>LexCog</h1>
        <p class="hero-title">把企业文档变成可信答案。</p>
        <p class="hero-lead">
          直接注册即可开通免费版空间。围绕可信问答、引用溯源、团队知识空间和权限控制，
          让制度、合同、产品、客服、研发和项目资料真正进入日常工作流。
        </p>
        <div class="hero-actions">
          <RouterLink class="public-button public-button--primary" :to="registerRoute">免费注册</RouterLink>
          <a class="public-button public-button--secondary" href="#consult">企业版咨询</a>
        </div>
        <div class="hero-inline-meta">
          <span>默认开通免费版</span>
          <span>站内升级标准版 / 专业版</span>
          <span>企业版联系顾问</span>
        </div>
      </div>

      <div class="hero-visual" aria-label="LexCog 产品能力示意">
        <div class="visual-toolbar">
          <span></span>
          <span></span>
          <span></span>
          <strong>LexCog Knowledge Console</strong>
        </div>
        <div class="visual-search-row">
          <t-icon name="search" />
          <span>合同责任边界如何定义？需要给出依据</span>
          <button type="button">Ask</button>
        </div>
        <div class="visual-answer">
          <p>答案基于 4 份授权资料生成，引用覆盖合同条款、审批记录和项目说明。</p>
          <div class="citation-list">
            <span>Purchase Agreement / Clause 7</span>
            <span>Project Delivery SOP / Page 12</span>
            <span>Legal Review Memo / Section 3</span>
          </div>
        </div>
        <div class="visual-meta">
          <div>
            <strong>98%</strong>
            <span>引用完整率</span>
          </div>
          <div>
            <strong>RBAC</strong>
            <span>权限隔离</span>
          </div>
          <div>
            <strong>Audit</strong>
            <span>审计追踪</span>
          </div>
        </div>
      </div>
    </section>

    <section class="content-band path-band">
      <div class="section-heading section-heading--wide">
        <span>开通路径</span>
        <h2>从免费注册开始，按真实使用规模扩展，再按需进入企业咨询。</h2>
      </div>
      <div class="path-grid">
        <article v-for="item in onboardingPath" :key="item.step" class="path-item">
          <span class="path-step">{{ item.step }}</span>
          <h3>{{ item.title }}</h3>
          <p>{{ item.desc }}</p>
        </article>
      </div>
    </section>

    <section id="capabilities" class="content-band capability-band">
      <div class="section-heading">
        <span>核心能力</span>
        <h2>围绕可信问答，把文档处理、检索、推理和治理放在同一条工作流里。</h2>
      </div>
      <div class="capability-layout">
        <article v-for="item in capabilities" :key="item.title" class="capability-item">
          <span class="capability-index">{{ item.index }}</span>
          <h3>{{ item.title }}</h3>
          <p>{{ item.desc }}</p>
        </article>
      </div>
    </section>

    <section id="scenarios" class="content-band scenarios-band">
      <div class="section-heading section-heading--wide">
        <span>业务场景</span>
        <h2>从一个知识场景开始验证价值，再扩展到更多团队和流程。</h2>
      </div>
      <div class="scenario-strip">
        <article v-for="scenario in scenarios" :key="scenario.title" class="scenario-item">
          <t-icon :name="scenario.icon" />
          <div>
            <h3>{{ scenario.title }}</h3>
            <p>{{ scenario.desc }}</p>
          </div>
        </article>
      </div>
    </section>

    <section id="plans" class="content-band plans-band">
      <div class="section-heading section-heading--wide">
        <span>SaaS 套餐</span>
        <h2>公开只承诺当前可稳定交付和可计量的能力：用户、知识空间、存储和问答额度。</h2>
      </div>
      <div v-if="planLoading" class="inline-state">
        <t-loading size="small" />
        <span>正在读取套餐</span>
      </div>
      <template v-else>
        <div v-if="planError" class="inline-state is-error">
          <t-icon name="error-circle" />
          <span>{{ planError }}</span>
        </div>
        <div class="plan-grid">
          <article
            v-for="plan in visiblePlans"
            :key="plan.code"
            class="plan-item"
            :class="{ 'is-featured': plan.code === 'standard' }"
          >
            <div class="plan-topline">
              <span v-if="plan.code === 'standard'" class="plan-badge">推荐首单</span>
            </div>
            <div class="plan-head">
              <h3>{{ plan.name || planName(plan.code) }}</h3>
              <span>{{ plan.description || planDescription(plan.code) }}</span>
            </div>
            <div class="plan-price">
              {{ priceHeadline(plan) }}
              <small>{{ priceSuffix(plan) }}</small>
            </div>
            <div v-if="litePromoText(plan)" class="plan-promo">{{ litePromoText(plan) }}</div>
            <div class="plan-annual">{{ annualText(plan) }}</div>
            <dl class="plan-quota">
              <div>
                <dt>成员</dt>
                <dd>{{ quotaText(plan.max_users, '人') }}</dd>
              </div>
              <div>
                <dt>知识空间</dt>
                <dd>{{ quotaText(plan.max_knowledge_bases, '个') }}</dd>
              </div>
              <div>
                <dt>存储</dt>
                <dd>{{ storageText(plan.max_storage_bytes) }}</dd>
              </div>
              <div>
                <dt>问答额度</dt>
                <dd>{{ quotaText(plan.monthly_qa_quota, '次/月') }}</dd>
              </div>
              <div>
                <dt>文档解析</dt>
                <dd>{{ quotaText(monthlyDocuments(plan), '份/月') }}</dd>
              </div>
            </dl>
            <ul v-if="planHighlights(plan).length" class="plan-highlights">
              <li v-for="item in planHighlights(plan)" :key="item">{{ item }}</li>
            </ul>
            <button type="button" class="plan-link" @click="handlePlanAction(plan)">
              {{ planActionText(plan) }}
            </button>
          </article>
        </div>
        <p class="plan-footnote">
          注册后默认开通免费版，可在站内升级标准版或专业版；企业版、专属云、私有化和定制集成继续由顾问确认方案与报价。
        </p>
      </template>
    </section>

    <section class="content-band add-on-band">
      <div class="section-heading section-heading--wide">
        <span>扩展与增购</span>
        <h2>扩容保持 SaaS 购买逻辑，复杂交付继续走项目制。</h2>
      </div>
      <div class="addon-grid">
        <article v-for="item in addons" :key="item.title" class="addon-item">
          <h3>{{ item.title }}</h3>
          <strong>{{ item.price }}</strong>
          <p>{{ item.desc }}</p>
        </article>
      </div>
      <p class="addon-note">
        专属云、私有化、定制开发、迁移和培训不放入自助购买流，统一进入企业咨询。
      </p>
    </section>

    <section id="consult" class="trial-section">
      <div class="trial-copy">
        <span>企业咨询</span>
        <h2>需要更高额度、统一身份、专属云或私有化时，再进入顾问流程。</h2>
        <p>
          企业版适合中大型团队和高合规场景。建议先明确资料类型、团队规模、权限模型和目标集成系统，再确认部署路径与服务等级。
        </p>
        <ul class="promise-list">
          <li>标准 SaaS 之外的更高额度、SSO、专属 SLA 和定制集成</li>
          <li>专属云、私有化和迁移方案评估</li>
          <li>围绕制度、合同、产品、客服、研发等场景的实施建议</li>
        </ul>
      </div>

      <form class="trial-form" @submit.prevent="submitLead">
        <div class="form-grid">
          <label>
            <span>姓名 *</span>
            <t-input v-model="form.name" placeholder="请输入姓名" />
          </label>
          <label>
            <span>公司 *</span>
            <t-input v-model="form.company" placeholder="请输入公司名称" />
          </label>
          <label>
            <span>邮箱 *</span>
            <t-input v-model="form.email" placeholder="name@company.com" />
          </label>
          <label>
            <span>电话</span>
            <t-input v-model="form.phone" placeholder="便于顾问联系" />
          </label>
          <label>
            <span>意向版本</span>
            <t-select v-model="form.interested_plan" :options="planSelectOptions" />
          </label>
          <label>
            <span>部署方式</span>
            <t-select v-model="form.deploy_mode" :options="deployOptions" />
          </label>
          <label class="wide-field">
            <span>主要场景</span>
            <t-select v-model="form.scenario" :options="scenarioOptions" />
          </label>
          <label class="wide-field">
            <span>补充说明</span>
            <t-textarea
              v-model="form.message"
              :autosize="{ minRows: 4, maxRows: 7 }"
              placeholder="例如团队人数、资料类型、权限要求、集成系统和计划上线时间"
            />
          </label>
        </div>

        <t-alert v-if="submitState === 'success'" theme="success" message="咨询已提交，我们会尽快联系你确认方案。" />
        <t-alert v-if="submitError" theme="error" :message="submitError" />

        <button class="submit-action" type="submit" :disabled="submitting">
          <t-loading v-if="submitting" size="small" />
          <span>{{ submitting ? '提交中' : '提交企业咨询' }}</span>
        </button>
      </form>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { listPublicPlans, submitLexLead, type LexPlan, type LexPlanCode } from '@/api/lex-commercial'

const route = useRoute()
const router = useRouter()

const registerRoute = { path: '/login', query: { mode: 'register' } }

const fallbackPlans: LexPlan[] = [
  planFallback('lite', 'Lite', 9900, 0, 1, 1, 104857600, 200, 50, [
    '可信问答',
    '引用溯源',
    '基础文档解析',
  ]),
  planFallback('standard', 'Standard', 39900, 399000, 5, 5, 5368709120, 2000, 1000, [
    '基础 RBAC',
    'API 接入',
    '30 天审计留存',
  ]),
  planFallback('pro', 'Pro', 149900, 1499000, 20, 20, 53687091200, 20000, 10000, [
    '高级权限',
    '180 天审计留存',
    '图片理解能力',
    '优先支持',
  ]),
  planFallback('enterprise', '企业版', 0, 0, 0, 0, 0, 0, 0, [
    '更高额度',
    'SSO',
    '专属 SLA',
    '定制集成',
  ]),
]

const onboardingPath = [
  { step: '01', title: '免费注册', desc: '注册后默认开通免费版空间，可立即导入资料并开始可信问答。' },
  { step: '02', title: '站内升级', desc: '当团队人数、知识空间、存储和问答用量增长时，在站内升级到标准版或专业版。' },
  { step: '03', title: '企业咨询', desc: '需要更高额度、统一身份、专属云、私有化或定制集成时，再进入顾问流程。' },
]

const capabilities = [
  { index: '01', title: '可信问答', desc: '回答围绕授权资料生成，并展示可核对的引用来源。' },
  { index: '02', title: '团队知识空间', desc: '按业务、部门和资料边界组织知识，保持空间级隔离和清晰协作。' },
  { index: '03', title: '权限控制', desc: '按租户、角色、知识空间和资源边界控制访问范围。' },
  { index: '04', title: '运营审计', desc: '沉淀问答、反馈、权限变更、套餐调整和关键操作记录。' },
]

const scenarios = [
  { title: '制度问答', desc: '让员工直接问流程、规范和内控要求，答案带来源。', icon: 'secured' },
  { title: '产品资料', desc: '集中管理手册、参数表和方案材料，支持跨资料对比。', icon: 'layers' },
  { title: '客服知识', desc: '统一高频问题、处理口径和服务标准，减少重复咨询。', icon: 'service' },
  { title: '合同法务', desc: '围绕条款、责任边界和审批资料进行精确检索。', icon: 'file-copy' },
]

const deployOptions = [
  { label: 'SaaS 企业版', value: 'saas_enterprise' },
  { label: '专属云', value: 'dedicated_cloud' },
  { label: '私有化部署', value: 'private' },
  { label: '定制集成评估', value: 'custom_integration' },
]

const scenarioOptions = scenarios.map((item) => ({ label: item.title, value: item.title }))

const addons = [
  { title: '成员扩容包', price: '¥79 / 人 / 月', desc: 'Lite 到 Pro 通用，仅增加成员额度，不解锁套餐功能。' },
  { title: '知识空间扩容包', price: '¥39 / 个 / 月', desc: '按新增业务空间扩展，适合多部门或多项目隔离。' },
  { title: '存储扩容包', price: '¥49 / 10GB / 月', desc: '每份增加 10GB 文档存储，适合资料量阶段性增长。' },
  { title: '问答扩容包', price: '¥99 / 1000 次 / 月', desc: '基于 GLM-4.7 成本核算，适合高频问答补量。' },
]

const plans = ref<LexPlan[]>([])
const planLoading = ref(false)
const planError = ref('')
const submitting = ref(false)
const submitError = ref('')
const submitState = ref<'idle' | 'success'>('idle')

const form = reactive({
  name: '',
  company: '',
  email: '',
  phone: '',
  interested_plan: 'enterprise',
  deploy_mode: 'dedicated_cloud',
  scenario: '制度问答',
  message: '',
})

const visiblePlans = computed(() => {
  const source = plans.value.length ? plans.value : fallbackPlans
  return [...source]
    .filter((plan) => ['lite', 'standard', 'pro', 'enterprise'].includes(String(plan.code)))
    .sort((a, b) => Number(a.sort_order || 0) - Number(b.sort_order || 0))
})

const planSelectOptions = computed(() =>
  visiblePlans.value.map((plan) => ({
    label: plan.name || planName(plan.code),
    value: plan.code,
  })),
)

function planFallback(
  code: LexPlanCode,
  name: string,
  monthlyPriceCents: number,
  annualPriceCents: number,
  maxUsers: number,
  maxKnowledgeBases: number,
  maxStorageBytes: number,
  monthlyQAQuota: number,
  monthlyDocuments: number,
  highlights: string[],
): LexPlan {
  const features: Record<string, unknown> = { highlights, monthly_documents: monthlyDocuments }
  if (String(code).toLowerCase() === 'lite') {
    features.promo_label = '限时免费'
    features.original_monthly_price_cents = 9900
    features.free_months = 3
    features.billing_after_trial = '第四个月开始收费'
  }
  if (String(code).toLowerCase() === 'enterprise') {
    features.price_label = '联系顾问'
    features.contact_sales = true
  }
  return {
    id: 0,
    code,
    name,
    description: planDescription(code),
    monthly_price_cents: monthlyPriceCents,
    annual_price_cents: annualPriceCents,
    max_users: maxUsers,
    max_knowledge_bases: maxKnowledgeBases,
    max_storage_bytes: maxStorageBytes,
    monthly_qa_quota: monthlyQAQuota,
    monthly_model_calls: 0,
    features,
    is_public: true,
    sort_order: 0,
    created_at: '',
    updated_at: '',
  }
}

function planName(code?: string): string {
  const normalized = String(code || '').toLowerCase()
  if (normalized === 'lite') return '免费版'
  if (normalized === 'standard') return '标准版'
  if (normalized === 'pro') return '专业版'
  if (normalized === 'enterprise') return '企业版'
  return String(code || '-')
}

function planDescription(code?: string): string {
  const normalized = String(code || '').toLowerCase()
  if (normalized === 'lite') return '个人体验 / 小团队试水'
  if (normalized === 'standard') return '5 人以内团队'
  if (normalized === 'pro') return '部门级使用'
  if (normalized === 'enterprise') return '中大型企业'
  return '按团队规模配置套餐'
}

function formatCurrency(cents: number): string {
  return `¥${new Intl.NumberFormat('zh-CN').format(Math.round(cents / 100))}`
}

function priceHeadline(plan: LexPlan): string {
  const code = String(plan.code || '').toLowerCase()
  if (code === 'lite') return '限时免费'
  if (code === 'enterprise') return '联系顾问'
  if (!Number.isFinite(plan.monthly_price_cents) || plan.monthly_price_cents <= 0) return '联系顾问'
  return formatCurrency(plan.monthly_price_cents)
}

function priceSuffix(plan: LexPlan): string {
  const code = String(plan.code || '').toLowerCase()
  if (code === 'enterprise') return ''
  return '/ 月'
}

function annualText(plan: LexPlan): string {
  const code = String(plan.code || '').toLowerCase()
  if (code === 'lite') return '原价 ¥99/月，免费送三个月'
  if (code === 'enterprise') return '联系顾问确认专属方案'
  if (!Number.isFinite(plan.annual_price_cents) || plan.annual_price_cents <= 0) return '支持站内升级'
  return `${formatCurrency(plan.annual_price_cents)} / 年`
}

function litePromoText(plan: LexPlan): string {
  const code = String(plan.code || '').toLowerCase()
  if (code !== 'lite') return ''
  const features = plan.features && typeof plan.features === 'object' ? plan.features as Record<string, unknown> : {}
  const original = Number(features.original_monthly_price_cents || plan.monthly_price_cents || 9900)
  const freeMonths = Number(features.free_months || 3)
  const billingText = String(features.billing_after_trial || '第四个月开始收费')
  return `原价 ${formatCurrency(original)}/月，免费送 ${freeMonths} 个月，${billingText}`
}

function quotaText(value: number, unit: string): string {
  if (!Number.isFinite(value) || value <= 0) return '按需'
  return `${new Intl.NumberFormat('zh-CN').format(value)} ${unit}`
}

function storageText(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return '按需'
  return formatBytes(value)
}

function monthlyDocuments(plan: LexPlan): number {
  const features = plan.features && typeof plan.features === 'object' ? plan.features as Record<string, unknown> : {}
  const raw = Number(features.monthly_documents)
  return Number.isFinite(raw) ? raw : 0
}

function formatBytes(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let current = value
  let index = 0
  while (current >= 1024 && index < units.length - 1) {
    current /= 1024
    index += 1
  }
  const precision = current >= 10 || index === 0 || Number.isInteger(current) ? 0 : 1
  return `${current.toFixed(precision)} ${units[index]}`
}

function planHighlights(plan: LexPlan): string[] {
  const features = plan.features
  if (!features || typeof features !== 'object') return []
  const raw = (features as Record<string, unknown>).highlights
  if (!Array.isArray(raw)) return []
  return raw.map((item) => String(item || '').trim()).filter(Boolean)
}

function planActionText(plan: LexPlan): string {
  const code = String(plan.code || '').toLowerCase()
  if (code === 'enterprise') return '联系企业咨询'
  if (code === 'lite') return '立即免费注册'
  return '注册后升级'
}

async function handlePlanAction(plan: LexPlan) {
  const code = String(plan.code || '').toLowerCase()
  if (code === 'enterprise') {
    form.interested_plan = code
    document.getElementById('consult')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    return
  }
  await router.push({
    path: '/login',
    query: {
      mode: 'register',
      plan: code,
    },
  })
}

function normalizeConsultAnchor(raw: string): string {
  const normalized = String(raw || '').replace('#', '').trim().toLowerCase()
  if (normalized === 'trial') return 'consult'
  return normalized
}

function validateLead(): string {
  if (!form.name.trim()) return '请填写姓名'
  if (!form.company.trim()) return '请填写公司'
  if (!form.email.trim()) return '请填写邮箱'
  if (!/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(form.email.trim())) return '请填写有效邮箱'
  return ''
}

async function loadPlans() {
  planLoading.value = true
  planError.value = ''
  try {
    const resp = await listPublicPlans()
    if (resp.success) {
      plans.value = resp.data || []
      return
    }
    planError.value = resp.message || '套餐读取失败，已展示默认套餐'
  } catch (err: any) {
    planError.value = err?.message || '套餐读取失败，已展示默认套餐'
  } finally {
    planLoading.value = false
  }
}

async function submitLead() {
  submitError.value = ''
  submitState.value = 'idle'
  const validationError = validateLead()
  if (validationError) {
    submitError.value = validationError
    return
  }

  submitting.value = true
  try {
    const resp = await submitLexLead({
      name: form.name.trim(),
      company: form.company.trim(),
      email: form.email.trim().toLowerCase(),
      phone: form.phone.trim(),
      interested_plan: form.interested_plan,
      deploy_mode: form.deploy_mode,
      scenario: form.scenario,
      message: form.message.trim(),
      source: 'public_enterprise_consult',
    })
    if (!resp.success) {
      submitError.value = resp.message || '提交失败，请稍后重试'
      return
    }
    submitState.value = 'success'
    form.message = ''
  } catch (err: any) {
    submitError.value = err?.message || '提交失败，请稍后重试'
  } finally {
    submitting.value = false
  }
}

function scrollToHash() {
  const id = route.path === '/trial' ? 'consult' : normalizeConsultAnchor(route.hash)
  if (!id) return
  nextTick(() => {
    document.getElementById(id)?.scrollIntoView({ behavior: route.path === '/trial' ? 'auto' : 'smooth', block: 'start' })
  })
}

onMounted(() => {
  void loadPlans().finally(() => scrollToHash())
  scrollToHash()
})
</script>

<style scoped lang="less">
.lex-public-page {
  min-height: 100vh;
  color: var(--lex-public-ink);
  background: var(--lex-public-paper);
  overflow-x: hidden;
}

.public-header {
  position: sticky;
  top: 0;
  z-index: 20;
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 28px;
  min-height: 72px;
  padding: 0 clamp(20px, 5vw, 72px);
  background: rgba(251, 250, 246, 0.9);
  border-bottom: 1px solid var(--lex-public-line);
  backdrop-filter: blur(18px);
}

.header-nav,
.header-actions {
  display: flex;
  align-items: center;
  gap: clamp(12px, 2vw, 24px);
  font-size: 14px;
}

.header-nav {
  justify-content: center;
}

.header-nav a,
.public-link {
  color: var(--lex-public-muted);
  text-decoration: none;
  white-space: nowrap;
}

.public-link:hover,
.header-nav a:hover {
  color: var(--lex-public-green);
}

.public-button,
.plan-link,
.submit-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 0 20px;
  border: 1px solid transparent;
  border-radius: 8px;
  font-weight: 720;
  text-decoration: none;
  cursor: pointer;
  transition: background 0.18s ease, border-color 0.18s ease, color 0.18s ease, transform 0.18s ease;
}

.public-button:hover,
.plan-link:hover,
.submit-action:hover:not(:disabled) {
  transform: translateY(-1px);
}

.public-button--primary,
.submit-action {
  color: #ffffff;
  background: var(--lex-public-green);
}

.public-button--primary:hover,
.submit-action:hover:not(:disabled) {
  background: var(--lex-public-green-strong);
}

.public-button--secondary,
.plan-link {
  color: var(--lex-public-green-strong);
  background: rgba(15, 107, 92, 0.08);
}

.public-button--secondary:hover,
.plan-link:hover {
  border-color: rgba(15, 107, 92, 0.22);
  background: rgba(15, 107, 92, 0.12);
}

.hero-section {
  display: grid;
  grid-template-columns: minmax(0, 0.9fr) minmax(420px, 1.1fr);
  gap: clamp(32px, 6vw, 90px);
  align-items: center;
  min-height: calc(100svh - 72px);
  padding: clamp(54px, 8vw, 110px) clamp(20px, 5vw, 72px) clamp(58px, 8vw, 120px);
  background:
    linear-gradient(110deg, rgba(251, 250, 246, 0.98) 0%, rgba(251, 250, 246, 0.92) 42%, rgba(228, 239, 233, 0.74) 100%),
    radial-gradient(circle at 82% 26%, rgba(35, 95, 143, 0.18), transparent 30%),
    radial-gradient(circle at 70% 80%, rgba(183, 121, 31, 0.16), transparent 28%);
}

.hero-copy {
  max-width: 700px;
}

.eyebrow,
.section-heading span,
.trial-copy span {
  display: inline-flex;
  margin: 0 0 16px;
  color: var(--lex-public-green);
  font-size: 13px;
  font-weight: 760;
}

.hero-copy h1 {
  margin: 0;
  color: var(--lex-public-ink);
  font-size: clamp(64px, 10vw, 130px);
  line-height: 0.88;
  letter-spacing: 0;
}

.hero-title {
  max-width: 720px;
  margin: 22px 0 0;
  color: var(--lex-public-ink);
  font-size: clamp(28px, 4vw, 58px);
  font-weight: 780;
  line-height: 1.05;
}

.hero-lead {
  max-width: 620px;
  margin: 24px 0 0;
  color: var(--lex-public-muted);
  font-size: clamp(17px, 1.8vw, 21px);
  line-height: 1.72;
}

.hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 34px;
}

.hero-inline-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 18px;
  color: var(--lex-public-muted);
  font-size: 13px;
}

.hero-inline-meta span {
  padding: 8px 12px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.72);
  border: 1px solid rgba(15, 107, 92, 0.1);
}

.hero-visual {
  min-width: 0;
  padding: clamp(18px, 3vw, 34px);
  border: 1px solid rgba(15, 107, 92, 0.15);
  border-radius: 8px;
  background:
    linear-gradient(135deg, rgba(255, 255, 255, 0.96), rgba(237, 246, 240, 0.9)),
    radial-gradient(circle at 18% 20%, rgba(15, 107, 92, 0.18), transparent 30%);
  box-shadow: 0 32px 80px rgba(16, 33, 31, 0.12);
}

.visual-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--lex-public-muted);
  font-size: 12px;
}

.visual-toolbar span {
  width: 9px;
  height: 9px;
  border-radius: 999px;
  background: rgba(15, 107, 92, 0.26);
}

.visual-toolbar strong {
  margin-left: 8px;
  color: var(--lex-public-muted);
  font-weight: 680;
}

.visual-search-row {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
  min-height: 54px;
  margin-top: 30px;
  padding: 0 12px 0 18px;
  border: 1px solid rgba(15, 107, 92, 0.18);
  border-radius: 8px;
  background: #ffffff;
  color: var(--lex-public-muted);
}

.visual-search-row .t-icon {
  color: var(--lex-public-green);
  font-size: 20px;
}

.visual-search-row button {
  min-width: 72px;
  height: 34px;
  border: 0;
  border-radius: 8px;
  color: #ffffff;
  background: var(--lex-public-green);
  font-weight: 720;
}

.visual-answer {
  margin-top: 16px;
  padding: 22px;
  border-radius: 8px;
  background: #ffffff;
  box-shadow: inset 0 0 0 1px rgba(15, 107, 92, 0.1);
}

.visual-answer p {
  margin: 0;
  color: var(--lex-public-ink);
  font-size: 17px;
  font-weight: 700;
  line-height: 1.55;
}

.citation-list {
  display: grid;
  gap: 10px;
  margin-top: 18px;
}

.citation-list span {
  padding: 12px 14px;
  border: 1px solid rgba(16, 33, 31, 0.08);
  border-radius: 8px;
  color: var(--lex-public-muted);
  background: #f9fbf7;
}

.visual-meta {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  margin-top: 16px;
}

.visual-meta div {
  display: grid;
  gap: 4px;
  padding: 16px;
  border-radius: 8px;
  background: rgba(15, 107, 92, 0.08);
}

.visual-meta strong {
  color: var(--lex-public-green-strong);
  font-size: 22px;
}

.visual-meta span {
  color: var(--lex-public-muted);
  font-size: 12px;
}

.content-band {
  padding: clamp(64px, 9vw, 112px) clamp(20px, 5vw, 72px);
}

.section-heading {
  max-width: 880px;
  margin-bottom: 34px;
}

.section-heading--wide {
  max-width: 980px;
}

.section-heading h2,
.trial-copy h2 {
  margin: 0;
  color: var(--lex-public-ink);
  font-size: clamp(30px, 4vw, 54px);
  line-height: 1.12;
  letter-spacing: 0;
}

.path-band {
  background: #ffffff;
}

.path-grid,
.capability-layout,
.scenario-strip,
.plan-grid,
.addon-grid {
  display: grid;
  gap: 16px;
}

.path-grid {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.path-item,
.capability-item,
.scenario-item,
.plan-item,
.addon-item,
.trial-form {
  border: 1px solid rgba(16, 33, 31, 0.1);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.82);
}

.path-item {
  padding: 26px;
}

.path-step,
.capability-index {
  color: var(--lex-public-blue);
  font-size: 13px;
  font-weight: 780;
}

.path-item h3,
.capability-item h3,
.scenario-item h3,
.plan-item h3,
.addon-item h3 {
  margin: 18px 0 10px;
  color: var(--lex-public-ink);
  font-size: 19px;
  line-height: 1.25;
}

.path-item p,
.capability-item p,
.scenario-item p,
.trial-copy p,
.addon-item p {
  margin: 0;
  color: var(--lex-public-muted);
  line-height: 1.7;
}

.capability-layout {
  grid-template-columns: repeat(4, minmax(0, 1fr));
}

.capability-item {
  min-height: 260px;
  padding: 26px;
}

.scenarios-band {
  background: #f3f6f1;
}

.scenario-strip {
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.scenario-item {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  gap: 14px;
  padding: 22px;
}

.scenario-item .t-icon {
  margin-top: 2px;
  color: var(--lex-public-green);
  font-size: 24px;
}

.plans-band {
  background: #eaf2ed;
}

.plan-grid {
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.plan-item {
  display: flex;
  flex-direction: column;
  min-height: 470px;
  padding: 24px;
  background: #ffffff;
}

.plan-item.is-featured {
  border-color: rgba(15, 107, 92, 0.28);
  box-shadow: 0 18px 36px rgba(16, 33, 31, 0.08);
}

.plan-topline {
  min-height: 24px;
  margin-bottom: 6px;
}

.plan-badge {
  display: inline-flex;
  align-items: center;
  min-height: 24px;
  padding: 0 10px;
  border-radius: 999px;
  color: #ffffff;
  background: var(--lex-public-green);
  font-size: 12px;
  font-weight: 760;
}

.plan-head span,
.plan-annual,
.plan-footnote,
.addon-note {
  color: var(--lex-public-muted);
  font-size: 14px;
  line-height: 1.6;
}

.plan-price {
  margin: 24px 0 8px;
  color: var(--lex-public-ink);
  font-size: 32px;
  font-weight: 780;
}

.plan-price small {
  margin-left: 4px;
  color: var(--lex-public-muted);
  font-size: 14px;
  font-weight: 500;
}

.plan-promo {
  margin: -2px 0 6px;
  color: var(--lex-public-green-strong);
  font-size: 13px;
  font-weight: 680;
  line-height: 1.45;
}

.plan-quota {
  display: grid;
  gap: 12px;
  margin: 18px 0 16px;
}

.plan-quota div {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding-bottom: 10px;
  border-bottom: 1px solid rgba(16, 33, 31, 0.08);
}

.plan-quota dt,
.plan-quota dd {
  margin: 0;
  color: var(--lex-public-muted);
  font-size: 14px;
}

.plan-quota dd {
  color: var(--lex-public-ink);
  font-weight: 700;
  text-align: right;
}

.plan-highlights {
  display: grid;
  gap: 10px;
  margin: 0 0 20px;
  padding: 0;
  list-style: none;
  color: var(--lex-public-muted);
  font-size: 13px;
}

.plan-highlights li {
  padding-left: 14px;
  border-left: 3px solid rgba(15, 107, 92, 0.28);
  line-height: 1.5;
}

.plan-link {
  width: 100%;
  margin-top: auto;
}

.plan-footnote,
.addon-note {
  margin: 18px 0 0;
}

.add-on-band {
  background:
    linear-gradient(180deg, #fbfaf6 0%, #f4f1e9 100%);
}

.addon-grid {
  grid-template-columns: repeat(4, minmax(0, 1fr));
}

.addon-item {
  padding: 22px;
}

.addon-item strong {
  display: block;
  margin-bottom: 10px;
  color: var(--lex-public-ink);
  font-size: 24px;
  line-height: 1.2;
}

.inline-state {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  min-height: 44px;
  color: var(--lex-public-muted);
}

.inline-state.is-error {
  color: #a04630;
}

.inline-state + .plan-grid {
  margin-top: 18px;
}

.trial-section {
  display: grid;
  grid-template-columns: minmax(0, 0.82fr) minmax(360px, 1fr);
  gap: clamp(28px, 5vw, 84px);
  align-items: start;
  padding: clamp(66px, 9vw, 118px) clamp(20px, 5vw, 72px);
  background: var(--lex-public-paper);
}

.trial-copy {
  position: sticky;
  top: 100px;
}

.trial-copy p {
  margin-top: 22px;
  font-size: 17px;
}

.promise-list {
  display: grid;
  gap: 14px;
  margin: 28px 0 0;
  padding: 0;
  list-style: none;
  color: var(--lex-public-muted);
}

.promise-list li {
  padding-left: 18px;
  border-left: 3px solid var(--lex-public-green);
}

.trial-form {
  padding: clamp(20px, 4vw, 34px);
  background: #ffffff;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.form-grid label {
  display: grid;
  gap: 8px;
  color: var(--lex-public-ink);
  font-size: 13px;
  font-weight: 700;
}

.wide-field {
  grid-column: 1 / -1;
}

.submit-action {
  width: 100%;
  gap: 8px;
  margin-top: 18px;
}

.submit-action:disabled {
  cursor: wait;
  opacity: 0.72;
}

.trial-form :deep(.t-alert) {
  margin-top: 16px;
}

@media (max-width: 1120px) {
  .public-header {
    grid-template-columns: auto auto;
  }

  .header-nav {
    display: none;
  }

  .hero-section,
  .trial-section {
    grid-template-columns: 1fr;
  }

  .hero-section {
    min-height: auto;
  }

  .path-grid,
  .capability-layout,
  .scenario-strip,
  .plan-grid,
  .addon-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .trial-copy {
    position: static;
  }
}

@media (max-width: 680px) {
  .public-header {
    min-height: auto;
    padding-top: 14px;
    padding-bottom: 14px;
  }

  .header-actions {
    gap: 10px;
  }

  .public-link {
    display: none;
  }

  .hero-section {
    padding-top: 48px;
  }

  .hero-copy h1 {
    font-size: clamp(58px, 22vw, 86px);
  }

  .hero-visual {
    padding: 16px;
  }

  .visual-search-row {
    grid-template-columns: auto minmax(0, 1fr);
  }

  .visual-search-row button {
    grid-column: 1 / -1;
    width: 100%;
  }

  .visual-meta,
  .path-grid,
  .capability-layout,
  .scenario-strip,
  .plan-grid,
  .addon-grid,
  .form-grid {
    grid-template-columns: 1fr;
  }

  .capability-item,
  .plan-item {
    min-height: auto;
  }
}
</style>
