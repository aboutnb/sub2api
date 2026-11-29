import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import TLSFingerprintProfilesModal from '../TLSFingerprintProfilesModal.vue'
import { adminAPI } from '@/api/admin'

vi.mock('vue-i18n', async (original) => ({
  ...await original<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key })
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }) }))
vi.mock('@/api/admin', () => ({ adminAPI: { tlsFingerprintProfiles: {
  list: vi.fn().mockResolvedValue([]), create: vi.fn().mockResolvedValue({})
} } }))

describe('TLS fingerprint profile controls', () => {
  it('labels fields and submits the shared switch and parsed values', async () => {
    const wrapper = mount(TLSFingerprintProfilesModal, {
      props: { show: false },
      global: { stubs: {
        BaseDialog: { props: ['show'], template: '<section v-if="show"><slot /><slot name="footer" /></section>' },
        ConfirmDialog: true, Icon: true
      } }
    })
    await wrapper.setProps({ show: true })
    await flushPromises()
    await wrapper.findAll('button').find(b => b.text() === 'admin.tlsFingerprintProfiles.createProfile')!.trigger('click')
    for (const field of wrapper.findAll('input, textarea')) {
      expect(wrapper.findAll('label').some(label => label.attributes('for') === field.attributes('id'))).toBe(true)
    }
    await wrapper.get('textarea[id$="-pasteYaml"]').setValue('name: Desktop\ncipher_suites: [4865, 4866]\nalpn_protocols: ["h2"]')
    await wrapper.findAll('button').find(b => b.text() === 'admin.tlsFingerprintProfiles.form.parseYaml')!.trigger('click')
    const toggle = wrapper.get('[role="switch"]')
    expect(toggle.attributes('aria-checked')).toBe('false')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-checked')).toBe('true')
    await wrapper.findAll('button').find(b => b.text() === 'common.create')!.trigger('click')
    await flushPromises()
    expect(adminAPI.tlsFingerprintProfiles.create).toHaveBeenCalledWith(expect.objectContaining({
      name: 'Desktop', enable_grease: true, cipher_suites: [4865, 4866], alpn_protocols: ['h2']
    }))
    wrapper.unmount()
  })
})
