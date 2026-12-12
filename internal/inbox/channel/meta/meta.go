// Package meta implements Facebook Messenger and Instagram Direct inboxes, both served by
// Meta's Messenger Platform: events arrive on a signed webhook and replies go through the
// Send API with the page's access token.
package meta

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/abhinavxd/libredesk/internal/conversation/models"
	"github.com/abhinavxd/libredesk/internal/stringutil"
	"github.com/zerodha/logf"
)

const (
	ChannelMessenger = "messenger"
	ChannelInstagram = "instagram"

	sendTimeout = 2 * time.Minute
	// Text limits of the Send API: 2000 characters on Messenger, 1000 bytes on Instagram.
	maxMessengerText = 2000
	maxInstagramText = 1000
	// Comment limits: 8000 characters on Facebook, 2200 on Instagram.
	maxFacebookComment  = 8000
	maxInstagramComment = 2200

	// CommentIdentityPrefix marks the id of someone who commented on a post. It is kept apart
	// from the id their private messages come from, which Meta may give differently.
	CommentIdentityPrefix = "comment:"

	// Recipients of the replies in a conversation about comments, in OutboundMessage.To[0].
	commentRecipientPrefix      = "comment:"
	privateReplyRecipientPrefix = "private_reply:"
)

// ErrCommentAttachment is returned when a reply to a comment carries files: comments take text.
var ErrCommentAttachment = errors.New("replies to comments take text only, without attachments")

// CommentRecipient is the recipient of a public reply under a comment.
func CommentRecipient(commentID string) string { return commentRecipientPrefix + commentID }

// PrivateReplyRecipient is the recipient of a private message to a comment's author.
func PrivateReplyRecipient(commentID string) string { return privateReplyRecipientPrefix + commentID }

// Config is the inbox config stored in the DB.
type Config struct {
	// PageID is the Facebook page that receives the messages; for Instagram, the page linked to
	// the Instagram professional account.
	PageID string `json:"page_id"`
	// AccessToken is the page access token.
	AccessToken string `json:"access_token"`
	// AppSecret verifies webhook signatures.
	AppSecret string `json:"app_secret"`
	// VerifyToken answers Meta's webhook verification. It only proves the URL belongs to this
	// inbox, so it is shown to admins rather than masked.
	VerifyToken string `json:"verify_token"`
	// HumanAgentTag sends replies with the HUMAN_AGENT tag, which allows answering up to 7 days
	// after the customer's last message instead of 24 hours. The app needs Meta's approval.
	HumanAgentTag bool `json:"human_agent_tag"`
	// CommentsEnabled turns comments on the page's posts (Messenger inbox) or the Instagram
	// account's media into conversations, answered with public replies or a private message.
	CommentsEnabled bool `json:"comments_enabled"`

	// Filled in when the inbox is saved.
	PageName          string `json:"page_name"`
	InstagramID       string `json:"instagram_id"`
	InstagramUsername string `json:"instagram_username"`
}

// AccountID is the id webhook entries carry for this inbox: the page for Messenger, the
// Instagram account for Instagram.
func (c Config) AccountID(channel string) string {
	if channel == ChannelInstagram {
		return c.InstagramID
	}
	return c.PageID
}

// IsChannel reports whether channel is a Meta channel.
func IsChannel(channel string) bool {
	return channel == ChannelMessenger || channel == ChannelInstagram
}

type Opts struct {
	ID      int
	Name    string
	Channel string
	Config  Config
	Lo      *logf.Logger
	Client  *Client
	// SignedURL returns a public, expiring URL for an uploaded file. Instagram downloads
	// attachments from a URL; it cannot take an upload.
	SignedURL func(uuid string) string
	// AuthStatus is told whether Meta accepted the page token.
	AuthStatus func(inboxID int, ok bool)
	// PrivateReplySent is told the id the author of a comment answered privately has in the
	// page's conversations, so their answer reaches the same contact.
	PrivateReplySent func(contactID int, channel, recipientID string)
}

