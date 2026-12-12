import { describe, expect, it } from 'vitest'
import {
  replyWindowLength,
  replyWindowState,
  formatDuration,
  formatWindowLength
} from './replyWindow.js'

const HOUR = 3600 * 1000
const now = Date.parse('2026-12-12T12:00:00Z')
const conv = (channel, inboundHoursAgo, meta = {}) => ({
  inbox_channel: channel,
  meta,
  contact_last_inbound_at:
    inboundHoursAgo == null ? null : new Date(now - inboundHoursAgo * HOUR).toISOString()
})

describe('replyWindowLength', () => {
  it('knows the window of each channel', () => {
    expect(replyWindowLength(conv('whatsapp'), {})).toBe(24 * HOUR)
    expect(replyWindowLength(conv('messenger'), { config: {} })).toBe(24 * HOUR)
    expect(replyWindowLength(conv('instagram'), { config: { human_agent_tag: true } })).toBe(
      7 * 24 * HOUR
    )
    expect(replyWindowLength(conv('email'), {})).toBe(0)
    expect(replyWindowLength(conv('livechat'), {})).toBe(0)
    expect(replyWindowLength(conv('telegram'), {})).toBe(0)
  })

  it('has none for public replies to comments', () => {
    const c = conv('messenger', 1, { meta_comment: { post_id: 'p1' } })
    expect(replyWindowLength(c, { config: {} })).toBe(0)
  })
})

describe('replyWindowState', () => {
  it('counts the time left from the customer last message', () => {
    const s = replyWindowState(conv('whatsapp', 5.5), {}, now)
    expect(s.level).toBe('open')
    expect(s.remainingMs).toBe(18.5 * HOUR)
    expect(s.closesAt).toBe(now + 18.5 * HOUR)
  })

  it('warns when it is about to close', () => {
    expect(replyWindowState(conv('whatsapp', 22.5), {}, now).level).toBe('closing')
  })

  it('is closed after the window, or without a customer message', () => {
    expect(replyWindowState(conv('messenger', 25), { config: {} }, now).level).toBe('closed')
    expect(replyWindowState(conv('whatsapp', null), {}, now)).toMatchObject({
      level: 'closed',
      remainingMs: 0
    })
  })

  it('uses 7 days with the human agent tag', () => {
    const s = replyWindowState(conv('messenger', 30), { config: { human_agent_tag: true } }, now)
    expect(s.level).toBe('open')
    expect(s.remainingMs).toBe((7 * 24 - 30) * HOUR)
  })

  it('is null for channels without a window', () => {
    expect(replyWindowState(conv('email', 1), {}, now)).toBeNull()
  })
})

describe('formatDuration', () => {
  it('rounds down to what a person reads', () => {
    expect(formatDuration(30 * 1000)).toBe('< 1 min')
    expect(formatDuration(12 * 60 * 1000 + 59 * 1000)).toBe('12 min')
    expect(formatDuration(18 * HOUR + 5 * 60 * 1000)).toBe('18 h 5 min')
    expect(formatDuration(3 * HOUR)).toBe('3 h')
    expect(formatDuration(6 * 24 * HOUR + 23.9 * HOUR)).toBe('6 d 23 h')
    expect(formatDuration(2 * 24 * HOUR)).toBe('2 d')
  })

  it('names the window', () => {
    expect(formatWindowLength(24 * HOUR)).toBe('24 h')
    expect(formatWindowLength(7 * 24 * HOUR)).toBe('7 d')
  })
})
