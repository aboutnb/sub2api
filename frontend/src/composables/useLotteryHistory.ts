import { ref, shallowRef } from 'vue'
import type { LotteryPage } from '@/api/lottery'

export function useLotteryHistory<T>(fetchPage: (page: number) => Promise<LotteryPage<T>>) {
  const page = shallowRef<LotteryPage<T> | null>(null)
  const recordsFailed = ref(false)
  const recordsLoading = ref(false)
  let requestID = 0

  async function loadRecords(number = 1) {
    // Pool and tab changes must invalidate earlier responses, even after switching back.
    const request = ++requestID
    recordsLoading.value = true
    recordsFailed.value = false
    if (number === 1) page.value = null
    try {
      const response = await fetchPage(number)
      if (request === requestID) page.value = response
    } catch {
      if (request === requestID) recordsFailed.value = true
    } finally {
      if (request === requestID) recordsLoading.value = false
    }
  }

  return { page, recordsFailed, recordsLoading, loadRecords }
}
