<template>
  <button v-if="keyId && ip && !deleted" type="button"
    class="btn btn-ghost btn-inline shrink-0 text-danger"
    :disabled="pending || blocked" :title="t('common.blockKeyIP.scope', { id: keyId })" @click.stop="block">
    {{ t(pending ? 'common.loading' : blocked ? 'common.blockKeyIP.blocked' : 'common.blockKeyIP.action') }}
  </button>
</template>
<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import apiKeysAPI from '@/api/admin/apiKeys'
import { useAppStore } from '@/stores'
const props = defineProps<{ keyId?: number | null; ip?: string | null; deleted?: boolean }>()
const { t } = useI18n()
const app = useAppStore()
const pending = ref(false)
const blocked = ref(false)
watch(() => [props.keyId, props.ip], () => { blocked.value = false })
async function block() {
  if (pending.value || blocked.value || !props.keyId || !props.ip || props.deleted) return
  const id = props.keyId
  const ip = props.ip
  pending.value = true
  try {
    await apiKeysAPI.blockIP(id, ip)
    if (props.keyId === id && props.ip === ip) blocked.value = true
    app.showSuccess(t('common.blockKeyIP.success', { ip, id }))
  } catch { app.showError(t('common.blockKeyIP.failed')) }
  finally { pending.value = false }
}
</script>
