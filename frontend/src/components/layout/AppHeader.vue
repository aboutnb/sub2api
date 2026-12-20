<template>
  <header ref="headerRef" class="app-header glass sticky top-0 z-30 border-b-2 border-line dark:border-line">
    <div class="app-header-inner flex h-16 items-center justify-between gap-2 px-2 sm:px-4 md:px-6">
      <div class="rose-header-brand">
        <button type="button" class="btn btn-ghost btn-icon lg:hidden" :aria-label="t('common.toggleMenu')" :aria-expanded="mobileOpen" aria-controls="app-sidebar" @click="toggleMobileSidebar">
          <Icon name="menu" size="md" />
        </button>
        <router-link :to="authStore.isAdmin ? '/admin/dashboard' : '/dashboard'" class="flex min-w-0 items-center gap-2" :aria-label="appStore.siteName">
          <img :src="resolveBrandLogo(appStore.siteLogo, isDark)" alt="" class="rose-header-logo" />
          <span class="rose-header-name">{{ appStore.siteName || 'Sub2API' }}</span>
        </router-link>
        <span class="rose-header-version" data-testid="header-version">
          <VersionBadge :version="appStore.siteVersion" />
        </span>
      </div>
      <!-- Left: Mobile Menu Toggle + Page Title -->
      <div class="app-header-leading flex min-w-0 flex-1 items-center gap-2 sm:gap-4">
        <button
          type="button"
          @click="toggleMobileSidebar"
          class="btn btn-ghost btn-icon lg:hidden"
          :aria-label="t('common.toggleMenu')"
          :aria-expanded="mobileOpen"
          aria-controls="app-sidebar"
        >
          <Icon name="menu" size="md" />
        </button>

        <div class="min-w-0 max-w-[34vw] lg:hidden">
          <h1 class="truncate text-sm font-extrabold text-ink-strong dark:text-white">
            {{ pageTitle }}
          </h1>
        </div>

        <div class="hidden min-w-0 max-w-[28rem] lg:block">
          <h1 class="truncate text-lg font-semibold text-ink-strong dark:text-white">
            {{ pageTitle }}
          </h1>
          <p v-if="pageDescription" class="truncate text-xs text-ink-muted dark:text-ink-muted">
            {{ pageDescription }}
          </p>
        </div>
      </div>

      <!-- Primary actions stay visible at every breakpoint. At narrow widths
           this group moves to a second row instead of being hidden in More. -->
      <div
        class="header-primary-actions flex min-w-0 flex-shrink-0 items-center gap-1 sm:gap-2"
        data-testid="header-primary-actions"
        role="group"
        :aria-label="t('common.actions')"
      >
        <!-- Announcement Bell -->
        <div class="header-navigation-links">
        <router-link v-if="user && !appStore.backendModeEnabled" to="/dashboard" class="rose-top-link"><Icon name="home" size="md" />{{ t('nav.dashboard') }}</router-link>
        <CheckinShortcut v-if="user && !authStore.isSimpleMode && checkinEnabled" />
        <router-link v-if="user && lotteryEnabled && !appStore.backendModeEnabled && !authStore.isSimpleMode" to="/lottery" class="rose-top-link"><Icon name="lotteryWheel" size="sm" />{{ t('nav.lotteryShort') }}</router-link>

        <router-link
          v-if="user"
          to="/help"
          data-testid="header-help-center"
          class="flex h-9 min-h-11 min-w-11 flex-shrink-0 items-center justify-center gap-1.5 rounded-lg px-2 text-sm font-medium text-ink transition-colors hover:bg-surface-muted hover:text-ink-strong dark:text-ink-muted dark:hover:bg-dark-700 dark:hover:text-white"
          :class="isHelpActive ? 'bg-surface-muted text-ink-strong dark:bg-dark-700 dark:text-white' : ''"
          :aria-current="isHelpActive ? 'page' : undefined"
        >
          <svg
            class="h-4 w-4 flex-shrink-0"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            stroke-width="1.5"
            aria-hidden="true"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              d="M12 6.042A8.967 8.967 0 006 3.75c-1.052 0-2.062.18-3 .512v14.25A8.987 8.987 0 016 18c2.305 0 4.408.867 6 2.292m0-14.25a8.966 8.966 0 016-2.292c1.052 0 2.062.18 3 .512v14.25A8.987 8.987 0 0018 18a8.967 8.967 0 00-6 2.292m0-14.25v14.25"
            />
          </svg>
          <span class="whitespace-nowrap leading-tight">{{ t('nav.helpCenter') }}</span>
        </router-link>

        <router-link
          v-if="user"
          to="/tickets"
          data-testid="header-ticket-support"
          class="flex h-9 min-h-11 min-w-11 flex-shrink-0 items-center justify-center gap-1.5 rounded-lg px-2 text-sm font-medium text-ink transition-colors hover:bg-surface-muted hover:text-ink-strong dark:text-ink-muted dark:hover:bg-dark-700 dark:hover:text-white"
          :class="isTicketsActive ? 'bg-surface-muted text-ink-strong dark:bg-dark-700 dark:text-white' : ''"
          :aria-current="isTicketsActive ? 'page' : undefined"
          :aria-label="t('nav.tickets')"
          :title="t('nav.tickets')"
        >
          <Icon name="messages" size="md" aria-hidden="true" />
          <span class="whitespace-nowrap leading-tight">{{ t('nav.tickets') }}</span>
        </router-link>

        <!-- Subscription Progress (for users with active subscriptions) -->
        </div>
        <SubscriptionProgressMini
          v-if="user && !authStore.isSimpleMode && userSubscriptionsEnabled && subscriptionFeatureEnabled"
          class="header-subscriptions"
        />

        <!-- Daily check-in shortcut sits immediately before the balance amount. -->

        <!-- Language Switcher -->
        <LocaleSwitcher class="header-locale" />

        <!-- Balance and recharge share one wallet-shaped control so the primary
             action row gains a direct top-up path without another full chip. -->
        <div
          v-if="user"
          ref="walletRef"
          data-testid="header-wallet"
          class="header-wallet relative flex min-h-11 min-w-11 items-stretch rounded-xl bg-primary-50 dark:bg-primary-900/20"
          role="group"
          :aria-label="balanceWalletLabel"
          @focusout="handleWalletFocusout"
          @pointerenter="walletHover.enter"
          @pointerleave="walletHover.leave"
        >
          <button
            id="header-balance-trigger"
            ref="balanceButtonRef"
            type="button"
            data-testid="header-balance"
            class="balance-focus header-balance relative flex min-h-11 min-w-11 items-center gap-2 px-3 py-1.5"
            :class="showRechargeShortcut ? 'rounded-l-xl' : 'rounded-xl'"
            :aria-label="`${balanceAvailableText}: ${formatHeaderMoney(availableBalance)}`"
            :aria-expanded="balanceDetailsOpen"
            aria-controls="header-balance-details"
            @click="toggleBalanceDetails"
          >
            <Icon name="wallet" size="md" aria-hidden="true" />
            <span class="header-balance-value max-w-10 truncate text-sm font-semibold leading-tight tabular-nums text-primary-700 dark:text-primary-300 sm:max-w-20">
              {{ formatHeaderMoney(availableBalance) }}
            </span>
          </button>

          <div
            v-if="balanceDetailsOpen"
            id="header-balance-details"
            class="wallet-details absolute right-0 top-full z-50 mt-1 w-72 max-w-[calc(100vw-1rem)] rounded-xl border border-line bg-surface p-4 text-sm leading-5 shadow-lg"
            role="region"
            aria-labelledby="header-balance-trigger"
            @keydown.esc.stop.prevent="closeBalanceDetails(true)"
          >
            <div class="flex items-center justify-between">
              <span class="text-ink-muted dark:text-ink-muted">{{ balanceAvailableText }}</span>
              <span class="min-w-0 max-w-[8.5rem] truncate font-medium tabular-nums text-ink-strong dark:text-white" :title="formatHeaderMoney(availableBalance)">{{ formatHeaderMoney(availableBalance) }}</span>
            </div>
            <div class="mt-2 flex items-center justify-between">
              <span class="text-ink-muted dark:text-ink-muted">{{ balanceFrozenText }}</span>
              <span class="min-w-0 max-w-[8.5rem] truncate font-medium tabular-nums text-amber-700 dark:text-amber-200" :title="formatHeaderMoney(frozenBalance)">{{ formatHeaderMoney(frozenBalance) }}</span>
            </div>
            <div class="mt-2 border-t border-line pt-2 dark:border-line">
              <div class="flex items-center justify-between">
                <span class="text-ink-muted dark:text-ink-muted">{{ balanceTotalText }}</span>
                <span class="min-w-0 max-w-[8.5rem] truncate font-semibold tabular-nums text-ink-strong dark:text-white" :title="formatHeaderMoney(totalBalance)">{{ formatHeaderMoney(totalBalance) }}</span>
              </div>
            </div>
            <div v-if="!authStore.isSimpleMode && !appStore.backendModeEnabled" class="mt-3 border-t border-line pt-3">
              <p class="mb-2 text-xs font-semibold text-ink-muted">{{ t('nav.walletShortcuts') }}</p>
              <div class="grid grid-cols-2 gap-2">
                <router-link
                  v-for="item in walletLinks"
                  :key="item.to"
                  :to="item.to"
                  class="flex min-h-11 items-center gap-2 rounded-lg border border-line px-2 py-2 text-xs font-medium text-ink-strong transition-colors hover:border-primary-300 hover:bg-action-soft focus-visible:ring-2 focus-visible:ring-primary-400 last:odd:col-span-2"
                  @click="closeBalanceDetails"
                >
                  <Icon :name="item.icon" size="sm" :class="item.color" aria-hidden="true" />
                  {{ item.label }}
                </router-link>
              </div>
            </div>
          </div>

          <router-link
            v-if="showRechargeShortcut"
            data-testid="header-recharge-shortcut"
            to="/purchase"
            class="header-recharge-link flex min-h-11 min-w-11 items-center justify-center gap-1 rounded-r-xl border-l border-primary-200/80 bg-action-soft px-2.5 text-xs font-semibold leading-tight text-ink-strong transition-colors hover:bg-action hover:text-action-foreground dark:border-primary-700/70"
            :aria-label="rechargeLabel"
            :title="rechargeLabel"
            @click="closeBalanceDetails"
          >
            <Icon name="plus" size="sm" :stroke-width="2" aria-hidden="true" />
            <span class="whitespace-nowrap">{{ rechargeLabel }}</span>
          </router-link>
        </div>
      </div>

      <AnnouncementBell v-if="user" class="header-announcements" />
      <button type="button" class="header-theme-toggle btn btn-ghost btn-icon text-ink"
        :aria-label="isDark ? t('nav.lightMode') : t('nav.darkMode')"
        :title="isDark ? t('nav.lightMode') : t('nav.darkMode')" @click="toggleTheme">
        <Icon :name="isDark ? 'sun' : 'moon'" size="md" />
      </button>

      <!-- Secondary links are also available in the sidebar. -->
      <div class="header-secondary-actions flex flex-shrink-0 items-center gap-1 sm:gap-3">
        <template v-if="isDesktopHeader">

        <!-- Docs Link -->
        <a
          v-if="docUrl"
          :href="docUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="hidden items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-sm font-medium text-ink transition-colors hover:bg-surface-muted hover:text-ink-strong dark:text-ink-muted dark:hover:bg-dark-800 dark:hover:text-white sm:flex"
        >
          <Icon name="book" size="sm" />
          <span class="hidden sm:inline">{{ t('nav.docs') }}</span>
        </a>

        <!-- Model Plaza Entry (icon only below sm) -->
        <router-link
          v-if="user && modelPlazaEnabled"
          :to="{ path: '/model-plaza', query: { embedded: '1' } }"
          :title="t('nav.modelPlaza')"
          :aria-label="t('nav.modelPlaza')"
          class="flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-sm font-medium text-ink transition-colors hover:bg-surface-muted hover:text-ink-strong dark:text-ink-muted dark:hover:bg-dark-800 dark:hover:text-white"
        >
          <Icon name="grid" size="sm" />
          <span class="hidden sm:inline">{{ t('nav.modelPlaza') }}</span>
        </router-link>

        </template>
      </div>

      <!-- User Dropdown -->
      <div v-if="user" class="header-user-menu relative" ref="dropdownRef"
        @pointerenter="openUserMenuOnHover" @pointerleave="scheduleUserMenuClose" @focusout="handleUserMenuFocusout">
          <button
            id="app-user-menu-trigger"
            ref="userMenuButtonRef"
            type="button"
            @click="toggleDropdown"
            class="flex items-center gap-2 rounded-xl p-1.5 transition-colors hover:bg-surface-muted dark:hover:bg-dark-800"
            :aria-label="t('common.userMenu')"
            :aria-expanded="dropdownOpen"
            aria-controls="app-user-menu"
          >
            <div class="flex h-8 w-8 items-center justify-center overflow-hidden rounded-full bg-brand-soft text-sm font-semibold text-primary-700 dark:text-primary-300">
              <img
                v-if="avatarUrl"
                :src="avatarUrl"
                :alt="displayName"
                class="h-full w-full object-cover"
              >
              <span v-else>{{ userInitials }}</span>
            </div>
            <div class="hidden min-w-0 max-w-28 text-left md:block">
              <div class="truncate text-sm font-medium text-ink-strong dark:text-white">
                {{ displayName }}
              </div>
              <div class="truncate text-xs text-ink-muted dark:text-ink-muted">
                {{ t('admin.users.roles.' + user.role) }}
              </div>
            </div>
            <Icon name="chevronDown" size="sm" class="hidden text-ink-muted md:block" />
          </button>

          <!-- Dropdown Menu -->
          <transition name="dropdown">
            <div
              v-if="dropdownOpen"
              id="app-user-menu"
              class="dropdown right-0 mt-2 w-56"
              role="group"
              aria-labelledby="app-user-menu-trigger"
              @keydown.esc.stop.prevent="closeDropdown(true)"
            >
              <!-- User Info -->
              <div class="border-b border-line px-4 py-3 dark:border-line">
                <div class="truncate text-sm font-medium text-ink-strong dark:text-white">
                  {{ displayName }}
                </div>
                <div class="truncate text-xs text-ink-muted dark:text-ink-muted">{{ user.email }}</div>
              </div>

              <div class="py-1">
                <a v-if="docUrl && !route.path.startsWith('/admin')" :href="docUrl" target="_blank" rel="noopener noreferrer" class="dropdown-item min-h-11" @click="closeDropdown">
                  <Icon name="book" size="sm" />
                  {{ t('nav.docs') }}
                </a>
                <router-link to="/profile" @click="closeDropdown" class="dropdown-item min-h-11">
                  <Icon name="user" size="sm" />
                  {{ t('nav.profile') }}
                </router-link>

                <router-link to="/keys" @click="closeDropdown" class="dropdown-item min-h-11">
                  <Icon name="key" size="sm" />
                  {{ t('nav.apiKeys') }}
                </router-link>

                <button
                  v-if="contactInfo"
                  type="button"
                  class="dropdown-item min-h-11 w-full"
                  data-testid="header-contact"
                  aria-haspopup="dialog"
                  @click="openSupportContact"
                >
                  <Icon name="chat" size="sm" aria-hidden="true" />
                  {{ t('common.contactSupport') }}
                </button>

                <a
                  v-if="authStore.isAdmin"
                  href="https://github.com/Wei-Shaw/sub2api"
                  target="_blank"
                  rel="noopener noreferrer"
                  @click="closeDropdown"
                  class="dropdown-item min-h-11"
                >
                  <svg class="h-4 w-4" fill="currentColor" viewBox="0 0 24 24">
                    <path
                      fill-rule="evenodd"
                      clip-rule="evenodd"
                      d="M12 2C6.477 2 2 6.477 2 12c0 4.42 2.865 8.17 6.839 9.49.5.092.682-.217.682-.482 0-.237-.008-.866-.013-1.7-2.782.604-3.369-1.34-3.369-1.34-.454-1.156-1.11-1.464-1.11-1.464-.908-.62.069-.608.069-.608 1.003.07 1.531 1.03 1.531 1.03.892 1.529 2.341 1.087 2.91.831.092-.646.35-1.086.636-1.336-2.22-.253-4.555-1.11-4.555-4.943 0-1.091.39-1.984 1.029-2.683-.103-.253-.446-1.27.098-2.647 0 0 .84-.269 2.75 1.025A9.578 9.578 0 0112 6.836c.85.004 1.705.114 2.504.336 1.909-1.294 2.747-1.025 2.747-1.025.546 1.377.203 2.394.1 2.647.64.699 1.028 1.592 1.028 2.683 0 3.842-2.339 4.687-4.566 4.935.359.309.678.919.678 1.852 0 1.336-.012 2.415-.012 2.743 0 .267.18.578.688.48C19.138 20.167 22 16.418 22 12c0-5.523-4.477-10-10-10z"
                    />
                  </svg>
                  {{ t('nav.github') }}
                </a>

              </div>

              <div v-if="showOnboardingButton" class="border-t border-line py-1 dark:border-line">
                <button type="button" @click="handleReplayGuide" class="dropdown-item min-h-11 w-full">
                  <svg class="h-4 w-4" fill="currentColor" viewBox="0 0 24 24">
                    <path
                      d="M12 2a10 10 0 100 20 10 10 0 000-20zm0 14a1 1 0 110 2 1 1 0 010-2zm1.07-7.75c0-.6-.49-1.25-1.32-1.25-.7 0-1.22.4-1.43 1.02a1 1 0 11-1.9-.62A3.41 3.41 0 0111.8 5c2.02 0 3.25 1.4 3.25 2.9 0 2-1.83 2.55-2.43 3.12-.43.4-.47.75-.47 1.23a1 1 0 01-2 0c0-1 .16-1.82 1.1-2.7.69-.64 1.82-1.05 1.82-2.06z"
                    />
                  </svg>
                  {{ $t('onboarding.restartTour') }}
                </button>
              </div>

              <div class="border-t border-line py-1 dark:border-line">
                <button
                  @click="handleLogout"
                  type="button"
                  class="dropdown-item min-h-11 w-full text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20"
                >
                  <svg
                    class="h-4 w-4"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="1.5"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M15.75 9V5.25A2.25 2.25 0 0013.5 3h-6a2.25 2.25 0 00-2.25 2.25v13.5A2.25 2.25 0 007.5 21h6a2.25 2.25 0 002.25-2.25V15M12 9l-3 3m0 0l3 3m-3-3h12.75"
                    />
                  </svg>
                  {{ t('nav.logout') }}
                </button>
              </div>
            </div>
          </transition>
        </div>

      </div>
    <SupportContact v-if="user && contactInfo" v-model:show="supportContactOpen" hide-trigger :contact-info="contactInfo" />
  </header>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useHoverDisclosure } from '@/composables/useHoverDisclosure'
