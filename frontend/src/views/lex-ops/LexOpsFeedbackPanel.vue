<template>
  <section class="ops-section">
    <div class="section-bar section-bar--compact">
      <div>
        <h2>答案反馈</h2>
        <p>查看用户对问答结果的有效性反馈和低置信兜底情况。</p>
      </div>
    </div>
    <div class="ops-filterbar feedback-filters">
      <t-input-number
        v-if="isPlatformOps"
        :model-value="feedbackTenantId"
        theme="normal"
        :min="0"
        :step="1"
        placeholder="租户 ID"
        @update:model-value="emit('update:feedbackTenantId', toPositiveNumberOrNull($event))"
      />
      <t-select
        :model-value="feedbackRating"
        clearable
        placeholder="反馈"
        :options="answerFeedbackRatingOptions"
        @change="(value: string | number | boolean | undefined) => emit('update:feedbackRating', String(value || ''))"
      />
      <t-select
        :model-value="feedbackIsFallback"
        clearable
        placeholder="Fallback"
        :options="fallbackFilterOptions"
        @change="(value: string | number | boolean | undefined) => emit('update:feedbackIsFallback', typeof value === 'boolean' ? value : undefined)"
      />
      <t-input :model-value="feedbackSessionId" clearable placeholder="会话 ID" @update:model-value="emit('update:feedbackSessionId', String($event || ''))" />
      <t-input :model-value="feedbackUserId" clearable placeholder="用户 ID" @update:model-value="emit('update:feedbackUserId', String($event || ''))" />
      <t-button theme="primary" :loading="feedbackLoading" class="query-button" @click="emit('reload')">
        <template #icon><t-icon name="search" /></template>
        查询
      </t-button>
    </div>
    <div v-if="answerFeedbackRows.length" class="feedback-list">
      <div v-for="entry in answerFeedbackRows" :key="entry.id" class="feedback-row">
        <div class="feedback-main">
          <div class="feedback-tags">
            <t-tag size="small" variant="light" :theme="answerFeedbackTheme(entry.rating)">
              {{ answerFeedbackRatingLabel(entry.rating) }}
            </t-tag>
            <t-tag v-if="entry.is_fallback" size="small" variant="light" theme="warning">
              Fallback
            </t-tag>
          </div>
          <span class="mono">{{ formatLexOpsDateTime(entry.created_at) }}</span>
        </div>
        <div class="feedback-meta">
          <span>租户 {{ entry.tenant_id }}</span>
          <span>{{ entry.user_id || '匿名用户' }}</span>
          <span class="mono">{{ entry.session_id }}</span>
        </div>
        <p v-if="entry.reason || entry.comment" class="feedback-comment">
          <span v-if="entry.reason">{{ entry.reason }}</span>
          <span v-if="entry.reason && entry.comment"> · </span>
          <span v-if="entry.comment">{{ entry.comment }}</span>
        </p>
        <div class="feedback-ids">
          <span>答案 {{ entry.assistant_message_id }}</span>
          <span v-if="entry.user_message_id">问题 {{ entry.user_message_id }}</span>
        </div>
      </div>
      <div class="section-footer section-footer--compact">
        <span v-if="feedbackCursor">还有更早反馈可继续加载。</span>
        <span v-else>已显示当前筛选下的最新反馈。</span>
        <t-button
          size="small"
          variant="text"
          :disabled="!feedbackCursor || feedbackLoading"
          :loading="loadingMoreFeedback"
          @click="emit('loadMore')"
        >
          加载更多
        </t-button>
      </div>
    </div>
    <t-empty v-else class="small-empty" description="暂无答案反馈" />
  </section>
</template>

<script setup lang="ts">
import type { LexAnswerFeedback } from '@/api/lex-commercial'
import { answerFeedbackRatingLabel, answerFeedbackTheme, formatLexOpsDateTime, toPositiveNumberOrNull } from './lexCommercialViewModel'

interface Props {
  isPlatformOps: boolean
  feedbackTenantId: number | null
  feedbackLoading: boolean
  loadingMoreFeedback: boolean
  feedbackCursor: number
  answerFeedbackRows: LexAnswerFeedback[]
  feedbackRating: string
  feedbackIsFallback: boolean | undefined
  feedbackSessionId: string
  feedbackUserId: string
}

defineProps<Props>()

const emit = defineEmits<{
  'update:feedbackTenantId': [value: number | null]
  'update:feedbackRating': [value: string]
  'update:feedbackIsFallback': [value: boolean | undefined]
  'update:feedbackSessionId': [value: string]
  'update:feedbackUserId': [value: string]
  reload: []
  loadMore: []
}>()

const answerFeedbackRatingOptions = [
  { label: answerFeedbackRatingLabel('helpful'), value: 'helpful' },
  { label: answerFeedbackRatingLabel('unhelpful'), value: 'unhelpful' },
]

const fallbackFilterOptions = [
  { label: 'Fallback', value: true },
  { label: '非 Fallback', value: false },
]

</script>

<style scoped lang="less">
.ops-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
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

.ops-filterbar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);

  :deep(.t-input),
  :deep(.t-select),
  :deep(.t-input-number) {
    width: 168px;
  }
}

.query-button {
  min-width: 84px;
}

.feedback-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.feedback-row {
  padding: 14px 15px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);
}

.feedback-main {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  min-width: 0;
}

.feedback-tags {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.feedback-meta,
.feedback-comment,
.feedback-ids {
  color: var(--td-text-color-secondary);
  font-size: 12px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.feedback-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 12px;
  margin-top: 9px;
}

.feedback-comment {
  margin: 9px 0 0;
}

.feedback-ids {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 12px;
  margin-top: 7px;
}

.mono {
  font-family: var(--td-font-family-mono, ui-monospace, SFMono-Regular, Menlo, Consolas, monospace);
  font-size: 12px;
}

.section-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding-top: 12px;
  color: var(--td-text-color-secondary);
  font-size: 12px;
}

.section-footer--compact {
  padding-top: 4px;
}

.small-empty {
  padding: 18px 0;
}

@media (max-width: 760px) {
  .ops-filterbar {
    flex-direction: column;
    align-items: stretch;

    :deep(.t-input),
    :deep(.t-select),
    :deep(.t-input-number),
    .query-button {
      width: 100%;
    }
  }

  .feedback-main,
  .section-footer {
    flex-direction: column;
  }
}
</style>
