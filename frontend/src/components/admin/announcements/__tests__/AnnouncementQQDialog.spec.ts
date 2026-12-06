import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import zh from '@/i18n/locales/zh'
import AnnouncementQQDialog from '../AnnouncementQQDialog.vue'
import QQBotAnnouncement from '../../qqbot/QQBotAnnouncement.vue'

const api = vi.hoisted(() => ({ config: vi.fn(), groupInfo: vi.fn(), sendAnnouncement: vi.fn() }))
vi.mock('@/api/qqbot', () => ({ qqbotAPI: api }))
let wrapper: VueWrapper | undefined
afterEach(() => { wrapper?.unmount(); vi.resetAllMocks() })

function open() {
  api.config.mockResolvedValue({ enabled: true, app_id: 'app', sandbox: false, allowed_groups: ['group'], group_policies: [] })
  wrapper = mount(AnnouncementQQDialog, {
    props: { draft: 'Test notice' },
    global: {
      plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh } })],
      stubs: { BaseDialog: { template: '<div><slot /></div>' }, RouterLink: true }
    }
  })
  return wrapper
}

describe('announcement recipient identity', () => {
  it('loads saved group names without selecting or sending to any recipient', async () => {
    api.groupInfo.mockResolvedValue({ app_id: 'app', sandbox: false, group_id: 'group', status: 'available', name: 'Test group' })
    const view = open()
    await flushPromises()
    expect(api.groupInfo).toHaveBeenCalledWith('app', 'group', expect.any(AbortSignal))
    expect(view.getComponent(QQBotAnnouncement).props('names')).toEqual({ group: 'Test group' })
    expect(view.text()).toContain('Test group')
    expect(view.get('input[type="checkbox"]').element).toHaveProperty('checked', false)
    expect(view.get('[data-testid="qq-announcement-send"]').attributes('disabled')).toBeDefined()
    expect(api.sendAnnouncement).not.toHaveBeenCalled()
  })

  it('retains the OpenID fallback when display metadata is unavailable', async () => {
    api.groupInfo.mockRejectedValue(new Error('unavailable'))
    const view = open()
    await flushPromises()
    expect(view.getComponent(QQBotAnnouncement).props('names')).toEqual({})
    expect(view.text()).toContain('group')
    expect(view.get('[data-testid="qq-announcement-send"]').attributes('disabled')).toBeDefined()
    expect(api.sendAnnouncement).not.toHaveBeenCalled()
  })
})
