import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import HeaderOverrideJsonTools from '../HeaderOverrideJsonTools.vue'

const { showError } = vi.hoisted(() => ({ showError: vi.fn() }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))

const originalScrollIntoView = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'scrollIntoView')

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
  showError.mockClear()
  if (originalScrollIntoView) Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', originalScrollIntoView)
  else Reflect.deleteProperty(HTMLElement.prototype, 'scrollIntoView')
})

describe('HeaderOverrideJsonTools', () => {
  it('preserves rows on invalid JSON and returns focus after applying valid JSON', async () => {
    HTMLElement.prototype.scrollIntoView = vi.fn()
    const wrapper = mount(HeaderOverrideJsonTools, { attachTo: document.body, props: { rows: [{ name: 'x-existing', value: 'keep' }] } })
    const trigger = wrapper.get('button[aria-expanded]')
    await trigger.trigger('click')
    await flushPromises()
    const input = wrapper.get('textarea')
    expect(document.activeElement).toBe(input.element)
    expect(input.attributes('aria-label')).toBe('admin.accounts.headerOverride.importJson')
    await input.setValue('{invalid')
    const apply = wrapper.findAll('button').find(button => button.text() === 'admin.accounts.headerOverride.importJsonApply')!
    await apply.trigger('click')
    expect(showError).toHaveBeenCalled()
    expect(wrapper.emitted('update:rows')).toBeUndefined()
    await input.setValue('{"x-preview":"local-only"}')
    await apply.trigger('click')
    expect(wrapper.emitted('update:rows')?.[0]).toEqual([[{ name: 'x-preview', value: 'local-only' }]])
    expect(wrapper.find('textarea').exists()).toBe(false)
    expect(document.activeElement).toBe(trigger.element)
    wrapper.unmount()
  })

  it('closes only the import panel on Escape and restores trigger focus', async () => {
    HTMLElement.prototype.scrollIntoView = vi.fn()
    const wrapper = mount(HeaderOverrideJsonTools, { attachTo: document.body, props: { rows: [] } })
    const trigger = wrapper.get('button[aria-expanded]')
    await trigger.trigger('click')
    await flushPromises()
    const outerEscape = vi.fn()
    document.addEventListener('keydown', outerEscape)
    await wrapper.get('textarea').trigger('keydown', { key: 'Escape' })
    expect(outerEscape).not.toHaveBeenCalled()
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(trigger.element)
    document.removeEventListener('keydown', outerEscape)
    wrapper.unmount()
  })
})
