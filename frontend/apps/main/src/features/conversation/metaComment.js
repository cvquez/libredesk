// Conversations that come from comments on a Facebook or Instagram post carry the post in
// meta.meta_comment. Replies there go under the comment, or privately to its author.
export const META_CHANNELS = ['messenger', 'instagram']

// The JS limits mirror the backend: a public reply is one comment, a private one a message.
export const META_COMMENT_MAX = { messenger: 8000, instagram: 2200 }
export const META_PRIVATE_REPLY_MAX = { messenger: 2000, instagram: 1000 }

const parseMeta = (meta) => {
  if (!meta) return {}
  if (typeof meta === 'string') {
    try {
      return JSON.parse(meta) || {}
    } catch {
      return {}
    }
  }
  return meta
}

// metaCommentPost returns the post a conversation is about, or null when it is not about comments.
export const metaCommentPost = (conversation) => {
  if (!conversation || !META_CHANNELS.includes(conversation.inbox_channel)) return null
  const post = parseMeta(conversation.meta).meta_comment
  if (!post || typeof post !== 'object') return null
  return { id: post.post_id || '', url: safeURL(post.post_url), text: post.post_text || '' }
}

// Only links to the web are shown; anything else in the field is dropped.
const safeURL = (value) => {
  if (!value) return ''
  try {
    const u = new URL(value)
    return u.protocol === 'https:' || u.protocol === 'http:' ? u.href : ''
  } catch {
    return ''
  }
}

// metaCommentReplyProblem names why a reply cannot be sent as a comment or a private reply.
export const metaCommentReplyProblem = ({ channel, privately, text, attachments }) => {
  if (attachments > 0) return 'textOnly'
  const trimmed = (text || '').trim()
  if (!trimmed) return 'empty'
  const max = (privately ? META_PRIVATE_REPLY_MAX : META_COMMENT_MAX)[channel]
  if (max && [...trimmed].length > max) return 'tooLong'
  return ''
}

export const isPrivateCommentReply = (message) =>
  parseMeta(message?.meta).meta_private_reply === true
