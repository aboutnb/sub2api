import { mount, flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import TotpStepUpDialog from '../TotpStepUpDialog.vue'
import { useStepUp } from '@/composables/useStepUp'

const { stepUp } = vi.hoisted(() => ({ stepUp: vi.fn() }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/stores', () => ({ useAppStore: () => ({ showError: vi.fn() }) }))
vi.mock('@/api', () => ({ totpAPI: { stepUp } }))

describe('TotpStepUpDialog', () => {
  it('keeps verification and cancellation guarded while a code is pending', async () => {
    let finish!: () => void
    stepUp.mockReturnValue(new Promise<void>(resolve => { finish = resolve }))
    const controller = useStepUp()
    const wrapper = mount(TotpStepUpDialog, { props: { controller } })
    const result = controller.prompt()
    await flushPromises()
    const inputs = wrapper.findAll('input[maxlength="1"]')
    expect(inputs).toHaveLength(6)
    expect(inputs[0].attributes('aria-label')).toBe('stepUp.title 1/6')
    await inputs[0].trigger('paste', { clipboardData: { getData: () => '123456' } })
    expect(stepUp).toHaveBeenCalledWith('123456')
    expect(inputs.every(input => input.attributes('disabled') !== undefined)).toBe(true)
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    finish()
    await flushPromises()
    expect(await result).toBe(true)
    expect(controller.visible.value).toBe(false)
    wrapper.unmount()
  })
})
