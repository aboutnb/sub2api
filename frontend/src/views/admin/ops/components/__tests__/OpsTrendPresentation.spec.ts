import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import OpsThroughputTrendChart from '../OpsThroughputTrendChart.vue'
import OpsSwitchRateTrendChart from '../OpsSwitchRateTrendChart.vue'
import OpsErrorTrendChart from '../OpsErrorTrendChart.vue'

vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('vue-chartjs', () => ({
  Line: { name: 'Line', props: ['data', 'options'], template: '<div />' },
}))
enableAutoUnmount(afterEach)
const global = { stubs: { HelpTooltip: true, EmptyState: true } }
const throughputPoint = {
  bucket_start: '2026-11-29T00:00:00Z', request_count: 4,
  token_consumed: 2000, switch_count: 2, qps: 2, tps: 1000,
}
const errorPoint = {
  bucket_start: '2026-11-29T00:00:00Z', error_count_total: 3,
  error_count_sla: 2, business_limited_count: 1,
  upstream_error_count_excl_429_529: 1, upstream_429_count: 0, upstream_529_count: 0,
}

describe('Ops trend presentation', () => {
  it('matches toolbar legend colors to throughput series and retains details action', async () => {
    const w = mount(OpsThroughputTrendChart, {
      props: { points: [throughputPoint], loading: false, timeRange: '1h' }, global,
    })
    const chart = w.getComponent({ name: 'Line' })
    const datasets = chart.props('data').datasets
    for (const [index, id] of ['qps-legend-dot', 'tps-legend-dot'].entries()) {
      const expected = document.createElement('span')
      expected.style.backgroundColor = datasets[index].borderColor
      expect((w.get('[data-testid="' + id + '"]').element as HTMLElement).style.backgroundColor).toBe(expected.style.backgroundColor)
    }
    expect(datasets.map((item: { data: number[] }) => item.data)).toEqual([[2], [1]])
    expect(chart.props('options').animation).toBe(false)
    expect(chart.props('options').scales.y1.ticks.font.size).toBe(12)
    await w.get('[data-testid="throughput-chart-toolbar"] button').trigger('click')
    expect(w.emitted('openDetails')).toHaveLength(1)
  })

  it('keeps switch ratios and error counts unchanged with readable non-animated axes', () => {
    const switchChart = mount(OpsSwitchRateTrendChart, {
      props: { points: [throughputPoint], loading: false, timeRange: '1h' }, global,
    }).getComponent({ name: 'Line' })
    const errorChart = mount(OpsErrorTrendChart, {
      props: { points: [errorPoint], loading: false, timeRange: '1h' }, global,
    }).getComponent({ name: 'Line' })
    expect(switchChart.props('data').datasets[0].data).toEqual([0.5])
    expect(errorChart.props('data').datasets.map((item: { data: number[] }) => item.data)).toEqual([[2], [1], [1]])
    for (const chart of [switchChart, errorChart]) {
      const options = chart.props('options')
      expect(options.animation).toBe(false)
      expect(options.plugins.legend.labels.font.size).toBe(12)
      expect(options.scales.x.ticks.font.size).toBe(12)
      expect(options.scales.x.ticks.maxRotation).toBe(0)
      expect(options.scales.y.ticks.font.size).toBe(12)
    }
  })
})
