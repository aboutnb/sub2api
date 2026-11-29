import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const pools = vi.hoisted(() => vi.fn())
const draw = vi.hoisted(() => vi.fn())
const records = vi.hoisted(() => vi.fn())
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string, params?: Record<string, unknown>) => params ? `${key}:${params.amount}` : key, locale: { value: 'en' } }) }
})
vi.mock('@/api/lottery', () => ({ lotteryAPI: { pools, draw, records } }))

import LotteryView from '../LotteryView.vue'

const prize = { id: 1, name: 'Bonus credit', kind: 'balance', weight: 1, stock: 4, enabled: true, available: true, amount: 5, plan_name: '', validity_days: 0, probability: 1 }
const pool = { id: 2, name: 'Recharge pool', mode: 'single', threshold: 10, grant_enabled: true, draw_enabled: true, available: 1, debt: 0, progress: 0, prizes: [prize] }

describe('LotteryView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.stubGlobal('matchMedia', vi.fn(() => ({ matches: false })))
    pools.mockResolvedValue([pool])
    records.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 10, pages: 0 })
    draw.mockResolvedValue({ id: 3, pool_id: 2, user_id: 7, prize, created_at: '2026-01-01T00:00:00Z' })
  })
  afterEach(() => vi.unstubAllGlobals())

  it('loads real prizes without a sidebar probability list', async () => {
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    expect(wrapper.text()).toContain('Recharge pool')
    expect(wrapper.text()).toContain('lottery.singleRule:$10.00')
    expect(wrapper.text()).not.toContain('USD')
    expect(wrapper.text()).toContain('Bonus credit')
    expect(wrapper.text()).not.toContain('100.00%')
    expect(wrapper.find('aside').exists()).toBe(false)
  })

  it('draws from the selected pool and refreshes remaining tickets', async () => {
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    await wrapper.get('button.wheel-button').trigger('click')
    await flushPromises()
    expect(draw).toHaveBeenCalledWith(2)
    expect(wrapper.get('button.wheel-button').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[role=status]').exists()).toBe(false)
    await wrapper.get('.wheel').trigger('transitionend')
    await flushPromises()
    expect(pools).toHaveBeenCalledTimes(2)
    expect(wrapper.get('.wheel').attributes('style')).toContain('rotate(1440deg)')
    expect(wrapper.text()).toContain('Bonus credit')
  })

  it('keeps an in-flight draw on its originating pool and ignores repeated clicks', async () => {
    pools.mockResolvedValue([pool, { ...pool, id: 9, name: 'Second' }])
    let settle!: () => void
    draw.mockImplementationOnce(() => new Promise(resolve => {
      settle = () => resolve({ id: 4, pool_id: 2, prize })
    }))
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    const button = wrapper.get('button.wheel-button')
    await button.trigger('click')
    await button.trigger('click')
    await wrapper.get('nav button:last-child').trigger('click')
    expect(draw).toHaveBeenCalledTimes(1)
    expect(wrapper.get('section h2').text()).toBe('Recharge pool')
    settle()
    await flushPromises()
    await wrapper.get('.wheel').trigger('transitionend')
    await flushPromises()
    await wrapper.get('nav button:last-child').trigger('click')
    expect(wrapper.get('section h2').text()).toBe('Second')
    expect(wrapper.find('[role=status]').exists()).toBe(false)
  })

  it.each([{ available: 0 }, { draw_enabled: false }, { prizes: [] }])('disables drawing for unavailable pools: %j', async (override) => {
    pools.mockResolvedValue([{ ...pool, ...override }])
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    expect(wrapper.get('.wheel-button').attributes('disabled')).toBeDefined()
    await wrapper.get('.wheel-button').trigger('click')
    expect(draw).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('releases the draw lock on API failure without displaying a fake result', async () => {
    draw.mockRejectedValueOnce(new Error('offline'))
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    await wrapper.get('.wheel-button').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toBe('lottery.drawFailed')
    expect(wrapper.find('[role=status]').exists()).toBe(false)
    expect(wrapper.get('.wheel-button').attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })

  it('aligns the wheel with the server-selected second prize', async () => {
    const second = { ...prize, id: 8, name: 'Second prize' }
    pools.mockResolvedValue([{ ...pool, prizes: [prize, second, { ...prize, id: 9 }] }])
    draw.mockResolvedValue({ id: 10, pool_id: 2, prize: second })
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    await wrapper.get('.wheel-button').trigger('click')
    await flushPromises()
    expect(wrapper.get('.wheel').attributes('style')).toContain('rotate(1680deg)')
    await wrapper.get('.wheel').trigger('transitionend')
    await flushPromises()
    expect(wrapper.get('[role=status]').text()).toContain('Second prize')
    wrapper.unmount()
  })

  it('reveals the result immediately with reduced motion', async () => {
    vi.stubGlobal('matchMedia', vi.fn(() => ({ matches: true })))
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    await wrapper.get('.wheel-button').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role=status]').text()).toContain('Bonus credit')
    expect(wrapper.get('.wheel-button').attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })
})
