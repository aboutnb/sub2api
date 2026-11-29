<template>
  <label class="flex min-h-11 min-w-0 cursor-pointer items-center gap-2">
    <span class="text-sm text-ink-muted">{{ label }}</span>
    <Toggle
      :model-value="checked"
      :aria-label="label"
      @update:model-value="emit('toggle')"
    />
  </label>
</template>

<script setup lang="ts">
import Toggle from '@/components/common/Toggle.vue'

defineProps<{ label: string; checked: boolean }>()
const emit = defineEmits<{ toggle: [] }>()
</script>
