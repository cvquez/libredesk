package main

import (
	"encoding/json"
	"testing"
	"time"

	cmodels "github.com/abhinavxd/libredesk/internal/conversation/models"
	metaChannel "github.com/abhinavxd/libredesk/internal/inbox/channel/meta"
	"github.com/jmoiron/sqlx"
)

// storeMetaMessagesWithMeta stores incoming messages with their meta, which the reply side reads.
func storeMetaMessagesWithMeta(t *testing.T, db *sqlx.DB) {
	t.Helper()
	store := storeMetaMessage
	storeMetaMessage = func(app *App, msg cmodels.Message, _ bool) error {
		meta := msg.Meta
		if len(meta) == 0 {
			meta = json.RawMessage(`{}`)
		}
		_, err := db.Exec(`INSERT INTO conversation_messages (conversation_id, sender_id, sender_type, type, status, content, text_content, content_type, source_id, meta)
			VALUES ($1, $2, 'contact', 'incoming', 'received', $3, $3, 'text', $4, $5)`, msg.ConversationID, msg.SenderID, msg.Content, msg.SourceID, meta)
		return err
	}
	t.Cleanup(func() { storeMetaMessage = store })
}

func feedComment(pageID, commentID, parentID, postID, from, name, text string) []byte {
	value := map[string]any{"item": "comment", "verb": "add", "comment_id": commentID, "parent_id": parentID, "post_id": postID,
		"message": text, "from": map[string]string{"id": from, "name": name}}
	b, _ := json.Marshal(map[string]any{"object": "page", "entry": []any{map[string]any{"id": pageID, "time": 1700000000,
		"changes": []any{map[string]any{"field": "feed", "value": value}}}}})
	return b
}

func igComment(accountID, id, parentID, mediaID, from, username, text string) []byte {
	value := map[string]any{"id": id, "text": text, "from": map[string]string{"id": from, "username": username}, "media": map[string]string{"id": mediaID}}
	if parentID != "" {
		value["parent_id"] = parentID
	}
	b, _ := json.Marshal(map[string]any{"object": "instagram", "entry": []any{map[string]any{"id": accountID, "time": 1700000000,
		"changes": []any{map[string]any{"field": "comments", "value": value}}}}})
	return b
}

type commentRow struct {
	ConversationID int             `db:"conversation_id"`
	Subject        *string         `db:"subject"`
	ConvMeta       json.RawMessage `db:"conv_meta"`
	Content        string          `db:"content"`
	MsgMeta        json.RawMessage `db:"msg_meta"`
	Identity       string          `db:"identifier"`
	FirstName      string          `db:"first_name"`
}

func TestMetaFacebookComments(t *testing.T) {
	app, db := newMetaTestApp(t)
	storeMetaMessagesWithMeta(t, db)
	inb := createMetaInbox(t, app, metaChannel.ChannelMessenger, metaChannel.Config{PageID: "111", AccessToken: "tok", AppSecret: "sec", CommentsEnabled: true})
	off := createMetaInbox(t, app, metaChannel.ChannelMessenger, metaChannel.Config{PageID: "222", AccessToken: "tok", AppSecret: "sec"})
	handle := handleMetaWebhookEvent(metaChannel.ChannelMessenger)
	post := func(body []byte) {
		t.Helper()
		r := metaRequest(app, "POST", inb.ID, body, "sec")
		_ = handle(r)
		if code := r.RequestCtx.Response.StatusCode(); code != 200 {
			t.Fatalf("HTTP %d", code)
		}
	}
	rows := func(inboxID int) []commentRow {
		t.Helper()
		var out []commentRow
		if err := db.Select(&out, `SELECT c.id AS conversation_id, c.subject, c.meta AS conv_meta, m.content, m.meta AS msg_meta, ci.identifier, u.first_name
			FROM conversation_messages m JOIN conversations c ON c.id = m.conversation_id JOIN users u ON u.id = m.sender_id
			JOIN contact_channel_identities ci ON ci.contact_id = u.id AND ci.channel = 'messenger' AND ci.identifier LIKE 'comment:%'
			WHERE c.inbox_id = $1 AND m.type = 'incoming' ORDER BY m.id`, inboxID); err != nil {
			t.Fatal(err)
		}
		return out
	}

	post(feedComment("111", "9_1", "111_9", "111_9", "u1", "Marta Ruiz", "¿Precio?"))
	post(feedComment("111", "9_1", "111_9", "111_9", "u1", "Marta Ruiz", "¿Precio?")) // redelivery
	got := rows(inb.ID)
	if len(got) != 1 {
		t.Fatalf("%d messages after a redelivery", len(got))
	}
	c := got[0]
	if c.Identity != "comment:u1" || c.FirstName != "Marta" || c.Content != "¿Precio?" {
		t.Fatalf("comment stored as %+v", c)
	}
	if !isMetaCommentConversation(c.ConvMeta) {
		t.Fatalf("conversation meta = %s", c.ConvMeta)
	}
	var msgMeta map[string]string
	_ = json.Unmarshal(c.MsgMeta, &msgMeta)
	if msgMeta["meta_comment_id"] != "9_1" || msgMeta["meta_reply_to"] != "9_1" {
		t.Fatalf("message meta = %s", c.MsgMeta)
	}

	// A reply on the same post joins its conversation; a comment on another post opens a new one.
	post(feedComment("111", "9_2", "9_1", "111_9", "u1", "Marta Ruiz", "¿Y el envío?"))
	post(feedComment("111", "10_1", "111_10", "111_10", "u1", "Marta Ruiz", "Otra publicación"))
	got = rows(inb.ID)
	if len(got) != 3 || got[1].ConversationID != got[0].ConversationID || got[2].ConversationID == got[0].ConversationID {
		t.Fatalf("conversations = %d %d %d", got[0].ConversationID, got[1].ConversationID, got[2].ConversationID)
	}

	// The reply goes under the comment the customer answered.
	commentID, replyTo, ok, err := app.conversation.CommentReplyTarget(got[0].ConversationID)
	if err != nil || !ok || commentID != "9_2" || replyTo != "9_1" {
		t.Fatalf("reply target = %q %q %v %v", commentID, replyTo, ok, err)
	}

	// The page's own comments and pages with comments turned off are not stored.
	post(feedComment("111", "9_3", "9_1", "111_9", "111", "Shop", "Son 20 €"))
	post(feedComment("222", "20_1", "222_20", "222_20", "u2", "Luis", "Hola"))
	if n := len(rows(inb.ID)); n != 3 {
		t.Fatalf("the page's own comment was stored: %d", n)
	}
	if n := len(rows(off.ID)); n != 0 {
		t.Fatalf("a comment was stored for a page with comments off: %d", n)
	}

	// After a private reply the author's id in the page's conversations belongs to the same contact;
	// their message opens its own conversation instead of landing among the comments.
	var contactID int
	if err := db.Get(&contactID, `SELECT contact_id FROM contact_channel_identities WHERE channel = 'messenger' AND identifier = 'comment:u1'`); err != nil {
		t.Fatal(err)
	}
	if _, err := app.user.LinkChannelIdentity(contactID, metaChannel.ChannelMessenger, "psid-u1"); err != nil {
		t.Fatal(err)
	}
	post(metaMessage("page", "111", "psid-u1", "m.dm1", "Te escribo por privado"))
	var dm struct {
		SenderID int             `db:"sender_id"`
		Meta     json.RawMessage `db:"meta"`
	}
	if err := db.Get(&dm, `SELECT m.sender_id, c.meta FROM conversation_messages m JOIN conversations c ON c.id = m.conversation_id WHERE m.source_id = 'messenger:m.dm1'`); err != nil {
		t.Fatal(err)
	}
	if dm.SenderID != contactID || isMetaCommentConversation(dm.Meta) {
		t.Fatalf("private message: sender %d (want %d), conversation meta %s", dm.SenderID, contactID, dm.Meta)
	}

	// The private message opens the reply window; comments do not.
	var windows []struct {
		Comment bool `db:"comment"`
		Set     bool `db:"set"`
	}
	if err := db.Select(&windows, `SELECT meta ? 'meta_comment' AS comment, last_inbound_at IS NOT NULL AS set FROM conversations WHERE inbox_id = $1`, inb.ID); err != nil {
		t.Fatal(err)
	}
	for _, w := range windows {
		if w.Set == w.Comment {
			t.Fatalf("reply windows = %+v, want one on the private conversation only", windows)
		}
	}
	identity, err := app.user.GetChannelIdentityWithoutPrefix(contactID, metaChannel.ChannelMessenger, metaChannel.CommentIdentityPrefix)
	if err != nil || identity != "psid-u1" {
		t.Fatalf("messages to the contact go to %q (%v), want the page-scoped id", identity, err)
	}
}

