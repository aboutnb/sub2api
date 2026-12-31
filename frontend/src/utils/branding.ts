import { sanitizeUrl } from '@/utils/url'

export const DEFAULT_BRAND_LOGO = '/home-art/aivoza.svg'
export const DEFAULT_FAVICON = '/aivoza-favicon.svg'

// Older installations explicitly saved one of these built-in logos as site_logo.
function isBundledMark(url: string): boolean {
  return url === '/logo.svg' || /^\/(?:aivoza|flowai)-logo-mark(?:-light|-dark)?\.svg$/.test(url)
}

export function resolveBrandLogo(logoUrl: string | null | undefined, _isDark?: boolean): string {
  const sanitizedLogo = sanitizeUrl(logoUrl ?? '', {
    allowRelative: true,
    allowDataUrl: true,
  })

  return !sanitizedLogo || isBundledMark(sanitizedLogo) ? DEFAULT_BRAND_LOGO : sanitizedLogo
}

export function updateFavicon(logoUrl: string): void {
  const sanitizedLogoUrl = sanitizeUrl(logoUrl, {
    allowRelative: true,
    allowDataUrl: true,
  })
  if (logoUrl && !sanitizedLogoUrl) {
    return
  }

  const href = !sanitizedLogoUrl || isBundledMark(sanitizedLogoUrl) ? DEFAULT_FAVICON : sanitizedLogoUrl
  let link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
  if (link?.getAttribute('href') === href) return
  if (!link) {
    link = document.createElement('link')
    link.rel = 'icon'
    document.head.appendChild(link)
  }

  // Let the browser infer custom formats (PNG, ICO, data URLs, etc.).
  if (href === DEFAULT_FAVICON) link.type = 'image/svg+xml'
  else link.removeAttribute('type')
  link.href = href
}
