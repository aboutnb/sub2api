<template>
  <nav class="qq-directory min-w-0" :aria-label="t('nav.qqCommunity')">
    <div class="relative">
      <Icon name="search" size="sm" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-ink-muted" />
      <input v-model="query" type="search" class="input w-full !pl-9 text-sm" autocomplete="off"
        :aria-label="t('qqbot.workbench.search')" :placeholder="t('qqbot.workbench.search')"
        @keydown.esc="query = ''" />
    </div>
    <div v-if="term" class="qq-matches" aria-live="polite">
      <p v-if="!matches.length" class="py-3 text-sm text-ink-muted">{{ t('qqbot.workbench.empty') }}</p>
      <RouterLink v-for="item in matches" :key="item.to" :to="item.to" class="qq-link" @click="query = ''">
        <span>{{ item.name }}<small class="block text-ink-muted">{{ item.area }}</small></span>
        <Icon name="chevronRight" size="xs" />
      </RouterLink>
      <button type="button" class="btn btn-ghost btn-sm" @click="query = ''">{{ t('qqbot.workbench.clear') }}</button>
    </div>
    <div v-else class="qq-sections">
      <section v-for="section in qqSections" :key="section.key">
        <h2 class="flex items-center gap-2 text-xs font-medium text-ink-muted">
          <Icon :name="section.icon" size="sm" />{{ t('qqbot.workbench.' + section.key) }}
        </h2>
        <div class="qq-pages">
          <div v-for="item in section.pages" :key="item.path" class="flex min-w-0 items-center">
            <RouterLink :to="item.path" class="qq-link flex-1">{{ t('qqbot.workbench.' + item.name) }}</RouterLink>
            <NewFeatureBadge v-if="item.name === 'overview' || item.name === 'coupons'" compact
              :notice-id="item.name === 'overview' ? NEW_FEATURE_NOTICES.qqCommunity : NEW_FEATURE_NOTICES.qqRewardCoupons"
              :user-id="auth.user?.id" />
          </div>
        </div>
      </section>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import Icon from '@/components/icons/Icon.vue'
import NewFeatureBadge from '@/components/common/NewFeatureBadge.vue'
import { NEW_FEATURE_NOTICES } from '@/constants/newFeatureNotices'
import { qqSections, qqTasks } from '@/constants/qqOperations'

const { t } = useI18n()
const auth = useAuthStore()
const query = ref('')
const normalize = (text: string) => text.toLowerCase().replace(/\s+/g, '')
const term = computed(() => normalize(query.value))
const matches = computed(() => {
  const results = new Map<string, { name: string; area: string; to: string }>()
  for (const section of qqSections) {
    const area = t('qqbot.workbench.' + section.key)
    for (const item of section.pages) {
      const name = t('qqbot.workbench.' + item.name)
      if (normalize(area + name).includes(term.value)) results.set(item.path, { name, area, to: item.path })
    }
  }
  for (const section of qqTasks) {
    const area = t('qqbot.console.' + section.key)
    for (const item of section.links) {
      const name = t(item.label)
      const keywords = 'keywords' in item ? t('qqbot.workbench.' + item.keywords) : ''
      if (normalize(area + name + keywords).includes(term.value)) results.set(item.to, { name, area, to: item.to })
    }
  }
  return [...results.values()]
})
</script>

<style scoped>
.qq-directory { align-self: start; }
.qq-sections, .qq-matches { display: grid; gap: .75rem; margin-top: 1rem; }
.qq-sections h2 { margin: .3rem .6rem .4rem; letter-spacing: .04em; }
.qq-pages { display: grid; gap: .125rem; }
.qq-link {
  display: flex; align-items: center; justify-content: space-between; gap: .25rem; min-width: 0;
  padding: .52rem .75rem; font-size: .875rem; line-height: 1.45; border-radius: .55rem; overflow-wrap: anywhere;
}
.qq-link:hover, .qq-link:focus-visible { background: var(--av-color-bg-surface-muted); }
.qq-link[aria-current="page"] { background: var(--av-color-brand-primary-soft); color: var(--av-color-brand-primary); font-weight: 650; }
.qq-matches { gap: .25rem; max-height: 55dvh; overflow: auto; }
@container qq (width < 66rem) {
  .qq-directory { padding-bottom: .85rem; border-bottom: 1px solid var(--av-color-border-default); }
  .qq-sections { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: .55rem; margin-top: .65rem; }
  .qq-pages { display: flex; flex-wrap: wrap; }
  .qq-link { padding: .38rem .55rem; font-size: .82rem; }
  .qq-sections h2 { margin-bottom: .15rem; }
  .qq-matches { grid-template-columns: repeat(auto-fit, minmax(min(12rem, 100%), 1fr)); }
}
@container qq (min-width: 48rem) and (width < 66rem) {
  .qq-sections { grid-template-columns: 1fr 1.35fr 1fr 1fr; }
}
</style>
