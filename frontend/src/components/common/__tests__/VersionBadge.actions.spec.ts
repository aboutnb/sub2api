import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import VersionBadge from '../VersionBadge.vue'

const mocks = vi.hoisted(() => ({
  fetchVersion: vi.fn(), performUpdate: vi.fn(), restartService: vi.fn(),
  getRollbackVersions: vi.fn(), rollback: vi.fn(),
}))
vi.mock('@/stores', () => ({
  useAuthStore: () => ({ isAdmin: true }),
  useAppStore: () => ({ fetchVersion: mocks.fetchVersion, versionLoading: false, currentVersion: '1.0', hasUpdate: false, buildType: 'release' }),
}))
vi.mock('@/api/admin/system', () => mocks)
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copied: false, copyToClipboard: vi.fn() }) }))
enableAutoUnmount(afterEach)
afterEach(() => vi.clearAllMocks())

describe('version panel shared actions', () => {
  it('selects a version and deployment instructions without executing rollback', async () => {
    mocks.getRollbackVersions.mockResolvedValueOnce({ versions: [{ version: '0.9.0', published_at: '2026-11-01T00:00:00Z' }] })
    const wrapper = mount(VersionBadge, { global: { stubs: { Icon: true } } })
    await wrapper.get('button').trigger('click')
    await wrapper.findAll('button').find(button => button.text() === 'version.rollback')!.trigger('click')
    await flushPromises()
    const version = wrapper.findAll('button').find(button => button.text().includes('v0.9.0'))!
    expect(version.attributes('aria-pressed')).toBe('false')
    await version.trigger('click')
    expect(version.attributes('aria-pressed')).toBe('true')
    const docker = wrapper.findAll('button').find(button => button.text() === 'version.deployDocker')!
    await docker.trigger('click')
    expect(docker.attributes('aria-pressed')).toBe('true')
    expect(wrapper.text()).toContain('docker compose up -d')
    await version.trigger('click')
    expect(version.attributes('aria-pressed')).toBe('false')
    await expect.poll(() => wrapper.text()).not.toContain('docker compose up -d')
    expect(mocks.performUpdate).not.toHaveBeenCalled()
    expect(mocks.restartService).not.toHaveBeenCalled()
    expect(mocks.rollback).not.toHaveBeenCalled()
  })

  it('uses shared rollback disclosure and retry without performing an update', async () => {
    mocks.getRollbackVersions.mockRejectedValueOnce(new Error('offline'))
    const wrapper = mount(VersionBadge, { global: { stubs: { Icon: true } } })
    await wrapper.get('button').trigger('click')
    const disclosure = wrapper.findAll('button').find(button => button.text() === 'version.rollback')!
    expect(disclosure.classes()).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
    expect(disclosure.attributes('aria-expanded')).toBe('false')
    await disclosure.trigger('click')
    await flushPromises()
    expect(disclosure.attributes('aria-expanded')).toBe('true')
    const retry = wrapper.findAll('button').find(button => button.text() === 'version.retry')!
    expect(retry.classes()).toEqual(expect.arrayContaining(['btn', 'btn-secondary']))
    expect(retry.attributes('type')).toBe('button')
    expect(mocks.performUpdate).not.toHaveBeenCalled()
    expect(mocks.restartService).not.toHaveBeenCalled()
    expect(mocks.rollback).not.toHaveBeenCalled()
  })
})
