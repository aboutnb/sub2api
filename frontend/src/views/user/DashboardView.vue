<template>
  <AppLayout>
    <div class="dashboard-workspace">
      <div v-if="loading" class="flex items-center justify-center py-12"><LoadingSpinner /></div>
      <template v-else-if="stats">
        <UserDashboardStats :stats="stats" :balance="user?.balance || 0" :is-simple="authStore.isSimpleMode" :platform-quotas="platformQuotas">
          <UserDashboardCharts v-model:startDate="startDate" v-model:endDate="endDate" v-model:granularity="granularity" :loading="loadingCharts" :trend="trendData" :models="modelStats" @dateRangeChange="loadCharts" @granularityChange="loadCharts" @refresh="refreshAll" />
          <template #recent><UserDashboardRecentUsage :data="recentUsage" :loading="loadingUsage" /></template>
          <template #actions><UserDashboardQuickActions /></template>
        </UserDashboardStats>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'; import { useAuthStore } from '@/stores/auth'; import { usageAPI, type UserDashboardStats as UserStatsType } from '@/api/usage'
import AppLayout from '@/components/layout/AppLayout.vue'; import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'; import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'; import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'
import type { UsageLog, TrendDataPoint, ModelStat, PlatformQuotaItem } from '@/types'
import { getMyPlatformQuotas } from '@/api/user'
import { formatDateLocalInput } from '@/utils/format'

const authStore = useAuthStore(); const user = computed(() => authStore.user)
const stats = ref<UserStatsType | null>(null); const loading = ref(false); const loadingUsage = ref(false); const loadingCharts = ref(false)
const trendData = ref<TrendDataPoint[]>([]); const modelStats = ref<ModelStat[]>([]); const recentUsage = ref<UsageLog[]>([])
const platformQuotas = ref<PlatformQuotaItem[] | null>(null)

const startDate = ref(formatDateLocalInput(new Date(Date.now() - 6 * 86400000))); const endDate = ref(formatDateLocalInput(new Date())); const granularity = ref('day')

const loadStats = async () => { loading.value = true; try { await authStore.refreshUser(); stats.value = await usageAPI.getDashboardStats() } catch (error) { console.error('Failed to load dashboard stats:', error) } finally { loading.value = false } }
const loadCharts = async () => { loadingCharts.value = true; try { const res = await Promise.all([usageAPI.getDashboardTrend({ start_date: startDate.value, end_date: endDate.value, granularity: granularity.value as any }), usageAPI.getDashboardModels({ start_date: startDate.value, end_date: endDate.value })]); trendData.value = res[0].trend || []; modelStats.value = res[1].models || [] } catch (error) { console.error('Failed to load charts:', error) } finally { loadingCharts.value = false } }
const loadRecent = async () => { loadingUsage.value = true; try { const res = await usageAPI.getByDateRange(startDate.value, endDate.value); recentUsage.value = res.items.slice(0, 5) } catch (error) { console.error('Failed to load recent usage:', error) } finally { loadingUsage.value = false } }
const loadPlatformQuotas = async () => { try { const data = await getMyPlatformQuotas(); platformQuotas.value = data.platform_quotas ?? [] } catch (error) { console.warn('Failed to load platform quotas:', error); platformQuotas.value = [] } }
const refreshAll = () => { loadStats(); loadCharts(); loadRecent(); loadPlatformQuotas() }

onMounted(() => { refreshAll() })
</script>

