import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import OpsLatencyChart from '../OpsLatencyChart.vue'

vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('vue-chartjs', () => ({
  Bar: { name: 'Bar', props: ['data', 'options'], template: '<div class="bar-chart" />' },
}))
enableAutoUnmount(afterEach)

const data = {
  start_time: '', end_time: '', platform: 'openai', total_requests: 12,
  buckets: [{ range: '0-100ms', count: 5 }, { range: '100-500ms', count: 7 }],
}
const global = { stubs: { HelpTooltip: true, EmptyState: true, Icon: true } }

describe('OpsLatencyChart', () => {
  it('uses readable stable chart styling and exposes the bucket values without a canvas', () => {
    const w = mount(OpsLatencyChart, { props: { latencyData: data, loading: false }, global })
    const chart = w.getComponent({ name: 'Bar' })
    expect(chart.props('data').datasets[0].data).toEqual([5, 7])
    expect(chart.props('options').animation).toBe(false)
    expect(chart.props('options').scales.x.ticks.font.size).toBe(12)
    expect(chart.props('options').scales.y.ticks.precision).toBe(0)
    expect(chart.attributes('aria-hidden')).toBe('true')
    expect(w.get('table').classes()).toContain('sr-only')
    expect(w.findAll('th').map(cell => cell.text())).toEqual(['0-100ms', '100-500ms'])
    expect(w.findAll('td').map(cell => cell.text())).toEqual(['5', '7'])
    expect(w.get('h3').element.parentElement!.classList.contains('flex-wrap')).toBe(true)
  })

  it('keeps loaded data visible during refresh and distinguishes initial loading from empty', async () => {
    const w = mount(OpsLatencyChart, { props: { latencyData: null, loading: true }, global })
    expect(w.text()).toContain('common.loading')
    expect(w.find('table').exists()).toBe(false)
    await w.setProps({ loading: false })
    expect(w.findComponent({ name: 'EmptyState' }).exists()).toBe(true)
    await w.setProps({ latencyData: data, loading: true })
    expect(w.find('.bar-chart').exists()).toBe(true)
    expect(w.attributes('aria-busy')).toBe('true')
    expect(w.findAll('td')).toHaveLength(2)
  })
})
