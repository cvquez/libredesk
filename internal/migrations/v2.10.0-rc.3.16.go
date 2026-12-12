package migrations

import (
	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V2_10_0_RC3_16 lets an inbox hand every new conversation to its AI assistant at once (0 minutes),
// and fills in the time of the customer's last message in Messenger and Instagram conversations,
// which the reply box uses to show how long the reply window stays open.
func V2_10_0_RC3_16(tx *sqlx.Tx, _ stuffbin.FileSystem, _ *koanf.Koanf) error {
	_, err := tx.Exec(`
		ALTER TABLE inbox_ai_fallbacks DROP CONSTRAINT IF EXISTS constraint_inbox_ai_fallbacks_on_after_minutes;
		ALTER TABLE inbox_ai_fallbacks ADD CONSTRAINT constraint_inbox_ai_fallbacks_on_after_minutes CHECK (after_minutes BETWEEN 0 AND 1440);

		UPDATE conversations c
		SET last_inbound_at = m.last_at
		FROM (
			SELECT cm.conversation_id, MAX(cm.created_at) AS last_at
			FROM conversation_messages cm
			JOIN conversations cc ON cc.id = cm.conversation_id
			JOIN inboxes i ON i.id = cc.inbox_id AND i.channel IN ('messenger', 'instagram')
			WHERE cm.type = 'incoming' AND cc.last_inbound_at IS NULL AND NOT (cc.meta ? 'meta_comment')
			GROUP BY cm.conversation_id
		) m
		WHERE c.id = m.conversation_id;
	`)
	return err
}
