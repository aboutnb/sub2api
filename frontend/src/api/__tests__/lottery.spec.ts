import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, post, put, request, delete: del } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), put: vi.fn(), request: vi.fn(), delete: vi.fn() }))
vi.mock('../client', () => ({ apiClient: { get, post, put, request, delete: del } }))

import { adminLotteryAPI, lotteryAPI } from '../lottery'

describe('lotteryAPI', () => {
  beforeEach(() => vi.clearAllMocks())

  it('loads the current user pools', async () => {
    get.mockResolvedValue({ data: [] })
    await expect(lotteryAPI.pools()).resolves.toEqual([])
    expect(get).toHaveBeenCalledWith('/lottery/pools')
  })

  it('sends an idempotency key with a draw', async () => {
    const draw = { id: 4, pool_id: 2, user_id: 8, prize: { name: 'Credit' }, created_at: '' }
    post.mockResolvedValue({ data: draw })
    await expect(lotteryAPI.draw(2, 'retry-safe-key')).resolves.toEqual(draw)
    expect(post).toHaveBeenCalledWith('/lottery/pools/2/draw', {}, {
      headers: { 'Idempotency-Key': 'retry-safe-key' },
    })
  })

  it('reuses the idempotency key after a request fails before confirmation', async () => {
    sessionStorage.clear()
    post.mockRejectedValueOnce(new Error('network lost')).mockResolvedValueOnce({ data: { id: 5 } })
    await expect(lotteryAPI.draw(19)).rejects.toThrow('network lost')
    await lotteryAPI.draw(19)
    const firstKey = post.mock.calls[0][2].headers['Idempotency-Key']
    const retryKey = post.mock.calls[1][2].headers['Idempotency-Key']
    expect(retryKey).toBe(firstKey)
  })

  it('filters records by pool and requests a bounded page', async () => {
    get.mockResolvedValue({ data: { items: [], total: 0, page: 1, page_size: 10, pages: 0 } })
    await lotteryAPI.records(3, 12)
    expect(get).toHaveBeenCalledWith('/lottery/records', {
      params: { page: 3, page_size: 10, pool_id: 12 },
    })
  })

  it('updates a pool with a write idempotency key', async () => {
    request.mockResolvedValue({ data: { id: 2, name: 'Pool' } })
    await adminLotteryAPI.savePool(2, { name: 'Pool', mode: 'single', threshold: 10, grant_enabled: true, draw_enabled: true, sort_order: 0 })
    expect(request).toHaveBeenCalledWith(expect.objectContaining({ method: 'PUT', url: '/admin/lottery/pools/2', headers: { 'Idempotency-Key': expect.any(String) } }))
  })

  it('loads admin ledger records using user and pool filters', async () => {
    get.mockResolvedValue({ data: { items: [], total: 0, page: 1, page_size: 20, pages: 0 } })
    await adminLotteryAPI.ledger(2, 3, 4)
    expect(get).toHaveBeenCalledWith('/admin/lottery/ledger', { params: { page: 2, page_size: 20, pool_id: 3, user_id: 4 } })
  })
})
