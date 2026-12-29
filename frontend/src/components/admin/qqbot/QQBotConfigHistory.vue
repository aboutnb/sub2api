<template>
  <section class="min-w-0 space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2 class="text-lg font-semibold">{{ t('qqbot.workspace.history') }}</h2>
      <RouterLink v-if="hasLegacyApp" class="text-sm text-primary-600 hover:underline" to="/admin/qq-community">{{ t('qqbot.workbench.legacyLink') }}</RouterLink>
    </div>
    <p v-if="legacyError" class="text-sm text-ink-muted">{{ t('qqbot.workbench.legacyReadError') }}</p>
    <p v-if="error" role="alert" class="text-red-600 dark:text-red-400">{{ error }}</p>
    <p v-if="!items.length" class="text-sm text-muted">{{ t('common.noData') }}</p>
    <details v-for="(item, index) in items" :key="index" class="min-w-0 border-b border-line pb-3">
      <summary class="min-h-11 cursor-pointer py-3 text-sm [overflow-wrap:anywhere]">{{ new Date(item.at).toLocaleString() }} · {{ item.section }}</summary>
      <div class="mt-3 grid min-w-0 gap-4 md:grid-cols-2">
        <pre class="min-w-0 overflow-auto whitespace-pre-wrap break-all border-l-2 border-line pl-3 text-xs">{{ JSON.stringify(item.before, null, 2) }}</pre>
        <pre class="min-w-0 overflow-auto whitespace-pre-wrap break-all border-l-2 border-line pl-3 text-xs">{{ JSON.stringify(item.after, null, 2) }}</pre>
      </div>
    </details>
  </section>
</template>
<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { qqCommunityAdminAPI } from '@/api/admin/qqCommunity'
import { qqbotAPI, type QQConfigChange } from '@/api/qqbot'
const { t } = useI18n()
const items = ref<QQConfigChange[]>([]), error = ref('')
const hasLegacyApp = ref(false), legacyError = ref(false)
onMounted(async () => {
  try { hasLegacyApp.value = !!(await qqCommunityAdminAPI.getConfig()).app_id }
  catch { legacyError.value = true }
})
onMounted(async () => { try { items.value = await qqbotAPI.configHistory() } catch (e) { error.value = (e as Error).message } })
</script>
