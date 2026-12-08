import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import PlatformUsageBreakdown from '../PlatformUsageBreakdown.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('PlatformUsageBreakdown', () => {
  it('preserves platform ordering and the unmatched total in the accessible detail surface', async () => {
    const wrapper = mount(PlatformUsageBreakdown, {
      props: { today: 4, total: 10, byPlatform: [
        { platform: 'openai', today_actual_cost: 1, total_actual_cost: 2 },
        { platform: 'anthropic', today_actual_cost: 2, total_actual_cost: 5 },
      ] },
      global: { stubs: { Teleport: true } },
    })
    try {
      const trigger = wrapper.get('[role="button"]')
      await trigger.trigger('click')
      const rows = wrapper.findAll('dl > div')
      expect(rows.map(row => row.get('dt').text())).toEqual(['Claude', 'OpenAI', 'admin.users.platformOther'])
      expect(rows[2].get('dd').text()).toContain('$1.0000')
      expect(rows[2].get('dd').text()).toContain('$3.0000')
      expect(trigger.attributes('aria-describedby')).toBe(wrapper.get('[role="tooltip"]').attributes('id'))
    } finally { wrapper.unmount() }
  })

  it('does not show an empty detail trigger for zero usage', () => {
    const wrapper = mount(PlatformUsageBreakdown, { props: { today: 0, total: 0 } })
    expect(wrapper.find('[role="button"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('$0.0000')
    wrapper.unmount()
  })
})

describe('PlatformUsageBreakdown touch controls', () => {
  it('opens details by tapping and dismisses them with another tap, Escape or outside click', async () => {
    const wrapper = mount(PlatformUsageBreakdown, {
      props: { today: 1, total: 2, byPlatform: [{ platform: 'openai', today_actual_cost: 1, total_actual_cost: 2 }] },
      attachTo: document.body,
      global: { stubs: { Teleport: true } },
    })
    const trigger = wrapper.get('[role="button"]')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('true')
    expect(wrapper.text()).toContain('OpenAI')
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    await trigger.trigger('click')
    await trigger.trigger('keydown', { key: 'Escape' })
    expect(trigger.attributes('aria-expanded')).toBe('false')
    await trigger.trigger('click')
    document.body.click()
    await wrapper.vm.$nextTick()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    wrapper.unmount()
  })

  it('does not show a details control for zero usage', () => {
    const wrapper = mount(PlatformUsageBreakdown, { props: { today: 0, total: 0 } })
    expect(wrapper.find('[role="button"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
