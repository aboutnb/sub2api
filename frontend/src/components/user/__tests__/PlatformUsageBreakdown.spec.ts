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
      await trigger.trigger('focus')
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
