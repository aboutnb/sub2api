import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import AccountPerformanceCell from '../AccountPerformanceCell.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('account performance actions', () => {
  it('distinguishes missing samples, collected zero, and loading', async () => {
    const wrapper = mount(AccountPerformanceCell, { props: { metrics: { avg_tps: 0, tps_samples: 0 } } })
    expect(wrapper.get('[data-metric="tps"]').text()).toContain('accountPerformance.uncollected')
    await wrapper.setProps({ metrics: { avg_tps: 0, tps_samples: 1 } })
    expect(wrapper.get('[data-metric="tps"]').text()).toContain('0.0 t/s')
    await wrapper.setProps({ loading: true })
    expect(wrapper.get('[data-metric="tps"]').text()).toContain('accountPerformance.loading')
    wrapper.unmount()
  })

  it('shows generation TPS only when valid stream samples are available', async () => {
    const wrapper = mount(AccountPerformanceCell, { props: { metrics: { avg_generation_tps: 0, generation_tps_samples: 0 } } })
    expect(wrapper.get('[data-metric="generation-tps"]').text()).toContain('accountPerformance.uncollected')
    await wrapper.setProps({ metrics: { avg_generation_tps: 24, generation_tps_samples: 3 } })
    expect(wrapper.get('[data-metric="generation-tps"]').text()).toContain('24.0 t/s')
    wrapper.unmount()
  })

  it.each([false, true])('preserves configuration permissions with compact=%s', async (compact) => {
    const wrapper = mount(AccountPerformanceCell, { props: { compact } })
    expect(wrapper.findAll('[data-metric]')).toHaveLength(6)
    const configure = wrapper.get('[data-testid="performance-configure"]')
    expect(configure.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
    expect(configure.attributes('type')).toBe('button')
    await configure.trigger('click')
    expect(wrapper.emitted('configure')).toHaveLength(1)
    await wrapper.setProps({ canConfigure: false, metrics: { paused: true } })
    expect(wrapper.find('[data-testid="performance-configure"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('accountPerformance.paused')
    wrapper.unmount()
  })

  it.each(['cache-help', 'upstream-error-help'])('provides one accessible trigger for %s', async (id) => {
    const wrapper = mount(AccountPerformanceCell, { global: { stubs: { teleport: true } } })
    const trigger = wrapper.get(`[data-testid="${id}"]`)
    expect(trigger.attributes('role')).toBe('button')
    expect(trigger.attributes('tabindex')).toBe('0')
    expect(trigger.get('svg').exists()).toBe(true)
    expect(trigger.find('button[data-testid]').exists()).toBe(false)
    expect(trigger.attributes('aria-expanded')).toBe('false')
    await trigger.trigger('keydown', { key: 'Enter' })
    expect(trigger.attributes('aria-expanded')).toBe('true')
    await trigger.trigger('click')
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(wrapper.emitted('configure')).toBeUndefined()
    wrapper.unmount()
  })
})
