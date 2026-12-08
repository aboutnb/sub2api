import { describe, expect, it } from 'vitest'
import { applyChartStyle } from '../chartStyle'
import type { ChartThemePalette } from '@/composables/useChartTheme'

const theme: ChartThemePalette = {
  fontFamily: 'Avenir Next', text: '#4e3742', mutedText: '#6c535f', grid: '#e9dbe2',
  tooltipBackground: '#fff', tooltipTitle: '#3b2731', tooltipBody: '#4e3742',
  tooltipBorder: '#e9dbe2', series: ['#a34f70'], seriesSoft: ['#a34f7014'],
}

describe('shared chart presentation', () => {
  it('preserves metric formatters, independent axes and hidden legends', () => {
    const label = () => '$12.00'
    const tick = () => '25%'
    const source = {
      plugins: { legend: { display: false }, tooltip: { callbacks: { label } } },
      scales: { yPercent: { min: 0, max: 100, position: 'right' as const, ticks: { callback: tick }, grid: { drawOnChartArea: false } } },
    }
    const result = applyChartStyle('line', source, theme, false)!
    expect(result.plugins?.tooltip?.callbacks?.label).toBe(label)
    expect(result.plugins?.legend?.display).toBe(false)
    expect(result.scales?.yPercent).toMatchObject({ min: 0, max: 100, position: 'right', ticks: { callback: tick }, grid: { drawOnChartArea: false } })
    expect(source.scales.yPercent).not.toHaveProperty('border')
  })

  it('disables motion for user preference and real-time charts', () => {
    expect(applyChartStyle('bar', {}, theme, true)?.animation).toBe(false)
    expect(applyChartStyle('line', { animation: false }, theme, false)?.animation).toBe(false)
  })
})
