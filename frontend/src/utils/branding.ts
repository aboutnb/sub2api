import { sanitizeUrl } from '@/utils/url'

export const DEFAULT_BRAND_LOGO = '/logo.svg'

export function resolveBrandLogo(logoUrl: string | null | undefined, _isDark?: boolean): string {
  const sanitizedLogo = sanitizeUrl(logoUrl ?? '', {
    allowRelative: true,
    allowDataUrl: true,
  })

  return sanitizedLogo || DEFAULT_BRAND_LOGO
}

export function updateFavicon(logoUrl: string): void {
  const sanitizedLogoUrl = sanitizeUrl(logoUrl, {
    allowRelative: true,
    allowDataUrl: true,
  })
  if (!sanitizedLogoUrl) {
    return
  }

  let link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
  if (!link) {
    link = document.createElement('link')
    link.rel = 'icon'
    document.head.appendChild(link)
  }

  link.type = sanitizedLogoUrl.endsWith('.svg') ? 'image/svg+xml' : 'image/x-icon'
  link.href = sanitizedLogoUrl
}
