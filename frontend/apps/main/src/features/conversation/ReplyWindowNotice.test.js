// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick } from 'vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ locale: { value: 'es-ES' } }) }))
import ReplyWindowNotice from './ReplyWindowNotice.vue'

const HOUR = 3600 * 1000
let app
let root
afterEach(() => {
  app?.unmount()
  root?.remove()
})

const mount = async (props) => {
  root = document.createElement('div')
  document.body.append(root)
  app = createApp(ReplyWindowNotice, props)
  app.config.globalProperties.$t = (key, args) => (args ? `${key}:${JSON.stringify(args)}` : key)
  app.mount(root)
  await nextTick()
  return root.querySelector('[data-testid=reply-window]')
}
const inboundAgo = (hours) => new Date(Date.now() - hours * HOUR).toISOString()

describe('ReplyWindowNotice', () => {
  it('shows the time left in a WhatsApp conversation', async () => {
    const el = await mount({
      conversation: { inbox_channel: 'whatsapp', contact_last_inbound_at: inboundAgo(5.5 + 30 / 3600) }
    })
    expect(el.dataset.level).toBe('open')
    expect(el.textContent).toContain('conversation.replyWindow.remaining:{"time":"18 h 29 min"}')
    expect(el.textContent).toContain('conversation.replyWindow.closesAt.whatsapp')
    expect(el.textContent).toContain('"length":"24 h"')
  })

  it('warns when the window is about to close', async () => {
    const el = await mount({
      conversation: {
        inbox_channel: 'messenger',
        meta: {},
        contact_last_inbound_at: inboundAgo(23)
      },
      inbox: { config: {} }
    })
    expect(el.dataset.level).toBe('closing')
    expect(el.className).toContain('text-warning-600')
  })

  it('says when a Meta window is closed, and leaves WhatsApp to its own banner', async () => {
    const meta = await mount({
      conversation: {
        inbox_channel: 'instagram',
        meta: {},
        contact_last_inbound_at: inboundAgo(30)
      },
      inbox: { config: {} }
    })
    expect(meta.dataset.level).toBe('closed')
    expect(meta.textContent).toContain('conversation.replyWindow.closed')
    app.unmount()
    root.remove()
    expect(
      await mount({
        conversation: { inbox_channel: 'whatsapp', contact_last_inbound_at: inboundAgo(30) },
        hideClosed: true
      })
    ).toBeNull()
  })

  it('counts 7 days with the human agent tag, and nothing in channels without a window', async () => {
    const el = await mount({
      conversation: {
        inbox_channel: 'messenger',
        meta: {},
        contact_last_inbound_at: inboundAgo(30)
      },
      inbox: { config: { human_agent_tag: true } }
    })
    expect(el.textContent).toContain('"length":"7 d"')
    app.unmount()
    root.remove()
    expect(
      await mount({
        conversation: { inbox_channel: 'email', contact_last_inbound_at: inboundAgo(1) }
      })
    ).toBeNull()
  })
})
