<template>
  <div v-if="subscriptionFeatureEnabled" class="relative shrink-0" ref="containerRef" @focusout="handleFocusout">
    <!-- Mini Progress Display -->
    <button
      v-if="hasActiveSubscriptions"
      id="subscription-progress-trigger"
      ref="triggerRef"
      type="button"
      @click="toggleTooltip"
      class="nav-action flex min-h-11 min-w-11 cursor-pointer items-center justify-center gap-2 px-2 py-1.5 leading-tight"
      :title="t('subscriptionProgress.viewDetails')"
      :aria-label="t('subscriptionProgress.viewDetails')"
      :aria-expanded="tooltipOpen"
      aria-controls="subscription-progress-popover"
    >
      <Icon name="calendar" size="md" aria-hidden="true" />
      <div class="flex items-center gap-1.5">
        <!-- Combined progress indicator -->
        <div class="flex items-center gap-0.5">
          <div
            v-for="(sub, index) in displaySubscriptions.slice(0, 3)"
            :key="index"
            class="h-2 w-2 rounded-full"
            :class="getProgressDotClass(sub)"
          ></div>
        </div>
        <span class="text-xs font-medium leading-tight text-ink">
          {{ activeSubscriptions.length }}
        </span>
      </div>
    </button>

    <!-- Keep the common destination visible even before the user owns a plan. -->
    <router-link
      v-else
      to="/subscriptions"
      data-testid="subscription-shortcut-empty"
      class="nav-action flex min-h-11 min-w-11 items-center justify-center gap-2 px-2 text-sm font-medium leading-tight"
      :title="t('nav.mySubscriptions')"
      :aria-label="t('nav.mySubscriptions')"
    >
      <Icon name="calendar" size="md" aria-hidden="true" />
      <span class="hidden sm:inline">{{ t('nav.mySubscriptions') }}</span>
    </router-link>

    <!-- Hover/Click Tooltip -->
    <transition name="dropdown">
      <div
        v-if="tooltipOpen"
        id="subscription-progress-popover"
        class="subscription-progress-popover absolute right-0 z-50 mt-1 w-[340px] max-w-[calc(100vw-1rem)] overflow-hidden rounded-lg border border-line bg-surface"
        role="region"
        aria-labelledby="subscription-progress-title"
      >
        <div class="border-b border-line p-3 dark:border-line">
          <h3 id="subscription-progress-title" class="text-sm font-semibold text-ink-strong dark:text-white">
            {{ t('subscriptionProgress.title') }}
          </h3>
          <p class="mt-0.5 text-xs text-ink-muted dark:text-ink-muted">
            {{ t('subscriptionProgress.activeCount', { count: activeSubscriptions.length }) }}
          </p>
        </div>

        <div class="max-h-64 overflow-y-auto">
          <div
            v-for="subscription in displaySubscriptions"
            :key="subscription.id"
            class="border-b border-line p-3 last:border-b-0 dark:border-line/50"
          >
            <div class="mb-2 flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
              <span class="min-w-0 break-words text-sm font-medium text-ink-strong [overflow-wrap:anywhere]">
                {{ subscription.group?.name || `Group #${subscription.group_id}` }}
              </span>
              <span
                v-if="subscriptionExpirationEnabled && subscription.expires_at"
                class="shrink-0 text-xs"
                :class="getDaysRemainingClass(subscription.expires_at)"
              >
                {{ formatDaysRemaining(subscription.expires_at) }}
              </span>
              <span v-else class="text-xs text-ink-muted dark:text-ink-muted">
                {{ t('subscriptionProgress.noExpiration') }}
              </span>
            </div>

            <!-- Progress bars or Unlimited badge -->
            <div class="space-y-1.5">
              <!-- Unlimited subscription badge -->
              <div
                v-if="isUnlimited(subscription)"
                class="flex items-center gap-2 py-1 text-emerald-700 dark:text-emerald-300"
              >
                <span class="text-lg text-emerald-600 dark:text-emerald-400">∞</span>
                <span class="text-xs font-medium text-emerald-700 dark:text-emerald-300">
                  {{ t('subscriptionProgress.unlimited') }}
                </span>
              </div>

              <!-- Progress bars for limited subscriptions -->
              <template v-else>
                <div v-if="subscription.group?.daily_limit_usd" class="flex items-center gap-2">
                  <span class="w-10 flex-shrink-0 text-xs text-ink-muted">{{
                    t('subscriptionProgress.daily')
                  }}</span>
                  <div class="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-surface-muted" role="progressbar" :aria-label="`${subscription.group?.name || subscription.group_id} ${t('subscriptionProgress.daily')}`" :aria-valuenow="parseFloat(getProgressWidth(subscription.daily_usage_usd, subscription.group?.daily_limit_usd))" :aria-valuemin="0" :aria-valuemax="100">
                    <div
                      class="h-1.5 rounded-full transition-[width] motion-reduce:transition-none"
                      :class="
                        getProgressBarClass(
                          subscription.daily_usage_usd,
                          subscription.group?.daily_limit_usd
                        )
                      "
                      :style="{
                        width: getProgressWidth(
                          subscription.daily_usage_usd,
                          subscription.group?.daily_limit_usd
                        )
                      }"
                    ></div>
                  </div>
                  <span class="w-28 max-w-[45%] shrink-0 text-right text-xs tabular-nums text-ink-muted [overflow-wrap:anywhere]">
                    {{
                      formatUsage(subscription.daily_usage_usd, subscription.group?.daily_limit_usd)
                    }}
                  </span>
                </div>

                <div v-if="subscription.group?.weekly_limit_usd" class="flex items-center gap-2">
                  <span class="w-10 flex-shrink-0 text-xs text-ink-muted">{{
                    t('subscriptionProgress.weekly')
                  }}</span>
                  <div class="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-surface-muted" role="progressbar" :aria-label="`${subscription.group?.name || subscription.group_id} ${t('subscriptionProgress.weekly')}`" :aria-valuenow="parseFloat(getProgressWidth(subscription.weekly_usage_usd, subscription.group?.weekly_limit_usd))" :aria-valuemin="0" :aria-valuemax="100">
                    <div
                      class="h-1.5 rounded-full transition-[width] motion-reduce:transition-none"
                      :class="
                        getProgressBarClass(
                          subscription.weekly_usage_usd,
                          subscription.group?.weekly_limit_usd
                        )
                      "
                      :style="{
                        width: getProgressWidth(
                          subscription.weekly_usage_usd,
                          subscription.group?.weekly_limit_usd
                        )
                      }"
                    ></div>
                  </div>
                  <span class="w-28 max-w-[45%] shrink-0 text-right text-xs tabular-nums text-ink-muted [overflow-wrap:anywhere]">
                    {{
                      formatUsage(subscription.weekly_usage_usd, subscription.group?.weekly_limit_usd)
                    }}
                  </span>
                </div>

                <div v-if="subscription.group?.monthly_limit_usd" class="flex items-center gap-2">
                  <span class="w-10 flex-shrink-0 text-xs text-ink-muted">{{
                    t('subscriptionProgress.monthly')
                  }}</span>
                  <div class="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-surface-muted" role="progressbar" :aria-label="`${subscription.group?.name || subscription.group_id} ${t('subscriptionProgress.monthly')}`" :aria-valuenow="parseFloat(getProgressWidth(subscription.monthly_usage_usd, subscription.group?.monthly_limit_usd))" :aria-valuemin="0" :aria-valuemax="100">
                    <div
                      class="h-1.5 rounded-full transition-[width] motion-reduce:transition-none"
                      :class="
                        getProgressBarClass(
                          subscription.monthly_usage_usd,
                          subscription.group?.monthly_limit_usd
                        )
                      "
                      :style="{
                        width: getProgressWidth(
                          subscription.monthly_usage_usd,
                          subscription.group?.monthly_limit_usd
                        )
                      }"
                    ></div>
                  </div>
                  <span class="w-28 max-w-[45%] shrink-0 text-right text-xs tabular-nums text-ink-muted [overflow-wrap:anywhere]">
                    {{
                      formatUsage(
                        subscription.monthly_usage_usd,
                        subscription.group?.monthly_limit_usd
                      )
                    }}
                  </span>
                </div>
              </template>
            </div>
          </div>
        </div>

        <div class="border-t border-line p-2 dark:border-line">
          <router-link
            to="/subscriptions"
            @click="closeTooltip"
            class="flex min-h-11 w-full items-center justify-center rounded py-1 text-center text-sm text-primary-600 hover:bg-surface-muted focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary-500 dark:text-primary-400"
          >
            {{ t('subscriptionProgress.viewAll') }}
          </router-link>
        </div>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore, useSubscriptionStore } from '@/stores'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import type { UserSubscription } from '@/types'
