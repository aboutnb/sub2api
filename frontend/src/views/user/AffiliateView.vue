<template>
  <AppLayout>
    <div class="affiliate-workspace mx-auto min-w-0 max-w-7xl space-y-6">
      <div v-if="loading" class="flex justify-center py-12">
        <div
          class="h-8 w-8 animate-spin rounded-full border-2 border-primary-500 border-t-transparent"
        ></div>
      </div>

      <template v-else-if="detail">
        <div class="affiliate-metrics grid grid-cols-2 gap-x-6 gap-y-5 border-b border-line pb-5 lg:grid-cols-4">
          <div class="min-w-0">
            <p class="flex items-center gap-1.5 text-sm text-ink-muted dark:text-ink-muted">
              <Icon name="dollar" size="sm" class="text-primary-500" />
              {{ t('affiliate.stats.rebateRate') }}
            </p>
            <p class="mt-2 text-2xl font-semibold text-primary-600 dark:text-primary-400">
              {{ formattedRebateRate }}<span class="ml-0.5 text-base font-medium">%</span>
            </p>
            <p class="mt-1 text-xs text-ink-muted dark:text-ink-muted">
              {{ t('affiliate.stats.rebateRateHint') }}
            </p>
          </div>
          <div class="min-w-0">
            <p class="text-sm text-ink-muted dark:text-ink-muted">{{ t('affiliate.stats.invitedUsers') }}</p>
            <p class="mt-2 text-2xl font-semibold text-ink-strong dark:text-white">
              {{ formatCount(detail.aff_count) }}
            </p>
          </div>
          <div class="min-w-0">
            <p class="text-sm text-ink-muted dark:text-ink-muted">{{ t('affiliate.stats.availableQuota') }}</p>
            <p class="mt-2 text-2xl font-semibold text-emerald-600 dark:text-emerald-400">
              {{ formatCurrency(detail.aff_quota) }}
            </p>
          </div>
          <div class="min-w-0">
            <p class="text-sm text-ink-muted dark:text-ink-muted">{{ t('affiliate.stats.totalQuota') }}</p>
            <p class="mt-2 text-2xl font-semibold text-ink-strong dark:text-white">
              {{ formatCurrency(detail.aff_history_quota) }}
            </p>
            <p v-if="detail.aff_frozen_quota > 0" class="mt-1 text-xs text-amber-600 dark:text-amber-400">
              {{ t('affiliate.stats.frozenQuota') }}: {{ formatCurrency(detail.aff_frozen_quota) }}
            </p>
          </div>
        </div>

        <section class="min-w-0">
          <h3 class="text-base font-semibold text-ink-strong dark:text-white">{{ t('affiliate.title') }}</h3>
          <p class="mt-1 text-sm text-ink-muted dark:text-ink-muted">{{ t('affiliate.description') }}</p>

          <div class="mt-5 grid min-w-0 gap-6 xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
          <div class="min-w-0 space-y-5">
            <div class="space-y-2">
              <p class="text-sm font-medium text-ink dark:text-ink-muted">{{ t('affiliate.yourCode') }}</p>
              <div class="flex items-center gap-3 border-b border-line py-2">
                <code class="min-w-0 break-all text-sm font-semibold text-ink-strong dark:text-white sm:flex-1 sm:truncate">{{ detail.aff_code }}</code>
                <button class="btn btn-ghost btn-sm ml-auto shrink-0" @click="copyCode">
                  <Icon name="copy" size="sm" />
                  <span>{{ t('affiliate.copyCode') }}</span>
                </button>
              </div>
            </div>

            <div class="space-y-2">
              <p class="text-sm font-medium text-ink dark:text-ink-muted">{{ t('affiliate.inviteLink') }}</p>
              <div class="flex items-center gap-3 border-b border-line py-2">
                <code class="min-w-0 break-all text-sm text-ink dark:text-ink-muted sm:flex-1 sm:truncate">{{ inviteLink }}</code>
                <button class="btn btn-ghost btn-sm ml-auto shrink-0" @click="copyInviteLink">
                  <Icon name="copy" size="sm" />
                  <span>{{ t('affiliate.copyLink') }}</span>
                </button>
              </div>
            </div>
          </div>

          <div class="min-w-0 border-t border-line pt-4 xl:border-l xl:border-t-0 xl:pl-6 xl:pt-0">
            <p class="text-sm font-medium text-primary-800 dark:text-primary-200">{{ t('affiliate.tips.title') }}</p>
            <ul class="mt-2 space-y-1 text-sm text-primary-700 dark:text-primary-300">
              <li>1. {{ t('affiliate.tips.line1') }}</li>
              <li>2. {{ t('affiliate.tips.line2', { rate: `${formattedRebateRate}%` }) }}</li>
              <li>3. {{ t('affiliate.tips.line3') }}</li>
              <li v-if="detail.aff_frozen_quota > 0">4. {{ t('affiliate.tips.line4') }}</li>
            </ul>
          </div>
          </div>
        </section>

        <section class="min-w-0 border-y border-line py-5">
          <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <h3 class="text-base font-semibold text-ink-strong dark:text-white">{{ t('affiliate.transfer.title') }}</h3>
              <p class="mt-1 text-sm text-ink-muted dark:text-ink-muted">{{ t('affiliate.transfer.description') }}</p>
            </div>
            <button
              class="btn btn-primary"
              :disabled="transferring || detail.aff_quota <= 0"
              @click="transferQuota"
            >
              <Icon v-if="transferring" name="refresh" size="sm" class="animate-spin" />
              <Icon v-else name="dollar" size="sm" />
              <span>{{ transferring ? t('affiliate.transfer.transferring') : t('affiliate.transfer.button') }}</span>
            </button>
          </div>
          <p v-if="detail.aff_quota <= 0" class="mt-3 text-sm text-amber-600 dark:text-amber-400">
            {{ t('affiliate.transfer.empty') }}
          </p>
        </section>

        <section class="min-w-0">
          <h3 class="text-base font-semibold text-ink-strong dark:text-white">{{ t('affiliate.invitees.title') }}</h3>
          <div v-if="detail.invitees.length === 0" class="py-8 text-center text-sm text-ink-muted">
            {{ t('affiliate.invitees.empty') }}
          </div>
          <template v-else>
          <ul class="mt-4 divide-y divide-line md:hidden">
            <li v-for="item in detail.invitees" :key="item.user_id" class="min-w-0 space-y-2 py-4">
              <p class="break-all text-sm font-medium text-ink-strong">{{ item.email || '-' }}</p>
              <p class="break-words text-xs text-ink-muted">{{ item.username || '-' }}</p>
              <div class="flex flex-wrap items-baseline justify-between gap-2 text-xs">
                <time :datetime="item.created_at" class="text-ink-muted">{{ formatDateTime(item.created_at) || '-' }}</time>
                <span class="tabular-nums text-emerald-600 dark:text-emerald-400">{{ t('affiliate.invitees.columns.rebate') }} {{ formatCurrency(item.total_rebate) }}</span>
              </div>
            </li>
          </ul>
          <div class="mt-4 hidden overflow-x-auto focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary-500 md:block" role="region" tabindex="0" :aria-label="t('affiliate.invitees.title')">
            <table class="w-full min-w-[560px] text-left text-sm">
              <thead>
                <tr class="border-b border-line text-ink-muted dark:border-line dark:text-ink-muted">
                  <th class="px-3 py-2 font-medium">{{ t('affiliate.invitees.columns.email') }}</th>
                  <th class="px-3 py-2 font-medium">{{ t('affiliate.invitees.columns.username') }}</th>
                  <th class="px-3 py-2 font-medium text-right">{{ t('affiliate.invitees.columns.rebate') }}</th>
                  <th class="px-3 py-2 font-medium">{{ t('affiliate.invitees.columns.joinedAt') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="item in detail.invitees"
                  :key="item.user_id"
                  class="border-b border-line last:border-b-0 dark:border-line"
                >
                  <td class="px-3 py-3 text-ink-strong dark:text-white">{{ item.email || '-' }}</td>
                  <td class="px-3 py-3 text-ink dark:text-ink-muted">{{ item.username || '-' }}</td>
                  <td class="px-3 py-3 text-right font-medium text-emerald-600 dark:text-emerald-400">{{ formatCurrency(item.total_rebate) }}</td>
                  <td class="px-3 py-3 text-ink dark:text-ink-muted">{{ formatDateTime(item.created_at) || '-' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          </template>
        </section>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import userAPI from '@/api/user'
import type { UserAffiliateDetail } from '@/types'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useClipboard } from '@/composables/useClipboard'
import { formatPlatformBalance as formatCurrency, formatDateTime } from '@/utils/format'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { copyToClipboard } = useClipboard()

const loading = ref(true)
const transferring = ref(false)
const detail = ref<UserAffiliateDetail | null>(null)

const inviteLink = computed(() => {
  if (!detail.value) return ''
  if (typeof window === 'undefined') return `/register?aff=${encodeURIComponent(detail.value.aff_code)}`
  return `${window.location.origin}/register?aff=${encodeURIComponent(detail.value.aff_code)}`
})

// Rebate rate is a percentage in the range [0, 100]; backend already clamps it.
// We trim trailing zeros (e.g. 20.00 → "20", 12.50 → "12.5") for a cleaner UI.
const formattedRebateRate = computed(() => {
  const v = detail.value?.effective_rebate_rate_percent ?? 0
  const rounded = Math.round(v * 100) / 100
  return Number.isInteger(rounded) ? String(rounded) : rounded.toString()
})

function formatCount(value: number): string {
  return value.toLocaleString()
}

async function loadAffiliateDetail(silent = false): Promise<void> {
  if (!silent) {
    loading.value = true
  }
  try {
    detail.value = await userAPI.getAffiliateDetail()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('affiliate.loadFailed')))
  } finally {
    if (!silent) {
      loading.value = false
    }
  }
}

async function copyCode(): Promise<void> {
  if (!detail.value?.aff_code) return
  await copyToClipboard(detail.value.aff_code, t('affiliate.codeCopied'))
}

async function copyInviteLink(): Promise<void> {
  if (!inviteLink.value) return
  await copyToClipboard(inviteLink.value, t('affiliate.linkCopied'))
}

async function transferQuota(): Promise<void> {
  if (!detail.value || detail.value.aff_quota <= 0 || transferring.value) return
  transferring.value = true
  try {
    const resp = await userAPI.transferAffiliateQuota()
    appStore.showSuccess(t('affiliate.transfer.success', { amount: formatCurrency(resp.transferred_quota) }))
    await Promise.all([
      loadAffiliateDetail(true),
      authStore.refreshUser().catch(() => undefined),
    ])
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('affiliate.transferFailed')))
  } finally {
    transferring.value = false
  }
}

onMounted(() => {
  void loadAffiliateDetail()
})
</script>

<style scoped>
.affiliate-metrics > div { overflow-wrap: anywhere; }
.affiliate-workspace > .affiliate-metrics .text-2xl { font-size: 20px; font-variant-numeric: tabular-nums; }
@media (max-width: 639px) {
  .affiliate-metrics > div:nth-child(n+3) { grid-column: 1 / -1; }
}
</style>