import { useAppStore, useAuthStore, useOnboardingStore, usePaymentStore } from '@/stores'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import VersionBadge from '@/components/common/VersionBadge.vue'
import SubscriptionProgressMini from '@/components/common/SubscriptionProgressMini.vue'
import AnnouncementBell from '@/components/common/AnnouncementBell.vue'
import CheckinShortcut from '@/components/checkin/CheckinShortcut.vue'
import SupportContact from './SupportContact.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'
import { resolveBrandLogo } from '@/utils/branding'
import { useThemeMode } from '@/composables/useThemeMode'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { resolveRouteMetaKeys } from '@/router/title'
import { paymentAPI } from '@/api/payment'
import { getVisibleMethods } from '@/components/payment/paymentFlow'
import { isUSDTPaymentMethod } from '@/components/payment/providerConfig'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const { isDark, toggleTheme } = useThemeMode()
const authStore = useAuthStore()
const adminSettingsStore = useAdminSettingsStore()
const onboardingStore = useOnboardingStore()
const paymentStore = usePaymentStore()

const user = computed(() => authStore.user)
const isHelpActive = computed(() => route.path === '/help' || route.path.startsWith('/help/'))
const isTicketsActive = computed(() => route.path === '/tickets' || route.path.startsWith('/tickets/'))
const supportContactOpen = ref(false)
const headerRef = ref<HTMLElement | null>(null)
let headerResizeObserver: ResizeObserver | undefined
let headerShell: HTMLElement | null = null

