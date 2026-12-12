package migrations

import (
	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V2_10_0_RC3_15 adds the setting that resolves inactive conversations on its own.
func V2_10_0_RC3_15(tx *sqlx.Tx, _ stuffbin.FileSystem, _ *koanf.Koanf) error {
	_, err := tx.Exec(`
		CREATE TABLE IF NOT EXISTS conversation_auto_resolve (
			id BOOLEAN PRIMARY KEY DEFAULT true,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			enabled BOOLEAN NOT NULL DEFAULT false,
			after_minutes INT NOT NULL DEFAULT 1440,
			mode TEXT NOT NULL DEFAULT 'waiting_customer',
			only_unassigned BOOLEAN NOT NULL DEFAULT false,
			exclude_tag_ids INT[] NOT NULL DEFAULT '{}',
			unassign BOOLEAN NOT NULL DEFAULT true,
			add_tags BOOLEAN NOT NULL DEFAULT false,
			add_tag_ids INT[] NOT NULL DEFAULT '{}',
			remove_tags BOOLEAN NOT NULL DEFAULT false,
			remove_tag_ids INT[] NOT NULL DEFAULT '{}',
			add_note BOOLEAN NOT NULL DEFAULT false,
			note TEXT NOT NULL DEFAULT '',
			send_csat BOOLEAN NOT NULL DEFAULT false,
			CONSTRAINT constraint_conversation_auto_resolve_single_row CHECK (id),
			CONSTRAINT constraint_conversation_auto_resolve_on_after_minutes CHECK (after_minutes BETWEEN 60 AND 43200),
			CONSTRAINT constraint_conversation_auto_resolve_on_mode CHECK (mode IN ('waiting_customer', 'any_inactive')),
			CONSTRAINT constraint_conversation_auto_resolve_on_note CHECK (length(note) <= 2000)
		);
		INSERT INTO conversation_auto_resolve (id) VALUES (true) ON CONFLICT DO NOTHING;
	`)
	return err
}