func TestMetaInstagramComments(t *testing.T) {
	app, db := newMetaTestApp(t)
	storeMetaMessagesWithMeta(t, db)
	inb := createMetaInbox(t, app, metaChannel.ChannelInstagram, metaChannel.Config{PageID: "111", InstagramID: "ig-1", AccessToken: "tok", AppSecret: "sec", CommentsEnabled: true})
	handle := handleMetaWebhookEvent(metaChannel.ChannelInstagram)
	for _, body := range [][]byte{
		igComment("ig-1", "c1", "", "media1", "igu1", "marta", "¿Talla M?"),
		igComment("ig-1", "c2", "c1", "media1", "igu1", "marta", "¿Hay en azul?"),
		igComment("ig-1", "c3", "c1", "media1", "ig-1", "shop", "Sí"),
	} {
		r := metaRequest(app, "POST", inb.ID, body, "sec")
		_ = handle(r)
		if code := r.RequestCtx.Response.StatusCode(); code != 200 {
			t.Fatalf("HTTP %d", code)
		}
	}
	var convs []int
	if err := db.Select(&convs, `SELECT m.conversation_id FROM conversation_messages m JOIN conversations c ON c.id = m.conversation_id WHERE c.inbox_id = $1 AND m.type = 'incoming' ORDER BY m.id`, inb.ID); err != nil {
		t.Fatal(err)
	}
	if len(convs) != 2 || convs[0] != convs[1] {
		t.Fatalf("conversations = %v, want both comments of the customer in one", convs)
	}
	var name string
	if err := db.Get(&name, `SELECT u.first_name FROM users u JOIN contact_channel_identities ci ON ci.contact_id = u.id WHERE ci.channel = 'instagram' AND ci.identifier = 'comment:igu1'`); err != nil {
		t.Fatal(err)
	}
	if name != "@marta" {
		t.Fatalf("contact name %q", name)
	}
	commentID, replyTo, ok, err := app.conversation.CommentReplyTarget(convs[0])
	if err != nil || !ok || commentID != "c2" || replyTo != "c1" {
		t.Fatalf("reply target = %q %q %v %v", commentID, replyTo, ok, err)
	}
}

func TestMetaEventTime(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	if got := metaEventTime(now.Add(-time.Hour).UnixMilli(), now); !got.Equal(now.Add(-time.Hour)) {
		t.Fatalf("past event: %v", got)
	}
	if got := metaEventTime(now.Add(time.Hour).UnixMilli(), now); !got.Equal(now) {
		t.Fatalf("an event in the future must not stretch the window: %v", got)
	}
	if got := metaEventTime(0, now); !got.Equal(now) {
		t.Fatalf("no timestamp: %v", got)
	}
}