function syncHeaderHeight() {
  const height = headerRef.value?.getBoundingClientRect().height
  if (height && headerShell) {
    headerShell.style.setProperty('--rose-header-height', `${height}px`)
  }
}

const dropdownOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const userMenuButtonRef = ref<HTMLButtonElement | null>(null)
const walletRef = ref<HTMLElement | null>(null)
const balanceButtonRef = ref<HTMLButtonElement | null>(null)
const balanceDetailsOpen = ref(false)
const walletHover = useHoverDisclosure(balanceDetailsOpen)
// The signed-in shell gains a sidebar at 1024px, so the fully expanded action
// row waits until 1536px. At 1440px with the expanded sidebar there is only
// 1176px of workspace, so secondary links remain in the sidebar.
const desktopHeaderQuery = '(min-width: 1536px)'
const desktopHeaderMedia = typeof window === 'undefined' || typeof window.matchMedia !== 'function'
  ? null
  : window.matchMedia(desktopHeaderQuery)
const isDesktopHeader = ref(desktopHeaderMedia?.matches ?? true)
const mobileOpen = computed(() => appStore.mobileOpen)
const contactInfo = computed(() => appStore.contactInfo)
const docUrl = computed(() => sanitizeUrl(appStore.docUrl))
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const userSubscriptionsEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.userSubscriptions))
const checkinEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.checkin))
const lotteryEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.lottery))
const paymentEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.payment))
const avatarUrl = computed(() => user.value?.avatar_url?.trim() || '')
const availableBalance = computed(() => Number(user.value?.balance || 0))
const frozenBalance = computed(() => Number(user.value?.frozen_balance || 0))
const totalBalance = computed(() => availableBalance.value + frozenBalance.value)
const balanceAvailableText = computed(() => t('common.availableBalance') === 'common.availableBalance' ? '可用余额' : t('common.availableBalance'))
const balanceFrozenText = computed(() => t('common.frozenBalance') === 'common.frozenBalance' ? '冻结金额' : t('common.frozenBalance'))
const balanceTotalText = computed(() => t('common.totalBalance') === 'common.totalBalance' ? '总余额' : t('common.totalBalance'))
const rechargeLabel = computed(() => t('nav.recharge'))
const showRechargeShortcut = computed(() => Boolean(
  user.value
  && !authStore.isSimpleMode
  && paymentEnabled.value
  && paymentStore.configLoaded
  && paymentStore.config?.enabled === true
  && paymentStore.config.balance_disabled === false,
))
const usdtAvailable = ref(false)
watch([balanceDetailsOpen, showRechargeShortcut], async ([open, canRecharge], _, onCleanup) => {
  usdtAvailable.value = false
  if (!open || !canRecharge || appStore.backendModeEnabled) return
  let stale = false
  onCleanup(() => { stale = true })
  try {
    const { data } = await paymentAPI.getCheckoutInfo()
    if (!stale && !data.balance_disabled) {
      const methods = getVisibleMethods(data.methods)
      usdtAvailable.value = Object.keys(methods).some(key => isUSDTPaymentMethod(key) && methods[key].available !== false)
    }
  } catch {
    // Keep the other shortcuts available when checkout is offline.
  }
})

