import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import OpsEmailNotificationCard from '../OpsEmailNotificationCard.vue'

const api = vi.hoisted(() => ({
  getEmailNotificationConfig: vi.fn(),
  updateEmailNotificationConfig: vi.fn()
}))
vi.mock('@/api/admin/ops', () => ({ opsAPI: api }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

const config = {
  alert: { enabled: true, recipients: ['alerts@example.com'], min_severity: '', rate_limit_per_hour: 20, batching_window_seconds: 30, include_resolved_alerts: true },
  report: { enabled: true, recipients: ['reports@example.com'], daily_summary_enabled: true, daily_summary_schedule: '0 9 * * *', weekly_summary_enabled: false, weekly_summary_schedule: '', error_digest_enabled: false, error_digest_schedule: '', error_digest_min_count: 1, account_health_enabled: false, account_health_schedule: '', account_health_error_rate_threshold: 10 }
}

async function openEditor() {
  const wrapper = mount(OpsEmailNotificationCard, {
    global: { stubs: {
      Select: true,
      BaseDialog: { props: ['show'], template: '<section v-if="show"><slot /><slot name="footer" /></section>' }
    } }
  })
  await flushPromises()
  await wrapper.findAll('button').find(button => button.text() === 'common.edit')!.trigger('click')
  return wrapper
}

beforeEach(() => {
  vi.clearAllMocks()
  api.getEmailNotificationConfig.mockResolvedValue(structuredClone(config))
  api.updateEmailNotificationConfig.mockImplementation(async value => JSON.parse(JSON.stringify(value)))
})

describe('operations email editor', () => {
  it('keeps named report switches local and locks the editor during save', async () => {
    let finish!: (value: typeof config) => void
    api.updateEmailNotificationConfig.mockImplementation(() => new Promise(resolve => { finish = resolve }))
    const wrapper = await openEditor()
    const weekly = wrapper.get('[role="switch"][aria-label="admin.ops.email.weeklySummary"]')
    await weekly.trigger('click')
    await wrapper.get('#ops-weekly_summary_schedule').setValue('0 9 * * 1')
    expect(api.updateEmailNotificationConfig).not.toHaveBeenCalled()
    await wrapper.findAll('button').find(button => button.text() === 'common.save')!.trigger('click')
    expect(api.updateEmailNotificationConfig).toHaveBeenCalledWith({
      ...config, report: { ...config.report, weekly_summary_enabled: true, weekly_summary_schedule: '0 9 * * 1' }
    })
    expect(wrapper.get('fieldset').attributes('disabled')).toBeDefined()
    expect(weekly.attributes('disabled')).toBeDefined()
    expect(wrapper.findAll('button').find(button => button.text() === 'common.cancel')!.attributes('disabled')).toBeDefined()
    finish(structuredClone(config))
    await flushPromises()
    wrapper.unmount()
  })
  it('keeps alert and report recipient edits separate and preserves configuration on save', async () => {
    const wrapper = await openEditor()
    const inputs = wrapper.findAll('input[type="email"]')
    expect(inputs[0].attributes('aria-label')).toContain('alertTitle')
    expect(inputs[1].attributes('aria-label')).toContain('reportTitle')
    await inputs[0].setValue('NEW@example.com')
    await inputs[0].trigger('keydown', { key: 'Enter' })
    await wrapper.get('button[aria-label="common.delete: alerts@example.com"]').trigger('click')
    await wrapper.findAll('button').find(button => button.text() === 'common.save')!.trigger('click')
    await flushPromises()
    expect(api.updateEmailNotificationConfig).toHaveBeenCalledWith({
      ...config, alert: { ...config.alert, recipients: ['new@example.com'] }
    })
    expect(wrapper.find('input[type="email"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('rejects malformed recipients and disables save when an enabled group is empty', async () => {
    const wrapper = await openEditor()
    const input = wrapper.findAll('input[type="email"]')[1]
    await input.setValue('not-an-email')
    await input.trigger('keydown', { key: 'Enter' })
    expect(wrapper.text()).toContain('common.invalidEmail')
    await wrapper.get('button[aria-label="common.delete: reports@example.com"]').trigger('click')
    const save = wrapper.findAll('button').find(button => button.text() === 'common.save')!
    expect(save.attributes('disabled')).toBeDefined()
    expect(api.updateEmailNotificationConfig).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
