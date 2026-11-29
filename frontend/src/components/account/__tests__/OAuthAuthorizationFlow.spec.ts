import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import OAuthAuthorizationFlow from '../OAuthAuthorizationFlow.vue'

const copy = vi.hoisted(() => vi.fn())
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key })
}))
vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copied: false, copyToClipboard: copy })
}))

const global = {
  stubs: { Icon: true },
  mocks: { $t: (key: string) => key }
}

describe('OAuthAuthorizationFlow presentation and actions', () => {
  it('keeps manual generation and safety notices visible', async () => {
    const wrapper = mount(OAuthAuthorizationFlow, {
      props: { addMethod: 'oauth', platform: 'openai' }, global
    })
    expect(wrapper.text()).toContain('admin.accounts.oauth.openai.importantNotice')
    expect(wrapper.text()).toContain('admin.accounts.oauth.authMethod')
    expect(wrapper.text()).not.toContain('Authorization Method')
    expect(wrapper.get('input[type="radio"]').classes()).toContain('accent-primary-600')
    expect(wrapper.classes()).not.toContain('border-blue-200')
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('generate-url')).toHaveLength(1)
    expect(wrapper.get('textarea').attributes('aria-label')).toBe('admin.accounts.oauth.openai.authCode')
  })

  it('copies a generated URL through its named icon action', async () => {
    const wrapper = mount(OAuthAuthorizationFlow, {
      props: { addMethod: 'oauth', authUrl: 'https://example.test/oauth' }, global
    })
    const button = wrapper.get('button[aria-label="common.copy"]')
    expect(button.classes()).toContain('btn-ghost')
    await button.trigger('click')
    expect(copy).toHaveBeenCalledWith('https://example.test/oauth', expect.any(String))
  })

  it('retains empty and loading guards on refresh-token submission', async () => {
    const wrapper = mount(OAuthAuthorizationFlow, {
      props: {
        addMethod: 'oauth', platform: 'openai', showRefreshTokenOption: true,
        initialInputMethod: 'refresh_token', error: 'Test validation error'
      }, global
    })
    expect(wrapper.text()).toContain('Test validation error')
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    await wrapper.get('textarea[aria-label="Refresh Token"]').setValue('  test-token  ')
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('validate-refresh-token')).toEqual([['test-token']])
    await wrapper.setProps({ loading: true })
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
  })
})
