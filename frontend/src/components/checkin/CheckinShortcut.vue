<template>
  <div v-if="entryVisible" ref="rootRef" class="rose-checkin relative shrink-0" @keydown.esc="closeMenu"
    @pointerenter="hoverMenu.enter" @pointerleave="hoverMenu.leave">
    <button
      type="button"
      data-testid="checkin-shortcut"
      class="btn btn-ghost inline-flex min-h-11 items-center gap-2 rounded-xl"
      :disabled="submitting"
      :aria-label="shortcutLabel"
      :title="shortcutLabel"
      :aria-expanded="quickActionAvailable && !status?.checked_in_today ? menuOpen : undefined"
      :aria-haspopup="quickActionAvailable && !status?.checked_in_today ? 'menu' : undefined"
      :aria-controls="quickActionAvailable && !status?.checked_in_today ? 'checkin-shortcut-menu' : undefined"
      @click.stop="handleShortcutClick"
    >
      <Icon
        :name="submitting ? 'refresh' : status?.checked_in_today ? 'checkCircle' : 'gift'"
        size="sm"
        :class="{ 'animate-spin': submitting }"
      />
      <span class="whitespace-nowrap">{{ shortcutLabel }}</span>
      <Icon
        v-if="!submitting && !status?.checked_in_today"
        name="chevronDown"
        size="xs"
        class="hidden opacity-60 sm:block"
      />
    </button>

    <transition name="checkin-menu">
      <div
        v-if="menuOpen && quickActionAvailable"
        id="checkin-shortcut-menu"
        data-testid="checkin-shortcut-menu"
        role="menu"
        class="checkin-shortcut-popover workspace-options absolute right-0 top-full z-50 mt-1 w-56 overflow-hidden"
        @click.stop
      >
        <div v-if="status?.normal_enabled">
          <button
            type="button"
            role="menuitem"
            data-testid="quick-checkin-menu-normal"
            class="workspace-option flex w-full items-center text-left text-sm text-ink transition-colors disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="submitting"
            @click="requestCheckin('normal')"
          >
            <span class="flex h-5 w-5 shrink-0 items-center justify-center text-primary-600 dark:text-primary-300">
              <Icon name="checkCircle" size="sm" />
            </span>
            <span>{{ t('checkin.normal') }}</span>
          </button>
        </div>

        <button
          v-if="status?.lucky_enabled"
          type="button"
          role="menuitem"
          data-testid="quick-checkin-menu-lucky"
          class="workspace-option flex w-full items-center text-left text-sm text-ink transition-colors disabled:cursor-not-allowed disabled:opacity-50"
          :disabled="submitting"
          @click="requestCheckin('lucky')"
        >
          <span class="flex h-5 w-5 shrink-0 items-center justify-center text-primary-600 dark:text-primary-300">
            <Icon name="sparkles" size="sm" />
          </span>
          <span>{{ t('checkin.lucky') }}</span>
        </button>

        <router-link
          to="/checkin"
          role="menuitem"
          data-testid="open-checkin-page"
          class="workspace-option mt-1 flex items-center border-t border-line text-sm text-ink-muted transition-colors hover:text-ink-strong"
          @click="closeMenu"
        >
          <span class="flex h-5 w-5 shrink-0 items-center justify-center">
            <CheckinCenterIcon class="h-4 w-4" />
          </span>
          <span>{{ t('checkin.openPage') }}</span>
          <Icon name="chevronRight" size="xs" class="ml-auto" />
        </router-link>
      </div>
    </transition>
  </div>
  <LuckyCheckinConfirmDialog
    :show="confirmOpen !== null"
    :mode="confirmOpen || 'lucky'"
    :reward-type="status?.lucky_reward_type || 'multiplier'"
    :min-multiplier="status?.lucky_min_multiplier || 0"
    :max-multiplier="status?.lucky_max_multiplier || 0"
    :submitting="Boolean(confirmOpen && submittingMode === confirmOpen)"
    :verification-required="Boolean(status?.turnstile_enabled && status.turnstile_site_key)"
    :verification-complete="Boolean(activeTurnstileToken)"
    @confirm="confirmCheckin"
    @cancel="closeConfirm"
  >
    <template #verification>
      <TurnstileWidget
        v-if="confirmOpen === 'normal' && status?.turnstile_enabled && status.turnstile_site_key"
        ref="normalTurnstileRef"
        :site-key="status.turnstile_site_key"
        size="flexible"
        @verify="handleTurnstileVerify('normal', $event)"
        @expire="handleTurnstileExpire('normal')"
        @error="handleTurnstileError('normal')"
      />
      <TurnstileWidget
        v-else-if="confirmOpen === 'lucky' && status?.turnstile_enabled && status.turnstile_site_key"
        ref="luckyTurnstileRef"
        :site-key="status.turnstile_site_key"
        size="flexible"
        @verify="handleTurnstileVerify('lucky', $event)"
        @expire="handleTurnstileExpire('lucky')"
        @error="handleTurnstileError('lucky')"
      />
    </template>
  </LuckyCheckinConfirmDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { checkinAPI } from '@/api/checkin'
