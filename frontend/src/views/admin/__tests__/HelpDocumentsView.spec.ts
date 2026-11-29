import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import HelpDocumentsView from '../HelpDocumentsView.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'

const { get, post, remove } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), remove: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: { get, post, delete: remove } }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

describe('help document editor preview', () => {
  const originalScroll = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'scrollIntoView')
  const scroll = vi.fn()
  afterEach(() => {
    if (originalScroll) Object.defineProperty(HTMLElement.prototype, 'scrollIntoView', originalScroll)
    else Reflect.deleteProperty(HTMLElement.prototype, 'scrollIntoView')
  })
  beforeEach(() => {
    vi.clearAllMocks()
    HTMLElement.prototype.scrollIntoView = scroll
    get.mockResolvedValue({ data: { items: [], pages: 1 } })
  })

  it('previews a draft locally and clears stale preview when the source changes', async () => {
    const wrapper = mount(HelpDocumentsView, {
      attachTo: document.body,
      global: { stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' },
        HelpMarkdown: { props: ['content'], template: '<div data-preview>{{ content }}</div>' },
      } },
    })
    await flushPromises()
    await wrapper.findAll('button').find(button => button.text() === 'common.create')!.trigger('click')
    const source = wrapper.get('textarea[maxlength="200000"]')
    await source.setValue('# Draft content')
    await wrapper.findAll('button').find(button => button.text() === 'admin.helpDocuments.preview')!.trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-preview]').text()).toBe('# Draft content')
    expect(wrapper.get('section[aria-label="admin.helpDocuments.preview"]').exists()).toBe(true)
    expect(document.activeElement).toBe(wrapper.get('section[aria-label="admin.helpDocuments.preview"]').element)
    expect(scroll).toHaveBeenCalledWith({ block: 'start', behavior: 'instant' })
    expect(post).not.toHaveBeenCalled()
    expect(wrapper.get('button[form="help-document-editor"]').attributes('type')).toBe('submit')
    await source.setValue('# Updated content')
    expect(wrapper.find('[data-preview]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('names the document in confirmation and does not delete when cancelled', async () => {
    get.mockResolvedValue({ data: { items: [{ id: 7, title: 'Quick start', status: 'draft', version: 1, slug: 'start', category: 'api' }], pages: 1 } })
    const wrapper = mount(HelpDocumentsView, { global: { stubs: {
      AppLayout: { template: '<div><slot /></div>' },
      BaseDialog: true, ConfirmDialog: true,
    } } })
    await flushPromises()
    await wrapper.get('[aria-label="common.delete Quick start"]').trigger('click')
    const dialog = wrapper.getComponent(ConfirmDialog)
    expect(dialog.props('message')).toContain('Quick start')
    expect(remove).not.toHaveBeenCalled()
    dialog.vm.$emit('cancel')
    await flushPromises()
    expect(dialog.props('show')).toBe(false)
    expect(remove).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
