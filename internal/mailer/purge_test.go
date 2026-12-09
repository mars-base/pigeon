package mailer

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/emersion/go-imap/v2"

	"github.com/mars-base/pigeon/internal/store"
)

func TestChunkUIDs(t *testing.T) {
	tests := []struct {
		name  string
		uids  []imap.UID
		n     int
		want  []int // batch lengths
		order bool
	}{
		{name: "nil", uids: nil, n: 500, want: nil},
		{name: "empty", uids: []imap.UID{}, n: 500, want: nil},
		{name: "shorter than a batch", uids: []imap.UID{1, 2, 3}, n: 500, want: []int{3}, order: true},
		{name: "exact multiple", uids: []imap.UID{1, 2, 3, 4}, n: 2, want: []int{2, 2}, order: true},
		{name: "remainder", uids: []imap.UID{1, 2, 3, 4, 5}, n: 2, want: []int{2, 2, 1}, order: true},
		{name: "batch of one", uids: []imap.UID{7, 8, 9}, n: 1, want: []int{1, 1, 1}, order: true},
		{name: "zero size", uids: []imap.UID{1, 2}, n: 0, want: nil},
		{name: "negative size", uids: []imap.UID{1, 2}, n: -1, want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := chunkUIDs(tc.uids, tc.n)
			if len(got) != len(tc.want) {
				t.Fatalf("chunkUIDs produced %d batches, want %d (%v)", len(got), len(tc.want), got)
			}
			var flat []imap.UID
			for i, batch := range got {
				if len(batch) != tc.want[i] {
					t.Errorf("batch %d has %d UIDs, want %d", i, len(batch), tc.want[i])
				}
				if len(batch) == 0 {
					t.Errorf("batch %d is empty", i)
				}
				flat = append(flat, batch...)
			}
			if tc.order && !equalUIDs(flat, tc.uids) {
				t.Errorf("chunkUIDs reordered UIDs: %v, want %v", flat, tc.uids)
			}
		})
	}
}

func equalUIDs(a, b []imap.UID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// A locked account must be refused before any connection is attempted, so the
// caller never starts a destructive run against it.
func TestPurgeRefusesLockedAccount(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	// An unroutable host proves the refusal happens before connect: reaching
	// the network would fail with a different error.
	acctID, err := st.CreateAccount(&store.Account{
		Name: "locked", Email: "locked@example.com", Username: "locked@example.com",
		IMAPHost: "127.0.0.1", IMAPPort: 1, IMAPSecurity: "tls",
		SMTPHost: "smtp.example.com", SMTPPort: 465, SMTPSecurity: "tls", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	if err := st.SetAccountLocked(acctID, true); err != nil {
		t.Fatalf("SetAccountLocked: %v", err)
	}

	svc := New(st, slog.New(slog.NewTextHandler(io.Discard, nil)))
	called := false
	err = svc.PurgeAccount(context.Background(), acctID, func(PurgeProgress) error {
		called = true
		return nil
	})
	if !errors.Is(err, ErrAccountLocked) {
		t.Fatalf("PurgeAccount error = %v, want ErrAccountLocked", err)
	}
	if called {
		t.Error("progress callback ran for a locked account")
	}
}

func TestPurgeUnknownAccount(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	svc := New(st, slog.New(slog.NewTextHandler(io.Discard, nil)))
	err = svc.PurgeAccount(context.Background(), 99999, nil)
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("PurgeAccount error = %v, want ErrNotFound", err)
	}
}
