import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import zh from '@/i18n/locales/zh'
import en from '@/i18n/locales/en'
import QQPushTracking from '../QQPushTracking.vue'

describe('push observations', () => {
  it.each(['zh', 'en'])('separates subscription and unknown timestamp from granted permission (%s)', locale => {
    const wrapper = mount(QQPushTracking, { props: { states: [
      { group_id: 'group', event_type: 'SUBSCRIBE_MESSAGE_STATUS', occurred_at: '2026-12-01T00:00:00Z', received_at: '2026-12-01T00:00:00Z' },
      { group_id: 'unknown', event_type: 'GROUP_MSG_RECEIVE', occurred_at: null, received_at: '2026-12-01T00:00:00Z' },
    ] }, global: { plugins: [createI18n({ legacy: false, locale, messages: { zh, en } })] } })
    expect(wrapper.text()).toContain(locale === 'zh' ? '收到订阅状态事件' : 'Subscription event received')
    expect(wrapper.text()).toContain(locale === 'zh' ? '状态待确认' : 'verify status')
    expect(wrapper.text()).not.toContain(locale === 'zh' ? '已观察到允许推送' : 'Push allowed event observed')
    expect(wrapper.text()).not.toContain('qqbot.pushTracking.')
    wrapper.unmount()
  })
})
