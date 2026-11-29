<template>
  <AppLayout>
    <div class="mx-auto max-w-7xl space-y-5">
      <div class="flex flex-col gap-3 border-b border-line pb-5 sm:flex-row sm:items-end sm:justify-between dark:border-line">
        <div class="grid min-w-0 grid-cols-3 gap-3 sm:gap-6">
          <div>
            <div class="text-xs font-medium text-ink-muted dark:text-ink-muted">{{ t('admin.emailBroadcasts.eligibleRecipients') }}</div>
            <div class="mt-1 break-words text-xl font-semibold tabular-nums text-ink-strong">{{ eligibleRecipients }}</div>
          </div>
          <div>
            <div class="text-xs font-medium text-ink-muted dark:text-ink-muted">{{ t('admin.emailBroadcasts.activeTasks') }}</div>
            <div class="mt-1 break-words text-xl font-semibold tabular-nums text-ink-strong">{{ activeTaskCount }}</div>
          </div>
          <div>
            <div class="text-xs font-medium text-ink-muted dark:text-ink-muted">{{ t('admin.emailBroadcasts.completedTasks') }}</div>
            <div class="mt-1 break-words text-xl font-semibold tabular-nums text-ink-strong">{{ completedTaskCount }}</div>
          </div>
        </div>
        <div class="flex flex-wrap gap-2">
          <router-link :to="{ path: '/admin/settings', query: { tab: 'email' } }" class="btn btn-ghost">
            <Icon name="edit" size="sm" class="mr-1.5" />
            {{ t('admin.emailBroadcasts.templateSettings') }}
          </router-link>
          <button type="button" class="btn btn-ghost btn-icon" :disabled="loading" :aria-label="t('admin.emailBroadcasts.refresh')" :title="t('admin.emailBroadcasts.refresh')" @click="refreshAll">
            <Icon name="refresh" size="sm" :class="loading ? 'animate-spin' : ''" />
          </button>
          <button class="btn btn-primary" @click="openCreateDialog">
            <Icon name="plus" size="sm" class="mr-1.5" />
            {{ t('admin.emailBroadcasts.newTask') }}
          </button>
        </div>
      </div>

      <div class="broadcast-task-list min-w-0">
        <div v-if="loading && tasks.length === 0" class="flex items-center justify-center py-20">
          <span class="h-7 w-7 animate-spin rounded-full border-2 border-line border-t-primary-600 dark:border-line-strong dark:border-t-primary-400"></span>
        </div>
        <div v-else-if="tasks.length === 0" class="py-20 text-center text-sm text-ink-muted dark:text-ink-muted">
          <Icon name="mail" size="xl" class="mx-auto mb-3 text-ink-muted dark:text-ink-muted" />
          {{ t('admin.emailBroadcasts.noTasks') }}
        </div>

        <div v-else>
          <div class="broadcast-task-heading hidden gap-4 border-b border-line py-3 text-xs font-medium text-ink-muted">
            <span>{{ t('admin.emailBroadcasts.task') }}</span>
            <span>{{ t('common.status') }}</span>
            <span>{{ t('admin.emailBroadcasts.progress') }}</span>
            <span>{{ t('admin.emailBroadcasts.schedule') }}</span>
            <span class="text-right">{{ t('admin.emailBroadcasts.actions') }}</span>
          </div>

          <article
            v-for="task in tasks"
            :key="task.id"
            class="broadcast-task-row grid gap-4 border-b border-line py-4 last:border-b-0 dark:border-line/70"
          >
            <div class="min-w-0">
              <div class="break-words text-sm font-semibold text-ink-strong">{{ task.title }}</div>
              <div class="mt-1 flex flex-wrap items-center gap-x-2 text-xs text-ink-muted dark:text-ink-muted">
                <span>#{{ task.id }}</span>
                <span class="min-w-0 break-words">{{ task.variables.broadcast_heading_zh || task.variables.broadcast_heading_en || task.variables.maintenance_title }}</span>
              </div>
            </div>

            <div>
              <span class="inline-flex rounded px-2 py-1 text-xs font-medium" :class="statusClass(task.status)">
                {{ t(`admin.emailBroadcasts.status.${task.status}`) }}
              </span>
            </div>

            <div>
              <div class="flex flex-wrap items-center justify-between gap-2 text-xs tabular-nums text-ink">
                <span>{{ task.sent_count + task.failed_count }} / {{ task.total_recipients }}</span>
                <span>{{ progressPercent(task) }}%</span>
              </div>
              <div class="mt-2 h-1.5 overflow-hidden rounded-full bg-surface-muted" role="progressbar" :aria-label="`${t('admin.emailBroadcasts.progress')}: ${task.title}`" :aria-valuenow="progressPercent(task)" :aria-valuemin="0" :aria-valuemax="100">
                <div class="h-full bg-primary-500 transition-[width] motion-reduce:transition-none" :style="{ width: `${progressPercent(task)}%` }"></div>
              </div>
              <div class="mt-2 flex flex-wrap gap-x-3 gap-y-1 text-xs tabular-nums">
                <span class="text-emerald-700 dark:text-emerald-400">{{ t('admin.emailBroadcasts.sent') }} {{ task.sent_count }}</span>
                <span :class="task.failed_count ? 'text-red-600 dark:text-red-400' : 'text-ink-muted'">{{ t('admin.emailBroadcasts.failed') }} {{ task.failed_count }}</span>
                <span v-if="pendingCount(task) > 0" class="text-ink-muted dark:text-ink-muted">{{ t('admin.emailBroadcasts.pendingCount', { count: pendingCount(task) }) }}</span>
              </div>
            </div>

            <div class="min-w-0 break-words text-xs text-ink">
              <div>{{ formatDateTime(task.scheduled_at) }}</div>
              <div class="mt-1 text-ink-muted">{{ audienceLabel(task) }}</div>
            </div>

            <div class="broadcast-task-actions flex items-center justify-start gap-1">
              <button
                v-if="task.failed_count > 0"
                type="button"
                class="btn btn-ghost btn-icon text-danger"
                :title="t('admin.emailBroadcasts.viewFailures')"
                :aria-label="t('admin.emailBroadcasts.viewFailures')"
                @click="openFailures(task)"
              >
                <Icon name="exclamationCircle" size="sm" />
              </button>
              <button
                v-if="task.status === 'partially_failed'"
                type="button"
                class="btn btn-ghost btn-icon btn-sm"
                :title="t('admin.emailBroadcasts.retryFailed')"
                :aria-label="t('admin.emailBroadcasts.retryFailed')"
                @click="requestTaskAction('retry', task)"
              >
                <Icon name="refresh" size="sm" />
              </button>
              <button
                v-if="isCancelable(task.status)"
                type="button"
                class="btn btn-ghost btn-icon text-danger"
                :title="t('admin.emailBroadcasts.cancel')"
                :aria-label="t('admin.emailBroadcasts.cancel')"
                @click="requestTaskAction('cancel', task)"
              >
                <Icon name="x" size="sm" />
              </button>
            </div>
          </article>
        </div>
      </div>

      <Pagination
        v-if="pagination.total > pagination.page_size"
        :page="pagination.page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        @update:page="changePage"
        @update:pageSize="changePageSize"
      />
    </div>

    <BaseDialog :show="showCreateDialog" :title="t('admin.emailBroadcasts.newTask')" :pending="creating || testing" width="extra-wide" @close="closeCreateDialog">
      <form id="email-broadcast-form" class="space-y-6" @submit.prevent="requestCreate">
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div>
            <label for="broadcast-preset" class="input-label">{{ t('admin.emailBroadcasts.preset') }}</label>
            <Select id="broadcast-preset" v-model="form.preset" :options="presetOptions" :aria-label="t('admin.emailBroadcasts.preset')" @change="applyPreset(form.preset)" />
          </div>
          <div>
            <label for="broadcast-title" class="input-label">{{ t('admin.emailBroadcasts.taskTitle') }}</label>
            <input id="broadcast-title" v-model.trim="form.title" class="input" maxlength="200" required />
          </div>
        </div>

        <div class="border-t border-line pt-5 dark:border-line">
          <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
            <label class="input-label mb-0">{{ t('admin.emailBroadcasts.content') }}</label>
            <div class="inline-flex gap-3" role="group" :aria-label="t('admin.emailBroadcasts.content')">
              <button type="button" class="btn btn-ghost" :aria-pressed="contentLocale === 'zh'" @click="contentLocale = 'zh'">中文</button>
              <button type="button" class="btn btn-ghost" :aria-pressed="contentLocale === 'en'" @click="contentLocale = 'en'">English</button>
            </div>
          </div>

          <div class="grid min-w-0 gap-6 lg:grid-cols-2">
            <div v-if="contentLocale === 'zh'" class="space-y-4">
              <div>
                <label for="broadcast-subject-zh" class="input-label">{{ t('admin.emailBroadcasts.emailSubject') }}</label>
                <input id="broadcast-subject-zh" v-model.trim="form.subject_zh" class="input" maxlength="200" required />
              </div>
              <div>
                <label for="broadcast-heading-zh" class="input-label">{{ t('admin.emailBroadcasts.emailHeading') }}</label>
                <input id="broadcast-heading-zh" v-model.trim="form.heading_zh" class="input" maxlength="300" required />
              </div>
              <div>
                <label for="broadcast-body-zh" class="input-label">{{ t('admin.emailBroadcasts.emailBody') }}</label>
                <textarea id="broadcast-body-zh" v-model="form.body_zh" class="input" rows="7" maxlength="20000" required></textarea>
              </div>
              <div>
                <label for="broadcast-action-zh" class="input-label">{{ t('admin.emailBroadcasts.emailAction') }}</label>
                <textarea id="broadcast-action-zh" v-model="form.action_zh" class="input" rows="2" maxlength="2000"></textarea>
              </div>
            </div>
            <div v-else class="space-y-4">
              <div>
                <label for="broadcast-subject-en" class="input-label">{{ t('admin.emailBroadcasts.emailSubject') }}</label>
                <input id="broadcast-subject-en" v-model.trim="form.subject_en" class="input" maxlength="200" />
              </div>
              <div>
                <label for="broadcast-heading-en" class="input-label">{{ t('admin.emailBroadcasts.emailHeading') }}</label>
                <input id="broadcast-heading-en" v-model.trim="form.heading_en" class="input" maxlength="300" />
              </div>
              <div>
                <label for="broadcast-body-en" class="input-label">{{ t('admin.emailBroadcasts.emailBody') }}</label>
                <textarea id="broadcast-body-en" v-model="form.body_en" class="input" rows="7" maxlength="20000"></textarea>
              </div>
              <div>
                <label for="broadcast-action-en" class="input-label">{{ t('admin.emailBroadcasts.emailAction') }}</label>
                <textarea id="broadcast-action-en" v-model="form.action_en" class="input" rows="2" maxlength="2000"></textarea>
              </div>
            </div>

            <div class="min-w-0 border-t border-line pt-5 lg:border-l lg:border-t-0 lg:pl-6 lg:pt-0 [overflow-wrap:anywhere]">
              <div class="text-xs font-semibold uppercase text-ink-muted">{{ t('admin.emailBroadcasts.preview') }}</div>
              <div class="mt-3 break-words text-base font-semibold text-ink-strong">{{ previewContent.subject }}</div>
              <div class="mt-4 border-t border-line pt-4 dark:border-line">
                <div class="break-words text-lg font-semibold text-ink-strong">{{ previewContent.heading }}</div>
                <div class="mt-3 whitespace-pre-line break-words text-sm leading-6 text-ink dark:text-ink-muted">{{ previewContent.body }}</div>
                <div v-if="previewContent.action" class="mt-4 break-words text-sm font-medium text-ink-strong">{{ previewContent.action }}</div>
              </div>
            </div>
          </div>
        </div>

        <div class="border-t border-line pt-5 dark:border-line">
          <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
            <div>
              <label for="broadcast-audience-mode" class="input-label">{{ t('admin.emailBroadcasts.audience') }}</label>
              <Select id="broadcast-audience-mode" v-model="form.audience_mode" :options="audienceOptions" :aria-label="t('admin.emailBroadcasts.audience')" @change="loadEstimate" />
            </div>
            <div v-if="form.audience_mode === 'role'">
              <label for="broadcast-audience-role" class="input-label">{{ t('admin.emailBroadcasts.role') }}</label>
              <Select id="broadcast-audience-role" v-model="form.audience_role" :options="roleOptions" :aria-label="t('admin.emailBroadcasts.role')" @change="loadEstimate" />
            </div>
            <fieldset v-if="form.audience_mode === 'groups'" class="min-w-0 md:col-span-2">
              <legend class="input-label">{{ t('admin.emailBroadcasts.groups') }}</legend>
              <div class="grid max-h-52 gap-x-6 overflow-y-auto sm:grid-cols-2">
                <label v-for="group in groups" :key="group.id" class="flex min-h-11 cursor-pointer items-center gap-3 border-b border-line py-2 text-sm text-ink">
                  <input v-model="form.audience_group_ids" type="checkbox" :value="group.id" class="h-4 w-4 shrink-0 accent-primary-600 dark:accent-primary-400" @change="loadEstimate" />
                  <span class="min-w-0 break-words">{{ group.name }}</span>
                </label>
                <p v-if="groups.length === 0" class="py-3 text-sm text-ink-muted">{{ t('common.noOptionsFound') }}</p>
              </div>
            </fieldset>
            <div v-if="form.audience_mode === 'selected'" class="md:col-span-2">
              <label for="broadcast-audience-emails" class="input-label">{{ t('admin.emailBroadcasts.selectedEmails') }}</label>
              <textarea id="broadcast-audience-emails" v-model="form.audience_emails" class="input font-mono" rows="4" :placeholder="t('admin.emailBroadcasts.selectedEmailsPlaceholder')" @blur="loadEstimate"></textarea>
            </div>
            <div v-if="form.audience_mode === 'inactive'">
              <label for="broadcast-inactive-days" class="input-label">{{ t('admin.emailBroadcasts.inactiveDays') }}</label>
              <input id="broadcast-inactive-days" v-model.number="form.inactive_days" type="number" min="1" max="3650" step="1" class="input" @change="loadEstimate" />
              <div class="mt-1 text-xs text-ink-muted dark:text-ink-muted">{{ t('admin.emailBroadcasts.inactiveDaysHelp') }}</div>
            </div>
          </div>
        </div>

        <div class="border-t border-line pt-5 dark:border-line">
          <label class="input-label">{{ t('admin.emailBroadcasts.deliveryTime') }}</label>
          <div class="flex flex-wrap gap-3" role="group" :aria-label="t('admin.emailBroadcasts.deliveryTime')">
            <button type="button" class="btn btn-ghost" :aria-pressed="form.delivery_mode === 'immediate'" @click="form.delivery_mode = 'immediate'">
              {{ t('admin.emailBroadcasts.immediate') }}
            </button>
            <button type="button" class="btn btn-ghost" :aria-pressed="form.delivery_mode === 'scheduled'" @click="form.delivery_mode = 'scheduled'">
              {{ t('admin.emailBroadcasts.scheduled') }}
            </button>
          </div>
          <div v-if="form.delivery_mode === 'scheduled'" class="mt-3 max-w-sm">
            <label for="broadcast-scheduled-at" class="input-label">{{ t('admin.emailBroadcasts.scheduledAt') }}</label>
            <input id="broadcast-scheduled-at" v-model="form.scheduled_at" type="datetime-local" class="input" required />
          </div>
        </div>

        <div class="border-t border-line pt-5 dark:border-line">
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_130px_auto] sm:items-end">
            <div>
              <label for="broadcast-test-email" class="input-label">{{ t('admin.emailBroadcasts.testRecipient') }}</label>
              <input id="broadcast-test-email" v-model.trim="form.test_email" type="email" class="input" />
            </div>
            <div>
              <label for="broadcast-test-locale" class="input-label">{{ t('admin.emailBroadcasts.testLocale') }}</label>
              <Select id="broadcast-test-locale" v-model="form.test_locale" :options="localeOptions" :aria-label="t('admin.emailBroadcasts.testLocale')" />
            </div>
            <button type="button" class="btn btn-ghost" :disabled="creating || testing || !form.test_email" @click="sendTest">
              <Icon name="mail" size="sm" class="mr-1.5" />
              {{ testing ? t('admin.emailBroadcasts.testing') : t('admin.emailBroadcasts.sendTest') }}
            </button>
          </div>
        </div>

        <div class="border-l-2 border-amber-400 py-1 pl-4 text-sm text-ink">
          <div class="mt-1 text-xs leading-5">{{ t('admin.emailBroadcasts.confirmAudienceFlexible') }}</div>
          <div class="text-xs leading-5">{{ t('admin.emailBroadcasts.templateSnapshot') }}</div>
        </div>
      </form>
      <template #footer>
        <div class="flex w-full flex-wrap items-center justify-between gap-3">
          <p class="min-w-0 text-sm text-ink-muted" role="status" aria-live="polite">
            <span class="font-semibold tabular-nums text-ink-strong">{{ audienceEstimateLoading ? '...' : eligibleRecipients }}</span>
            {{ t('admin.emailBroadcasts.recipients') }}
          </p>
          <div class="ml-auto flex flex-wrap justify-end gap-2">
          <button type="button" class="btn btn-ghost" :disabled="creating || testing" @click="closeCreateDialog">{{ t('common.cancel') }}</button>
          <button type="submit" form="email-broadcast-form" class="btn btn-primary" :disabled="creating || testing || eligibleRecipients === 0">
            {{ creating ? t('admin.emailBroadcasts.creating') : t('admin.emailBroadcasts.create') }}
          </button>
          </div>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog :show="showFailuresDialog" :title="t('admin.emailBroadcasts.failedRecipients')" width="wide" @close="showFailuresDialog = false">
      <div v-if="failuresLoading" class="flex justify-center py-12">
        <span class="h-6 w-6 animate-spin rounded-full border-2 border-line border-t-primary-600"></span>
      </div>
      <div v-else-if="failedRecipients.length === 0" class="py-12 text-center text-sm text-ink-muted">
        {{ t('admin.emailBroadcasts.noFailures') }}
      </div>
      <div v-else class="divide-y divide-line dark:divide-line">
        <div v-for="recipient in failedRecipients" :key="recipient.id" class="grid min-w-0 gap-2 py-3 text-sm sm:grid-cols-[minmax(0,1fr)_auto_minmax(0,1.5fr)]">
          <div class="break-all font-medium text-ink-strong dark:text-white">{{ recipient.email }}</div>
          <div class="text-ink-muted">{{ t('admin.emailBroadcasts.attempts') }}: {{ recipient.attempts }}</div>
          <div class="min-w-0 text-red-600 [overflow-wrap:anywhere] dark:text-red-400">{{ recipient.last_error || '-' }}</div>
        </div>
      </div>
    </BaseDialog>
    <ConfirmDialog
      :show="confirmation !== null"
      :title="confirmation?.title ?? ''"
      :message="confirmation?.message ?? ''"
      :danger="confirmation?.danger ?? false"
      :pending="confirmationPending"
      @confirm="executeConfirmation"
      @cancel="dismissConfirmation"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type {
  EmailBroadcastAudience,
  EmailBroadcastAudienceMode,
  EmailBroadcastEvent,
  EmailBroadcastPayload,
  EmailBroadcastRecipient,
  EmailBroadcastStatus,
  EmailBroadcastTask
} from '@/api/admin'
import type { AdminGroup } from '@/types'
import { useAppStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateTime } from '@/utils/format'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'

