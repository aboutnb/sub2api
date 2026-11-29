<template>
  <BaseDialog
    :show="show"
    :title="t('admin.users.editUser')"
    width="wide"
    @close="$emit('close')"
  >
    <form v-if="user" id="edit-user-form" @submit.prevent="handleUpdateUser" class="query-controls user-edit-layout grid grid-cols-1 gap-5 sm:grid-cols-2">
      <div>
        <label for="edit-user-email" class="input-label">{{ t('admin.users.email') }}</label>
        <input id="edit-user-email" v-model="form.email" type="email" class="input" />
      </div>
      <div>
        <label for="edit-user-password" class="input-label">{{ t('admin.users.password') }}</label>
        <div class="flex gap-2">
          <div class="relative min-w-0 flex-1">
            <input id="edit-user-password" v-model="form.password" type="text" class="input pr-11" :placeholder="t('admin.users.enterNewPassword')" />
            <div v-if="form.password" class="absolute inset-y-0 right-0 flex items-center">
            <button type="button" @click="copyPassword" class="btn btn-ghost btn-icon" :aria-label="t('admin.users.copyPassword')" :title="t('admin.users.copyPassword')" :class="passwordCopied ? 'text-success' : 'text-ink-muted'">
              <svg v-if="passwordCopied" class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" /></svg>
              <svg v-else class="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="1.5"><path stroke-linecap="round" stroke-linejoin="round" d="M15.666 3.888A2.25 2.25 0 0013.5 2.25h-3c-1.03 0-1.9.693-2.166 1.638m7.332 0c.055.194.084.4.084.612v0a.75.75 0 01-.75.75H9a.75.75 0 01-.75-.75v0c0-.212.03-.418.084-.612m7.332 0c.646.049 1.288.11 1.927.184 1.1.128 1.907 1.077 1.907 2.185V19.5a2.25 2.25 0 01-2.25 2.25H6.75A2.25 2.25 0 014.5 19.5V6.257c0-1.108.806-2.057 1.907-2.185a48.208 48.208 0 011.927-.184" /></svg>
            </button>
            </div>
          </div>
          <button type="button" @click="generatePassword" class="btn btn-ghost btn-icon shrink-0" :aria-label="t('admin.users.generatePassword')" :title="t('admin.users.generatePassword')">
            <Icon name="refresh" size="md" />
          </button>
        </div>
      </div>
      <div>
        <label for="edit-user-name" class="input-label">{{ t('admin.users.username') }}</label>
        <input id="edit-user-name" v-model="form.username" type="text" class="input" />
      </div>
      <div>
        <label class="input-label">{{ t('admin.users.form.roleLabel') }}</label>
        <Select
          :aria-label="t('admin.users.form.roleLabel')"
          v-model="form.role"
          :options="roleOptions"
          :searchable="false"
        />
      </div>
      <div class="sm:col-span-2">
        <label for="edit-user-notes" class="input-label">{{ t('admin.users.notes') }}</label>
        <textarea id="edit-user-notes" v-model="form.notes" rows="3" class="input"></textarea>
      </div>
      <div>
        <label for="edit-user-concurrency" class="input-label">{{ t('admin.users.columns.concurrency') }}</label>
        <input
          id="edit-user-concurrency"
          v-model.number="form.concurrency"
          type="number"
          min="-1"
          step="1"
          class="input"
          :placeholder="t('admin.users.form.concurrencyPlaceholder')"
          data-test="concurrency-input"
        />
        <p class="input-hint">{{ t('admin.users.form.concurrencyHint') }}</p>
      </div>
      <div>
        <label for="edit-user-rpm" class="input-label">{{ t('admin.users.form.rpmLimit') }}</label>
        <input
          id="edit-user-rpm"
          v-model.number="form.rpm_limit"
          type="number"
          min="0"
          step="1"
          class="input"
          :placeholder="t('admin.users.form.rpmLimitPlaceholder')"
        />
        <p class="input-hint">{{ t('admin.users.form.rpmLimitHint') }}</p>
      </div>
      <div class="sm:col-span-2 space-y-2 border-t border-line pt-4">
      <label class="flex items-center gap-3">
        <input v-model="form.rechargeBonusEnabled" type="checkbox" role="switch" />
        <span>{{ t('admin.users.rechargeBonusEnabled') }}</span>
      </label>
      <p class="input-hint">{{ t('admin.users.rechargeBonusHint') }}</p>
      <label class="flex items-center gap-3">
        <input v-model="form.defaultModelPricing" type="checkbox" data-test="default-model-pricing" />
        <span>{{ t('admin.users.defaultModelPricing') }}</span>
      </label>
      <p class="input-hint">{{ t('admin.users.defaultModelPricingHint') }}</p>
      </div>
      <div class="sm:col-span-2 space-y-5">
      <UserBonusWriteoff :key="user.id" :user-id="user.id" />
      <UserAttributeForm v-model="form.customAttributes" :user-id="user?.id" />
      </div>
    </form>
    <template #footer>
      <div class="flex flex-wrap justify-end gap-3">
        <button @click="$emit('close')" type="button" class="btn btn-ghost">{{ t('common.cancel') }}</button>
        <button type="submit" form="edit-user-form" :disabled="submitting" class="btn btn-primary">
          {{ submitting ? t('admin.users.updating') : t('common.update') }}
        </button>
      </div>
    </template>
  </BaseDialog>

  <!-- 角色提升为管理员时后端要求 step-up 2FA，弹出 TOTP 验证后自动重试 -->
  <TotpStepUpDialog :controller="stepUp" />