import LuckyCheckinConfirmDialog from '@/components/checkin/LuckyCheckinConfirmDialog.vue'
import CheckinCenterIcon from '@/components/icons/CheckinCenterIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import TurnstileWidget from '@/components/TurnstileWidget.vue'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import type { CheckinStatus } from '@/types'
import { checkinErrorMessage } from '@/utils/checkinError'
import { useHoverDisclosure } from '@/composables/useHoverDisclosure'

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()

const rootRef = ref<HTMLElement | null>(null)
const status = ref<CheckinStatus | null>(null)
const menuOpen = ref(false)
const submitting = ref(false)
const submittingMode = ref<'normal' | 'lucky' | null>(null)
type CheckinMode = 'normal' | 'lucky'
const confirmOpen = ref<CheckinMode | null>(null)
const normalTurnstileRef = ref<InstanceType<typeof TurnstileWidget> | null>(null)
const luckyTurnstileRef = ref<InstanceType<typeof TurnstileWidget> | null>(null)
const normalTurnstileToken = ref('')
const luckyTurnstileToken = ref('')
const activeTurnstileToken = computed(() => confirmOpen.value ? turnstileTokenFor(confirmOpen.value).value : '')
let statusRequest = 0

const hasAvailableMode = computed(() => Boolean(status.value?.normal_enabled || status.value?.lucky_enabled))
const entryVisible = computed(() => Boolean(authStore.user && !authStore.isSimpleMode))
const quickActionAvailable = computed(() => Boolean(
  entryVisible.value
  && status.value?.enabled
  && status.value?.eligible
  && hasAvailableMode.value,
))
const hoverMenu = useHoverDisclosure(menuOpen, () => quickActionAvailable.value && Boolean(status.value?.can_check_in) && !submitting.value && !confirmOpen.value)
const shortcutLabel = computed(() => {
  if (submitting.value) return t('checkin.submitting')
  if (status.value?.checked_in_today) return t('checkin.checkedToday')
  return t('checkin.quickAction')
})

function closeMenu() {
  menuOpen.value = false
}

function turnstileTokenFor(mode: CheckinMode) {
  return mode === 'normal' ? normalTurnstileToken : luckyTurnstileToken
}

function turnstileRefFor(mode: CheckinMode) {
  return mode === 'normal' ? normalTurnstileRef : luckyTurnstileRef
}

function handleTurnstileVerify(mode: CheckinMode, token: string) {
  turnstileTokenFor(mode).value = token
}

function handleTurnstileExpire(mode: CheckinMode) {
  turnstileTokenFor(mode).value = ''
}

function handleTurnstileError(mode: CheckinMode) {
  turnstileTokenFor(mode).value = ''
  appStore.showError(t('checkin.turnstileFailed'))
}

function resetTurnstile(mode: CheckinMode) {
  turnstileRefFor(mode).value?.reset()
  turnstileTokenFor(mode).value = ''
}

function handleShortcutClick() {
  if (status.value?.checked_in_today || !status.value?.can_check_in) {
    closeMenu()
    void router.push('/checkin')
    return
  }
  menuOpen.value = !menuOpen.value
}

function handleClickOutside(event: MouseEvent) {
  if (rootRef.value && !rootRef.value.contains(event.target as Node)) closeMenu()
}

