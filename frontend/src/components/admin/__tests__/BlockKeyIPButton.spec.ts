import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import BlockKeyIPButton from '../BlockKeyIPButton.vue'
const { blockIP, showSuccess, showError } = vi.hoisted(() => ({ blockIP: vi.fn(), showSuccess: vi.fn(), showError: vi.fn() }))
vi.mock('@/api/admin/apiKeys', () => ({ default: { blockIP } }))
vi.mock('@/stores', () => ({ useAppStore: () => ({ showSuccess, showError }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
describe('BlockKeyIPButton', () => {
  beforeEach(() => { vi.clearAllMocks(); blockIP.mockResolvedValue({ ip: '2001:db8::1', api_key_id: 42 }) })
  it.each(['203.0.113.5', '2001:db8::1'])('blocks %s only on the associated key and ignores duplicate clicks', async ip => {
    const wrapper = mount(BlockKeyIPButton, { props: { keyId: 42, ip } })
    await wrapper.get('button').trigger('click')
    await flushPromises()
    await wrapper.get('button').trigger('click')
    expect(blockIP).toHaveBeenCalledOnce()
    expect(blockIP).toHaveBeenCalledWith(42, ip)
    expect(wrapper.text()).toContain('common.blockKeyIP.blocked')
    expect(showSuccess).toHaveBeenCalledOnce()
  })
  it('allows retry after a failed request', async () => {
    blockIP.mockRejectedValueOnce(new Error('unavailable'))
    const wrapper = mount(BlockKeyIPButton, { props: { keyId: 42, ip: '2001:db8::1' } })
    await wrapper.get('button').trigger('click'); await flushPromises()
    expect(showError).toHaveBeenCalledOnce(); expect(showSuccess).not.toHaveBeenCalled()
    expect(wrapper.get('button').attributes('disabled')).toBeUndefined()
    await wrapper.get('button').trigger('click'); await flushPromises()
    expect(showSuccess).toHaveBeenCalledOnce()
  })
  it.each([{ keyId: null, ip: '2001:db8::1' }, { keyId: 42, ip: '' }, { keyId: 42, ip: '2001:db8::1', deleted: true }])('hides unavailable actions: %j', props => {
    expect(mount(BlockKeyIPButton, { props }).find('button').exists()).toBe(false)
  })
})
