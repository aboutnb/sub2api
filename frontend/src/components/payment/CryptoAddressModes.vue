<template>
  <section class="space-y-3" data-testid="crypto-address-modes">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h3 class="font-semibold text-ink-strong">{{ copy('title') }}</h3>
      <span class="inline-flex items-center gap-1 text-xs text-ink-muted">
        <Icon name="server" size="xs" aria-hidden="true" />
        {{ copy('readOnly') }}
      </span>
    </div>
    <p v-if="!policy" class="text-xs text-ink-muted" role="status">{{ copy('unknown') }}</p>
    <p v-else-if="policy.mode === 'invalid'" class="rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-900 dark:bg-amber-950/40 dark:text-amber-200" role="alert">
      {{ copy('invalid') }}
    </p>
    <div class="grid gap-3 lg:grid-cols-3">
      <section
        v-for="item in modes"
        :key="item.key"
        :data-testid="`crypto-mode-${item.key}`"
        class="flex min-w-0 flex-col rounded-xl border p-4"
        :class="policy?.mode === item.key ? 'border-brand bg-brand-soft/40' : 'border-line'"
      >
        <header class="flex flex-wrap items-center gap-2">
          <span class="rounded-md px-2 py-1 font-mono text-xs font-bold" :class="policy?.mode === item.key ? 'bg-brand text-white' : 'bg-surface-muted text-ink-muted'">
            {{ item.version }}
          </span>
          <h4 class="font-semibold text-ink-strong">{{ copy(item.key) }}</h4>
          <span v-if="policy?.mode === item.key" class="ml-auto inline-flex items-center gap-1 text-xs font-medium text-brand" data-testid="crypto-mode-current">
            <Icon name="checkCircle" size="xs" aria-hidden="true" />
            {{ copy('newAddresses') }}
          </span>
        </header>
        <p class="mt-2 text-xs leading-5 text-ink-muted lg:min-h-10">{{ copy(item.key + 'Hint') }}</p>
        <dl v-if="item.key === 'hd'" class="mt-3 space-y-3 border-t border-line pt-3 text-xs">
          <div v-for="row in hdAddresses" :key="row.label">
            <dt class="text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.' + row.label) }}</dt>
            <dd class="mt-1 break-all text-ink-strong" :class="{ 'font-mono': row.address }">
              {{ row.address || copy('notAvailable') }}
            </dd>
          </div>
        </dl>
        <dl v-else-if="item.key === 'shared'" class="mt-3 space-y-3 border-t border-line pt-3 text-xs">
          <div>
            <dt class="text-ink-muted">{{ copy('sharedChains') }}</dt>
            <dd class="mt-1 text-ink-strong">
              {{ sharedChains.map(chain => t('admin.settings.payment.cryptoDeposit.networks.' + chain)).join(' · ') || copy('notConfigured') }}
            </dd>
          </div>
          <div>
            <dt class="text-ink-muted">{{ copy('sharedAssets') }}</dt>
            <dd class="mt-1 text-ink-strong">USDT / USDC</dd>
          </div>
        </dl>
        <dl v-else class="mt-3 space-y-3 border-t border-line pt-3 text-xs">
          <div>
            <dt class="flex flex-wrap justify-between gap-1 text-ink-muted">
              {{ copy('hub') }}
              <span v-if="policy?.mode === 'forwarder' && policy.hub_version" class="font-medium text-ink-strong">Hub v{{ policy.hub_version }}</span>
            </dt>
            <dd class="mt-1 break-all text-ink-strong" :class="{ 'font-mono': policy?.hub_address }">
              {{ policy?.hub_address || copy(policy?.mode === 'hd' ? 'notConfigured' : 'notAvailable') }}
            </dd>
          </div>
          <div>
            <dt class="text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.operatorEvmAddress') }}</dt>
            <dd v-if="policy?.mode === 'forwarder' && wallet.configured && !wallet.operator_evm_address" class="mt-1 text-amber-700 dark:text-amber-300">
              {{ copy('operatorMissing') }}
            </dd>
            <dd v-else class="mt-1 break-all text-ink-strong" :class="{ 'font-mono': wallet.operator_evm_address }">
              {{ wallet.operator_evm_address || copy('notAvailable') }}
            </dd>
          </div>
          <div v-if="policy?.mode === 'forwarder'" class="flex flex-wrap justify-between gap-1">
            <dt class="text-ink-muted">{{ copy('rotation') }}</dt>
            <dd>{{ copy(policy.auto_rotate ? 'rotate' : 'keep') }}</dd>
            <dd class="w-full text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.modes.history', { count: policy.historical_hub_count }) }}</dd>
          </div>
        </dl>
        <div class="mt-auto pt-4">
          <button v-if="item.key === 'hd'" type="button" class="text-sm font-medium text-brand hover:underline" @click="emit('openWallet')">
            {{ copy('openWallet') }}
          </button>
          <button v-else-if="item.key === 'shared'" type="button" data-testid="crypto-open-shared" class="text-sm font-medium text-brand hover:underline" @click="emit('openShared')">
            {{ copy('openShared') }}
          </button>
          <button v-else type="button" class="inline-flex items-center gap-1 text-sm font-medium text-brand hover:underline" :aria-expanded="showSetup" aria-controls="crypto-server-setup" @click="showSetup = !showSetup">
            {{ copy('serverSetup') }}
            <Icon name="chevronDown" size="xs" :class="{ 'rotate-180': showSetup }" aria-hidden="true" />
          </button>
        </div>
      </section>
    </div>
    <p class="text-xs leading-5 text-ink-muted">{{ copy('scope') }}</p>
    <div v-show="showSetup" id="crypto-server-setup" class="text-xs">
      <dl class="grid gap-2 rounded-lg bg-surface-muted/50 p-3 leading-5 sm:grid-cols-[auto_1fr]">
        <template v-for="field in serverFields" :key="field.name">
          <dt class="break-all font-mono text-ink-strong">{{ field.name }}</dt>
          <dd class="text-ink-muted">{{ copy(field.hint) }}</dd>
        </template>
      </dl>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { CryptoWalletAdminStatus } from '@/api/admin/payment'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{ wallet: CryptoWalletAdminStatus; sharedChains: string[] }>()
const emit = defineEmits<{ openWallet: []; openShared: [] }>()
const showSetup = ref(false)
const { t } = useI18n()
const copy = (key: string) => t('admin.settings.payment.cryptoDeposit.modes.' + key)
const policy = computed(() => props.wallet.evm_address_policy)
const modes = [
  { key: 'hd', version: 'V1' },
  { key: 'shared', version: 'V2' },
  { key: 'forwarder', version: 'V3' },
] as const
const hdAddresses = computed(() => [
  { label: 'hotEvmAddress', address: props.wallet.hot_evm_address },
  { label: 'hotSolanaAddress', address: props.wallet.hot_solana_address },
])
const serverFields = [
  { name: 'AIVOZA_CRYPTO_EVM_FORWARDERS', hint: 'pins' },
  { name: 'CRYPTO_FORWARDER_OPERATOR_KEY', hint: 'operator' },
  { name: 'AIVOZA_CRYPTO_EVM_AUTO_ROTATE', hint: 'autoRotate' },
]
</script>
