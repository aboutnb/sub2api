<template>
  <AppLayout>
    <div class="mx-auto min-w-0 max-w-2xl space-y-6 text-ink">
      <header><h1 class="text-xl font-semibold text-ink-strong">{{ t('qqCommunity.transferTitle') }}</h1><p class="mt-1 text-sm leading-6 text-ink-muted">{{ t('qqCommunity.transferHint') }}</p></header>
      <p v-if="error" role="alert" class="border-l-2 border-red-400 pl-3 text-sm text-red-600 dark:text-red-400">{{ error }}</p>
      <p v-if="notice" role="status" class="text-sm text-emerald-700 dark:text-emerald-400">{{ notice }}</p>
      <section v-if="!receipt && !pending" class="space-y-3">
        <p class="text-sm leading-6 text-ink-muted">{{ t('qqCommunity.groupCommand') }}</p>
        <div class="flex flex-wrap gap-2">
          <button class="btn btn-ghost underline decoration-1 underline-offset-4" :disabled="busy" @click="bind">{{ t(code ? 'qqCommunity.confirmBinding' : 'qqCommunity.requestCode') }}</button>
          <button class="btn btn-ghost underline decoration-1 underline-offset-4" :disabled="busy" @click="review">{{ t('qqCommunity.reviewPending') }}</button>
        </div>
        <p v-if="code" class="text-sm leading-6">{{ t('qqCommunity.bindInstruction') }} <code class="break-all font-mono text-primary-600 dark:text-primary-400">/bind {{ code }}</code></p>
      </section>

      <form v-if="!pending && !receipt" class="space-y-4 border-y border-line py-5" @submit.prevent="create">
        <label class="block max-w-md space-y-1 text-sm"><span>{{ t('qqCommunity.recipient') }}</span><input v-model.trim="email" class="input w-full" type="email" required maxlength="320" autocomplete="email" /></label>
        <label class="block max-w-xs space-y-1 text-sm"><span>{{ t('qqCommunity.amount') }}</span><input v-model.trim="amount" class="input w-full" type="text" maxlength="15" pattern="(0|[1-9][0-9]{0,5})(\.[0-9]{1,8})?" required inputmode="decimal" /></label>
        <button class="btn btn-primary" :disabled="busy">{{ t('qqCommunity.createTransfer') }}</button>
      </form>

      <section v-if="pending" class="space-y-4 border-y border-line py-5" aria-labelledby="confirm-transfer-title">
        <h2 id="confirm-transfer-title" class="font-semibold">{{ t('qqCommunity.confirmTransfer') }}</h2>
        <dl class="grid min-w-0 gap-4 text-sm sm:grid-cols-2">
          <div class="min-w-0"><dt class="text-ink-muted">{{ t('qqCommunity.recipient') }}</dt><dd class="mt-1 break-all font-medium">{{ pending.to_email }}</dd></div>
          <div class="min-w-0"><dt class="text-ink-muted">{{ t('qqCommunity.amount') }}</dt><dd class="mt-1 break-words font-medium tabular-nums">{{ pending.amount }}</dd></div>
          <div class="min-w-0"><dt class="text-ink-muted">{{ t('qqCommunity.fee') }}</dt><dd class="mt-1 break-words tabular-nums">{{ pending.fee }}</dd></div>
          <div class="min-w-0"><dt class="text-ink-muted">{{ t('qqCommunity.netAmount') }}</dt><dd class="mt-1 break-words font-medium tabular-nums">{{ pending.net_amount }}</dd></div>
        </dl>
        <p class="text-xs leading-5 text-ink-muted">{{ t('qqCommunity.expiresAt') }} {{ new Date(pending.expires_at).toLocaleString() }}</p>
        <div class="flex flex-wrap gap-3"><button class="btn btn-primary" :disabled="busy || isExpired()" @click="confirm">{{ t('qqCommunity.confirmAndSend') }}</button><button class="btn btn-ghost" :disabled="busy" @click="pending = null">{{ t('qqCommunity.cancelTransfer') }}</button></div>
      </section>

      <section v-if="receipt" class="space-y-3 border-y border-line py-5" role="status"><h2 class="font-semibold">{{ t('qqCommunity.transferComplete') }}</h2><p class="break-all tabular-nums">{{ receipt.amount }} → {{ receipt.to_email }}</p><p class="text-sm tabular-nums text-ink-muted">{{ t('qqCommunity.netAmount') }}: {{ receipt.net_amount }}</p><button class="btn btn-ghost" @click="reset">{{ t('qqCommunity.newTransfer') }}</button></section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { qqCommunityAPI, type QQTransferReceipt, type QQTransferRequest } from '@/api/qqCommunity'

const { t } = useI18n()
const email = ref(''), amount = ref(''), pending = ref<QQTransferRequest | null>(null), receipt = ref<QQTransferReceipt | null>(null)
const busy = ref(false), error = ref(''), notice = ref('')
const code = ref('')
async function bind() {
  busy.value = true
  error.value = ''
  try {
    if (code.value) {
      await qqCommunityAPI.confirmBinding(code.value)
      code.value = ''
      notice.value = t('qqCommunity.bound')
    } else {
      code.value = (await qqCommunityAPI.bindCode()).code
    }
  } catch { error.value = t('qqCommunity.bindingFailed') }
  finally { busy.value = false }
}
async function review() {
  busy.value = true
  error.value = ''
  try {
    pending.value = await qqCommunityAPI.reviewPending()
    notice.value = pending.value ? '' : t('qqCommunity.noPending')
  } catch { error.value = t('qqCommunity.loadFailed') }
  finally { busy.value = false }
}
function isExpired() { return !!pending.value && Date.parse(pending.value.expires_at) <= Date.now() }

async function create() {
  busy.value = true; error.value = ''; notice.value = ''
  try { pending.value = await qqCommunityAPI.createTransfer({ to_email: email.value, amount: amount.value }) }
  catch { error.value = t('qqCommunity.transferCreateFailed') }
  finally { busy.value = false }
}
async function confirm() {
  if (!pending.value || isExpired()) { error.value = t('qqCommunity.transferExpired'); return }
  busy.value = true; error.value = ''
  try { receipt.value = await qqCommunityAPI.confirmTransfer(pending.value.token); pending.value = null; notice.value = t('qqCommunity.transferComplete') }
  catch { error.value = t('qqCommunity.transferConfirmFailed') }
  finally { busy.value = false }
}
function reset() { receipt.value = null; email.value = ''; amount.value = ''; notice.value = ''; error.value = '' }
</script>
