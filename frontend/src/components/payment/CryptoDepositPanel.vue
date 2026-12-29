<template>
  <section class="space-y-5 text-sm text-ink-strong dark:text-white">
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-line pb-3">
      <div>
        <h2 class="font-semibold">{{ t('payment.crypto.network') }}</h2>
        <p class="mt-1 text-xs text-ink-muted">{{ t('payment.crypto.finalityNotice') }}</p>
      </div>
      <button type="button" class="btn btn-secondary" :disabled="busy" @click="load()">
        <Icon name="refresh" size="sm" /> {{ t('payment.crypto.refresh') }}
      </button>
    </div>

    <p v-if="failed" role="alert" class="text-amber-700 dark:text-amber-300">{{ t('payment.crypto.failed') }}</p>
    <div v-if="networks.length" class="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-5" :aria-label="t('payment.crypto.network')">
      <button
        v-for="network in networks"
        :key="network.chain"
        type="button"
        class="rounded-xl border px-3 py-3 text-left transition-colors"
        :class="selectedChain === network.chain ? 'border-primary bg-primary/10' : 'border-line hover:bg-surface-muted'"
        :aria-pressed="selectedChain === network.chain"
        :disabled="busy || verifying"
        @click="selectNetwork(network.chain)"
      >
        <span class="block font-semibold">{{ chainLabel(network.chain) }}</span>
        <span class="mt-1 block text-xs" :class="network.available || network.orderAssets.length ? 'text-emerald-600 dark:text-emerald-400' : 'text-amber-700 dark:text-amber-300'">
          {{ network.availabilityLabel }}
        </span>
      </button>
    </div>

    <template v-if="current">
      <div class="grid gap-4 lg:grid-cols-[minmax(0,1.4fr)_minmax(16rem,0.8fr)]">
        <section class="rounded-xl border border-line p-4 sm:p-5">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h3 class="font-semibold">{{ t('payment.crypto.asset') }}</h3>
              <p class="mt-1 text-xs text-ink-muted">{{ chainLabel(current.chain) }} · {{ t('payment.crypto.confirmations') }}: {{ current.confirmations }}</p>
            </div>
            <span class="rounded-full px-2.5 py-1 text-xs" :class="current.available || current.orderAssets.length ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-300' : 'bg-amber-100 text-amber-900 dark:bg-amber-950 dark:text-amber-300'">
              {{ current.availabilityLabel }}
            </span>
          </div>

          <div v-if="hasRate" class="mt-4 grid gap-2 sm:grid-cols-2">
            <article v-for="asset in current.assets" :key="asset.symbol" class="min-w-0 rounded-lg bg-surface-muted p-3">
              <div class="flex items-center justify-between gap-2">
                <strong>{{ asset.symbol }}</strong>
                <span v-if="asset.native" class="text-[11px] text-ink-muted">{{ t('payment.crypto.native') }}</span>
              </div>
              <p class="mt-2 text-xs tabular-nums text-ink-muted">1 {{ asset.symbol }} = ¥{{ asset.rate_cny }}</p>
              <p class="mt-1 text-xs tabular-nums text-ink-muted">
                {{ t('payment.crypto.minimum') }} {{ asset.minimum }}<span v-if="asset.maximum"> · {{ t('payment.crypto.maximum') }} {{ asset.maximum }}</span>
              </p>
              <code v-if="asset.contract" class="mt-2 block truncate text-[11px] text-ink-muted" :title="asset.contract">{{ asset.contract }}</code>
            </article>
          </div>

          <div v-if="hasRate" class="mt-4 rounded-lg border border-line p-3 text-xs text-ink-muted">
            <p>{{ t('payment.crypto.rate') }}: {{ current.rate }} CNY · {{ t('payment.crypto.rateSource') }}: {{ current.rate_source }}</p>
            <p class="mt-1">{{ t('payment.crypto.rateUpdated') }}: {{ formatDate(current.rate_updated_at) }}</p>
            <p class="mt-1">{{ t('payment.crypto.rateAtCredit') }}</p>
          </div>
          <p v-else-if="!failed" role="status" class="mt-4 rounded-lg bg-amber-500/10 p-3 text-sm text-amber-800 dark:text-amber-300">
            {{ t('payment.crypto.rateUnavailable') }}
          </p>

          <aside
            v-if="current.chain !== 'solana' && current.available && !failed && (current.upgrade_available || current.has_legacy_address)"
            class="mt-4 rounded-lg border border-emerald-600/25 bg-emerald-500/5 p-3 text-sm"
            role="status"
          >
            <strong class="text-emerald-800 dark:text-emerald-300">{{ t(current.upgrade_available ? 'payment.crypto.upgradeTitle' : 'payment.crypto.upgradedTitle') }}</strong>
            <p class="mt-1 text-xs leading-5 text-ink-muted">{{ t('payment.crypto.upgradeHint') }}</p>
          </aside>
          <div v-if="visibleAddress" class="mt-5 grid gap-4 sm:grid-cols-[auto_minmax(0,1fr)] sm:items-center">
            <div v-if="qr" class="mx-auto rounded-lg border border-line bg-white p-2">
              <img :src="qr" :alt="t('payment.crypto.copy')" width="168" height="168" />
            </div>
            <div class="min-w-0 space-y-3" :class="{ 'sm:col-span-2': !qr }">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <h3 class="font-semibold">{{ t('payment.crypto.title') }}</h3>
                <span v-if="current.forwarder_version" class="rounded border border-line px-2 py-0.5 text-xs text-ink-muted">
                  {{ t('payment.crypto.contractAddress', { version: current.forwarder_version }) }}
                </span>
                <a v-if="addressExplorerURL" class="text-xs underline" :href="addressExplorerURL" target="_blank" rel="noopener noreferrer">{{ t('payment.crypto.browser') }}</a>
              </div>
              <code class="block select-all break-all font-mono leading-relaxed">{{ visibleAddress }}</code>
              <button type="button" class="btn btn-primary" @click="copy(visibleAddress)">
                <Icon name="copy" size="sm" /> {{ copyLabel === 'copied' ? t('payment.crypto.copied') : t('payment.crypto.copy') }}
              </button>
              <p class="text-xs leading-5 text-amber-800 dark:text-amber-300">{{ t('payment.crypto.finalityNotice') }}</p>
            </div>
          </div>
          <div v-else-if="!failed" class="mt-5 rounded-lg border border-line p-4 text-center">
            <p v-if="!current.available" class="text-sm text-ink-muted">{{ t(current.orderAssets.length ? 'payment.crypto.shared.dedicatedUnavailable' : 'payment.crypto.unavailable') }}</p>
            <button v-if="current.available && hasRate" type="button" class="btn btn-primary" :disabled="busy" @click="load(true, current.chain)">
              <Icon name="wallet" size="sm" /> {{ t(current.upgrade_available ? 'payment.crypto.upgradeAction' : 'payment.crypto.claim') }}
            </button>
          </div>
        </section>

        <CryptoSharedOrderPanel
          v-if="!failed && (current.shared_history || current.orderAssets.length)"
          :key="current.chain" :chain="current.chain" :assets="current.orderAssets"
        />

        <section class="rounded-xl border border-line p-4 sm:p-5">
          <h3 class="font-semibold">{{ t('payment.crypto.verifyTitle') }}</h3>
          <form class="mt-3 space-y-2" @submit.prevent="verify">
            <input v-model.trim="txHash" class="input w-full" :placeholder="t('payment.crypto.hashPlaceholder')" autocomplete="off" spellcheck="false" />
            <button type="submit" class="btn btn-secondary w-full" :disabled="verifying || !txHash">
              {{ verifying ? t('common.loading') : t('payment.crypto.verify') }}
            </button>
          </form>
          <p v-if="verifyResult" class="mt-3 rounded-lg bg-surface-muted p-3 text-xs" role="status">
            {{ verifyMessage }}
            <span v-if="verifyResult.confirmations !== undefined" class="mt-1 block tabular-nums">{{ verifyResult.confirmations }} / {{ verifyResult.required_confirmations }} confirmations</span>
          </p>
        </section>
      </div>

      <section class="border-t border-line pt-4">
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <h3 class="font-semibold">{{ t('payment.crypto.history') }}</h3>
          <div class="flex flex-wrap gap-2">
            <select v-model="statusFilter" class="input" :aria-label="t('payment.crypto.statusFilter')">
              <option value="">{{ t('payment.crypto.all') }}</option>
              <option value="credited">{{ statusLabel('credited') }}</option>
              <option value="pending">{{ statusLabel('pending') }}</option>
              <option value="provisional">{{ statusLabel('provisional') }}</option>
              <option value="review">{{ statusLabel('review') }}</option>
              <option value="ignored">{{ statusLabel('ignored') }}</option>
              <option value="reverted">{{ statusLabel('reverted') }}</option>
            </select>
            <select v-model="timeFilter" class="input" :aria-label="t('payment.crypto.timeFilter')">
              <option value="all">{{ t('payment.crypto.all') }}</option>
              <option value="today">{{ t('payment.crypto.today') }}</option>
              <option value="week">{{ t('payment.crypto.week') }}</option>
              <option value="month">{{ t('payment.crypto.month') }}</option>
            </select>
          </div>
        </div>
        <p v-if="!filteredHistory.length" class="py-5 text-center text-ink-muted">{{ t('payment.crypto.noHistory') }}</p>
        <ul v-else class="mt-2 divide-y divide-line">
          <li v-for="row in filteredHistory" :key="row.chain + row.tx_hash + row.log_index" class="flex flex-wrap items-center justify-between gap-2 py-3">
            <div class="min-w-0">
              <p class="font-medium tabular-nums">{{ row.amount }} {{ row.asset }} · {{ chainLabel(row.chain) }}</p>
              <a v-if="txExplorerURL(row.chain, row.tx_hash)" :href="txExplorerURL(row.chain, row.tx_hash)" target="_blank" rel="noopener noreferrer" class="break-all text-xs text-ink-muted underline">
                {{ formatDate(row.created_at) }} · {{ row.tx_hash }}
              </a>
              <p v-else class="break-all text-xs text-ink-muted">{{ formatDate(row.created_at) }} · {{ row.tx_hash }}</p>
            </div>
            <span class="rounded-full bg-surface-muted px-2.5 py-1 text-xs">{{ statusLabel(displayStatus(row)) }}</span>
          </li>
        </ul>
      </section>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import CryptoSharedOrderPanel from './CryptoSharedOrderPanel.vue'
