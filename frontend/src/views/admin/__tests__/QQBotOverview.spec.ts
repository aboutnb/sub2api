import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { describe, expect, it, vi, beforeEach } from 'vitest'
import zh from '@/i18n/locales/zh'
import en from '@/i18n/locales/en'
import QQBotOverviewView from '../QQBotOverviewView.vue'

const api = vi.hoisted(() => ({ config: vi.fn(), overview: vi.fn(), runtime: vi.fn() }))
vi.mock('@/api/qqbot', () => ({ qqbotAPI: api }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/admin/qqbot/QQCommunityNav.vue', () => ({ default: { template: '<nav />' } }))
vi.mock('@/components/admin/qqbot/QQMemberPicker.vue', () => ({ default: { template: '<div />' } }))
function render(locale = 'zh') {
  return mount(QQBotOverviewView, { global: {
    plugins: [createI18n({ legacy: false, locale, messages: { zh, en } })],
    stubs: { RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' } },
  } })
}
beforeEach(() => {
  vi.resetAllMocks()
  api.config.mockResolvedValue({ app_id: 'test', enabled: true, allowed_groups: ['one'], total_daily_chat_limit: 100, total_daily_image_limit: 10 })
  api.runtime.mockResolvedValue({ groups: [], jobs: [], bindings: 3 })
  api.overview.mockResolvedValue({ day: '2026-12-01', checks: [{ code: 'ok', ok: true, message: 'Ready' }, { code: 'bad', ok: false, message: 'Needs configuration' }], chat_remaining: 100, image_remaining: 10, failed: 0, pending_rewards: 0, reward_amount: 0, queued: 0, running: 0, chat_used: 0, image_used: 0 })
})
describe('QQ operations overview', () => {
  it.each(['zh', 'en'])('provides direct task-based navigation without untranslated labels in %s', async locale => {
    const wrapper = render(locale)
    await flushPromises()
    expect(wrapper.findAll('[data-testid^="qq-area-"]')).toHaveLength(6)
    for (const path of ['/admin/qqbot/config?tab=notifications', '/admin/qqbot/groups?tab=moderation', '/admin/qqbot/activities?tab=lottery', '/admin/qqbot/bindings?tab=transfer']) {
      expect(wrapper.find(`a[href="${path}"]`).exists()).toBe(true)
    }
    expect(wrapper.text()).not.toMatch(/qqbot\./)
    expect(wrapper.text().indexOf('Needs configuration')).toBeLessThan(wrapper.text().indexOf('Ready'))
    wrapper.unmount()
  })
  it('keeps actionable totals when runtime diagnostics are unavailable', async () => {
    api.runtime.mockRejectedValueOnce(new Error('offline'))
    const wrapper = render()
    await flushPromises()
    for (const path of ['records?tab=tasks&status=today_failed', 'records?tab=tasks&status=active_queue', 'activities?tab=rewards&status=pending']) {
      expect(wrapper.find(`a[href="/admin/qqbot/${path}"]`).exists()).toBe(true)
    }
    wrapper.unmount()
  })
  it('shows initial failure and allows an explicit retry instead of displaying healthy metrics', async () => {
    api.overview.mockRejectedValueOnce(new Error('offline'))
    const wrapper = render()
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toBe('offline')
    expect(wrapper.find('[data-testid="qq-overview-status"]').exists()).toBe(false)
    await wrapper.get('button[aria-label="刷新"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="qq-overview-status"]').text()).toContain('test')
    wrapper.unmount()
  })
})
