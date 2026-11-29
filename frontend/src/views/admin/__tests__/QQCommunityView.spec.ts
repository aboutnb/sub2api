import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const getConfig = vi.hoisted(() => vi.fn())
const saveConfig = vi.hoisted(() => vi.fn())
const getGroupSettings = vi.hoisted(() => vi.fn())
const saveGroupSettings = vi.hoisted(() => vi.fn())
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})
vi.mock('@/api/admin/qqCommunity', () => ({ qqCommunityAdminAPI: { getConfig, saveConfig, getGroupSettings, saveGroupSettings, history: async () => [{ kind: 'activity', member: 'member-x', amount: '1.5', at: '2026-11-01T08:00:00Z' }] } }))

import QQCommunityView from '../QQCommunityView.vue'
import Select from '@/components/common/Select.vue'

describe('QQCommunityView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getConfig.mockResolvedValue({ app_id: 'app-1', enabled: true, allowed_group_ids: ['group-1'], secret_configured: true })
    getGroupSettings.mockResolvedValue({ app_id: 'app-1', group_id: 'group-1', checkin_enabled: true, checkin_amount: '1.5' })
    saveConfig.mockResolvedValue({ app_id: 'app-1', enabled: true, allowed_group_ids: ['group-1'], secret_configured: true })
    saveGroupSettings.mockResolvedValue(undefined)
  })

  it('loads a selected group without saving reward settings', async () => {
    getConfig.mockResolvedValue({ app_id: 'app-1', enabled: true, allowed_group_ids: ['group-1', 'group-2'], secret_configured: true })
    const wrapper = mount(QQCommunityView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' }, QQRanking: true, RouterLink: true } } })
    await flushPromises()
    const selector = wrapper.findComponent(Select)
    selector.vm.$emit('update:modelValue', 'group-2')
    selector.vm.$emit('change', 'group-2')
    await flushPromises()
    expect(getGroupSettings).toHaveBeenLastCalledWith('app-1', 'group-2')
    expect(saveGroupSettings).not.toHaveBeenCalled()
    expect(saveConfig).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('loads the allowed group and its check-in controls without exposing the secret', async () => {
    const wrapper = mount(QQCommunityView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } } })
    await flushPromises()
    expect(wrapper.text()).toContain('group-1')
    expect(wrapper.text()).toContain('member-x')
    expect(wrapper.find('input[type="password"]').element.getAttribute('placeholder')).toBe('qqCommunity.secretReplace')
    expect((wrapper.find('input[type="number"][max="1000"]').element as HTMLInputElement).value).toBe('1.5')
  })

  it('keeps a configured secret but requires one after changing the app ID', async () => {
    const wrapper = mount(QQCommunityView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } } })
    await flushPromises()
    const form = wrapper.findAll('form')[0]
    expect(form.find('input[type="password"]').attributes('required')).toBeUndefined()
    expect(form.find('button[type="submit"]').attributes('disabled')).toBeUndefined()
    await form.trigger('submit')
    await flushPromises()
    expect(saveConfig).toHaveBeenCalledWith(expect.objectContaining({ app_id: 'app-1', app_secret: '' }))
    await form.find('input').setValue('new-app')
    expect(form.find('input[type="password"]').attributes('required')).toBeDefined()
    expect(form.find('button[type="submit"]').attributes('disabled')).toBeDefined()
  })

  it('saves group reward settings separately from the application secret', async () => {
    const wrapper = mount(QQCommunityView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } } })
    await flushPromises()
    await wrapper.findAll('form')[1].trigger('submit')
    await flushPromises()
    expect(saveGroupSettings).toHaveBeenCalledWith({ app_id: 'app-1', group_id: 'group-1', checkin_enabled: true, checkin_amount: '1.5', activity_messages: 0, activity_amount: '0' })
  })

  it('constrains group reward amounts to the backend range and precision', async () => {
    const wrapper = mount(QQCommunityView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } } })
    await flushPromises()
    const rewardInputs = wrapper.findAll('input[type="number"][max="1000"][step="0.00000001"]')
    expect(rewardInputs).toHaveLength(2)
    expect(rewardInputs[0].attributes('min')).toBe('0.00000001')
    expect(rewardInputs[0].attributes('required')).toBeDefined()
    expect(rewardInputs[1].attributes('min')).toBe('0')
    await wrapper.findAll('input[type="number"]')[1].setValue(1)
    expect(rewardInputs[1].attributes('min')).toBe('0.00000001')
  })

  it('updates the group reward switch without submitting the form', async () => {
    const wrapper = mount(QQCommunityView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' }, RouterLink: true } } })
    await flushPromises()
    const toggle = wrapper.get('#qq-checkin-enabled')
    expect(toggle.attributes('aria-checked')).toBe('true')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-checked')).toBe('false')
    expect(saveGroupSettings).not.toHaveBeenCalled()
    await wrapper.findAll('form')[1].trigger('submit')
    await flushPromises()
    expect(saveGroupSettings).toHaveBeenCalledWith(expect.objectContaining({ checkin_enabled: false }))
    wrapper.unmount()
  })
})
