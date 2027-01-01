import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { i18n, loadLocaleMessages } from '@/i18n'
import { clientRows, connectionExample, publicEndpoint } from '@/components/home/clients'
import { type ModelPlazaResponse } from '@/api/modelPlaza'

import HomeView from '../HomeView.vue'

const { appStore, auth, getModelPlaza, copyToClipboard } = vi.hoisted(() => ({
  auth: { isAuthenticated: false, isSimpleMode: false, isAdmin: false },
  getModelPlaza: vi.fn(),
  copyToClipboard: vi.fn(),
  appStore: {
    cachedPublicSettings: {} as Record<string, unknown>,
    siteLogo: '',
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/api/modelPlaza', () => ({ getModelPlaza }))
vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard, copied: false })
}))

enableAutoUnmount(afterEach)

function mountHome(settings: Record<string, unknown> = {}) {
  appStore.cachedPublicSettings = settings
  return mount(HomeView, { global: { plugins: [i18n] } })
}

describe('HomeView fixed homepage', () => {
  beforeAll(async () => {
    await loadLocaleMessages('zh')
    await loadLocaleMessages('en')
  })
  afterEach(() => vi.unstubAllGlobals())
  beforeEach(() => {
    vi.stubGlobal('IntersectionObserver', undefined)
    i18n.global.locale.value = 'zh'
    auth.isAuthenticated = auth.isAdmin = auth.isSimpleMode = false
    getModelPlaza.mockReset().mockResolvedValue({ groups: [] })
    copyToClipboard.mockReset().mockResolvedValue(true)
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
    expect(wrapper.get('#av-hero-title').text()).toBe('换模型，不换工具。')
    expect(wrapper.get('.av-intro p').text()).toContain('一个 API')
    expect(wrapper.get('.av-landscape').attributes('aria-hidden')).toBe('true')
    expect(wrapper.get('#av-quickstart h2').text()).toBe('你的工具，怎么接？')
    expect(wrapper.get('.av-studio a[href="/infinite-canvas"]').text()).toBe('无限画布')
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

  it('keeps the artwork decorative and both client tracks inside the full-screen hero', () => {
    const wrapper = mountHome()
    const hero = wrapper.get('.av-hero')
    const landscape = hero.get('[aria-hidden="true"].av-landscape')
    expect(landscape.findAll('.av-beacon .av-wave')).toHaveLength(3)
    expect(landscape.find('.av-plane .av-glider').exists()).toBe(true)
    expect(landscape.find('.av-plane .av-trail').exists()).toBe(true)
    const link = wrapper.get('.av-header nav a[href="#av-models"]')
    const clients = hero.get(link.attributes('href'))
    expect(clients.findAll('.av-client-row')).toHaveLength(2)
    expect(wrapper.findAll('#av-models')).toHaveLength(1)
    expect(link.text()).toBe(clients.attributes('aria-label'))
    expect(clients.attributes('tabindex')).toBe('-1')
  })

  it('reveals a frosted bar on upward scroll without moving the landscape or reacting to jitter', async () => {
    vi.stubGlobal('scrollY', 0)
    const wrapper = mountHome()
    const bar = wrapper.get('.av-topbar')
    const scroll = async (y: number) => {
      vi.stubGlobal('scrollY', y)
      window.dispatchEvent(new Event('scroll'))
      await wrapper.vm.$nextTick()
    }
    expect(bar.find('.av-landscape').exists()).toBe(false)
    expect(bar.classes()).not.toContain('av-glass')
    await scroll(40)
    expect(bar.classes()).toContain('av-glass')
    expect(bar.classes()).not.toContain('av-hidden')
    await scroll(240)
    expect(bar.classes()).toContain('av-hidden')
    await scroll(237)
    expect(bar.classes()).toContain('av-hidden')
    await scroll(210)
    expect(bar.classes()).not.toContain('av-hidden')
    expect(bar.classes()).toContain('av-glass')
    await scroll(213)
    expect(bar.classes()).not.toContain('av-hidden')
    await scroll(0)
    expect(bar.classes()).not.toContain('av-glass')
    expect(bar.classes()).not.toContain('av-hidden')
  })

  it('keeps the navigation accessible on restored pages and while the mobile menu is open', async () => {
    vi.stubGlobal('scrollY', 280)
    const wrapper = mountHome()
    const bar = wrapper.get('.av-topbar')
    expect(bar.classes()).toContain('av-glass')
    expect(bar.classes()).not.toContain('av-hidden')
    await wrapper.get('.av-menu').trigger('click')
    vi.stubGlobal('scrollY', 400)
    window.dispatchEvent(new Event('scroll'))
    await wrapper.vm.$nextTick()
    expect(bar.classes()).not.toContain('av-hidden')
    expect(wrapper.get('#av-nav').classes()).toContain('av-open')
    await wrapper.get('.av-connect').trigger('click')
    expect(wrapper.get('.av-menu').attributes('aria-expanded')).toBe('false')
  })

  it.each(['/flowai-logo-mark.svg', '/aivoza-logo-mark.svg', '/logo.svg'])(
    'uses the A1 homepage mark instead of the old bundled mark %s',
    (site_logo) => {
      const wrapper = mountHome({ site_logo })
      expect(wrapper.get('.av-brand-mark').attributes('src')).toBe('/home-art/aivoza.svg')
      expect(appStore.cachedPublicSettings.site_logo).toBe(site_logo)
    }
  )

  it('uses the A1 mark in both themes when no custom logo is configured', async () => {
    const wrapper = mountHome()
    expect(wrapper.get('.av-brand-mark').attributes('src')).toBe('/home-art/aivoza.svg')

    await wrapper.get('.av-actions button').trigger('click')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(wrapper.get('.av-brand-mark').attributes('src')).toBe('/home-art/aivoza.svg')
    await wrapper.get('.av-actions button').trigger('click')
    expect(document.documentElement.classList.contains('dark')).toBe(false)
  })

  it('keeps the console, key and keyboard navigation links usable for guests', async () => {
    const wrapper = mountHome()

    expect(wrapper.get('.av-brand').attributes('href')).toBe('/home')
    expect(wrapper.get('.av-dashboard').attributes('href')).toBe('/login')
    expect(wrapper.findAll('a[href="/keys"]')).toHaveLength(2)
    expect(wrapper.get('.av-skip-link').attributes('href')).toBe('#av-quickstart')
    const menu = wrapper.get('.av-menu')
    await menu.trigger('click')
    expect(menu.attributes('aria-expanded')).toBe('true')
    await menu.trigger('keydown', { key: 'Escape' })
    expect(menu.attributes('aria-expanded')).toBe('false')
  })

  it('uses the correct authenticated console and respects feature switches', () => {
    auth.isAuthenticated = true
    const user = mountHome({ image_studio_enabled: true, channel_monitor_enabled: true })
    expect(user.get('.av-dashboard').attributes('href')).toBe('/dashboard')
    expect(user.get('a[href="/image-studio"]').text()).toBe('AI 绘图')
    expect(user.get('a[href="/monitor"]').text()).toBe('渠道状态')
    auth.isAdmin = true
    auth.isSimpleMode = true
    const admin = mountHome({ channel_monitor_enabled: false, image_studio_enabled: true })
    expect(admin.get('.av-dashboard').attributes('href')).toBe('/admin/dashboard')
    expect(admin.find('.av-studio').exists()).toBe(false)
    expect(admin.find('a[href="/monitor"]').exists()).toBe(false)
  })

  it('renders English copy and keeps the canvas independent of AI studio', () => {
    i18n.global.locale.value = 'en'
    const wrapper = mountHome({ image_studio_enabled: false })
    expect(wrapper.get('h1').text()).toBe('Switch models, not tools.')
    expect(wrapper.get('.av-dashboard').attributes('aria-label')).toBe('Go to Dashboard')
    expect(wrapper.get('.av-dashboard-short').text()).toBe('Dashboard')
    expect(wrapper.find('a[href="/image-studio"]').exists()).toBe(false)
    expect(wrapper.find('a[href="/infinite-canvas"]').exists()).toBe(true)
  })

  it('connects the client strip, selector, shell and copy action without loading secrets', async () => {
    const wrapper = mountHome({ api_base_url: 'https://api.example.org/proxy/v1/' })
    expect(wrapper.get('code').text()).toContain('export ANTHROPIC_BASE_URL="https://api.example.org/proxy"')
    const codex = wrapper.findAll('.av-client-row a').find(link => link.text() === 'Codex')!
    await codex.trigger('click')
    expect(wrapper.get('.av-setup h3').text()).toBe('Codex')
    expect(wrapper.get('code').text()).toContain('base_url = "https://api.example.org/proxy/v1"')
    await wrapper.get('.av-setup-head button:last-child').trigger('click')
    await wrapper.findAll('.av-copy')[1].trigger('click')
    expect(copyToClipboard).toHaveBeenCalledWith('$env:AIVOZA_API_KEY="YOUR_API_KEY"')
    await wrapper.get('select').setValue('cherry-studio')
    expect(wrapper.get('.av-setup h3').text()).toBe('Cherry Studio')
    expect(wrapper.findAll('code')).toHaveLength(1)
    expect(wrapper.get('code').text()).toContain('YOUR_API_KEY')
    await wrapper.get('select').setValue('desktop')
    expect(wrapper.get('code').text()).toBe('https://api.example.org/proxy')
    expect(wrapper.get('.av-copy').text()).toBe('复制地址')
  })

  it('has a local setup example for each of the fourteen clients and only accepts plain public endpoints', () => {
    for (const item of clientRows.flat()) {
      expect(connectionExample(item.id, 'https://example.org/v1', false).content).toContain('https://example.org')
    }
    for (const invalid of ['https://foo:bar@example.org', 'https://example.org/?secret=1', 'https://example.org/$env', 'invalid']) {
      expect(publicEndpoint(invalid)).toBe(window.location.origin)
    }
  })

  it('never requests disabled or login-only plaza data for guests', async () => {
    const disabled = mountHome({ model_plaza_enabled: false })
    expect(disabled.find('a[href="/model-plaza"]').exists()).toBe(false)
    expect(disabled.get('.av-hero-actions .av-outline').attributes('href')).toBe('#av-quickstart')
    const locked = mountHome({ model_plaza_enabled: true, model_plaza_require_auth: true })
    expect(locked.get('.av-models').text()).toContain('登录后查看')
    await flushPromises()
    expect(getModelPlaza).not.toHaveBeenCalled()
  })

  it('requests prices on approach, uses published first-tier rates and skips missing and non-token prices', async () => {
    let approach!: () => void
    vi.stubGlobal('IntersectionObserver', class {
      constructor(notify: (entries: { isIntersecting: boolean }[]) => void) {
        approach = () => notify([{ isIntersecting: true }])
      }
      observe() {}
      disconnect() {}
    })
    const groups = [{
      name: 'Example', rate_multiplier: 0.8, user_rate_multiplier: 0.3, models: [
        { name: 'missing', pricing: null },
        { name: 'image', pricing: { billing_mode: 'image', input_price: 1, output_price: 4 } },
        { name: 'chat', pricing: { billing_mode: 'token', input_price: 2e-6, output_price: 4e-6,
          intervals: [{ min_tokens: 0, input_multiplier: 0.5 }] } },
      ]
    }]
    getModelPlaza.mockResolvedValue({ groups } as ModelPlazaResponse)
    auth.isAuthenticated = true
    const wrapper = mountHome({ model_plaza_enabled: true, model_plaza_require_auth: true })
    expect(getModelPlaza).not.toHaveBeenCalled()
    approach()
    await flushPromises()
    expect(getModelPlaza).toHaveBeenCalledOnce()
    expect(wrapper.findAll('.av-price-list strong').map(n => n.text())).toEqual(['chat'])
    expect(wrapper.findAll('.av-price-list b').map(n => n.text())).toEqual(['$0.30', '$1.20'])
    const { signal } = getModelPlaza.mock.calls[0][0]
    wrapper.unmount()
    expect(signal.aborted).toBe(true)
  })

  it('leaves the full plaza link available after a failed preview without fabricating prices', async () => {
    getModelPlaza.mockRejectedValueOnce(new Error('unavailable'))
    const wrapper = mountHome({ model_plaza_enabled: true })
    await flushPromises()
    expect(wrapper.find('.av-price-list').exists()).toBe(false)
    expect(wrapper.get('.av-models [role="status"]').text()).toContain('暂时无法加载价格')
    expect(wrapper.get('.av-models a').attributes('href')).toBe('/model-plaza')
  })

  it('opens configured support contacts from the guest footer without printing the stored JSON', async () => {
    const contacts = [
      { name: 'TG', tag: 'TG', icon: 'users', account: '', url: 'https://t.me/aivoza_notify' },
      { name: '在线客服', tag: '工作日', icon: 'chat', account: 'helpdesk', url: 'javascript:alert(1)' },
    ]
    const wrapper = mountHome({ contact_info: JSON.stringify({ version: 1, contacts }) })
    const footer = wrapper.get('.av-colophon')
    expect(footer.text()).not.toContain('"contacts"')
    const trigger = footer.get('button[aria-haspopup="dialog"]')
    expect(trigger.text()).toBe('联系客服')
    await trigger.trigger('click')
    const dialog = document.body.querySelector<HTMLElement>('[role="dialog"]')!
    expect([...dialog.querySelectorAll('h4')].map(el => el.textContent)).toEqual(['TG', '在线客服'])
    expect(dialog.textContent).toContain('工作日')
    expect(dialog.querySelectorAll('a')).toHaveLength(1)
    expect(dialog.querySelector('a')?.href).toBe(contacts[0].url)
    dialog.querySelector<HTMLButtonElement>('li button')!.click()
    expect(copyToClipboard).toHaveBeenCalledWith('helpdesk')
  })

  it('keeps legacy plain-text contact details readable in the footer dialog', async () => {
    const contact = 'help@example.test\n工作日 9:00–18:00'
    const wrapper = mountHome({ contact_info: contact })
    await wrapper.get('.av-colophon button').trigger('click')
    expect(document.body.querySelector('[role="dialog"]')?.textContent).toContain(contact)
  })

  it.each(['', '  ', '{"version":1,"contacts":[]}'])('hides the footer contact entry for %j', (contact_info) => {
    const footer = mountHome({ contact_info }).get('.av-colophon')
    expect(footer.find('button').exists()).toBe(false)
    expect(footer.text()).not.toContain('联系')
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
