import { apiClient } from './client'

export interface LotteryPrize {
  id: number
  name: string
  kind: 'balance' | 'subscription' | 'text'
  weight: number
  stock: number
  enabled: boolean
  available: boolean
  amount: number
  plan_id: number
  sort_order: number
  plan_name: string
  validity_days: number
  text?: string
  probability: number
  updated_at: string
}

export interface LotteryPool {
  inventory?: { stock: number; reserved: number; free: number }
  rule_locked: boolean
  id: number
  name: string
  mode: 'single' | 'cumulative'
  threshold: number
  grant_enabled: boolean
  draw_enabled: boolean
  available: number
  debt: number
  progress: number
  sort_order: number
  prizes: LotteryPrize[]
}

export interface LotteryDraw {
  id: number
  pool_id: number
  user_id: number
  prize: LotteryPrize & { pool_name?: string }
  created_at: string
}

export interface LotteryPage<T> {
  items: T[]
  total: number
  page: number
  page_size: number
  pages: number
}

export interface LotteryPoolInput {
  name: string
  mode: 'single' | 'cumulative'
  threshold: number
  grant_enabled: boolean
  draw_enabled: boolean
  sort_order: number
}

export interface LotteryPrizeInput {
  name: string
  kind: 'balance' | 'subscription' | 'text'
  weight: number
  enabled: boolean
  sort_order: number
  amount: number
  plan_id: number
  text: string
  updated_at?: string
}

function createIdempotencyKey(): string {
  return globalThis.crypto?.randomUUID?.() ?? `lottery-${Date.now()}-${Math.random().toString(36).slice(2)}`
}

const pendingDrawKeys = new Map<string, string>()

function drawScope(poolID: number): string {
  let userID = 'current'
  try {
    const raw = globalThis.localStorage?.getItem('auth_user')
    const id = raw ? JSON.parse(raw)?.id : null
    if (typeof id === 'number' && Number.isSafeInteger(id) && id > 0) userID = String(id)
  } catch { /* Keep the retry key scoped to this browser session. */ }
  return `${userID}:${poolID}`
}

function pendingDrawKey(scope: string): string | null {
  const memoryKey = pendingDrawKeys.get(scope)
  if (memoryKey) return memoryKey
  try { return globalThis.sessionStorage?.getItem(`sub2api:lottery:draw:${scope}`) ?? null } catch { return null }
}

function storePendingDrawKey(scope: string, key: string | null): void {
  if (key) pendingDrawKeys.set(scope, key)
  else pendingDrawKeys.delete(scope)
  try {
    if (key) globalThis.sessionStorage?.setItem(`sub2api:lottery:draw:${scope}`, key)
    else globalThis.sessionStorage?.removeItem(`sub2api:lottery:draw:${scope}`)
  } catch { /* In-memory retry protection remains available. */ }
}

export const lotteryAPI = {
  async pools(): Promise<LotteryPool[]> {
    return (await apiClient.get<LotteryPool[]>('/lottery/pools')).data
  },
  async draw(poolID: number, key?: string): Promise<LotteryDraw> {
    const scope = drawScope(poolID)
    const requestKey = key ?? pendingDrawKey(scope) ?? createIdempotencyKey()
    storePendingDrawKey(scope, requestKey)
    const result = (await apiClient.post<LotteryDraw>(`/lottery/pools/${poolID}/draw`, {}, {
      headers: { 'Idempotency-Key': requestKey },
    })).data
    storePendingDrawKey(scope, null)
    return result
  },
  async records(page = 1, poolID?: number): Promise<LotteryPage<LotteryDraw>> {
    return (await apiClient.get<LotteryPage<LotteryDraw>>('/lottery/records', {
      params: { page, page_size: 10, pool_id: poolID },
    })).data
  },
}

function writeConfig() {
  return { headers: { 'Idempotency-Key': createIdempotencyKey() } }
}

export const adminLotteryAPI = {
  async settings(): Promise<{ enabled: boolean }> {
    return (await apiClient.get<{ enabled: boolean }>('/admin/lottery/settings')).data
  },
  async saveSettings(enabled: boolean): Promise<{ enabled: boolean }> {
    return (await apiClient.put<{ enabled: boolean }>('/admin/lottery/settings', { enabled }, writeConfig())).data
  },
  async pools(): Promise<LotteryPool[]> {
    return (await apiClient.get<LotteryPool[]>('/admin/lottery/pools')).data
  },
  async savePool(id: number | null, input: LotteryPoolInput): Promise<LotteryPool> {
    const url = `/admin/lottery/pools${id ? `/${id}` : ''}`
    return (await apiClient.request<LotteryPool>({ method: id ? 'PUT' : 'POST', url, data: input, ...writeConfig() })).data
  },
  async deletePool(id: number): Promise<void> {
    await apiClient.delete(`/admin/lottery/pools/${id}`, writeConfig())
  },
  async savePrize(poolID: number, id: number | null, input: LotteryPrizeInput): Promise<LotteryPrize> {
    const url = `/admin/lottery/pools/${poolID}/prizes${id ? `/${id}` : ''}`
    return (await apiClient.request<LotteryPrize>({ method: id ? 'PUT' : 'POST', url, data: input, ...writeConfig() })).data
  },
  async deletePrize(poolID: number, id: number): Promise<void> {
    await apiClient.delete(`/admin/lottery/pools/${poolID}/prizes/${id}`, writeConfig())
  },
  async records(page = 1, poolID?: number, userID?: number): Promise<LotteryPage<LotteryDraw>> {
    return (await apiClient.get<LotteryPage<LotteryDraw>>('/admin/lottery/records', { params: { page, page_size: 20, pool_id: poolID, user_id: userID } })).data
  },
  async ledger(page = 1, poolID?: number, userID?: number): Promise<LotteryPage<LotteryLedger>> {
    return (await apiClient.get<LotteryPage<LotteryLedger>>('/admin/lottery/ledger', { params: { page, page_size: 20, pool_id: poolID, user_id: userID } })).data
  },
}

export interface LotteryLedger {
  id: number
  pool_id: number
  user_id: number
  action: string
  source_type: string
  source_id: string
  amount: number
  ticket_delta: number
  created_at: string
}
