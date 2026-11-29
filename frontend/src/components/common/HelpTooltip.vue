<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useTemplateRef, nextTick, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  content?: string
  trigger?: 'hover' | 'click'
  widthClass?: string
}>(), {
  trigger: 'hover',
  widthClass: 'w-64',
})

const show = ref(false)
const tooltipId = useId()
const placement = ref<'above' | 'below'>('above')
const triggerRef = useTemplateRef<HTMLElement>('trigger')
const tooltipRef = useTemplateRef<HTMLElement>('tooltip')
const tooltipStyle = ref({ top: '0px', left: '0px' })

function openTooltip() {
  show.value = true
  nextTick(updatePosition)
}

function closeTooltip() {
  show.value = false
}

function dismissTooltip() {
  triggerRef.value?.focus()
  closeTooltip()
}

function onEnter() {
  if (props.trigger !== 'hover') return
  openTooltip()
}

function isInside(container: HTMLElement | null, target: EventTarget | null): boolean {
  return target instanceof Node && !!container?.contains(target)
}

// 悬停模式下指针在触发图标与提示框之间往返时保持打开，便于选中提示里的文字。
function onLeave(event: MouseEvent) {
  if (props.trigger !== 'hover') return
  if (isInside(tooltipRef.value, event.relatedTarget)) return
  closeTooltip()
}

function onTooltipLeave(event: MouseEvent) {
  if (props.trigger !== 'hover') return
  if (isInside(triggerRef.value, event.relatedTarget)) return
  closeTooltip()
}

function onClick(event: MouseEvent) {
  if (props.trigger !== 'click') return
  event.stopPropagation()
  if (show.value) {
    closeTooltip()
    return
  }
  openTooltip()
}

function onKeyboardActivate() {
  if (props.trigger !== 'click') return
  if (show.value) {
    closeTooltip()
    return
  }
  openTooltip()
}

function onFocus() {
  if (props.trigger === 'hover') openTooltip()
}

function onBlur() {
  if (props.trigger === 'hover') closeTooltip()
}

function onDocumentClick(event: MouseEvent) {
  if (props.trigger !== 'click' || !show.value) return
  const target = event.target as Node | null
  if (!target) return
  if (triggerRef.value?.contains(target) || tooltipRef.value?.contains(target)) return
  closeTooltip()
}

function onDocumentKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && show.value) {
    if (isInside(tooltipRef.value, document.activeElement)) dismissTooltip()
    else closeTooltip()
  }
}

function onViewportChange() {
  if (!show.value) return
  updatePosition()
}

function updatePosition() {
  const el = triggerRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  const bounds = tooltipRef.value?.getBoundingClientRect()
  const width = bounds?.width || 256
  const height = bounds?.height || 0
  const margin = 8
  placement.value = rect.top >= height + margin * 2 ? 'above' : 'below'
  const top = placement.value === 'above' ? rect.top - height - margin : rect.bottom + margin
  tooltipStyle.value = {
    top: `${Math.max(margin, Math.min(top, window.innerHeight - height - margin))}px`,
    left: `${Math.max(margin, Math.min(rect.left + rect.width / 2 - width / 2, window.innerWidth - width - margin))}px`,
  }
}

onMounted(() => {
  document.addEventListener('click', onDocumentClick, true)
  document.addEventListener('keydown', onDocumentKeydown)
  window.addEventListener('resize', onViewportChange)
  window.addEventListener('scroll', onViewportChange, true)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocumentClick, true)
  document.removeEventListener('keydown', onDocumentKeydown)
  window.removeEventListener('resize', onViewportChange)
  window.removeEventListener('scroll', onViewportChange, true)
})
</script>

<template>
  <div
    ref="trigger"
    class="help-tooltip-trigger group relative ml-1 inline-flex min-h-8 min-w-8 items-center justify-center rounded align-middle focus-visible:outline focus-visible:outline-2 focus-visible:outline-primary-500"
    role="button"
    tabindex="0"
    :aria-label="content || t('common.more')"
    :aria-describedby="show ? tooltipId : undefined"
    :aria-expanded="props.trigger === 'click' ? show : undefined"
    @mouseenter="onEnter"
    @mouseleave="onLeave"
    @click="onClick"
    @focus="onFocus"
    @blur="onBlur"
    @keydown.enter.prevent="onKeyboardActivate"
    @keydown.space.prevent="onKeyboardActivate"
  >
    <!-- Trigger Icon -->
    <slot name="trigger">
      <svg
        class="h-4 w-4 cursor-help text-ink-muted transition-colors group-hover:text-primary-600 dark:text-ink-muted dark:group-hover:text-primary-300"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
        stroke-width="2"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
        />
      </svg>
    </slot>

    <!-- Teleport to body to escape modal overflow clipping -->
    <Teleport to="body">
      <!-- before: 伪元素向下延伸一段透明区域，盖住提示框与触发图标之间的空隙，让指针能连续移入提示框。 -->
      <div
        ref="tooltip"
        :id="tooltipId"
        v-show="show"
        role="tooltip"
        :class="[
          'fixed z-[99999] max-w-[calc(100vw-1rem)] rounded-lg border border-line bg-surface p-3 text-xs leading-relaxed text-ink selection:bg-primary-200 selection:text-ink-strong before:absolute before:inset-x-0 before:h-3',
          placement === 'above' ? 'before:top-full' : 'before:bottom-full',
          props.widthClass,
        ]"
        :style="tooltipStyle"
        @mouseleave="onTooltipLeave"
      >
        <button
          v-if="props.trigger === 'click'"
          type="button"
          class="btn btn-ghost btn-icon absolute right-1 top-1"
          :aria-label="t('common.close')"
          @click.stop="dismissTooltip"
        >
          <Icon name="x" size="sm" />
        </button>
        <div class="max-h-[calc(100vh-3rem)] overflow-auto break-words" :class="{ 'help-tooltip-click-content': props.trigger === 'click' }">
          <slot>{{ content }}</slot>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.help-tooltip-click-content {
  min-height: calc(var(--av-button-height, 36px) - 8px);
  padding-right: var(--av-button-height, 36px);
}

@media (pointer: coarse) {
  .help-tooltip-trigger { min-width: 44px; min-height: 44px; }
}
</style>
