import type { CartesianScaleOptions, ChartOptions, ScriptableContext } from 'chart.js'
import type { ChartThemePalette } from '@/composables/useChartTheme'

export type StyledChartType = 'line' | 'bar' | 'doughnut'

/** Share presentation without replacing metric formatting, axes or interactions. */
export function applyChartStyle<T extends StyledChartType>(
  type: T,
  options: NonNullable<ChartOptions<T>>,
  theme: ChartThemePalette,
  reducedMotion: boolean,
): ChartOptions<T> {
  const font = { family: theme.fontFamily, size: 12 }
  const legend = options.plugins?.legend
  const tooltip = options.plugins?.tooltip
  const scales = options.scales && Object.fromEntries(
    Object.entries(options.scales).map(([id, value]) => {
      const scale = value as Partial<CartesianScaleOptions>
      const horizontal = scale.axis === 'x' || id.startsWith('x')
      return [id, {
        ...scale,
        border: { ...scale.border, display: false },
        grid: {
          ...scale.grid,
          color: theme.grid,
          drawTicks: false,
          ...(horizontal ? { display: false } : {}),
        },
        ticks: {
          color: theme.mutedText,
          ...scale.ticks,
          maxTicksLimit: Math.min(scale.ticks?.maxTicksLimit ?? 8, horizontal ? 8 : 5),
          font,
          padding: 8,
          ...(horizontal ? { autoSkip: true, maxRotation: 0, autoSkipPadding: 16 } : {}),
        },
        title: { ...scale.title, font, color: scale.title?.color || theme.mutedText },
      }]
    }),
  )

  return {
    ...options,
    color: theme.text,
    font,
    responsive: true,
    maintainAspectRatio: false,
    animation: reducedMotion || options.animation === false
      ? false
      : { ...options.animation, duration: 220 },
    elements: {
      ...options.elements,
      line: { ...options.elements?.line, borderWidth: 2 },
      point: {
        ...options.elements?.point,
        radius: (context: ScriptableContext<'line'>) => context.dataset.data.length === 1 ? 3 : 0,
        hitRadius: 12, hoverRadius: 4, hoverBorderWidth: 2,
      },
      bar: { ...options.elements?.bar, borderRadius: 4, borderWidth: 0 },
      arc: { ...options.elements?.arc, borderWidth: 0, borderRadius: 3, spacing: 2 },
    },
    plugins: {
      ...options.plugins,
      legend: {
        ...legend,
        position: 'bottom',
        align: 'start',
        labels: {
          ...legend?.labels,
          color: theme.text,
          font,
          usePointStyle: true,
          pointStyle: 'circle',
          boxWidth: 8,
          boxHeight: 8,
          padding: 16,
        },
      },
      tooltip: {
        ...tooltip,
        backgroundColor: theme.tooltipBackground,
        borderColor: theme.tooltipBorder,
        borderWidth: 1,
        titleColor: theme.tooltipTitle,
        bodyColor: theme.tooltipBody,
        footerColor: theme.mutedText,
        titleFont: { ...font, weight: 600 },
        bodyFont: font,
        footerFont: { ...font, size: 11, weight: 400 },
        padding: 12,
        cornerRadius: 10,
        boxWidth: 8,
        boxHeight: 8,
        boxPadding: 4,
        usePointStyle: true,
        bodySpacing: 6,
        titleMarginBottom: 8,
        caretSize: 5,
      },
    },
    ...(scales ? { scales } : {}),
    ...(type === 'doughnut' ? { cutout: '72%', layout: { ...options.layout, padding: 8 } } : {}),
  } as ChartOptions<T>
}
