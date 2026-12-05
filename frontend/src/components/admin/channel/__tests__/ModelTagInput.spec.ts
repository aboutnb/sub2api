import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import ModelTagInput from '../ModelTagInput.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)

describe('ModelTagInput', () => {
  it('adds a trimmed model on blur and ignores duplicates', async () => {
    const wrapper = mount(ModelTagInput, { props: { models: ['gpt-5.5'] } })
    const input = wrapper.get('input')
    await input.setValue(' gpt-5.5 ')
    await input.trigger('blur')
    expect(wrapper.emitted('update:models')).toBeUndefined()
    await input.setValue(' gpt-6-astra ')
    await input.trigger('blur')
    expect(wrapper.emitted('update:models')).toEqual([[['gpt-5.5', 'gpt-6-astra']]])
  })

  it('retains accessible removal and deduplicated bulk paste', async () => {
    const wrapper = mount(ModelTagInput, { props: { models: ['gpt-5.5'] } })
    await wrapper.get('button[aria-label="common.delete gpt-5.5"]').trigger('click')
    expect(wrapper.emitted('update:models')?.[0]).toEqual([[]])
    await wrapper.get('input').trigger('paste', {
      clipboardData: { getData: () => 'gpt-5.5\ngpt-6-astra,gpt-6-astra;  ' }
    })
    expect(wrapper.emitted('update:models')?.[1]).toEqual([['gpt-5.5', 'gpt-6-astra']])
  })
})