const { t, locale } = useI18n()
const appStore = useAppStore()
const tasks = ref<EmailBroadcastTask[]>([])
const eligibleRecipients = ref(0)
const loading = ref(false)
const creating = ref(false)
const confirmation = ref<{ title: string; message: string; danger: boolean; run: () => Promise<void> } | null>(null)
const confirmationPending = ref(false)
const testing = ref(false)
const audienceEstimateLoading = ref(false)
const showCreateDialog = ref(false)
const showFailuresDialog = ref(false)
const failuresLoading = ref(false)
const failedRecipients = ref<EmailBroadcastRecipient[]>([])
const groups = ref<AdminGroup[]>([])
const contentLocale = ref<'zh' | 'en'>('zh')
const pagination = reactive({ page: 1, page_size: 20, total: 0 })

const activeTaskCount = computed(() => tasks.value.filter(task => ['scheduled', 'pending', 'running'].includes(task.status)).length)
const completedTaskCount = computed(() => tasks.value.filter(task => ['succeeded', 'partially_failed'].includes(task.status)).length)

function localInput(date: Date): string {
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

type BroadcastPreset = 'domain_migration' | 'maintenance' | 'service_notice' | 'reactivation' | 'custom'
const presetOptions = computed(() => Object.entries({ domain_migration: 'domainMigration', maintenance: 'maintenance', service_notice: 'serviceNotice', reactivation: 'reactivation', custom: 'custom' }).map(([value, label]) => ({ value, label: t(`admin.emailBroadcasts.presets.${label}`) })))
const audienceOptions = computed(() => ['all', 'role', 'groups', 'selected', 'inactive'].map(value => ({ value, label: t(`admin.emailBroadcasts.audiences.${value}`) })))
const roleOptions = computed(() => ['user', 'admin'].map(value => ({ value, label: t(`admin.emailBroadcasts.roles.${value}`) })))
const localeOptions = [{ value: 'zh', label: '中文' }, { value: 'en', label: 'English' }]

const presetContent: Record<Exclude<BroadcastPreset, 'custom'>, Record<string, string>> = {
  domain_migration: {
    title: '服务器升级及域名迁移通知',
    subject_zh: '服务器升级及域名迁移通知',
    heading_zh: '服务器升级与服务迁移',
    body_zh: '为提升服务稳定性，平台将进行服务器升级与服务迁移。\n\n迁移完成后，请优先使用新域名：https://aivoza.com/\n\n原域名 https://flowai.cyou/ 将继续保留并可正常访问，账号、服务配置及使用方式保持不变。',
    action_zh: '升级期间 API、网页及管理后台可能短暂不可用，请提前保存正在进行的工作。如遇访问异常，请稍后重试或切换至新域名。',
    subject_en: 'Server upgrade and domain migration notice',
    heading_en: 'Server upgrade and service migration',
    body_en: 'To improve service stability, we will upgrade and migrate the platform.\n\nAfter the migration, please use our new domain: https://aivoza.com/\n\nThe existing https://flowai.cyou/ domain will remain available. Your account, service configuration, and usage remain unchanged.',
    action_en: 'The API, website, and admin console may be briefly unavailable during the upgrade. Please save ongoing work and retry later if needed.'
  },
  maintenance: {
    title: '服务器维护通知',
    subject_zh: '服务器维护通知',
    heading_zh: '计划服务器维护',
    body_zh: '为提升服务稳定性，平台将进行计划维护。维护期间部分服务可能短暂不可用。',
    action_zh: '请提前保存正在进行的工作，维护完成后无需额外操作。',
    subject_en: 'Planned server maintenance',
    heading_en: 'Planned server maintenance',
    body_en: 'We will perform planned maintenance to improve service stability. Some services may be briefly unavailable during the maintenance window.',
    action_en: 'Please save ongoing work in advance. No additional action is required after maintenance.'
  },
  service_notice: {
    title: '服务通知',
    subject_zh: '服务通知',
    heading_zh: '服务更新',
    body_zh: '我们有一项服务更新需要告知您。请在发送前编辑此处内容。',
    action_zh: '',
    subject_en: 'Service notice',
    heading_en: 'Service update',
    body_en: 'We have a service update to share. Edit this content before sending.',
    action_en: ''
  },
  reactivation: {
    title: '未活跃用户召回',
    subject_zh: '好久不见，欢迎回来',
    heading_zh: '我们期待您的再次使用',
    body_zh: '您好！您已有一段时间未使用我们的服务。平台近期持续优化了稳定性和使用体验，欢迎回来看看最新变化。',
    action_zh: '访问 https://aivoza.com/ 登录原账号即可继续使用，原有账号信息和配置保持不变。',
    subject_en: 'It has been a while — welcome back',
    heading_en: 'We would love to see you again',
    body_en: 'You have not used our service for a while. We have continued improving reliability and the overall experience, and invite you to see what is new.',
    action_en: 'Visit https://aivoza.com/ and sign in with your existing account. Your account information and configuration remain unchanged.'
  }
}

function initialForm() {
  const scheduled = new Date(Date.now() + 10 * 60 * 1000)
  return {
    preset: 'domain_migration' as BroadcastPreset,
    title: presetContent.domain_migration.title,
    subject_zh: presetContent.domain_migration.subject_zh,
    heading_zh: presetContent.domain_migration.heading_zh,
    body_zh: presetContent.domain_migration.body_zh,
    action_zh: presetContent.domain_migration.action_zh,
    subject_en: presetContent.domain_migration.subject_en,
    heading_en: presetContent.domain_migration.heading_en,
    body_en: presetContent.domain_migration.body_en,
    action_en: presetContent.domain_migration.action_en,
    event: 'system.broadcast' as EmailBroadcastEvent,
    audience_mode: 'all' as EmailBroadcastAudienceMode,
    audience_role: 'user' as 'admin' | 'user',
    audience_group_ids: [] as number[],
    audience_emails: '',
    inactive_days: 7,
    delivery_mode: 'immediate' as 'immediate' | 'scheduled',
    scheduled_at: localInput(scheduled),
    test_email: '',
    test_locale: (locale.value.startsWith('zh') ? 'zh' : 'en') as 'zh' | 'en'
  }
}

const form = reactive(initialForm())

function resetForm() {
  Object.assign(form, initialForm())
  contentLocale.value = locale.value.startsWith('zh') ? 'zh' : 'en'
}

function applyPreset(preset: BroadcastPreset) {
  if (preset === 'custom') {
    Object.assign(form, {
      title: '', subject_zh: '', heading_zh: '', body_zh: '', action_zh: '',
      subject_en: '', heading_en: '', body_en: '', action_en: '', event: 'system.broadcast'
    })
    return
  }
  Object.assign(form, presetContent[preset], {
    event: preset === 'reactivation' ? 'system.reactivation' : 'system.broadcast'
  })
  if (preset === 'reactivation') {
    form.audience_mode = 'inactive'
    form.inactive_days = 7
    void loadEstimate()
  }
}

const previewContent = computed(() => contentLocale.value === 'zh'
  ? { subject: form.subject_zh, heading: form.heading_zh, body: form.body_zh, action: form.action_zh }
  : { subject: form.subject_en || form.subject_zh, heading: form.heading_en || form.heading_zh, body: form.body_en || form.body_zh, action: form.action_en || form.action_zh })

function audiencePayload(): EmailBroadcastAudience {
  if (form.audience_mode === 'role') return { mode: 'role', roles: [form.audience_role] }
  if (form.audience_mode === 'groups') return { mode: 'groups', group_ids: form.audience_group_ids.map(Number) }
  if (form.audience_mode === 'selected') {
    return {
      mode: 'selected',
      emails: form.audience_emails.split(/[\n,;]+/).map(email => email.trim()).filter(Boolean)
    }
  }
  if (form.audience_mode === 'inactive') return { mode: 'inactive', inactive_days: Number(form.inactive_days) }
  return { mode: 'all' }
}

function audienceReady() {
  const audience = audiencePayload()
  if (audience.mode === 'groups') return Boolean(audience.group_ids?.length)
  if (audience.mode === 'selected') return Boolean(audience.emails?.length)
  if (audience.mode === 'inactive') return Number(audience.inactive_days) >= 1 && Number(audience.inactive_days) <= 3650
  return true
}

function broadcastPayload(): EmailBroadcastPayload {
  return {
    event: form.event,
    subject_zh: form.subject_zh,
    heading_zh: form.heading_zh,
    body_zh: form.body_zh,
    action_zh: form.action_zh,
    subject_en: form.subject_en,
    heading_en: form.heading_en,
    body_en: form.body_en,
    action_en: form.action_en,
    audience: audiencePayload()
  }
}

function contentComplete() {
  return [form.subject_zh, form.heading_zh, form.body_zh].every(value => value.trim())
}

async function loadTasks() {
  loading.value = true
  try {
    const response = await adminAPI.emailBroadcasts.list(pagination.page, pagination.page_size)
    tasks.value = response.items || []
    pagination.total = response.total
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.emailBroadcasts.loadFailed')))
  } finally {
    loading.value = false
  }
}

async function loadEstimate() {
  if (showCreateDialog.value && !audienceReady()) {
    eligibleRecipients.value = 0
    return
  }
  audienceEstimateLoading.value = true
  try {
    const audience = showCreateDialog.value ? audiencePayload() : undefined
    eligibleRecipients.value = (await adminAPI.emailBroadcasts.estimate(audience)).eligible_recipients
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.emailBroadcasts.loadFailed')))
  } finally {
    audienceEstimateLoading.value = false
  }
}

async function loadGroups() {
  if (groups.value.length > 0) return
  try {
    groups.value = await adminAPI.groups.getAll()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.emailBroadcasts.loadGroupsFailed')))
  }
}

async function refreshAll() {
  await Promise.all([loadTasks(), loadEstimate()])
}

async function openCreateDialog() {
  resetForm()
  showCreateDialog.value = true
  await Promise.all([loadGroups(), loadEstimate()])
}

function closeCreateDialog() {
  if (!creating.value && !testing.value) {
    showCreateDialog.value = false
    loadEstimate()
  }
}

async function sendTest() {
  if (!contentComplete()) {
    appStore.showError(t('admin.emailBroadcasts.placeholdersMissing'))
    return
  }
  testing.value = true
  try {
    await adminAPI.emailBroadcasts.sendTest({ ...broadcastPayload(), email: form.test_email, locale: form.test_locale })
    appStore.showSuccess(t('admin.emailBroadcasts.testSuccess'))
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.emailBroadcasts.testFailed')))
  } finally {
    testing.value = false
  }
}

function requestCreate() {
  if (confirmation.value || creating.value || testing.value) return
  if (!form.title || !contentComplete() || !audienceReady()) {
    appStore.showError(t('admin.emailBroadcasts.placeholdersMissing'))
    return
  }
  confirmation.value = {
    title: t('admin.emailBroadcasts.create'),
    message: t('admin.emailBroadcasts.createConfirm', { count: eligibleRecipients.value }),
    danger: false,
    run: createTask
  }
}

function requestTaskAction(action: 'retry' | 'cancel', task: EmailBroadcastTask) {
  if (confirmation.value) return
  confirmation.value = {
    title: t(`admin.emailBroadcasts.${action === 'retry' ? 'retryFailed' : 'cancel'}`),
    message: `${task.title}\n${t(`admin.emailBroadcasts.${action}Confirm`)}`,
    danger: action === 'cancel',
    run: () => action === 'retry' ? retryTask(task) : cancelTask(task)
  }
}

function dismissConfirmation() {
  if (!confirmationPending.value) confirmation.value = null
}

async function executeConfirmation() {
  if (!confirmation.value || confirmationPending.value) return
  confirmationPending.value = true
  try {
    await confirmation.value.run()
  } finally {
    confirmationPending.value = false
    confirmation.value = null
  }
}

async function createTask() {
  if (!form.title || !contentComplete() || !audienceReady()) {
    appStore.showError(t('admin.emailBroadcasts.placeholdersMissing'))
    return
  }
  creating.value = true
  try {
    const payload: EmailBroadcastPayload = { ...broadcastPayload(), title: form.title }
    if (form.delivery_mode === 'scheduled') payload.scheduled_at = new Date(form.scheduled_at).toISOString()
    await adminAPI.emailBroadcasts.create(payload)
    appStore.showSuccess(t('admin.emailBroadcasts.createSuccess'))
    showCreateDialog.value = false
    await refreshAll()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.emailBroadcasts.createFailed')))
  } finally {
    creating.value = false
  }
}

function audienceLabel(task: EmailBroadcastTask) {
  const mode = task.audience?.mode || 'all'
  if (mode === 'inactive') return t('admin.emailBroadcasts.audienceDetails.inactive', { days: task.audience.inactive_days })
  return t(`admin.emailBroadcasts.audiences.${mode}`)
}

function progressPercent(task: EmailBroadcastTask) {
  if (!task.total_recipients) return 0
  return Math.min(100, Math.round(((task.sent_count + task.failed_count) / task.total_recipients) * 100))
}

function pendingCount(task: EmailBroadcastTask) {
  return Math.max(0, task.total_recipients - task.sent_count - task.failed_count)
}

function isCancelable(status: EmailBroadcastStatus) {
  return ['scheduled', 'pending', 'running'].includes(status)
}

function statusClass(status: EmailBroadcastStatus) {
  if (status === 'succeeded') return 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-300'
  if (status === 'partially_failed') return 'bg-red-50 text-red-700 dark:bg-red-950/40 dark:text-red-300'
  if (status === 'canceled') return 'bg-surface-muted text-ink dark:bg-surface-muted dark:text-ink-muted'
  if (status === 'running') return 'bg-blue-50 text-blue-700 dark:bg-blue-950/40 dark:text-blue-300'
  return 'bg-amber-50 text-amber-700 dark:bg-amber-950/40 dark:text-amber-300'
}

async function cancelTask(task: EmailBroadcastTask) {
  try {
    await adminAPI.emailBroadcasts.cancel(task.id)
    appStore.showSuccess(t('admin.emailBroadcasts.cancelSuccess'))
    await loadTasks()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.emailBroadcasts.operationFailed')))
  }
}

async function retryTask(task: EmailBroadcastTask) {
  try {
    const result = await adminAPI.emailBroadcasts.retryFailed(task.id)
    appStore.showSuccess(t('admin.emailBroadcasts.retrySuccess', { count: result.retried_recipients }))
    await loadTasks()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.emailBroadcasts.operationFailed')))
  }
}

async function openFailures(task: EmailBroadcastTask) {
  showFailuresDialog.value = true
  failuresLoading.value = true
  failedRecipients.value = []
  try {
    failedRecipients.value = (await adminAPI.emailBroadcasts.listRecipients(task.id, 'failed')).items || []
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('admin.emailBroadcasts.loadFailed')))
  } finally {
    failuresLoading.value = false
  }
}

function changePage(page: number) {
  pagination.page = page
  loadTasks()
}

function changePageSize(pageSize: number) {
  pagination.page = 1
  pagination.page_size = pageSize
  loadTasks()
}

let refreshTimer: number | undefined
onMounted(async () => {
  await refreshAll()
  refreshTimer = window.setInterval(() => {
    if (tasks.value.some(task => isCancelable(task.status))) loadTasks()
  }, 5000)
})
onUnmounted(() => {
  if (refreshTimer) window.clearInterval(refreshTimer)
})
</script>

<style scoped>
.broadcast-task-list { container-type: inline-size; }
.broadcast-task-row > div { min-width: 0; }
@container (min-width: 600px) and (max-width: 979px) {
  .broadcast-task-row { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); }
  .broadcast-task-row > div:first-child { grid-column: 1 / -1; }
  .broadcast-task-actions { justify-content: flex-end; }
}
@container (min-width: 980px) {
  .broadcast-task-heading, .broadcast-task-row {
    display: grid;
    grid-template-columns: minmax(200px, 1.5fr) 100px minmax(180px, 1fr) 150px 130px;
    align-items: center;
  }
  .broadcast-task-actions { justify-content: flex-end; }
}
</style>
