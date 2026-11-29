<template>
  <section class="space-y-3 py-4">
    <h2 class="font-semibold">{{ t('qqCommunity.ranking') }}</h2>
    <div class="flex flex-wrap items-end gap-3">
      <label>{{ t('qqCommunity.period') }} <input v-model="day" type="date" class="input" /></label>
      <label>Top <input v-model.number="limit" type="number" min="1" max="100" class="input w-24" /></label>
      <label>{{ t('qqCommunity.reward') }} <input v-model.trim="amount" class="input w-28" /></label>
      <button class="btn btn-secondary" :disabled="busy" @click="run('')">{{ t('qqCommunity.previewRanking') }}</button>
    </div>
    <p v-if="error" role="alert">{{ error }}</p>
    <div v-if="receipt"><p>{{ t('qqCommunity.totalReward') }} {{ receipt.total }}</p>
      <ol class="list-inside list-decimal"><li v-for="m in receipt.members" :key="m.user">{{ m.member }} · {{ m.messages }}</li></ol>
      <strong v-if="receipt.settled">{{ t('qqCommunity.settled') }}</strong>
      <button v-if="receipt.settled" class="btn btn-secondary" :disabled="busy || notified" @click="notify">{{ t(notified ? 'qqCommunity.notified' : 'qqCommunity.notify') }}</button>
      <button v-else class="btn btn-primary" :disabled="busy || !receipt.members.length" @click="run(receipt.digest)">{{ t('qqCommunity.settle') }}</button>
    </div>
  </section>
</template>
<script setup lang="ts">
import { ref,watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'
const props = defineProps<{app:string;group:string}>()
const {t} = useI18n()
const day = ref(new Date(Date.now()-86400000).toISOString().slice(0,10)), amount = ref('1'), limit = ref(10)
const busy = ref(false), error = ref('')
type Receipt = {digest:string;total:string;settled:boolean;members:{member:string;user:number;messages:number}[]}
const receipt = ref<Receipt|null>(null)
const notified = ref(false)
async function notify() {
  busy.value=true;error.value=''
  try {await apiClient.post('/admin/qq-community/groups/ranking/notify',{app:props.app,group:props.group,day:day.value});notified.value=true}
  catch {error.value=t('qqCommunity.notifyFailed')} finally {busy.value=false}
}
let revision = 0
watch([day,amount,limit],()=>{revision++;receipt.value=null;notified.value=false})
async function run(confirm:string) {
  const current = revision
  busy.value=true; error.value=''
  try {
    const {data} = await apiClient.post<Receipt>('/admin/qq-community/groups/ranking',{app:props.app,group:props.group,day:day.value,amount:amount.value,limit:limit.value,confirm})
    if(current===revision) receipt.value=data
  } catch { receipt.value=null; error.value=t('qqCommunity.loadFailed') } finally { busy.value=false }
}
</script>