const walletLinks = computed(() => ([
  { to: '/purchase', icon: 'creditCard', color: 'text-primary-600', label: rechargeLabel.value, visible: showRechargeShortcut.value },
  { to: '/purchase?method=usdt', icon: 'wallet', color: 'text-emerald-500', label: t('nav.usdtRecharge'), visible: showRechargeShortcut.value && usdtAvailable.value },
  { to: '/redeem', icon: 'gift', color: 'text-violet-500', label: t('nav.redeem'), visible: true },
  { to: '/orders', icon: 'document', color: 'text-ink-muted', label: t('nav.myOrders'), visible: paymentEnabled.value },
] as const).filter(item => item.visible))

const balanceWalletLabel = computed(() => showRechargeShortcut.value
  ? `${balanceAvailableText.value}: ${formatHeaderMoney(availableBalance.value)}; ${rechargeLabel.value}`
  : `${balanceAvailableText.value}: ${formatHeaderMoney(availableBalance.value)}`,
)

watch([user, paymentEnabled], ([currentUser, enabled]) => {
  if (currentUser && enabled && !paymentStore.configLoaded && !paymentStore.configLoading) {
    void paymentStore.fetchConfig()
  }
}, { immediate: true })

// 只在标准模式的管理员下显示新手引导按钮
const showOnboardingButton = computed(() => {
  return !authStore.isSimpleMode && user.value?.role === 'admin'
})

