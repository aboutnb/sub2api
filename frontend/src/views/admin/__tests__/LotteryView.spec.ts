import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const settings = vi.hoisted(() => vi.fn())
const pools = vi.hoisted(() => vi.fn())
const records = vi.hoisted(() => vi.fn())
const ledger = vi.hoisted(() => vi.fn())
const savePool = vi.hoisted(() => vi.fn())
const savePrize = vi.hoisted(() => vi.fn())
const saveSettings = vi.hoisted(() => vi.fn())
const deletePool = vi.hoisted(() => vi.fn())
const deletePrize = vi.hoisted(() => vi.fn())
const refreshSettings = vi.hoisted(() => vi.fn().mockResolvedValue(null))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ fetchPublicSettings: refreshSettings }) }))
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } }) }
})
vi.mock('@/api/lottery', () => ({ adminLotteryAPI: { settings, pools, records, ledger, savePool, savePrize, saveSettings, deletePool, deletePrize } }))

import LotteryView from '../LotteryView.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'

const pool = { id: 9, name: 'Operations pool', mode: 'single', threshold: 25, grant_enabled: true, draw_enabled: true, sort_order: 4, available: 0, debt: 0, progress: 0, prizes: [] }
const page = { items: [], total: 0, page: 1, page_size: 20, pages: 0 }
const prize = { id: 8, name: 'Credit', kind: 'balance', weight: 10, amount: 2, enabled: true, available: true, probability: 1, updated_at: '2026-11-28T00:00:00Z', sort_order: 1 }

