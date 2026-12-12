package meta

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
)

// WebhookPayload is a Messenger Platform delivery. Meta batches events of several pages or
// accounts in one delivery.
type WebhookPayload struct {
	// Object is "page" for Messenger and "instagram" for Instagram.
	Object string  `json:"object"`
	Entry  []Entry `json:"entry"`
}

// Entry holds the events of one page (Messenger) or Instagram account.
type Entry struct {
	ID        string      `json:"id"`
	Time      int64       `json:"time"`
	Messaging []Messaging `json:"messaging"`
	// Changes carries the page's feed (comments on Facebook posts) and Instagram comments.
	Changes []Change `json:"changes"`
}

// Change is a change to a page's feed or an Instagram account's media.
type Change struct {
	Field string          `json:"field"`
	Value json.RawMessage `json:"value"`
}

// feedValue is a change to a Facebook page's feed.
type feedValue struct {
	Item      string `json:"item"`
	Verb      string `json:"verb"`
	CommentID string `json:"comment_id"`
	ParentID  string `json:"parent_id"`
	PostID    string `json:"post_id"`
	Message   string `json:"message"`
	Photo     string `json:"photo"`
	Video     string `json:"video"`
	From      struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"from"`
	Post struct {
		PermalinkURL string `json:"permalink_url"`
	} `json:"post"`
}

// instagramCommentValue is a new comment on an Instagram account's media.
type instagramCommentValue struct {
	ID       string `json:"id"`
	ParentID string `json:"parent_id"`
	Text     string `json:"text"`
	From     struct {
		ID       string `json:"id"`
		Username string `json:"username"`
	} `json:"from"`
	Media struct {
		ID string `json:"id"`
	} `json:"media"`
}

// Comment is a new comment someone left on a post of the page or the Instagram account.
type Comment struct {
	ID string
	// PostID is the post (Facebook) or media (Instagram) commented on.
	PostID string
	// ReplyTo is the comment a public reply goes under: the comment itself, or the comment it
	// answers when it is already a reply, since replies are only one level deep.
	ReplyTo    string
	Text       string
	AuthorID   string
	AuthorName string
	// PhotoURL is a picture attached to a Facebook comment.
	PhotoURL string
	// PostURL is the post's link when the event carries it.
	PostURL string
}

// Comments returns the new comments an entry carries for the channel: the page's feed for
// Messenger inboxes, the comments field for Instagram. Edits, deletions, reactions and posts
// are left out.
func (e Entry) Comments(channel string) []Comment {
	var out []Comment
	for _, ch := range e.Changes {
		switch {
		case channel == ChannelMessenger && ch.Field == "feed":
			var v feedValue
			if json.Unmarshal(ch.Value, &v) != nil || v.Item != "comment" || v.Verb != "add" || v.CommentID == "" || v.PostID == "" {
				continue
			}
			c := Comment{ID: v.CommentID, PostID: v.PostID, ReplyTo: v.CommentID, Text: v.Message,
				AuthorID: v.From.ID, AuthorName: v.From.Name, PhotoURL: v.Photo, PostURL: v.Post.PermalinkURL}
			// A top-level comment's parent is the post; a reply's parent is the comment it answers.
			if v.ParentID != "" && v.ParentID != v.PostID {
				c.ReplyTo = v.ParentID
			}
			out = append(out, c)
		case channel == ChannelInstagram && ch.Field == "comments":
			var v instagramCommentValue
			if json.Unmarshal(ch.Value, &v) != nil || v.ID == "" || v.Media.ID == "" {
				continue
			}
			c := Comment{ID: v.ID, PostID: v.Media.ID, ReplyTo: v.ID, Text: v.Text, AuthorID: v.From.ID}
			if v.From.Username != "" {
				c.AuthorName = "@" + v.From.Username
			}
			if v.ParentID != "" {
				c.ReplyTo = v.ParentID
			}
			out = append(out, c)
		}
	}
	return out
}

// Messaging is one event between a person and the page.
type Messaging struct {
	Sender    Party     `json:"sender"`
	Recipient Party     `json:"recipient"`
	Timestamp int64     `json:"timestamp"`
	Message   *Message  `json:"message"`
	Postback  *Postback `json:"postback"`
}

type Party struct {
	ID string `json:"id"`
}

// Message is a message sent to, or from (echo), the page.
type Message struct {
	MID           string       `json:"mid"`
	Text          string       `json:"text"`
	IsEcho        bool         `json:"is_echo"`
	IsDeleted     bool         `json:"is_deleted"`
	IsUnsupported bool         `json:"is_unsupported"`
	Attachments   []Attachment `json:"attachments"`
	QuickReply    *struct {
		Payload string `json:"payload"`
	} `json:"quick_reply"`
}

// Attachment is a file, location or shared content in a message.
type Attachment struct {
	Type    string `json:"type"`
	Payload struct {
		URL         string `json:"url"`
		Title       string `json:"title"`
		Coordinates *struct {
			Lat  float64 `json:"lat"`
			Long float64 `json:"long"`
		} `json:"coordinates"`
	} `json:"payload"`
}

// Postback is a tap on a button the page sent.
type Postback struct {
	MID     string `json:"mid"`
	Title   string `json:"title"`
	Payload string `json:"payload"`
}

// ChannelForObject maps a delivery's object to its channel.
func ChannelForObject(object string) string {
	switch object {
	case "page":
		return ChannelMessenger
	case "instagram":
		return ChannelInstagram
	}
	return ""
}

// VerifySignature checks the X-Hub-Signature-256 header against the app secret.
func VerifySignature(body []byte, header, appSecret string) bool {
	if appSecret == "" || !strings.HasPrefix(header, "sha256=") {
		return false
	}
	got, err := hex.DecodeString(strings.TrimPrefix(header, "sha256="))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}
