<template>
  <section class="card overflow-hidden" data-testid="crypto-deposit-admin-settings">
    <div class="border-b border-line px-4 py-4 sm:px-5">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h2 class="text-lg font-semibold text-ink-strong dark:text-white">
            {{ t('admin.settings.payment.cryptoDeposit.title') }}
          </h2>
          <p class="mt-1 max-w-3xl text-sm text-ink-muted">
            {{ t('admin.settings.payment.cryptoDeposit.description') }}
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-3">
          <span v-if="hasUnsavedChanges || (!loading && !loadError && hasSweepChanges)" class="rounded-full bg-amber-100 px-2.5 py-1 text-xs font-medium text-amber-900 dark:bg-amber-950/50 dark:text-amber-200" data-testid="crypto-deposit-unsaved">
            {{ t('admin.settings.payment.cryptoDeposit.unsaved') }}
          </span>
          <span v-else-if="saved && panel === 'network'" role="status" class="text-xs text-emerald-700 dark:text-emerald-300">{{ saved }}</span>
        </div>
      </div>
    </div>

    <div v-if="loading" class="p-6 text-sm text-ink-muted">{{ t('common.loading') }}</div>
    <div v-else-if="loadError" class="flex flex-wrap items-center justify-between gap-4 p-5">
      <div role="alert" class="min-w-0 flex-1 basis-64">
        <h3 class="text-sm font-semibold text-ink-strong">{{ t('admin.settings.payment.cryptoDeposit.loadFailed') }}</h3>
        <p class="mt-1 break-words text-sm leading-relaxed text-ink-muted">{{ errorMessage(loadError, 'load') }}</p>
      </div>
      <button type="button" class="btn btn-secondary" data-testid="crypto-config-retry" @click="load">
        {{ t('common.retry') }}
      </button>
    </div>
    <div v-else class="space-y-5 p-3 sm:p-5">
      <div role="group" :aria-label="t('admin.settings.payment.cryptoDeposit.title')" class="grid grid-cols-2 gap-1 rounded-xl bg-surface-muted/60 p-1 lg:grid-cols-4">
        <button
          v-for="item in panels"
          :key="item.key"
          type="button"
          :data-testid="`crypto-panel-${item.key}`"
          :aria-controls="`crypto-settings-${item.key}`"
          :aria-pressed="panel === item.key"
          class="tab h-auto min-w-0 justify-start px-2 py-2 text-left sm:px-3"
          @click="panel = item.key"
        >
          <Icon :name="item.icon" size="md" class="hidden shrink-0 sm:block" aria-hidden="true" />
          <span class="min-w-0">
            <span class="block font-semibold">{{ t('admin.settings.payment.cryptoDeposit.panels.' + item.key) }}</span>
            <span class="block text-xs font-normal" :class="item.attention ? 'text-amber-700 dark:text-amber-300' : 'text-ink-muted'">
              {{ item.summary }}
            </span>
          </span>
        </button>
      </div>

      <div v-if="!config.encryption_configured" class="rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-900 dark:border-amber-800 dark:bg-amber-950/30 dark:text-amber-200">
        {{ t('admin.settings.payment.cryptoDeposit.encryptionRequired') }}
      </div>

      <div v-show="panel === 'wallet'" id="crypto-settings-wallet" class="space-y-5">
        <CryptoAddressModes
          :wallet="wallet"
          :shared-chains="Object.keys(savedSharedAddresses)"
          @open-wallet="focusSection(walletSection)"
          @open-shared="openShared"
        />
        <section ref="walletSection" tabindex="-1" class="scroll-mt-24 border-t border-line pt-4" data-testid="crypto-deposit-wallet-vault">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div>
              <h3 class="font-semibold text-ink-strong dark:text-white">{{ t('admin.settings.payment.cryptoDeposit.walletTitle') }}</h3>
              <p class="mt-1 text-xs text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.walletHint') }}</p>
            </div>
            <span :class="wallet.configured ? 'text-emerald-700 dark:text-emerald-300' : 'text-amber-700 dark:text-amber-300'" role="status">
              {{ wallet.configured ? t('admin.settings.payment.cryptoDeposit.walletReady') : t('admin.settings.payment.cryptoDeposit.walletMissing') }}
            </span>
          </div>
          <p v-if="wallet.configured && !wallet.sweep_ready" class="mt-3 rounded-lg border border-amber-300 bg-amber-50 px-3 py-2 text-xs text-amber-900 dark:border-amber-800 dark:bg-amber-950/30 dark:text-amber-200">
            {{ t('admin.settings.payment.cryptoDeposit.sweepNotReady') }}
          </p>
          <p v-if="wallet.configured" class="mt-3 break-all font-mono text-xs text-ink-muted">{{ wallet.derivation }}</p>
          <div v-else class="mt-4 grid gap-3 md:grid-cols-2">
            <label class="text-sm text-ink-strong dark:text-white">
              {{ t('admin.settings.payment.cryptoDeposit.depositMnemonic') }}
              <textarea v-model="depositMnemonic" autocomplete="off" autocapitalize="none" spellcheck="false" rows="2" class="input mt-1 font-mono text-xs" />
            </label>
            <label class="text-sm text-ink-strong dark:text-white">
              {{ t('admin.settings.payment.cryptoDeposit.hotMnemonic') }}
              <textarea v-model="hotMnemonic" autocomplete="off" autocapitalize="none" spellcheck="false" rows="2" class="input mt-1 font-mono text-xs" />
            </label>
            <label class="max-w-xs text-sm text-ink-strong dark:text-white">
              {{ t('admin.settings.payment.cryptoDeposit.walletTotp') }}
              <input v-model.trim="totpCode" inputmode="numeric" autocomplete="one-time-code" maxlength="8" class="input mt-1" />
            </label>
            <p class="self-end text-xs leading-5 text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.walletInitializeWarning') }}</p>
            <p v-if="walletError" role="alert" class="text-sm text-danger md:col-span-2">{{ walletError }}</p>
            <div>
              <button type="button" class="btn btn-primary btn-sm" :disabled="walletSaving || !canInitializeWallet || !config.encryption_configured" @click="initializeWallet">
                {{ walletSaving ? t('common.loading') : t('admin.settings.payment.cryptoDeposit.walletInitialize') }}
              </button>
            </div>
          </div>
        </section>
      </div>

      <div v-show="panel === 'network'" id="crypto-settings-network" class="space-y-4">
        <div class="flex items-center justify-between gap-4">
          <div>
            <h3 class="font-semibold text-ink-strong">{{ t('admin.settings.payment.cryptoDeposit.enable') }}</h3>
            <p class="mt-1 text-xs leading-5 text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.enableHint') }}</p>
          </div>
          <Toggle v-model="config.enabled" data-testid="crypto-channel-enabled" :aria-label="t('admin.settings.payment.cryptoDeposit.enable')" />
        </div>
        <div>
          <h3 class="text-sm font-semibold text-ink-strong">{{ t('admin.settings.payment.cryptoDeposit.settlement') }}</h3>
          <p class="mt-1 text-xs leading-5 text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.runtimeHint') }}</p>
        </div>
        <div class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-line bg-surface-muted/30 px-4 py-3 dark:border-line dark:bg-surface-muted/10" data-testid="crypto-deposit-network-toolbar">
          <p class="text-xs text-ink-muted">
            {{ t('admin.settings.payment.cryptoDeposit.networkSummary', { enabled: enabledNetworkCount, total: config.networks.length }) }}
          </p>
          <div class="flex gap-2">
            <button type="button" class="btn btn-ghost btn-sm" @click="setAllNetworksExpanded(true)">
              {{ t('admin.settings.payment.cryptoDeposit.expandAll') }}
            </button>
            <button type="button" class="btn btn-ghost btn-sm" @click="setAllNetworksExpanded(false)">
              {{ t('admin.settings.payment.cryptoDeposit.collapseAll') }}
            </button>
          </div>
        </div>

        <article v-for="network in config.networks" :key="network.chain" class="rounded-xl border border-line p-4 dark:border-line">
          <header class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h3 class="font-semibold text-ink-strong dark:text-white">
                {{ networkName(network.chain) }}
              </h3>
              <p class="text-xs text-ink-muted">{{ network.assets.map(a => a.symbol).join(' · ') }}</p>
            </div>
            <Toggle
              v-model="network.enabled"
              :aria-label="t('admin.settings.payment.cryptoDeposit.networkEnabled', { network: networkName(network.chain) })"
              @update:model-value="network.enabled && (expandedNetworks[network.chain] = true)"
            />
          </header>

          <details
            :open="expandedNetworks[network.chain]"
            class="mt-4 rounded-lg border border-line dark:border-line"
            :data-testid="`crypto-deposit-network-${network.chain}`"
            @toggle="syncExpanded(network.chain, $event)"
          >
            <summary class="flex cursor-pointer list-none items-center justify-between gap-3 px-4 py-3 text-sm font-medium text-ink-strong marker:hidden dark:text-white">
              <span>{{ t('admin.settings.payment.cryptoDeposit.networkConfig') }}</span>
              <span class="flex items-center gap-2 text-xs font-normal text-ink-muted">
                <span>{{ network.enabled ? t('admin.settings.payment.cryptoDeposit.enabled') : t('admin.settings.payment.cryptoDeposit.disabled') }}</span>
                <span aria-hidden="true">⌄</span>
              </span>
            </summary>

            <div class="space-y-5 border-t border-line p-4 dark:border-line">
              <section class="grid gap-4 md:grid-cols-2" :aria-label="t('admin.settings.payment.cryptoDeposit.connectionSection')">
                <div class="md:col-span-2">
                  <label class="input-label">{{ t('admin.settings.payment.cryptoDeposit.rpc') }}</label>
                  <div class="flex gap-2">
                    <input
                      v-model.trim="network.rpc_url" data-testid="crypto-primary"
                      type="password"
                      autocomplete="new-password"
                      class="input min-w-0"
                      :placeholder="network.rpc_url_configured ? t('admin.settings.payment.cryptoDeposit.rpcKeep') : t('admin.settings.payment.cryptoDeposit.rpcPlaceholder')"
                      :aria-label="t('admin.settings.payment.cryptoDeposit.rpc')"
                      @input="network.clear_rpc_url = false"
                    />
                    <button v-if="network.rpc_url_configured" type="button" class="btn btn-secondary btn-sm shrink-0" @click="clearRpc(network)">
                      {{ t('admin.settings.payment.cryptoDeposit.clearRpc') }}
                    </button>
                  </div>
                  <p class="mt-1 text-xs text-ink-muted">
                    {{ network.rpc_url_configured ? t('admin.settings.payment.cryptoDeposit.rpcConfigured') : t('admin.settings.payment.cryptoDeposit.rpcRequired') }}
                  </p>
                </div>
              </section>
              <section class="space-y-3" :aria-label="t('admin.settings.payment.cryptoDeposit.assetsSection')">
                <label class="block">
                  <span class="input-label">{{ t('admin.settings.payment.cryptoDeposit.rateMode') }}</span>
                  <select v-model="network.rate_mode" data-testid="crypto-rate-mode" class="input" :aria-label="t('admin.settings.payment.cryptoDeposit.rateMode')">
                    <option value="manual">{{ t('admin.settings.payment.cryptoDeposit.manualRate') }}</option>
                    <option value="c2c">{{ t('admin.settings.payment.cryptoDeposit.liveRate') }}</option>
                  </select>
                </label>
                <p v-if="network.rate_mode === 'c2c'" class="text-xs leading-5 text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.liveHint') }}</p>
                <div v-if="network.rate_mode !== 'c2c'" class="grid gap-3 sm:grid-cols-2">
                  <label v-for="(asset, index) in network.assets" :key="index">
                    <span class="input-label">{{ asset.symbol }} · {{ t('admin.settings.payment.cryptoDeposit.rate') }}</span>
                    <input v-model.trim="asset.rate_cny" class="input" inputmode="decimal" :data-testid="'crypto-rate-' + asset.symbol" @input="touchRateUpdatedAt(network)" />
                  </label>
                  <p class="text-xs text-ink-muted sm:col-span-2">{{ t('admin.settings.payment.cryptoDeposit.manualHint') }} {{ network.rate_updated_at }}</p>
                </div>
                <div v-if="network.assets.some(asset => !asset.native)" class="grid gap-3 sm:grid-cols-2">
                  <label>
                    <span class="input-label">{{ t('admin.settings.payment.cryptoDeposit.stableMin') }}</span>
                    <input v-model.trim="network.credit_min_amount" data-testid="crypto-min" class="input" inputmode="decimal" :placeholder="t('admin.settings.payment.cryptoDeposit.siteDefault')" />
                  </label>
                  <label>
                    <span class="input-label">{{ t('admin.settings.payment.cryptoDeposit.stableMax') }}</span>
                    <input v-model.trim="network.credit_max_amount" data-testid="crypto-max" class="input" inputmode="decimal" :placeholder="t('admin.settings.payment.cryptoDeposit.siteDefault')" />
                  </label>
                  <p class="text-xs text-ink-muted sm:col-span-2">{{ t('admin.settings.payment.cryptoDeposit.stableHint') }}</p>
                </div>
                <label v-if="network.chain !== 'solana'" class="flex items-center gap-2 text-sm text-ink dark:text-ink-muted">
                  <input v-model="network.provisional_credit" data-testid="crypto-instant" type="checkbox" />
                  {{ t('admin.settings.payment.cryptoDeposit.provisional') }}
                </label>
                <p v-if="network.provisional_credit" class="text-xs text-amber-700 dark:text-amber-300">{{ t('admin.settings.payment.cryptoDeposit.instantHint') }}</p>
              </section>
              <details class="rounded-lg border border-line" :data-testid="'crypto-advanced-' + network.chain">
                <summary class="cursor-pointer px-4 py-3 text-sm font-medium">
                  {{ t('admin.settings.payment.cryptoDeposit.advanced') }}
                  <span class="ml-2 text-xs font-normal text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.advancedHint') }}</span>
                </summary>
                <div class="space-y-4 border-t border-line p-4">
                  <div class="flex flex-wrap items-center gap-2">
                    <button type="button" class="btn btn-secondary btn-sm" data-testid="crypto-reset" @click="resetNetwork(network)">{{ t('admin.settings.payment.cryptoDeposit.resetRecommended') }}</button>
                    <span class="text-xs text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.resetHint') }}</span>
                  </div>
                  <section class="grid gap-4 md:grid-cols-2" :aria-label="t('admin.settings.payment.cryptoDeposit.connectionSection')">
                    <div class="space-y-2 md:col-span-2">
                      <div class="flex items-center justify-between gap-2">
                        <span class="input-label mb-0">{{ t('admin.settings.payment.cryptoDeposit.rpcBackups', { count: network.rpc_backup_count || 0 }) }}</span>
                        <button v-if="network.rpc_backup_count" type="button" class="btn btn-secondary btn-sm" @click="clearBackups(network)">
                          {{ t('admin.settings.payment.cryptoDeposit.clearBackups') }}
                        </button>
                      </div>
                      <div class="grid gap-2 sm:grid-cols-2">
                        <input v-for="(_, i) in network.rpc_backups" :key="i"
                          v-model.trim="network.rpc_backups![i]" type="password" autocomplete="new-password" class="input min-w-0"
                          :placeholder="t('admin.settings.payment.cryptoDeposit.backupSlot', { n: i + 1 })"
                          :aria-label="t('admin.settings.payment.cryptoDeposit.backupSlot', { n: i + 1 })"
                          @input="network.clear_rpc_backups = false" />
                      </div>
                      <p class="text-xs text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.backupHint') }}</p>
                      <label class="flex items-start gap-2 text-sm">
                        <input v-model="network.rpc_dual" type="checkbox" class="mt-1" :aria-label="t('admin.settings.payment.cryptoDeposit.dualRpc')" />
                        {{ t('admin.settings.payment.cryptoDeposit.dualRpc') }}
                      </label>
                    </div>
                    <div v-if="network.chain === 'plasma'">
                      <label class="input-label">{{ t('admin.settings.payment.cryptoDeposit.chainId') }}</label>
                      <input v-model.number="network.chain_id" type="number" min="1" class="input" />
                    </div>
                    <div>
                      <label class="input-label">{{ t('admin.settings.payment.cryptoDeposit.confirmations') }}</label>
                      <input v-model.number="network.confirmations" type="number" min="1" class="input" />
                    </div>
                  </section>
                  <section class="space-y-3">
                    <div class="mb-2 flex items-center justify-between gap-3">
                      <label class="input-label mb-0">{{ t('admin.settings.payment.cryptoDeposit.assets') }}</label>
                      <div class="flex flex-wrap gap-2">
                        <button v-if="nativeSymbol(network)" type="button" class="btn btn-secondary btn-sm" @click="addNative(network)">
                          {{ t('admin.settings.payment.cryptoDeposit.addNative', { asset: nativeSymbol(network) }) }}
                        </button>
                        <button type="button" class="btn btn-secondary btn-sm" @click="addAsset(network)">
                          {{ t('admin.settings.payment.cryptoDeposit.addAsset') }}
                        </button>
                      </div>
                    </div>
                    <div class="space-y-2">
                      <div v-for="(asset, index) in network.assets" :key="`${asset.symbol}-${index}`" class="grid gap-2 rounded-lg bg-surface-muted/40 p-3 dark:bg-surface-muted/20 sm:grid-cols-[0.7fr_1.8fr_0.6fr_auto] sm:items-end">
                        <div>
                          <label class="input-label">{{ t('admin.settings.payment.cryptoDeposit.symbol') }}</label>
                          <input v-model.trim="asset.symbol" class="input" />
                        </div>
                        <div>
                          <label class="input-label">{{ asset.native ? t('admin.settings.payment.cryptoDeposit.nativeAsset') : t('admin.settings.payment.cryptoDeposit.contract') }}</label>
                          <input v-if="!asset.native" v-model.trim="asset.contract" class="input font-mono text-xs" />
                          <span v-else class="block rounded-md border border-line px-3 py-2 text-sm text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.native') }}</span>
                        </div>
                        <div>
                          <label class="input-label">{{ t('admin.settings.payment.cryptoDeposit.decimals') }}</label>
                          <input v-model.number="asset.decimals" type="number" min="0" max="30" class="input" />
                        </div>
                        <div class="flex items-center gap-2">
                          <label class="flex items-center gap-1 whitespace-nowrap text-xs text-ink-muted">
                            <input v-model="asset.native" type="checkbox" @change="toggleNative(asset)" />
                            {{ t('admin.settings.payment.cryptoDeposit.native') }}
                          </label>
                          <button type="button" class="btn btn-ghost btn-sm text-danger" :aria-label="t('admin.settings.payment.cryptoDeposit.removeAsset')" @click="network.assets.splice(index, 1)">×</button>
                        </div>
                      </div>
                    </div>
                    <div v-if="network.rate_mode !== 'c2c'" class="grid gap-4 md:grid-cols-2">
                      <div>
                        <label class="input-label">{{ t('admin.settings.payment.cryptoDeposit.rateSource') }}</label>
                        <input v-model.trim="network.rate_source" class="input" />
                      </div>
                      <div>
                        <label class="input-label">{{ t('admin.settings.payment.cryptoDeposit.rateUpdatedAt') }}</label>
                        <input v-model.trim="network.rate_updated_at" class="input font-mono text-xs" placeholder="YYYY-MM-DDTHH:mm:ss+08:00" />
                        <p class="mt-1 text-xs text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.rateUpdatedAtHint') }}</p>
                      </div>
                    </div>
                  </section>
                  <section class="grid gap-4 border-t border-line pt-4 md:grid-cols-2" :aria-label="t('admin.settings.payment.cryptoDeposit.finalitySection')">
                    <p class="text-xs text-ink-muted md:col-span-2">
                      {{ t('admin.settings.payment.cryptoDeposit.freshnessDefaultsHint') }}
                    </p>
                    <div>
                      <label class="input-label">{{ t('admin.settings.payment.cryptoDeposit.rateMaxAge') }}</label>
                      <input v-model.number="network.rate_max_age_seconds" type="number" min="1" class="input" />
                    </div>
                    <div>
                      <label class="input-label">{{ t('admin.settings.payment.cryptoDeposit.maxHeadAge') }}</label>
                      <input v-model.number="network.max_head_age_seconds" type="number" min="1" class="input" />
                    </div>
                    <div>
                      <label class="input-label">{{ t('admin.settings.payment.cryptoDeposit.recheck') }}</label>
                      <input v-model.number="network.canonical_recheck_seconds" type="number" min="1" class="input" />
                    </div>
                  </section>
                </div>
              </details>
            </div>
          </details>
        </article>

        <section ref="sharedSection" tabindex="-1" class="scroll-mt-24 space-y-3 border-t border-line pt-4">
          <div>
            <h3 class="flex items-center gap-2 font-semibold text-ink-strong">
              <span class="rounded-md bg-brand-soft px-2 py-1 font-mono text-xs text-brand">V2</span>
              {{ t('admin.settings.payment.cryptoDeposit.sharedTitle') }}
            </h3>
            <p class="mt-1 text-xs leading-5 text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.sharedHint') }}</p>
          </div>
          <p v-if="!sharedNetworks.length" class="text-sm text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.sharedEmpty') }}</p>
          <article v-for="network in sharedNetworks" :key="network.chain" class="rounded-xl border border-line p-4" :data-testid="`crypto-shared-${network.chain}`">
            <label class="flex cursor-pointer items-center justify-between gap-3 text-sm font-medium text-ink-strong">
              {{ networkName(network.chain) }}
              <input v-model="network.shared_enabled" type="checkbox" class="h-4 w-4 accent-brand" autocomplete="off" :data-testid="`crypto-shared-enabled-${network.chain}`" @change="delete network.confirm_shared" />
            </label>
            <div v-if="network.shared_enabled" class="mt-3 grid gap-3 md:grid-cols-2">
              <p v-if="!config.enabled || !network.enabled" class="text-xs text-amber-700 dark:text-amber-300 md:col-span-2">
                {{ t('admin.settings.payment.cryptoDeposit.sharedInactive') }}
              </p>
              <label class="min-w-0 text-sm">{{ t('admin.settings.payment.cryptoDeposit.sharedAddress') }}
                <input v-model.trim="network.shared_address" :data-testid="`crypto-shared-address-${network.chain}`" class="input mt-1 font-mono text-xs" autocomplete="off" autocapitalize="off" spellcheck="false" maxlength="42" @input="network.confirm_shared = ''" />
              </label>
              <label v-if="sharedAddressChanged(network)" class="min-w-0 text-sm">{{ t('admin.settings.payment.cryptoDeposit.sharedConfirm') }}
                <input v-model.trim="network.confirm_shared" :data-testid="`crypto-shared-confirm-${network.chain}`" class="input mt-1 font-mono text-xs" autocomplete="off" autocapitalize="off" spellcheck="false" maxlength="42" />
              </label>
            </div>
          </article>
        </section>

        <p v-if="saveError" role="alert" class="text-sm text-danger">{{ saveError }}</p>
        <div class="flex flex-wrap items-end justify-end gap-3">
          <label class="text-xs text-ink-muted">
            {{ t('admin.settings.payment.cryptoDeposit.configCode') }}
            <input v-model.trim="configCode" data-testid="crypto-config-code" class="input mt-1 w-32" inputmode="numeric" maxlength="6" autocomplete="one-time-code" />
          </label>
          <button type="button" class="btn btn-primary" data-testid="crypto-config-save" :disabled="saving || !validConfigCode || !hasUnsavedChanges || !config.encryption_configured" @click="save">
            {{ saving ? t('admin.settings.saving') : t('admin.settings.payment.cryptoDeposit.save') }}
          </button>
        </div>
      </div>
      <section v-show="panel === 'sweep'" id="crypto-settings-sweep" data-testid="crypto-sweep-config">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h3 class="font-semibold text-ink-strong dark:text-white">{{ t('admin.settings.payment.cryptoDeposit.sweepTitle') }}</h3>
            <p class="mt-1 max-w-3xl text-xs text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.sweepHint') }}</p>
          </div>
          <Toggle v-model="sweepConfig.enabled" data-testid="crypto-sweep-enabled" :aria-label="t('admin.settings.payment.cryptoDeposit.sweepEnabled')" />
        </div>
        <div v-show="sweepConfig.enabled || hasSweepChanges" class="space-y-3">
          <label v-if="changingTreasury" class="flex gap-2 text-sm">
            <input v-model="treasuryAcknowledged" type="checkbox" data-testid="crypto-ack" autocomplete="off" />
            {{ t('admin.settings.payment.cryptoDeposit.ack') }}
          </label>
          <label class="block text-sm">
            {{ t('admin.settings.payment.cryptoDeposit.globalMin') }}
            <input v-model.trim="sweepConfig.global_min_usd" data-testid="crypto-global-min" class="input" autocomplete="off" inputmode="decimal" placeholder="1000" />
          </label>
          <p class="mt-3 rounded-lg border border-amber-300 bg-amber-50 px-3 py-2 text-xs text-amber-900 dark:border-amber-800 dark:bg-amber-950/30 dark:text-amber-200">
            {{ t('admin.settings.payment.cryptoDeposit.sweepZeroCapWarning') }}
          </p>
          <div class="mt-4 space-y-3">
            <article v-for="network in sweepConfig.networks" :key="network.chain" class="rounded-lg border border-line p-3 dark:border-line">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <div class="font-medium text-ink-strong dark:text-white">{{ networkName(network.chain) }}</div>
                <Toggle
                  v-model="network.enabled"
                  :data-testid="`crypto-sweep-toggle-${network.chain}`"
                  :disabled="!sweepConfig.enabled"
                  :aria-label="t('admin.settings.payment.cryptoDeposit.sweepNetworkEnabled', { network: networkName(network.chain) })"
                />
              </div>
              <div v-if="network.enabled" class="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                <div class="min-w-0 space-y-3 sm:col-span-2 lg:col-span-3">
                  <dl class="grid gap-3 rounded-md border border-line bg-surface-muted/30 p-3 text-xs sm:grid-cols-2">
                    <div>
                      <dt class="text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.sweepGas') }}</dt>
                      <dd class="mt-1 break-all font-mono">{{ gasAddress(network) || '—' }}</dd>
                    </div>
                    <div>
                      <dt class="text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.sweepApproved') }}</dt>
                      <dd :data-testid="`crypto-approved-${network.chain}`" class="mt-1 break-all font-mono">{{ network.approved_target || '—' }}</dd>
                    </div>
                  </dl>
                  <label class="block text-sm">
                    {{ t('admin.settings.payment.cryptoDeposit.sweepTarget', { network: networkName(network.chain) }) }}
                    <input v-model.trim="network.destination" :data-testid="`crypto-destination-${network.chain}`" class="input mt-1 font-mono text-sm" autocomplete="off" autocapitalize="off" spellcheck="false" maxlength="44" @input="network.confirm_destination = ''; treasuryAcknowledged = false; sweepTotpCode = ''; sweepError = ''" />
                  </label>
                  <p class="text-xs text-ink-muted">{{ t(network.chain === 'solana' ? 'admin.settings.payment.cryptoDeposit.sweepSolHint' : 'admin.settings.payment.cryptoDeposit.sweepEvmHint') }}</p>
                  <label v-if="destinationChanged(network) && network.destination" class="block text-sm">
                    {{ t('admin.settings.payment.cryptoDeposit.sweepConfirm') }}
                    <input v-model.trim="network.confirm_destination" :data-testid="`crypto-confirm-${network.chain}`" class="input mt-1 font-mono text-sm" autocomplete="off" autocapitalize="off" spellcheck="false" maxlength="44" />
                  </label>
                  <p v-if="!destinationValid(network)" class="text-xs text-amber-700 dark:text-amber-300">{{ t('admin.settings.payment.cryptoDeposit.sweepInvalid') }}</p>
                </div>
                <details class="rounded-lg border border-line sm:col-span-2 lg:col-span-3" data-testid="crypto-gas-advanced">
                  <summary class="cursor-pointer px-3 py-2 text-sm font-medium">
                    {{ t('admin.settings.payment.cryptoDeposit.gasAdvanced') }}
                    <span v-if="needsFeeLimits(network)" class="text-xs text-amber-700 dark:text-amber-300">{{ t('admin.settings.payment.cryptoDeposit.gasRequired') }}</span>
                  </summary>
                  <div class="grid gap-3 border-t border-line p-3 sm:grid-cols-2">
                    <template v-if="network.chain === 'solana'">
                      <label class="text-sm text-ink-strong dark:text-white">
                        {{ t('admin.settings.payment.cryptoDeposit.maxFeeLamports') }}
                        <input v-model.trim="network.max_fee_lamports" inputmode="numeric" class="input mt-1 font-mono text-xs" />
                      </label>
                      <label class="text-sm text-ink-strong dark:text-white">
                        {{ t('admin.settings.payment.cryptoDeposit.maxAccountRentLamports') }}
                        <input v-model.trim="network.max_account_rent_lamports" inputmode="numeric" class="input mt-1 font-mono text-xs" />
                      </label>
                      <label class="text-sm text-ink-strong dark:text-white">
                        {{ t('admin.settings.payment.cryptoDeposit.retainLamports') }}
                        <input v-model.trim="network.retain_lamports" inputmode="numeric" class="input mt-1 font-mono text-xs" />
                      </label>
                      <label class="text-sm text-ink-strong dark:text-white">
                        {{ t('admin.settings.payment.cryptoDeposit.dailyFeeLamports') }}
                        <input v-model.trim="network.daily_fee_lamports" inputmode="numeric" class="input mt-1 font-mono text-xs" />
                      </label>
                      <label class="text-sm text-ink-strong dark:text-white">
                        {{ t('admin.settings.payment.cryptoDeposit.dailyAccountRentLamports') }}
                        <input v-model.trim="network.daily_account_rent_lamports" inputmode="numeric" class="input mt-1 font-mono text-xs" />
                      </label>
                    </template>
                    <template v-else>
                      <label class="text-sm text-ink-strong dark:text-white">
                        {{ t('admin.settings.payment.cryptoDeposit.maxGasFeeWei') }}
                        <input v-model.trim="network.max_gas_fee_wei" inputmode="numeric" class="input mt-1 font-mono text-xs" />
                      </label>
                      <p class="text-xs leading-5 text-ink-muted sm:col-span-2">{{ t('admin.settings.payment.cryptoDeposit.hdGasHint') }}</p>
                      <label class="text-sm text-ink-strong dark:text-white">
                        {{ t('admin.settings.payment.cryptoDeposit.gasTopUpWei') }}
                        <input v-model.trim="network.gas_top_up_wei" data-testid="crypto-gas-topup" inputmode="numeric" class="input mt-1 font-mono text-xs" />
                      </label>
                      <label class="text-sm text-ink-strong dark:text-white">
                        {{ t('admin.settings.payment.cryptoDeposit.dailyGasTopUpCount') }}
                        <input v-model.number="network.daily_gas_top_up_count" type="number" min="0" class="input mt-1" />
                      </label>
                      <label class="text-sm text-ink-strong dark:text-white">
                        {{ t('admin.settings.payment.cryptoDeposit.dailyGasTopUpWei') }}
                        <input v-model.trim="network.daily_gas_top_up_wei" inputmode="numeric" class="input mt-1 font-mono text-xs" />
                      </label>
                    </template>
                    <button v-if="network.chain !== 'solana'" type="button" class="btn btn-secondary btn-sm" @click="network.gas_top_up_wei = gasDefaults[network.chain]">{{ t('admin.settings.payment.cryptoDeposit.restoreGas') }}</button>
                  </div>
                </details>
                <label class="text-sm text-ink-strong dark:text-white">
                  {{ t('admin.settings.payment.cryptoDeposit.dailySweepCount') }}
                  <input v-model.number="network.daily_sweep_count" type="number" min="0" class="input mt-1" />
                </label>
                <label class="text-sm text-ink-strong dark:text-white">
                  {{ t('admin.settings.payment.cryptoDeposit.dailySweepAmountCNY') }}
                  <input v-model.trim="network.daily_sweep_amount_cny" inputmode="decimal" class="input mt-1" />
                </label>
                <label v-if="network.chain !== 'solana'" class="text-sm text-ink-strong dark:text-white">
                  {{ t('admin.settings.payment.cryptoDeposit.forwarderMin') }}
                  <input v-model.trim="network.sweep_min_per_address" inputmode="decimal" placeholder="3" class="input mt-1" />
                  <span class="mt-1 block text-xs text-ink-muted">{{ t(network.chain === 'plasma' ? 'admin.settings.payment.cryptoDeposit.forwarderPlasma' : 'admin.settings.payment.cryptoDeposit.forwarderFee') }}</span>
                </label>
                <label v-else>
                  <span class="input-label">{{ t('admin.settings.payment.cryptoDeposit.solMin') }}</span>
                  <input v-model.trim="network.sweep_min_per_address" inputmode="decimal" class="input" data-testid="crypto-sol-min" />
                  <span class="text-xs text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.solMinHint') }}</span>
                </label>
                <p v-if="network.approved_at" class="text-xs text-ink-muted sm:col-span-2 lg:col-span-3">
                  {{ t('admin.settings.payment.cryptoDeposit.sweepLastApproved', { time: new Date(network.approved_at).toLocaleString() }) }}
                </p>
              </div>
            </article>
          </div>
          <div class="mt-4 grid gap-3 sm:grid-cols-[minmax(0,18rem)_auto] sm:items-end">
            <label class="text-sm text-ink-strong dark:text-white">
              {{ t('admin.settings.payment.cryptoDeposit.sweepTotp') }}
              <input v-model.trim="sweepTotpCode" data-testid="crypto-sweep-code" inputmode="numeric" autocomplete="one-time-code" maxlength="8" class="input mt-1" />
            </label>
            <button type="button" class="btn btn-primary btn-sm" :disabled="sweepSaving || !validSweepCode || !destinationsValid || !config.encryption_configured || !hasSweepChanges" data-testid="crypto-sweep-save" @click="saveSweep">
              {{ sweepSaving ? t('common.loading') : t('admin.settings.payment.cryptoDeposit.sweepSave') }}
            </button>
          </div>
        </div>
        <p v-if="sweepError" role="alert" class="mt-3 text-sm text-danger">{{ sweepError }}</p>
        <p v-else-if="sweepSaved && !hasSweepChanges" role="status" class="mt-3 text-xs text-emerald-700 dark:text-emerald-300">{{ sweepSaved }}</p>
      </section>
      <details v-show="panel === 'review'" id="crypto-settings-review" :open="panel === 'review'" class="rounded-lg border border-line" data-testid="crypto-operations">
        <summary class="cursor-pointer px-4 py-3 text-sm font-medium">
          {{ t('admin.settings.payment.cryptoDeposit.reviewTitle') }}
          <span v-if="reviewCount" class="ml-2 text-amber-700 dark:text-amber-300">{{ t('admin.settings.payment.cryptoDeposit.reviewCount', { count: reviewCount }) }}</span>
          <span v-if="recoveryError" class="ml-2 text-danger">{{ recoveryError }}</span>
        </summary>
        <section class="rounded-xl border border-line p-4 dark:border-line" data-testid="crypto-sweep-review">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h3 class="font-semibold text-ink-strong dark:text-white">{{ t('admin.settings.payment.cryptoDeposit.sweepJobsTitle') }}</h3>
              <p class="mt-1 text-xs text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.sweepJobsHint') }}</p>
            </div>
            <button type="button" class="btn btn-secondary btn-sm" :disabled="sweepJobsLoading" @click="loadSweepJobs">
              {{ t('admin.settings.payment.cryptoDeposit.refreshSweepJobs') }}
            </button>
          </div>
          <p v-if="recoveryError" role="alert" class="mt-2 text-sm text-danger">{{ recoveryError }}</p>
          <label class="mt-3 block text-xs text-ink-muted">
            {{ t('admin.settings.payment.cryptoDeposit.recoveryCode') }}
            <input v-model.trim="recoveryCode" data-testid="crypto-recovery-code" class="input mt-1 w-32" inputmode="numeric" autocomplete="one-time-code" maxlength="6" />
          </label>
          <article v-for="item in recoveryItems" :key="[item.kind,item.chain,item.address,item.reason].join(':')" class="mt-3 rounded-lg border border-line p-3 text-xs">
            <p>{{ networkName(item.chain) }} · {{ t('admin.settings.payment.cryptoDeposit.recoveryKinds.' + item.kind) }} · {{ item.count }} · {{ new Date(item.updated_at).toLocaleString() }}</p>
            <p class="break-all">{{ item.address }} {{ item.reason }} <span v-if="item.from">{{ item.from }} – {{ item.through }}</span></p>
            <button v-if="item.kind === 'scan' || item.kind === 'replay'" type="button" class="btn btn-secondary btn-sm mt-2" :disabled="!recoveryReady" @click="recover({ kind: item.kind, chain: item.chain, address: item.address })">
              {{ t('admin.settings.payment.cryptoDeposit.resumeScan') }}
            </button>
          </article>
          <div v-if="sweepJobsLoading" class="mt-3 text-sm text-ink-muted">{{ t('common.loading') }}</div>
          <p v-else-if="sweepJobs.length === 0" class="mt-3 text-sm text-ink-muted">{{ t('admin.settings.payment.cryptoDeposit.noSweepReview') }}</p>
          <div v-else class="mt-3 space-y-2">
            <article v-for="job in sweepJobs" :key="job.id" class="rounded-lg border border-line bg-surface-muted/20 p-3 text-xs dark:border-line">
              <div class="flex flex-wrap justify-between gap-2 font-medium text-ink-strong dark:text-white">
                <span>#{{ job.id }} · {{ networkName(job.chain) }} · {{ job.asset }} {{ job.amount }}</span>
                <span>{{ job.status }}</span>
              </div>
              <p class="mt-1 break-all text-ink-muted">{{ job.source_address }} → {{ job.destination_address }}</p>
              <p class="mt-1 break-all text-danger">{{ job.review_reason || job.last_error || '—' }}</p>
              <p v-if="job.gas_tx_hash || job.sweep_tx_hash" class="mt-1 break-all font-mono text-ink-muted">
                {{ job.sweep_tx_hash || job.gas_tx_hash }}
              </p>
              <button v-if="job.status === 'review' && (job.gas_tx_hash || job.sweep_tx_hash)" type="button" class="btn btn-secondary btn-sm mt-2" :disabled="!recoveryReady" @click="recover({ kind: 'sweep', id: job.id, chain: job.chain })">
                {{ t('admin.settings.payment.cryptoDeposit.verifyOriginal') }}
              </button>
            </article>
          </div>
        </section>
      </details>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  adminPaymentAPI,
  type CryptoDepositAdminConfig,
  type CryptoWalletAdminStatus,
  type CryptoDepositAdminNetwork,
  type CryptoDepositAdminAsset,
  type CryptoSweepAdminConfig,
  type CryptoSweepAdminJob,
  type CryptoSweepAdminNetwork,
} from '@/api/admin/payment'
import Toggle from '@/components/common/Toggle.vue'
import Icon from '@/components/icons/Icon.vue'
import CryptoAddressModes from './CryptoAddressModes.vue'

