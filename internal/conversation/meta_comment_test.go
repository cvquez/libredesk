package conversation

import (
	"encoding/json"
	"testing"

	metachannel "github.com/abhinavxd/libredesk/internal/inbox/channel/meta"
)

func TestMetaCommentRecipient(t *testing.T) {
	for _, tc := range []struct {
		meta string
		want string
	}{
		{`{}`, metachannel.CommentRecipient("c1")},
		{``, metachannel.CommentRecipient("c1")},
		{`{"meta_private_reply":false}`, metachannel.CommentRecipient("c1")},
		{`{"meta_private_reply":true}`, metachannel.PrivateReplyRecipient("c2")},
		{`not json`, metachannel.CommentRecipient("c1")},
	} {
		if got := metaCommentRecipient("c2", "c1", json.RawMessage(tc.meta)); got != tc.want {
			t.Errorf("meta %q: recipient %q, want %q", tc.meta, got, tc.want)
		}
	}
}
