<template>
  <div ref="dropdownRef" class="relative">
    <button
      ref="triggerRef"
      type="button"
      class="btn btn-ghost btn-sm gap-1.5"
      :class="enabled ? 'text-primary-700 dark:text-primary-300' : ''"
      :title="t('common.autoRefresh.title')"
      aria-haspopup="menu"
      :aria-expanded="showDropdown"
      :aria-controls="menuId"
      @click="toggleDropdown"
      @keydown.down.prevent="openDropdown"
    >
      <Icon name="refresh" size="sm" class="shrink-0" />
      <span class="tabular-nums">
        {{ enabled
          ? t('common.autoRefresh.countdown', { seconds: countdown })
          : t('common.autoRefresh.title')
        }}
      </span>
    </button>

    <div
      v-if="showDropdown"
      :id="menuId"
      ref="menuRef"
      role="menu"
      :aria-label="t('common.autoRefresh.title')"
      class="dropdown absolute right-0 z-20 mt-2 w-48 p-1.5"
    >
      <div>
        <button
          type="button"
          role="menuitemcheckbox"
          :aria-checked="enabled"
          class="btn btn-ghost w-full justify-between text-left"
          @click="handleEnabledChange"
        >
          <span>{{ t('common.autoRefresh.enable') }}</span>
          <Icon v-if="enabled" name="check" size="sm" class="shrink-0 text-primary-500" />
        </button>
        <div role="separator" class="my-1 border-t border-line"></div>
        <button
          v-for="sec in intervals"
          :key="sec"
          type="button"
          role="menuitemradio"
          :aria-checked="intervalSeconds === sec"
          class="btn btn-ghost w-full justify-between text-left"
          @click="handleIntervalChange(sec)"
        >
          <span>{{ t('common.autoRefresh.seconds', { n: sec }) }}</span>
          <Icon v-if="intervalSeconds === sec" name="check" size="sm" class="shrink-0 text-primary-500" />
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, getCurrentInstance, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{
  enabled: boolean
  intervalSeconds: number
  countdown: number
  intervals: readonly number[]
}>()

const emit = defineEmits<{
  (e: 'update:enabled', value: boolean): void
  (e: 'update:interval', value: number): void
}>()

const { t } = useI18n()
const showDropdown = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const triggerRef = ref<HTMLButtonElement | null>(null)
const menuRef = ref<HTMLElement | null>(null)

const menuId = `auto-refresh-menu-${getCurrentInstance()?.uid ?? 0}`

function focusFirstItem() {
  nextTick(() => menuRef.value?.querySelector<HTMLElement>('[role^="menuitem"]')?.focus())
}

function openDropdown() {
  if (!showDropdown.value) {
    showDropdown.value = true
  }
  focusFirstItem()
}

function closeDropdown(restoreFocus = false) {
  showDropdown.value = false
  if (restoreFocus) nextTick(() => triggerRef.value?.focus())
}

function toggleDropdown() {
  showDropdown.value ? closeDropdown() : openDropdown()
}

function handleEnabledChange() {
  emit('update:enabled', !props.enabled)
  closeDropdown(true)
}

function handleIntervalChange(seconds: number) {
  emit('update:interval', seconds)
  closeDropdown(true)
}

function handleClickOutside(event: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    closeDropdown()
  }
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && showDropdown.value) {
    event.preventDefault()
    closeDropdown(true)
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  document.addEventListener('keydown', handleKeydown)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', handleKeydown)
})
</script>
