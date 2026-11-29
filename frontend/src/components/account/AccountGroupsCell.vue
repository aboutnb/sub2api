<template>
  <div v-if="groups && groups.length > 0" class="relative max-w-56">
    <!-- 限制列宽但不裁切行高，完整显示分组名称和 +N 按钮 -->
    <div class="flex flex-wrap items-center gap-1">
      <GroupBadge
        v-for="group in displayGroups"
        :key="group.id"
        :name="group.name"
        :platform="group.platform"
        :subscription-type="group.subscription_type"
        :rate-multiplier="group.rate_multiplier"
        :show-rate="false"
        :truncate="false"
        class="min-w-0 max-w-full"
      />
      <!-- 更多数量徽章 -->
      <button
        v-if="hiddenCount > 0"
        ref="moreButtonRef"
        type="button"
        :aria-label="t('admin.accounts.groupCountTotal', { count: groups.length })"
        :aria-expanded="showPopover"
        :aria-controls="popoverId"
        @click.stop="togglePopover"
        class="btn btn-ghost btn-sm text-xs"
      >
        <span>+{{ hiddenCount }}</span>
      </button>
    </div>

    <!-- Popover 显示完整列表 -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition-opacity duration-150 motion-reduce:transition-none"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-active-class="transition-opacity duration-100 motion-reduce:transition-none"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div
          v-if="showPopover"
          ref="popoverRef"
          :id="popoverId"
          role="region"
          :aria-label="t('admin.accounts.groupCountTotal', { count: groups.length })"
          class="workspace-options fixed z-50 overflow-y-auto"
          :style="popoverStyle"
        >
          <div class="sticky top-0 flex items-center justify-between gap-2 bg-surface px-2 pb-1">
            <span class="text-xs font-medium text-ink-muted dark:text-ink-muted">
              {{ t('admin.accounts.groupCountTotal', { count: groups.length }) }}
            </span>
            <button
              ref="closeButtonRef"
              type="button"
              :aria-label="t('common.close')"
              @click="closePopover(true)"
              class="btn btn-ghost btn-icon btn-sm shrink-0"
            >
              <svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
          <div class="flex flex-wrap items-center gap-1.5 p-2">
            <GroupBadge
              v-for="group in groups"
              :key="group.id"
              :name="group.name"
              :platform="group.platform"
              :subscription-type="group.subscription_type"
              :rate-multiplier="group.rate_multiplier"
              :show-rate="false"
              :truncate="false"
              class="min-w-0 max-w-full"
            />
          </div>
        </div>
      </Transition>
    </Teleport>

  </div>
  <span v-else class="text-sm text-ink-muted dark:text-ink-muted">-</span>
</template>

<script setup lang="ts">
import { ref, computed, nextTick, useId, watch, onMounted, onUnmounted } from 'vue'
import { onClickOutside } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import GroupBadge from '@/components/common/GroupBadge.vue'
import type { Group } from '@/types'
import { getFloatingPanelPosition } from '@/utils/floatingPanel'

interface Props {
  groups: Group[] | null | undefined
  maxDisplay?: number
}

const props = withDefaults(defineProps<Props>(), {
  maxDisplay: 4
})

const { t } = useI18n()

const moreButtonRef = ref<HTMLElement | null>(null)
const popoverRef = ref<HTMLElement | null>(null)
const showPopover = ref(false)
const closeButtonRef = ref<HTMLButtonElement | null>(null)
const popoverId = useId()
const popoverStyle = ref<Record<string, string>>({})

function updatePosition() {
  if (!showPopover.value || !moreButtonRef.value) return
  const position = getFloatingPanelPosition(
    moreButtonRef.value.getBoundingClientRect(), window.innerWidth, window.innerHeight,
    { maxWidth: 384, viewportPadding: 8 }
  )
  popoverStyle.value = {
    top: position.top === null ? 'auto' : `${position.top}px`,
    bottom: position.bottom === null ? 'auto' : `${position.bottom}px`,
    left: `${position.left}px`,
    width: `${position.width}px`,
    maxHeight: `${position.maxHeight}px`,
  }
}

function closePopover(restoreFocus = false) {
  showPopover.value = false
  if (restoreFocus) moreButtonRef.value?.focus()
}

async function togglePopover() {
  if (showPopover.value) {
    closePopover()
    return
  }
  showPopover.value = true
  updatePosition()
  await nextTick()
  closeButtonRef.value?.focus()
}

onClickOutside(popoverRef, () => closePopover(), { ignore: [moreButtonRef] })

// 显示的分组（最多显示 maxDisplay 个）
const displayGroups = computed(() => {
  if (!props.groups) return []
  if (props.groups.length <= props.maxDisplay) {
    return props.groups
  }
  // 留一个位置给 +N 按钮
  return props.groups.slice(0, props.maxDisplay - 1)
})

// 隐藏的数量
const hiddenCount = computed(() => {
  if (!props.groups) return 0
  if (props.groups.length <= props.maxDisplay) return 0
  return props.groups.length - (props.maxDisplay - 1)
})

watch(hiddenCount, (count) => {
  if (!count) closePopover()
})

// 关闭 popover 的键盘事件
const handleKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape' && showPopover.value) {
    closePopover(true)
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
  window.addEventListener('resize', updatePosition)
  window.addEventListener('scroll', updatePosition, true)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  window.removeEventListener('resize', updatePosition)
  window.removeEventListener('scroll', updatePosition, true)
})
</script>