<style scoped>
.dashboard-workspace { display: grid; gap: 24px; min-width: 0; width: 100%; container-type: inline-size; }
.dashboard-workspace :deep(.dashboard-metrics) { display: grid; gap: 20px; }
.dashboard-workspace :deep(.dashboard-metrics > *) { margin-block: 0; }
.dashboard-workspace :deep(.dashboard-primary) { gap: 0; background: var(--av-color-bg-surface); border: 1px solid var(--av-panel-line); border-radius: 16px; padding: 0; overflow: hidden; }
.dashboard-workspace :deep(.dashboard-primary > .card) { background: transparent; border: 0; border-radius: 0; padding: 24px; box-shadow: none; }
.dashboard-workspace :deep(.dashboard-primary > .card + .card) { border-left: 1px solid var(--av-divider); }
.dashboard-workspace :deep(.dashboard-primary .text-xl) { font-size: 23px; line-height: 1.3; letter-spacing: -.025em; }
.dashboard-workspace :deep(.dashboard-primary .h-11),
.dashboard-workspace :deep(.dashboard-secondary .h-11) { width: 24px; height: 24px; }
.dashboard-workspace :deep(.dashboard-primary svg),
.dashboard-workspace :deep(.dashboard-secondary svg) { color: var(--av-color-brand-primary); stroke-width: 1.5; }
.dashboard-workspace :deep(.dashboard-secondary) { gap: 0; padding: 0; background: var(--av-color-bg-surface); border: 1px solid var(--av-panel-line); border-radius: 16px; overflow: hidden; }
.dashboard-workspace :deep(.dashboard-secondary > .card) { background: transparent; border: 0; padding: 20px 24px; border-radius: 0; box-shadow: none; }
.dashboard-workspace :deep(.dashboard-secondary > .card + .card) { border-left: 1px solid var(--av-divider); }
.dashboard-workspace :deep(.dashboard-secondary .text-xl) { font-size: 18px; }
.dashboard-workspace :deep(.dashboard-platforms) { background: transparent; border: 0; padding: 8px 0 0; border-radius: 0; }
.dashboard-workspace :deep(.dashboard-platforms > .grid) { grid-template-columns: repeat(auto-fill, minmax(min(100%, 260px), 1fr)); gap: 24px; align-items: start; }
.dashboard-workspace :deep(.dashboard-quick-access section) { background: transparent; border: 0; border-radius: 0; box-shadow: none; }
.dashboard-workspace :deep(.dashboard-quick-access section > div:first-child) { border: 0; padding: 0 0 8px; }
.dashboard-workspace :deep(.dashboard-quick-access h2) { font-size: 12px; font-weight: 500; color: var(--av-color-text-muted); }
.dashboard-workspace :deep(.dashboard-quick-access section > div:last-child) { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 8px; padding: 4px 0 0; }
.dashboard-workspace :deep(.dashboard-quick-access button) { min-height: 72px; margin: 0; padding: 16px; background: var(--av-color-bg-surface); border: 1px solid var(--av-panel-line); border-radius: 12px; }
.dashboard-workspace :deep(.dashboard-quick-access button:hover) { background: var(--av-color-bg-surface-muted); }
.dashboard-workspace :deep(.dashboard-quick-access button .h-11) { width: 24px; height: 24px; }
.dashboard-workspace :deep(.dashboard-quick-access svg) { color: var(--av-color-brand-primary); stroke-width: 1.5; }
.dashboard-workspace :deep(.dashboard-platforms article) { border-radius: 0; background: transparent; border-top: 1px solid var(--av-color-border-default); padding: 16px 0 0; }
.dashboard-workspace :deep(.dashboard-platforms article > dl) { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
.dashboard-workspace :deep(.dashboard-platforms article > dl > div) { display: grid; gap: 6px; margin: 0; }
.dashboard-workspace :deep(.dashboard-bottom section) { background: transparent; border: 0; border-radius: 0; }
.dashboard-workspace :deep(.dashboard-bottom section > div:first-child) { padding: 0 0 16px; border: 0; }
.dashboard-workspace :deep(.dashboard-bottom section > div:nth-child(2)) { padding: 0; }
.dashboard-workspace :deep(.dashboard-bottom h2) { font-size: 16px; font-weight: 600; }
.dashboard-workspace :deep(.dashboard-bottom article) { background: transparent; border-radius: 0; border-bottom: 1px solid rgb(var(--av-rgb-border-default) / .5); padding: 10px 0; }
.dashboard-workspace :deep(.dashboard-bottom article .h-11) { width: 28px; height: 28px; }
.dashboard-workspace :deep(.dashboard-bottom button) { min-height: 64px; padding: 10px 0; }
.dashboard-workspace :deep(.dashboard-bottom button .h-11) { width: 30px; height: 30px; }
.dashboard-workspace :deep(.dashboard-bottom svg) { color: var(--av-color-brand-primary); stroke-width: 1.5; }
.dashboard-workspace :deep(.dashboard-bottom .badge) { background: transparent; border: 0; color: inherit; font-weight: 400; }
@media (max-width: 639px) {
  .dashboard-workspace :deep(.dashboard-quick-access section > div:last-child) { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
  .dashboard-workspace :deep(.dashboard-quick-access button) { gap: 8px; padding: 10px 8px; }
  .dashboard-workspace :deep(.dashboard-quick-access button > svg:last-child) { display: none; }
  .dashboard-workspace :deep(.dashboard-bottom article) { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: 8px; }
  .dashboard-workspace :deep(.dashboard-bottom article > div:last-child) { text-align: right; }
  .dashboard-workspace :deep(.dashboard-bottom article .h-11) { display: none; }
  .dashboard-workspace { gap: 22px; }
  .dashboard-workspace :deep(.dashboard-primary) { grid-template-columns: repeat(2, minmax(0, 1fr)); padding: 4px; }
  .dashboard-workspace :deep(.dashboard-primary > .card) { padding: 10px; }
  .dashboard-workspace :deep(.dashboard-primary > .card > div) { gap: 8px; }
  .dashboard-workspace :deep(.dashboard-primary .h-11) { display: none; }
  .dashboard-workspace :deep(.dashboard-primary .text-xl) { font-size: 21px; }
  .dashboard-workspace :deep(.dashboard-secondary) { grid-template-columns: repeat(2, minmax(0, 1fr)); padding: 4px; gap: 0; }
  .dashboard-workspace :deep(.dashboard-secondary > .card) { padding: 12px 8px; }
  .dashboard-workspace :deep(.dashboard-secondary .h-11) { display: none; }
}
/* Reflow with the available workspace, including a collapsed or expanded sidebar. */
@container (min-width: 1100px) {
  .dashboard-workspace :deep(.dashboard-primary),
  .dashboard-workspace :deep(.dashboard-secondary) { grid-template-columns: repeat(4, minmax(0, 1fr)); }
}
@container (max-width: 1099px) {
  .dashboard-workspace :deep(.dashboard-primary),
  .dashboard-workspace :deep(.dashboard-secondary) { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .dashboard-workspace :deep(.dashboard-primary > .card:nth-child(odd)),
  .dashboard-workspace :deep(.dashboard-secondary > .card:nth-child(odd)) { border-left: 0; }
  .dashboard-workspace :deep(.dashboard-primary > .card:nth-child(n+3)),
  .dashboard-workspace :deep(.dashboard-secondary > .card:nth-child(n+3)) { border-top: 1px solid var(--av-divider); }
}
@container (max-width: 560px) {
  .dashboard-workspace :deep(.dashboard-primary),
  .dashboard-workspace :deep(.dashboard-secondary) { gap: 12px; padding: 0; border: 0; border-radius: 0; background: transparent; overflow: visible; }
  .dashboard-workspace :deep(.dashboard-primary > .card),
  .dashboard-workspace :deep(.dashboard-secondary > .card) { padding: 16px; border: 1px solid var(--av-panel-line); border-radius: 12px; background: var(--av-color-bg-surface); }
  .dashboard-workspace :deep(.dashboard-primary > .card:nth-child(n)),
  .dashboard-workspace :deep(.dashboard-secondary > .card:nth-child(n)) { border: 1px solid var(--av-panel-line); }
}
</style>
