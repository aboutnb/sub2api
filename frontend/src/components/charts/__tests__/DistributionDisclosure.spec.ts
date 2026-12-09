import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import ModelDistributionChart from '../ModelDistributionChart.vue'
import EndpointDistributionChart from '../EndpointDistributionChart.vue'
import GroupDistributionChart from '../GroupDistributionChart.vue'
import UserBreakdownSubTable from '../UserBreakdownSubTable.vue'

const { fetchBreakdown } = vi.hoisted(() => ({ fetchBreakdown: vi.fn() }))
vi.mock('@/api/admin/dashboard', () => ({ getUserBreakdown: fetchBreakdown }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('vue-chartjs', () => ({ Doughnut: { template: '<div />' } }))

const stats = ['first', 'second'].map((name, index) => ({
  group_id: index + 1, group_name: name,
  model: name, endpoint: name, requests: 1, input_tokens: 10, output_tokens: 10,
  cache_creation_tokens: 0, cache_read_tokens: 0, total_tokens: 20,
  cost: 1, actual_cost: 1,
}))

describe.each([
  { name: 'model', component: ModelDistributionChart, data: { modelStats: stats } },
  { name: 'endpoint', component: EndpointDistributionChart, data: { endpointStats: stats } },
  { name: 'group', component: GroupDistributionChart, data: { groupStats: stats } },
])('$name disclosure', ({ component, data }) => {
  beforeEach(() => fetchBreakdown.mockReset())

  const render = (enableBreakdown = true) => mount(component, {
    props: { ...data, enableBreakdown },
    global: { stubs: { UserBreakdownSubTable: true } },
  })

  it('exposes an expandable button and fetches only once per activation', async () => {
    fetchBreakdown.mockResolvedValue({ users: [] })
    const wrapper = render()
    expect(wrapper.get('.distribution-body').classes()).toContain('flex-col')
    expect(wrapper.get('.distribution-body > div').classes()).toContain('shrink-0')
    expect(wrapper.get('.distribution-body [role="region"]').classes()).toContain('overflow-auto')
    const button = wrapper.get('tbody button')
    expect(button.attributes('type')).toBe('button')
    expect(button.attributes('aria-expanded')).toBe('false')
    await button.trigger('click')
    await flushPromises()
    expect(button.attributes('aria-expanded')).toBe('true')
    expect(fetchBreakdown).toHaveBeenCalledTimes(1)
    await button.trigger('click')
    expect(button.attributes('aria-expanded')).toBe('false')
    expect(wrapper.findComponent(UserBreakdownSubTable).exists()).toBe(false)
    expect(fetchBreakdown).toHaveBeenCalledTimes(1)
  })

  it('keeps static rows noninteractive when breakdown is unavailable', async () => {
    const wrapper = render(false)
    expect(wrapper.find('tbody button').exists()).toBe(false)
    await wrapper.get('tbody tr').trigger('click')
    expect(fetchBreakdown).not.toHaveBeenCalled()
  })

  it('ignores an earlier response after selecting another row', async () => {
    let resolveFirst!: (value: unknown) => void
    fetchBreakdown.mockImplementationOnce(() => new Promise((resolve) => { resolveFirst = resolve }))
    fetchBreakdown.mockResolvedValueOnce({ users: [{ user_id: 2 }] })
    const wrapper = render()
    const buttons = wrapper.findAll('tbody button')
    await buttons[0].trigger('click')
    await buttons[1].trigger('click')
    await flushPromises()
    resolveFirst({ users: [{ user_id: 1 }] })
    await flushPromises()
    expect(wrapper.getComponent(UserBreakdownSubTable).props('items')).toEqual([{ user_id: 2 }])
    expect(wrapper.getComponent(UserBreakdownSubTable).props('loading')).toBe(false)
  })
})