// Inbox is a Messenger or Instagram inbox.
type Inbox struct {
	id               int
	name             string
	channel          string
	cfg              Config
	lo               *logf.Logger
	client           *Client
	signedURL        func(string) string
	authStatus       func(int, bool)
	privateReplySent func(int, string, string)
}

func New(opts Opts) (*Inbox, error) {
	if !IsChannel(opts.Channel) {
		return nil, fmt.Errorf("unknown meta channel %q", opts.Channel)
	}
	if opts.Config.PageID == "" || opts.Config.AccessToken == "" {
		return nil, errors.New("page id and access token are required")
	}
	if opts.Client == nil {
		opts.Client = NewClient("")
	}
	return &Inbox{
		id:               opts.ID,
		name:             opts.Name,
		channel:          opts.Channel,
		cfg:              opts.Config,
		lo:               opts.Lo,
		client:           opts.Client,
		signedURL:        opts.SignedURL,
		authStatus:       opts.AuthStatus,
		privateReplySent: opts.PrivateReplySent,
	}, nil
}

func (i *Inbox) Identifier() int          { return i.id }
func (i *Inbox) Name() string             { return i.name }
func (i *Inbox) FromAddress() string      { return "" }
func (i *Inbox) FromNameTemplate() string { return "" }
func (i *Inbox) ReplyToAddress() string   { return "" }
func (i *Inbox) Channel() string          { return i.channel }
func (i *Inbox) Close() error             { return nil }

// Receive has nothing to poll: events arrive on the webhook.
func (i *Inbox) Receive(ctx context.Context) error {
	<-ctx.Done()
	return nil
}

// Send delivers an agent's reply; the recipient's page-scoped id comes in To[0]. Errors keep
// Meta's classification so rate limits and outages are retried.
func (i *Inbox) Send(m models.OutboundMessage) error {
	if len(m.To) == 0 || m.To[0] == "" {
		return fmt.Errorf("%s inbox %d: recipient id missing", i.channel, i.id)
	}
	recipient := m.To[0]
	ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
	defer cancel()
	if commentID, ok := strings.CutPrefix(recipient, commentRecipientPrefix); ok {
		return i.replyToComment(ctx, m, commentID)
	}
	if commentID, ok := strings.CutPrefix(recipient, privateReplyRecipientPrefix); ok {
		return i.privateReply(ctx, m, commentID)
	}

	limit := maxMessengerText
	if i.channel == ChannelInstagram {
		limit = maxInstagramText
	}
	for _, chunk := range splitText(strings.TrimSpace(outboundText(m)), limit) {
		if _, err := i.client.SendText(ctx, i.cfg.AccessToken, i.cfg.PageID, recipient, chunk, i.cfg.HumanAgentTag); err != nil {
			return i.sendError("message", err)
		}
	}
	for _, att := range m.Attachments {
		kind := attachmentKind(att.ContentType)
		var err error
		if i.channel == ChannelInstagram {
			if i.signedURL == nil || att.UUID == "" {
				return fmt.Errorf("%s inbox %d: attachment %q has no public URL", i.channel, i.id, att.Name)
			}
			_, err = i.client.SendAttachmentURL(ctx, i.cfg.AccessToken, i.cfg.PageID, recipient, kind, i.signedURL(att.UUID), i.cfg.HumanAgentTag)
		} else {
			_, err = i.client.SendAttachment(ctx, i.cfg.AccessToken, i.cfg.PageID, recipient, kind, att.Name, att.ContentType, att.Content, i.cfg.HumanAgentTag)
		}
		if err != nil {
			return i.sendError(fmt.Sprintf("attachment %q", att.Name), err)
		}
	}
	if i.authStatus != nil {
		i.authStatus(i.id, true)
	}
	return nil
}

