import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import SetupWizardView from '../setup/SetupWizardView.vue'

const { testDatabase, testRedis, install } = vi.hoisted(() => ({
  testDatabase: vi.fn().mockResolvedValue({}),
  testRedis: vi.fn().mockResolvedValue({}),
  install: vi.fn(),
}))
vi.mock('@/api/setup', () => ({ testDatabase, testRedis, install }))
vi.mock('@/api/client', () => ({ buildGatewayUrl: (path: string) => path }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('SetupWizardView', () => {
  it('keeps Redis TLS in the Redis step and preserves connection-gated navigation', async () => {
    const wrapper = mount(SetupWizardView)
    const next = () => wrapper.findAll('button').find((button) => button.text().includes('common.next'))!
    const test = () => wrapper.findAll('button').find((button) => button.text().includes('setup.status.testConnection'))!
    expect(wrapper.find('[role="switch"]').exists()).toBe(false)
    expect(next().attributes('disabled')).toBeDefined()
    expect(wrapper.get('label[for="setup-db-host"]').text()).toBe('setup.database.host')
    await test().trigger('click')
    await flushPromises()
    expect(next().attributes('disabled')).toBeUndefined()
    await next().trigger('click')
    expect(wrapper.get('[aria-current="step"]').attributes('aria-label')).toBe('setup.redis.title')
    expect(wrapper.findAll('[role="switch"]')).toHaveLength(1)
    expect(next().attributes('disabled')).toBeDefined()
    await wrapper.get('[role="switch"]').trigger('click')
    await test().trigger('click')
    await flushPromises()
    expect(testRedis).toHaveBeenCalledWith(expect.objectContaining({ enable_tls: true }))
    await next().trigger('click')
    expect(wrapper.get('[aria-current="step"]').attributes('aria-label')).toBe('setup.admin.title')
    expect(install).not.toHaveBeenCalled()
  })
})
