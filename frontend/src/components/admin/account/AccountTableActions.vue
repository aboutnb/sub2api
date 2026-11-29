<template>
  <div class="flex min-w-0 flex-wrap items-center gap-2">
    <slot name="before"></slot>
    <button type="button" @click="$emit('refresh')" :disabled="loading" class="btn btn-ghost btn-icon" :aria-label="t('common.refresh')" :title="t('common.refresh')">
      <Icon name="refresh" size="md" :class="[loading ? 'animate-spin' : '']" />
    </button>
    <slot name="after"></slot>
    <slot name="beforeCreate"></slot>
    <button type="button" @click="$emit('create')" class="btn btn-primary"><Icon name="plus" size="sm" />{{ t('admin.accounts.createAccount') }}</button>
    <slot name="afterCreate"></slot>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

defineProps(['loading'])
defineEmits(['refresh', 'create'])

const { t } = useI18n()
</script>