const userInitials = computed(() => {
  if (!user.value) return ''
  // Prefer username, fallback to email
  if (user.value.username) {
    return user.value.username.substring(0, 2).toUpperCase()
  }
  if (user.value.email) {
    // Get the part before @ and take first 2 chars
    const localPart = user.value.email.split('@')[0]
    return localPart.substring(0, 2).toUpperCase()
  }
  return ''
})

const displayName = computed(() => {
  if (!user.value) return ''
  return user.value.username || user.value.email?.split('@')[0] || ''
})

// 订阅功能关闭时不挂载顶栏订阅徽章（组件 onMounted 会拉取订阅接口）。
const subscriptionFeatureEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.subscription))

// /purchase 的标题/描述随站点计费模式切换，与 document.title 共用同一解析。
const routeMetaKeys = computed(() => resolveRouteMetaKeys(route, {
  billingMode: resolveSiteBillingMode(appStore.cachedPublicSettings),
}))

const pageTitle = computed(() => {
  // For custom pages, use the menu item's label instead of generic "自定义页面"
  if (route.name === 'CustomPage') {
    const id = route.params.id as string
    const publicItems = appStore.cachedPublicSettings?.custom_menu_items ?? []
    const menuItem = publicItems.find((item) => item.id === id)
      ?? (authStore.isAdmin ? adminSettingsStore.customMenuItems.find((item) => item.id === id) : undefined)
    if (menuItem?.label) return menuItem.label
  }
  const titleKey = routeMetaKeys.value.titleKey
  if (titleKey) {
    return t(titleKey)
  }
  return (route.meta.title as string) || ''
})

