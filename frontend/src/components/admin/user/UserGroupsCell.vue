<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import { getFloatingPanelPosition } from '@/utils/floatingPanel'

type GroupSummary = { id: number; name: string }
const props = defineProps<{ exclusive: GroupSummary[]; publicGroups: GroupSummary[] }>()
const emit = defineEmits<{ replace: [group: GroupSummary] }>()
const { t } = useI18n()
const panelId = useId()
const trigger = ref<HTMLButtonElement | null>(null)
const panel = ref<HTMLElement | null>(null)
const open = ref(false)
const position = ref(getFloatingPanelPosition({ top: 0, right: 0, bottom: 0 }, 320, 640))
const panelStyle = computed(() => ({
  top: position.value.top === null ? undefined : `${position.value.top}px`,
  bottom: position.value.bottom === null ? undefined : `${position.value.bottom}px`,
  left: `${position.value.left}px`,
  width: `${position.value.width}px`,
  maxHeight: `${position.value.maxHeight}px`,
}))

function contains(target: EventTarget | null) {
  return target instanceof Node && (trigger.value?.contains(target) || panel.value?.contains(target))
}

function reposition(event?: Event) {
  if (event?.target instanceof Node && panel.value?.contains(event.target)) return
  if (!trigger.value?.isConnected) return close()
  position.value = getFloatingPanelPosition(trigger.value.getBoundingClientRect(), window.innerWidth, window.innerHeight)
}

function outside(event: Event) {
  if (!contains(event.target)) close()
}

function escape(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    event.preventDefault()
    close(true)
  }
}

function close(restoreFocus = false) {
  open.value = false
  document.removeEventListener('pointerdown', outside)
  document.removeEventListener('focusin', outside)
  document.removeEventListener('keydown', escape)
  window.removeEventListener('resize', reposition)
  window.removeEventListener('scroll', reposition, true)
  if (restoreFocus) trigger.value?.focus()
}

async function toggle() {
  if (open.value) return close(true)
  reposition()
  open.value = true
  document.addEventListener('pointerdown', outside)
  document.addEventListener('focusin', outside)
  document.addEventListener('keydown', escape)
  window.addEventListener('resize', reposition)
  window.addEventListener('scroll', reposition, true)
  await nextTick()
  if (open.value) panel.value?.querySelector<HTMLButtonElement>('button')?.focus()
}

function replace(group: GroupSummary) {
  close(true)
  emit('replace', group)
}

onBeforeUnmount(() => close())
</script>

<template>
  <div class="flex flex-col items-start gap-1 text-xs">
    <button
      v-if="props.exclusive.length"
      ref="trigger"
      type="button"
      class="btn btn-ghost"
      :aria-expanded="open"
      :aria-controls="open ? panelId : undefined"
      aria-haspopup="dialog"
      @click.stop="toggle"
    >
      <Icon name="shield" size="xs" class="shrink-0 text-primary-600 dark:text-primary-300" />
      <span class="font-medium tabular-nums">{{ props.exclusive.length }}</span>
      <span>{{ t('admin.users.exclusiveLabel') }}</span>
      <Icon name="chevronDown" size="xs" class="text-ink-muted" />
    </button>
    <HelpTooltip
      v-if="props.publicGroups.length"
      class="!ml-0"
      :content="t('admin.users.publicLabel')"
    >
      <template #trigger>
        <span class="inline-flex items-center gap-1.5 text-xs text-ink">
          <Icon name="globe" size="xs" class="shrink-0 text-ink-muted" />
          <span class="font-medium tabular-nums">{{ props.publicGroups.length }}</span>
          <span>{{ t('admin.users.publicLabel') }}</span>
        </span>
      </template>
      <ul class="space-y-1.5 whitespace-normal">
        <li v-for="group in props.publicGroups" :key="group.id">{{ group.name }}</li>
      </ul>
    </HelpTooltip>
    <span v-if="!props.exclusive.length && !props.publicGroups.length" class="text-ink-muted">-</span>
    <Teleport to="body">
      <div
        v-if="open"
        :id="panelId"
        ref="panel"
        role="dialog"
        :aria-labelledby="`${panelId}-title`"
        class="workspace-options fixed z-[9999] overflow-y-auto overscroll-contain text-sm text-ink"
        :style="panelStyle"
        @click.stop
      >
        <p :id="`${panelId}-title`" class="px-3 py-2 text-xs text-ink-muted">
          {{ t('admin.users.clickToReplace') }}
        </p>
        <button
          v-for="group in props.exclusive"
          :key="group.id"
          type="button"
          class="workspace-option flex w-full items-center text-left"
          @click="replace(group)"
        >
          <Icon name="swap" size="sm" class="shrink-0 text-primary-600 dark:text-primary-300" />
          <span class="min-w-0 whitespace-normal [overflow-wrap:anywhere]">{{ group.name }}</span>
        </button>
      </div>
    </Teleport>
  </div>
</template>
