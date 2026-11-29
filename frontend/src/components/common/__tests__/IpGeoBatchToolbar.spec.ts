import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import IpGeoBatchToolbar from '../IpGeoBatchToolbar.vue'

const lookup = vi.hoisted(() => ({ fetchBatch: vi.fn(), getEntry: vi.fn(() => ({ status: 'idle' })) }))
vi.mock('@/utils/ipGeoLookup', () => lookup)
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)
afterEach(() => vi.clearAllMocks())

describe('shared IP lookup toolbar', () => {
  it('uses a shared button and disables it while querying unique IPs', async () => {
    let finish!: (ok: boolean) => void
    lookup.fetchBatch.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    const wrapper = mount(IpGeoBatchToolbar, { props: { ips: ['192.0.2.1', '2001:db8::1', '192.0.2.1', null] } })
    const button = wrapper.get('button')
    expect(button.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
    expect(button.attributes('type')).toBe('button')
    await button.trigger('click')
    expect(lookup.fetchBatch).toHaveBeenCalledWith(['192.0.2.1', '2001:db8::1'])
    expect(button.attributes('disabled')).toBeDefined()
    await button.trigger('click')
    expect(lookup.fetchBatch).toHaveBeenCalledTimes(1)
    finish(false)
    await flushPromises()
    expect(wrapper.emitted('failed')).toHaveLength(1)
    expect(button.attributes('disabled')).toBeUndefined()
  })

  it('does not render when there are no IPs', () => {
    const wrapper = mount(IpGeoBatchToolbar, { props: { ips: [null, undefined, ''] } })
    expect(wrapper.find('button').exists()).toBe(false)
  })
})
