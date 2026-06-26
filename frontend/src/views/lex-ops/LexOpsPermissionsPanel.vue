<template>
  <section class="ops-section">
    <div class="section-bar section-bar--compact">
      <div>
        <h2>企业权限</h2>
        <p>维护部门、项目、用户绑定和知识空间访问策略。</p>
      </div>
    </div>
    <div class="permission-toolbar">
      <t-input-number
        v-if="isPlatformOps"
        v-model="tenantIdModel"
        theme="normal"
        :min="0"
        :step="1"
        placeholder="租户 ID"
      />
      <t-button variant="outline" :loading="permissionsLoading" @click="emit('reload')">
        <template #icon><t-icon name="refresh" /></template>
        读取
      </t-button>
    </div>

    <div class="permission-summary">
      <div>
        <strong>{{ permissionDepartments.length }}</strong>
        <span>部门</span>
      </div>
      <div>
        <strong>{{ permissionProjects.length }}</strong>
        <span>项目</span>
      </div>
      <div>
        <strong>{{ permissionMemberships.length }}</strong>
        <span>绑定</span>
      </div>
      <div>
        <strong>{{ permissionPolicies.length }}</strong>
        <span>策略</span>
      </div>
    </div>

    <div class="permission-form-grid">
      <div class="permission-block">
        <h3>部门</h3>
        <t-input v-model="permissionDepartmentForm.name" clearable placeholder="部门名称" />
        <t-input-number
          v-model="permissionDepartmentForm.parent_id"
          theme="normal"
          :min="0"
          :step="1"
          placeholder="上级 ID"
        />
        <t-input v-model="permissionDepartmentForm.external_id" clearable placeholder="外部 ID" />
        <t-button class="save-button" size="small" theme="primary" :loading="permissionSaving" @click="emit('saveDepartment')">
          保存
        </t-button>
      </div>

      <div class="permission-block">
        <h3>项目</h3>
        <t-input v-model="permissionProjectForm.name" clearable placeholder="项目名称" />
        <t-textarea
          v-model="permissionProjectForm.description"
          :autosize="{ minRows: 2, maxRows: 3 }"
          placeholder="项目说明"
        />
        <t-button class="save-button" size="small" theme="primary" :loading="permissionSaving" @click="emit('saveProject')">
          保存
        </t-button>
      </div>

      <div class="permission-block permission-block--wide">
        <h3>用户绑定</h3>
        <div class="permission-policy-note">
          将用户绑定到部门或项目后，部门 / 项目策略会在权限判断中生效。
        </div>
        <div class="permission-policy-grid">
          <t-input v-model="membershipUserIdModel" clearable placeholder="用户 ID" />
          <t-select v-model="permissionMembershipForm.subject_type" :options="permissionMembershipSubjectOptions" />
          <t-input v-model="permissionMembershipForm.subject_id" clearable placeholder="部门或项目 ID" />
          <t-button class="save-button" size="small" theme="primary" :loading="permissionSaving" @click="emit('saveMembership')">
            保存
          </t-button>
        </div>
      </div>

      <div class="permission-block permission-block--wide">
        <h3>策略</h3>
        <div class="permission-policy-note">
          用户、角色、部门和项目策略均会参与权限判断；拒绝策略优先于允许策略。
        </div>
        <div class="permission-policy-grid">
          <t-select v-model="permissionPolicyForm.subject_type" :options="permissionSubjectOptions" />
          <t-input v-model="permissionPolicyForm.subject_id" clearable placeholder="主体 ID" />
          <t-select v-model="permissionPolicyForm.resource_type" :options="permissionResourceOptions" />
          <t-input v-model="permissionPolicyForm.resource_id" clearable placeholder="资源 ID" />
          <t-select v-model="permissionPolicyForm.permission" :options="permissionOptions" />
          <t-select v-model="permissionPolicyForm.effect" :options="permissionEffectOptions" />
        </div>
        <t-button class="save-button" size="small" theme="primary" :loading="permissionSaving" @click="emit('savePolicy')">
          保存
        </t-button>
      </div>
    </div>

    <div v-if="permissionMemberships.length" class="permission-policy-list">
      <div
        v-for="membership in permissionMemberships.slice(0, 5)"
        :key="membership.id"
        class="permission-policy-row"
      >
        <span class="permission-policy-subject">user #{{ membership.user_id }}</span>
        <span>{{ membership.subject_type }}</span>
        <span>#{{ membership.subject_id }}</span>
      </div>
    </div>

    <div v-if="permissionPolicies.length" class="permission-policy-list">
      <div v-for="policy in permissionPolicies.slice(0, 5)" :key="policy.id" class="permission-policy-row">
        <span class="permission-policy-subject">
          {{ policy.subject_type }} #{{ policy.subject_id }}
          <span
            class="permission-policy-status"
            :class="{ 'permission-policy-status--active': isPolicySubjectEnforced(policy.subject_type) }"
          >
            {{ policySubjectStatus(policy.subject_type) }}
          </span>
        </span>
        <span>{{ policy.effect }} {{ policy.permission }}</span>
        <span>{{ policy.resource_type }} #{{ policy.resource_id }}</span>
      </div>
    </div>
    <t-empty v-else class="small-empty" description="暂无权限策略" />
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type {
  LexPermissionDepartment,
  LexPermissionPolicy,
  LexPermissionProject,
  LexPermissionSubjectMembership,
} from '@/api/lex-commercial'

