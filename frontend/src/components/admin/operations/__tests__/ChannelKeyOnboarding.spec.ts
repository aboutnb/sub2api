import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import ChannelKeyOnboarding from '../ChannelKeyOnboarding.vue'
import Select from '@/components/common/Select.vue'

const post = vi.hoisted(() => vi.fn())
vi.mock('@/api/client', () => ({ apiClient: { post } }))
vi.mock('vue-i18n', async () => ({ ...await vi.importActual('vue-i18n'), useI18n: () => ({ t: (key: string) => key }) }))

describe('Channel key onboarding selectors', () => {
  it('preserves numeric group identity and only creates on the explicit action', async () => {
    post.mockResolvedValue({ data: { id: 7 } })
    const wrapper = mount(ChannelKeyOnboarding, { props: { groups: [12, 34] }, global: { stubs: { MatureProviderImport: true, AccountTestModal: true } } })
    await flushPromises()
    const selectors = wrapper.findAllComponents(Select)
    selectors[0].vm.$emit('update:modelValue', 'gemini')
    selectors[1].vm.$emit('update:modelValue', 34)
    await wrapper.findAll('input')[0].setValue('Test supplier')
    await wrapper.findAll('input')[1].setValue('test-model')
    await wrapper.get('input[type="url"]').setValue('https://supplier.test')
    await wrapper.get('input[type="password"]').setValue('test-only-key')
    expect(post).not.toHaveBeenCalled()
    await wrapper.get('button.btn-primary').trigger('click')
    await flushPromises()
    expect(post).toHaveBeenCalledWith('/admin/accounts', expect.objectContaining({ platform: 'gemini', group_ids: [34], verify_supplier_model: 'test-model' }), expect.any(Object))
    expect((wrapper.get('input[type="password"]').element as HTMLInputElement).value).toBe('')
    await wrapper.setProps({ groups: [] })
    expect(wrapper.get('button.btn-primary').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })
})
