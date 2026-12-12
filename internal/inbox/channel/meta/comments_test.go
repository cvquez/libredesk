package meta

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/abhinavxd/libredesk/internal/attachment"
	"github.com/abhinavxd/libredesk/internal/conversation/models"
	"github.com/zerodha/logf"
)

func entryWith(t *testing.T, changes ...map[string]any) Entry {
	t.Helper()
	raw, _ := json.Marshal(map[string]any{"id": "page1", "changes": changes})
	var e Entry
	if err := json.Unmarshal(raw, &e); err != nil {
		t.Fatal(err)
	}
	return e
}

func TestFacebookFeedComments(t *testing.T) {
	e := entryWith(t,
		map[string]any{"field": "feed", "value": map[string]any{"item": "comment", "verb": "add", "comment_id": "9_1", "post_id": "page1_9", "parent_id": "page1_9",
			"message": "¿Precio?", "from": map[string]string{"id": "u1", "name": "Marta Ruiz"}, "post": map[string]string{"permalink_url": "https://facebook.com/p/9"}}},
		map[string]any{"field": "feed", "value": map[string]any{"item": "comment", "verb": "add", "comment_id": "9_2", "post_id": "page1_9", "parent_id": "9_1",
			"message": "Gracias", "photo": "https://scontent.xx.fbcdn.net/p.jpg", "from": map[string]string{"id": "u1", "name": "Marta Ruiz"}}},
		map[string]any{"field": "feed", "value": map[string]any{"item": "comment", "verb": "edited", "comment_id": "9_1", "post_id": "page1_9", "message": "editado"}},
		map[string]any{"field": "feed", "value": map[string]any{"item": "reaction", "verb": "add", "post_id": "page1_9"}},
		map[string]any{"field": "feed", "value": map[string]any{"item": "post", "verb": "add", "post_id": "page1_10"}},
		map[string]any{"field": "comments", "value": map[string]any{"id": "ig1", "text": "no es de este canal", "media": map[string]string{"id": "m1"}}},
	)
	got := e.Comments(ChannelMessenger)
	if len(got) != 2 {
		t.Fatalf("comments = %+v, want the two new ones", got)
	}
	top, reply := got[0], got[1]
	if top.ID != "9_1" || top.ReplyTo != "9_1" || top.PostID != "page1_9" || top.AuthorID != "u1" || top.AuthorName != "Marta Ruiz" || top.PostURL != "https://facebook.com/p/9" {
		t.Fatalf("top-level comment = %+v", top)
	}
	if reply.ReplyTo != "9_1" || reply.PhotoURL == "" {
		t.Fatalf("a reply goes under the comment it answers: %+v", reply)
	}
	if len(e.Comments(ChannelInstagram)) != 1 {
		t.Fatal("the instagram comment was not read for an instagram inbox")
	}
}

func TestInstagramComments(t *testing.T) {
	e := entryWith(t,
		map[string]any{"field": "comments", "value": map[string]any{"id": "c1", "text": "¿Talla M?", "from": map[string]string{"id": "igu1", "username": "marta"}, "media": map[string]string{"id": "media1"}}},
		map[string]any{"field": "comments", "value": map[string]any{"id": "c2", "parent_id": "c1", "text": "¿?", "from": map[string]string{"id": "igu1", "username": "marta"}, "media": map[string]string{"id": "media1"}}},
		map[string]any{"field": "mentions", "value": map[string]any{"media_id": "x", "comment_id": "y"}},
	)
	got := e.Comments(ChannelInstagram)
	if len(got) != 2 || got[0].AuthorName != "@marta" || got[0].ReplyTo != "c1" || got[1].ReplyTo != "c1" || got[0].PostID != "media1" {
		t.Fatalf("comments = %+v", got)
	}
	if len(e.Comments(ChannelMessenger)) != 0 {
		t.Fatal("instagram comments were read for a messenger inbox")
	}
}

func TestRepliesToComments(t *testing.T) {
	srv, got := fakeGraph(t, nil)
	var linked []string
	newCommentInbox := func(channel string) *Inbox {
		lo := logf.New(logf.Opts{Level: logf.FatalLevel})
		inb, err := New(Opts{ID: 3, Name: "Shop", Channel: channel, Lo: &lo, Client: NewClient(srv.URL),
			Config: Config{PageID: "page1", AccessToken: "tok", AppSecret: "sec", CommentsEnabled: true},
			PrivateReplySent: func(contactID int, ch, recipient string) {
				linked = append(linked, ch+"/"+recipient+"/"+string(rune('0'+contactID)))
			}})
		if err != nil {
			t.Fatal(err)
		}
		return inb
	}
	fb, ig := newCommentInbox(ChannelMessenger), newCommentInbox(ChannelInstagram)
	html := models.OutboundMessage{ContentType: models.ContentTypeHTML, Content: "<p>Son 20 €</p>", MessageReceiverID: 7}

	if err := fb.Send(withTo(html, CommentRecipient("9_1"))); err != nil {
		t.Fatal(err)
	}
	if err := ig.Send(withTo(html, CommentRecipient("c1"))); err != nil {
		t.Fatal(err)
	}
	if err := fb.Send(withTo(html, PrivateReplyRecipient("9_2"))); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 3 {
		t.Fatalf("calls = %+v", *got)
	}
	public, igPublic, private := (*got)[0], (*got)[1], (*got)[2]
	if !strings.HasSuffix(public.path, "/9_1/comments") || public.json["message"] != "Son 20 €" || public.auth != "Bearer tok" {
		t.Fatalf("facebook public reply = %+v", public)
	}
	if !strings.HasSuffix(igPublic.path, "/c1/replies") || igPublic.json["message"] != "Son 20 €" {
		t.Fatalf("instagram public reply = %+v", igPublic)
	}
	recipient, _ := private.json["recipient"].(map[string]any)
	if !strings.HasSuffix(private.path, "/page1/messages") || recipient["comment_id"] != "9_2" || private.json["messaging_type"] != nil {
		t.Fatalf("private reply = %+v", private)
	}
	if len(linked) != 1 || linked[0] != "messenger/u1/7" {
		t.Fatalf("linked = %v, want the author's id in the page's conversations linked to the contact", linked)
	}

	// Comments take one piece of text and no files.
	withFile := withTo(html, CommentRecipient("9_1"))
	withFile.Attachments = attachment.Attachments{{Name: "a.png", ContentType: "image/png", Content: []byte("x")}}
	if err := fb.Send(withFile); !errors.Is(err, ErrCommentAttachment) {
		t.Fatalf("attachment: err = %v", err)
	}
	long := withTo(models.OutboundMessage{Content: strings.Repeat("a", maxInstagramComment+1)}, CommentRecipient("c1"))
	if err := ig.Send(long); err == nil {
		t.Fatal("a reply longer than an instagram comment was sent")
	}
	if len(*got) != 3 {
		t.Fatalf("a rejected reply reached Meta: %+v", *got)
	}
}

func withTo(m models.OutboundMessage, to string) models.OutboundMessage {
	m.To = []string{to}
	return m
}