async function openAdmin() {
  const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, ConfirmDialog: true } } })
  await flushPromises()
  return wrapper
}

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
    expect(records).toHaveBeenCalledWith(1)
    expect(ledger).not.toHaveBeenCalled()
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
    expect(wrapper.text()).not.toContain('lottery.stock')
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
    const threshold = wrapper.get('form input[step="0.00000001"]')
    await threshold.setValue('0.001')
    expect((threshold.element as HTMLInputElement).validity.rangeUnderflow).toBe(true)
    await threshold.setValue('0.01000001')
    expect((threshold.element as HTMLInputElement).checkValidity()).toBe(true)
    const switches = wrapper.get('form').findAllComponents(Toggle)
    expect(switches).toHaveLength(2)
    expect(switches.every(toggle => toggle.props('disabled'))).toBe(true)
  })

  it('preserves the saved switch on failure and clears the old error after retry', async () => {
    saveSettings.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({ enabled: false })
    const wrapper = await openAdmin()
    const toggle = wrapper.getComponent(Toggle)
    toggle.vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(toggle.props('modelValue')).toBe(true)
    expect(wrapper.get('[role=alert]').text()).toBe('offline')
    expect(refreshSettings).not.toHaveBeenCalled()
    toggle.vm.$emit('update:modelValue', false)
    await flushPromises()
    expect(toggle.props('modelValue')).toBe(false)
    expect(wrapper.find('[role=alert]').exists()).toBe(false)
    expect(refreshSettings).toHaveBeenCalledOnce()
  })

  it('locks rules on used pools without locking pause controls, and closes the old editor on pool change', async () => {
    pools.mockResolvedValue([{ ...pool, rule_locked: true }, { ...pool, id: 10, name: 'Second pool' }])
    const wrapper = await openAdmin()
    await wrapper.get('[aria-label="lottery.editPool"]').trigger('click')
    expect(wrapper.text()).toContain('lottery.ruleLocked')
    expect(wrapper.getComponent(Select).props('disabled')).toBe(true)
    expect(wrapper.get('form input[min="0.01"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('form').findAllComponents(Toggle).every(toggle => !toggle.props('disabled'))).toBe(true)
    await wrapper.findAll('.selection-row')[1]!.trigger('click')
    expect(wrapper.find('form').exists()).toBe(false)
    expect(wrapper.get('aside').text()).toContain('Second pool')
    expect(savePool).not.toHaveBeenCalled()
  })

  it.each([
    ['balance', 'input[min="0.00000001"]', '0.125', { amount: 0.125, plan_id: 0, text: '' }],
    ['subscription', 'input[min="1"]:not([max])', '43', { amount: 0, plan_id: 43, text: '' }],
    ['text', 'textarea', 'Thank you', { amount: 0, plan_id: 0, text: 'Thank you' }],
  ] as const)('saves only relevant fields for a %s prize with no stock limit', async (kind, selector, value, fields) => {
    savePrize.mockResolvedValueOnce(prize)
    const wrapper = await openAdmin()
    await wrapper.get('[aria-label="lottery.addPrize"]').trigger('click')
    const form = wrapper.get('aside form')
    await form.get('input[maxlength="100"]').setValue('Reward')
    const weight = form.get('input[max="1000000"]')
    await weight.setValue('1000001')
    expect((weight.element as HTMLInputElement).validity.rangeOverflow).toBe(true)
    await weight.setValue('7')
    await form.get('input[min="0.00000001"]').setValue('')
    wrapper.getComponent(Select).vm.$emit('update:modelValue', kind)
    await flushPromises()
    await form.get(selector).setValue(value)
    await form.trigger('submit')
    await flushPromises()
    expect(savePrize).toHaveBeenCalledWith(pool.id, null, { name: 'Reward', kind, weight: 7, enabled: true, sort_order: 0, ...fields })
    expect(wrapper.find('aside form').exists()).toBe(false)
    expect(pools).toHaveBeenCalledTimes(2)
  })

  it('keeps the version and draft on concurrent prize changes, and avoids rounding rare odds to zero', async () => {
    pools.mockResolvedValue([{ ...pool, prizes: [{ ...prize, probability: 0.000001 }] }])
    savePrize.mockRejectedValueOnce({ reason: 'LOTTERY_PRIZE_CHANGED' })
    const wrapper = await openAdmin()
    expect(wrapper.text()).toContain('0.0001%')
    await wrapper.get('[aria-label="lottery.editPrize"]').trigger('click')
    await wrapper.get('aside form input[max="1000000"]').setValue('13')
    await wrapper.get('aside form').trigger('submit')
    await flushPromises()
    expect(savePrize).toHaveBeenCalledWith(pool.id, prize.id, expect.objectContaining({ updated_at: prize.updated_at, weight: 13 }))
    expect(wrapper.get('[role=alert]').text()).toBe('lottery.prizeChanged')
    expect((wrapper.get('aside form input[max="1000000"]').element as HTMLInputElement).value).toBe('13')
  })

  it('deletes only the confirmed pool, then selects the remaining pool', async () => {
    const next = { ...pool, id: 10, name: 'Remaining pool' }
    pools.mockResolvedValueOnce([pool, next]).mockResolvedValueOnce([next])
    const wrapper = await openAdmin()
    await wrapper.get('[aria-label="lottery.deletePool"]').trigger('click')
    wrapper.getComponent(ConfirmDialog).vm.$emit('confirm')
    await flushPromises()
    expect(deletePool).toHaveBeenCalledWith(pool.id)
    expect(wrapper.get('aside').text()).toContain('Remaining pool')
    expect(wrapper.text()).not.toContain(pool.name)
  })

  it('switches visible records without changing lottery configuration', async () => {
    records.mockResolvedValue({ ...page, items: [{ id: 1, user_id: 2, pool_id: 9, created_at: '2026-11-28T00:00:00Z', prize: { name: 'Won reward' } }] })
    ledger.mockResolvedValue({ ...page, items: [{ id: 2, user_id: 2, pool_id: 9, created_at: '2026-11-28T00:00:00Z', action: 'grant', ticket_delta: 3, amount: 75, source_type: 'paid_order', source_id: '42' }] })
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })
    await flushPromises()
    const filters = wrapper.get('[role="group"][aria-label="lottery.records"]')
    expect(wrapper.text()).toContain('Won reward')
    await filters.findAll('button')[1]!.trigger('click')
    await flushPromises()
    expect(filters.findAll('button')[1]!.attributes('aria-pressed')).toBe('true')
    expect(wrapper.text()).toContain('grant 3 · $75 · paid_order #42')
    expect(wrapper.text()).not.toContain('Won reward')
    expect(saveSettings).not.toHaveBeenCalled()
    expect(savePool).not.toHaveBeenCalled()
  })

  it('pages draws and ledger independently and ignores a late draw page after switching tabs', async () => {
    const first = { ...page, total: 21, pages: 2, items: [{ id: 1, created_at: '2026-11-28T00:00:00Z', prize }] }
    records.mockResolvedValue(first)
    ledger.mockResolvedValue({ ...first, items: [{ id: 2, created_at: '2026-11-28T00:00:00Z', action: 'grant', ticket_delta: 1 }] })
    const wrapper = await openAdmin()
    let finish!: () => void
    records.mockImplementationOnce(() => new Promise(resolve => {
      finish = () => resolve({ ...first, page: 2, items: [{ ...first.items[0], prize: { name: 'Late prize' } }] })
    }))
    await wrapper.get('[aria-label="pagination.next"]').trigger('click')
    expect(records).toHaveBeenLastCalledWith(2)
    expect(ledger).not.toHaveBeenCalled()
    await wrapper.get('[role="group"][aria-label="lottery.records"] button:last-child').trigger('click')
    await flushPromises()
    expect(ledger).toHaveBeenLastCalledWith(1)
    finish()
    await flushPromises()
    expect(wrapper.text()).toContain('grant 1')
    expect(wrapper.text()).not.toContain('Late prize')
    await wrapper.get('[aria-label="pagination.next"]').trigger('click')
    await flushPromises()
    expect(ledger).toHaveBeenLastCalledWith(2)
    expect(records).toHaveBeenCalledTimes(2)
    await wrapper.get('[role="group"][aria-label="lottery.records"] button:first-child').trigger('click')
    await flushPromises()
    expect(records).toHaveBeenLastCalledWith(1)
  })

  it('warns before removing a historical stock cap without adding a stock input', async () => {
    pools.mockResolvedValue([{ ...pool, prizes: [{ ...prize, stock: 0 }, { ...prize, id: 12, stock: -1 }] }])
    const wrapper = await openAdmin()
    const edit = wrapper.findAll('[aria-label="lottery.editPrize"]')
    await edit[0]!.trigger('click')
    expect(wrapper.get('aside form').text()).toContain('lottery.unlimitedOnSave')
    expect(wrapper.findAll('aside form input[type=number]')).toHaveLength(2)
    await edit[1]!.trigger('click')
    expect(wrapper.get('aside form').text()).not.toContain('lottery.unlimitedOnSave')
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