</template>

<script setup lang="ts">
import { computed, ref, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import { adminAPI } from '@/api/admin'
import type { AdminUser, UserAttributeValuesMap } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import UserAttributeForm from '@/components/user/UserAttributeForm.vue'
import UserBonusWriteoff from './UserBonusWriteoff.vue'
import Icon from '@/components/icons/Icon.vue'
import { useStepUp, isStepUpBlocked, isStepUpCancelled, stepUpBlockReason } from '@/composables/useStepUp'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'

const props = defineProps<{ show: boolean, user: AdminUser | null }>()
const emit = defineEmits(['close', 'success'])
const { t } = useI18n(); const appStore = useAppStore(); const { copyToClipboard } = useClipboard()

const submitting = ref(false); const passwordCopied = ref(false)
const roleOptions = computed(() => [
  { value: 'user', label: t('admin.users.roles.user') },
  { value: 'admin', label: t('admin.users.roles.admin') }
])
const form = reactive({
  rechargeBonusEnabled: true,
  defaultModelPricing: false,
  email: '',
  password: '',
  username: '',
  notes: '',
  role: 'user' as AdminUser['role'],
  concurrency: 1,
  rpm_limit: 0,
  customAttributes: {} as UserAttributeValuesMap
})

watch(() => props.user, (u) => {
  if (u) {
    form.rechargeBonusEnabled = !u.recharge_bonus_disabled
    form.defaultModelPricing = !!u.default_model_pricing
    Object.assign(form, { email: u.email, password: '', username: u.username || '', notes: u.notes || '', role: u.role || 'user', concurrency: u.concurrency, rpm_limit: u.rpm_limit ?? 0, customAttributes: {} })
    passwordCopied.value = false
  }
}, { immediate: true })

const generatePassword = () => {
  const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghjkmnpqrstuvwxyz23456789!@#$%^&*'
  let p = ''; for (let i = 0; i < 16; i++) p += chars.charAt(Math.floor(Math.random() * chars.length))
  form.password = p
}
const copyPassword = async () => {
  if (form.password && await copyToClipboard(form.password, t('admin.users.passwordCopied'))) {
    passwordCopied.value = true; setTimeout(() => passwordCopied.value = false, 2000)
  }
}
const stepUp = useStepUp()

const handleUpdateUser = async () => {
  if (!props.user) return
  if (!form.email.trim()) {
    appStore.showError(t('admin.users.emailRequired'))
    return
  }
  // -1 = 禁止请求；0 = 不限制；正数 = 最大并发数
  if (!Number.isInteger(form.concurrency) || form.concurrency < -1) {
    appStore.showError(t('admin.users.concurrencyNonNegative'))
    return
  }
  const userId = props.user.id
  submitting.value = true
  try {
    const data: any = { email: form.email, username: form.username, notes: form.notes, role: form.role, concurrency: form.concurrency, rpm_limit: form.rpm_limit }
    data.recharge_bonus_disabled = !form.rechargeBonusEnabled
    data.default_model_pricing = form.defaultModelPricing
    if (form.password.trim()) data.password = form.password.trim()
    // 提升为管理员属敏感操作：后端返回 STEP_UP_REQUIRED 时弹 TOTP 验证并重试
    await stepUp.run(() => adminAPI.users.update(userId, data))
    if (Object.keys(form.customAttributes).length > 0) await adminAPI.userAttributes.updateUserAttributeValues(userId, form.customAttributes)
    appStore.showSuccess(t('admin.users.userUpdated'))
    emit('success'); emit('close')
  } catch (e: any) {
    if (isStepUpCancelled(e)) {
      // 用户主动取消二次验证：静默返回，表单保持打开。
    } else if (isStepUpBlocked(e)) {
      appStore.showError(
        stepUpBlockReason(e) === 'STEP_UP_ADMIN_API_KEY_FORBIDDEN'
          ? t('stepUp.adminApiKeyForbidden')
          : t('stepUp.notEnabled')
      )
    } else {
      appStore.showError(e?.message || t('admin.users.failedToUpdate'))
    }
  } finally { submitting.value = false }
}
</script>
