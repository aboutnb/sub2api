import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import GroupAntiDistillationPanel from '../GroupAntiDistillationPanel.vue'

const { getAntiDistillation, saveAntiDistillation } = vi.hoisted(() => ({
  getAntiDistillation: vi.fn(),
  saveAntiDistillation: vi.fn(),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/api/admin/groups', () => ({ groupsAPI: { getAntiDistillation, saveAntiDistillation } }))

describe('GroupAntiDistillationPanel', () => {
  it('loads and saves the group-scoped protection settings', async () => {
    const initial = {
      enabled: false,
      pause_minutes: 120,
      low_token_enabled: false,
      low_token_threshold: 100,
      low_token_sample_count: 20,
      low_token_min_samples: 18,
      low_token_window_minutes: 10,
      probe_api_key_id: 0,
    }
    getAntiDistillation.mockReset().mockResolvedValue(initial)
    saveAntiDistillation.mockReset().mockResolvedValue({ ...initial, enabled: true, pause_minutes: 12, low_token_enabled: true })
    const wrapper = mount(GroupAntiDistillationPanel, { props: { groupId: 7 } })
    await flushPromises()

    const checkboxes = wrapper.findAll('input[type="checkbox"]')
    await checkboxes[0].setValue(true)
    await checkboxes[1].setValue(true)
    const numbers = wrapper.findAll('input[type="number"]')
    await numbers[0].setValue(12)
    await numbers[1].setValue(14)
    await numbers[2].setValue(51)
    await numbers[3].setValue(10)
    await numbers[4].setValue(8)
    await numbers[5].setValue(5)
    await wrapper.get('button[type="button"]').trigger('click')
    await flushPromises()

    expect(getAntiDistillation).toHaveBeenCalledWith(7)
    expect(saveAntiDistillation).toHaveBeenCalledWith(7, {
      ...initial,
      enabled: true,
      pause_minutes: 12,
      low_token_enabled: true,
      low_token_threshold: 14,
      low_token_sample_count: 10,
      low_token_min_samples: 8,
      low_token_window_minutes: 5,
      probe_api_key_id: 51,
    })
    expect(wrapper.text()).toContain('admin.groups.antiDistillation.saved')
  })
})
