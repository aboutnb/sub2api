<template>
  <section class="min-w-0 space-y-4">
    <form class="query-controls grid min-w-0 items-start gap-3 pb-2 sm:grid-cols-2 lg:grid-cols-4 [&>label]:min-w-0" @submit.prevent="search">
      <label class="text-sm">{{ t('qqbot.group') }}<input v-model.trim="filters.group_id" class="input" maxlength="128" data-testid="qq-job-group" /></label>
      <div class="min-w-0 text-sm">{{ t('qqbot.workspace.jobKind') }}<Select v-model="filters.kind" :options="kindOptions" :aria-label="t('qqbot.workspace.jobKind')" data-testid="qq-job-kind" /></div>
      <div class="min-w-0 text-sm">{{ t('common.status') }}<Select v-model="filters.status" :options="statusOptions" :aria-label="t('common.status')" /></div>
      <div class="min-w-0 text-sm">{{ t('qqbot.siteQuery.kindFilter') }}<Select v-model="filters.query_kind" :options="queryKindOptions" :aria-label="t('qqbot.siteQuery.kindFilter')" data-testid="qq-job-query-kind" /></div>
      <div class="min-w-0 text-sm">{{ t('qqbot.siteQuery.statusFilter') }}<Select v-model="filters.query_status" :options="queryStatusOptions" :aria-label="t('qqbot.siteQuery.statusFilter')" data-testid="qq-job-query-status" /></div>
      <label class="text-sm">{{ t('qqbot.workspace.from') }}<input v-model="filters.from" class="input" type="datetime-local" /></label>
      <label class="text-sm">{{ t('qqbot.workspace.to') }}<input v-model="filters.to" class="input" type="datetime-local" /></label>
      <QQMemberPicker v-model="filters.member_id" class="sm:col-span-2 lg:col-span-4" :group-id="filters.group_id" :app-id="appId" :disabled="loading" @select="selectMember" />
      <button type="submit" class="btn btn-primary justify-self-start" :disabled="loading"><Icon name="search" size="sm" />{{ t('common.search') }}</button>
    </form>
    <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
    <p class="text-xs text-gray-500">{{ t('qqbot.workspace.recordsHelp') }}</p>
    <article v-for="job in data.items" :key="job.id" class="min-w-0 space-y-2 border-b border-line py-4 text-sm [overflow-wrap:anywhere]">
      <p class="flex flex-wrap justify-between gap-2"><strong>{{ kindLabel(job.kind || 'event') }} · {{ statuses.includes(job.status) ? t('qqbot.workbench.status.' + job.status) : job.status }}</strong><time :datetime="job.created_at" class="tabular-nums text-ink-muted">{{ new Date(job.created_at).toLocaleString() }}</time></p>
      <p class="break-all text-xs text-gray-500">{{ job.group_id }} · {{ job.member_id }} · {{ job.id }}</p>
      <p v-if="job.trigger_reason || job.decision_reason">{{ job.trigger_reason }} → {{ job.decision_reason || job.status }}</p>
      <div v-if="job.image_decision?.tool" class="border-l-2 border-line pl-3 text-xs">
        <p>{{ t('qqbot.workspace.imageDecision') }}: {{ job.image_decision.tool }} → {{ job.image_decision.review }} → {{ job.image_decision.execution }}</p>
        <p>{{ t('qqbot.workspace.imageReason') }}: {{ job.image_decision.reason }} · {{ job.image_decision.basis || 'none' }}</p>
        <p>{{ t('qqbot.workspace.imageMessageRef') }}: {{ job.image_decision.message_ref }}<span v-if="job.image_decision.plan_ref"> · {{ t('qqbot.workspace.imagePlanRef') }}: {{ job.image_decision.plan_ref }}</span></p>
      </div>
      <div v-if="job.site_query?.kind" class="space-y-1 border-l-2 border-line pl-3 text-xs" data-testid="qq-job-site-query">
        <p>{{ t('qqbot.siteQuery.title') }}: {{ queryLabel('kinds', job.site_query.kind) }} · {{ queryLabel('statuses', job.site_query.status) }}</p>
        <p><span v-if="job.site_query.model">{{ job.site_query.model }} · </span>{{ t('qqbot.siteQuery.page', { page: job.site_query.page }) }} · {{ t('qqbot.siteQuery.duration', { ms: job.site_query.duration_ms }) }}</p>
        <p v-if="job.site_query.error_code">{{ t('qqbot.siteQuery.code') }}: {{ job.site_query.error_code }}</p>
        <p class="text-gray-500">{{ t('qqbot.siteQuery.help') }}</p>
      </div>
      <div v-if="job.chat_execution?.attempts" class="space-y-1 text-xs" data-testid="qq-job-chat-execution">
        <p>{{ t('qqbot.chatExecution.attempts', { attempts: job.chat_execution.attempts, retries: job.chat_execution.retries }) }}</p>
        <p v-if="job.chat_execution.last_error_code">{{ t('qqbot.chatExecution.lastError') }}: {{ job.chat_execution.last_error_code }}</p>
      </div>
      <p>{{ t(job.chat_execution?.usage_complete === false ? 'qqbot.chatExecution.knownTokens' : 'qqbot.chatExecution.tokens') }}: {{ job.input_tokens }} / {{ job.output_tokens }}</p>
      <p v-if="job.chat_execution?.usage_complete === false" class="text-xs text-amber-700 dark:text-amber-300" data-testid="qq-job-usage-incomplete">{{ t('qqbot.chatExecution.incompleteUsage') }}</p>
      <p v-if="job.kind === 'spam_report'" class="text-xs text-gray-500">{{ t('qqbot.workspace.reportReviewHelp') }}</p>
      <p v-if="job.error" class="break-all text-red-600">{{ job.error }}</p>
    </article>
    <p v-if="!loading && !data.items.length">{{ t('common.noData') }}</p>
    <div class="flex flex-wrap items-center justify-between gap-3 text-sm"><span class="tabular-nums text-ink-muted">{{ t('qqbot.recordsPage', { total: data.total, page: data.page, pages }) }}</span><div class="flex flex-wrap gap-2"><button type="button" class="btn btn-ghost" :disabled="loading || data.page <= 1" @click="load(data.page - 1)"><Icon name="chevronLeft" size="sm" />{{ t('qqbot.previousPage') }}</button><button type="button" class="btn btn-ghost" :disabled="loading || data.page >= pages" @click="load(data.page + 1)">{{ t('qqbot.nextPage') }}<Icon name="chevronRight" size="sm" /></button></div></div>
  </section>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import Select from '@/components/common/Select.vue'
