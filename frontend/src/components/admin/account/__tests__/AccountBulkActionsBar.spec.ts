import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

import AccountBulkActionsBar from '../AccountBulkActionsBar.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key
  })
}))

describe('AccountBulkActionsBar', () => {
  it('hides bulk actions for an empty result and restores them when results arrive', async () => {
    const wrapper = mount(AccountBulkActionsBar, {
      props: { selectedIds: [], totalResults: 0, selectingAll: false, allResultsSelected: false }
    })
    expect(wrapper.find('button').exists()).toBe(false)
    await wrapper.setProps({ totalResults: 2 })
    expect(wrapper.findAll('button')).toHaveLength(2)
    await wrapper.setProps({ totalResults: 0, selectedIds: [1] })
    expect(wrapper.findAll('button').some(button => button.text() === 'admin.accounts.bulkEdit.submit')).toBe(false)
    expect(wrapper.findAll('button').some(button => button.text() === 'admin.accounts.bulkActions.clear')).toBe(true)
    wrapper.unmount()
  })
  it('preserves selected-row actions and scheduling direction after regrouping', async () => {
    const wrapper = mount(AccountBulkActionsBar, {
      props: { selectedIds: [1, 2], totalResults: 45, selectingAll: false, allResultsSelected: false }
    })
    const actions = [
      ['edit', 'edit-selected'], ['delete', 'delete'], ['resetStatus', 'reset-status'],
      ['refreshToken', 'refresh-token'], ['batchTest', 'batch-test'], ['clear', 'clear']
    ]
    for (const [label, event] of actions) {
      const button = wrapper.findAll('button').find(item => item.text() === `admin.accounts.bulkActions.${label}`)!
      expect(button.attributes('type')).toBe('button')
      await button.trigger('click')
      expect(wrapper.emitted(event)).toHaveLength(1)
    }
    for (const label of ['enableScheduling', 'disableScheduling']) {
      await wrapper.findAll('button').find(item => item.text() === `admin.accounts.bulkActions.${label}`)!.trigger('click')
    }
    expect(wrapper.emitted('toggle-schedulable')).toEqual([[true], [false]])
    expect(wrapper.findAll('button.btn-primary')).toHaveLength(1)
    wrapper.unmount()
  })

  it('allows selecting all results before any row is selected', async () => {
    const wrapper = mount(AccountBulkActionsBar, {
      props: {
        selectedIds: [],
        totalResults: 45,
        selectingAll: false,
        allResultsSelected: false
      }
    })

    const button = wrapper.findAll('button').find(item =>
      item.text().includes('admin.accounts.bulkActions.selectAllResults')
    )

    expect(button).toBeDefined()
    await button!.trigger('click')
    expect(wrapper.emitted('select-all-results')).toHaveLength(1)
  })

  it('preserves the upstream billing probe action from v0.1.166', async () => {
    const wrapper = mount(AccountBulkActionsBar, {
      props: {
        selectedIds: [1],
        totalResults: 45,
        selectingAll: false,
        allResultsSelected: false
      }
    })

    const button = wrapper.findAll('button').find(item =>
      item.text().includes('admin.accounts.bulkActions.probeUpstreamBilling')
    )

    expect(button).toBeDefined()
    await button!.trigger('click')
    expect(wrapper.emitted('probe-upstream-billing')).toHaveLength(1)
  })
})
