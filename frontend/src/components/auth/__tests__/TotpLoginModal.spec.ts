import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import TotpLoginModal from '@/components/auth/TotpLoginModal.vue'

const { showErrorMock } = vi.hoisted(() => ({
  showErrorMock: vi.fn(),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
  }),
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    showError: (...args: any[]) => showErrorMock(...args),
  }),
}))

describe('TotpLoginModal', () => {
  it('labels six responsive code fields and submits a pasted code once', async () => {
    const wrapper = mount(TotpLoginModal, { props: { tempToken: 'temp-token' } })
    const inputs = wrapper.findAll('input[maxlength="1"]')
    expect(inputs).toHaveLength(6)
    expect(inputs.map(input => input.attributes('aria-label'))).toEqual(
      Array.from({ length: 6 }, (_, i) => `profile.totp.loginTitle ${i + 1}/6`)
    )
    await inputs[0].trigger('paste', { clipboardData: { getData: () => '123456' } })
    expect(wrapper.emitted('verify')).toEqual([['123456']])
    expect(inputs.map(input => (input.element as HTMLInputElement).value).join('')).toBe('123456')
    wrapper.unmount()
  })
  beforeEach(() => {
    showErrorMock.mockReset()
  })

  it('sends verification errors to toast and does not render inline red text', async () => {
    const wrapper = mount(TotpLoginModal, {
      props: {
        tempToken: 'temp-token',
        userEmailMasked: 'u***@example.com',
      },
    })

    ;(wrapper.vm as unknown as { setError: (message: string) => void }).setError('Invalid code')
    await wrapper.vm.$nextTick()

    expect(showErrorMock).toHaveBeenCalledWith('Invalid code')
    expect(wrapper.text()).not.toContain('Invalid code')
    expect(wrapper.find('.bg-red-50').exists()).toBe(false)
  })
})
