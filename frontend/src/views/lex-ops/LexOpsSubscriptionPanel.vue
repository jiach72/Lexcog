<template>
  <section class="ops-section">
    <div class="section-bar section-bar--compact">
      <div>
        <h2>订阅与额度</h2>
        <p>{{ isPlatformOps ? '输入租户 ID 后读取或调整套餐与额度。' : '查看当前空间套餐、状态和额度。' }}</p>
      </div>
    </div>
    <div v-if="isPlatformOps" class="tenant-query">
      <t-input-number
        v-model="tenantId"
        theme="normal"
        :min="1"
        :step="1"
        class="tenant-input"
        placeholder="租户 ID"
        @enter="emit('loadTenant')"
      />
      <t-button theme="primary" :loading="tenantLoading" @click="emit('loadTenant')">
        读取
      </t-button>
    </div>

    <div v-if="subscription" class="subscription-form">
      <div class="form-field">
        <label class="field-label">当前套餐</label>
        <t-select v-model="subscriptionForm.plan_code" :options="planOptions" :disabled="!isPlatformOps" />
      </div>

      <div class="form-field">
        <label class="field-label">订阅状态</label>
        <t-select v-model="subscriptionForm.status" :options="subscriptionStatusOptions" :disabled="!isPlatformOps" />
      </div>

      <div class="form-field">
        <label class="field-label">到期时间</label>
        <t-input
          v-model="subscriptionForm.expires_at"
          clearable
          placeholder="2026-12-31T23:59:59+08:00"
          :readonly="!isPlatformOps"
        />
      </div>

      <div class="form-field form-field--wide">
        <label class="field-label">备注</label>
        <t-textarea v-model="subscriptionForm.notes" :autosize="{ minRows: 2, maxRows: 4 }" :readonly="!isPlatformOps" />
      </div>

      <div class="form-field form-field--wide">
        <label class="field-label">额度覆盖 JSON</label>
        <t-textarea
          v-model="subscriptionForm.quota_json"
          :autosize="{ minRows: 4, maxRows: 8 }"
          placeholder='{"users": 20}'
          :readonly="!isPlatformOps"
        />
      </div>

      <div v-if="isPlatformOps" class="form-actions">
        <t-button theme="primary" :loading="subscriptionSaving" @click="emit('save')">
          保存
        </t-button>
      </div>
    </div>

    <div v-if="activeTenantReady" class="subscription-order-link">
      <div>
        <strong>订单确认、拒绝和退款已集中到订单管理。</strong>
        <span>这里仅保留订阅和额度的手动调整能力。</span>
      </div>
      <t-button v-if="isPlatformOps" size="small" theme="primary" variant="outline" @click="emit('openOrders')">
        打开订单管理
      </t-button>
    </div>
    <t-empty
      v-if="!subscription"
      class="small-empty"
      :description="isPlatformOps ? '先读取租户订阅' : '当前空间暂无订阅记录'"
    />
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { LexTenantSubscription } from '@/api/lex-commercial'

interface SubscriptionFormState {
  plan_code: string
  status: string
  expires_at: string
  notes: string
  quota_json: string
}

interface Props {
  isPlatformOps: boolean
  tenantIdInput: number | null
  tenantLoading: boolean
  subscription: LexTenantSubscription | null
  subscriptionForm: SubscriptionFormState
  subscriptionSaving: boolean
  activeTenantReady: boolean
  planOptions: { label: string; value: string }[]
  subscriptionStatusOptions: { label: string; value: string }[]
}

const props = defineProps<Props>()

const emit = defineEmits<{
  'update:tenantIdInput': [value: number | null]
  loadTenant: []
  save: []
  openOrders: []
}>()

const tenantId = computed({
  get: () => props.tenantIdInput,
  set: (value: number | string | null | undefined) => {
    const num = Number(value)
    emit('update:tenantIdInput', Number.isFinite(num) && num > 0 ? num : null)
  },
})
</script>

<style scoped lang="less">
.ops-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);
}

.section-bar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 14px;

  h2 {
    margin: 0;
    font-size: 16px;
    font-weight: 650;
  }

  p {
    margin: 3px 0 0;
    color: var(--td-text-color-secondary);
    font-size: 13px;
  }
}

.section-bar--compact {
  margin-bottom: 0;
}

.tenant-query {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);
}

.tenant-input {
  flex: 1;
}

.subscription-form {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.subscription-order-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 6px;
  padding-top: 18px;
  border-top: 1px solid var(--td-component-stroke);

  > div {
    display: grid;
    gap: 4px;
    min-width: 0;
  }

  strong {
    font-size: 14px;
  }

  span {
    color: var(--td-text-color-secondary);
    font-size: 13px;
  }
}

.form-field {
  min-width: 0;
}

.form-field--wide,
.form-actions {
  grid-column: 1 / -1;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
}

.field-label {
  display: block;
  margin-top: 4px;
  margin-bottom: 2px;
  color: var(--td-text-color-secondary);
  font-size: 12px;
  font-weight: 600;
}

.small-empty {
  padding: 18px 0;
}

@media (max-width: 760px) {
  .section-bar,
  .tenant-query,
  .subscription-order-link {
    flex-direction: column;
    align-items: stretch;
  }

  .subscription-form {
    grid-template-columns: 1fr;
  }

  .form-field--wide,
  .form-actions {
    grid-column: auto;
  }
}
</style>
