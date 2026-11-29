import { describe, expect, it, vi } from 'vitest'
import { formatPlatformBalance } from '../format'

const { locale } = vi.hoisted(() => ({ locale: { value: 'zh-CN' } }))
vi.mock('@/i18n', () => ({ getLocale: () => locale.value, i18n: {} }))

describe('platform balance display', () => {
  it.each(['zh-CN', 'en-US'])('keeps the platform dollar symbol in %s', (language) => {
    locale.value = language
    expect(formatPlatformBalance(1234.5)).toBe('$1,234.50')
    expect(formatPlatformBalance(0.001234)).toBe('$0.001234')
    expect(formatPlatformBalance(null)).toBe('$0.00')
    expect(formatPlatformBalance(undefined)).toBe('$0.00')
  })
})