const pageDescription = computed(() => {
  const descKey = routeMetaKeys.value.descriptionKey
  if (descKey) {
    return t(descKey)
  }
  return (route.meta.description as string) || ''
})

function toggleMobileSidebar() {
  appStore.toggleMobileSidebar()
}

let userMenuCloseTimer: ReturnType<typeof setTimeout> | undefined
function clearUserMenuCloseTimer() {
  clearTimeout(userMenuCloseTimer)
  userMenuCloseTimer = undefined
}

function openUserMenuOnHover(event: PointerEvent) {
  if (event.pointerType !== 'mouse') return
  clearUserMenuCloseTimer()
  balanceDetailsOpen.value = false
  dropdownOpen.value = true
}

function scheduleUserMenuClose(event: PointerEvent) {
  if (event.pointerType !== 'mouse') return
  clearUserMenuCloseTimer()
  userMenuCloseTimer = setTimeout(() => {
    if (!dropdownRef.value?.contains(document.activeElement)) closeDropdown()
  }, 180)
}

function handleUserMenuFocusout(event: FocusEvent) {
  if (dropdownRef.value?.contains(event.relatedTarget as Node | null)) return
  if (!dropdownRef.value?.matches(':hover')) closeDropdown()
}

function toggleDropdown(event: MouseEvent) {
  clearUserMenuCloseTimer()
  // A mouse click after hover should keep the already visible menu open.
  if (event.detail > 0 && window.matchMedia('(hover: hover) and (pointer: fine)').matches) {
    dropdownOpen.value = true
    return
  }
  dropdownOpen.value = !dropdownOpen.value
}