import { qqbotAPI, type QQJobPage, type QQMemberOption, type QQSiteQueryKind } from '@/api/qqbot'
import QQMemberPicker from './QQMemberPicker.vue'
const props = defineProps<{ notifications?: boolean; appId?: string; initialStatus?: '' | 'today_failed' | 'active_queue' }>()
const { t, te } = useI18n()
const filters = reactive({ group_id: '', member_id: '', kind: props.notifications ? 'notifications' : '', status: '', query_kind: '', query_status: '', from: '', to: '' })
watch(() => filters.group_id, () => { filters.member_id = '' }, { flush: 'sync' })
function selectMember(member: QQMemberOption) { filters.group_id = member.group_id; filters.member_id = member.member_id }
let applied = { ...filters }
function search() { applied = { ...filters }; void load(1) }
const kinds = ['chat', 'image', 'ambient_chat', 'spam_report', 'notifications', 'price_notification', 'health_notification', 'ranking_notification', 'announcement']
function kindLabel(kind: string) { const key = `qqbot.workspace.jobKinds.${kind}`; return te(key) ? t(key) : kind }
const statuses = ['queued', 'running', 'completed', 'skipped', 'failed', 'delivery_failed', 'expired', 'interrupted', 'cancelled']
const queryKinds: QQSiteQueryKind[] = ['model_price', 'channel_status', 'activity_rules', 'account_balance', 'today_usage', 'lottery_chances']
const queryStatuses = ['succeeded', 'not_found', 'unavailable', 'failed']
const allOption = computed(() => ({ value: '', label: t('qqbot.workspace.all') }))
const kindOptions = computed(() => [allOption.value, ...kinds.map(value => ({ value, label: kindLabel(value) }))])
const statusOptions = computed(() => [
  allOption.value,
  { value: 'today_failed', label: t('qqbot.workspace.todayFailures') },
  { value: 'active_queue', label: t('qqbot.workspace.queue') },
  ...statuses.map(value => ({ value, label: t('qqbot.workbench.status.' + value) })),
])
const queryKindOptions = computed(() => [allOption.value, ...queryKinds.map(value => ({ value, label: queryLabel('kinds', value) }))])
const queryStatusOptions = computed(() => [allOption.value, ...queryStatuses.map(value => ({ value, label: queryLabel('statuses', value) }))])
function queryLabel(group: 'kinds' | 'statuses', value: string) { const key = `qqbot.siteQuery.${group}.${value}`; return te(key) ? t(key) : value }
const loading = ref(false), error = ref('')
const data = ref<QQJobPage>({ items: [], total: 0, page: 1, page_size: 20 })
const pages = computed(() => Math.max(1, Math.ceil(data.value.total / data.value.page_size)))
let request = 0
async function load(page: number) {
 const seq = ++request
 error.value = ''
 if (props.appId === '') { loading.value = false; return }
 loading.value = true
 try {
  const result = await qqbotAPI.jobs({ ...applied, from: applied.from ? new Date(applied.from).toISOString() : '', to: applied.to ? new Date(applied.to).toISOString() : '', page, page_size: 20 })
  if (seq === request) data.value = result
 } catch (e) { if (seq === request) error.value = (e as Error).message } finally { if (seq === request) loading.value = false }
}
watch([() => props.appId, () => props.notifications, () => props.initialStatus], ([appId, notifications, initial], [previousAppId, previousNotifications, previousInitial]) => {
 if (appId !== previousAppId || notifications !== previousNotifications || initial !== previousInitial) {
  ++request
  Object.assign(filters, { group_id: '', member_id: '', status: initial || '', query_kind: '', query_status: '', from: '', to: '' })
  data.value = { items: [], total: 0, page: 1, page_size: 20 }
 }
 filters.kind = notifications ? 'notifications' : ''
 search()
}, { immediate: true })
onBeforeUnmount(() => { ++request })
</script>
