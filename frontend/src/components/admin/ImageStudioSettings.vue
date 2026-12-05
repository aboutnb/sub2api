<template>
  <div class="grid min-w-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-4 border-t border-line pt-5">
    <label class="text-sm font-medium text-ink" for="image-studio-enabled">{{ t('nav.imageStudio') }}</label>
    <Toggle id="image-studio-enabled" :model-value="enabled" :disabled="busy" :aria-label="t('nav.imageStudio')" @update:model-value="save" />
    <span v-if="error" role="alert" class="col-span-2 break-words text-sm text-red-600">{{ error }}</span>
  </div>
</template>
<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'
import apiClient from '@/api/client'
import { useAppStore } from '@/stores/app'
const { t } = useI18n()
const appStore = useAppStore()
const enabled = ref(false)
const busy = ref(true)
const error = ref('')
onMounted(async () => {
  try { enabled.value = (await apiClient.get('/admin/image-studio/settings')).data.enabled }
  catch (e) { error.value = (e as Error).message }
  finally { busy.value = false }
})
async function save(value: boolean) {
  busy.value = true
  error.value = ''
  try {
    enabled.value = (await apiClient.put('/admin/image-studio/settings', { enabled: value })).data.enabled
    if (appStore.cachedPublicSettings) {
      appStore.cachedPublicSettings.image_studio_enabled = enabled.value
    }
    await appStore.fetchPublicSettings(true)
  }
  catch (e) { error.value = (e as Error).message }
  finally { busy.value = false }
}
</script>
