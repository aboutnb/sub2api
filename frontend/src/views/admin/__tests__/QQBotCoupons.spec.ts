import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import CouponTemplateSelect from '@/components/admin/qqbot/CouponTemplateSelect.vue'
import en from '@/i18n/locales/en'
import zh from '@/i18n/locales/zh'
import QQBotCouponsView from '../QQBotCouponsView.vue'

vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { id: 1 } }) }))
vi.mock('@/api/admin/paymentCoupons', () => ({
  paymentCouponsAdminAPI: { listTemplates: async () => ({ data: [] }) },
}))

describe('QQ recharge coupon management', () => {
  it.each(['zh', 'en'] as const)('links reward configuration to the active, localized management page (%s)', async locale => {
    const path = '/admin/qqbot/coupons'
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path, component: QQBotCouponsView },
        { path: '/:pathMatch(.*)*', component: CouponTemplateSelect },
      ],
    })
    const i18n = createI18n({ legacy: false, locale, messages: { zh, en } })
    const global = {
      plugins: [i18n, router],
      stubs: { AppLayout: { template: '<main><slot /></main>' }, NewFeatureBadge: true },
    }
    await router.push('/admin/qqbot/activities')
    const picker = mount(CouponTemplateSelect, { global })
    await picker.get('a').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe(path)
    picker.unmount()

    const view = mount(QQBotCouponsView, { global })
    await flushPromises()
    const title = locale === 'zh' ? '充值优惠券' : 'Recharge coupons'
    expect(view.get('nav a[aria-current="page"]').text()).toBe(title)
    expect(view.get('nav span[aria-current="page"]').text()).toBe(title)
    expect(view.get('h1').text()).toBe(title)
    expect(view.findAll('form')).toHaveLength(2)
    expect(view.findAll('.qq-sections section')).toHaveLength(4)
    const search = view.get('.qq-directory input')
    await search.setValue('Webhook')
    expect(view.get('.qq-matches a').attributes('href')).toBe('/admin/qqbot/config?tab=connection')
    await search.setValue(locale === 'zh' ? '静默' : 'quiet hours')
    expect(view.get('.qq-matches a').attributes('href')).toBe('/admin/qqbot/config?tab=notifications')
    await search.trigger('keydown.esc')
    expect(view.findAll('.qq-pages a')).toHaveLength(8)
    expect(view.find('a[href="/admin/qq-community"]').exists()).toBe(false)
    expect(view.find('a[href^="/admin/settings"]').exists()).toBe(false)
    view.unmount()
  })
})
