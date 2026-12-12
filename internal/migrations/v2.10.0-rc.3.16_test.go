package migrations

import (
	"testing"

	"github.com/abhinavxd/libredesk/internal/testutil"
)

func TestV2_10_0_RC3_16(t *testing.T) {
	db := testutil.NewDB(t, "migration_v2_10_0_rc3_16")
	constraint := func() string {
		var def string
		if err := db.Get(&def, `SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conname = 'constraint_inbox_ai_fallbacks_on_after_minutes'`); err != nil {
			t.Fatal(err)
		}
		return def
	}
	fresh := constraint()

	// The schema before: at least one minute.
	db.MustExec(`ALTER TABLE inbox_ai_fallbacks DROP CONSTRAINT constraint_inbox_ai_fallbacks_on_after_minutes;
		ALTER TABLE inbox_ai_fallbacks ADD CONSTRAINT constraint_inbox_ai_fallbacks_on_after_minutes CHECK (after_minutes BETWEEN 1 AND 1440)`)

	// A Messenger conversation with two customer messages, one about comments and a WhatsApp one.
	var contactID int
	db.QueryRowx(`INSERT INTO users (type, first_name, last_name) VALUES ('contact', 'Ana', '') RETURNING id`).Scan(&contactID)
	inbox := func(channel string) int {
		var id int
		if err := db.Get(&id, `INSERT INTO inboxes (channel, name, config, "from") VALUES ($1::channels, $2, '{}', '') RETURNING id`, channel, channel); err != nil {
			t.Fatal(err)
		}
		return id
	}
	conv := func(inboxID int, meta string) int {
		var id int
		if err := db.Get(&id, `INSERT INTO conversations (contact_id, inbox_id, status_id, meta)
			VALUES ($1, $2, (SELECT id FROM conversation_statuses WHERE name = 'Open'), $3) RETURNING id`, contactID, inboxID, meta); err != nil {
			t.Fatal(err)
		}
		return id
	}
	message := func(convID int, typ, at string) {
		db.MustExec(`INSERT INTO conversation_messages (conversation_id, sender_id, sender_type, type, status, content, content_type, created_at)
			VALUES ($1, $2, 'contact', $3, 'received', 'x', 'text', $4)`, convID, contactID, typ, at)
	}
	messenger := inbox("messenger")
	dm, comments, wa := conv(messenger, `{}`), conv(messenger, `{"meta_comment":{"post_id":"p1"}}`), conv(inbox("whatsapp"), `{}`)
	message(dm, "incoming", "2026-12-01T10:00:00Z")
	message(dm, "incoming", "2026-12-02T10:00:00Z")
	message(dm, "outgoing", "2026-12-03T10:00:00Z")
	message(comments, "incoming", "2026-12-02T10:00:00Z")
	message(wa, "incoming", "2026-12-02T10:00:00Z")

	for range 2 {
		tx := db.MustBegin()
		if err := V2_10_0_RC3_16(tx, nil, nil); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	if got := constraint(); got != fresh {
		t.Fatalf("upgraded constraint %q differs from schema.sql %q", got, fresh)
	}
	lastInbound := func(id int) string {
		var at *string
		if err := db.Get(&at, `SELECT to_char(last_inbound_at AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI') FROM conversations WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
		if at == nil {
			return ""
		}
		return *at
	}
	if got := lastInbound(dm); got != "2026-12-02 10:00" {
		t.Fatalf("messenger conversation: last inbound %q, want the customer's last message", got)
	}
	if got := lastInbound(comments); got != "" {
		t.Fatalf("conversation about comments got a reply window: %q", got)
	}
	if got := lastInbound(wa); got != "" {
		t.Fatalf("whatsapp conversation was touched: %q", got)
	}
}
