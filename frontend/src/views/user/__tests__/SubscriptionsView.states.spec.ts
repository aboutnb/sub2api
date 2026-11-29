import { mount, flushPromises } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import en from '@/i18n/locales/en'
import SubscriptionsView from '../SubscriptionsView.vue'

const api = vi.hoisted(() => ({ getMySubscriptions: vi.fn(), showError: vi.fn() }))
vi.mock('@/api/subscriptions', () => ({ default: api }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: api.showError }) }))
vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }) }))

afterEach(() => vi.restoreAllMocks())

describe('Subscription loading states', () => {
  it('labels quota progress and keeps warning thresholds with bounded widths', async () => {
    api.getMySubscriptions.mockResolvedValueOnce([{
      id: 7, group_id: 3, status: 'active', daily_usage_usd: -1,
      weekly_usage_usd: 75, monthly_usage_usd: 150,
      group: { name: 'Plan A', platform: 'openai', daily_limit_usd: 100, weekly_limit_usd: 100, monthly_limit_usd: 100 },
    }])
    const wrapper = mount(SubscriptionsView, { global: {
      plugins: [createI18n({ legacy: false, locale: 'en', messages: { en } })],
      stubs: { AppLayout: { template: '<div><slot /></div>' } },
    } })
    await flushPromises()
    const bars = wrapper.findAll('[role=progressbar]')
    expect(bars.map(bar => bar.attributes('aria-valuenow'))).toEqual(['0', '75', '100'])
    expect(bars.map(bar => bar.attributes('aria-label'))).toEqual([
      `Plan A ${en.userSubscriptions.daily}`, `Plan A ${en.userSubscriptions.weekly}`, `Plan A ${en.userSubscriptions.monthly}`,
    ])
    expect(bars[0].get('div').classes()).toContain('bg-primary-500')
    expect(bars[1].get('div').classes()).toContain('bg-orange-500')
    expect(bars[2].get('div').classes()).toContain('bg-red-500')
    expect(bars[2].get('div').classes()).toContain('motion-reduce:transition-none')
    wrapper.unmount()
  })
  it('distinguishes failure from an empty subscription list and allows recovery', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    api.getMySubscriptions.mockRejectedValueOnce(new Error('offline'))
    let resolve!: (value: unknown[]) => void
    api.getMySubscriptions.mockImplementationOnce(() => new Promise(done => { resolve = done }))
    const wrapper = mount(SubscriptionsView, { global: {
      plugins: [createI18n({ legacy: false, locale: 'en', messages: { en } })],
      stubs: { AppLayout: { template: '<div><slot /></div>' } },
    } })
    expect(wrapper.get('[role="status"]').attributes('aria-label')).toBe(en.common.loading)
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain(en.userSubscriptions.failedToLoad)
    expect(wrapper.text()).not.toContain(en.userSubscriptions.noActiveSubscriptions)
    await wrapper.get('button').trigger('click')
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.find('[role="status"]').exists()).toBe(true)
    expect(wrapper.find('button').exists()).toBe(false)
    resolve([])
    await flushPromises()
    expect(wrapper.text()).toContain(en.userSubscriptions.noActiveSubscriptions)
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
