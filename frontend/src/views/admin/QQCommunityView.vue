<template>
  <QQWorkspace>
    <div class="qq-community-workspace mx-auto space-y-5 text-ink">
      <header class="flex flex-wrap items-end justify-between gap-3">
        <div><h1 class="text-xl font-semibold">{{ t('qqbot.workbench.community') }}</h1><p v-if="config" class="mt-1 text-sm text-gray-500">{{ t(config?.managed_by_bot ? 'qqbot.workbench.legacyManaged' : config?.app_id ? 'qqbot.workbench.appHelp' : 'qqbot.workbench.legacyEmpty') }}</p></div>
        <div class="flex flex-wrap items-center gap-2">
          <RouterLink v-if="config" class="btn btn-secondary" :to="config.app_id ? '/admin/qqbot/config?tab=connection' : '/admin/qqbot/setup'">
            {{ t(config.app_id ? 'qqbot.workbench.config' : 'qqbot.workbench.setup') }}
          </RouterLink>
          <a v-if="editable" class="text-sm text-primary-600 underline underline-offset-4 hover:text-primary-700 dark:text-primary-400 dark:hover:text-primary-300" href="https://q.qq.com/" target="_blank" rel="noopener noreferrer">{{ t('qqCommunity.botConsole') }}</a>
          <button class="btn btn-secondary" :disabled="loading || saving" @click="load">{{ t('qqCommunity.refresh') }}</button>
        </div>
      </header>

      <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
      <p v-if="notice" role="status" class="text-sm text-emerald-700">{{ notice }}</p>

      <p v-if="loading" role="status" class="text-ink-muted">{{ t('common.loading') }}</p>
      <section v-if="config?.managed_by_bot" class="qq-block space-y-3">
        <p class="text-sm">AppID · {{ config.app_id }}</p>
        <Select v-if="config.allowed_group_ids.length" v-model="selectedGroup" :options="groupOptions" :aria-label="t('qqCommunity.group')" @change="loadGroup" />
      </section>
      <div v-if="editable" class="grid min-w-0 gap-5 xl:grid-cols-2">
      <form class="qq-block space-y-4" @submit.prevent="saveApp">
        <h2 class="font-semibold">{{ t('qqCommunity.application') }}</h2>
        <div class="grid gap-4 sm:grid-cols-2">
          <label class="space-y-1 text-sm"><span>{{ t('qqCommunity.appId') }}</span><input :value="config?.app_id" class="input w-full" readonly /></label>
          <label class="space-y-1 text-sm"><span>{{ t('qqCommunity.appSecret') }}</span><input v-model="appSecret" class="input w-full" type="password" :required="!canKeepSecret" maxlength="256" autocomplete="new-password" :placeholder="canKeepSecret ? t('qqCommunity.secretReplace') : ''" /></label>
        </div>
        <label class="block space-y-1 text-sm"><span>{{ t('qqCommunity.allowedGroups') }}</span><textarea v-model="groupIdsText" class="input min-h-24 w-full" :placeholder="t('qqCommunity.groupPlaceholder')" /><span class="block text-gray-500">{{ t('qqCommunity.groupOpenIDHint') }}</span></label>
        <div class="flex items-center justify-between gap-3 text-sm"><label for="qq-application-enabled">{{ t('qqCommunity.enabled') }}</label><Toggle id="qq-application-enabled" v-model="enabled" :aria-label="t('qqCommunity.enabled')" /></div>
        <button type="submit" class="btn btn-primary" :disabled="saving || loading || (!canKeepSecret && !appSecret.trim())">{{ t('qqCommunity.saveApplication') }}</button>
      </form>

      <form class="qq-block space-y-4" @submit.prevent="saveGroup">
        <div><h2 class="font-semibold">{{ t('qqCommunity.checkin') }}</h2><p class="mt-1 text-sm text-gray-500">{{ t('qqCommunity.checkinHint') }}</p></div>
        <div class="query-controls max-w-md space-y-1 text-sm"><span>{{ t('qqCommunity.group') }}</span><Select v-model="selectedGroup" :options="groupOptions" :aria-label="t('qqCommunity.group')" :disabled="loading || saving" @change="loadGroup" /></div>
        <p v-if="groupLoading" role="status" class="text-sm text-ink-muted">{{ t('common.loading') }}</p>
        <fieldset class="min-w-0 space-y-4" :disabled="!canSaveGroup">
        <div class="flex items-center justify-between gap-3 text-sm"><label for="qq-checkin-enabled">{{ t('qqCommunity.checkinEnabled') }}</label><Toggle id="qq-checkin-enabled" v-model="checkinEnabled" :disabled="!selectedGroup" :aria-label="t('qqCommunity.checkinEnabled')" /></div>
        <div class="grid gap-4 sm:grid-cols-2">
          <label class="min-w-0 space-y-1 text-sm sm:col-span-2"><span class="block">{{ t('qqCommunity.reward') }}</span><input :value="checkinAmount" @input="checkinAmount = ($event.target as HTMLInputElement).value" class="input w-full" type="number" :min="checkinEnabled ? '0.00000001' : '0'" max="1000" step="0.00000001" :required="checkinEnabled" :disabled="!selectedGroup" /><span class="block text-xs text-ink-muted">{{ t('qqCommunity.rewardAmountHint') }}</span></label>
          <label class="min-w-0 space-y-1 text-sm"><span class="block">{{ t('qqCommunity.activityMessages') }}</span><input v-model.number="activityMessages" required type="number" min="0" max="10000" step="1" class="input w-full" /></label>
          <label class="min-w-0 space-y-1 text-sm"><span class="block">{{ t('qqCommunity.activityAmount') }}</span><input :value="activityAmount" @input="activityAmount = ($event.target as HTMLInputElement).value" type="number" :min="activityMessages > 0 ? '0.00000001' : '0'" max="1000" step="0.00000001" required class="input w-full" /><span class="block text-xs text-ink-muted">{{ t('qqCommunity.rewardAmountHint') }}</span></label>
        </div>
        <button type="submit" class="btn btn-primary" :disabled="!canSaveGroup">{{ t('qqCommunity.saveGroup') }}</button>
        </fieldset>
      </form>
      </div>
      <section v-if="groupReady" class="space-y-3">
        <QQRanking v-if="editable && config?.enabled" :key="config.app_id + ':' + selectedGroup" :app="config.app_id" :group="selectedGroup" />
        <h2 class="font-semibold">{{ t('qqCommunity.history') }}</h2>
        <p v-if="!history.length" class="text-sm text-ink-muted">{{ t('qqCommunity.emptyHistory') }}</p>
        <ul class="divide-y divide-line"><li v-for="(row, i) in history" :key="i" class="flex flex-wrap justify-between gap-3 py-2 text-sm">
          <time>{{ new Date(row.at).toLocaleString() }}</time><span>{{ row.kind }}</span><span>{{ row.member }}</span><strong>{{ row.amount }}</strong>
        </li></ul>
      </section>
    </div>
  </QQWorkspace>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import QQWorkspace from '@/components/admin/qqbot/QQWorkspace.vue'