import Icon from '@/components/icons/Icon.vue'
import { paymentAPI, type CryptoDepositInfo, type CryptoDepositVerifyResult } from '@/api/payment'

const emit = defineEmits<{ credited: [] }>()
const { t, locale } = useI18n()
const networkRows = ref<CryptoDepositInfo['networks']>([])
// Shared orders can remain available when a dedicated address fails its Hub check.
const networks = computed(() => networkRows.value.map(network => {
  const orderAssets = network.shared_enabled && network.rate && network.rate_updated_at
    ? (network.assets ?? []).filter(asset => !asset.native && ['USDT', 'USDC'].includes(asset.symbol)).map(asset => asset.symbol)
    : []
  const availabilityLabel = network.available ? t('payment.crypto.available')
    : t(orderAssets.length ? 'payment.crypto.shared.only' : 'payment.crypto.unavailable')
  return { ...network, orderAssets, availabilityLabel }
}))
const selectedChain = ref('')
const busy = ref(false)
const failed = ref(false)
const qr = ref('')
const copyLabel = ref('copy')
const txHash = ref('')
const verifying = ref(false)
const verifyResult = ref<CryptoDepositVerifyResult>()
const statusFilter = ref('')
const timeFilter = ref('all')
let timer: ReturnType<typeof setInterval> | undefined
let disposed = false

