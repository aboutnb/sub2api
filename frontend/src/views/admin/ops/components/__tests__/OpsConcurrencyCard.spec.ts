import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import OpsConcurrencyCard from '../OpsConcurrencyCard.vue'

const api = vi.hoisted(() => ({
  getConcurrencyStats: vi.fn(), getAccountAvailabilityStats: vi.fn(), getUserConcurrencyStats: vi.fn(),
}))
vi.mock('@/api/admin/ops', () => ({ opsAPI: api }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))
enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.resetAllMocks()
  api.getAccountAvailabilityStats.mockResolvedValue({ enabled: true, platform: {} })
  api.getUserConcurrencyStats.mockResolvedValue({ users: [] })
  vi.spyOn(console, 'error').mockImplementation(() => {})
})
afterEach(() => vi.restoreAllMocks())

describe('OpsConcurrencyCard states', () => {
  it('distinguishes pending, error and successful empty responses with inline recovery', async () => {
    let reject!: (error: Error) => void
    api.getConcurrencyStats.mockReturnValueOnce(new Promise((_, fail) => { reject = fail }))
    const w = mount(OpsConcurrencyCard, { props: { refreshToken: 0 } })
    expect(w.get('[role="status"]').text()).toBe('common.loading')
    expect(w.text()).not.toContain('admin.ops.concurrency.empty')
    reject(new Error('offline'))
    await flushPromises()
    expect(w.get('[role="alert"]').text()).toContain('admin.ops.concurrency.loadFailed')
    expect(w.text()).not.toContain('admin.ops.concurrency.empty')
    api.getConcurrencyStats.mockResolvedValueOnce({ enabled: true, platform: {} })
    await w.get('[role="alert"] button').trigger('click')
    await flushPromises()
    expect(w.find('[role="alert"]').exists()).toBe(false)
    expect(w.text()).toContain('admin.ops.concurrency.empty')
    expect(w.attributes('aria-busy')).toBe('false')
  })

  it('retains populated rows after failed refresh and keeps user view selectable', async () => {
    api.getConcurrencyStats.mockResolvedValueOnce({
      enabled: true, platform: { openai: { max_capacity: 10, current_in_use: 3, waiting_in_queue: 1 } },
    })
    const w = mount(OpsConcurrencyCard, { props: { refreshToken: 0 } })
    await flushPromises()
    expect(w.text()).toContain('OPENAI')
    api.getConcurrencyStats.mockRejectedValueOnce(new Error('offline'))
    await w.get('button[aria-label="common.refresh"]').trigger('click')
    await flushPromises()
    expect(w.text()).toContain('OPENAI')
    expect(w.find('[role="alert"]').exists()).toBe(true)
    const toggle = w.get('button[aria-pressed]')
    expect(toggle.classes()).toContain('btn-ghost')
    await toggle.trigger('click')
    await flushPromises()
    expect(toggle.attributes('aria-pressed')).toBe('true')
    expect(api.getUserConcurrencyStats).toHaveBeenCalledOnce()
  })
})
