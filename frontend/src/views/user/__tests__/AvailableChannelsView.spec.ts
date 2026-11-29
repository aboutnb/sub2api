import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import AvailableChannelsView from '../AvailableChannelsView.vue'

const api = vi.hoisted(() => ({ list: vi.fn(), rates: vi.fn(), error: vi.fn() }))
vi.mock('@/api/channels', () => ({ default: { getAvailable: api.list } }))
vi.mock('@/api/groups', () => ({ default: { getUserGroupRates: api.rates } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: api.error }) }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
const mountView = () => mount(AvailableChannelsView, { global: { stubs: {
  AppLayout: { template: '<div><slot /></div>' },
  TablePageLayout: { template: '<div><slot name="filters" /><slot name="table" /></div>' },
  AvailableChannelsTable: { props: ['rows'], template: '<div data-table>{{ rows.length }}</div>' },
  Icon: true,
} } })
beforeEach(() => { vi.resetAllMocks(); api.rates.mockResolvedValue({}) })
describe('available channel loading states', () => {
  it('distinguishes failed loading from an empty list and supports retry', async () => {
    api.list.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce([])
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain('offline')
    expect(wrapper.find('[data-table]').exists()).toBe(false)
    await wrapper.get('[role=alert] button').trigger('click')
    await flushPromises()
    expect(wrapper.find('[role=alert]').exists()).toBe(false)
    expect(wrapper.get('[data-table]').text()).toBe('0')
    wrapper.unmount()
  })
  it('retains loaded channels when refresh fails', async () => {
    api.list.mockResolvedValueOnce([{ id: 1, name: 'Channel', platforms: [] }]).mockRejectedValueOnce(new Error('offline'))
    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('button[aria-label="common.refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain('offline')
    expect(wrapper.get('[data-table]').text()).toBe('1')
    expect(wrapper.get('input[type=search]').attributes('aria-label')).toBe('availableChannels.searchPlaceholder')
    wrapper.unmount()
  })
})
