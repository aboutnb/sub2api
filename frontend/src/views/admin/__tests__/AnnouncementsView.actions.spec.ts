import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import AnnouncementsView from '../AnnouncementsView.vue'

const row = { id: 9, title: 'Release notes', content: 'Details', status: 'draft', notify_mode: 'silent', targeting: { any_of: [] } }
const api = vi.hoisted(() => ({ list: vi.fn(), delete: vi.fn(), getAll: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: { announcements: api, groups: api } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key })
}))
enableAutoUnmount(afterEach)

async function openView() {
  api.list.mockResolvedValue({ items: [row], total: 1, pages: 1, page: 1, page_size: 20 })
  api.getAll.mockResolvedValue([])
  api.delete.mockClear()
  const wrapper = mount(AnnouncementsView, { global: { stubs: {
    AppLayout: { template: '<div><slot /></div>' },
    TablePageLayout: { template: '<div><slot name="filters" /><slot name="table" /></div>' },
    DataTable: { props: ['data'], template: '<div><template v-for="row in data"><slot name="cell-actions" :row="row" /></template></div>' },
    BaseDialog: { props: ['show'], template: '<div v-if="show" data-testid="editor"><slot /><slot name="footer" /></div>' },
    Select: true, Icon: true, EmptyState: true, Pagination: true, Teleport: true,
    AnnouncementTargetingEditor: true, AnnouncementReadStatusDialog: true, AnnouncementPopup: true, ConfirmDialog: true
  } } })
  await flushPromises()
  return wrapper
}

describe('announcement actions', () => {
  it('uses compact toolbar styling and opens the populated editor', async () => {
    const wrapper = await openView()
    expect(wrapper.get('.announcement-toolbar').classes()).toContain('table-page-actions')
    await wrapper.get('[aria-label="common.edit · Release notes"]').trigger('click')
    expect((wrapper.get('#announcement-title').element as HTMLInputElement).value).toBe(row.title)
    expect((wrapper.get('#announcement-content').element as HTMLTextAreaElement).value).toBe(row.content)
  })

  it.each(['preview', 'readStatus', 'delete'])('keeps %s directly reachable without immediate mutations', async action => {
    const wrapper = await openView()
    const panel = wrapper.get('[data-testid="announcement-row-actions"]')
    expect(panel.findAll('button.btn.btn-icon')).toHaveLength(4)
    const label = action === 'delete' ? 'common.delete' : `admin.announcements.${action}`
    await panel.get(`[aria-label="${label}"]`).trigger('click')
    if (action === 'preview') expect(wrapper.getComponent({ name: 'AnnouncementPopup' }).props('announcement')).toEqual(row)
    if (action === 'readStatus') {
      expect(wrapper.getComponent({ name: 'AnnouncementReadStatusDialog' }).props('show')).toBe(true)
      expect(wrapper.getComponent({ name: 'AnnouncementReadStatusDialog' }).props('announcementId')).toBe(9)
    }
    if (action === 'delete') expect(wrapper.getComponent({ name: 'ConfirmDialog' }).props('show')).toBe(true)
    expect(api.delete).not.toHaveBeenCalled()
  })
})