const current = computed(() => networks.value.find(network => network.chain === selectedChain.value))
const hasRate = computed(() => !failed.value && Boolean(current.value?.rate && current.value.rate_updated_at))
const visibleAddress = computed(() => hasRate.value && current.value?.available && !current.value.upgrade_available ? current.value.address || '' : '')
const addressExplorerURL = computed(() => current.value?.address ? explorerURL(current.value.chain, current.value.address, true) : '')
function displayStatus(row: { status: string; provisional?: boolean }) {
  return row.provisional && ['credited', 'already_credited'].includes(row.status) ? 'provisional' : row.status
}
const filteredHistory = computed(() => {
  const rows = current.value?.history ?? []
  const cutoff = timeFilter.value === 'today' ? Date.now() - 86400000
    : timeFilter.value === 'week' ? Date.now() - 7 * 86400000
      : timeFilter.value === 'month' ? Date.now() - 30 * 86400000 : 0
  return rows.filter(row => (!statusFilter.value || displayStatus(row) === statusFilter.value) && (!cutoff || new Date(row.created_at).getTime() >= cutoff))
})
const verifyMessage = computed(() => {
  if (!verifyResult.value) return ''
  if (displayStatus(verifyResult.value) === 'provisional') return t('payment.crypto.verifyProvisional')
  if (verifyResult.value.status === 'pending') return t('payment.crypto.verifyPending')
  if (['credited', 'already_credited'].includes(verifyResult.value.status)) return t('payment.crypto.verifyCredited')
  if (verifyResult.value.status === 'ignored') return t('payment.crypto.verifyIgnored')
  if (verifyResult.value.status === 'review') return t('payment.crypto.verifyReview')
  if (verifyResult.value.status === 'reverted') return t('payment.crypto.verifyReverted')
  return t('payment.crypto.verifyNotFound')
})

