<template>
  <div class="mt-5 grid grid-cols-2 gap-4">
    <div
      class="min-w-0"
    >
      <div
        class="flex items-start gap-1.5 text-xs leading-relaxed text-ink-muted"
      >
        <Icon :name="primaryIcon" size="xs" />
        <span>{{ primaryLabel }}</span>
      </div>
      <div class="mt-2 break-words text-lg font-semibold tabular-nums text-ink-strong">
        {{ primaryValue }}<span class="text-xs font-normal text-ink-muted ml-0.5">{{ primaryUnit }}</span>
      </div>
    </div>
    <div
      class="min-w-0"
    >
      <div
        class="flex items-start gap-1.5 text-xs leading-relaxed text-ink-muted"
      >
        <Icon :name="secondaryIcon" size="xs" />
        <span>{{ secondaryLabel }}</span>
      </div>
      <div class="mt-2 break-words text-lg font-semibold tabular-nums text-ink-strong">
        {{ secondaryValue }}<span class="text-xs font-normal text-ink-muted ml-0.5">{{ secondaryUnit }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import Icon from '@/components/icons/Icon.vue'

defineProps<{
  primaryLabel: string
  primaryValue: string
  primaryUnit: string
  primaryIcon: 'bolt' | 'globe' | 'clock' | 'link'
  secondaryLabel: string
  secondaryValue: string
  secondaryUnit: string
  secondaryIcon: 'bolt' | 'globe' | 'clock' | 'link'
}>()
</script>
