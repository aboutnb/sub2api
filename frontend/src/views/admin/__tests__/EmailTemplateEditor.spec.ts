import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { beforeEach, afterEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import en from '@/i18n/locales/en'
import EmailTemplateEditor from '../settings/EmailTemplateEditor.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'

const api = vi.hoisted(() => ({
  getEmailTemplates: vi.fn(), getEmailTemplate: vi.fn(),
  previewEmailTemplate: vi.fn(), restoreOfficialEmailTemplate: vi.fn(),
  updateEmailTemplate: vi.fn(),
}))
const notices = vi.hoisted(() => ({ showError: vi.fn(), showSuccess: vi.fn() }))
vi.mock('@/api', () => ({ adminAPI: { settings: api } }))
vi.mock('@/stores', () => ({ useAppStore: () => notices }))
let wrapper: VueWrapper
const originalScroll = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'scrollIntoView')
const scroll = vi.fn()
const original = { subject: 'Custom subject', html: '<p>Custom body</p>', is_custom: true }
async function setup() {
  wrapper = mount(EmailTemplateEditor, { attachTo: document.body, global: {
    plugins: [createI18n({ legacy: false, locale: 'en', messages: { en } })],
    stubs: { teleport: true },
  } })
  await flushPromises()
  await wrapper.findAll('button').find(button => button.text() === en.admin.settings.emailTemplates.restoreOfficial)!.trigger('click')
  return wrapper.findComponent(ConfirmDialog)
}
beforeEach(() => {
  vi.resetAllMocks()
  HTMLElement.prototype.scrollIntoView = scroll
  api.getEmailTemplates.mockResolvedValue({ events: ['verification_code'], locales: ['en', 'zh'], placeholders: [] })
  api.getEmailTemplate.mockResolvedValue(original)
  api.previewEmailTemplate.mockResolvedValue({ subject: 'Preview', html: '<p>Preview</p>' })
})
afterEach(() => {
  wrapper?.unmount()
  if (originalScroll) Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', originalScroll)
  else Reflect.deleteProperty(HTMLElement.prototype, 'scrollIntoView')
})
describe('Email template restore confirmation', () => {
  it('reveals manual preview without scrolling during automatic template loading', async () => {
    const dialog = await setup()
    expect(scroll).not.toHaveBeenCalled()
    dialog.vm.$emit('cancel'); await flushPromises()
    await wrapper.findAll('button').find(button => button.text() === en.admin.settings.emailTemplates.preview)!.trigger('click')
    await flushPromises()
    const panel = wrapper.get('section[tabindex="-1"]')
    expect(document.activeElement).toBe(panel.element)
    expect(scroll).toHaveBeenCalledWith({ block: 'start', behavior: 'instant' })
    expect(api.updateEmailTemplate).not.toHaveBeenCalled()
  })
  it('keeps the draft intact when restoration is cancelled', async () => {
    const dialog = await setup()
    expect(dialog.props('show')).toBe(true)
    expect(dialog.text()).toContain('English')
    expect(api.restoreOfficialEmailTemplate).not.toHaveBeenCalled()
    dialog.vm.$emit('cancel'); await flushPromises()
    expect(dialog.props('show')).toBe(false)
    expect((wrapper.get('#email-template-subject').element as HTMLInputElement).value).toBe(original.subject)
    expect(api.restoreOfficialEmailTemplate).not.toHaveBeenCalled()
  })
  it('locks the selected template and prevents duplicate pending restoration', async () => {
    let finish!: (value: typeof original) => void
    api.restoreOfficialEmailTemplate.mockImplementation(() => new Promise(resolve => { finish = resolve }))
    const dialog = await setup()
    dialog.vm.$emit('confirm'); await flushPromises()
    expect(dialog.props('pending')).toBe(true)
    expect(wrapper.get('#email-template-event').attributes('disabled')).toBeDefined()
    expect(wrapper.get('#email-template-locale').attributes('disabled')).toBeDefined()
    expect(wrapper.get('#email-template-html').attributes('disabled')).toBeDefined()
    dialog.vm.$emit('confirm'); dialog.vm.$emit('cancel'); await flushPromises()
    expect(api.restoreOfficialEmailTemplate).toHaveBeenCalledTimes(1)
    expect(api.restoreOfficialEmailTemplate).toHaveBeenCalledWith('verification_code', 'en')
    expect(dialog.props('show')).toBe(true)
    finish({ ...original, subject: 'Official', is_custom: false }); await flushPromises()
    expect(dialog.props('show')).toBe(false)
    expect((wrapper.get('#email-template-subject').element as HTMLInputElement).value).toBe('Official')
    expect(notices.showSuccess).toHaveBeenCalled()
  })
  it('preserves the custom template and unlocks editing after a failed restore', async () => {
    api.restoreOfficialEmailTemplate.mockRejectedValue(new Error('restore unavailable'))
    const dialog = await setup()
    dialog.vm.$emit('confirm'); await flushPromises()
    expect(dialog.props('show')).toBe(false)
    expect(wrapper.get('#email-template-event').attributes('disabled')).toBeUndefined()
    expect((wrapper.get('#email-template-subject').element as HTMLInputElement).value).toBe(original.subject)
    expect(notices.showError).toHaveBeenCalled()
    expect(notices.showSuccess).not.toHaveBeenCalled()
  })
})
