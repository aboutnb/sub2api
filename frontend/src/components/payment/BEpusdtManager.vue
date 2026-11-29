<template>
  <details class="collection-settings query-controls reference-native-selects min-w-0" @toggle="onToggle">
    <summary class="flex min-h-11 cursor-pointer list-none items-center justify-between gap-3 py-3 font-medium text-ink-strong">
      <span>{{ t(`${prefix}.collectionTitle`) }}</span>
      <svg aria-hidden="true" viewBox="0 0 20 20" class="h-4 w-4 shrink-0 text-ink-muted transition-transform duration-150">
        <path d="m5 7.5 5 5 5-5" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="1.7" />
      </svg>
    </summary>
    <div class="space-y-6 pt-3">
      <p class="text-sm text-gray-500 dark:text-gray-400">{{ t(`${prefix}.collectionHint`) }}</p>
      <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
      <p v-if="busy" role="status" class="text-sm text-gray-500">{{ t('common.loading') }}</p>
      <template v-if="loaded">
        <section class="space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <h3 class="font-medium">{{ t(`${prefix}.wallets`) }}</h3>
            <button type="button" class="btn btn-secondary" :disabled="busy" @click="resetWallet">{{ t(`${prefix}.addWallet`) }}</button>
          </div>
          <div v-for="wallet in wallets" :key="wallet.id" class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-2 border-b border-line py-3 [overflow-wrap:anywhere]">
            <div class="min-w-0 flex-[1_1_65%] sm:flex-1">
              <p class="font-medium">{{ wallet.name || networkName(wallet.trade_type) }} <span class="font-normal text-ink-muted">· {{ networkName(wallet.trade_type) }}</span></p>
              <p class="break-all font-mono text-xs text-gray-500">{{ wallet.address }}</p>
              <p v-if="wallet.remark" class="mt-1 text-xs text-gray-500">{{ wallet.remark }}</p>
            </div>
            <span class="shrink-0 text-sm" :class="wallet.status === 1 ? 'text-emerald-700 dark:text-emerald-400' : 'text-ink-muted'">{{ t(wallet.status === 1 ? 'common.enabled' : 'common.disabled') }}</span>
            <div class="flex basis-full justify-end gap-1 sm:basis-auto">
              <button type="button" class="btn btn-ghost" :disabled="busy" @click="editWallet(wallet)">{{ t('common.edit') }}</button>
              <button type="button" class="btn btn-ghost text-danger" :disabled="busy" @click="deleteTarget = wallet.id">{{ t('common.delete') }}</button>
            </div>
            <div v-if="deleteTarget === wallet.id" class="flex basis-full flex-wrap items-center gap-2 pt-1" role="group" :aria-label="t(`${prefix}.deleteWalletConfirm`)">
              <span class="text-sm">{{ t(`${prefix}.deleteWalletConfirm`) }}</span>
              <button type="button" class="btn btn-primary" :disabled="busy" @click="run(() => bepusdtAPI.deleteWallet(wallet.id))">{{ t('common.confirm') }}</button>
              <button type="button" class="btn btn-ghost" @click="deleteTarget = null">{{ t('common.cancel') }}</button>
            </div>
          </div>
          <p v-if="wallets.length === 0" class="text-sm text-gray-500">{{ t(`${prefix}.noWallets`) }}</p>
          <div class="grid min-w-0 gap-x-5 gap-y-4 border-t border-line pt-4 md:grid-cols-2">
            <div><label for="bepusdt-wallet-name" class="input-label">{{ t(`${prefix}.walletName`) }}</label><input id="bepusdt-wallet-name" v-model="walletForm.name" class="input" :disabled="busy" /></div>
            <div><label for="bepusdt-wallet-network" class="input-label">{{ t(`${prefix}.walletNetwork`) }}</label><select id="bepusdt-wallet-network" v-model="walletForm.trade_type" class="input" :disabled="busy"><option v-for="network in BEPUSDT_TRADE_TYPES" :key="network.value" :value="network.value">{{ network.label }}</option></select></div>
            <div class="md:col-span-2"><label for="bepusdt-wallet-address" class="input-label">{{ t(`${prefix}.walletAddress`) }}</label><input id="bepusdt-wallet-address" v-model="walletForm.address" class="input font-mono" :disabled="busy" autocomplete="off" /></div>
            <div><label for="bepusdt-wallet-remark" class="input-label">{{ t(`${prefix}.walletRemark`) }}</label><input id="bepusdt-wallet-remark" v-model="walletForm.remark" class="input" :disabled="busy" /></div>
            <label class="flex min-h-11 items-center gap-2"><input v-model="walletEnabled" type="checkbox" class="h-4 w-4 accent-primary-600" :disabled="busy" />{{ t('common.enabled') }}</label>
            <div class="flex gap-2 md:col-span-2">
              <button type="button" class="btn btn-primary" :disabled="busy || !walletForm.address.trim()" @click="saveWallet">{{ t('common.save') }}</button>
              <button v-if="walletForm.id" type="button" class="btn btn-ghost" @click="resetWallet">{{ t('common.cancel') }}</button>
            </div>
          </div>
        </section>
        <section class="space-y-3 border-t border-line pt-5">
          <h3 class="font-medium">{{ t(`${prefix}.nodes`) }}</h3>
          <p class="text-xs text-gray-500">{{ t(`${prefix}.nodesHint`) }}</p>
          <div class="grid gap-3 md:grid-cols-2">
            <div v-for="node in nodes" :key="node.key">
              <label class="input-label">{{ node.label }}</label><input v-model="settings[node.key]" class="input font-mono text-xs" :disabled="busy" />
            </div>
            <div v-for="secret in secrets" :key="secret.key">
              <label class="input-label">{{ secret.label }}</label><input v-model="settings[secret.key]" type="password" class="input" :disabled="busy" autocomplete="new-password" :placeholder="secretConfigured[secret.key] ? t('admin.accounts.leaveEmptyToKeep') : ''" />
            </div>
            <div><label class="input-label">{{ t(`${prefix}.rateSource`) }}</label><input v-model="settings.rate_sync_coingecko_api_url" class="input" :disabled="busy" /></div>
            <div><label class="input-label">{{ t(`${prefix}.rateInterval`) }}</label><input v-model="settings.rate_sync_interval" type="number" min="60" max="86400" class="input" :disabled="busy" /></div>
          </div>
          <button type="button" class="btn btn-primary" :disabled="busy" @click="run(() => bepusdtAPI.saveSettings(settings))">{{ t('common.save') }}</button>
        </section>
        <section class="space-y-3 border-t border-line pt-5">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <h3 class="font-medium">{{ t(`${prefix}.scanStatus`) }}</h3>
            <button type="button" class="btn btn-ghost" :disabled="busy" data-testid="check-payment-nodes" @click="checkNodes">{{ t(`${prefix}.checkNodes`) }}</button>
            <button type="button" class="btn btn-ghost" :disabled="busy" @click="run()">{{ t('common.refresh') }}</button>
          </div>
          <p class="text-xs text-gray-500">{{ t(`${prefix}.scanHint`) }}</p>
          <p v-if="Object.keys(stats).length === 0" class="text-sm text-gray-500">{{ t(`${prefix}.scanIdle`) }}</p>
          <div v-for="(stat, network) in stats" :key="network" class="flex min-w-0 flex-wrap gap-x-5 gap-y-1 border-b border-line py-3 text-sm [overflow-wrap:anywhere]">
            <span class="font-medium">{{ network }}</span>
            <span>{{ t(`${prefix}.scanBlock`) }}: {{ stat.block || '—' }}</span>
            <span v-if="stat.head">{{ t(`${prefix}.scanHead`) }}: {{ stat.head }}</span>
            <span>{{ t(`${prefix}.scanSuccess`) }}: {{ stat.succ }}</span>
            <span>{{ stat.time ? new Date(stat.time * 1000).toLocaleString() : t(`${prefix}.scanNeverSucceeded`) }}</span>
            <span v-if="stat.endpoint">{{ stat.endpoint }} <span v-if="stat.failover" class="text-amber-600">{{ t(`${prefix}.usingFallback`) }}</span></span>
            <p v-if="stat.status === 'error'" role="alert" class="basis-full text-red-600">{{ t(`${prefix}.scanRetrying`) }}: {{ stat.error }}</p>
          </div>
          <div v-for="(check, network) in nodeChecks" :key="network" class="border-l-2 pl-3 text-sm [overflow-wrap:anywhere]" :class="check.status === 'healthy' ? 'border-green-200 text-green-700 dark:border-green-800 dark:text-green-400' : 'border-red-200 text-red-600 dark:border-red-800'">
            {{ network }} · {{ t(`${prefix}.${check.status === 'healthy' ? 'nodeHealthy' : 'nodeUnavailable'}`) }} · {{ new Date(check.checked_at * 1000).toLocaleString() }}
            <p v-if="check.error" class="mt-1 break-words">{{ check.error }}</p>
          </div>
        </section>
        <section class="space-y-3 border-t border-line pt-5">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <h3 class="font-medium">{{ t(`${prefix}.rates`) }}</h3><button type="button" class="btn btn-ghost" :disabled="busy" @click="run(bepusdtAPI.syncRates)">{{ t(`${prefix}.syncRates`) }}</button>
          </div>
          <p class="text-xs text-gray-500">{{ t(`${prefix}.ratesHint`) }}</p>
          <div v-if="latestRates.length" class="divide-y divide-line">
            <div v-for="rate in latestRates" :key="`${rate.crypto}:${rate.fiat}`" class="flex min-h-11 items-center justify-between gap-4 py-2 text-sm">
              <span class="text-ink-muted">{{ rate.crypto }} / {{ rate.fiat }}</span>
              <span class="text-right font-medium tabular-nums">{{ rate.rate }} {{ rate.fiat }}</span>
            </div>
          </div>
          <div class="grid min-w-0 items-end gap-3 border-t border-line pt-4 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(0,1.2fr)_auto]">
            <div><label for="bepusdt-rate-coin" class="input-label">{{ t(`${prefix}.coin`) }}</label><select id="bepusdt-rate-coin" v-model="rateForm.crypto" class="input"><option v-for="coin in ['USDT', 'USDC', 'TRX', 'ETH', 'BNB', 'GRAM']" :key="coin">{{ coin }}</option></select></div>
            <div><label for="bepusdt-rate-fiat" class="input-label">{{ t(`${prefix}.fiat`) }}</label><select id="bepusdt-rate-fiat" v-model="rateForm.fiat" class="input"><option v-for="fiat in ['CNY', 'USD', 'EUR', 'GBP', 'JPY']" :key="fiat">{{ fiat }}</option></select></div>
            <div><label for="bepusdt-rate-value" class="input-label">{{ t(`${prefix}.manualRate`) }}</label><input id="bepusdt-rate-value" v-model="rateForm.rate" type="number" min="0" step="any" class="input tabular-nums" /></div>
            <button type="button" class="btn btn-primary" :disabled="busy || Number(rateForm.rate) <= 0" @click="run(() => bepusdtAPI.saveRate(rateForm.fiat, rateForm.crypto, rateForm.rate))">{{ t('common.save') }}</button>
          </div>
        </section>
      </template>
    </div>
  </details>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { bepusdtAPI, type CollectionConfig, type CryptoWallet, type CryptoRate } from '@/api/admin/bepusdt'