type EditableCryptoDepositAdminNetwork = Omit<CryptoDepositAdminNetwork, 'addresses' | 'assets'> & {
  addresses: string[]
  assets: CryptoDepositAdminAsset[]
}
type EditableCryptoDepositAdminConfig = Omit<CryptoDepositAdminConfig, 'networks'> & {
  networks: EditableCryptoDepositAdminNetwork[]
}

type EditableCryptoSweepConfig = Omit<CryptoSweepAdminConfig, 'networks'> & {
  networks: CryptoSweepAdminNetwork[]
}

const networkFreshnessDefaults = {
  rate_max_age_seconds: 3600,
  max_head_age_seconds: 180,
  canonical_recheck_seconds: 600,
}

const { t } = useI18n()
const loading = ref(true)
const saving = ref(false)
const loadError = ref<{ reason?: string; message?: string }>()
const saveError = ref('')
const saved = ref('')
const config = ref<EditableCryptoDepositAdminConfig>({ enabled: false, encryption_configured: false, networks: [] })
const wallet = ref<CryptoWalletAdminStatus>({ configured: false, deposit_configured: false, hot_configured: false, hot_evm_address: '', hot_solana_address: '', gas_configured: false, sweep_ready: false, derivation: '' })
const depositMnemonic = ref('')
const hotMnemonic = ref('')
const configCode = ref('')
const validConfigCode = computed(() => /^\d{6}$/.test(configCode.value))
const totpCode = ref('')
const walletSaving = ref(false)
const walletError = ref('')
const expandedNetworks = ref<Record<string, boolean>>({})
const savedSnapshot = ref('')
const hasUnsavedChanges = computed(() => !loading.value && !loadError.value && savedSnapshot.value !== JSON.stringify(config.value))
const sweepConfig = ref<EditableCryptoSweepConfig>({ enabled: false, networks: [] })
const savedSweepSnapshot = ref('')
const hasSweepChanges = computed(() => savedSweepSnapshot.value !== JSON.stringify(sweepConfig.value))
const sweepTotpCode = ref('')
const sweepSaving = ref(false)
const sweepError = ref('')
const sweepSaved = ref('')
const sweepJobs = ref<CryptoSweepAdminJob[]>([])
const sweepJobsLoading = ref(false)
const recoveryItems = ref<import('@/api/admin/payment').CryptoRecoveryItem[]>([])
const recoveryCode = ref('')
const recoveryError = ref('')
const recoveryBusy = ref(false)
const recoveryReady = computed(() => /^\d{6}$/.test(recoveryCode.value) && !recoveryBusy.value && !sweepJobsLoading.value)
async function recover(target: Parameters<typeof adminPaymentAPI.resumeCryptoRecovery>[0]) {
  if (!recoveryReady.value) return
  recoveryBusy.value = true
  recoveryError.value = ''
  try {
    await adminPaymentAPI.resumeCryptoRecovery(target, recoveryCode.value)
    await loadSweepJobs()
  } catch (error) {
    recoveryError.value = errorMessage(error, 'recovery')
  } finally {
    recoveryBusy.value = false
    recoveryCode.value = ''
  }
}
const enabledNetworkCount = computed(() => config.value.networks.filter((network) => network.enabled).length)
const canInitializeWallet = computed(() => depositMnemonic.value.trim() && hotMnemonic.value.trim() && totpCode.value.trim())

