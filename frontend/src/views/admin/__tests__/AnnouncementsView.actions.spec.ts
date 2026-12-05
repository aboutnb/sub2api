import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import AnnouncementsView from '../AnnouncementsView.vue'

const row = { id: 9, title: 'Release notes', content: 'Details', status: 'draft', notify_mode: 'silent', targeting: { any_of: [] } }
const api = vi.hoisted(() => ({ list: vi.fn(), delete: vi.fn(), getAll: vi.fn(), update: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: { announcements: api, groups: api } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key })
}))
enableAutoUnmount(afterEach)

async function openView(item: Record<string, unknown> = row) {
  api.list.mockResolvedValue({ items: [item], total: 1, pages: 1, page: 1, page_size: 20 })
  api.getAll.mockResolvedValue([])
  api.delete.mockClear()
  const wrapper = mount(AnnouncementsView, { global: { stubs: {
    AppLayout: { template: '<div><slot /></div>' },
    TablePageLayout: { template: '<div><slot name="filters" /><slot name="table" /></div>' },
    DataTable: { props: ['data'], template: '<div><template v-for="row in data"><slot name="cell-actions" :row="row" /></template></div>' },
    BaseDialog: { props: ['show'], template: '<div v-if="show" data-testid="editor"><slot /><slot name="footer" /></div>' },
    Select: true, Icon: true, EmptyState: true, Pagination: true, Teleport: true,
    AnnouncementQQDialog: true, AnnouncementTargetingEditor: true, AnnouncementReadStatusDialog: true, AnnouncementPopup: true, ConfirmDialog: true
  } } })
  await flushPromises()
  return wrapper
}

describe('announcement actions', () => {
  it.each([
    { status: 'draft' },
    { status: 'active', targeting: { any_of: [{ all_of: [] }] } },
    { status: 'active', starts_at: '2099-01-01T00:00:00Z' },
    { status: 'active', ends_at: '2000-01-01T00:00:00Z' },
  ])('does not offer QQ forwarding for an ineligible announcement %j', async override => {
    const wrapper = await openView({ ...row, ...override })
    expect(wrapper.find('[aria-label="qqbot.siteAnnouncement.send"]').exists()).toBe(false)
  })
  it('opens QQ recipients only for a saved public active announcement', async () => {
    const active = { ...row, status: 'active' }
    const wrapper = await openView(active)
    await wrapper.get('[aria-label="qqbot.siteAnnouncement.send"]').trigger('click')
    expect(wrapper.getComponent({ name: 'AnnouncementQQDialog' }).props('announcement')).toEqual(active)
  })

  it('offers QQ selection after a successful save without sending automatically', async () => {
    const active = { ...row, status: 'active' }
    api.update.mockResolvedValue(active)
    const wrapper = await openView(active)
    await wrapper.get('[aria-label="common.edit · Release notes"]').trigger('click')
    await wrapper.get('#announcement-form input[type="checkbox"]').setValue(true)
    await wrapper.get('#announcement-form').trigger('submit')
    await flushPromises()
    expect(api.update).toHaveBeenCalled()
    expect(wrapper.getComponent({ name: 'AnnouncementQQDialog' }).props('announcement')).toEqual(active)
    expect(wrapper.find('[data-testid="editor"]').exists()).toBe(false)
  })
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
