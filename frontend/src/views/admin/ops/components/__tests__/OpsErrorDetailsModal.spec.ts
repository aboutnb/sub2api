import { flushPromises, shallowMount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import Select from '@/components/common/Select.vue'
import OpsErrorDetailsModal from '../OpsErrorDetailsModal.vue'

const { list } = vi.hoisted(() => ({ list: vi.fn() }))
vi.mock('@/api/admin/ops', () => ({
  opsAPI: { listRequestErrors: list, listUpstreamErrors: list },
  default: { listRequestErrors: list, listUpstreamErrors: list }
}))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key })
}))

describe('operations error list filters', () => {
  beforeEach(() => {
    list.mockReset().mockResolvedValue({ items: [], total: 0 })
  })

  it('names each filter and preserves filtering and reset behavior', async () => {
    const wrapper = shallowMount(OpsErrorDetailsModal, {
      props: { show: false, timeRange: '1h', errorType: 'request' },
      global: { stubs: { BaseDialog: { template: '<div><slot /></div>' } } }
    })
    await wrapper.setProps({ show: true })
    await flushPromises()
    const filters = wrapper.findAllComponents(Select)
    expect(filters).toHaveLength(4)
    expect(new Set(filters.map(filter => filter.props('ariaLabel'))).size).toBe(4)
    expect(filters.every(filter => Boolean(filter.props('ariaLabel')))).toBe(true)
    expect(wrapper.get('input').attributes('aria-label')).toBe('admin.ops.errorDetails.searchPlaceholder')
    filters[0].vm.$emit('update:modelValue', 429)
    filters[2].vm.$emit('update:modelValue', 'provider')
    await flushPromises()
    expect(list.mock.lastCall![0]).toMatchObject({ status_codes: '429', error_owner: 'provider', page: 1 })
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(list.mock.lastCall![0]).not.toHaveProperty('status_codes')
    expect(list.mock.lastCall![0]).not.toHaveProperty('error_owner')
    expect(list.mock.lastCall![0].view).toBe('errors')
    wrapper.unmount()
  })
})