import Toggle from '@/components/common/Toggle.vue'
import Select from '@/components/common/Select.vue'
import QQRanking from '@/components/admin/operations/QQRanking.vue'
import { qqCommunityAdminAPI, type QQCommunityConfig } from '@/api/admin/qqCommunity'

const { t } = useI18n()
const config = ref<QQCommunityConfig | null>(null)
const groupOptions = computed(() => [{ value: '', label: t('qqCommunity.selectGroup') }, ...(config.value?.allowed_group_ids || []).map(value => ({ value, label: value }))])
const editable = computed(() => !!config.value?.app_id && !config.value.managed_by_bot)
const appSecret = ref(''), groupIdsText = ref(''), enabled = ref(false)
const canKeepSecret = computed(() => !!config.value?.secret_configured)
const selectedGroup = ref(''), checkinEnabled = ref(false), checkinAmount = ref('0')
const activityMessages = ref(0), activityAmount = ref('0')
const history = ref<Awaited<ReturnType<typeof qqCommunityAdminAPI.history>>>([])
let groupRevision = 0
const groupLoading = ref(false)
const loadedGroup = ref('')
const groupReady = computed(() => !!selectedGroup.value && loadedGroup.value === selectedGroup.value && !groupLoading.value)
const loading = ref(false), saving = ref(false), error = ref(''), notice = ref('')

