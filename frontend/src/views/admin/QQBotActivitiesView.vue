<template>
  <QQWorkspace>
    <div class="mx-auto space-y-5">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div><h1 class="text-2xl font-semibold">{{ t('qqbot.activitiesTitle') }}</h1>
        <p class="mt-2 text-sm text-ink-muted">{{ t('qqbot.activitiesHelp') }}</p></div>
        <RouterLink v-if="!['templates', 'rewards', 'growth', 'rankings', 'preview'].includes(activeTab.key)" class="btn btn-secondary" :to="{ path: '/admin/qqbot/records', query: { tab: activeTab.key } }">{{ t('qqbot.recordsTitle') }}</RouterLink>
      </div>
      <nav
        role="tablist"
        :aria-label="t('qqbot.activitiesTitle')"
        class="qq-tabs"
      >
        <button
          v-for="tab in tabs"
          :id="`qqbot-tab-${tab.key}`"
          :key="tab.key"
          type="button"
          role="tab"
          :aria-selected="activeTab.key === tab.key"
          :aria-controls="`qqbot-panel-${tab.key}`"
          :tabindex="activeTab.key === tab.key ? 0 : -1"
          class="btn btn-ghost"
          @click="selectTab(tab.key)"
          @keydown="handleKeydown($event, tab.key)"
        >
          {{ t(tab.label) }}
        </button>
      </nav>
      <div
        :id="`qqbot-panel-${activeTab.key}`"
        class="qq-block"
        role="tabpanel"
        :aria-labelledby="`qqbot-tab-${activeTab.key}`"
      >
        <KeepAlive :key="activityRevision">
          <component :is="activeTab.component" :key="activeTab.key" v-bind="activeTab.key === 'rewards' ? { pendingOnly: route.query.status === 'pending' } : {}" :before-apply="beforeApply" @applied="activityRevision++" />
        </KeepAlive>
      </div>
    </div>
  </QQWorkspace>
</template>

<script setup lang="ts">
import QQWorkspace from '@/components/admin/qqbot/QQWorkspace.vue'
import { computed, nextTick, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import QQBotActivityTemplates from '@/components/admin/qqbot/QQBotActivityTemplates.vue'
import { hasQQDrafts } from '@/components/admin/qqbot/useQQDraft'
import QQBotCheckinSettings from '@/components/admin/qqbot/QQBotCheckinSettings.vue'
import QQBotGrowthSettings from '@/components/admin/qqbot/QQBotGrowthSettings.vue'
import QQBotLotterySettings from '@/components/admin/qqbot/QQBotLotterySettings.vue'
import QQBotInviteSettings from '@/components/admin/qqbot/QQBotInviteSettings.vue'
import QQBotRankingSettings from '@/components/admin/qqbot/QQBotRankingSettings.vue'
import QQActivityPreview from '@/components/admin/qqbot/QQActivityPreview.vue'
import QQBotRewardCodes from '@/components/admin/qqbot/QQBotRewardCodes.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
onMounted(() => { if (route.query.tab === 'transfer') void router.replace({ path: '/admin/qqbot/bindings', query: { tab: 'transfer' } }) })
const activityRevision = ref(0)
function beforeApply() { return !hasQQDrafts(router) || window.confirm(t('qqbot.simple.discardActivities')) }
const tabs = [
  { key: 'checkin', label: 'qqbot.checkinTitle', component: QQBotCheckinSettings },
  { key: 'growth', label: 'qqbot.growth.tab', component: QQBotGrowthSettings },
  { key: 'rankings', label: 'qqbot.rankings.tab', component: QQBotRankingSettings },
  { key: 'lottery', label: 'qqbot.lotteryTitle', component: QQBotLotterySettings },
  { key: 'invite', label: 'qqbot.inviteTitle', component: QQBotInviteSettings },
  { key: 'preview', label: 'qqbot.workspace.preview', component: QQActivityPreview },
  { key: 'templates', label: 'qqbot.simple.templates', component: QQBotActivityTemplates },
  { key: 'rewards', label: 'qqbot.redemption.title', component: QQBotRewardCodes }
] as const
type ActivityTab = (typeof tabs)[number]['key']
const activeTab = computed(() => tabs.find(tab => tab.key === (route.query.tab === 'redemption' ? 'rewards' : route.query.tab)) ?? tabs[0])

async function selectTab(tab: ActivityTab) {
  if (activeTab.value.key !== tab) {
    await router.push({ query: { ...route.query, status: undefined, tab } })
  }
}
async function handleKeydown(event: KeyboardEvent, tab: ActivityTab) {
  const index = tabs.findIndex(item => item.key === tab)
  let next: number
  switch (event.key) {
    case 'ArrowRight': next = (index + 1) % tabs.length; break
    case 'ArrowLeft': next = (index + tabs.length - 1) % tabs.length; break
    case 'Home': next = 0; break
    case 'End': next = tabs.length - 1; break
    default: return
  }
  event.preventDefault()
  const target = tabs[next]!
  await selectTab(target.key)
  await nextTick()
  document.getElementById(`qqbot-tab-${target.key}`)?.focus()
}
</script>