import { BEPUSDT_TRADE_TYPES } from './providerConfig'
defineProps<{ userId?: number | null }>()
const { t } = useI18n()
const prefix = 'admin.settings.payment'
const loaded = ref(false)
const busy = ref(false)
const error = ref('')
const settings = reactive<Record<string, string>>({})
const secretConfigured = ref<Record<string, boolean>>({})
const wallets = ref<CryptoWallet[]>([])
const rates = ref<CryptoRate[]>([])
const stats = ref<CollectionConfig['stats']>({})
const nodeChecks = ref<NonNullable<CollectionConfig['node_checks']>>({})
const deleteTarget = ref<number | null>(null)
const emptyWallet = (): CryptoWallet => ({ id: 0, name: '', address: '', trade_type: 'usdt.bep20', status: 1, remark: '' })
const walletForm = reactive(emptyWallet())
const walletEnabled = computed({ get: () => walletForm.status === 1, set: (value: boolean) => { walletForm.status = value ? 1 : 0 } })
const rateForm = reactive({ fiat: 'CNY', crypto: 'USDT', rate: '' })
const nodes = [
  { key: 'rpc_endpoint_tron', label: 'Tron gRPC' },
  ...[['ethereum', 'Ethereum'], ['bsc', 'BSC'], ['polygon', 'Polygon'], ['solana', 'Solana'], ['aptos', 'Aptos'], ['arbitrum', 'Arbitrum'], ['xlayer', 'X-Layer'], ['base', 'Base'], ['plasma', 'Plasma']].map(([key, label]) => ({ key: `rpc_endpoint_${key}`, label: `${label} RPC` })),
  { key: 'rpc_global_config_url_ton', label: 'TON Global Config' },
]
const secrets = [{ key: 'rpc_endpoint_tron_grid_api_key', label: 'TronGrid API Key' }, { key: 'rate_sync_coingecko_api_key', label: 'CoinGecko API Key' }]
const latestRates = computed(() => {
  const seen = new Set<string>()
  return rates.value.filter(rate => { const key = `${rate.crypto}:${rate.fiat}`; if (seen.has(key)) return false; seen.add(key); return true })
})
function networkName(value: string) { return BEPUSDT_TRADE_TYPES.find(network => network.value === value)?.label || value }
function resetWallet() { Object.assign(walletForm, emptyWallet()) }
function editWallet(wallet: CryptoWallet) { Object.assign(walletForm, wallet) }
async function load() {
  const { data } = await bepusdtAPI.get()
  Object.keys(settings).forEach(key => delete settings[key])
  Object.assign(settings, data.settings)
  secretConfigured.value = data.secret_configured
  wallets.value = data.wallets || []
  rates.value = data.rates || []
  stats.value = data.stats || {}
  nodeChecks.value = data.node_checks || {}
  loaded.value = true
}
async function checkNodes() {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try { const { data } = await bepusdtAPI.checkNodes(); nodeChecks.value = data.node_checks }
  catch (cause) { error.value = (cause as { message?: string }).message || t(`${prefix}.collectionError`) }
  finally { busy.value = false }
}
async function run(action?: () => Promise<unknown>) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try { if (action) await action(); await load(); deleteTarget.value = null }
  catch (cause) { error.value = (cause as { message?: string }).message || t(`${prefix}.collectionError`) }
  finally { busy.value = false }
}
async function saveWallet() { await run(() => bepusdtAPI.saveWallet({ ...walletForm })); if (!error.value) resetWallet() }
function onToggle(event: Event) { if ((event.target as HTMLDetailsElement).open && !loaded.value) void run() }
</script>

<style scoped>
.collection-settings .text-gray-500 {
  color: var(--av-color-text-muted);
}
.collection-settings .text-gray-400 {
  color: var(--av-color-text-muted);
}
.collection-settings > summary::-webkit-details-marker {
  display: none;
}
.collection-settings[open] > summary > svg {
  transform: rotate(180deg);
}
.collection-settings .grid > div {
  min-width: 0;
}
.collection-settings input,
.collection-settings select {
  max-width: 100%;
  min-width: 0;
}
.collection-settings summary:focus-visible {
  @apply outline outline-2 outline-offset-2 outline-primary-500;
}
</style>
