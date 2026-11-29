import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import UpstreamChannelSelector from '../UpstreamChannelSelector.vue'
import Select from '@/components/common/Select.vue'
import { listUpstreamChannels, type UpstreamChannel } from '@/api/admin/upstreamChannels'

vi.mock('@/api/admin/upstreamChannels', () => ({ listUpstreamChannels: vi.fn() }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)
afterEach(() => vi.clearAllMocks())

describe('upstream channel selection', () => {
  it('loads once on focus and retains an existing selection outside the current page', async () => {
    let resolve!: (value: { items: UpstreamChannel[]; total: number }) => void
    vi.mocked(listUpstreamChannels).mockReturnValue(new Promise(done => { resolve = done }))
    const selected = { id: 9, name: 'Existing', code: 'existing' } as UpstreamChannel
    const wrapper = mount(UpstreamChannelSelector, { props: { modelValue: 9, selected, allowKeep: true } })
    expect(listUpstreamChannels).not.toHaveBeenCalled()
    await wrapper.get('[role="combobox"]').trigger('focusin')
    await wrapper.get('[role="combobox"]').trigger('focusin')
    expect(listUpstreamChannels).toHaveBeenCalledTimes(1)
    resolve({ items: [{ id: 7, name: 'Loaded', code: 'loaded', members: 2 } as UpstreamChannel], total: 1 })
    await flushPromises()
    const select = wrapper.getComponent(Select)
    expect(select.props('options').map(option => option.value)).toEqual([-1, 0, 9, 7])
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    select.vm.$emit('update:modelValue', '7')
    expect(wrapper.emitted('update:modelValue')).toEqual([[7]])
    await wrapper.setProps({ disabled: true })
    expect(wrapper.get('[role="combobox"]').attributes('disabled')).toBeDefined()
  })
})
