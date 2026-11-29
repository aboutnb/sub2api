import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'

import UsageStatsCards from '../UsageStatsCards.vue'

enableAutoUnmount(afterEach)

const messages: Record<string, string> = {
  'usage.totalRequests': 'Total Requests',
  'usage.inSelectedRange': 'in selected range',
  'usage.totalTokens': 'Total Tokens',
  'usage.in': 'In',
  'usage.out': 'Out',
  'usage.cacheTotal': 'Cache',
  'usage.cacheBreakdown': 'Cache Token Breakdown',
  'usage.cacheCreationTokensLabel': 'Cache Creation',
  'usage.cacheReadTokensLabel': 'Cache Read',
  'usage.totalCost': 'Total Cost',
  'usage.accountCost': 'Cost',
  'usage.standardCost': 'Standard',
  'usage.avgDuration': 'Avg Duration',
}

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => messages[key] ?? key,
    }),
  }
})

const stats = {
  total_requests: 1,
  total_input_tokens: 100,
  total_output_tokens: 50,
  total_cache_tokens: 34,
  total_cache_creation_tokens: 12,
  total_cache_read_tokens: 22,
  total_tokens: 184,
  total_cost: 0.001,
  total_actual_cost: 0.001,
  total_account_cost: 0.001,
  average_duration_ms: 250,
}

describe('UsageStatsCards', () => {
  it('opens cache token breakdown by click and closes with Escape', async () => {
    const wrapper = mount(UsageStatsCards, {
      props: {
        stats,
      },
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    const text = wrapper.text()
    expect(text).toContain('Cache: 34')
    const trigger = wrapper.get('[role="button"][aria-label="Cache Token Breakdown"]')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    await trigger.trigger('click')
    const tooltip = document.getElementById(trigger.attributes('aria-describedby'))!
    expect(tooltip.textContent).toContain('Cache Token Breakdown')
    expect(tooltip.textContent).toContain('Cache Creation')
    expect(tooltip.textContent).toContain('12')
    expect(tooltip.textContent).toContain('Cache Read')
    expect(tooltip.textContent).toContain('22')
    expect(tooltip.style.display).not.toBe('none')
    await trigger.trigger('keydown', { key: 'Escape' })
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await wrapper.vm.$nextTick()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(tooltip.style.display).toBe('none')
  })

  it('opens the cache detail with a keyboard outside the summary layout', async () => {
    const wrapper = mount(UsageStatsCards, {
      props: {
        stats,
      },
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    const trigger = wrapper.get('[role="button"][aria-label="Cache Token Breakdown"]')
    await trigger.trigger('keydown', { key: 'Enter' })
    const tooltip = document.getElementById(trigger.attributes('aria-describedby'))!
    expect(tooltip).not.toBeNull()
    expect(wrapper.element.contains(tooltip)).toBe(false)
    expect(tooltip.classList.contains('fixed')).toBe(true)
  })
})