const canSaveGroup = computed(() => editable.value && config.value?.enabled && groupReady.value && !saving.value && !loading.value)

async function load() {
  ++groupRevision
  loadedGroup.value = ''
  config.value = null
  appSecret.value = ''
  loading.value = true; error.value = ''; notice.value = ''
  try {
    config.value = await qqCommunityAdminAPI.getConfig()
    enabled.value = config.value.enabled
    groupIdsText.value = config.value.allowed_group_ids.join('\n')
    selectedGroup.value = config.value.allowed_group_ids.includes(selectedGroup.value) ? selectedGroup.value : config.value.allowed_group_ids[0] || ''
    await loadGroup()
  } catch { error.value = t('qqCommunity.loadFailed') } finally { loading.value = false }
}

async function loadGroup() {
  const revision = ++groupRevision
  history.value = []
  loadedGroup.value = ''
  checkinEnabled.value = false
  checkinAmount.value = activityAmount.value = '0'
  activityMessages.value = 0
  groupLoading.value = false
  error.value = ''
  if (!config.value || !selectedGroup.value) return
  groupLoading.value = true
  try {
    const { app_id, managed_by_bot } = config.value
    const [settings, entries] = await Promise.all([
      managed_by_bot ? null : qqCommunityAdminAPI.getGroupSettings(app_id, selectedGroup.value),
      qqCommunityAdminAPI.history(app_id, selectedGroup.value),
    ])
    if (revision !== groupRevision) return
    if (settings && (settings.app_id !== app_id || settings.group_id !== selectedGroup.value)) {
      error.value = t('qqCommunity.loadFailed')
      return
    }
    loadedGroup.value = selectedGroup.value
    history.value = entries
    if (!settings) return
    checkinEnabled.value = settings.checkin_enabled; checkinAmount.value = settings.checkin_amount || '0'
    activityMessages.value = settings.activity_messages || 0
    activityAmount.value = settings.activity_amount || '0'
  } catch {
    if (revision === groupRevision) error.value = t('qqCommunity.loadFailed')
  } finally {
    if (revision === groupRevision) groupLoading.value = false
  }
}

async function saveApp() {
  if (!config.value || !editable.value || loading.value || saving.value) return
  saving.value = true; error.value = ''; notice.value = ''
  try {
    const groups = [...new Set(groupIdsText.value.split(/[\s,，]+/).map(value => value.trim()).filter(Boolean))]
    config.value = await qqCommunityAdminAPI.saveConfig({ app_id: config.value.app_id, app_secret: appSecret.value, enabled: enabled.value, allowed_group_ids: groups })
    const allowed = config.value.allowed_group_ids
    groupIdsText.value = allowed.join('\n')
    appSecret.value = ''
    selectedGroup.value = allowed.includes(selectedGroup.value) ? selectedGroup.value : allowed[0] || ''
    notice.value = t('qqCommunity.saved')
    await loadGroup()
  } catch { error.value = t('qqCommunity.saveFailed') } finally { saving.value = false }
}

async function saveGroup() {
  if (!config.value || !canSaveGroup.value) return
  saving.value = true; error.value = ''; notice.value = ''
  try {
    await qqCommunityAdminAPI.saveGroupSettings({ app_id: config.value.app_id, group_id: selectedGroup.value, checkin_enabled: checkinEnabled.value, checkin_amount: checkinAmount.value.trim() || '0', activity_messages: activityMessages.value, activity_amount: activityAmount.value })
    notice.value = t('qqCommunity.saved')
  } catch { error.value = t('qqCommunity.saveFailed') } finally { saving.value = false }
}

onMounted(load)
</script>
