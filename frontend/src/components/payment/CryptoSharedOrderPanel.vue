<template>
  <details class="mt-4 rounded-xl border border-line p-4" @toggle="toggle">
    <summary class="cursor-pointer font-medium">{{ t(readOnly ? 'payment.crypto.shared.history' : 'payment.crypto.shared.title') }}</summary>
    <p class="mt-2 text-sm text-amber-700 dark:text-amber-300">{{ t(readOnly ? 'payment.crypto.shared.paused' : 'payment.crypto.shared.hint') }}</p>
    <p v-if="error" role="alert">{{ t(readOnly ? 'payment.crypto.shared.historyError' : 'payment.crypto.shared.error') }}</p>
    <p v-if="active && active.chain !== chain" role="status">{{ t('payment.crypto.shared.other') }}: {{ active.chain }}</p>
    <div v-else-if="active" class="mt-3 space-y-2">
      <p v-if="readOnly" role="status">{{ active.amount }} {{ active.asset }} · {{ t('payment.crypto.shared.pending') }}</p>
      <template v-else>
        <strong class="text-xl tabular-nums">{{ active.amount }} {{ active.asset }} · {{ active.chain }}</strong>
        <p>{{ t('payment.crypto.shared.expires') }} {{ new Date(active.expires_at).toLocaleString() }}</p>
        <code class="block break-all rounded-lg bg-surface-muted p-3">{{ active.address }}</code>
        <button type="button" class="btn btn-secondary" :disabled="busy" @click="cancel">{{ t('payment.crypto.shared.cancel') }}</button>
      </template>
    </div>
    <form v-else-if="ready && !readOnly" class="mt-3 flex flex-wrap gap-2" @submit.prevent="create">
      <select v-model="asset" class="input w-auto" :aria-label="t('payment.crypto.asset')">
        <option v-if="!asset" value="" disabled>{{ t('payment.crypto.shared.selectAsset') }}</option>
        <option v-for="token in assets" :key="token" :value="token">{{ token }}</option>
      </select>
      <input v-model.trim="amount" class="input w-36" inputmode="decimal" placeholder="10 - 5000" :aria-label="t('payment.crypto.shared.amount')" />
      <button type="submit" class="btn btn-primary" :disabled="busy || !valid">{{ t('payment.crypto.shared.create') }}</button>
    </form>
    <p v-for="row in recent" :key="row.id" class="mt-2 text-sm">
      {{ row.amount }} {{ row.asset }} · {{ t('payment.crypto.shared.' + row.status) }}
    </p>
  </details>
</template>

<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { paymentAPI, type CryptoSharedOrder } from '@/api/payment'

const props = defineProps<{ chain: string; assets: string[] }>()
const { t } = useI18n()
const asset = ref(props.assets[0] || '')
const amount = ref('')
watch(() => props.assets, assets => {
  if (asset.value && !assets.includes(asset.value)) {
    asset.value = ''
    amount.value = ''
  }
})
const orders = ref<CryptoSharedOrder[]>([])
const clock = ref(Date.now())
const active = computed(() => orders.value.find(o => o.status === 'pending' && Date.parse(o.expires_at) > clock.value))
const readOnly = computed(() => !props.assets.length || Boolean(active.value && active.value.chain === props.chain && !props.assets.includes(active.value.asset)))
const recent = computed(() => orders.value.filter(o => o.chain === props.chain && o.status !== 'pending').slice(0, 3))
const valid = computed(() => props.assets.includes(asset.value) && /^\d+(\.\d{1,2})?$/.test(amount.value) && Number(amount.value) >= 10 && Number(amount.value) <= 5000)
const ready = ref(false)
const error = ref(false)
const busy = ref(false)
let timer: ReturnType<typeof setInterval> | undefined
let refreshAt = 0

async function sync(action?: () => Promise<unknown>) {
  if (busy.value) return
  busy.value = true
  error.value = false
  try {
    if (action) await action()
    orders.value = (await paymentAPI.sharedOrders()).data
    ready.value = true
  } catch {
    ready.value = false
    orders.value = []
    error.value = true
  } finally {
    clock.value = Date.now()
    refreshAt = clock.value + 10000
    busy.value = false
  }
}

function toggle(event: Event) {
  if (!(event.target as HTMLDetailsElement).open) {
    clearInterval(timer)
    timer = undefined
    return
  }
  if (timer !== undefined) return
  clock.value = Date.now()
  ready.value = false
  orders.value = []
  void sync()
  timer = setInterval(() => {
    clock.value = Date.now()
    if (clock.value >= refreshAt) void sync()
  }, 1000)
}
function create() {
  if (ready.value && valid.value && !active.value) void sync(() => paymentAPI.createShared({ chain: props.chain, asset: asset.value, amount: amount.value }))
}
function cancel() {
  const id = active.value?.id
  if (id && !readOnly.value && active.value?.chain === props.chain) void sync(() => paymentAPI.cancelShared(id))
}
onUnmounted(() => clearInterval(timer))
</script>
