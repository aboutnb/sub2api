<template>
  <section class="min-w-0 space-y-4 border-t border-line pt-5" data-testid="qq-push-tracking">
    <h2 class="text-lg font-semibold">{{ t('qqbot.pushTracking.title') }}</h2>
    <p class="text-sm text-ink-muted">{{ t('qqbot.pushTracking.help') }}</p>
    <p v-if="!states.length" class="text-sm text-ink-muted">{{ t('qqbot.pushTracking.empty') }}</p>
    <ul class="divide-y divide-line text-sm">
      <li v-for="state in states" :key="`${state.group_id}:${state.event_type}`" class="flex flex-wrap justify-between gap-2 py-3">
        <span class="min-w-0 break-all">{{ names[state.group_id] || state.group_id || t('qqbot.pushTracking.unscoped') }}</span>
        <span>{{ label(state) }}</span>
        <time class="text-ink-muted">{{ new Date(state.occurred_at || state.received_at).toLocaleString() }}</time>
      </li>
    </ul>
    <details v-if="events.length" class="text-sm">
      <summary class="cursor-pointer py-2">{{ t('qqbot.pushTracking.history') }}</summary>
      <ul class="divide-y divide-line"><li v-for="(event, index) in events" :key="index" class="flex flex-wrap gap-x-4 gap-y-1 py-2 break-all"><time>{{ new Date(event.received_at).toLocaleString() }}</time><span>{{ names[event.group_id] || event.group_id || t('qqbot.pushTracking.unscoped') }}</span><span>{{ label(event) }}</span><code class="text-xs text-ink-muted">{{ event.event_type }}</code></li></ul>
    </details>
  </section>
</template>
<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { QQPushEvent } from '@/api/qqbot'
withDefaults(defineProps<{ states?: QQPushEvent[]; events?: QQPushEvent[]; names?: Record<string, string> }>(), { states: () => [], events: () => [], names: () => ({}) })
const { t } = useI18n()
function label(event: QQPushEvent) {
  const key = event.event_type === 'SUBSCRIBE_MESSAGE_STATUS' ? 'subscription' : !event.occurred_at ? 'unknown' : event.event_type === 'GROUP_MSG_RECEIVE' ? 'allowed' : event.event_type === 'GROUP_MSG_REJECT' ? 'rejected' : 'unknown'
  return t(`qqbot.pushTracking.${key}`)
}
</script>
