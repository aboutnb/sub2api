import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

import HomeView from '../HomeView.vue'

const { appStore } = vi.hoisted(() => ({
  appStore: {
    cachedPublicSettings: {} as Record<string, unknown>,
    siteLogo: '',
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

function mountHome(settings: Record<string, unknown> = {}) {
  appStore.cachedPublicSettings = settings
  return mount(HomeView)
}

describe('HomeView fixed homepage', () => {
  beforeEach(() => {
    appStore.siteLogo = ''
    appStore.cachedPublicSettings = {}
    localStorage.clear()
    document.documentElement.classList.remove('dark')
  })

  it('always renders the reviewed homepage asset and ignores legacy database content', () => {
    const wrapper = mountHome({
      home_content: '<section id="legacy-home">Legacy home</section>',
      compact_home_enabled: true,
    })

    expect(wrapper.get('[data-testid="fixed-home"] .aivoza-home').exists()).toBe(true)
    expect(wrapper.find('#legacy-home').exists()).toBe(false)
    expect(wrapper.find('iframe').exists()).toBe(false)
    expect(wrapper.get('#av-hero-title').text()).toContain('一个 API')
    expect(wrapper.findAll('.av-feature-card')).toHaveLength(3)
  })

  it('uses the configured official logo and escapes it before template interpolation', () => {
    const configuredLogo = `data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg"><text>&'</text></svg>`
    const wrapper = mountHome({ site_logo: configuredLogo })
    const logo = wrapper.get('.av-brand-mark')

    expect(logo.attributes('src')).toBe(configuredLogo)
    expect(wrapper.html()).not.toContain('{{SITE_LOGO}}')
    expect(wrapper.html()).toContain('&quot;http://www.w3.org/2000/svg&quot;')
    expect(wrapper.html()).toContain('&amp;\'')
  })

  it('uses the official bundled logo in both themes when no custom logo is configured', async () => {
    const wrapper = mountHome()
    expect(wrapper.get('.av-brand-mark').attributes('src')).toBe('/logo.svg')

    document.documentElement.classList.add('dark')
    await vi.waitFor(() => {
      expect(wrapper.get('.av-brand-mark').attributes('src')).toBe('/logo.svg')
    })
  })

  it('keeps the static navigation and console entry links intact', () => {
    const wrapper = mountHome()

    expect(wrapper.get('.av-brand').attributes('href')).toBe('/home')
    expect(wrapper.findAll('a[href="/login"]')).toHaveLength(3)
    expect(wrapper.get('.av-skip-link').attributes('href')).toBe('#av-main')
  })

  it('exposes all eight default Aivoza policies in the footer', () => {
    const wrapper = mountHome()
    const links = wrapper.findAll('.av-footer-policies a')

    expect(links).toHaveLength(8)
    expect(links.map(link => link.attributes('href'))).toEqual([
      '/legal/terms', '/legal/usage-policy', '/legal/supported-regions',
      '/legal/service-specific-terms', '/legal/privacy', '/legal/refund',
      '/legal/dpa', '/legal/compliance',
    ])
    expect(wrapper.html()).not.toContain('{{POLICY_LINKS}}')
  })

  it('replaces the model cards with two accessible client rows and local logos', () => {
    const wrapper = mountHome()
    const section = wrapper.get('#av-models')

    expect(section.findAll('.av-client-row')).toHaveLength(2)
    expect(section.findAll('.av-client-list:not([aria-hidden]) li:not([aria-hidden])')).toHaveLength(14)
    expect(section.findAll('.av-client-track')).toHaveLength(2)
    expect(section.findAll('.av-client-duplicate[aria-hidden="true"]')).toHaveLength(2)
    expect(section.find('.av-client-controls').exists()).toBe(false)
    expect(section.find('.av-client-pause').exists()).toBe(false)
    expect(section.findAll('.av-model-card')).toHaveLength(0)
    for (const row of section.findAll('.av-client-row')) {
      expect(row.attributes('tabindex')).toBe('0')
      expect(row.attributes('aria-label')).toContain('可横向滚动')
    }
    for (const logo of section.findAll('img')) {
      expect(logo.attributes('src')).toMatch(/^\/client-logos\/.+\.svg$/)
      expect(logo.attributes('width')).toBe('22')
      expect(logo.attributes('alt')).toBe('')
    }
    expect(section.text()).toContain('通过 Aivoza 统一配置')
    expect(wrapper.html()).not.toContain('{{CLIENT_ROWS}}')
  })

  it('uses configured policy titles and IDs without interpreting them as HTML', () => {
    const wrapper = mountHome({
      login_agreement_documents: [{ id: 'custom/policy', title: '<img src=x onerror=alert(1)>' }],
    })
    const links = wrapper.findAll('.av-footer-policies a')

    expect(links).toHaveLength(1)
    expect(links[0].attributes('href')).toBe('/legal/custom%2Fpolicy')
    expect(links[0].text()).toBe('<img src=x onerror=alert(1)>')
    expect(wrapper.find('.av-footer-policies img').exists()).toBe(false)
  })
})
