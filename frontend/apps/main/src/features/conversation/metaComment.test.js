import { describe, expect, it } from 'vitest'
import { metaCommentPost, metaCommentReplyProblem, isPrivateCommentReply } from './metaComment.js'

describe('metaCommentPost', () => {
  it('reads the post of a conversation about comments', () => {
    const conv = {
      inbox_channel: 'instagram',
      meta: {
        meta_comment: {
          post_id: 'm1',
          post_url: 'https://instagram.com/p/x',
          post_text: 'Nueva colección'
        }
      }
    }
    expect(metaCommentPost(conv)).toEqual({
      id: 'm1',
      url: 'https://instagram.com/p/x',
      text: 'Nueva colección'
    })
  })

  it('accepts meta as a JSON string', () => {
    const conv = { inbox_channel: 'messenger', meta: '{"meta_comment":{"post_id":"1_2"}}' }
    expect(metaCommentPost(conv)?.id).toBe('1_2')
  })

  it('is null for private messages and other channels', () => {
    expect(metaCommentPost({ inbox_channel: 'messenger', meta: {} })).toBeNull()
    expect(
      metaCommentPost({ inbox_channel: 'whatsapp', meta: { meta_comment: { post_id: 'x' } } })
    ).toBeNull()
    expect(metaCommentPost({ inbox_channel: 'messenger', meta: 'not json' })).toBeNull()
    expect(metaCommentPost(null)).toBeNull()
  })

  it('drops links that are not to the web', () => {
    const conv = {
      inbox_channel: 'messenger',
      meta: { meta_comment: { post_id: 'p', post_url: 'javascript:alert(1)' } }
    }
    expect(metaCommentPost(conv).url).toBe('')
  })
})

describe('metaCommentReplyProblem', () => {
  it('takes text only', () => {
    expect(metaCommentReplyProblem({ channel: 'messenger', text: 'Hola', attachments: 1 })).toBe(
      'textOnly'
    )
    expect(metaCommentReplyProblem({ channel: 'messenger', text: '  ', attachments: 0 })).toBe(
      'empty'
    )
    expect(metaCommentReplyProblem({ channel: 'messenger', text: 'Hola', attachments: 0 })).toBe('')
  })

  it('applies the limit of a comment or a private reply', () => {
    const text = 'a'.repeat(2001)
    expect(metaCommentReplyProblem({ channel: 'messenger', text, attachments: 0 })).toBe('')
    expect(
      metaCommentReplyProblem({ channel: 'messenger', privately: true, text, attachments: 0 })
    ).toBe('tooLong')
    expect(
      metaCommentReplyProblem({ channel: 'instagram', text: 'a'.repeat(2201), attachments: 0 })
    ).toBe('tooLong')
  })
})

describe('isPrivateCommentReply', () => {
  it('reads the flag on a message', () => {
    expect(isPrivateCommentReply({ meta: { meta_private_reply: true } })).toBe(true)
    expect(isPrivateCommentReply({ meta: {} })).toBe(false)
    expect(isPrivateCommentReply({})).toBe(false)
  })
})
