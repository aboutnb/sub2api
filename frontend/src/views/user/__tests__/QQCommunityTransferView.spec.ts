import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const createTransfer = vi.hoisted(() => vi.fn())
const confirmTransfer = vi.hoisted(() => vi.fn())
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})
vi.mock('@/api/qqCommunity', () => ({ qqCommunityAPI: { createTransfer, confirmTransfer } }))

import QQCommunityTransferView from '../QQCommunityTransferView.vue'

describe('QQCommunityTransferView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    createTransfer.mockResolvedValue({ token: 'a'.repeat(64), to_email: 'receiver@example.test', amount: '2.5', fee: '0', net_amount: '2.5', expires_at: '2099-01-01T00:00:00Z' })
    confirmTransfer.mockResolvedValue({ to_email: 'receiver@example.test', amount: '2.5', fee: '0', net_amount: '2.5', created_at: '2026-11-22T00:00:00Z' })
  })

  it('requires a separate confirmation before completing the transfer', async () => {
    const wrapper = mount(QQCommunityTransferView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } } })
    await wrapper.find('input[type="email"]').setValue('receiver@example.test')
    await wrapper.find('input[inputmode="decimal"]').setValue('2.5')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(createTransfer).toHaveBeenCalledWith({ to_email: 'receiver@example.test', amount: '2.5' })
    expect(confirmTransfer).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('qqCommunity.confirmTransfer')
    await wrapper.findAll('button').find(button => button.text() === 'qqCommunity.confirmAndSend')!.trigger('click')
    await flushPromises()
    expect(confirmTransfer).toHaveBeenCalledWith('a'.repeat(64))
    expect(wrapper.text()).toContain('qqCommunity.transferComplete')
  })
})