async function loadStatus() {
  const request = ++statusRequest
  if (!authStore.user || authStore.isSimpleMode) {
    status.value = null
    closeMenu()
    return
  }
  try {
    const nextStatus = await checkinAPI.getStatus()
    if (request !== statusRequest) return
    status.value = nextStatus
    if (!nextStatus.can_check_in) closeMenu()
    if (!nextStatus.lucky_enabled && confirmOpen.value === 'lucky') closeConfirm()
    if (!nextStatus.normal_enabled && confirmOpen.value === 'normal') closeConfirm()
  } catch {
    if (request === statusRequest) {
      status.value = null
      closeMenu()
    }
  }
}

async function refreshAvailability() {
  try {
    await appStore.fetchPublicSettings(true)
  } catch {
    // The authenticated status endpoint remains authoritative for the shortcut.
  }
  await loadStatus()
}

async function submit(mode: 'normal' | 'lucky') {
  const currentStatus = status.value
  const modeEnabled = mode === 'normal' ? currentStatus?.normal_enabled : currentStatus?.lucky_enabled
  if (!currentStatus?.can_check_in || !modeEnabled || submitting.value) return
  const turnstileToken = turnstileTokenFor(mode).value
  if (currentStatus.turnstile_enabled && !turnstileToken) {
    appStore.showError(t('checkin.turnstileRequired'))
    return
  }

  submitting.value = true
  submittingMode.value = mode
  closeMenu()
  try {
    const response = currentStatus.turnstile_enabled
      ? await checkinAPI.checkIn(mode, currentStatus.business_date, turnstileToken)
      : await checkinAPI.checkIn(mode, currentStatus.business_date)
    status.value = {
      ...currentStatus,
      can_check_in: false,
      checked_in_today: true,
      unavailable_reason: 'already_checked_in',
      today_record: response.record,
    }
    appStore.showSuccess(t('checkin.success'))
    resetTurnstile(mode)
    await Promise.allSettled([authStore.refreshUser()])
    window.dispatchEvent(new CustomEvent('checkin:updated'))
  } catch (error) {
    if (currentStatus.turnstile_enabled) resetTurnstile(mode)
    appStore.showError(checkinErrorMessage(error, t, t('checkin.failedDescription')))
    void loadStatus()
  } finally {
    submitting.value = false
    submittingMode.value = null
  }
}

function requestCheckin(mode: 'normal' | 'lucky') {
  closeMenu()
  const modeEnabled = mode === 'normal' ? status.value?.normal_enabled : status.value?.lucky_enabled
  if (status.value?.can_check_in && modeEnabled && !submitting.value) {
    resetTurnstile(mode)
    confirmOpen.value = mode
  }
}

async function confirmCheckin() {
  const mode = confirmOpen.value
  if (!mode || submitting.value) return
  await submit(mode)
  confirmOpen.value = null
}

function closeConfirm() {
  if (submitting.value) return
  const mode = confirmOpen.value
  confirmOpen.value = null
  if (mode) resetTurnstile(mode)
}

function handleCheckinUpdated() {
  void loadStatus()
}

watch(() => [authStore.user?.id, authStore.isSimpleMode], () => {
  void loadStatus()
}, { immediate: true })

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  window.addEventListener('checkin:updated', handleCheckinUpdated)
  window.addEventListener('checkin:config-updated', refreshAvailability)
  window.addEventListener('focus', refreshAvailability)
})

onBeforeUnmount(() => {
  statusRequest += 1
  document.removeEventListener('click', handleClickOutside)
  window.removeEventListener('checkin:updated', handleCheckinUpdated)
  window.removeEventListener('checkin:config-updated', refreshAvailability)
  window.removeEventListener('focus', refreshAvailability)
})
</script>

<style scoped>
.checkin-menu-enter-active,
.checkin-menu-leave-active {
  transition: opacity 0.15s ease, transform 0.15s ease;
}

.checkin-menu-enter-from,
.checkin-menu-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

@media (prefers-reduced-motion: reduce) {
  .checkin-menu-enter-active,
  .checkin-menu-leave-active {
    transition: none;
  }
}

@media (max-width: 639.98px) {
  .checkin-shortcut-popover {
    position: fixed;
    top: 7.75rem;
    right: 0.5rem;
    left: 0.5rem;
    width: auto;
    margin-top: 0;
  }
}
</style>
