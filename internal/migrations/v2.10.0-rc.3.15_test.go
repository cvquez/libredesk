package migrations

import (
	"testing"

	"github.com/abhinavxd/libredesk/internal/testutil"
)

func TestV2_10_0_RC3_15(t *testing.T) {
	db := testutil.NewDB(t, "migration_v2_10_0_rc3_15")
	columns := func() string {
		var cols string
		if err := db.Get(&cols, `SELECT string_agg(column_name || ':' || data_type || ':' || is_nullable || ':' || COALESCE(column_default, ''), ',' ORDER BY column_name)
			FROM information_schema.columns WHERE table_name = 'conversation_auto_resolve'`); err != nil {
			t.Fatal(err)
		}
		return cols
	}
	fresh := columns()

	db.MustExec(`DROP TABLE conversation_auto_resolve`)
	for range 2 {
		tx := db.MustBegin()
		if err := V2_10_0_RC3_15(tx, nil, nil); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	if got := columns(); got != fresh {
		t.Fatalf("upgraded table differs from schema.sql:\n%s\n%s", got, fresh)
	}
	var rows int
	if err := db.Get(&rows, `SELECT COUNT(*) FROM conversation_auto_resolve`); err != nil || rows != 1 {
		t.Fatalf("rows = %d err=%v, want the single settings row", rows, err)
	}
	if _, err := db.Exec(`INSERT INTO conversation_auto_resolve (id) VALUES (false)`); err == nil {
		t.Fatal("a second settings row was accepted")
	}
}