// replyToComment publishes the reply under the comment, in one piece: a comment cannot be split.
func (i *Inbox) replyToComment(ctx context.Context, m models.OutboundMessage, commentID string) error {
	text, err := i.commentText(m, maxFacebookComment, maxInstagramComment)
	if err != nil {
		return err
	}
	if _, err := i.client.ReplyToComment(ctx, i.channel, i.cfg.AccessToken, commentID, text); err != nil {
		return i.sendError("reply to comment", err)
	}
	if i.authStatus != nil {
		i.authStatus(i.id, true)
	}
	return nil
}

// privateReply sends the reply as the one private message Meta allows to a comment's author.
func (i *Inbox) privateReply(ctx context.Context, m models.OutboundMessage, commentID string) error {
	text, err := i.commentText(m, maxMessengerText, maxInstagramText)
	if err != nil {
		return err
	}
	recipientID, err := i.client.PrivateReply(ctx, i.cfg.AccessToken, i.cfg.PageID, commentID, text)
	if err != nil {
		return i.sendError("private reply to comment", err)
	}
	if i.authStatus != nil {
		i.authStatus(i.id, true)
	}
	if recipientID != "" && i.privateReplySent != nil {
		i.privateReplySent(m.MessageReceiverID, i.channel, recipientID)
	}
	return nil
}

// commentText is the text of a reply to a comment, which must fit in one message and carry no
// files. The limits are Facebook's and Instagram's.
func (i *Inbox) commentText(m models.OutboundMessage, facebookLimit, instagramLimit int) (string, error) {
	if len(m.Attachments) > 0 {
		return "", fmt.Errorf("%s inbox %d: %w", i.channel, i.id, ErrCommentAttachment)
	}
	text := strings.TrimSpace(outboundText(m))
	limit := facebookLimit
	if i.channel == ChannelInstagram {
		limit = instagramLimit
	}
	if text == "" {
		return "", fmt.Errorf("%s inbox %d: empty reply to a comment", i.channel, i.id)
	}
	if utf8.RuneCountInString(text) > limit {
		return "", fmt.Errorf("%s inbox %d: a reply to a comment can have at most %d characters", i.channel, i.id, limit)
	}
	return text, nil
}

func (i *Inbox) sendError(what string, err error) error {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		if apiErr.IsAuthError() && i.authStatus != nil {
			i.authStatus(i.id, false)
		}
		if apiErr.IsOutsideWindow() {
			return fmt.Errorf("%s inbox %d: the customer's last message is too old to reply on %s (%w)", i.channel, i.id, i.channel, err)
		}
	}
	return fmt.Errorf("%s inbox %d: sending %s: %w", i.channel, i.id, what, err)
}

func outboundText(m models.OutboundMessage) string {
	if m.ContentType == models.ContentTypeHTML && m.Content != "" {
		return stringutil.HTML2TextMarkdownLinks(m.Content)
	}
	if m.TextContent != "" {
		return m.TextContent
	}
	return m.Content
}

// attachmentKind maps a content type to a Send API attachment type.
func attachmentKind(contentType string) string {
	ct := strings.ToLower(contentType)
	switch {
	case strings.HasPrefix(ct, "image/"):
		return "image"
	case strings.HasPrefix(ct, "video/"):
		return "video"
	case strings.HasPrefix(ct, "audio/"):
		return "audio"
	}
	return "file"
}

// splitText cuts text into pieces of at most n bytes, on rune boundaries, preferring line
// breaks and then spaces.
func splitText(s string, n int) []string {
	var out []string
	for len(s) > n {
		cut := n
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
		if i := strings.LastIndex(s[:cut], "\n"); i > n/2 {
			cut = i
		} else if i := strings.LastIndex(s[:cut], " "); i > n/2 {
			cut = i
		}
		if piece := strings.TrimSpace(s[:cut]); piece != "" {
			out = append(out, piece)
		}
		s = strings.TrimSpace(s[cut:])
	}
	if s != "" {
		out = append(out, s)
	}
	return out
}
