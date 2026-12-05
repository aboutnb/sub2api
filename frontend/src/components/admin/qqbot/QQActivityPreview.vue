<template>
  <section class="min-w-0 space-y-4">
    <h2 class="text-lg font-semibold">{{ t('qqbot.workspace.preview') }}</h2><p class="text-sm text-gray-500">{{ t('qqbot.workspace.previewHelp') }}</p>
    <form class="flex flex-wrap gap-3" @submit.prevent="load"><input v-model.number="userID" type="number" min="1" step="1" required class="input min-w-0 flex-1 basis-48" :aria-label="t('qqbot.workspace.userID')" :placeholder="t('qqbot.workspace.userID')" /><button class="btn btn-primary" :disabled="loading">{{ t('qqbot.workspace.preview') }}</button></form>
    <p v-if="error" role="alert" class="text-red-600">{{ error }}</p>
    <div v-if="data" class="min-w-0 space-y-3 border-t border-line pt-4 text-sm [overflow-wrap:anywhere]">
      <p>{{ t('qqbot.workspace.bindingState') }}: {{ yes(data.bound) }}</p>
      <p>{{ t('qqbot.checkinTitle') }}: {{ yes(data.checkin_eligible) }} · {{ data.checkin_rule }} · {{ t('qqbot.workspace.alreadyCheckedIn') }}: {{ yes(data.checkin_done) }}</p>
      <section v-if="data.checkin_total !== undefined || data.checkin_milestones?.length" class="min-w-0 space-y-2 border-t border-line pt-4" data-testid="preview-checkin-milestones">
        <h3 class="font-semibold">{{ t('qqbot.milestones.title') }} · {{ t('qqbot.milestones.total', { count: data.checkin_total ?? 0 }) }}</h3>
        <article v-for="milestone in data.checkin_milestones" :key="milestone.id" class="border-b border-line py-3"><strong>{{ milestone.name }}</strong><p>{{ milestone.progress }} · {{ milestone.status || yes(milestone.eligible) }} · {{ milestone.reward }}</p></article>
      </section>
      <p>{{ t('qqbot.inviteTitle') }}: {{ yes(data.invite_eligible) }} · {{ data.invite_rule }}</p>
      <p>{{ t('qqbot.workspace.lotteryRemaining') }}: {{ data.lottery.remaining }} <span v-if="!data.lottery.uses_site_rules">· {{ t('qqbot.workspace.untilGuarantee') }}: {{ data.lottery.draws_until_guarantee }}</span></p>
      <p><span v-if="!data.checkin_uses_site_rules">{{ t('qqbot.workspace.expectedCheckin') }}: ${{ data.checkin_expected.toFixed(6) }} · </span><span v-if="!data.lottery.uses_site_rules">{{ t('qqbot.workspace.expectedLottery') }}: ${{ data.lottery_expected.toFixed(6) }} · {{ t('qqbot.workspace.expectedNext') }}: ${{ data.lottery_next_expected.toFixed(6) }}</span></p>
      <p class="text-xs text-gray-500">{{ t('coupon.costHint') }}</p>
      <article v-for="task in data.tasks" :key="task.id" class="border-t border-line py-3"><strong>{{ task.name }}</strong><p>{{ task.progress }} · {{ task.status || yes(task.eligible) }} · {{ task.reward }}</p></article>
    </div>
  </section>
</template>
<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { qqbotAPI, type QQActivityPreview } from '@/api/qqbot'
const { t } = useI18n()
const userID = ref<number>(), loading = ref(false), error = ref(''), data = ref<QQActivityPreview>()
const yes = (value: boolean) => t(value ? 'qqbot.workspace.yes' : 'qqbot.workspace.no')
async function load() { if (!userID.value) return; loading.value = true; error.value = ''; data.value = undefined; try { data.value = await qqbotAPI.activityPreview(userID.value) } catch (e) { error.value = (e as Error).message } finally { loading.value = false } }
</script>
