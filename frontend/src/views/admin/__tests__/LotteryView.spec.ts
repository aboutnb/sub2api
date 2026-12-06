import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const settings = vi.hoisted(() => vi.fn())
const pools = vi.hoisted(() => vi.fn())
const records = vi.hoisted(() => vi.fn())
const ledger = vi.hoisted(() => vi.fn())
const savePool = vi.hoisted(() => vi.fn())
const saveSettings = vi.hoisted(() => vi.fn())
const deletePool = vi.hoisted(() => vi.fn())
const deletePrize = vi.hoisted(() => vi.fn())
const refreshSettings = vi.hoisted(() => vi.fn().mockResolvedValue(null))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ fetchPublicSettings: refreshSettings }) }))
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } }) }
})
vi.mock('@/api/lottery', () => ({ adminLotteryAPI: { settings, pools, records, ledger, savePool, saveSettings, deletePool, deletePrize } }))

import LotteryView from '../LotteryView.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'

const pool = { id: 9, name: 'Operations pool', mode: 'single', threshold: 25, grant_enabled: true, draw_enabled: true, sort_order: 4, available: 0, debt: 0, progress: 0, prizes: [] }
const page = { items: [], total: 0, page: 1, page_size: 20, pages: 0 }

describe('Admin LotteryView', () => {
  it('refreshes public entry visibility after saving the switch', async () => {
    saveSettings.mockResolvedValue({ enabled: false })
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })
    await flushPromises()
    wrapper.findComponent(Toggle).vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(saveSettings).toHaveBeenCalledWith(false)
    expect(refreshSettings).toHaveBeenCalledWith(true)
  })
  beforeEach(() => {
    vi.clearAllMocks()
    settings.mockResolvedValue({ enabled: true })
    pools.mockResolvedValue([pool])
    records.mockResolvedValue(page)
    ledger.mockResolvedValue(page)
  })

  it('loads the current setting and pool configuration', async () => {
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })
    await flushPromises()
    expect(wrapper.text()).toContain('Operations pool')
    expect(wrapper.text()).toContain('$25.00')
    expect(wrapper.text()).not.toContain('USD')
    expect(wrapper.find('button[aria-label="lottery.refresh"] svg').exists()).toBe(true)
    expect(wrapper.text()).toContain('lottery.siteEnabled')
    expect(records).toHaveBeenCalledWith()
    expect(ledger).toHaveBeenCalledWith()
  })

  it('shows configured odds and clearly marks a paused test pool', async () => {
    pools.mockResolvedValue([{ ...pool, grant_enabled: false, draw_enabled: false, prizes: [
      { id: 1, name: 'Common', kind: 'text', weight: 70, stock: -1, enabled: true, available: true, probability: 0.7 },
      { id: 2, name: 'Rare', kind: 'text', weight: 30, stock: -1, enabled: true, available: true, probability: 0.3 },
    ] }])
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })
    await flushPromises()
    expect(wrapper.text()).toContain('Common')
    expect(wrapper.text()).toContain('70.00%')
    expect(wrapper.text()).toContain('30.00%')
    expect(wrapper.text()).toContain('lottery.grantDisabled')
    expect(wrapper.text()).toContain('lottery.drawDisabled')
  })

  it('opens a validated create-pool form', async () => {
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    await wrapper.findAll('button').find(button => button.text().includes('lottery.addPool'))!.trigger('click')
    await flushPromises()
    expect(wrapper.find('form').exists()).toBe(true)
    expect(wrapper.find('input[required][maxlength="100"]').exists()).toBe(true)
  })

  it('switches visible records without changing lottery configuration', async () => {
    records.mockResolvedValue({ ...page, items: [{ id: 1, user_id: 2, pool_id: 9, created_at: '2026-11-28T00:00:00Z', prize: { name: 'Won reward' } }] })
    ledger.mockResolvedValue({ ...page, items: [{ id: 2, user_id: 2, pool_id: 9, created_at: '2026-11-28T00:00:00Z', action: 'grant', ticket_delta: 3 }] })
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })
    await flushPromises()
    const filters = wrapper.get('[role="group"][aria-label="lottery.records"]')
    expect(wrapper.text()).toContain('Won reward')
    await filters.findAll('button')[1]!.trigger('click')
    expect(filters.findAll('button')[1]!.attributes('aria-pressed')).toBe('true')
    expect(wrapper.text()).toContain('grant 3')
    expect(wrapper.text()).not.toContain('Won reward')
    expect(saveSettings).not.toHaveBeenCalled()
    expect(savePool).not.toHaveBeenCalled()
  })

  it('discards a prize draft when switching pools', async () => {
    pools.mockResolvedValue([pool, { ...pool, id: 10, name: 'Second pool' }])
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    await wrapper.find('button[title="lottery.addPrize"]').trigger('click')
    expect(wrapper.find('aside form').exists()).toBe(true)
    await wrapper.findAll('button').find(button => button.text().includes('Second pool'))!.trigger('click')
    expect(wrapper.find('aside form').exists()).toBe(false)
    expect(wrapper.find('aside').text()).toContain('Second pool')
  })

  it('creates disabled pools and explains backend configuration errors', async () => {
    savePool.mockRejectedValue({ reason: 'LOTTERY_CONFIGURE_FIRST', message: 'configure first' })
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, Icon: true } } })
    await flushPromises()
    await wrapper.findAll('button').find(button => button.text().includes('lottery.addPool'))!.trigger('click')
    await wrapper.find('input[required][maxlength="100"]').setValue('New pool')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(savePool).toHaveBeenCalledWith(null, expect.objectContaining({ name: 'New pool', grant_enabled: false, draw_enabled: false }))
    expect(wrapper.find('[role="alert"]').text()).toBe('lottery.configureFirst')
    expect(wrapper.find('form').exists()).toBe(true)
  })

  it('cancels pool deletion without calling the API', async () => {
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, ConfirmDialog: true } } })
    await flushPromises()
    await wrapper.get('button[aria-label="lottery.deletePool"]').trigger('click')
    const dialog = wrapper.findComponent(ConfirmDialog)
    expect(dialog.props('show')).toBe(true)
    dialog.vm.$emit('cancel')
    await flushPromises()
    expect(dialog.props('show')).toBe(false)
    expect(deletePool).not.toHaveBeenCalled()
  })

  it('keeps the prize deletion target and locks repeat submissions until settled', async () => {
    pools.mockResolvedValue([{ ...pool, prizes: [{ id: 51, name: 'Selected reward', kind: 'text', weight: 1, stock: -1, probability: 1 }] }, { ...pool, id: 10, name: 'Other pool' }])
    let finish!: () => void
    deletePrize.mockImplementation(() => new Promise<void>(resolve => { finish = resolve }))
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, ConfirmDialog: true } } })
    await flushPromises()
    await wrapper.get('button[aria-label="lottery.deletePrize"]').trigger('click')
    // A different selection must not change the captured deletion payload.
    await wrapper.findAll('button').find(button => button.text().includes('Other pool'))!.trigger('click')
    const dialog = wrapper.findComponent(ConfirmDialog)
    dialog.vm.$emit('confirm')
    await flushPromises()
    dialog.vm.$emit('confirm')
    dialog.vm.$emit('cancel')
    await flushPromises()
    expect(deletePrize).toHaveBeenCalledTimes(1)
    expect(deletePrize).toHaveBeenCalledWith(9, 51)
    expect(dialog.props('pending')).toBe(true)
    expect(dialog.props('show')).toBe(true)
    finish()
    await flushPromises()
    expect(dialog.props('pending')).toBe(false)
    expect(dialog.props('show')).toBe(false)
  })

  it('keeps the pool draft locked and rejects a repeated save', async () => {
    let fail!: (reason: Error) => void
    savePool.mockImplementation(() => new Promise((_, reject) => { fail = reject }))
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })
    await flushPromises()
    await wrapper.get('button[aria-label="lottery.editPool"]').trigger('click')
    await wrapper.get('form').trigger('submit')
    await wrapper.get('form').trigger('submit')
    expect(savePool).toHaveBeenCalledTimes(1)
    expect(wrapper.get('fieldset').attributes('disabled')).toBeDefined()
    expect(wrapper.findComponent(Select).props('disabled')).toBe(true)
    expect(wrapper.findAllComponents(Toggle).every(toggle => toggle.props('disabled'))).toBe(true)
    fail(new Error('save failed'))
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toBe('save failed')
    expect(wrapper.get('fieldset').attributes('disabled')).toBeUndefined()
    expect(wrapper.find('form').exists()).toBe(true)
  })

  it('keeps cumulative mode and grant settings when saving with shared controls', async () => {
    savePool.mockResolvedValue(pool)
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })
    await flushPromises()
    await wrapper.get('button[aria-label="lottery.editPool"]').trigger('click')
    wrapper.findComponent(Select).vm.$emit('update:modelValue', 'cumulative')
    const grant = wrapper.findAllComponents(Toggle).find(toggle => toggle.attributes('aria-label') === 'lottery.grantEnabled')!
    grant.vm.$emit('update:modelValue', false)
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(savePool).toHaveBeenCalledWith(9, expect.objectContaining({ mode: 'cumulative', grant_enabled: false, draw_enabled: true, threshold: 25 }))
    wrapper.unmount()
  })
})
