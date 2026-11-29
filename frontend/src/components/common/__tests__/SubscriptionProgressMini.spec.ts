import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import SubscriptionProgressMini from '../SubscriptionProgressMini.vue'
const store = vi.hoisted(() => ({ activeSubscriptions: [] as unknown[], hasActiveSubscriptions: true, fetchActiveSubscriptions: vi.fn().mockResolvedValue(undefined) }))
vi.mock('@/stores', () => ({ useSubscriptionStore: () => store, useAppStore: () => ({ cachedPublicSettings: { subscription_expiration_enabled: true } }) }))
vi.mock('@/utils/featureFlags', () => ({ FeatureFlags: { subscription: 'subscription' }, isFeatureFlagEnabled: () => true }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)
beforeEach(() => { vi.useFakeTimers(); vi.setSystemTime(new Date(2026, 8, 22, 12)) })
afterEach(() => vi.useRealTimers())
describe('subscription expiry calendar labels', () => {
  it('keeps quota indicators readable and bounded with warning colors intact', async () => {
    store.activeSubscriptions = [{
      id: 1, group_id: 1,
      group: { name: 'Plan A', daily_limit_usd: 100, weekly_limit_usd: 100, monthly_limit_usd: 100 },
      daily_usage_usd: -1, weekly_usage_usd: 75, monthly_usage_usd: 150,
    }]
    const w = mount(SubscriptionProgressMini, { global: { stubs: { Icon: true, RouterLink: true } } })
    await w.get('button').trigger('click')
    const bars = w.findAll('[role="progressbar"]')
    expect(bars).toHaveLength(3)
    for (const [index, period] of ['daily', 'weekly', 'monthly'].entries()) {
      expect(bars[index].attributes('aria-label')).toBe(`Plan A subscriptionProgress.${period}`)
      expect(bars[index].attributes('aria-valuemin')).toBe('0')
      expect(bars[index].attributes('aria-valuemax')).toBe('100')
      expect(bars[index].attributes('aria-valuenow')).toBe(String([0, 75, 100][index]))
      expect(bars[index].get('div').classes()).toContain(['bg-primary-500', 'bg-orange-500', 'bg-red-500'][index])
      expect(bars[index].get('div').classes()).toContain('motion-reduce:transition-none')
      const amount = bars[index].element.nextElementSibling!
      expect(amount.classList.contains('text-xs')).toBe(true)
      expect(amount.classList.contains('[overflow-wrap:anywhere]')).toBe(true)
    }
  })

  it('uses a flat panel with wrapping plan names and an accessible all-plans action', async () => {
    const name = 'Long-plan-name-'.repeat(12)
    store.activeSubscriptions = [{ id: 1, group_id: 1, group: { name } }]
    const w = mount(SubscriptionProgressMini, {
      global: { stubs: { transition: true, Icon: true, RouterLink: { template: '<a><slot /></a>' } } },
    })
    await w.get('button').trigger('click')
    const panel = w.get('#subscription-progress-popover')
    expect(panel.classes()).toContain('bg-surface')
    expect(panel.classes()).not.toContain('shadow-xl')
    const plan = panel.findAll('span').find(span => span.text() === name)!
    expect(plan.classes()).toContain('[overflow-wrap:anywhere]')
    expect(plan.element.parentElement!.classList.contains('flex-wrap')).toBe(true)
    expect(panel.get('a').classes()).toContain('min-h-11')
    await panel.get('a').trigger('click')
    expect(w.get('#subscription-progress-trigger').attributes('aria-expanded')).toBe('false')
    await vi.advanceTimersByTimeAsync(300)
    expect(w.find('#subscription-progress-popover').exists()).toBe(false)
  })

  it.each([
    [new Date(2026, 8, 22, 18), 'expiresToday'],
    [new Date(2026, 8, 23, 18), 'expiresTomorrow'],
    [new Date(2026, 8, 22, 12), 'expired'],
    [new Date(2026, 8, 25, 12), 'daysRemaining'],
  ])('labels %s as %s', async (expires, label) => {
    store.activeSubscriptions = [{ id: 1, group_id: 1, expires_at: expires.toISOString(), group: { name: 'Plan' } }]
    const w = mount(SubscriptionProgressMini, { global: { stubs: { Icon: true, RouterLink: true } } })
    await w.get('button').trigger('click')
    expect(w.text()).toContain('subscriptionProgress.' + label)
  })
})