function closeDropdown(restoreFocus: boolean | Event = false) {
  clearUserMenuCloseTimer()
  dropdownOpen.value = false
  if (restoreFocus === true) {
    requestAnimationFrame(() => userMenuButtonRef.value?.focus())
  }
}

function openSupportContact() {
  closeDropdown()
  // The menu entry disappears on close; the avatar owns dialog focus restoration.
  userMenuButtonRef.value?.focus()
  supportContactOpen.value = true
}

function toggleBalanceDetails() {
  dropdownOpen.value = false
  balanceDetailsOpen.value = !balanceDetailsOpen.value
}

function closeBalanceDetails(restoreFocus: boolean | Event = false) {
  balanceDetailsOpen.value = false
  if (restoreFocus === true) {
    requestAnimationFrame(() => balanceButtonRef.value?.focus())
  }
}

function handleWalletFocusout(event: FocusEvent) {
  const nextTarget = event.relatedTarget as Node | null
  if (nextTarget && walletRef.value?.contains(nextTarget)) return
  balanceDetailsOpen.value = false
}

function handleDesktopHeaderChange(event: MediaQueryListEvent) {
  isDesktopHeader.value = event.matches
}

async function handleLogout() {
  closeDropdown()
  try {
    await authStore.logout()
  } catch (error) {
    // Ignore logout errors - still redirect to login
    console.error('Logout error:', error)
  }
  await router.push('/login')
}

function handleReplayGuide() {
  closeDropdown()
  onboardingStore.replay()
}

