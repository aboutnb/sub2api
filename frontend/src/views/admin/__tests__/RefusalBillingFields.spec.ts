import { mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import RefusalBillingFields from '@/components/admin/groups/RefusalBillingFields.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

it('only asks for a positive price in fixed mode', async () => {
  const wrapper = mount(RefusalBillingFields, { props: { mode: 'free', price: 0 } })
  expect(wrapper.get('select').element.value).toBe('free')
  expect(wrapper.find('input').exists()).toBe(false)
  await wrapper.get('select').setValue('fixed')
  expect(wrapper.emitted('update:mode')).toEqual([['fixed']])
  await wrapper.setProps({ mode: 'fixed' })
  const input = wrapper.get('input')
  expect(input.element.checkValidity()).toBe(false)
  await input.setValue('0.1')
  expect(input.element.checkValidity()).toBe(true)
  expect(wrapper.emitted('update:price')).toEqual([[0.1]])
  await wrapper.setProps({ mode: 'usage' })
  expect(wrapper.find('input').exists()).toBe(false)
})