function networkName(chain: string): string {
  return t(`admin.settings.payment.cryptoDeposit.networks.${chain}`)
}

function clearRpc(network: CryptoDepositAdminNetwork): void {
  network.rpc_url = ''
  network.rpc_url_configured = false
  network.clear_rpc_url = true
  clearBackups(network)
}

function clearBackups(network: CryptoDepositAdminNetwork): void {
  network.rpc_backups = ['', '']
  network.rpc_backup_count = 0
  network.clear_rpc_backups = true
  network.rpc_dual = false
}

const gasDefaults: Record<string, string> = {
  bsc: '2000000000000000', ethereum: '8000000000000000', polygon: '500000000000000000', plasma: '5000000000000000',
}
const confirmations: Record<string, number> = { bsc: 3, ethereum: 64, polygon: 5, plasma: 5, solana: 1 }
const nativeAssets: Record<string, string> = { bsc: 'BNB', ethereum: 'ETH', solana: 'SOL' }
const validSweepCode = computed(() => /^\d{6}$/.test(sweepTotpCode.value))
const reviewCount = computed(() => recoveryItems.value.length + sweepJobs.value.filter(job => job.status === 'review').length)
const panel = ref<'wallet' | 'network' | 'sweep' | 'review'>('wallet')
const walletSection = ref<HTMLElement | null>(null)
const sharedSection = ref<HTMLElement | null>(null)
const evmChains = ['bsc', 'ethereum', 'polygon', 'plasma'] as const
const sharedNetworks = computed(() => config.value.networks.filter(network => evmChains.some(chain => chain === network.chain)))
const savedSharedAddresses = ref<Record<string, string>>({})

