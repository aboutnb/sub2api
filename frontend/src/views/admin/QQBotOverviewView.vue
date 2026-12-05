<template>
  <AppLayout>
    <QQCommunityNav />
    <div class="operations-workspace qq-overview mx-auto max-w-6xl space-y-6">
      <header class="overview-header flex flex-wrap items-center justify-between gap-4 border-b border-line pb-6">
        <div><p class="mb-2 text-xs font-semibold tracking-widest text-ink-muted">QQ / OPERATIONS</p><h1 class="text-2xl font-semibold">{{ t('qqbot.console.title') }}</h1><p class="mt-2 text-sm text-ink-muted">{{ t('qqbot.console.subtitle') }}</p></div>
        <div class="flex flex-wrap gap-2"><button type="button" class="btn btn-ghost" :disabled="loading" :aria-label="t('common.refresh')" @click="load"><Icon name="refresh" size="sm" aria-hidden="true" :class="{ 'animate-spin': loading }" />{{ t('common.refresh') }}</button><RouterLink to="/admin/qqbot/config?tab=notifications" class="btn btn-primary"><Icon name="messages" size="sm" aria-hidden="true" />{{ t('qqbot.announcement.title') }}</RouterLink></div>
      </header>
      <p v-if="error" role="alert" class="border-l-2 border-red-400 py-2 pl-4 text-sm text-red-700 dark:text-red-300 [overflow-wrap:anywhere]">{{ error }}</p>
      <p v-if="loading && !overview" role="status" class="py-8 text-sm text-ink-muted">{{ t('common.loading') }}</p>
      <template v-if="overview && config">
        <section class="overview-status flex flex-wrap items-center justify-between gap-4 border-b border-line pb-5" data-testid="qq-overview-status">
          <div class="space-y-2"><p class="flex items-center gap-2 font-semibold"><Icon :name="config.enabled ? 'checkCircle' : 'exclamationCircle'" size="sm" aria-hidden="true" />{{ t(config.enabled ? 'qqbot.workspace.enabled' : 'qqbot.workspace.disabled') }} <span class="font-normal text-ink-muted">· {{ config.app_id || '—' }}</span></p><p class="text-sm text-ink-muted">{{ t('qqbot.workspace.lastEvent') }}: {{ overview.last_event ? new Date(overview.last_event).toLocaleString() : t('qqbot.workspace.noEvent') }}</p></div>
          <div class="flex gap-6 text-sm"><span>{{ t('qqbot.console.allowedGroups') }} <strong class="ml-2 tabular-nums">{{ config.allowed_groups.length }}</strong></span><span>{{ t('qqbot.bindingsTitle') }} <strong class="ml-2 tabular-nums">{{ runtime?.bindings ?? '—' }}</strong></span></div>
        </section>
        <QQPushTracking :states="runtime?.push_states" :events="runtime?.push_events" :names="Object.fromEntries((config.group_policies || []).map(policy => [policy.group_id, policy.label || policy.group_id]))" />
        <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('qqbot.workspace.overviewHelp', { day: overview.day }) }}</p>
        <div class="grid grid-cols-2 gap-x-5 gap-y-4 lg:grid-cols-4">
          <article v-for="stat in stats" :key="stat.label" class="min-w-0 border-l border-line pl-4"><p class="text-sm text-ink-muted">{{ t(stat.label) }}</p><p class="mt-1 break-words text-xl font-semibold tabular-nums [overflow-wrap:anywhere]">{{ stat.value }}</p></article>
        </div>
        <p v-if="overview.reward_alert" role="alert" class="border-l-2 border-amber-400 py-2 pl-4 text-sm text-amber-800 dark:text-amber-300">{{ t('qqbot.workspace.budgetExceeded') }}</p>
        <section class="space-y-4 border-t border-line pt-6" aria-labelledby="qq-management-title">
          <div><h2 id="qq-management-title" class="text-lg font-semibold">{{ t('qqbot.console.manage') }}</h2><p class="mt-1 text-sm text-ink-muted">{{ t('qqbot.console.manageHelp') }}</p></div>
          <div class="grid gap-x-8 gap-y-6 md:grid-cols-2 xl:grid-cols-3">
            <article v-for="area in managementAreas" :key="area.key" class="min-w-0 border-t border-line pt-4" :data-testid="`qq-area-${area.key}`">
              <h3 class="flex items-center gap-2 font-semibold"><Icon :name="area.icon" size="sm" aria-hidden="true" />{{ t(`qqbot.console.${area.key}`) }}</h3>
              <p class="mb-3 mt-2 text-sm leading-relaxed text-ink-muted">{{ t(`qqbot.console.${area.key}Help`) }}</p>
              <ul class="space-y-1"><li v-for="item in area.links" :key="item.to"><RouterLink :to="item.to" class="overview-link flex min-h-11 items-center justify-between gap-3 px-2 py-2 text-sm"><span>{{ t(item.label) }}</span><Icon name="chevronRight" size="xs" class="shrink-0" aria-hidden="true" /></RouterLink></li></ul>
            </article>
          </div>
        </section>
        <section class="min-w-0 space-y-4 border-t border-line pt-5">
          <h2 class="text-lg font-semibold">{{ t('qqbot.workspace.effectiveStatus') }}</h2>
          <ul class="grid gap-3 text-sm sm:grid-cols-2"><li v-for="check in orderedChecks" :key="check.code" class="flex min-w-0 items-start gap-2" :class="check.ok ? 'text-green-700 dark:text-green-400' : 'text-amber-700 dark:text-amber-400'"><Icon :name="check.ok ? 'checkCircle' : 'exclamationCircle'" size="sm" class="mt-0.5 shrink-0" aria-hidden="true" /><span class="[overflow-wrap:anywhere]">{{ check.message }}</span></li></ul>
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('qqbot.workspace.connectivityHelp') }}</p>
          <div class="flex flex-wrap gap-2"><RouterLink class="btn btn-ghost" to="/admin/qqbot/config"><Icon name="cog" size="sm" />{{ t('qqbot.basicConfig') }}</RouterLink><RouterLink class="btn btn-ghost" to="/admin/qqbot/groups"><Icon name="users" size="sm" />{{ t('qqbot.workspace.groups') }}</RouterLink><RouterLink class="btn btn-ghost" to="/admin/qqbot/records"><Icon name="history" size="sm" />{{ t('qqbot.workspace.records') }}</RouterLink></div>
        </section>
        <section class="min-w-0 space-y-4 border-t border-line pt-5">
          <h2 class="text-lg font-semibold">{{ t('qqbot.workspace.diagnose') }}</h2>
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('qqbot.workspace.diagnoseHelp') }}</p>
          <form class="query-controls grid min-w-0 items-start gap-3" @submit.prevent="diagnose">
            <Select v-model="group" :options="groupOptions" :aria-label="t('qqbot.group')" :disabled="diagnosing" data-testid="qq-diagnose-group" />
            <QQMemberPicker v-model="member" :group-id="group" :app-id="config.app_id" :disabled="diagnosing" @select="selectMember" />
            <button class="btn btn-primary justify-self-start" :disabled="diagnosing || !group">{{ t('qqbot.workspace.diagnoseAction') }}</button>
          </form>
          <template v-if="diagnosis"><ul class="space-y-2 text-sm [overflow-wrap:anywhere]"><li v-for="check in diagnosis.checks" :key="check.code">{{ check.ok ? '✓' : '○' }} {{ check.message }}</li></ul><article v-for="job in diagnosis.jobs" :key="job.id" class="min-w-0 space-y-2 border-t border-line py-3 text-sm [overflow-wrap:anywhere]"><p>{{ new Date(job.created_at).toLocaleString() }} · {{ job.kind }} · {{ job.status }}</p><p class="break-words [overflow-wrap:anywhere]">{{ job.decision_reason || job.error || job.trigger_reason }}</p></article><p v-if="!diagnosis.jobs.length" class="text-sm text-gray-500 dark:text-gray-400">{{ t('qqbot.workspace.noJobs') }}</p></template>
        </section>
      </template>
    </div>
  </AppLayout>
