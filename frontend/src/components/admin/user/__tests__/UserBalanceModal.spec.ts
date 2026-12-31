import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import UserBalanceModal from '../UserBalanceModal.vue'
import type { AdminUser } from '@/types'
const mocks = vi.hoisted(() => ({ updateBalance: vi.fn(), showError: vi.fn(), showSuccess: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: { users: mocks } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => mocks }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)
beforeEach(() => { vi.clearAllMocks(); vi.spyOn(console, 'error').mockImplementation(() => {}) })
afterEach(() => vi.restoreAllMocks())

function depositDialog() {
  return mount(UserBalanceModal, {
    props: { show: true, operation: 'add', user: { id: 1, email: 'test@example.com', balance: 5 } as AdminUser },
    global: { stubs: { BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' } } },
  })
}

describe('per-deposit bonus', () => {
  it('previews the principal, bonus, total credit and resulting balance', async () => {
    const w = depositDialog()
    await w.get('#admin-balance-amount').setValue('100')
    await w.get('#admin-balance-bonus').setValue('10')
    expect(w.findAll('dd').map(x => x.text())).toEqual(['$100.00', '+$10.00', '$110.00'])
    expect(w.get('[aria-live="polite"]').text()).toContain('$115.00')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.updateBalance).toHaveBeenCalledWith(1, 100, 'add', '', 10, expect.any(String))
    expect(w.emitted('success')).toHaveLength(1)
  })

  it.each(['', '0'])('keeps the original principal for a blank or zero bonus (%s)', async (rate) => {
    const w = depositDialog()
    await w.get('#admin-balance-amount').setValue('1.23456789')
    await w.get('#admin-balance-bonus').setValue(rate)
    expect(w.get('[aria-live="polite"]').text()).toContain('$6.23456789')
    await w.get('form').trigger('submit')
    expect(mocks.updateBalance).toHaveBeenCalledWith(1, 1.23456789, 'add', '', undefined, expect.any(String))
  })

  it.each(['-1', '1001', '0.123'])('rejects invalid percentage %s', async (rate) => {
    const w = depositDialog()
    await w.get('#admin-balance-amount').setValue('100')
    await w.get('#admin-balance-bonus').setValue(rate)
    expect(w.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    await w.get('form').trigger('submit')
    expect(mocks.updateBalance).not.toHaveBeenCalled()
  })

  it('clears the bonus on reopen, user changes and refunds', async () => {
    const w = depositDialog()
    await w.get('#admin-balance-bonus').setValue('10')
    await w.setProps({ show: false })
    await w.setProps({ show: true })
    expect((w.get('#admin-balance-bonus').element as HTMLInputElement).value).toBe('')
    await w.get('#admin-balance-bonus').setValue('8')
    await w.setProps({ user: { id: 2, email: 'other@example.com', balance: 5 } as AdminUser })
    expect((w.get('#admin-balance-bonus').element as HTMLInputElement).value).toBe('')
    await w.get('#admin-balance-bonus').setValue('5')
    await w.setProps({ operation: 'subtract' })
    expect(w.find('#admin-balance-bonus').exists()).toBe(false)
    await w.get('#admin-balance-amount').setValue('2')
    await w.get('form').trigger('submit')
    expect(mocks.updateBalance).toHaveBeenCalledWith(2, 2, 'subtract', '', undefined, expect.any(String))
  })

  it('retries a failed deposit with its original key unless the bonus changed', async () => {
    const w = depositDialog()
    mocks.updateBalance.mockRejectedValueOnce(new Error('offline')).mockRejectedValueOnce(new Error('offline'))
    await w.get('#admin-balance-amount').setValue('100')
    await w.get('#admin-balance-bonus').setValue('10')
    for (let i = 0; i < 2; i++) {
      await w.get('form').trigger('submit')
      await flushPromises()
    }
    await w.get('#admin-balance-bonus').setValue('5')
    await w.get('form').trigger('submit')
    const keys = mocks.updateBalance.mock.calls.map(call => call[5])
    expect(keys[0]).toBeTruthy()
    expect(keys[1]).toBe(keys[0])
    expect(keys[2]).not.toBe(keys[0])
  })

  it('rounds just the bonus to cents and blocks double submissions while pending', async () => {
    const w = depositDialog()
    let finish!: () => void
    mocks.updateBalance.mockReturnValueOnce(new Promise<void>(resolve => { finish = resolve }))
    await w.get('#admin-balance-amount').setValue('2.65')
    await w.get('#admin-balance-bonus').setValue('10')
    expect(w.findAll('dd').map(x => x.text())).toEqual(['$2.65', '+$0.27', '$2.92'])
    await w.get('form').trigger('submit')
    await w.get('form').trigger('submit')
    expect(w.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    expect(mocks.updateBalance).toHaveBeenCalledTimes(1)
    finish()
    await flushPromises()
    expect(w.emitted('success')).toHaveLength(1)
  })
})

describe('balance operation error feedback', () => {
  it.each(['add', 'subtract'] as const)('preserves %s preview, labels and confirmation semantics', async (operation) => {
    const w = mount(UserBalanceModal, {
      props: { show: true, operation, user: { id: 1, email: 'long-account-name@example.com', balance: 5.25 } as AdminUser },
      global: { stubs: { BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' } } },
    })
    const amount = w.get('#admin-balance-amount')
    expect(w.get('label[for="admin-balance-amount"]').text()).toBe(
      operation === 'add' ? 'admin.users.depositAmount' : 'admin.users.withdrawAmount',
    )
    expect(w.get('label[for="admin-balance-notes"]').text()).toBe('admin.users.notes')
    await amount.setValue('1.25')
    expect(w.get('[aria-live="polite"]').text()).toContain(operation === 'add' ? '$6.50' : '$4.00')
    expect(w.get('button[type="submit"]').classes()).toContain(operation === 'add' ? 'btn-primary' : 'btn-danger')
    expect(mocks.updateBalance).not.toHaveBeenCalled()
    if (operation === 'subtract') {
      await w.findAll('button').find(button => button.text() === 'admin.users.withdrawAll')!.trigger('click')
      expect(w.get('[aria-live="polite"]').text()).toContain('$0.00')
      expect(mocks.updateBalance).not.toHaveBeenCalled()
    }
  })

  it.each([
    [{ message: 'User balance changed; retry' }, 'User balance changed; retry'],
    [{ response: { data: { detail: 'Legacy detail' } } }, 'Legacy detail'],
    [{}, 'common.error'],
  ])('shows the available API error and keeps the dialog open', async (error, message) => {
    mocks.updateBalance.mockRejectedValueOnce(error)
    const w = mount(UserBalanceModal, { props: { show: true, operation: 'add', user: { id: 1, email: 'a@example.com', balance: 5 } as AdminUser },
      global: { stubs: { BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' } } } })
    await w.get('input[type="number"]').setValue('1')
    await w.get('form').trigger('submit'); await flushPromises()
    expect(mocks.showError).toHaveBeenCalledWith(message)
    expect(w.emitted('success')).toBeUndefined(); expect(w.emitted('close')).toBeUndefined()
    expect(w.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
  })
})
