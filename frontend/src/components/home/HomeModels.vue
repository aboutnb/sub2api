<template>
  <section ref="section" class="av-shell av-models" aria-labelledby="av-prices-title">
    <div class="av-models-head">
      <div>
        <div class="av-kicker">Aivoza / Models</div>
        <h2 id="av-prices-title">{{ t('home.city.explore') }}</h2>
      </div>
      <a class="av-button av-outline" href="/model-plaza">{{ t('home.city.browse') }}<Icon name="arrowRight" aria-hidden="true" /></a>
    </div>
    <p v-if="locked">{{ t('home.city.locked') }}</p>
    <template v-else-if="rows.length">
      <p>{{ t('home.city.standard') }}</p>
      <div class="av-price-list">
        <div v-for="row in rows" :key="row.name">
          <div><strong>{{ row.name }}</strong><small>{{ t('home.city.group') }} · {{ row.group }}</small></div>
          <span>{{ t('home.city.input') }}<b>{{ row.input }}</b></span>
          <span>{{ t('home.city.output') }}<b>{{ row.output }}</b></span>
        </div>
      </div>
    </template>
    <p v-else role="status">{{ t(loading ? 'common.loading' : 'home.city.unavailable') }}</p>
  </section>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import { getModelPlaza, type ModelPlazaGroup } from '@/api/modelPlaza'
import { formatScaled, resolveIntervalPrices } from '@/utils/pricing'
import { BILLING_MODE_TOKEN } from '@/constants/channel'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{ locked: boolean }>()
const { t } = useI18n()
const section = ref<HTMLElement>()
const near = ref(false)
const loading = ref(true)
const rows = ref<ReturnType<typeof highlights>>([])

function highlights(groups: ModelPlazaGroup[]) {
  const list: { name: string; group: string; input: string; output: string }[] = []
  // Prefer one entry per group. Only use the plaza's published standard prices.
  for (const group of groups) {
    const rate = group.user_rate_multiplier ?? group.rate_multiplier
    if (!Number.isFinite(rate) || rate < 0) continue
    for (const model of group.models) {
      const pricing = model.pricing
      if (pricing?.billing_mode !== BILLING_MODE_TOKEN || list.some(r => r.name === model.name)) continue
      const first = pricing.intervals?.find(iv => iv.min_tokens === 0)
      const base = first ? resolveIntervalPrices(first, pricing) : pricing
      if (base.input_price == null || base.output_price == null) continue
      list.push({
        name: model.name, group: group.name,
        input: formatScaled(base.input_price * rate, 1_000_000, 2),
        output: formatScaled(base.output_price * rate, 1_000_000, 2)
      })
      break
    }
    if (list.length >= 4) break
  }
  return list
}

let observer: IntersectionObserver | undefined
onMounted(() => {
  if (!window.IntersectionObserver) {
    near.value = true
    return
  }
  observer = new IntersectionObserver(entries => {
    if (entries.some(e => e.isIntersecting)) {
      near.value = true
      observer?.disconnect()
    }
  }, { rootMargin: '300px' })
  observer.observe(section.value!)
})
onUnmounted(() => observer?.disconnect())

watchEffect(onCleanup => {
  if (props.locked || !near.value) return
  const controller = new AbortController()
  onCleanup(() => {
    controller.abort()
    rows.value = []
  })
  loading.value = true
  getModelPlaza({ signal: controller.signal })
    .then(data => {
      if (!controller.signal.aborted) rows.value = highlights(data.groups)
    })
    .catch(() => { /* The full plaza link remains available. */ })
    .finally(() => {
      if (!controller.signal.aborted) loading.value = false
    })
})
</script>
