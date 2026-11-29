import { beforeEach, describe, expect, it } from 'vitest'

import {
  DEFAULT_BRAND_LOGO,
  resolveBrandLogo,
  updateFavicon,
} from '@/utils/branding'

describe('resolveBrandLogo', () => {
  it('uses the official default logo in either theme', () => {
    expect(resolveBrandLogo('', false)).toBe(DEFAULT_BRAND_LOGO)
    expect(resolveBrandLogo('', true)).toBe(DEFAULT_BRAND_LOGO)
  })

  it('does not replace an explicitly configured logo when switching themes', () => {
    expect(resolveBrandLogo('/flowai-logo-mark.svg', true)).toBe('/flowai-logo-mark.svg')
  })

  it('keeps a custom configured logo unchanged', () => {
    expect(resolveBrandLogo('/uploads/brand.svg', true)).toBe('/uploads/brand.svg')
  })

  it('falls back to the official logo for invalid URLs', () => {
    expect(resolveBrandLogo('javascript:alert(1)', false)).toBe(DEFAULT_BRAND_LOGO)
  })
})

describe('updateFavicon', () => {
  beforeEach(() => {
    document.head.innerHTML = '<link rel="icon" href="/logo.svg">'
  })

  it('replaces the default favicon with the configured logo', () => {
    updateFavicon('https://example.com/custom-logo.png')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.href).toBe('https://example.com/custom-logo.png')
  })

  it('ignores unsafe logo URLs', () => {
    updateFavicon('javascript:alert(1)')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.getAttribute('href')).toBe('/logo.svg')
  })
})