function formatHeaderMoney(value: number) {
  if (!Number.isFinite(value)) return '$0.00'
  return `$${value.toFixed(2)}`
}

function handleClickOutside(event: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    closeDropdown()
  }
  if (walletRef.value && !walletRef.value.contains(event.target as Node)) {
    closeBalanceDetails()
  }
}

function handleDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && dropdownOpen.value) {
    event.preventDefault()
    closeDropdown(true)
  }
  if (event.key === 'Escape' && balanceDetailsOpen.value) {
    event.preventDefault()
    closeBalanceDetails(true)
  }
}

onMounted(() => {
  headerShell = headerRef.value?.closest<HTMLElement>('.rose-shell') ?? null
  syncHeaderHeight()
  if (typeof ResizeObserver !== 'undefined' && headerRef.value) {
    headerResizeObserver = new ResizeObserver(syncHeaderHeight)
    headerResizeObserver.observe(headerRef.value)
  }
  if (desktopHeaderMedia) {
    if (typeof desktopHeaderMedia.addEventListener === 'function') {
      desktopHeaderMedia.addEventListener('change', handleDesktopHeaderChange)
    } else {
      desktopHeaderMedia.addListener(handleDesktopHeaderChange)
    }
  }
  document.addEventListener('click', handleClickOutside)
  document.addEventListener('keydown', handleDocumentKeydown)
})

onBeforeUnmount(() => {
  headerResizeObserver?.disconnect()
  headerShell?.style.removeProperty('--rose-header-height')
  clearUserMenuCloseTimer()
  if (desktopHeaderMedia) {
    if (typeof desktopHeaderMedia.removeEventListener === 'function') {
      desktopHeaderMedia.removeEventListener('change', handleDesktopHeaderChange)
    } else {
      desktopHeaderMedia.removeListener(handleDesktopHeaderChange)
    }
  }
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', handleDocumentKeydown)
})
</script>

<style scoped>
.balance-focus:focus-visible {
  outline: 3px solid var(--av-focus);
  outline-offset: 2px;
}

.header-recharge-link:focus-visible {
  position: relative;
  z-index: 1;
  outline: 3px solid var(--av-focus);
  outline-offset: 2px;
}

/* Keep the compact action row visually short while the global header rule
   preserves the 44px keyboard and touch target. */
.header-primary-actions {
  line-height: 1.15;
}

.header-primary-actions :where(.header-wallet, .header-balance, .header-recharge-link) {
  min-height: 2.75rem;
}

/* Desktop keeps the frequent actions compact; coarse pointers retain the
   44px touch target from the global interaction baseline. */
@media (pointer: fine) {
  .header-primary-actions :where(.header-wallet) {
    height: 2.25rem;
    min-height: 2.25rem;
  }

  .header-primary-actions :where(.header-balance, .header-recharge-link),
  .header-primary-actions :deep(button),
  .header-primary-actions :deep(a[href]) {
    min-height: 2.25rem;
  }
}

/* At 1024px the desktop sidebar consumes 256px, leaving only 768px for the
   header. Keep the frequent actions on their own row through 1279px so long
   labels and frozen balance never crowd title
   or account controls. */
@media (max-width: 1279.98px) {
  .app-header-inner {
    display: grid;
    grid-template-areas:
      'leading user'
      'primary primary';
    grid-template-columns: minmax(0, 1fr) auto;
    height: auto;
    min-height: 4rem;
    padding-bottom: 0.5rem;
  }

  .app-header-leading {
    grid-area: leading;
    min-height: 4rem;
  }

  .header-primary-actions {
    grid-area: primary;
    width: 100%;
    flex-wrap: wrap;
    padding-top: 0.375rem;
    border-top: 1px solid var(--av-line);
  }

  .header-secondary-actions {
    display: none;
  }

.header-user-menu {
    grid-area: user;
  }

}

@media (max-width: 639.98px) {
  .header-primary-actions {
    gap: 0.25rem;
  }

  .wallet-details {
    position: fixed;
    inset: auto 0.5rem auto auto;
    margin-top: 3rem;
  }

  .header-balance {
    padding-inline: 0.625rem;
  }

}

.dropdown-enter-active,
.dropdown-leave-active {
  transition: all 0.2s ease;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: scale(0.95) translateY(-4px);
}
</style>
