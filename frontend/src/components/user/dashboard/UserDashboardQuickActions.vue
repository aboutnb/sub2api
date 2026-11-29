<template>
  <section class="card overflow-hidden" :aria-label="t('dashboard.quickActions')">
    <div class="flex items-center gap-2 px-4 pt-4 sm:px-5">
      <h2 class="text-sm font-semibold text-ink-strong dark:text-white">
        {{ t('dashboard.quickActions') }}
      </h2>
    </div>
    <div class="space-y-1 p-3 sm:p-4">
      <button
        type="button"
        class="btn btn-ghost w-full text-left"
        @click="router.push('/keys')"
      >
        <Icon name="key" size="md" class="text-primary-600" />
        <div class="min-w-0 flex-1">
          <p class="text-sm font-bold text-ink-strong dark:text-white">{{ t('dashboard.createApiKey') }}</p>
          <p class="mt-0.5 text-xs leading-5 text-ink dark:text-ink-muted">{{ t('dashboard.generateNewKey') }}</p>
        </div>
        <Icon
          name="chevronRight"
          size="md"
          class="text-ink-muted"
          aria-hidden="true"
        />
      </button>

      <button
        type="button"
        class="btn btn-ghost w-full text-left"
        @click="router.push('/usage')"
      >
        <Icon name="chart" size="md" class="text-primary-600" />
        <div class="min-w-0 flex-1">
          <p class="text-sm font-bold text-ink-strong dark:text-white">{{ t('dashboard.viewUsage') }}</p>
          <p class="mt-0.5 text-xs leading-5 text-ink dark:text-ink-muted">{{ t('dashboard.checkDetailedLogs') }}</p>
        </div>
        <Icon
          name="chevronRight"
          size="md"
          class="text-ink-muted"
          aria-hidden="true"
        />
      </button>

      <button
        v-if="canUseBatchImage"
        type="button"
        class="btn btn-ghost w-full text-left"
        @click="router.push('/batch-image')"
      >
        <Icon name="sparkles" size="md" class="text-primary-600" />
        <div class="min-w-0 flex-1">
          <p class="text-sm font-bold text-ink-strong dark:text-white">{{ t('dashboard.batchImageAgent') }}</p>
          <p class="mt-0.5 text-xs leading-5 text-ink dark:text-ink-muted">{{ t('dashboard.batchImageAgentDesc') }}</p>
        </div>
        <Icon
          name="chevronRight"
          size="md"
          class="text-ink-muted"
          aria-hidden="true"
        />
      </button>

      <button
        type="button"
        class="btn btn-ghost w-full text-left"
        @click="router.push('/redeem')"
      >
        <Icon name="gift" size="md" class="text-primary-600" />
        <div class="min-w-0 flex-1">
          <p class="text-sm font-bold text-ink-strong dark:text-white">{{ t('dashboard.redeemCode') }}</p>
          <p class="mt-0.5 text-xs leading-5 text-ink dark:text-ink-muted">{{ t('dashboard.addBalanceWithCode') }}</p>
        </div>
        <Icon
          name="chevronRight"
          size="md"
          class="text-ink-muted"
          aria-hidden="true"
        />
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
const router = useRouter()
const { t } = useI18n()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()

onMounted(() => {
  void refreshBatchImageAccess()
})
</script>