const labels: Record<string, string> = {
  bsc: 'BSC (BEP20)', ethereum: 'Ethereum (ERC20)', polygon: 'Polygon PoS', plasma: 'Plasma', solana: 'Solana'
}
const explorerBases: Record<string, string> = {
  ethereum: 'https://etherscan.io/', bsc: 'https://bscscan.com/', polygon: 'https://polygonscan.com/',
  plasma: 'https://plasmascan.to/', solana: 'https://solscan.io/'
}

function chainLabel(chain: string) { return labels[chain] || chain }
function statusLabel(status: string) {
  const known: Record<string, string> = { credited: '已入账', pending: '确认中', provisional: '临时入账', review: '待人工复核', ignored: '已忽略', reverted: '已撤销' }
  if (locale.value.startsWith('en')) {
    const english: Record<string, string> = { credited: 'Credited', pending: 'Confirming', provisional: 'Provisional', review: 'Under review', ignored: 'Ignored', reverted: 'Reverted' }
    return english[status] || status
  }
  return known[status] || status
}
function formatDate(value?: string) {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '—' : date.toLocaleString(locale.value)
}
function explorerURL(chain: string, value: string, address = false) {
  const base = explorerBases[chain]
  if (!base) return ''
  const valid = chain === 'solana'
    ? address ? /^[1-9A-HJ-NP-Za-km-z]{32,44}$/.test(value) : /^[1-9A-HJ-NP-Za-km-z]{64,96}$/.test(value)
    : address ? /^0x[0-9a-fA-F]{40}$/.test(value) : /^0x[0-9a-fA-F]{64}$/.test(value)
  if (!valid) return ''
  const path = chain === 'solana' ? (address ? 'account/' : 'tx/') : (address ? 'address/' : 'tx/')
  return base + path + value
}
function txExplorerURL(chain: string, hash: string) { return explorerURL(chain, hash) }

async function load(claim = false, chain = '') {
  if (busy.value) return
  busy.value = true
  try {
    const { data } = await paymentAPI.cryptoDeposit(claim, chain || undefined)
    if (disposed) return
    if (chain) {
      const updated = data.networks.find(network => network.chain === chain)
      if (!updated) throw new Error('Missing deposit network')
      networkRows.value = networkRows.value.map(network => network.chain === chain ? updated : network)
    } else {
      networkRows.value = data.networks
    }
    if (!selectedChain.value || !networks.value.some(network => network.chain === selectedChain.value)) {
      selectedChain.value = networks.value.find(network => network.available || network.orderAssets.length)?.chain || networks.value[0]?.chain || ''
    }
    failed.value = false
  } catch {
    if (!disposed) {
      failed.value = true
      qr.value = ''
    }
  } finally {
    busy.value = false
  }
}

function selectNetwork(chain: string) {
  if (selectedChain.value === chain || busy.value || verifying.value) return
  // Never flash a cached address while revalidating the selected network.
  networkRows.value = networkRows.value.map(network => network.chain === chain ? { ...network, address: undefined, shared_enabled: false } : network)
  selectedChain.value = chain
  verifyResult.value = undefined
  void load(false, chain)
}

async function renderQR(address: string) {
  try {
    const { default: QRCode } = await import('qrcode')
    const url = await QRCode.toDataURL(address, { width: 336, margin: 2 })
    if (!disposed && visibleAddress.value === address) qr.value = url
  } catch {
    if (visibleAddress.value === address) qr.value = ''
  }
}

async function copy(address: string) {
  try {
    await navigator.clipboard.writeText(address)
    copyLabel.value = 'copied'
  } catch {
    copyLabel.value = 'manual'
  }
}

async function verify() {
  const hash = txHash.value.trim()
  if (!current.value || !hash || verifying.value) return
  verifying.value = true
  verifyResult.value = undefined
  try {
    const { data } = await paymentAPI.verifyCryptoDeposit({ chain: current.value.chain, tx_hash: hash })
    verifyResult.value = data
    if (['credited', 'already_credited', 'provisional'].includes(data.status)) emit('credited')
    await load(false, current.value.chain)
  } catch {
    failed.value = true
  } finally {
    verifying.value = false
  }
}

watch(visibleAddress, address => {
  qr.value = ''
  copyLabel.value = 'copy'
  if (address) void renderQR(address)
}, { immediate: true })

onMounted(() => {
  void load()
  timer = setInterval(() => {
    if (!document.hidden && selectedChain.value) void load(false, selectedChain.value)
  }, 15000)
})
onUnmounted(() => {
  disposed = true
  if (timer) clearInterval(timer)
})
</script>
