<template>
  <AppLayout>
    <QQCommunityNav /><div class="mx-auto max-w-5xl space-y-5">
    <h1 class="text-2xl font-semibold">{{ t('qqbot.workspace.members') }}</h1>
    <nav class="flex flex-wrap gap-1" :aria-label="t('qqbot.workspace.members')"><RouterLink v-for="item in tabs" :key="item.key" :to="{ query: { tab: item.key } }" :aria-current="tab === item.key ? 'page' : undefined" class="btn btn-ghost">{{ t(item.label) }}</RouterLink></nav>
    <QQBotBindings v-if="tab === 'members'" />
    <QQBotTransferSettings v-else-if="tab === 'transfer'" />
    <section v-else class="min-w-0 space-y-4">
      <p class="text-sm text-ink-muted">{{ t('qqbot.workspace.transferHistoryHelp') }}</p>
      <form class="flex flex-wrap gap-3" @submit.prevent="searchHistory">
        <input v-model.trim="search" class="input min-w-0 flex-1 basis-48" maxlength="254" :placeholder="t('qqbot.workspace.transferSearch')" :aria-label="t('qqbot.workspace.transferSearch')" />
        <button class="btn btn-primary" :disabled="loading">{{ t('common.search') }}</button>
      </form>
      <p v-if="error" role="alert" class="text-red-600 [overflow-wrap:anywhere]">{{ error }}</p>
      <div class="divide-y divide-line">
        <article v-for="item in history.items" :key="item.id" class="grid min-w-0 gap-3 py-4 text-sm md:grid-cols-[minmax(0,1fr)_auto]">
          <div class="min-w-0 space-y-2">
            <p class="break-words [overflow-wrap:anywhere]">{{ item.from_email }} (#{{ item.from_user_id }}) → {{ item.to_email }} (#{{ item.to_user_id }})</p>
            <time :datetime="item.created_at" class="text-xs text-ink-muted">{{ new Date(item.created_at).toLocaleString() }}</time>
          </div>
          <div class="min-w-0 space-y-1 tabular-nums [overflow-wrap:anywhere] md:text-right">
            <p class="font-semibold">$ {{ item.amount }}</p>
            <p class="text-xs text-ink-muted">{{ t('qqbot.workspace.transferFee') }} {{ item.fee }} · {{ t('qqbot.workspace.transferNet') }} {{ item.net_amount }}</p>
          </div>
        </article>
      </div>
      <p v-if="!history.items.length" class="py-4 text-ink-muted">{{ t('common.noData') }}</p>
      <div class="flex flex-wrap items-center justify-between gap-2 border-t border-line pt-3">
        <button class="btn btn-ghost" :disabled="loading || history.page <= 1" @click="load(history.page - 1)">{{ t('qqbot.previousPage') }}</button>
        <span class="text-sm tabular-nums text-ink-muted">{{ history.total }}</span>
        <button class="btn btn-ghost" :disabled="loading || history.page * 20 >= history.total" @click="load(history.page + 1)">{{ t('qqbot.nextPage') }}</button>
      </div>
    </section>
  </div></AppLayout>
</template>
<script setup lang="ts">
import QQCommunityNav from '@/components/admin/qqbot/QQCommunityNav.vue'
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import QQBotBindings from '@/components/admin/QQBotBindings.vue'
import QQBotTransferSettings from '@/components/admin/qqbot/QQBotTransferSettings.vue'
import { qqbotAPI, type QQTransferHistory } from '@/api/qqbot'
const { t } = useI18n(), route = useRoute()
const tabs = [{ key: 'members', label: 'qqbot.bindingsTitle' }, { key: 'transfer', label: 'qqbot.transferTitle' }, { key: 'history', label: 'qqbot.workspace.transferHistory' }]
const tab = computed(() => tabs.find(item => item.key === route.query.tab)?.key || 'members')
const search = ref('')
let appliedSearch = ''
function searchHistory() { appliedSearch = search.value; void load(1) }
const loading = ref(false), error = ref('')
const history = ref<QQTransferHistory>({ items: [], total: 0, page: 1, page_size: 20 })
async function load(page: number) { loading.value = true; error.value = ''; try { history.value = await qqbotAPI.transferHistory(appliedSearch, page) } catch (e) { error.value = (e as Error).message } finally { loading.value = false } }
watch(tab, value => { if (value === 'history') void load(1) }, { immediate: true })
</script>