interface PermissionDepartmentFormState {
  name: string
  parent_id: number
  external_id: string
}

interface PermissionProjectFormState {
  name: string
  description: string
}

interface PermissionMembershipFormState {
  subject_type: string
  subject_id: string
}

interface PermissionPolicyFormState {
  subject_type: string
  subject_id: string
  resource_type: string
  resource_id: string
  permission: string
  effect: string
}

interface Props {
  isPlatformOps: boolean
  permissionsLoading: boolean
  permissionSaving: boolean
  permissionTenantId: number | null
  permissionMembershipUserId: string
  permissionDepartments: LexPermissionDepartment[]
  permissionProjects: LexPermissionProject[]
  permissionMemberships: LexPermissionSubjectMembership[]
  permissionPolicies: LexPermissionPolicy[]
  permissionDepartmentForm: PermissionDepartmentFormState
  permissionProjectForm: PermissionProjectFormState
  permissionMembershipForm: PermissionMembershipFormState
  permissionPolicyForm: PermissionPolicyFormState
}

const props = defineProps<Props>()

const emit = defineEmits<{
  'update:permissionTenantId': [value: number | null]
  'update:permissionMembershipUserId': [value: string]
  reload: []
  saveDepartment: []
  saveProject: []
  saveMembership: []
  savePolicy: []
}>()

const tenantIdModel = computed({
  get: () => props.permissionTenantId,
  set: (value: number | string | null | undefined) => {
    const num = Number(value)
    emit('update:permissionTenantId', Number.isFinite(num) && num > 0 ? num : null)
  },
})

const membershipUserIdModel = computed({
  get: () => props.permissionMembershipUserId,
  set: (value: string) => emit('update:permissionMembershipUserId', value),
})

const permissionSubjectOptions = [
  { label: '用户', value: 'user' },
  { label: '角色', value: 'role' },
  { label: '部门', value: 'department' },
  { label: '项目', value: 'project' },
]

const permissionMembershipSubjectOptions = [
  { label: '部门', value: 'department' },
  { label: '项目', value: 'project' },
]

const permissionResourceOptions = [
  { label: '知识空间', value: 'knowledge_base' },
  { label: '文档', value: 'knowledge' },
  { label: '智能体', value: 'agent' },
]

const permissionOptions = [
  { label: '读取', value: 'read' },
  { label: '写入', value: 'write' },
  { label: '管理', value: 'manage' },
]

const permissionEffectOptions = [
  { label: '允许', value: 'allow' },
  { label: '拒绝', value: 'deny' },
]

const enforcedPermissionSubjectTypes = new Set(['user', 'role', 'department', 'project'])

function isPolicySubjectEnforced(subjectType?: string) {
  return enforcedPermissionSubjectTypes.has(String(subjectType || '').toLowerCase())
}

function policySubjectStatus(subjectType?: string) {
  return isPolicySubjectEnforced(subjectType) ? '已生效' : '未接入'
}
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

.permission-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 2px;
  flex-wrap: wrap;
  padding: 10px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-secondarycontainer);

  :deep(.t-input-number) {
    width: 180px;
  }
}

.permission-form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.permission-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 14px 15px;
  border: 1px solid var(--td-component-stroke);
  border-radius: 8px;
  background: var(--td-bg-color-container);

  h3 {
    margin: 0;
    font-size: 13px;
    font-weight: 600;
  }
}

.save-button {
  align-self: flex-end;
  min-width: 84px;
}

.permission-block--wide {
  grid-column: span 2;
}

.permission-policy-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}

.permission-policy-note {
  padding: 7px 9px;
  border-radius: 6px;
  background: var(--td-bg-color-secondarycontainer);
  color: var(--td-text-color-secondary);
  font-size: 12px;
  line-height: 1.45;
}

.permission-summary {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;

  div {
    padding: 12px 13px;
    border-radius: 8px;
    background: var(--td-bg-color-secondarycontainer);
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  strong {
    font-size: 22px;
    line-height: 1.15;
    font-variant-numeric: tabular-nums;
  }

  span {
    color: var(--td-text-color-secondary);
    font-size: 12px;
  }
}

.permission-policy-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
  margin-top: 12px;
}

.permission-policy-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  gap: 8px;
  color: var(--td-text-color-secondary);
  font-size: 12px;
  overflow-wrap: anywhere;
}

.permission-policy-subject {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 4px;
  align-items: center;
}

.permission-policy-status {
  padding: 1px 5px;
  border-radius: 4px;
  background: var(--td-warning-color-1);
  color: var(--td-warning-color-7);
  white-space: nowrap;
}

.permission-policy-status--active {
  background: var(--td-success-color-1);
  color: var(--td-success-color-7);
}

.small-empty {
  padding: 18px 0;
}

@media (max-width: 760px) {
  .permission-toolbar {
    flex-direction: column;
    align-items: stretch;

    :deep(.t-input-number),
    :deep(.t-button) {
      width: 100%;
    }
  }

  .permission-form-grid,
  .permission-policy-grid,
  .permission-summary {
    grid-template-columns: 1fr;
  }

  .permission-block--wide {
    grid-column: auto;
  }
}
</style>