</template>
<script setup lang="ts">
import QQCommunityNav from '@/components/admin/qqbot/QQCommunityNav.vue'
import QQPushTracking from '@/components/admin/qqbot/QQPushTracking.vue'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { qqbotAPI, type QQBotConfig, type QQBotRuntime, type QQOverview, type QQDiagnosticCheck, type QQMemberOption } from '@/api/qqbot'
import QQMemberPicker from '@/components/admin/qqbot/QQMemberPicker.vue'
import Icon from '@/components/icons/Icon.vue'
import Select from '@/components/common/Select.vue'
const { t } = useI18n()
const managementAreas = [
 { key: 'connection', icon: 'link', links: [{ to: '/admin/qqbot/setup', label: 'qqbot.simple.setup' }, { to: '/admin/qqbot/config?tab=connection', label: 'qqbot.connection' }, { to: '/admin/qqbot/records?tab=diagnostics', label: 'qqbot.simple.diagnostics' }] },
 { key: 'community', icon: 'users', links: [{ to: '/admin/qqbot/groups', label: 'qqbot.workspace.groups' }, { to: '/admin/qqbot/groups?tab=moderation', label: 'qqbot.moderation.title' }, { to: '/admin/qqbot/groups?tab=group-admins', label: 'qqbot.groupAdmins.title' }] },
 { key: 'engagement', icon: 'trophy', links: [{ to: '/admin/qqbot/activities?tab=checkin', label: 'qqbot.checkinTitle' }, { to: '/admin/qqbot/activities?tab=lottery', label: 'qqbot.lotteryTitle' }, { to: '/admin/qqbot/activities?tab=growth', label: 'qqbot.growth.tab' }, { to: '/admin/qqbot/activities?tab=invite', label: 'qqbot.inviteTitle' }, { to: '/admin/qqbot/activities?tab=rankings', label: 'qqbot.rankings.tab' }] },
 { key: 'assistant', icon: 'chat', links: [{ to: '/admin/qqbot/config?tab=chat', label: 'qqbot.ai' }, { to: '/admin/qqbot/config?tab=images', label: 'qqbot.images' }, { to: '/admin/qqbot/config?tab=autonomous', label: 'qqbot.autonomous.workspaceTitle' }, { to: '/admin/qqbot/config?tab=commands', label: 'qqbot.customCommands' }] },
 { key: 'delivery', icon: 'messages', links: [{ to: '/admin/qqbot/config?tab=notifications', label: 'qqbot.priceNotifications.title' }, { to: '/admin/qqbot/config?tab=limits', label: 'qqbot.limits' }, { to: '/admin/qqbot/records', label: 'qqbot.workspace.records' }] },
 { key: 'members', icon: 'wallet', links: [{ to: '/admin/qqbot/bindings', label: 'qqbot.bindingsTitle' }, { to: '/admin/qqbot/bindings?tab=transfer', label: 'qqbot.transferTitle' }, { to: '/admin/qqbot/activities?tab=rewards', label: 'qqbot.redemption.title' }, { to: '/admin/qqbot/activities?tab=preview', label: 'qqbot.workspace.preview' }] },
] as const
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
const stats = computed(() => overview.value ? [
 { label: 'qqbot.workspace.chatRemaining', value: `${overview.value.chat_remaining} / ${config.value?.total_daily_chat_limit}` },
 { label: 'qqbot.workspace.imageRemaining', value: `${overview.value.image_remaining} / ${config.value?.total_daily_image_limit}` },
 { label: 'qqbot.workspace.todayFailures', value: overview.value.failed },
 { label: 'qqbot.workspace.pendingRewards', value: overview.value.pending_rewards },
 { label: 'qqbot.workspace.todayRewards', value: `$${overview.value.reward_amount.toFixed(2)}` },
 { label: 'qqbot.workspace.queue', value: `${overview.value.queued} / ${overview.value.running}` },
 { label: 'qqbot.workspace.chatUsed', value: overview.value.chat_used },
 { label: 'qqbot.workspace.imageUsed', value: overview.value.image_used }
] : [])
async function load() { if (loading.value) return; loading.value = true; error.value = ''; try { [config.value, overview.value, runtime.value] = await Promise.all([qqbotAPI.config(), qqbotAPI.overview(), qqbotAPI.runtime()]) } catch (e) { error.value = (e as Error).message } finally { loading.value = false } }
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
.qq-overview > section {
  border-radius: 0;
}
.overview-header { background: linear-gradient(110deg, rgb(var(--av-rgb-brand-primary) / 0.05), transparent 65%); }
.overview-link { border-radius: 0.375rem; transition: background-color 150ms ease; }
.overview-link:hover, .overview-link:focus-visible { background: var(--av-color-brand-primary-soft); }
.overview-link:focus-visible { outline: 2px solid currentColor; outline-offset: 2px; }
@media (prefers-reduced-motion: reduce) { .overview-link { transition: none; } }
</style>
