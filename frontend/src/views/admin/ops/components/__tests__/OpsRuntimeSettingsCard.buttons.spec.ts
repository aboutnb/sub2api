import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import OpsRuntimeSettingsCard from '../OpsRuntimeSettingsCard.vue'

const api = vi.hoisted(() => ({ getAlertRuntimeSettings: vi.fn() }))
vi.mock('@/api/admin/ops', () => ({ opsAPI: api }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)

describe('runtime settings refresh control', () => {
  it('uses the shared button and remains disabled until the read completes', async () => {
    let finish!: (value: null) => void
    api.getAlertRuntimeSettings.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    const wrapper = mount(OpsRuntimeSettingsCard, { global: { stubs: { BaseDialog: true } } })
    await nextTick()
    const refresh = wrapper.get('button')
    expect(refresh.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
    expect(refresh.attributes('type')).toBe('button')
    expect(refresh.attributes('disabled')).toBeDefined()
    await refresh.trigger('click')
    expect(api.getAlertRuntimeSettings).toHaveBeenCalledTimes(1)
    finish(null)
    await flushPromises()
    expect(refresh.attributes('disabled')).toBeUndefined()
    api.getAlertRuntimeSettings.mockResolvedValueOnce(null)
    await refresh.trigger('click')
    await flushPromises()
    expect(api.getAlertRuntimeSettings).toHaveBeenCalledTimes(2)
  })
})
