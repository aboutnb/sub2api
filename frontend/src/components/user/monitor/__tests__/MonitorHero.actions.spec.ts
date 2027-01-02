import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import MonitorHero from '../MonitorHero.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('monitor toolbar actions', () => {
  it('uses shared pressed actions and preserves controlled range selection', async () => {
    const wrapper = mount(MonitorHero, {
      props: { overallStatus: 'operational', intervalSeconds: 30, window: '7d', loading: false, sortByAvailability: false },
      global: { stubs: { Icon: true, AutoRefreshButton: true } },
    })
    const options = wrapper.get('[role="group"]').findAll('button')
    expect(options).toHaveLength(3)
    for (const option of options) {
      expect(option.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
      expect(option.attributes('type')).toBe('button')
    }
    expect(options[0].attributes('aria-pressed')).toBe('true')
    await options[1].trigger('click')
    expect(wrapper.emitted('update:window')).toEqual([['15d']])
    await wrapper.setProps({ window: '15d' })
    expect(options[0].attributes('aria-pressed')).toBe('false')
    expect(options[1].attributes('aria-pressed')).toBe('true')
    const sort = wrapper.get('[title="channelStatus.sortBy24h"]')
    await sort.trigger('click')
    expect(wrapper.emitted('update:sortByAvailability')).toEqual([[true]])
    await wrapper.setProps({ sortByAvailability: true })
    expect(sort.attributes('aria-pressed')).toBe('true')
    expect(sort.attributes('title')).toBe('channelStatus.defaultOrder')
    const refresh = wrapper.get('[aria-label="common.refresh"]')
    await wrapper.setProps({ loading: true })
    await refresh.trigger('click')
    expect(wrapper.emitted('refresh')).toBeUndefined()
    await wrapper.setProps({ loading: false })
    await refresh.trigger('click')
    expect(wrapper.emitted('refresh')).toHaveLength(1)
    wrapper.unmount()
  })
})
