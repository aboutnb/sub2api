import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const listChannels = vi.hoisted(() => vi.fn())
const catalog = vi.hoisted(() => vi.fn())
const mutate = vi.hoisted(() => vi.fn())
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string, values?: Record<string, string>) => values ? `${key}:${Object.values(values).join(',')}` : key }) }
})
vi.mock('@/api/admin/channels', () => ({ default: { list: listChannels } }))
vi.mock('@/api/admin/channelOperations', () => ({ channelOperationsAPI: { catalog, mutate } }))

import ChannelOperationsView from '../ChannelOperationsView.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import Select from '@/components/common/Select.vue'

describe('ChannelOperationsView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    listChannels.mockResolvedValue({ items: [{ id: 3, name: 'Primary', status: 'active', group_ids: [] }], total: 1 })
    catalog.mockResolvedValue({ revision: 5, upstreams: [], accounts: [{ id: 8, name: 'Account A', platform: 'openai', status: 'active', schedulable: true, concurrency: 2, upstream_id: 0, eligible: true, requests_24h: 12, ttft_samples_24h: 8, ttft_p50_ms: 120, ttft_p90_ms: 280, ttft_p95_ms: 340 }], total: 1 })
    mutate.mockResolvedValue({ revision: 6 })
  })

  it('loads the channel and operational account catalog', async () => {
    const wrapper = mount(ChannelOperationsView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } } })
    await flushPromises()
    expect(wrapper.text()).toContain('Account A')
    expect(wrapper.text()).toContain('120/280/340 ms (8)')
    expect(catalog).toHaveBeenCalledWith(3, { search: '', page: 1, page_size: 100 })
  })

  it('explains the empty channel state instead of showing unusable filters', async () => {
    listChannels.mockResolvedValue({ items: [], total: 0 })
    const wrapper = mount(ChannelOperationsView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' }, RouterLink: true } } })
    await flushPromises()
    expect(wrapper.text()).toContain('channelOps.noActiveChannels')
    expect(wrapper.find('.channel-filter-grid').exists()).toBe(false)
    expect(catalog).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('creates an upstream group using the displayed revision', async () => {
    const wrapper = mount(ChannelOperationsView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } } })
    await flushPromises()
    const input = wrapper.get('form input[maxlength="100"]')
    await input.setValue('Vendor')
    await wrapper.findAll('form')[0].trigger('submit')
    await flushPromises()
    expect(mutate).toHaveBeenCalledWith(3, { action: 'create_upstream', upstream_id: undefined, name: 'Vendor', revision: 5 })
  })

  it('labels account assignment and preserves the revision and expected membership', async () => {
    const data = await catalog()
    catalog.mockResolvedValue({ ...data, upstreams: [{ id: 12, name: 'Vendor', members: 0 }] })
    const wrapper = mount(ChannelOperationsView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' }, ChannelKeyOnboarding: true, SupplierCosts: true } } })
    await flushPromises()
    expect(wrapper.get('[role="region"][aria-label="channelOps.accounts"]').attributes('tabindex')).toBe('0')
    const assignment = wrapper.findAllComponents(Select).find(select => select.props('ariaLabel') === 'channelOps.assignTo Account A #8')!
    assignment.vm.$emit('update:modelValue', 12)
    await flushPromises()
    expect(mutate).not.toHaveBeenCalled()
    await wrapper.get('button[aria-label="channelOps.assign Account A #8"]').trigger('click')
    await flushPromises()
    expect(mutate).toHaveBeenCalledWith(3, { action: 'assign', account_id: 8, upstream_id: 12, expected_upstream_id: 0, confirm: false, revision: 5 })
    wrapper.unmount()
  })
  it('confirms detachment and prevents duplicate pending mutations', async () => {
    const data = await catalog()
    catalog.mockResolvedValue({ ...data, upstreams: [{ id: 12, name: 'Vendor', members: 1 }], accounts: [{ ...data.accounts[0], upstream_id: 12 }] })
    let finish!: () => void
    mutate.mockImplementationOnce(() => new Promise<void>(resolve => { finish = resolve }))
    const wrapper = mount(ChannelOperationsView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' }, ChannelKeyOnboarding: true, SupplierCosts: true, teleport: true } } })
    await flushPromises()
    await wrapper.get('button[aria-label="channelOps.detach Account A #8"]').trigger('click')
    const dialog = wrapper.findComponent(ConfirmDialog)
    expect(dialog.props('message')).toContain('channelOps.confirmDetach:Account A')
    expect(mutate).not.toHaveBeenCalled()
    dialog.vm.$emit('cancel')
    await flushPromises()
    expect(dialog.props('show')).toBe(false)
    expect(wrapper.findAllComponents(Select).find(select => select.props('ariaLabel') === 'channelOps.assignTo Account A #8')!.props('modelValue')).toBe(12)
    await wrapper.get('button[aria-label="channelOps.detach Account A #8"]').trigger('click')
    dialog.vm.$emit('confirm')
    await flushPromises()
    expect(dialog.props('pending')).toBe(true)
    expect(wrapper.get('.channel-filter-grid [role="combobox"]').attributes('disabled')).toBeDefined()
    dialog.vm.$emit('confirm')
    dialog.vm.$emit('cancel')
    await flushPromises()
    expect(mutate).toHaveBeenCalledTimes(1)
    expect(mutate).toHaveBeenCalledWith(3, { action: 'detach', account_id: 8, expected_upstream_id: 12, confirm: true, revision: 5 })
    finish()
    await flushPromises()
    expect(dialog.props('show')).toBe(false)
    wrapper.unmount()
  })

  it('names the upstream being deleted and retains its revision', async () => {
    const data = await catalog()
    catalog.mockResolvedValue({ ...data, upstreams: [{ id: 12, name: 'Vendor', members: 0 }] })
    const wrapper = mount(ChannelOperationsView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' }, ChannelKeyOnboarding: true, SupplierCosts: true, teleport: true } } })
    await flushPromises()
    await wrapper.get('button[aria-label="channelOps.delete Vendor"]').trigger('click')
    const dialog = wrapper.findComponent(ConfirmDialog)
    expect(dialog.props('message')).toBe('channelOps.confirmDelete:Vendor')
    expect(mutate).not.toHaveBeenCalled()
    dialog.vm.$emit('confirm')
    await flushPromises()
    expect(mutate).toHaveBeenCalledWith(3, { action: 'delete_upstream', upstream_id: 12, confirm: true, revision: 5 })
    wrapper.unmount()
  })

  it('uses responsive tables for model metrics and upstream actions without changing the editor', async () => {
    const data = await catalog()
    const models = [{ public: 'public/model', recorded: 'billing/model', upstream: 'vendor/model', requests: 12, samples: 8, p50: 120, p90: 280, p95: 340 }]
    catalog.mockResolvedValue({ ...data, models, upstreams: [{ id: 12, name: 'Vendor', members: 2 }] })
    const wrapper = mount(ChannelOperationsView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' }, ChannelKeyOnboarding: true, SupplierCosts: true } } })
    await flushPromises()
    const tables = wrapper.findAllComponents(DataTable)
    expect(tables).toHaveLength(2)
    expect(tables[0].props('data')).toEqual(models)
    expect(tables[0].text()).toContain('public/model / billing/model / vendor/model')
    expect(tables[0].text()).toContain('120 / 280 / 340')
    expect(tables[1].props('caption')).toBe('channelOps.upstream')
    const edit = wrapper.get('button[aria-label="channelOps.edit Vendor"]')
    expect(edit.classes()).toContain('btn-ghost')
    await edit.trigger('click')
    expect((wrapper.get('form input[maxlength="100"]').element as HTMLInputElement).value).toBe('Vendor')
    expect(mutate).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
