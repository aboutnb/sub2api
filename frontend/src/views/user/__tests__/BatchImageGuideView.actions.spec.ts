import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import BatchImageGuideView from '../BatchImageGuideView.vue'
import Select from '@/components/common/Select.vue'

const api = vi.hoisted(() => ({
  listBatchImageJobs: vi.fn(), listBatchImageModels: vi.fn(),
  submitBatchImageJob: vi.fn(), deleteBatchImageJobRecord: vi.fn(),
  downloadBatchImageZip: vi.fn(),
}))
vi.mock('@/api/batchImage', async original => ({
  ...await original<typeof import('@/api/batchImage')>(), ...api,
}))
vi.mock('@/api', () => ({ keysAPI: { list: vi.fn().mockResolvedValue({ items: [
  { id: 1, key: 'synthetic-key', name: 'Fixture', status: 'active', group: { platform: 'gemini', allow_batch_image_generation: true } },
] }) } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({
  fetchPublicSettings: vi.fn(), showError: vi.fn(), showSuccess: vi.fn(),
}) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
vi.mock('vue-i18n', async original => ({
  ...await original<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } }),
}))

let wrapper: ReturnType<typeof mount> | undefined
afterEach(() => { wrapper?.unmount(); vi.clearAllMocks() })

describe('batch image shared actions', () => {
  it('keeps draft choices typed and disables the model selector for empty results without submitting', async () => {
    api.listBatchImageModels.mockResolvedValue({ data: [{ id: 'gemini-image' }] })
    api.listBatchImageJobs.mockResolvedValue({ data: [], has_more: false })
    wrapper = mount(BatchImageGuideView, { global: { stubs: {
      AppLayout: { template: '<div><slot /></div>' },
      TablePageLayout: { template: '<div><slot name="filters" /></div>' },
      BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' },
      Select: true, SearchInput: true, Icon: true, Teleport: true, 'i18n-t': true,
    } } })
    await flushPromises()
    await wrapper.findAll('button').find(button => button.text() === 'batchImage.actions.createJob')!.trigger('click')
    const choice = (id: string) => wrapper!.findAllComponents(Select).find(select => select.attributes('id') === id)!
    choice('batch-create-key').vm.$emit('update:modelValue', '1')
    await flushPromises()
    expect(choice('batch-create-key').props('modelValue')).toBe(1)
    expect(choice('batch-create-model').props('disabled')).toBe(false)
    expect(choice('batch-create-model').props('modelValue')).toBe('gemini-image')
    choice('batch-create-format').vm.$emit('update:modelValue', 'image/webp')
    const count = wrapper.findAllComponents(Select).find(select => select.attributes('aria-label') === 'batchImage.create.outputCountPerPrompt')!
    count.vm.$emit('update:modelValue', '4')
    await flushPromises()
    expect(count.props('modelValue')).toBe(4)
    expect(choice('batch-create-format').props('modelValue')).toBe('image/webp')
    choice('batch-create-key').vm.$emit('update:modelValue', 0)
    await flushPromises()
    expect(choice('batch-create-model').props('disabled')).toBe(true)
    expect(choice('batch-create-model').props('modelValue')).toBe('')
    expect(api.submitBatchImageJob).not.toHaveBeenCalled()
  })

  it('keeps compact labeled actions and opens the menu without mutating jobs', async () => {
    api.listBatchImageModels.mockResolvedValue({ data: [] })
    api.listBatchImageJobs.mockResolvedValue({ data: [{
      id: 'fixture-job', task_name: 'Fixture', status: 'failed', model: 'fixture',
      item_count: 1, success_count: 0, fail_count: 1, created_at: 1,
      estimated_cost: 0, hold_amount: 0, actual_cost: 0,
    }], has_more: false })
    wrapper = mount(BatchImageGuideView, { global: { stubs: {
      AppLayout: { template: '<div><slot /></div>' },
      TablePageLayout: { template: '<div><slot name="filters" /><slot name="table" /></div>' },
      DataTable: { props: ['data'], template: '<div><div v-for="row in data" :key="row.id"><div data-test="job-entry"><slot name="cell-id" :row="row" /></div><slot name="cell-actions" :row="row" /></div></div>' },
      BaseDialog: true, Select: true, SearchInput: true, Icon: true, Teleport: true, 'i18n-t': true,
    } } })
    await flushPromises()
    expect(wrapper.get('[data-test="job-entry"] button').classes()).toEqual(
      expect.arrayContaining(['btn', 'btn-ghost']),
    )
    for (const label of ['viewDetail', 'downloadZip', 'moreActions']) {
      const button = wrapper.get(`[aria-label="batchImage.actions.${label}"]`)
      expect(button.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost', 'btn-icon']))
      expect(button.attributes('type')).toBe('button')
    }
    expect(wrapper.get('[aria-label="batchImage.actions.downloadZip"]').attributes('disabled')).toBeDefined()
    const more = wrapper.get('[aria-label="batchImage.actions.moreActions"]')
    expect(more.attributes('aria-expanded')).toBe('false')
    await more.trigger('click')
    expect(more.attributes('aria-expanded')).toBe('true')
    await more.trigger('click')
    expect(more.attributes('aria-expanded')).toBe('false')
    expect(api.submitBatchImageJob).not.toHaveBeenCalled()
    expect(api.deleteBatchImageJobRecord).not.toHaveBeenCalled()
    expect(api.downloadBatchImageZip).not.toHaveBeenCalled()
  })
})