function sharedAddressChanged(network: CryptoDepositAdminNetwork) {
  const savedAddress = savedSharedAddresses.value[network.chain]
  return !savedAddress || savedAddress.toLowerCase() !== network.shared_address?.toLowerCase()
}

function focusSection(section: HTMLElement | null) {
  section?.focus({ preventScroll: true })
  section?.scrollIntoView?.({ block: 'start' })
}

async function openShared() {
  panel.value = 'network'
  await nextTick()
  focusSection(sharedSection.value)
}

const panels = computed(() => {
  const label = (key: string) => t('admin.settings.payment.cryptoDeposit.' + key)
  return [
    { key: 'wallet', icon: 'wallet', summary: label(wallet.value.configured ? 'walletReady' : 'walletMissing'), attention: false },
    { key: 'network', icon: 'server', summary: hasUnsavedChanges.value ? label('unsaved') : config.value.enabled
      ? t('admin.settings.payment.cryptoDeposit.networkSummary', { enabled: enabledNetworkCount.value, total: config.value.networks.length })
      : label('disabled'), attention: hasUnsavedChanges.value },
    { key: 'sweep', icon: 'database', summary: label(hasSweepChanges.value ? 'unsaved' : sweepConfig.value.enabled ? 'enabled' : 'disabled'), attention: hasSweepChanges.value },
    { key: 'review', icon: 'clipboard', summary: recoveryError.value ? label('loadFailed')
      : t('admin.settings.payment.cryptoDeposit.reviewCount', { count: reviewCount.value }), attention: !!recoveryError.value || reviewCount.value > 0 },
  ] as const
})