import { getExpirationDateRelation } from '@/utils/subscriptionQuota'

const { t } = useI18n()

const subscriptionStore = useSubscriptionStore()
const appStore = useAppStore()
const subscriptionExpirationEnabled = computed(
  () => appStore.cachedPublicSettings?.subscription_expiration_enabled !== false
)

const containerRef = ref<HTMLElement | null>(null)
const triggerRef = ref<HTMLButtonElement | null>(null)
const tooltipOpen = ref(false)

// Use store data instead of local state
const activeSubscriptions = computed(() => subscriptionStore.activeSubscriptions)
const hasActiveSubscriptions = computed(() => subscriptionStore.hasActiveSubscriptions)
// 订阅功能关闭后，即使用户仍持有后台分配的订阅，顶栏也不再露出订阅进度与「查看全部订阅」入口。
const subscriptionFeatureEnabled = computed(() =>
  isFeatureFlagEnabled(FeatureFlags.subscription) && isFeatureFlagEnabled(FeatureFlags.userSubscriptions)
)

const displaySubscriptions = computed(() => {
  // Sort by most usage (highest percentage first)
  return [...activeSubscriptions.value].sort((a, b) => {
    const aMax = getMaxUsagePercentage(a)
    const bMax = getMaxUsagePercentage(b)
    return bMax - aMax
  })
})

