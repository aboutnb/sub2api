<template>
  <QQWorkspace>
    <div class="qq-overview space-y-5">
      <header class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 class="font-semibold">{{ t('qqbot.console.title') }}</h1>
          <p v-if="updated" class="mt-1 text-xs text-ink-muted">{{ t('qqbot.workbench.updated', { time: updated }) }}</p>
        </div>
        <div class="flex flex-wrap gap-2">
          <button type="button" class="btn btn-ghost" :disabled="loading" :aria-label="t('common.refresh')" @click="load">
            <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" />{{ t('common.refresh') }}
          </button>
          <RouterLink to="/admin/qqbot/config?tab=notifications" class="btn btn-primary">
            <Icon name="messages" size="sm" />{{ t('qqbot.workbench.send') }}
          </RouterLink>
        </div>
      </header>
      <p v-if="error" role="alert" class="text-sm text-red-600 [overflow-wrap:anywhere]">{{ error }}<span v-if="overview"> · {{ t('qqbot.workbench.stale') }}</span></p>
      <p v-if="loading && !overview" role="status" class="py-6 text-sm text-ink-muted">{{ t('common.loading') }}</p>
      <template v-if="overview && config">
        <section class="qq-block qq-summary" data-testid="qq-overview-status">
          <div class="flex flex-wrap items-center justify-between gap-4">
            <div>
              <RouterLink class="inline-flex items-center gap-2 font-semibold hover:underline" to="/admin/qqbot/config?tab=connection">
                <span class="h-2 w-2 rounded-full" :class="config.enabled ? 'bg-emerald-500' : 'bg-amber-500'"></span>
                {{ t(config.enabled ? 'qqbot.workspace.enabled' : 'qqbot.workspace.disabled') }}
                <span class="font-mono text-sm font-normal text-ink-muted">{{ config.app_id }}</span>
              </RouterLink>
              <p class="mt-1 text-xs text-ink-muted">{{ t('qqbot.workspace.lastEvent') }}: {{ overview.last_event ? new Date(overview.last_event).toLocaleString() : t('qqbot.workspace.noEvent') }}</p>
            </div>
            <div class="flex flex-wrap gap-x-5 gap-y-2 text-sm">
              <RouterLink to="/admin/qqbot/groups">{{ t('qqbot.console.allowedGroups') }} <b>{{ config.allowed_groups.length }}</b></RouterLink>
              <RouterLink to="/admin/qqbot/bindings">{{ t('qqbot.bindingsTitle') }} <b>{{ runtime?.bindings ?? '—' }}</b></RouterLink>
            </div>
          </div>
          <p v-if="!runtime" class="mt-2 text-sm text-amber-700 dark:text-amber-300">{{ t('qqbot.workbench.unavailable') }}</p>
          <div class="qq-stats">
            <RouterLink v-for="stat in stats" :key="stat.label" :to="stat.to" :class="{ attention: stat.alert }">
              <span class="text-xs text-ink-muted">{{ t(stat.label) }}</span>
              <strong class="flex items-center gap-2 text-xl tabular-nums">{{ stat.value }}<Icon name="chevronRight" size="xs" /></strong>
            </RouterLink>
          </div>
          <div class="grid gap-x-8 gap-y-4 sm:grid-cols-2">
            <RouterLink v-for="quota in quotas" :key="quota.label" to="/admin/qqbot/config?tab=limits" class="space-y-2">
              <div class="flex flex-wrap justify-between gap-1 text-sm">
                <span>{{ t(quota.label) }}</span>
                <b class="tabular-nums">{{ quota.remaining }} / {{ quota.total }}</b>
              </div>
              <div class="meter" aria-hidden="true"><span :style="{ width: quota.percent + '%' }"></span></div>
              <p class="text-xs text-ink-muted">{{ t('qqbot.workbench.used', { count: quota.used }) }}</p>
            </RouterLink>
          </div>
          <p class="mt-3 text-xs text-ink-muted">{{ t('qqbot.workspace.overviewHelp', { day: overview.day }) }}</p>
          <RouterLink v-if="overview.reward_alert" role="alert" class="mt-3 block text-sm text-amber-700 underline dark:text-amber-300" to="/admin/qqbot/config?tab=limits">{{ t('qqbot.workspace.budgetExceeded') }}</RouterLink>
        </section>
        <section class="qq-block space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="font-semibold">{{ t('qqbot.workbench.checks') }}</h2>
            <RouterLink class="text-sm text-primary-600 hover:underline" to="/admin/qqbot/records?tab=diagnostics">{{ t('qqbot.simple.diagnostics') }}</RouterLink>
          </div>
          <ul class="grid gap-x-6 gap-y-2 text-sm md:grid-cols-2">
            <li v-for="check in orderedChecks" :key="check.code">
              <RouterLink :to="checkTarget(check.code)" class="flex items-start gap-2 hover:underline">
                <Icon :name="check.ok ? 'checkCircle' : 'exclamationCircle'" size="sm" class="mt-0.5 shrink-0" :class="check.ok ? 'text-emerald-600' : 'text-amber-600'" />
                <span class="min-w-0 [overflow-wrap:anywhere]">
                  <span :class="check.ok ? 'sr-only' : 'font-semibold text-amber-700 dark:text-amber-300'">{{ t(check.ok ? 'qqbot.workbench.checkPassed' : 'qqbot.workbench.checkFailed') }} · </span>{{ check.message }}
                </span>
                <Icon v-if="!check.ok" name="arrowRight" size="sm" class="ml-auto shrink-0" />
              </RouterLink>
            </li>
          </ul>
          <p class="text-xs text-ink-muted">{{ t('qqbot.workspace.connectivityHelp') }}</p>
        </section>
      </template>
      <section class="qq-block" aria-labelledby="qq-management-title">
        <h2 id="qq-management-title" class="mb-2 font-semibold">{{ t('qqbot.console.manage') }}</h2>
        <article v-for="area in qqTasks" :key="area.key" class="qq-task-row" :data-testid="`qq-area-${area.key}`">
          <h3 class="flex items-center gap-2 text-sm font-semibold">
            <Icon :name="area.icon" size="sm" class="text-primary-600" />{{ t(`qqbot.console.${area.key}`) }}
          </h3>
          <div class="flex flex-wrap gap-x-1">
            <RouterLink v-for="item in area.links" :key="item.to" :to="item.to" class="overview-link">{{ t(item.label) }}</RouterLink>
          </div>
        </article>
      </section>
      <template v-if="overview && config">
        <QQPushTracking v-if="runtime" :states="runtime.push_states" :events="runtime.push_events" :names="Object.fromEntries((config.group_policies || []).map(policy => [policy.group_id, policy.label || policy.group_id]))" />
        <section class="qq-block space-y-4">
          <h2 class="font-semibold">{{ t('qqbot.workbench.checkGroup') }}</h2>
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('qqbot.workspace.diagnoseHelp') }}</p>
          <form class="query-controls grid min-w-0 items-start gap-3" @submit.prevent="diagnose">
            <Select v-model="group" :options="groupOptions" :aria-label="t('qqbot.group')" :disabled="diagnosing" data-testid="qq-diagnose-group" />
            <QQMemberPicker v-model="member" :group-id="group" :app-id="config.app_id" :disabled="diagnosing" @select="selectMember" />
            <button class="btn btn-primary justify-self-start" :disabled="diagnosing || !group">{{ t('qqbot.workspace.diagnoseAction') }}</button>
          </form>
          <template v-if="diagnosis"><ul class="space-y-2 text-sm [overflow-wrap:anywhere]"><li v-for="check in diagnosis.checks" :key="check.code"><RouterLink :to="checkTarget(check.code)" class="hover:underline">{{ t(check.ok ? 'qqbot.workbench.checkPassed' : 'qqbot.workbench.checkFailed') }} · {{ check.message }}</RouterLink></li></ul><article v-for="job in diagnosis.jobs" :key="job.id" class="min-w-0 space-y-2 border-t border-line py-3 text-sm [overflow-wrap:anywhere]"><p>{{ new Date(job.created_at).toLocaleString() }} · {{ job.kind }} · {{ job.status }}</p><p class="break-words [overflow-wrap:anywhere]">{{ job.decision_reason || job.error || job.trigger_reason }}</p></article><p v-if="!diagnosis.jobs.length" class="text-sm text-gray-500 dark:text-gray-400">{{ t('qqbot.workspace.noJobs') }}</p></template>
        </section>
      </template>
    </div>
  </QQWorkspace>