function gasAddress(network: CryptoSweepAdminNetwork) {
  return network.chain === 'solana' ? wallet.value.hot_solana_address : wallet.value.hot_evm_address
}

function destinationChanged(network: CryptoSweepAdminNetwork) {
  const target = network.destination || ''
  const approved = network.approved_target || ''
  return network.chain === 'solana' ? target !== approved : target.toLowerCase() !== approved.toLowerCase()
}

function destinationValid(network: CryptoSweepAdminNetwork) {
  const target = network.destination || ''
  if (!target) return false
  if (!destinationChanged(network)) return true
  if (network.chain === 'solana') {
    return /^[1-9A-HJ-NP-Za-km-z]{32,44}$/.test(target) && target !== gasAddress(network) && target === network.confirm_destination
  }
  return /^0x[0-9a-fA-F]{40}$/.test(target) && !/^0x0+$/.test(target)
    && target.toLowerCase() !== gasAddress(network)?.toLowerCase()
    && target.toLowerCase() !== wallet.value.operator_evm_address?.toLowerCase()
    && target === network.confirm_destination
}

const treasuryAcknowledged = ref(false)
const changingTreasury = computed(() => sweepConfig.value.enabled && sweepConfig.value.networks.some(n => n.enabled && destinationChanged(n)))
const destinationsValid = computed(() => !sweepConfig.value.enabled
  || ((!changingTreasury.value || treasuryAcknowledged.value) && sweepConfig.value.networks.every((network) => !network.enabled || destinationValid(network))))

