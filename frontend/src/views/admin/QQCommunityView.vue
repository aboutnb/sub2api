<template>
  <AppLayout>
    <div class="qq-community-workspace mx-auto max-w-7xl space-y-6 text-ink">
      <header class="flex flex-wrap items-end justify-between gap-3">
        <div><h1 class="text-xl font-semibold">{{ t('qqCommunity.title') }}</h1><p class="mt-1 text-sm text-gray-500">{{ t('qqCommunity.subtitle') }}</p></div>
        <div class="flex flex-wrap items-center gap-2">
          <RouterLink to="/admin/qqbot/overview" class="text-sm text-primary-600 underline underline-offset-4">{{ t('qqbot.workspace.overview') }}</RouterLink>
          <a class="text-sm text-primary-600 underline underline-offset-4 hover:text-primary-700 dark:text-primary-400 dark:hover:text-primary-300" href="https://q.qq.com/" target="_blank" rel="noopener noreferrer">{{ t('qqCommunity.botConsole') }}</a>
          <button class="btn btn-secondary" :disabled="loading || saving" @click="load">{{ t('qqCommunity.refresh') }}</button>
        </div>
      </header>

      <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
      <p v-if="notice" role="status" class="text-sm text-emerald-700">{{ notice }}</p>

      <div class="grid min-w-0 gap-8 border-y border-line py-5 xl:grid-cols-2">
      <form class="min-w-0 space-y-4" @submit.prevent="saveApp">
        <h2 class="font-semibold">{{ t('qqCommunity.application') }}</h2>
        <div class="grid gap-4 sm:grid-cols-2">
          <label class="space-y-1 text-sm"><span>{{ t('qqCommunity.appId') }}</span><input v-model.trim="appId" class="input w-full" required maxlength="128" autocomplete="off" /></label>
          <label class="space-y-1 text-sm"><span>{{ t('qqCommunity.appSecret') }}</span><input v-model="appSecret" class="input w-full" type="password" :required="!canKeepSecret" maxlength="256" autocomplete="new-password" :placeholder="canKeepSecret ? t('qqCommunity.secretReplace') : ''" /></label>
        </div>
        <label class="block space-y-1 text-sm"><span>{{ t('qqCommunity.allowedGroups') }}</span><textarea v-model="groupIdsText" class="input min-h-24 w-full" :placeholder="t('qqCommunity.groupPlaceholder')" /><span class="block text-gray-500">{{ t('qqCommunity.groupOpenIDHint') }}</span></label>
        <div class="flex items-center justify-between gap-3 text-sm"><label for="qq-application-enabled">{{ t('qqCommunity.enabled') }}</label><Toggle id="qq-application-enabled" v-model="enabled" :aria-label="t('qqCommunity.enabled')" /></div>
        <button type="submit" class="btn btn-primary" :disabled="saving || loading || (!canKeepSecret && !appSecret.trim())">{{ t('qqCommunity.saveApplication') }}</button>
      </form>

      <form class="min-w-0 space-y-4 border-t border-line pt-5 xl:border-l xl:border-t-0 xl:pl-8 xl:pt-0" @submit.prevent="saveGroup">
        <div><h2 class="font-semibold">{{ t('qqCommunity.checkin') }}</h2><p class="mt-1 text-sm text-gray-500">{{ t('qqCommunity.checkinHint') }}</p></div>
        <div class="query-controls max-w-md space-y-1 text-sm"><span>{{ t('qqCommunity.group') }}</span><Select v-model="selectedGroup" :options="groupOptions" :aria-label="t('qqCommunity.group')" :disabled="!config?.enabled" @change="loadGroup" /></div>
        <div class="flex items-center justify-between gap-3 text-sm"><label for="qq-checkin-enabled">{{ t('qqCommunity.checkinEnabled') }}</label><Toggle id="qq-checkin-enabled" v-model="checkinEnabled" :disabled="!selectedGroup" :aria-label="t('qqCommunity.checkinEnabled')" /></div>
        <div class="grid gap-4 sm:grid-cols-2">
          <label class="min-w-0 space-y-1 text-sm sm:col-span-2"><span class="block">{{ t('qqCommunity.reward') }}</span><input v-model="checkinAmount" class="input w-full" type="number" :min="checkinEnabled ? '0.00000001' : '0'" max="1000" step="0.00000001" :required="checkinEnabled" :disabled="!selectedGroup" /><span class="block text-xs text-ink-muted">{{ t('qqCommunity.rewardAmountHint') }}</span></label>
          <label class="min-w-0 space-y-1 text-sm"><span class="block">{{ t('qqCommunity.activityMessages') }}</span><input v-model.number="activityMessages" type="number" min="0" max="10000" step="1" class="input w-full" /></label>
          <label class="min-w-0 space-y-1 text-sm"><span class="block">{{ t('qqCommunity.activityAmount') }}</span><input v-model="activityAmount" type="number" :min="activityMessages > 0 ? '0.00000001' : '0'" max="1000" step="0.00000001" required class="input w-full" /><span class="block text-xs text-ink-muted">{{ t('qqCommunity.rewardAmountHint') }}</span></label>
        </div>
        <button type="submit" class="btn btn-primary" :disabled="saving || loading || !selectedGroup">{{ t('qqCommunity.saveGroup') }}</button>
      </form>
      </div>
      <section v-if="selectedGroup" class="space-y-3">
        <QQRanking v-if="config" :key="config.app_id + ':' + selectedGroup" :app="config.app_id" :group="selectedGroup" />
        <h2 class="font-semibold">{{ t('qqCommunity.history') }}</h2>
        <p v-if="!history.length" class="text-sm text-ink-muted">{{ t('qqCommunity.emptyHistory') }}</p>
        <ul class="divide-y divide-line"><li v-for="(row, i) in history" :key="i" class="flex flex-wrap justify-between gap-3 py-2 text-sm">
          <time>{{ new Date(row.at).toLocaleString() }}</time><span>{{ row.kind }}</span><span>{{ row.member }}</span><strong>{{ row.amount }}</strong>
        </li></ul>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Toggle from '@/components/common/Toggle.vue'
