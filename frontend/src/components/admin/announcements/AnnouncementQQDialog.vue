<template>
  <BaseDialog :show="true" :title="t('qqbot.siteAnnouncement.send')" @close="$emit('close')">
    <p class="mb-4 text-sm text-ink-muted">{{ t(announcement ? 'qqbot.siteAnnouncement.help' : 'qqbot.channelNoticeHelp') }}</p>
    <p v-if="loading" role="status">{{ t('common.loading') }}</p>
    <div v-else-if="error" role="alert" class="space-y-3">
      <p class="text-sm text-red-600">{{ error }}</p>
      <button type="button" class="btn btn-ghost" @click="load">{{ t('common.retry') }}</button>
    </div>
    <QQBotAnnouncement v-else-if="config" :config="config" :names="groupNames" :source-id="announcement?.id" :source-text="announcement ? `${announcement.title}\n\n${announcement.content}` : draft" />
    <RouterLink to="/admin/qqbot/records" class="mt-4 inline-block text-sm underline">{{ t('qqbot.workspace.records') }}</RouterLink>
  </BaseDialog>
</template>
<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { qqbotAPI, type QQBotConfig } from '@/api/qqbot'
import type { Announcement } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import QQBotAnnouncement from '@/components/admin/qqbot/QQBotAnnouncement.vue'
import { useQQGroupNames } from '@/composables/useQQGroupNames'

defineProps<{ announcement?: Announcement; draft?: string }>()
defineEmits<{ close: [] }>()
const { t } = useI18n()
const config = ref<QQBotConfig>(), loading = ref(false), error = ref('')
const { names: groupNames } = useQQGroupNames(() => config.value ? {
  appID: config.value.app_id,
  sandbox: config.value.sandbox,
  revision: config.value.section_versions?.connection || '',
  groups: config.value.allowed_groups
} : null)
async function load() {
  loading.value = true; error.value = ''
  try { config.value = await qqbotAPI.config() }
  catch (e) { error.value = (e as Error).message || t('common.error') }
  finally { loading.value = false }
}
onMounted(load)
</script>