function needsFeeLimits(network: CryptoSweepAdminNetwork) {
  return network.chain === 'solana'
    ? !network.max_fee_lamports || !network.max_account_rent_lamports || !network.daily_fee_lamports || !network.daily_account_rent_lamports
    : !network.max_gas_fee_wei || !network.gas_top_up_wei || !network.daily_gas_top_up_count || !network.daily_gas_top_up_wei
}

function nativeSymbol(network: EditableCryptoDepositAdminNetwork) {
  return network.assets.some(asset => asset.native) ? '' : nativeAssets[network.chain]
}

function addNative(network: EditableCryptoDepositAdminNetwork) {
  const symbol = nativeSymbol(network)
  if (symbol) network.assets.push({ symbol, decimals: symbol === 'SOL' ? 9 : 18, contract: '', native: true, rate_cny: '' })
}

function resetNetwork(network: EditableCryptoDepositAdminNetwork) {
  Object.assign(network, networkFreshnessDefaults, {
    canonical_recheck_seconds: 60,
    confirmations: confirmations[network.chain],
    credit_min_amount: '0.001',
    credit_max_amount: '10000',
  })
}

function addAsset(network: EditableCryptoDepositAdminNetwork): void {
  network.assets.push({ symbol: '', contract: '', decimals: 18, native: false, rate_cny: '' })
}

