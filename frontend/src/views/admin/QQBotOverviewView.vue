<template>
  <AppLayout>
    <QQCommunityNav />
    <div class="operations-workspace qq-overview mx-auto max-w-6xl space-y-6">
      <div class="flex flex-wrap items-center justify-between gap-3"><h1 class="text-xl font-semibold">{{ t('qqbot.workspace.overview') }}</h1><button type="button" class="btn btn-ghost btn-icon" :disabled="loading" :aria-label="t('common.refresh')" :title="t('common.refresh')" @click="load"><Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" /></button></div>
      <section class="flex flex-wrap items-center justify-between gap-4 border-b border-line pb-5"><div class="min-w-0"><h2 class="font-semibold">{{ t('qqbot.simple.setup') }}</h2><p class="mt-1 text-sm text-ink-muted">{{ t('qqbot.simple.setupHelp') }}</p></div><div class="flex flex-wrap gap-2"><RouterLink to="/admin/qqbot/setup" class="btn btn-primary">{{ t('qqbot.simple.start') }}</RouterLink><RouterLink to="/admin/qqbot/records?tab=diagnostics" class="btn btn-ghost">{{ t('qqbot.simple.diagnostics') }}</RouterLink></div></section>
      <p v-if="error" role="alert" class="border-l-2 border-red-400 py-2 pl-4 text-sm text-red-700 dark:text-red-300 [overflow-wrap:anywhere]">{{ error }}</p>
      <template v-if="overview && config">
        <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('qqbot.workspace.overviewHelp', { day: overview.day }) }}</p>
        <div class="grid grid-cols-2 gap-x-5 gap-y-4 lg:grid-cols-4">
          <article v-for="stat in stats" :key="stat.label" class="min-w-0 border-l border-line pl-4"><p class="text-sm text-ink-muted">{{ t(stat.label) }}</p><p class="mt-1 break-words text-xl font-semibold tabular-nums [overflow-wrap:anywhere]">{{ stat.value }}</p></article>
        </div>
        <p v-if="overview.reward_alert" role="alert" class="border-l-2 border-amber-400 py-2 pl-4 text-sm text-amber-800 dark:text-amber-300">{{ t('qqbot.workspace.budgetExceeded') }}</p>
        <section class="min-w-0 space-y-4 border-t border-line pt-5">
          <h2 class="text-lg font-semibold">{{ t('qqbot.workspace.effectiveStatus') }}</h2>
          <p>{{ t(config.enabled ? 'qqbot.workspace.enabled' : 'qqbot.workspace.disabled') }} · {{ t('qqbot.workspace.lastEvent') }}: {{ overview.last_event ? new Date(overview.last_event).toLocaleString() : t('qqbot.workspace.noEvent') }}</p>
          <ul class="grid gap-3 text-sm sm:grid-cols-2"><li v-for="check in overview.checks" :key="check.code" class="flex min-w-0 items-start gap-2" :class="check.ok ? 'text-green-700 dark:text-green-400' : 'text-amber-700 dark:text-amber-400'"><Icon :name="check.ok ? 'checkCircle' : 'exclamationCircle'" size="sm" class="mt-0.5 shrink-0" /><span class="[overflow-wrap:anywhere]">{{ check.message }}</span></li></ul>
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
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { qqbotAPI, type QQBotConfig, type QQBotRuntime, type QQOverview, type QQDiagnosticCheck, type QQMemberOption } from '@/api/qqbot'
import QQMemberPicker from '@/components/admin/qqbot/QQMemberPicker.vue'
import Icon from '@/components/icons/Icon.vue'
import Select from '@/components/common/Select.vue'
const { t } = useI18n()
const config = ref<QQBotConfig>(), overview = ref<QQOverview>(), runtime = ref<QQBotRuntime>()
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
async function load() { loading.value = true; error.value = ''; try { [config.value, overview.value, runtime.value] = await Promise.all([qqbotAPI.config(), qqbotAPI.overview(), qqbotAPI.runtime()]) } catch (e) { error.value = (e as Error).message } finally { loading.value = false } }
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
</style>
