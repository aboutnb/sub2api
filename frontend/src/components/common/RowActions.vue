<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { getFloatingPanelPosition } from '@/utils/floatingPanel'

defineProps<{ label?: string }>()
const { t } = useI18n()
const id = useId()
const open = ref(false)
const trigger = ref<HTMLButtonElement>()
const panel = ref<HTMLElement>()
const position = ref({ top: 0 as number | null, bottom: null as number | null, left: 0, width: 208, maxHeight: 300 })
const style = computed(() => Object.fromEntries(Object.entries(position.value).map(([key, value]) => [key, value == null ? undefined : `${value}px`])))

function close(restore = false) {
  open.value = false
  document.removeEventListener('pointerdown', outside)
  document.removeEventListener('focusin', outside)
  window.removeEventListener('resize', dismiss)
  window.removeEventListener('scroll', onScroll, true)
  if (restore) trigger.value?.focus({ preventScroll: true })
}
function dismiss() { close() }
function outside(event: Event) {
  const node = event.target as Node
  if (!trigger.value?.contains(node) && !panel.value?.contains(node)) close()
}
function onScroll(event: Event) {
  if (!(event.target instanceof Node) || !panel.value?.contains(event.target)) close()
}
async function toggle() {
  if (open.value) return close(true)
  if (!trigger.value) return
  position.value = getFloatingPanelPosition(trigger.value.getBoundingClientRect(), window.innerWidth, window.innerHeight, { maxWidth: 208 })
  open.value = true
  await nextTick()
  if (!open.value || !trigger.value?.isConnected) return
  panel.value?.querySelector<HTMLButtonElement>('button:not(:disabled)')?.focus({ preventScroll: true })
  document.addEventListener('pointerdown', outside)
  document.addEventListener('focusin', outside)
  window.addEventListener('resize', dismiss)
  window.addEventListener('scroll', onScroll, true)
}
function select(event: MouseEvent) {
  if ((event.target as Element).closest('button:not(:disabled)')) close(true)
}
onBeforeUnmount(() => close())
</script>

<template>
  <button ref="trigger" type="button" class="btn btn-ghost btn-sm"
    :aria-label="label || t('common.more')" :aria-expanded="open" :aria-controls="id" @click="toggle">
    <Icon name="chevronDown" size="sm" />
    {{ t('common.more') }}
  </button>
  <Teleport to="body">
    <div v-show="open" :id="id" ref="panel" role="group" :aria-label="label || t('common.more')"
      class="workspace-options row-actions-panel fixed z-[9999] overflow-y-auto overscroll-contain"
      :style="style" @keydown.esc.stop.prevent="close(true)" @click.capture="select">
      <slot />
    </div>
  </Teleport>
</template>

<style scoped>
.row-actions-panel :deep(button) {
  display: flex;
  width: 100%;
  min-height: var(--av-button-height);
  flex-direction: row;
  align-items: center;
  justify-content: flex-start;
  gap: 8px;
  padding: 7px 12px;
  border: 1px solid transparent;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 500;
  line-height: 20px;
  box-shadow: none;
  text-align: left;
  white-space: normal;
  overflow-wrap: anywhere;
}
.row-actions-panel :deep(button svg) {
  width: 18px;
  height: 18px;
  margin: 0;
  flex-shrink: 0;
}
</style>