function touchRateUpdatedAt(network: EditableCryptoDepositAdminNetwork): void {
  if (!network.rate_source?.trim()) network.rate_source = 'manual'
  network.rate_updated_at = new Date().toISOString()
}

function toggleNative(asset: CryptoDepositAdminAsset): void {
  if (asset.native) asset.contract = ''
  asset.rate_cny = ''
}

function syncExpanded(chain: string, event: Event): void {
  const details = event.currentTarget
  if (details instanceof HTMLDetailsElement) expandedNetworks.value[chain] = details.open
}

function setAllNetworksExpanded(expanded: boolean): void {
  expandedNetworks.value = Object.fromEntries(config.value.networks.map((network) => [network.chain, expanded]))
}

function setLoadedConfig(response: CryptoDepositAdminConfig | null | undefined): void {
  const sourceNetworks = Array.isArray(response?.networks) ? response.networks : []
  let appliedFreshnessDefaults = false
  const networks = sourceNetworks
    .filter((network): network is CryptoDepositAdminNetwork => network !== null && typeof network === 'object')
    .map((network) => {
      const addresses = Array.isArray(network.addresses)
        ? network.addresses.filter((address): address is string => typeof address === 'string')
        : []
      const assets = Array.isArray(network.assets)
        ? network.assets.filter((asset): asset is CryptoDepositAdminAsset => asset !== null && typeof asset === 'object')
        : []
      const rateMaxAgeSeconds = network.rate_max_age_seconds > 0
        ? network.rate_max_age_seconds
        : networkFreshnessDefaults.rate_max_age_seconds
      const maxHeadAgeSeconds = network.max_head_age_seconds > 0
        ? network.max_head_age_seconds
        : networkFreshnessDefaults.max_head_age_seconds
      const canonicalRecheckSeconds = network.canonical_recheck_seconds > 0
        ? network.canonical_recheck_seconds
        : networkFreshnessDefaults.canonical_recheck_seconds
      const needsManualTime = network.rate_mode !== 'c2c' && !network.enabled && !network.rate_updated_at?.trim()
      const rateUpdatedAt = needsManualTime ? new Date().toISOString() : network.rate_updated_at?.trim() || ''
      appliedFreshnessDefaults ||= !(network.rate_max_age_seconds > 0)
        || !(network.max_head_age_seconds > 0)
        || !(network.canonical_recheck_seconds > 0)
        || needsManualTime
      return {
        ...network,
        rpc_url: '',
        rpc_backups: ['', ''],
        rate_mode: network.rate_mode ?? 'manual',
        addresses: addresses.flatMap(address => address.split(/[\s,]+/)).filter(Boolean),
        assets: assets.map((asset) => ({ ...asset })),
        rate_updated_at: rateUpdatedAt,
        rate_max_age_seconds: rateMaxAgeSeconds,
        max_head_age_seconds: maxHeadAgeSeconds,
        canonical_recheck_seconds: canonicalRecheckSeconds,
      }
    })

  config.value = {
    enabled: Boolean(response?.enabled),
    encryption_configured: Boolean(response?.encryption_configured),
    networks,
  }
  savedSharedAddresses.value = Object.fromEntries(sharedNetworks.value
    .filter(network => network.shared_enabled)
    .map(network => [network.chain, network.shared_address || '']))
  expandedNetworks.value = Object.fromEntries(config.value.networks.map((network) => [network.chain, network.enabled]))
  savedSnapshot.value = appliedFreshnessDefaults ? '' : JSON.stringify(config.value)
}

function defaultCryptoSweepNetworks(): CryptoSweepAdminNetwork[] {
  return ([...evmChains, 'solana'] as const).map((chain) => ({
    chain,
    enabled: false,
    approved_target: '',
    destination: '',
    confirm_destination: '',
    sweep_min_per_address: chain === 'solana' ? '1' : '3',
    max_gas_fee_wei: '',
    gas_top_up_wei: gasDefaults[chain] ?? '',
    daily_gas_top_up_count: 0,
    daily_gas_top_up_wei: '',
    max_fee_lamports: '',
    max_account_rent_lamports: '',
    retain_lamports: '',
    daily_fee_lamports: '',
    daily_account_rent_lamports: '',
    daily_sweep_count: 0,
    daily_sweep_amount_cny: '',
  }))
}

