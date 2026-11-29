import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import DailyRevenueChart from '../DailyRevenueChart.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: { value: 'en-US' } }) }))
vi.mock('vue-chartjs', () => ({ Line: { name: 'Line', props: ['data', 'options'], template: '<canvas />' } }))

describe('daily revenue presentation', () => {
  it('keeps currencies separate in the chart and accessible daily table', () => {
    const wrapper = mount(DailyRevenueChart, { props: { data: [
      { date: '2026-11-27', amount: { USD: 12, CNY: 70 }, count: 3 },
      { date: '2026-11-28', amount: { USD: 4 }, count: 1 },
    ] } })
    const chart = wrapper.getComponent({ name: 'Line' })
    const datasets = chart.props('data').datasets
    expect(datasets[0].data).toEqual([70, 0])
    expect(datasets[1].data).toEqual([12, 4])
    expect(datasets[0].fill).toBe(false)
    expect(datasets[2]).toMatchObject({ data: [3, 1], yAxisID: 'y1', borderDash: [5, 4] })
    expect(wrapper.get('table').text()).toContain('$12.00')
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
    expect(wrapper.get('[role="region"]').attributes('tabindex')).toBe('0')
    wrapper.unmount()
  })

  it('hides stale details while loading and handles empty data', async () => {
    const wrapper = mount(DailyRevenueChart, { props: { data: [{ date: '2026-11-28', amount: { USD: 4 }, count: 1 }], loading: true } })
    expect(wrapper.find('details').exists()).toBe(false)
    await wrapper.setProps({ loading: false, data: [] })
    expect(wrapper.find('canvas').exists()).toBe(false)
    expect(wrapper.text()).toContain('payment.admin.noData')
    wrapper.unmount()
  })
})
