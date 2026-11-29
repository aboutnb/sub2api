import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import { describe, expect, it } from 'vitest'
import SmartOpsNav from '../SmartOpsNav.vue'

const paths = ['/admin/priority-scheduling', '/admin/channel-operations', '/admin/profit-operations']

describe('operations navigation', () => {
  it.each(paths)('keeps the operations pages reachable from %s', async path => {
    const router = createRouter({ history: createMemoryHistory(), routes: paths.map(path => ({ path, component: { template: '<div />' } })) })
    await router.push(path)
    await router.isReady()
    const i18n = createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: {} } })
    const wrapper = mount(SmartOpsNav, { global: { plugins: [router, i18n] } })
    expect(wrapper.findAll('a').map(a => a.attributes('href'))).toEqual(paths)
    expect(wrapper.get('a[aria-current="page"]').attributes('href')).toBe(path)
    const next = paths[(paths.indexOf(path) + 1) % paths.length]!
    await wrapper.get(`a[href="${next}"]`).trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe(next)
    expect(wrapper.get('a[aria-current="page"]').attributes('href')).toBe(next)
    wrapper.unmount()
  })
})
