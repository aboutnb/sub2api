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
