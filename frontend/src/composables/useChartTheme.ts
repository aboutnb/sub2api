import { computed } from 'vue'
import { usePreferredReducedMotion } from '@vueuse/core'
import type { ChartOptions } from 'chart.js'
import { useThemeMode } from '@/composables/useThemeMode'
import { applyChartStyle, type StyledChartType } from '@/utils/chartStyle'

const SERIES_COUNT = 12

const lightFallback = {
  text: '#4e3742',
  mutedText: '#6c535f',
  grid: 'rgb(108 83 95 / 0.10)',
  tooltipBackground: '#ffffff',
  tooltipTitle: '#3b2731',
  tooltipBody: '#4e3742',
  tooltipBorder: '#e9dbe2',
  series: [
    '#a34f70', '#4f817b', '#b0774d', '#956779', '#a48742', '#847197',
    '#6084a5', '#578467', '#bc5b65', '#7c894f', '#548b9b', '#a17c91',
  ],
  seriesSoft: [
    'rgb(163 79 112 / 0.08)', 'rgb(79 129 123 / 0.08)', 'rgb(176 119 77 / 0.08)',
    'rgb(149 103 121 / 0.08)', 'rgb(164 135 66 / 0.08)', 'rgb(132 113 151 / 0.08)',
    'rgb(96 132 165 / 0.08)', 'rgb(87 132 103 / 0.08)', 'rgb(188 91 101 / 0.08)',
    'rgb(124 137 79 / 0.08)', 'rgb(84 139 155 / 0.08)', 'rgb(161 124 145 / 0.08)',
  ],
}

const darkFallback = {
  text: '#e7d3dd',
  mutedText: '#d2bac7',
  grid: 'rgb(210 186 199 / 0.10)',
  tooltipBackground: '#31252d',
  tooltipTitle: '#f8ebf1',
  tooltipBody: '#e7d3dd',
  tooltipBorder: '#4a3843',
  series: [
    '#d68fab', '#83b6ad', '#d5a17e', '#bb8d9f', '#cdb178', '#ae9bc2',
    '#8daecb', '#92b79b', '#e1959b', '#b0bc86', '#80b6c2', '#c0a0b4',
  ],
  seriesSoft: [
    'rgb(214 143 171 / 0.10)', 'rgb(131 182 173 / 0.10)', 'rgb(213 161 126 / 0.10)',
    'rgb(187 141 159 / 0.10)', 'rgb(205 177 120 / 0.10)', 'rgb(174 155 194 / 0.10)',
    'rgb(141 174 203 / 0.10)', 'rgb(146 183 155 / 0.10)', 'rgb(225 149 155 / 0.10)',
    'rgb(176 188 134 / 0.10)', 'rgb(128 182 194 / 0.10)', 'rgb(192 160 180 / 0.10)',
  ],
}

export interface ChartThemePalette {
  fontFamily: string
  text: string
  mutedText: string
  grid: string
  tooltipBackground: string
  tooltipTitle: string
  tooltipBody: string
  tooltipBorder: string
  series: string[]
  seriesSoft: string[]
}

function readToken(styles: CSSStyleDeclaration | null, token: string, fallback: string): string {
  return styles?.getPropertyValue(token).trim() || fallback
}

/**
 * Reactive, semantic color source for every Chart.js/ECharts wrapper.
 * Reading `isDark` makes the computed palette invalidate when the root theme
 * class changes, while CSS custom properties remain the single visual source.
 */
export function useChartTheme() {
  const { isDark } = useThemeMode()
  const reducedMotion = usePreferredReducedMotion()

  const chartTheme = computed<ChartThemePalette>(() => {
    const fallback = isDark.value ? darkFallback : lightFallback
    const styles = typeof window === 'undefined' || typeof document === 'undefined'
      ? null
      : window.getComputedStyle(document.documentElement)

    return {
      fontFamily: readToken(styles, '--av-font-sans', '"Avenir Next", "Trebuchet MS", sans-serif'),
      text: readToken(styles, '--av-chart-text', fallback.text),
      mutedText: readToken(styles, '--av-chart-muted-text', fallback.mutedText),
      grid: readToken(styles, '--av-chart-grid', fallback.grid),
      tooltipBackground: readToken(styles, '--av-chart-tooltip-background', fallback.tooltipBackground),
      tooltipTitle: readToken(styles, '--av-chart-tooltip-title', fallback.tooltipTitle),
      tooltipBody: readToken(styles, '--av-chart-tooltip-body', fallback.tooltipBody),
      tooltipBorder: readToken(styles, '--av-chart-tooltip-border', fallback.tooltipBorder),
      series: Array.from({ length: SERIES_COUNT }, (_, index) =>
        readToken(styles, `--av-chart-series-${index + 1}`, fallback.series[index])
      ),
      seriesSoft: Array.from({ length: SERIES_COUNT }, (_, index) =>
        readToken(styles, `--av-chart-series-${index + 1}-soft`, fallback.seriesSoft[index])
      ),
    }
  })

  const seriesColor = (index: number): string => {
    const colors = chartTheme.value.series
    return colors[((index % colors.length) + colors.length) % colors.length]
  }

  const seriesSoftColor = (index: number): string => {
    const colors = chartTheme.value.seriesSoft
    return colors[((index % colors.length) + colors.length) % colors.length]
  }

  const themedOptions = <T extends StyledChartType, O extends NonNullable<ChartOptions<T>>>(type: T, factory: () => O) =>
    computed(() => applyChartStyle(type, factory(), chartTheme.value, reducedMotion.value === 'reduce'))

  return {
    isDark,
    chartTheme,
    seriesColor,
    seriesSoftColor,
    themedOptions,
  }
}