</template>
<script setup lang="ts">
import QQWorkspace from '@/components/admin/qqbot/QQWorkspace.vue'
import { qqTasks } from '@/constants/qqOperations'
import QQPushTracking from '@/components/admin/qqbot/QQPushTracking.vue'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { qqbotAPI, type QQBotConfig, type QQBotRuntime, type QQOverview, type QQDiagnosticCheck, type QQMemberOption } from '@/api/qqbot'
import QQMemberPicker from '@/components/admin/qqbot/QQMemberPicker.vue'
import Icon from '@/components/icons/Icon.vue'
import Select from '@/components/common/Select.vue'
const { t } = useI18n()
const config = ref<QQBotConfig>(), overview = ref<QQOverview>(), runtime = ref<QQBotRuntime>()
const orderedChecks = computed(() => [...(overview.value?.checks || [])].sort((a, b) => Number(a.ok) - Number(b.ok)))
const loading = ref(false), error = ref(''), diagnosing = ref(false), group = ref(''), member = ref('')
const diagnosis = ref<{ checks: QQDiagnosticCheck[]; jobs: QQBotRuntime['jobs'] }>()
let diagnosisRequest = 0
watch([() => config.value?.app_id, group, member], () => { ++diagnosisRequest; diagnosis.value = undefined; diagnosing.value = false }, { flush: 'sync' })
watch(group, () => { member.value = ''; diagnosis.value = undefined }, { flush: 'sync' })
watch(() => config.value?.app_id, (current, previous) => {
 if (previous && current !== previous) { group.value = ''; member.value = ''; diagnosis.value = undefined }
})
function selectMember(selected: QQMemberOption) { group.value = selected.group_id; member.value = selected.member_id }
const groups = computed(() => [...new Set([...(config.value?.allowed_groups || []), ...(runtime.value?.groups.map(g => g.id) || [])])])
const groupOptions = computed(() => [
 { value: '', label: t('qqbot.workspace.chooseGroup') },
 ...groups.value.map(value => ({ value, label: config.value?.group_policies?.find(policy => policy.group_id === value)?.label || value })),
])
const updated = ref('')
const stats = computed(() => overview.value ? [
  { label: 'qqbot.workspace.todayFailures', value: overview.value.failed, alert: overview.value.failed > 0, to: '/admin/qqbot/records?tab=tasks&status=today_failed' },
  { label: 'qqbot.workspace.pendingRewards', value: overview.value.pending_rewards, alert: overview.value.pending_rewards > 0, to: '/admin/qqbot/activities?tab=rewards&status=pending' },
  { label: 'qqbot.workspace.todayRewards', value: `$${overview.value.reward_amount.toFixed(2)}`, alert: overview.value.reward_alert, to: '/admin/qqbot/records?tab=activities' },
  { label: 'qqbot.workspace.queue', value: `${overview.value.queued} / ${overview.value.running}`, to: '/admin/qqbot/records?tab=tasks&status=active_queue' },
] : [])
const quotas = computed(() => {
  const data = overview.value, settings = config.value
  if (!data || !settings) return []
  return [
    { label: 'qqbot.workspace.chatRemaining', used: data.chat_used, remaining: data.chat_remaining, total: settings.total_daily_chat_limit },
    { label: 'qqbot.workspace.imageRemaining', used: data.image_used, remaining: data.image_remaining, total: settings.total_daily_image_limit },
  ].map(q => ({ ...q, percent: q.total > 0 ? Math.min(100, Math.max(0, q.remaining / q.total * 100)) : 0 }))
})
function checkTarget(code: string) {
  switch (code) {
    case 'enabled':
    case 'credentials': return '/admin/qqbot/config?tab=connection'
    case 'groups':
    case 'allowed':
    case 'group_chat': return '/admin/qqbot/groups'
    case 'chat':
    case 'model': return '/admin/qqbot/config?tab=chat'
    case 'quota':
    case 'remaining':
    case 'member_quota':
    case 'cooldown': return '/admin/qqbot/config?tab=limits'
    case 'autonomous':
    case 'autonomous_hours': return '/admin/qqbot/config?tab=autonomous'
    case 'notification_hours': return '/admin/qqbot/config?tab=notifications'
    default: return '/admin/qqbot/records?tab=diagnostics'
  }
}
async function load() {
  if (loading.value) return
  loading.value = true
  error.value = ''
  try {
    const [settings, data, live] = await Promise.all([
      qqbotAPI.config(), qqbotAPI.overview(), qqbotAPI.runtime().catch(() => undefined),
    ])
    config.value = settings
    overview.value = data
    runtime.value = live
    updated.value = new Date().toLocaleTimeString()
  } catch (e) {
    error.value = (e as Error).message || t('common.error')
  } finally {
    loading.value = false
  }
}
async function diagnose() {
 const appId = config.value?.app_id, selectedGroup = group.value, selectedMember = member.value
 if (!appId || !selectedGroup) return
 const seq = ++diagnosisRequest
 const current = () => seq === diagnosisRequest && config.value?.app_id === appId && group.value === selectedGroup && member.value === selectedMember
 diagnosing.value = true; error.value = ''; diagnosis.value = undefined
 try { const result = await qqbotAPI.diagnose(selectedGroup, selectedMember); if (current()) diagnosis.value = result }
 catch (e) { if (current()) error.value = (e as Error).message }
 finally { if (current()) diagnosing.value = false }
}
onBeforeUnmount(() => { ++diagnosisRequest })
onMounted(load)
</script>
<style scoped>
.qq-overview .qq-summary {
  background: linear-gradient(114deg, rgb(var(--av-rgb-brand-primary) / .085), transparent 65%), var(--av-color-bg-surface);
}
.qq-summary a:hover { color: var(--av-color-brand-primary); }
.qq-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 1rem; margin: 1.125rem 0; padding: 1rem 0; border-block: 1px solid var(--av-color-border-default); }
.qq-stats a { display: grid; align-content: space-between; gap: .3rem; overflow-wrap: anywhere; }
.qq-stats .attention { color: var(--av-color-brand-primary); }
.meter { height: .35rem; border-radius: .25rem; overflow: hidden; background: var(--av-color-border-default); }
.meter span { display: block; height: 100%; background: var(--av-color-brand-primary); border-radius: inherit; }
.qq-task-row { display: grid; grid-template-columns: 10rem 1fr; align-items: baseline; gap: .5rem; padding: .55rem 0; }
.qq-task-row + .qq-task-row { border-top: 1px solid var(--av-color-border-default); }
.overview-link { padding: .475rem .6rem; border-radius: .45rem; font-size: .875rem; }
.overview-link:hover, .overview-link:focus-visible { color: var(--av-color-brand-primary); background: var(--av-color-brand-primary-soft); }
@container desk (max-width: 42rem) {
  .qq-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .qq-task-row { grid-template-columns: 1fr; }
}
</style>
