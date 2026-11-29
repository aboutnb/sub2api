<template>
  <nav :aria-label="t('accountOps.smartTitle')" class="module-navigation mb-5 flex flex-wrap gap-2">
    <div v-for="item in items" :key="item.path" class="flex items-center">
      <RouterLink :to="item.path" :aria-current="route.path === item.path ? 'page' : undefined" class="px-3 py-2 text-sm transition-colors">{{ t(item.label) }}</RouterLink>
    </div>
  </nav>
</template>
<script setup lang="ts">
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
const { t } = useI18n(), route = useRoute()
const items = [
  { path: '/admin/priority-scheduling', label: 'priorityScheduling.title' },
  { path: '/admin/channel-operations', label: 'channelOps.title' },
  { path: '/admin/profit-operations', label: 'profitOps.title' },
]
</script>
