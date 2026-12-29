<template>
  <AppLayout>
    <main class="mx-auto max-w-5xl space-y-5 px-1 sm:px-0">
      <header class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 class="text-2xl font-semibold text-ink-strong dark:text-white">{{ t('nav.usdtRecharge') }}</h1>
        </div>
        <nav class="flex flex-wrap gap-2" :aria-label="t('nav.accountSection')">
          <router-link class="btn btn-secondary" to="/purchase">{{ t('nav.recharge') }}</router-link>
          <router-link class="btn btn-secondary" to="/redeem">{{ t('nav.redeem') }}</router-link>
        </nav>
      </header>

      <section v-if="loading" class="card py-12 text-center text-ink-muted" role="status">
        {{ t('common.loading') }}
      </section>
      <section v-else-if="!enabled" class="card py-12 text-center" role="status">
        <p class="font-medium text-ink-strong dark:text-white">{{ t('payment.notAvailable') }}</p>
      </section>
      <section v-else class="card min-w-0 p-4 sm:p-6">
        <CryptoDepositPanel @credited="authStore.refreshUser()" />
      </section>
    </main>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import CryptoDepositPanel from '@/components/payment/CryptoDepositPanel.vue'
import { paymentAPI } from '@/api/payment'
import { useAuthStore } from '@/stores'

const { t } = useI18n()
const authStore = useAuthStore()
const loading = ref(true)
const enabled = ref(false)
let disposed = false

onMounted(async () => {
  try {
    const { data } = await paymentAPI.getCheckoutInfo()
    if (!disposed) {
      enabled.value = data.crypto_deposit_enabled === true && !data.balance_disabled
    }
  } catch {
    if (!disposed) enabled.value = false
  } finally {
    if (!disposed) loading.value = false
  }
})

onUnmounted(() => {
  disposed = true
})
</script>