function setLoadedSweepConfig(response: CryptoSweepAdminConfig | null | undefined): void {
  const serverNetworks = Array.isArray(response?.networks) ? response.networks : []
  const networks = defaultCryptoSweepNetworks().map((template) => {
    const saved = serverNetworks.find((network) => network?.chain === template.chain)
    if (!saved) return template
    return {
      ...template,
      ...saved,
      destination: saved.approved_target || '',
      confirm_destination: '',
      sweep_min_per_address: saved.chain === 'solana' ? saved.sweep_min_per_address : saved.sweep_min_per_address || '3',
    }
  })
  sweepConfig.value = { enabled: Boolean(response?.enabled), global_min_usd: response?.global_min_usd || '1000', networks }
  treasuryAcknowledged.value = false
  savedSweepSnapshot.value = JSON.stringify(sweepConfig.value)
}

async function load(): Promise<void> {
  loading.value = true
  loadError.value = undefined
  try {
    // All wallet endpoints share the same allowlist. Stop at the first denial.
    const response = await adminPaymentAPI.getCryptoDepositConfig()
    const [walletResponse, sweepResponse] = await Promise.all([
      adminPaymentAPI.getCryptoWalletStatus(),
      adminPaymentAPI.getCryptoSweepConfig(),
    ])
    setLoadedConfig(response.data)
    wallet.value = walletResponse.data
    setLoadedSweepConfig(sweepResponse.data)
    await loadSweepJobs()
  } catch (error) {
    loadError.value = errorDetail(error)
  } finally {
    loading.value = false
  }
}

async function loadSweepJobs(): Promise<void> {
  sweepJobsLoading.value = true
  try {
    recoveryError.value = ''
    const [response, recovery] = await Promise.all([
      adminPaymentAPI.getCryptoSweepJobs({ limit: 50 }),
      adminPaymentAPI.getCryptoRecovery(),
    ])
    recoveryItems.value = recovery.data || []
    sweepJobs.value = Array.isArray(response.data) ? response.data : []
  } catch (error) {
    recoveryError.value = errorMessage(error, 'recovery')
  } finally {
    sweepJobsLoading.value = false
  }
}

async function initializeWallet(): Promise<void> {
  walletSaving.value = true
  walletError.value = ''
  try {
    const response = await adminPaymentAPI.initializeCryptoWallet({
      deposit_mnemonic: depositMnemonic.value.trim(),
      hot_mnemonic: hotMnemonic.value.trim(),
      totp_code: totpCode.value.trim(),
    })
    wallet.value = response.data
    depositMnemonic.value = ''
    hotMnemonic.value = ''
    totpCode.value = ''
  } catch (error) {
    walletError.value = errorMessage(error)
  } finally {
    walletSaving.value = false
  }
}

function errorDetail(error: unknown) {
  type Detail = { reason?: string; message?: string }
  const value = error as (Detail & { response?: { data?: Detail } }) | null
  return {
    reason: value?.response?.data?.reason ?? value?.reason,
    message: value?.response?.data?.message || value?.message,
  }
}

function errorMessage(error: unknown, operation: 'load' | 'save' | 'recovery' = 'save'): string {
  const { reason, message } = errorDetail(error)
  switch (reason) {
    case 'WALLET_ADMIN_ALLOWLIST_UNSET':
      return t('admin.settings.payment.cryptoDeposit.adminListMissing')
    case 'WALLET_ADMIN_ALLOWLIST_INVALID':
      return t('admin.settings.payment.cryptoDeposit.adminListInvalid')
    case 'WALLET_ADMIN_NOT_ALLOWED':
      return t('admin.settings.payment.cryptoDeposit.adminNotAllowed')
    case 'WALLET_ADMIN_SESSION_REQUIRED':
      return t('admin.settings.payment.cryptoDeposit.adminLoginRequired')
  }
  if (!reason && message === 'Wallet administrator session required') {
    return t('admin.settings.payment.cryptoDeposit.adminAccessRequired')
  }
  if (operation === 'recovery') return t('admin.settings.payment.cryptoDeposit.recoveryFailed')
  return message || (operation === 'load'
    ? t('admin.settings.payment.cryptoDeposit.loadRetry')
    : t('admin.settings.payment.cryptoDeposit.saveFailed'))
}

async function save(): Promise<void> {
  if (!validConfigCode.value || saving.value) return
  saveError.value = ''
  saved.value = ''
  saving.value = true
  try {
    const payload = {
      enabled: config.value.enabled,
      encryption_configured: config.value.encryption_configured,
      networks: config.value.networks.map((network) => {
        const min = network.credit_min_amount
        const max = network.credit_max_amount
        if (network.shared_enabled && sharedAddressChanged(network) &&
          (!network.shared_address || network.confirm_shared !== network.shared_address)) {
          throw new Error(networkName(network.chain) + ': ' + t('admin.settings.payment.cryptoDeposit.sharedMismatch'))
        }
        if ((min || max) && (!(Number(min) > 0) || !(Number(max) >= Number(min)))) {
          expandedNetworks.value[network.chain] = true
          throw new Error(networkName(network.chain) + ': ' + t('admin.settings.payment.cryptoDeposit.stableInvalid'))
        }
        if (network.enabled && !network.assets.length) {
          expandedNetworks.value[network.chain] = true
          throw new Error(networkName(network.chain) + ': ' + t('admin.settings.payment.cryptoDeposit.requiredAsset'))
        }
        const backups = network.rpc_backups?.map(url => url.trim()).filter(Boolean) ?? []
        if (network.rpc_dual && !backups.length && !network.rpc_backup_count) {
          throw new Error(t('admin.settings.payment.cryptoDeposit.needBackup'))
        }
        return {
          ...network,
          rpc_url: network.rpc_url || '',
          rpc_backups: backups,
          rpc_backup_count: undefined,
          ...(network.rate_mode === 'c2c' ? {
            rate_source: '',
            rate_updated_at: '',
            assets: network.assets.map(asset => ({ ...asset, rate_cny: '' })),
          } : {}),
        }
      }),
    }
    const response = await adminPaymentAPI.updateCryptoDepositConfig(payload, configCode.value)
    setLoadedConfig(response.data)
    saved.value = t('admin.settings.payment.cryptoDeposit.saved')
  } catch (error) {
    saveError.value = errorMessage(error)
  } finally {
    configCode.value = ''
    saving.value = false
  }
}

async function saveSweep(): Promise<void> {
  if (!validSweepCode.value || !destinationsValid.value || !hasSweepChanges.value || sweepSaving.value) return
  sweepError.value = ''
  sweepSaved.value = ''
  sweepSaving.value = true
  try {
    const payload: CryptoSweepAdminConfig = {
      enabled: sweepConfig.value.enabled,
      global_min_usd: sweepConfig.value.global_min_usd,
      networks: sweepConfig.value.networks.map((network) => {
        const enabled = sweepConfig.value.enabled && network.enabled
        return {
          ...network,
          enabled,
          destination: enabled ? network.destination : undefined,
          confirm_destination: enabled && destinationChanged(network) ? network.confirm_destination : undefined,
        }
      }),
    }
    const response = await adminPaymentAPI.updateCryptoSweepConfig(payload, sweepTotpCode.value.trim(), treasuryAcknowledged.value)
    setLoadedSweepConfig(response.data)
    wallet.value.sweep_ready = sweepConfig.value.enabled && sweepConfig.value.networks.some((network) => network.enabled)
    sweepSaved.value = t('admin.settings.payment.cryptoDeposit.sweepSaved')
    await loadSweepJobs()
  } catch (error) {
    sweepError.value = errorMessage(error)
  } finally {
    sweepTotpCode.value = ''
    sweepSaving.value = false
  }
}

onMounted(() => { void load() })
</script>