import Select from '@/components/common/Select.vue'
import QQRanking from '@/components/admin/operations/QQRanking.vue'
import { qqCommunityAdminAPI, type QQCommunityConfig } from '@/api/admin/qqCommunity'

const { t } = useI18n()
const config = ref<QQCommunityConfig | null>(null)
const groupOptions = computed(() => [{ value: '', label: t('qqCommunity.selectGroup') }, ...(config.value?.allowed_group_ids || []).map(value => ({ value, label: value }))])
const appId = ref(''), appSecret = ref(''), groupIdsText = ref(''), enabled = ref(false)
const canKeepSecret = computed(() => !!config.value?.secret_configured && appId.value === config.value.app_id)
const selectedGroup = ref(''), checkinEnabled = ref(false), checkinAmount = ref('0')
const activityMessages = ref(0), activityAmount = ref('0')
const history = ref<Awaited<ReturnType<typeof qqCommunityAdminAPI.history>>>([])
let groupRevision = 0
const loading = ref(false), saving = ref(false), error = ref(''), notice = ref('')

async function load() {
  loading.value = true; error.value = ''; notice.value = ''
  try {
    config.value = await qqCommunityAdminAPI.getConfig()
    appId.value = config.value.app_id; enabled.value = config.value.enabled
    groupIdsText.value = config.value.allowed_group_ids.join('\n')
    selectedGroup.value = config.value.allowed_group_ids.includes(selectedGroup.value) ? selectedGroup.value : config.value.allowed_group_ids[0] || ''
    if (selectedGroup.value) await loadGroup()
  } catch { error.value = t('qqCommunity.loadFailed') } finally { loading.value = false }
}

async function loadGroup() {
  const revision = ++groupRevision
  history.value = []
  if (!config.value || !selectedGroup.value) return
  try {
    const [settings, entries] = await Promise.all([qqCommunityAdminAPI.getGroupSettings(config.value.app_id, selectedGroup.value), qqCommunityAdminAPI.history(config.value.app_id, selectedGroup.value)])
    if (revision !== groupRevision) return
    history.value = entries
    checkinEnabled.value = settings.checkin_enabled; checkinAmount.value = settings.checkin_amount || '0'
    activityMessages.value = settings.activity_messages || 0
    activityAmount.value = settings.activity_amount || '0'
  } catch { error.value = t('qqCommunity.loadFailed') }
}

async function saveApp() {
  saving.value = true; error.value = ''; notice.value = ''
  try {
    const groups = [...new Set(groupIdsText.value.split(/[\s,]+/).map(value => value.trim()).filter(Boolean))]
    config.value = await qqCommunityAdminAPI.saveConfig({ app_id: appId.value, app_secret: appSecret.value, enabled: enabled.value, allowed_group_ids: groups })
    appSecret.value = ''; selectedGroup.value = groups[0] || ''; notice.value = t('qqCommunity.saved')
    if (selectedGroup.value) await loadGroup()
  } catch { error.value = t('qqCommunity.saveFailed') } finally { saving.value = false }
}

async function saveGroup() {
  if (!config.value || !selectedGroup.value) return
  saving.value = true; error.value = ''; notice.value = ''
  try {
    await qqCommunityAdminAPI.saveGroupSettings({ app_id: config.value.app_id, group_id: selectedGroup.value, checkin_enabled: checkinEnabled.value, checkin_amount: checkinAmount.value.trim(), activity_messages: activityMessages.value, activity_amount: activityAmount.value })
    notice.value = t('qqCommunity.saved')
  } catch { error.value = t('qqCommunity.saveFailed') } finally { saving.value = false }
}

onMounted(load)
</script>
