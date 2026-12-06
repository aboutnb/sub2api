import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'

import AnnouncementBell from '../AnnouncementBell.vue'
import { useAnnouncementStore } from '@/stores/announcements'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

const announcement = {
  id: 7,
  title: 'Keyboard announcement',
  content: 'Announcement body',
  notify_mode: 'none' as const,
  created_at: '2026-07-24T07:30:00Z',
  updated_at: '2026-07-24T07:30:00Z',
}

describe('AnnouncementBell dialogs', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.spyOn(useAnnouncementStore(), 'fetchAnnouncements').mockResolvedValue()
  })

  afterEach(() => {
    document.body.innerHTML = ''
    document.body.classList.remove('modal-open')
    document.body.style.paddingRight = ''
  })

  it('sorts the timeline newest first and sanitizes full announcement content', async () => {
    const store = useAnnouncementStore()
    store.announcements = [
      { ...announcement, read_at: '2026-07-25' },
      { ...announcement, id: 8, title: 'Latest update', created_at: '2026-08-01', read_at: '2026-08-02', content: 'Safe text <img src="x" onerror="alert(1)"><script>alert(2)</script>' },
    ]
    const wrapper = mount(AnnouncementBell, { attachTo: document.body })
    await wrapper.get('button').trigger('click')
    await nextTick()
    const cards = document.body.querySelectorAll<HTMLButtonElement>('.notice-card')
    expect(cards[0].textContent).toContain('Latest update')
    expect(cards[0].querySelector('img')).toBeNull()
    cards[0].click()
    await nextTick()
    const body = document.body.querySelector('.markdown-body')!
    expect(body.textContent).toContain('Safe text')
    expect(body.querySelector('script')).toBeNull()
    expect(body.querySelector('[onerror]')).toBeNull()
    wrapper.unmount()
  })

  it('keeps details in the same drawer and restores row and trigger focus', async () => {
    const store = useAnnouncementStore()
    store.announcements = [{ ...announcement }]
    vi.spyOn(store, 'markAsRead').mockResolvedValue(true)

    const wrapper = mount(AnnouncementBell, {
      attachTo: document.body,
      global: { stubs: { Icon: true } },
    })
    const opener = wrapper.get<HTMLButtonElement>('button[aria-label="announcements.title"]')
    opener.element.focus()
    await opener.trigger('click')
    await nextTick()

    let dialogs = document.body.querySelectorAll<HTMLElement>('[role="dialog"]')
    expect(dialogs).toHaveLength(1)
    expect(dialogs[0].getAttribute('aria-modal')).toBe('true')
    expect(dialogs[0].getAttribute('aria-labelledby')).toBeTruthy()
    expect(document.body.classList.contains('modal-open')).toBe(true)

    const row = dialogs[0].querySelector<HTMLButtonElement>('button.group')!
    expect(row.tagName).toBe('BUTTON')
    row.focus()
    row.click()
    await nextTick()
    await nextTick()

    dialogs = document.body.querySelectorAll<HTMLElement>('[role="dialog"]')
    expect(dialogs).toHaveLength(1)
    expect(dialogs[0].hasAttribute('inert')).toBe(false)
    expect(document.activeElement?.textContent).toBe(announcement.title)
    expect(dialogs[0].querySelector('.markdown-body')?.textContent).toContain(announcement.content)

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await nextTick()
    await nextTick()
    dialogs = document.body.querySelectorAll<HTMLElement>('[role="dialog"]')
    expect(dialogs[0].querySelector('.markdown-body')).toBeNull()
    expect(dialogs[0].hasAttribute('inert')).toBe(false)
    expect(document.activeElement).toBe(row)
    expect(document.body.classList.contains('modal-open')).toBe(true)

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await nextTick()
    await nextTick()
    expect(document.activeElement).toBe(opener.element)
    expect(document.body.classList.contains('modal-open')).toBe(false)

    wrapper.unmount()
  })
})