function getMaxUsagePercentage(sub: UserSubscription): number {
  const percentages: number[] = []
  if (sub.group?.daily_limit_usd) {
    percentages.push(((sub.daily_usage_usd || 0) / sub.group.daily_limit_usd) * 100)
  }
  if (sub.group?.weekly_limit_usd) {
    percentages.push(((sub.weekly_usage_usd || 0) / sub.group.weekly_limit_usd) * 100)
  }
  if (sub.group?.monthly_limit_usd) {
    percentages.push(((sub.monthly_usage_usd || 0) / sub.group.monthly_limit_usd) * 100)
  }
  return percentages.length > 0 ? Math.max(...percentages) : 0
}

function isUnlimited(sub: UserSubscription): boolean {
  return (
    !sub.group?.daily_limit_usd &&
    !sub.group?.weekly_limit_usd &&
    !sub.group?.monthly_limit_usd
  )
}

function getProgressDotClass(sub: UserSubscription): string {
  // Unlimited subscriptions get a special color
  if (isUnlimited(sub)) {
    return 'bg-emerald-500'
  }
  const maxPercentage = getMaxUsagePercentage(sub)
  if (maxPercentage >= 90) return 'bg-red-500'
  if (maxPercentage >= 70) return 'bg-orange-500'
  return 'bg-primary-500'
}

function getProgressBarClass(used: number | undefined, limit: number | null | undefined): string {
  if (!limit || limit === 0) return 'bg-gray-400'
  const percentage = ((used || 0) / limit) * 100
  if (percentage >= 90) return 'bg-red-500'
  if (percentage >= 70) return 'bg-orange-500'
  return 'bg-primary-500'
}

function getProgressWidth(used: number | undefined, limit: number | null | undefined): string {
  if (!limit || limit === 0) return '0%'
  const percentage = Math.max(0, Math.min(((used || 0) / limit) * 100, 100))
  return `${percentage}%`
}

function formatUsage(used: number | undefined, limit: number | null | undefined): string {
  const usedValue = (used || 0).toFixed(2)
  const limitValue = limit?.toFixed(2) || '∞'
  return `$${usedValue}/$${limitValue}`
}

function formatDaysRemaining(expiresAt: string): string {
  const now = new Date()
  const expires = new Date(expiresAt)
  const diff = expires.getTime() - now.getTime()
  const relation = getExpirationDateRelation(expires, now)
  if (relation === 'expired') return t('subscriptionProgress.expired')
  if (relation === 'today') return t('subscriptionProgress.expiresToday')
  if (relation === 'tomorrow') return t('subscriptionProgress.expiresTomorrow')
  const days = Math.ceil(diff / (1000 * 60 * 60 * 24))
  return t('subscriptionProgress.daysRemaining', { days })
}

function getDaysRemainingClass(expiresAt: string): string {
  const now = new Date()
  const expires = new Date(expiresAt)
  const diff = expires.getTime() - now.getTime()
  const days = Math.ceil(diff / (1000 * 60 * 60 * 24))
  if (days <= 3) return 'text-red-600 dark:text-red-400'
  if (days <= 7) return 'text-orange-600 dark:text-orange-400'
  return 'text-ink-muted dark:text-ink-muted'
}

function toggleTooltip() {
  tooltipOpen.value = !tooltipOpen.value
}

function closeTooltip(restoreFocus: boolean | Event = false) {
  tooltipOpen.value = false
  if (restoreFocus === true) {
    requestAnimationFrame(() => triggerRef.value?.focus())
  }
}

function handleClickOutside(event: MouseEvent) {
  if (containerRef.value && !containerRef.value.contains(event.target as Node)) {
    closeTooltip()
  }
}

function handleFocusout(event: FocusEvent) {
  const nextTarget = event.relatedTarget as Node | null
  if (nextTarget && containerRef.value?.contains(nextTarget)) return
  closeTooltip()
}

function handleDocumentKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape' || !tooltipOpen.value) return
  event.preventDefault()
  closeTooltip(true)
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  document.addEventListener('keydown', handleDocumentKeydown)
  // Trigger initial fetch if not already loaded
  // The actual data loading is handled by App.vue globally
  if (!subscriptionFeatureEnabled.value) return
  subscriptionStore.fetchActiveSubscriptions().catch((error) => {
    console.error('Failed to load subscriptions in SubscriptionProgressMini:', error)
  })
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', handleDocumentKeydown)
})
</script>

<style scoped>
.dropdown-enter-active,
.dropdown-leave-active {
  transition: opacity 0.15s ease, transform 0.15s ease;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

@media (prefers-reduced-motion: reduce) {
  .dropdown-enter-active, .dropdown-leave-active { transition: none; }
}

@media (max-width: 639.98px) {
  .subscription-progress-popover {
    position: fixed;
    top: 7.75rem;
    right: 0.5rem;
    left: 0.5rem;
    width: auto;
    max-width: none;
    margin-top: 0;
  }
}
</style>
