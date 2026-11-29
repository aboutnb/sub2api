import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import QualityProbeFields from '../QualityProbeFields.vue'
import Select from '@/components/common/Select.vue'
import type { PelicanTestConfig } from '@/types'

const { getAll } = vi.hoisted(() => ({ getAll: vi.fn() }))
vi.mock('@/api/admin/groups', () => ({ getAll }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)

function config(): PelicanTestConfig {
  return {
    question_kind: 'candy', prompt_mode: 'custom', prompt: 'Question',
    reasoning_effort: 'medium', parallel_count: 1,
    quality: { expected_answer: 'Answer', action: 'observe_only', remove_group_ids: [], auto_restore: false,
      judge: { kind: 'llm', group_id: 3, model_id: 'judge-model', prompt: 'Grade the answer' } },
  }
}

describe('quality probe configuration', () => {
  beforeEach(() => { vi.resetAllMocks(); getAll.mockResolvedValue([{ id: 3, name: 'Judge group' }, { id: 4, name: 'Other group' }]) })

  it('loads actual groups and updates the judge without mutating the existing plan', async () => {
    const original = config()
    const wrapper = mount(QualityProbeFields, { props: { modelValue: original } })
    await flushPromises()
    expect(wrapper.getComponent(Select).props('options')).toContainEqual({ value: 4, label: 'Other group' })
    wrapper.getComponent(Select).vm.$emit('update:modelValue', '4')
    const updated = wrapper.emitted('update:modelValue')![0][0] as PelicanTestConfig
    expect(updated.quality?.judge).toEqual({ ...original.quality!.judge, group_id: 4 })
    expect(updated.quality?.action).toBe('observe_only')
    expect(original.quality?.judge?.group_id).toBe(3)
  })

  it('preserves the grading policy when editing the reference answer', async () => {
    const original = config()
    const wrapper = mount(QualityProbeFields, { props: { modelValue: original } })
    await wrapper.findAll('textarea')[1].setValue('New reference')
    const updated = wrapper.emitted('update:modelValue')![0][0] as PelicanTestConfig
    expect(updated.quality).toEqual({ ...original.quality, expected_answer: 'New reference' })
    expect(original.quality?.expected_answer).toBe('Answer')
  })

  it('reports group loading failure and cancels outstanding work on close', async () => {
    getAll.mockRejectedValue(new Error('unavailable'))
    const wrapper = mount(QualityProbeFields, { props: { modelValue: config() } })
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toBe('admin.scheduledTests.qualityGroupsFailed')
    const signal = getAll.mock.calls[0][1] as AbortSignal
    expect(signal.aborted).toBe(false)
    wrapper.unmount()
    expect(signal.aborted).toBe(true)
  })
})
