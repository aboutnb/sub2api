<template>
  <div class="text-sm tabular-nums">
    <div class="flex flex-wrap items-center gap-1.5">
      <span class="text-ink-muted dark:text-ink-muted">{{ t('admin.users.today') }}:</span>
      <span class="font-medium text-ink-strong dark:text-white">${{ today.toFixed(4) }}</span>
      <HelpTooltip
        v-if="hasBreakdown"
        :content="t('admin.users.platformBreakdown')"
        width-class="w-80"
        trigger="click"
        class="!ml-0"
      >
        <div class="mb-2 flex flex-wrap items-center justify-between gap-2 border-b border-line pb-2 text-xs text-ink-muted">
          <span>{{ t('admin.users.platformBreakdown') }}</span>
          <span>{{ t('admin.users.today') }} / {{ t('admin.users.total') }}</span>
        </div>
        <dl class="space-y-2 tabular-nums">
          <div
            v-for="item in sortedBreakdown"
            :key="item.platform"
            class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1"
            :class="{ 'text-ink-muted': item.isOther }"
          >
            <dt class="min-w-0 break-words capitalize">
              {{ item.isOther ? t('admin.users.platformOther') : platformLabel(item.platform) }}
            </dt>
            <dd class="ml-auto break-all text-right">
              ${{ item.today_actual_cost.toFixed(4) }}
              <span class="mx-1 text-ink-muted">/</span>
              ${{ item.total_actual_cost.toFixed(4) }}
            </dd>
          </div>
        </dl>
      </HelpTooltip>
    </div>
    <div class="mt-0.5 flex flex-wrap items-center gap-1.5">
      <span class="text-ink-muted dark:text-ink-muted">{{ t('admin.users.total') }}:</span>
      <span class="font-medium text-ink-strong dark:text-white">${{ total.toFixed(4) }}</span>
    </div>

  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import type { PlatformUsage } from '@/api/admin/dashboard'

const props = defineProps<{
  today: number
  total: number
  byPlatform?: PlatformUsage[]
}>()

const { t } = useI18n()

// 与 UserDashboardStats 保持一致：把"总值 - 各平台之和"的差作为"其他"行展示，
// 避免 tooltip 内各平台费用加总与列首总值对不上。
const OTHER_THRESHOLD = 0.0001

interface BreakdownRow {
  platform: string
  today_actual_cost: number
  total_actual_cost: number
  isOther?: boolean
}

const sortedBreakdown = computed<BreakdownRow[]>(() => {
  const list = props.byPlatform ?? []
  const rows: BreakdownRow[] = [...list]
    .sort((a, b) => b.total_actual_cost - a.total_actual_cost)
    .map((p) => ({ ...p }))

  const sumTotal = rows.reduce((s, r) => s + r.total_actual_cost, 0)
  const sumToday = rows.reduce((s, r) => s + r.today_actual_cost, 0)
  const diffTotal = Math.max(0, props.total - sumTotal)
  const diffToday = Math.max(0, props.today - sumToday)
  if (diffTotal > OTHER_THRESHOLD || diffToday > OTHER_THRESHOLD) {
    rows.push({
      platform: '__other__',
      today_actual_cost: diffToday,
      total_actual_cost: diffTotal,
      isOther: true
    })
  }
  return rows
})

const hasBreakdown = computed(() => sortedBreakdown.value.length > 0)

const PLATFORM_LABELS: Record<string, string> = {
  anthropic: 'Claude',
  openai: 'OpenAI',
  gemini: 'Gemini',
  antigravity: 'Antigravity',
  grok: 'Grok',
  kimi: 'Kimi',
  zhipu: 'Zhipu GLM',
  deepseek: 'DeepSeek',
  minimax: 'MiniMax',
}

function platformLabel(platform: string): string {
  return PLATFORM_LABELS[platform] ?? platform
}
</script>
