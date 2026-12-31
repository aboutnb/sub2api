import { beforeEach, describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

import {
  DEFAULT_BRAND_LOGO,
  DEFAULT_FAVICON,
  resolveBrandLogo,
  updateFavicon,
} from '@/utils/branding'

describe('resolveBrandLogo', () => {
  it('uses the official default logo in either theme', () => {
    expect(resolveBrandLogo('', false)).toBe(DEFAULT_BRAND_LOGO)
    expect(resolveBrandLogo('', true)).toBe(DEFAULT_BRAND_LOGO)
  })

  it.each([
    '/logo.svg', '/aivoza-logo-mark.svg', '/flowai-logo-mark.svg',
    '/aivoza-logo-mark-dark.svg', '/aivoza-logo-mark-light.svg',
    '/flowai-logo-mark-dark.svg', '/flowai-logo-mark-light.svg',
  ])('maps the old built-in path %s to the A1 mark in both themes', (logo) => {
    expect(resolveBrandLogo(logo, false)).toBe('/home-art/aivoza.svg')
    expect(resolveBrandLogo(logo, true)).toBe('/home-art/aivoza.svg')
  })

  it.each(['/uploads/brand.svg', '/uploads/flowai-logo-mark.svg', 'https://example.com/aivoza-logo-mark.svg'])(
    'keeps a custom logo unchanged across themes: %s', (logo) => {
      expect(resolveBrandLogo(logo, false)).toBe(logo)
      expect(resolveBrandLogo(logo, true)).toBe(logo)
    }
  )

  it('falls back to the official logo for invalid URLs', () => {
    expect(resolveBrandLogo('javascript:alert(1)', false)).toBe(DEFAULT_BRAND_LOGO)
  })
})

describe('updateFavicon', () => {
  beforeEach(() => {
    document.head.innerHTML = '<link rel="icon" href="/logo.svg">'
  })

  it('ships the same square A1 favicon before and after application startup', () => {
    const template = readFileSync(resolve('index.html'), 'utf8')
    const doc = new DOMParser().parseFromString(template, 'text/html')
    const icons = doc.querySelectorAll('link[rel="icon"]')
    expect(icons).toHaveLength(1)
    expect(icons[0].getAttribute('href')).toBe(DEFAULT_FAVICON)
    const svg = readFileSync(resolve('public', DEFAULT_FAVICON.slice(1)), 'utf8')
    const icon = new DOMParser().parseFromString(svg, 'image/svg+xml').documentElement
    expect(icon.tagName).toBe('svg')
    expect(icon.getAttribute('width')).toBe(icon.getAttribute('height'))
    expect(icon.querySelector('title')?.textContent).toBe('Aivoza')
  })

  it.each([
    '', '/logo.svg', '/aivoza-logo-mark.svg', '/flowai-logo-mark.svg',
    '/aivoza-logo-mark-dark.svg', '/aivoza-logo-mark-light.svg',
    '/flowai-logo-mark-dark.svg', '/flowai-logo-mark-light.svg',
  ])('keeps the A1 favicon for the built-in setting "%s"', (logo) => {
    updateFavicon(logo)
    expect(document.querySelector('link[rel="icon"]')?.getAttribute('href')).toBe('/aivoza-favicon.svg')
  })

  it('replaces the default favicon with the configured logo', () => {
    updateFavicon('https://example.com/custom-logo.png')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.href).toBe('https://example.com/custom-logo.png')
    expect(link?.hasAttribute('type')).toBe(false)
    updateFavicon('')
    expect(link?.getAttribute('href')).toBe(DEFAULT_FAVICON)
    expect(link?.type).toBe('image/svg+xml')
  })

  it('preserves custom image paths even if they share an old filename', () => {
    document.head.innerHTML = ''
    updateFavicon('/uploads/flowai-logo-mark.svg')
    updateFavicon('/uploads/flowai-logo-mark.svg')
    expect(document.querySelectorAll('link[rel="icon"]')).toHaveLength(1)
    expect(document.querySelector('link[rel="icon"]')?.getAttribute('href')).toBe('/uploads/flowai-logo-mark.svg')
  })

  it('ignores unsafe logo URLs', () => {
    updateFavicon('javascript:alert(1)')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.getAttribute('href')).toBe('/logo.svg')
  })
})
