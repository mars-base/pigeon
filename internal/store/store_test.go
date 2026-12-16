package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func testAccount(email string) *Account {
	return &Account{
		Name:         email,
		Email:        email,
		Username:     email,
		IMAPHost:     "imap.example.com",
		IMAPPort:     993,
		IMAPSecurity: "tls",
		SMTPHost:     "smtp.example.com",
		SMTPPort:     465,
		SMTPSecurity: "tls",
		SentMailbox:  "Sent",
	}
}

func createAccount(t *testing.T, s *Store, email string) int64 {
	t.Helper()
	id, err := s.CreateAccount(testAccount(email), "pw-"+email)
	if err != nil {
		t.Fatalf("CreateAccount(%s): %v", email, err)
	}
	return id
}

func createMailbox(t *testing.T, s *Store, accountID int64, path string, attrs ...string) int64 {
	t.Helper()
	id, err := s.UpsertMailbox(&Mailbox{
		AccountID: accountID,
		Name:      path,
		Path:      path,
		Delimiter: "/",
		Attrs:     attrs,
	})
	if err != nil {
		t.Fatalf("UpsertMailbox(%s): %v", path, err)
	}
	return id
}

func testMessage(accountID, mailboxID int64, uid uint32, subject string) *Message {
	return &Message{
		AccountID: accountID,
		MailboxID: mailboxID,
		UID:       uid,
		Subject:   subject,
		From:      []Address{{Name: "Alice", Address: "alice@example.com"}},
		To:        []Address{{Address: "bob@example.com"}},
		Date:      100,
	}
}

func getByUID(t *testing.T, s *Store, mailboxID int64, uid uint32) *Message {
	t.Helper()
	list, err := s.ListMessages(mailboxID, ListOptions{Limit: 200})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	for i := range list {
		if list[i].UID == uid {
			return &list[i]
		}
	}
	t.Fatalf("message uid %d not found in mailbox %d", uid, mailboxID)
	return nil
}

func TestAccountPasswordEncryption(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })

	info, err := os.Stat(filepath.Join(dir, "secret.key"))
	if err != nil {
		t.Fatalf("stat secret.key: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("secret.key permissions = %o, want 600", perm)
	}

	id, err := s.CreateAccount(testAccount("alice@example.com"), "s3cret-pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}

	var enc []byte
	if err := s.db.QueryRow(`SELECT password_enc FROM accounts WHERE id=?`, id).Scan(&enc); err != nil {
		t.Fatalf("query password_enc: %v", err)
	}
	if strings.Contains(string(enc), "s3cret-pw") {
		t.Fatal("password stored in plaintext")
	}

	pw, err := s.AccountPassword(id)
	if err != nil {
		t.Fatalf("AccountPassword: %v", err)
	}
	if pw != "s3cret-pw" {
		t.Fatalf("decrypted password = %q, want %q", pw, "s3cret-pw")
	}

	a, err := s.GetAccount(id)
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}
	a.Name = "Alice"
	if err := s.UpdateAccount(a, nil); err != nil {
		t.Fatalf("UpdateAccount without password: %v", err)
	}
	if pw, _ := s.AccountPassword(id); pw != "s3cret-pw" {
		t.Fatalf("password changed after nil update: %q", pw)
	}

	newPW := "new-pw"
	if err := s.UpdateAccount(a, &newPW); err != nil {
		t.Fatalf("UpdateAccount with password: %v", err)
	}
	if pw, _ := s.AccountPassword(id); pw != newPW {
		t.Fatalf("password = %q, want %q", pw, newPW)
	}
}

func TestAccountLock(t *testing.T) {
	s := newTestStore(t)
	id := createAccount(t, s, "locked@example.com")

	acct, err := s.GetAccount(id)
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}
	if acct.Locked {
		t.Fatal("new account is locked")
	}

	if err := s.SetAccountLocked(id, true); err != nil {
		t.Fatalf("SetAccountLocked(true): %v", err)
	}
	acct, err = s.GetAccount(id)
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}
	if !acct.Locked {
		t.Fatal("account not locked after SetAccountLocked(true)")
	}
	list, err := s.ListAccounts()
	if err != nil {
		t.Fatalf("ListAccounts: %v", err)
	}
	if len(list) != 1 || !list[0].Locked {
		t.Fatalf("ListAccounts = %+v", list)
	}

	if err := s.SetAccountLocked(id, false); err != nil {
		t.Fatalf("SetAccountLocked(false): %v", err)
	}
	if acct, _ = s.GetAccount(id); acct.Locked {
		t.Fatal("account still locked after SetAccountLocked(false)")
	}

	if err := s.SetAccountLocked(99999, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("SetAccountLocked(missing) error = %v, want ErrNotFound", err)
	}
}

func TestAccountUseProxy(t *testing.T) {
	s := newTestStore(t)
	id := createAccount(t, s, "proxied@example.com")

	acct, err := s.GetAccount(id)
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}
	if acct.UseProxy {
		t.Fatal("new account opts into the proxy; it must default to a direct connection")
	}

	if err := s.SetAccountUseProxy(id, true); err != nil {
		t.Fatalf("SetAccountUseProxy(true): %v", err)
	}
	acct, err = s.GetAccount(id)
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}
	if !acct.UseProxy {
		t.Fatal("account does not opt in after SetAccountUseProxy(true)")
	}
	list, err := s.ListAccounts()
	if err != nil {
		t.Fatalf("ListAccounts: %v", err)
	}
	if len(list) != 1 || !list[0].UseProxy {
		t.Fatalf("ListAccounts = %+v", list)
	}

	if err := s.SetAccountUseProxy(id, false); err != nil {
		t.Fatalf("SetAccountUseProxy(false): %v", err)
	}
	if acct, _ = s.GetAccount(id); acct.UseProxy {
		t.Fatal("account still opts in after SetAccountUseProxy(false)")
	}

	if err := s.SetAccountUseProxy(99999, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("SetAccountUseProxy(missing) error = %v, want ErrNotFound", err)
	}
}

// dropUseProxy reopens a database whose use_proxy column has been removed,
// which is what an installation created before this feature looks like.
func dropUseProxy(t *testing.T, dir string) {
	t.Helper()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := s.db.Exec(`ALTER TABLE accounts DROP COLUMN use_proxy`); err != nil {
		t.Fatalf("DROP COLUMN use_proxy: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestMigrateAddsUseProxyColumn(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	id := createAccount(t, s, "alice@example.com")
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	dropUseProxy(t, dir)

	s2, err := Open(dir)
	if err != nil {
		t.Fatalf("re-Open after dropping use_proxy: %v", err)
	}
	defer s2.Close()

	acct, err := s2.GetAccount(id)
	if err != nil {
		t.Fatalf("GetAccount after migrate: %v", err)
	}
	if acct.UseProxy {
		t.Fatal("migrated account opts into the proxy without the proxy being enabled")
	}
	if err := s2.SetAccountUseProxy(id, true); err != nil {
		t.Fatalf("SetAccountUseProxy after migrate: %v", err)
	}
}

// An installation that already routed every account through the proxy must
// keep doing so after the upgrade, otherwise mail silently starts flowing
// around the proxy the user configured.
func TestMigrateBackfillsUseProxyWhenProxyEnabled(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	first := createAccount(t, s, "gmail@example.com")
	second := createAccount(t, s, "qq@example.com")
	if err := s.UpdateSettings(map[string]string{"proxyEnabled": "true"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	dropUseProxy(t, dir)

	s2, err := Open(dir)
	if err != nil {
		t.Fatalf("re-Open: %v", err)
	}
	defer s2.Close()

	for _, id := range []int64{first, second} {
		acct, err := s2.GetAccount(id)
		if err != nil {
			t.Fatalf("GetAccount(%d): %v", id, err)
		}
		if !acct.UseProxy {
			t.Fatalf("account %d lost its proxy route after the upgrade", id)
		}
	}
}

// The backfill must not run again on later opens, or a user who deliberately
// unticked an account would find it re-ticked after every restart.
func TestMigrateBackfillIsOneShot(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	id := createAccount(t, s, "qq@example.com")
	if err := s.UpdateSettings(map[string]string{"proxyEnabled": "true"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	dropUseProxy(t, dir)

	s2, err := Open(dir)
	if err != nil {
		t.Fatalf("re-Open: %v", err)
	}
	if err := s2.SetAccountUseProxy(id, false); err != nil {
		t.Fatalf("SetAccountUseProxy(false): %v", err)
	}
	if err := s2.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	s3, err := Open(dir)
	if err != nil {
		t.Fatalf("third Open: %v", err)
	}
	defer s3.Close()
	acct, err := s3.GetAccount(id)
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}
	if acct.UseProxy {
		t.Fatal("the backfill re-applied on a later open and re-ticked a deliberate opt-out")
	}
}

// migrate() runs before DefaultSettings is seeded, so on a brand-new database
// the settings table is empty. Treating that as an error would make Open fail
// on every fresh install.
func TestMigrateNoBackfillWhenProxyDisabled(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	id := createAccount(t, s, "qq@example.com")
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	dropUseProxy(t, dir)

	s2, err := Open(dir)
	if err != nil {
		t.Fatalf("re-Open: %v", err)
	}
	defer s2.Close()
	acct, err := s2.GetAccount(id)
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}
	if acct.UseProxy {
		t.Fatal("account opts into the proxy although it was never enabled")
	}
}

func TestAccountsCascadeDelete(t *testing.T) {
	s := newTestStore(t)
	id := createAccount(t, s, "alice@example.com")
	mbID := createMailbox(t, s, id, "INBOX")

	msg := testMessage(id, mbID, 1, "hello")
	if err := s.UpsertMessage(msg); err != nil {
		t.Fatalf("UpsertMessage: %v", err)
	}
	got := getByUID(t, s, mbID, 1)

	if err := s.DeleteAccount(id); err != nil {
		t.Fatalf("DeleteAccount: %v", err)
	}
	if err := s.DeleteAccount(id); err != ErrNotFound {
		t.Fatalf("second DeleteAccount error = %v, want ErrNotFound", err)
	}
	if _, err := s.GetMessage(got.ID); err != ErrNotFound {
		t.Fatalf("GetMessage after delete error = %v, want ErrNotFound", err)
	}
	mbs, err := s.ListMailboxes(id)
	if err != nil {
		t.Fatalf("ListMailboxes: %v", err)
	}
	if len(mbs) != 0 {
		t.Fatalf("mailboxes after cascade = %d, want 0", len(mbs))
	}
}

func TestMailboxUpsertAndSorting(t *testing.T) {
	s := newTestStore(t)
	id := createAccount(t, s, "alice@example.com")

	createMailbox(t, s, id, "Projects")
	createMailbox(t, s, id, "Junk", "\\Junk")
	sentID := createMailbox(t, s, id, "Sent", "\\Sent")
	inboxID := createMailbox(t, s, id, "INBOX")

	// Re-upserting the same path must keep the same row and refresh metadata.
	again, err := s.UpsertMailbox(&Mailbox{AccountID: id, Name: "Sent Mail", Path: "Sent", Attrs: []string{"\\Sent"}})
	if err != nil {
		t.Fatalf("re-upsert: %v", err)
	}
	if again != sentID {
		t.Fatalf("re-upsert id = %d, want %d", again, sentID)
	}

	mbs, err := s.ListMailboxes(id)
	if err != nil {
		t.Fatalf("ListMailboxes: %v", err)
	}
	got := make([]string, len(mbs))
	for i, m := range mbs {
		got[i] = m.Path
	}
	want := []string{"INBOX", "Sent", "Junk", "Projects"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("mailbox order = %v, want %v", got, want)
	}
	if mbs[1].Name != "Sent Mail" {
		t.Fatalf("upserted name = %q, want %q", mbs[1].Name, "Sent Mail")
	}

	if err := s.UpdateMailboxCounts(inboxID, 10, 3); err != nil {
		t.Fatalf("UpdateMailboxCounts: %v", err)
	}
	acct, err := s.GetAccount(id)
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}
	if acct.Unread != 3 {
		t.Fatalf("account unread = %d, want 3", acct.Unread)
	}
}

func TestMessageUpsertPreservesBody(t *testing.T) {
	s := newTestStore(t)
	acctID := createAccount(t, s, "alice@example.com")
	mbID := createMailbox(t, s, acctID, "INBOX")

	msg := testMessage(acctID, mbID, 7, "first")
	msg.BodyLoaded = true
	msg.BodyText = "hello body"
	msg.Snippet = "hello body"
	if err := s.UpsertMessage(msg); err != nil {
		t.Fatalf("UpsertMessage: %v", err)
	}

	// A metadata-only refresh must not clobber the stored body.
	refetch := testMessage(acctID, mbID, 7, "first (edited)")
	refetch.Snippet = "server snippet"
	refetch.Seen = true
	if err := s.UpsertMessage(refetch); err != nil {
		t.Fatalf("UpsertMessage metadata-only: %v", err)
	}
	summary := getByUID(t, s, mbID, 7)
	if summary.Snippet != "hello body" {
		t.Fatalf("snippet clobbered: %q", summary.Snippet)
	}
	if !summary.Seen || summary.Subject != "first (edited)" {
		t.Fatalf("metadata not refreshed: seen=%v subject=%q", summary.Seen, summary.Subject)
	}
	got, err := s.GetMessage(summary.ID)
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	if got.BodyText != "hello body" || !got.BodyLoaded {
		t.Fatalf("body clobbered: text=%q loaded=%v", got.BodyText, got.BodyLoaded)
	}

	if err := s.UpdateMessageBody(got.ID, "new body", "<p>new</p>", "new body", true, 42); err != nil {
		t.Fatalf("UpdateMessageBody: %v", err)
	}
	refreshed, err := s.GetMessage(got.ID)
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	if refreshed.BodyText != "new body" || refreshed.BodyHTML != "<p>new</p>" || refreshed.Size != 42 || !refreshed.HasAttachments {
		t.Fatalf("body not updated: %+v", refreshed)
	}
}

func TestListAndSearchMessages(t *testing.T) {
	s := newTestStore(t)
	alice := createAccount(t, s, "alice@example.com")
	aliceBox := createMailbox(t, s, alice, "INBOX")
	bob := createAccount(t, s, "bob@example.com")
	bobBox := createMailbox(t, s, bob, "INBOX")

	add := func(acctID, boxID int64, uid uint32, subject, body string, date int64, seen bool) {
		t.Helper()
		m := testMessage(acctID, boxID, uid, subject)
		m.Date = date
		m.Seen = seen
		m.BodyLoaded = true
		m.BodyText = body
		m.Snippet = body
		if err := s.UpsertMessage(m); err != nil {
			t.Fatalf("UpsertMessage(%s): %v", subject, err)
		}
	}
	add(alice, aliceBox, 1, "Invoice 2026", "please pay", 100, false)
	add(alice, aliceBox, 2, "Weekly report", "status update", 300, true)
	add(alice, aliceBox, 3, "100% done", "project finished", 200, false)
	add(bob, bobBox, 1, "Invoice from Bob", "billing", 400, false)

	list, err := s.ListMessages(aliceBox, ListOptions{})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	var subjects []string
	for _, m := range list {
		subjects = append(subjects, m.Subject)
	}
	if strings.Join(subjects, "|") != "Weekly report|100% done|Invoice 2026" {
		t.Fatalf("message order = %v", subjects)
	}

	unseen, err := s.ListMessages(aliceBox, ListOptions{UnseenOnly: true})
	if err != nil {
		t.Fatalf("ListMessages unseen: %v", err)
	}
	if len(unseen) != 2 {
		t.Fatalf("unseen messages = %d, want 2", len(unseen))
	}

	recent, err := s.ListMessages(aliceBox, ListOptions{Since: 250})
	if err != nil {
		t.Fatalf("ListMessages since: %v", err)
	}
	if len(recent) != 1 || recent[0].Subject != "Weekly report" {
		t.Fatalf("since filter = %+v, want only \"Weekly report\"", recent)
	}

	// LIKE wildcards in the query must be treated literally.
	pct, err := s.ListMessages(aliceBox, ListOptions{Query: "0%"})
	if err != nil {
		t.Fatalf("ListMessages query: %v", err)
	}
	if len(pct) != 1 || pct[0].Subject != "100% done" {
		t.Fatalf("literal %% search = %+v", pct)
	}

	hits, err := s.SearchMessages(SearchOptions{AccountID: alice, Query: "invoice", Limit: 10})
	if err != nil {
		t.Fatalf("SearchMessages: %v", err)
	}
	if len(hits) != 1 || hits[0].Subject != "Invoice 2026" {
		t.Fatalf("account search hits = %+v", hits)
	}
	if hits[0].Mailbox != "INBOX" {
		t.Fatalf("search result mailbox = %q, want INBOX", hits[0].Mailbox)
	}

	all, err := s.SearchMessages(SearchOptions{Query: "invoice", Limit: 10})
	if err != nil {
		t.Fatalf("SearchMessages all: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("global search hits = %d, want 2", len(all))
	}
}

func TestSearchMessagesOptions(t *testing.T) {
	s := newTestStore(t)
	alice := createAccount(t, s, "alice@example.com")
	aliceBox := createMailbox(t, s, alice, "INBOX")
	bob := createAccount(t, s, "bob@example.com")
	bobBox := createMailbox(t, s, bob, "INBOX")

	add := func(acctID, boxID int64, uid uint32, subject, body, fromName, fromAddr string, date int64) {
		t.Helper()
		m := testMessage(acctID, boxID, uid, subject)
		m.Date = date
		m.BodyLoaded = true
		m.BodyText = body
		m.Snippet = body
		m.From = []Address{{Name: fromName, Address: fromAddr}}
		if err := s.UpsertMessage(m); err != nil {
			t.Fatalf("UpsertMessage(%s): %v", subject, err)
		}
	}
	add(alice, aliceBox, 1, "Invoice 2026", "please pay", "Alice", "alice@example.com", 100)
	add(alice, aliceBox, 2, "Weekly report", "status update", "Alice", "alice@example.com", 300)
	add(alice, aliceBox, 3, "100% done", "project finished", "Alice", "alice@example.com", 200)
	add(bob, bobBox, 1, "Invoice from Bob", "billing", "Bob", "bob@example.com", 400)

	search := func(opts SearchOptions) []Message {
		t.Helper()
		ms, err := s.SearchMessages(opts)
		if err != nil {
			t.Fatalf("SearchMessages(%+v): %v", opts, err)
		}
		return ms
	}
	subjects := func(ms []Message) string {
		var out []string
		for _, m := range ms {
			out = append(out, m.Subject)
		}
		return strings.Join(out, "|")
	}

	// Query matches sender metadata (name and address fields).
	if got := search(SearchOptions{Query: "alice@example.com", Limit: 10}); len(got) != 3 {
		t.Fatalf("metadata sender hits = %v", subjects(got))
	}
	// Body-only text is not matched unless Body is set.
	if got := search(SearchOptions{Query: "please pay", Limit: 10}); len(got) != 0 {
		t.Fatalf("body text matched without Body: %v", subjects(got))
	}
	if got := search(SearchOptions{Query: "please pay", Body: true, Limit: 10}); len(got) != 1 || got[0].Subject != "Invoice 2026" {
		t.Fatalf("body search = %v", subjects(got))
	}
	// From restricts the sender field only.
	if got := search(SearchOptions{From: "bob@", Limit: 10}); len(got) != 1 || got[0].Subject != "Invoice from Bob" {
		t.Fatalf("From filter = %v", subjects(got))
	}
	// Subject filter, newest first.
	if got := search(SearchOptions{Subject: "invoice", Limit: 10}); subjects(got) != "Invoice from Bob|Invoice 2026" {
		t.Fatalf("Subject filter = %v", subjects(got))
	}
	// Account scoping combines with other filters.
	if got := search(SearchOptions{AccountID: alice, Query: "invoice", Limit: 10}); len(got) != 1 || got[0].Subject != "Invoice 2026" {
		t.Fatalf("account-scoped search = %v", subjects(got))
	}
	// Since/Until are inclusive on both ends.
	win := search(SearchOptions{Since: 200, Until: 300, Limit: 10})
	if subjects(win) != "Weekly report|100% done" {
		t.Fatalf("date window = %v", subjects(win))
	}
	// Offset pages through results without repeats.
	page1 := search(SearchOptions{Query: "invoice", Limit: 1})
	page2 := search(SearchOptions{Query: "invoice", Limit: 1, Offset: 1})
	if len(page1) != 1 || page1[0].Subject != "Invoice from Bob" {
		t.Fatalf("page1 = %v", subjects(page1))
	}
	if len(page2) != 1 || page2[0].Subject != "Invoice 2026" {
		t.Fatalf("page2 = %v", subjects(page2))
	}
	// Equal dates fall back to id DESC for stable paging.
	add(alice, aliceBox, 4, "Same day A", "body", "Alice", "alice@example.com", 600)
	add(alice, aliceBox, 5, "Same day B", "body", "Alice", "alice@example.com", 600)
	if got := search(SearchOptions{Subject: "same day", Limit: 10}); subjects(got) != "Same day B|Same day A" {
		t.Fatalf("date tiebreak = %v", subjects(got))
	}
	// LIKE wildcards stay literal in Subject and From filters.
	if got := search(SearchOptions{Subject: "100%", Limit: 10}); len(got) != 1 {
		t.Fatalf("literal %% subject filter = %v", subjects(got))
	}
	if got := search(SearchOptions{From: "b_b@", Limit: 10}); len(got) != 0 {
		t.Fatalf("underscore matched as wildcard: %v", subjects(got))
	}
	// Mailbox path rides along for cross-account result display.
	if got := search(SearchOptions{AccountID: bob, Query: "billing", Body: true, Limit: 10}); len(got) != 1 || got[0].Mailbox != "INBOX" || got[0].AccountID != bob {
		t.Fatalf("bob search = %+v", got)
	}
}

func TestListInboxMessages(t *testing.T) {
	s := newTestStore(t)
	alice := createAccount(t, s, "alice@example.com")
	aliceInbox := createMailbox(t, s, alice, "INBOX", `\Inbox`)
	aliceSent := createMailbox(t, s, alice, "Sent", `\Sent`)
	bob := createAccount(t, s, "bob@example.com")
	bobInbox := createMailbox(t, s, bob, "Inbox")
	carol := createAccount(t, s, "carol@example.com")
	carolLocalized := createMailbox(t, s, carol, "Posteingang", `\Inbox`)

	add := func(acctID, boxID int64, uid uint32, subject string, date int64, seen bool) {
		t.Helper()
		m := testMessage(acctID, boxID, uid, subject)
		m.Date = date
		m.Seen = seen
		if err := s.UpsertMessage(m); err != nil {
			t.Fatalf("UpsertMessage(%s): %v", subject, err)
		}
	}
	add(alice, aliceInbox, 1, "Alice old", 100, true)
	add(alice, aliceInbox, 2, "Alice new", 400, false)
	add(bob, bobInbox, 1, "Bob middle", 300, false)
	add(alice, aliceSent, 1, "Sent copy", 500, true)
	add(bob, bobInbox, 2, "Bob oldest", 200, true)
	add(carol, carolLocalized, 1, "Carol localized", 50, false)

	list, err := s.ListInboxMessages(ListOptions{})
	if err != nil {
		t.Fatalf("ListInboxMessages: %v", err)
	}
	var subjects []string
	for _, m := range list {
		subjects = append(subjects, m.Subject)
	}
	if strings.Join(subjects, "|") != "Alice new|Bob middle|Bob oldest|Alice old|Carol localized" {
		t.Fatalf("inbox order = %v", subjects)
	}
	if list[0].AccountID != alice || list[1].AccountID != bob || list[4].AccountID != carol {
		t.Fatalf("account ids not preserved: %+v", list)
	}

	unseen, err := s.ListInboxMessages(ListOptions{UnseenOnly: true})
	if err != nil {
		t.Fatalf("ListInboxMessages unseen: %v", err)
	}
	if len(unseen) != 3 {
		t.Fatalf("unseen inbox messages = %d, want 3", len(unseen))
	}

	page, err := s.ListInboxMessages(ListOptions{Limit: 2, Offset: 2})
	if err != nil {
		t.Fatalf("ListInboxMessages page: %v", err)
	}
	if len(page) != 2 || page[0].Subject != "Bob oldest" || page[1].Subject != "Alice old" {
		t.Fatalf("paged inbox = %+v", page)
	}
}

func TestSetFlagsUpdatesUnreadCount(t *testing.T) {
	s := newTestStore(t)
	acctID := createAccount(t, s, "alice@example.com")
	mbID := createMailbox(t, s, acctID, "INBOX")
	if err := s.UpsertMessage(testMessage(acctID, mbID, 1, "hi")); err != nil {
		t.Fatalf("UpsertMessage: %v", err)
	}
	if err := s.UpdateMailboxCounts(mbID, 1, 1); err != nil {
		t.Fatalf("UpdateMailboxCounts: %v", err)
	}
	m := getByUID(t, s, mbID, 1)

	yes := true
	got, err := s.SetFlags(m.ID, &yes, nil)
	if err != nil {
		t.Fatalf("SetFlags seen: %v", err)
	}
	if !got.Seen {
		t.Fatal("message not marked seen")
	}
	mb, _ := s.GetMailbox(mbID)
	if mb.Unread != 0 {
		t.Fatalf("unread after mark read = %d, want 0", mb.Unread)
	}

	// Repeating the same flag must not touch the counter.
	if _, err := s.SetFlags(m.ID, &yes, nil); err != nil {
		t.Fatalf("SetFlags seen again: %v", err)
	}
	if mb, _ := s.GetMailbox(mbID); mb.Unread != 0 {
		t.Fatalf("unread after repeat = %d, want 0", mb.Unread)
	}

	no := false
	if _, err := s.SetFlags(m.ID, &no, nil); err != nil {
		t.Fatalf("SetFlags unseen: %v", err)
	}
	if mb, _ := s.GetMailbox(mbID); mb.Unread != 1 {
		t.Fatalf("unread after mark unread = %d, want 1", mb.Unread)
	}

	got, err = s.SetFlags(m.ID, nil, &yes)
	if err != nil {
		t.Fatalf("SetFlags flagged: %v", err)
	}
	if !got.Flagged {
		t.Fatal("message not flagged")
	}
	found := false
	for _, f := range got.Flags {
		if strings.EqualFold(f, `\Flagged`) {
			found = true
		}
	}
	if !found {
		t.Fatalf("flags = %v, want \\Flagged", got.Flags)
	}

	if _, err := s.SetFlags(99999, &yes, nil); err != ErrNotFound {
		t.Fatalf("SetFlags missing error = %v, want ErrNotFound", err)
	}
}

func TestDeleteMessage(t *testing.T) {
	s := newTestStore(t)
	acctID := createAccount(t, s, "alice@example.com")
	mbID := createMailbox(t, s, acctID, "INBOX")
	if err := s.UpsertMessage(testMessage(acctID, mbID, 1, "unread")); err != nil {
		t.Fatalf("UpsertMessage unread: %v", err)
	}
	seenMsg := testMessage(acctID, mbID, 2, "seen")
	seenMsg.Seen = true
	if err := s.UpsertMessage(seenMsg); err != nil {
		t.Fatalf("UpsertMessage seen: %v", err)
	}
	if err := s.UpdateMailboxCounts(mbID, 2, 1); err != nil {
		t.Fatalf("UpdateMailboxCounts: %v", err)
	}
	unread := getByUID(t, s, mbID, 1)
	read := getByUID(t, s, mbID, 2)
	att := AttachmentData{Filename: "a.txt", ContentType: "text/plain", Data: []byte("hi")}
	if err := s.SaveMessageAttachments(unread.ID, []AttachmentData{att}); err != nil {
		t.Fatalf("SaveMessageAttachments: %v", err)
	}

	if err := s.DeleteMessage(unread.ID); err != nil {
		t.Fatalf("DeleteMessage unread: %v", err)
	}
	if n, err := s.CountMessageAttachments(unread.ID); err != nil || n != 0 {
		t.Fatalf("attachments after delete = %d (%v), want 0", n, err)
	}
	mb, _ := s.GetMailbox(mbID)
	if mb.Total != 1 || mb.Unread != 0 {
		t.Fatalf("counts after deleting unread = total %d unread %d, want 1/0", mb.Total, mb.Unread)
	}

	if err := s.DeleteMessage(read.ID); err != nil {
		t.Fatalf("DeleteMessage seen: %v", err)
	}
	mb, _ = s.GetMailbox(mbID)
	if mb.Total != 0 || mb.Unread != 0 {
		t.Fatalf("counts after deleting seen = total %d unread %d, want 0/0", mb.Total, mb.Unread)
	}
	if list, err := s.ListMessages(mbID, ListOptions{Limit: 10}); err != nil || len(list) != 0 {
		t.Fatalf("messages after delete = %d (%v), want 0", len(list), err)
	}

	if err := s.DeleteMessage(read.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete error = %v, want ErrNotFound", err)
	}
}

func TestMoveMessage(t *testing.T) {
	s := newTestStore(t)
	acctID := createAccount(t, s, "alice@example.com")
	inboxID := createMailbox(t, s, acctID, "INBOX")
	archiveID := createMailbox(t, s, acctID, "Archive")
	if err := s.UpsertMessage(testMessage(acctID, inboxID, 1, "unread")); err != nil {
		t.Fatalf("UpsertMessage unread: %v", err)
	}
	seenMsg := testMessage(acctID, inboxID, 2, "seen")
	seenMsg.Seen = true
	if err := s.UpsertMessage(seenMsg); err != nil {
		t.Fatalf("UpsertMessage seen: %v", err)
	}
	if err := s.UpdateMailboxCounts(inboxID, 2, 1); err != nil {
		t.Fatalf("UpdateMailboxCounts(INBOX): %v", err)
	}
	if err := s.UpdateMailboxCounts(archiveID, 0, 0); err != nil {
		t.Fatalf("UpdateMailboxCounts(Archive): %v", err)
	}

	unread := getByUID(t, s, inboxID, 1)
	moved, err := s.MoveMessage(unread.ID, archiveID, 41)
	if err != nil {
		t.Fatalf("MoveMessage unread: %v", err)
	}
	if moved.MailboxID != archiveID || moved.UID != 41 {
		t.Fatalf("moved message mailbox=%d uid=%d, want %d/41", moved.MailboxID, moved.UID, archiveID)
	}
	inbox, _ := s.GetMailbox(inboxID)
	archive, _ := s.GetMailbox(archiveID)
	if inbox.Total != 1 || inbox.Unread != 0 {
		t.Fatalf("INBOX counts after move = %d/%d, want 1/0", inbox.Total, inbox.Unread)
	}
	if archive.Total != 1 || archive.Unread != 1 {
		t.Fatalf("Archive counts after move = %d/%d, want 1/1", archive.Total, archive.Unread)
	}

	read := getByUID(t, s, inboxID, 2)
	if _, err := s.MoveMessage(read.ID, archiveID, 42); err != nil {
		t.Fatalf("MoveMessage seen: %v", err)
	}
	inbox, _ = s.GetMailbox(inboxID)
	archive, _ = s.GetMailbox(archiveID)
	if inbox.Total != 0 || inbox.Unread != 0 {
		t.Fatalf("INBOX counts after second move = %d/%d, want 0/0", inbox.Total, inbox.Unread)
	}
	if archive.Total != 2 || archive.Unread != 1 {
		t.Fatalf("Archive counts after second move = %d/%d, want 2/1", archive.Total, archive.Unread)
	}
	if list, err := s.ListMessages(archiveID, ListOptions{Limit: 10}); err != nil || len(list) != 2 {
		t.Fatalf("Archive messages = %d (%v), want 2", len(list), err)
	}

	if _, err := s.MoveMessage(99999, archiveID, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("MoveMessage missing error = %v, want ErrNotFound", err)
	}
}

func TestTokens(t *testing.T) {
	s := newTestStore(t)

	token, tok, err := s.CreateToken("ci", 0)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	if !strings.HasPrefix(token, "pigeon_") {
		t.Fatalf("token prefix = %q", token)
	}
	var stored string
	if err := s.db.QueryRow(`SELECT token_hash FROM tokens WHERE id=?`, tok.ID).Scan(&stored); err != nil {
		t.Fatalf("query token_hash: %v", err)
	}
	if stored == token {
		t.Fatal("token stored in plaintext")
	}

	if !s.ValidateToken(token) {
		t.Fatal("ValidateToken(valid) = false")
	}
	if s.ValidateToken("pigeon_wrong") || s.ValidateToken("") {
		t.Fatal("ValidateToken accepted invalid token")
	}

	list, err := s.ListTokens()
	if err != nil {
		t.Fatalf("ListTokens: %v", err)
	}
	if len(list) != 1 || list[0].Name != "ci" {
		t.Fatalf("ListTokens = %+v", list)
	}
	if list[0].LastUsedAt == 0 {
		t.Fatal("last_used_at not updated after validation")
	}

	if err := s.RevokeToken(tok.ID); err != nil {
		t.Fatalf("RevokeToken: %v", err)
	}
	if s.ValidateToken(token) {
		t.Fatal("revoked token still valid")
	}
	if err := s.RevokeToken(tok.ID); err != ErrNotFound {
		t.Fatalf("second RevokeToken error = %v, want ErrNotFound", err)
	}

	for range 2 {
		if _, _, err := s.CreateToken("dup", 0); err != nil {
			t.Fatalf("CreateToken dup: %v", err)
		}
	}
	n, err := s.RevokeTokenByName("dup")
	if err != nil || n != 2 {
		t.Fatalf("RevokeTokenByName = %d, %v; want 2, nil", n, err)
	}
	if n, err = s.RevokeTokenByName("dup"); err != nil || n != 0 {
		t.Fatalf("second RevokeTokenByName = %d, %v; want 0, nil", n, err)
	}
}

func TestTokenExpiry(t *testing.T) {
	s := newTestStore(t)

	expired, _, err := s.CreateToken("old", time.Now().Add(-time.Minute).Unix())
	if err != nil {
		t.Fatalf("CreateToken expired: %v", err)
	}
	if s.ValidateToken(expired) {
		t.Fatal("expired token accepted")
	}

	expiresAt := time.Now().Add(time.Hour).Unix()
	live, tok, err := s.CreateToken("fresh", expiresAt)
	if err != nil {
		t.Fatalf("CreateToken live: %v", err)
	}
	if tok.ExpiresAt != expiresAt {
		t.Fatalf("ExpiresAt = %d, want %d", tok.ExpiresAt, expiresAt)
	}
	if !s.ValidateToken(live) {
		t.Fatal("live token rejected")
	}

	list, err := s.ListTokens()
	if err != nil {
		t.Fatalf("ListTokens: %v", err)
	}
	if len(list) != 2 || list[0].ExpiresAt == 0 || list[1].ExpiresAt != expiresAt {
		t.Fatalf("ListTokens = %+v", list)
	}
}

func TestCreateTokenNameValidation(t *testing.T) {
	s := newTestStore(t)

	for _, name := range []string{"a", "agent", "Agent-01", "snake_case", strings.Repeat("a", 64)} {
		if _, _, err := s.CreateToken(name, 0); err != nil {
			t.Fatalf("CreateToken(%q) error = %v", name, err)
		}
	}
	for _, name := range []string{"has space", "中文", "bad!", "semi;colon", "ci/run", strings.Repeat("a", 65)} {
		if _, _, err := s.CreateToken(name, 0); !errors.Is(err, ErrInvalidTokenName) {
			t.Fatalf("CreateToken(%q) error = %v, want ErrInvalidTokenName", name, err)
		}
	}
}

func TestEnsureInitialToken(t *testing.T) {
	s := newTestStore(t)
	token, created, err := s.EnsureInitialToken()
	if err != nil {
		t.Fatalf("EnsureInitialToken: %v", err)
	}
	if !created || token == "" {
		t.Fatalf("first EnsureInitialToken created=%v token=%q", created, token)
	}
	if !s.ValidateToken(token) {
		t.Fatal("initial token invalid")
	}
	token2, created2, err := s.EnsureInitialToken()
	if err != nil {
		t.Fatalf("second EnsureInitialToken: %v", err)
	}
	if created2 || token2 != "" {
		t.Fatalf("second EnsureInitialToken created=%v token=%q", created2, token2)
	}
}

func TestResetMailboxAndMaxUID(t *testing.T) {
	s := newTestStore(t)
	acctID := createAccount(t, s, "alice@example.com")
	mbID := createMailbox(t, s, acctID, "INBOX")
	for _, uid := range []uint32{3, 7} {
		if err := s.UpsertMessage(testMessage(acctID, mbID, uid, "msg")); err != nil {
			t.Fatalf("UpsertMessage: %v", err)
		}
	}
	if uid, err := s.MaxUID(mbID); err != nil || uid != 7 {
		t.Fatalf("MaxUID = %d, %v; want 7", uid, err)
	}
	if err := s.ResetMailboxMessages(mbID); err != nil {
		t.Fatalf("ResetMailboxMessages: %v", err)
	}
	if uid, _ := s.MaxUID(mbID); uid != 0 {
		t.Fatalf("MaxUID after reset = %d, want 0", uid)
	}
	list, err := s.ListMessages(mbID, ListOptions{})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("messages after reset = %d, want 0", len(list))
	}
}

func TestSettingsDefaultsAndUpdate(t *testing.T) {
	s := newTestStore(t)
	got, err := s.Settings()
	if err != nil {
		t.Fatalf("Settings: %v", err)
	}
	for k, want := range DefaultSettings {
		if got[k] != want {
			t.Fatalf("default %s = %q, want %q", k, got[k], want)
		}
	}
	if err := s.UpdateSettings(map[string]string{"lang": "zh", "refreshIntervalMs": "300000"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	got, err = s.Settings()
	if err != nil {
		t.Fatalf("Settings after update: %v", err)
	}
	if got["lang"] != "zh" || got["refreshIntervalMs"] != "300000" {
		t.Fatalf("settings after update = %v", got)
	}
}

func TestOldestMessageDate(t *testing.T) {
	s := newTestStore(t)
	acctID := createAccount(t, s, "alice@example.com")
	mbID := createMailbox(t, s, acctID, "INBOX")

	if date, err := s.OldestMessageDate(mbID); err != nil || date != 0 {
		t.Fatalf("OldestMessageDate on empty mailbox = %d, %v; want 0", date, err)
	}

	for uid, date := range map[uint32]int64{1: 300, 2: 100, 3: 200} {
		m := testMessage(acctID, mbID, uid, "msg")
		m.Date = date
		if err := s.UpsertMessage(m); err != nil {
			t.Fatalf("UpsertMessage: %v", err)
		}
	}
	if date, err := s.OldestMessageDate(mbID); err != nil || date != 100 {
		t.Fatalf("OldestMessageDate = %d, %v; want 100", date, err)
	}
}

func TestMessageUIDsInRange(t *testing.T) {
	s := newTestStore(t)
	acctID := createAccount(t, s, "alice@example.com")
	mbID := createMailbox(t, s, acctID, "INBOX")

	for _, uid := range []uint32{1, 3, 5, 7} {
		if err := s.UpsertMessage(testMessage(acctID, mbID, uid, "msg")); err != nil {
			t.Fatalf("UpsertMessage: %v", err)
		}
	}
	uids, err := s.MessageUIDsInRange(mbID, 2, 6)
	if err != nil {
		t.Fatalf("MessageUIDsInRange: %v", err)
	}
	if len(uids) != 2 {
		t.Fatalf("MessageUIDsInRange(2,6) = %v; want {3,5}", uids)
	}
	for _, want := range []uint32{3, 5} {
		if _, ok := uids[want]; !ok {
			t.Fatalf("MessageUIDsInRange(2,6) missing uid %d", want)
		}
	}
	if uids, err := s.MessageUIDsInRange(mbID, 10, 20); err != nil || len(uids) != 0 {
		t.Fatalf("MessageUIDsInRange(10,20) = %v, %v; want empty", uids, err)
	}
}

func TestMessageReplyToRoundTrip(t *testing.T) {
	s := newTestStore(t)
	acctID := createAccount(t, s, "alice@example.com")
	mbID := createMailbox(t, s, acctID, "INBOX")

	m := testMessage(acctID, mbID, 1, "Support ticket")
	m.ReplyTo = []Address{{Name: "Support", Address: "reply@example.com"}}
	id, err := s.UpsertMessageID(m)
	if err != nil {
		t.Fatalf("UpsertMessageID: %v", err)
	}

	got, err := s.GetMessage(id)
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	if len(got.ReplyTo) != 1 || got.ReplyTo[0].Address != "reply@example.com" || got.ReplyTo[0].Name != "Support" {
		t.Fatalf("GetMessage ReplyTo = %+v", got.ReplyTo)
	}

	list, err := s.ListMessages(mbID, ListOptions{})
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(list) != 1 || len(list[0].ReplyTo) != 1 || list[0].ReplyTo[0].Address != "reply@example.com" {
		t.Fatalf("ListMessages ReplyTo = %+v", list)
	}

	m.ReplyTo = []Address{{Address: "updated@example.com"}}
	if _, err := s.UpsertMessageID(m); err != nil {
		t.Fatalf("UpsertMessageID update: %v", err)
	}
	got, err = s.GetMessage(id)
	if err != nil {
		t.Fatalf("GetMessage after update: %v", err)
	}
	if len(got.ReplyTo) != 1 || got.ReplyTo[0].Address != "updated@example.com" {
		t.Fatalf("updated ReplyTo = %+v", got.ReplyTo)
	}
}

func TestMigrateAddsReplyToColumn(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := s.db.Exec(`ALTER TABLE messages DROP COLUMN reply_to`); err != nil {
		t.Fatalf("DROP COLUMN reply_to: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	s2, err := Open(dir)
	if err != nil {
		t.Fatalf("re-Open after dropping reply_to: %v", err)
	}
	defer s2.Close()

	acctID := createAccount(t, s2, "alice@example.com")
	mbID := createMailbox(t, s2, acctID, "INBOX")
	m := testMessage(acctID, mbID, 1, "Migrated")
	m.ReplyTo = []Address{{Address: "migrated@example.com"}}
	id, err := s2.UpsertMessageID(m)
	if err != nil {
		t.Fatalf("UpsertMessageID after migrate: %v", err)
	}
	got, err := s2.GetMessage(id)
	if err != nil {
		t.Fatalf("GetMessage after migrate: %v", err)
	}
	if len(got.ReplyTo) != 1 || got.ReplyTo[0].Address != "migrated@example.com" {
		t.Fatalf("ReplyTo after migrate = %+v", got.ReplyTo)
	}
}

func TestContacts(t *testing.T) {
	s := newTestStore(t)
	acct := createAccount(t, s, "me@example.com")
	box := createMailbox(t, s, acct, "INBOX")

	add := func(uid uint32, date int64, from, to, cc []Address) {
		t.Helper()
		m := testMessage(acct, box, uid, "contact seed")
		m.Date = date
		m.From = from
		m.To = to
		m.Cc = cc
		if err := s.UpsertMessage(m); err != nil {
			t.Fatalf("UpsertMessage: %v", err)
		}
	}

	anna := Address{Name: "Anna", Address: "anna@example.com"}
	annChen := Address{Name: "Ann Chen", Address: "achen@corp.example"}
	joanne := Address{Name: "Joanne", Address: "joanne@example.com"}
	xavier := Address{Name: "Xavier", Address: "xavier@example.com"}
	me := Address{Address: "me@example.com"}

	// Anna appears in From, To and Cc of one message; she must count once.
	add(1, 100, []Address{anna}, []Address{me}, []Address{anna})
	add(2, 400, []Address{me}, []Address{annChen}, nil)
	add(3, 500, []Address{joanne}, []Address{me}, nil)
	add(4, 600, []Address{joanne}, []Address{me}, nil)
	add(5, 700, []Address{joanne}, []Address{me}, nil)
	// Xavier only rides along on a message that matched through Joanne.
	add(6, 800, []Address{xavier}, []Address{joanne}, nil)

	// Ann Chen and Anna both prefix-match and appear once each, so recency
	// orders them; Joanne matches by substring only and ranks after them
	// despite appearing most often.
	want := []Contact{
		{Name: "Ann Chen", Address: "achen@corp.example"},
		{Name: "Anna", Address: "anna@example.com"},
		{Name: "Joanne", Address: "joanne@example.com"},
	}
	got, err := s.Contacts("ann", 8)
	if err != nil {
		t.Fatalf("Contacts: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Contacts(ann) = %+v, want %+v", got, want)
	}

	if got, _ := s.Contacts("ANN", 2); len(got) != 2 {
		t.Fatalf("limit 2 returned %d contacts", len(got))
	}
	if got, _ := s.Contacts("ann", 500); len(got) != 3 {
		t.Fatalf("large limit returned %d contacts", len(got))
	}
	if got, _ := s.Contacts("  ", 8); len(got) != 0 {
		t.Fatalf("empty q returned %+v", got)
	}
	if got, _ := s.Contacts("nobody", 8); len(got) != 0 {
		t.Fatalf("no matches returned %+v", got)
	}
}

func TestAccountSignature(t *testing.T) {
	s := newTestStore(t)
	id := createAccount(t, s, "sig@example.com")
	if err := s.UpdateAccountSignature(id, "Best,\nSig"); err != nil {
		t.Fatalf("UpdateAccountSignature: %v", err)
	}
	a, err := s.GetAccount(id)
	if err != nil {
		t.Fatalf("GetAccount: %v", err)
	}
	if a.Signature != "Best,\nSig" {
		t.Fatalf("signature = %q", a.Signature)
	}
	if err := s.UpdateAccountSignature(99999, "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing account err = %v", err)
	}
}

func TestQueryThreadsGroupingAndPaging(t *testing.T) {
	s := newTestStore(t)
	acct := createAccount(t, s, "threads@example.com")
	box := createMailbox(t, s, acct, "INBOX")

	newMsg := func(uid uint32, subject string, date int64) *Message {
		m := testMessage(acct, box, uid, subject)
		m.MessageID = fmt.Sprintf("msg-%d@example.com", uid)
		m.Date = date
		return m
	}
	upsert := func(m *Message) int64 {
		t.Helper()
		id, err := s.UpsertMessageID(m)
		if err != nil {
			t.Fatalf("UpsertMessageID(uid %d): %v", m.UID, err)
		}
		return id
	}

	// Legacy row synced before thread keys existed: its own uid-based thread.
	legacy := newMsg(5, "Legacy", 400)
	legacy.MessageID = ""
	legacy.Seen = true
	legacyID := upsert(legacy)

	other := newMsg(4, "Other", 300)
	other.Seen = true
	other.ThreadKey = other.MessageID
	upsert(other)

	root := newMsg(1, "Hello", 100)
	root.Seen = true
	root.ThreadKey = root.MessageID
	upsert(root)

	reply := newMsg(2, "Re: Hello", 200)
	reply.Seen = true
	reply.InReplyTo = root.MessageID
	reply.References = []string{root.MessageID}
	reply.ThreadKey = root.MessageID
	upsert(reply)

	reply2 := newMsg(3, "Re: Hello again", 250)
	reply2.InReplyTo = reply.MessageID
	reply2.References = []string{root.MessageID, reply.MessageID}
	reply2.ThreadKey = root.MessageID
	upsert(reply2)

	threads, err := s.QueryThreads(box, ListOptions{})
	if err != nil {
		t.Fatalf("QueryThreads: %v", err)
	}
	if len(threads) != 3 {
		t.Fatalf("len(threads) = %d, want 3: %+v", len(threads), threads)
	}
	if want := fmt.Sprintf("uid:%d", legacyID); threads[0].ThreadKey != want || threads[0].Count != 1 || threads[0].LatestDate != 400 {
		t.Fatalf("thread[0] = %+v, want key %q count 1 latest 400", threads[0], want)
	}
	if threads[1].ThreadKey != other.MessageID || threads[1].Count != 1 || threads[1].LatestDate != 300 {
		t.Fatalf("thread[1] = %+v, want %q count 1 latest 300", threads[1], other.MessageID)
	}
	tr := threads[2]
	if tr.ThreadKey != root.MessageID || tr.Count != 3 || tr.Unread != 1 || tr.LatestDate != 250 {
		t.Fatalf("root thread = %+v, want %q count 3 unread 1 latest 250", tr, root.MessageID)
	}
	if tr.Subject != "Re: Hello again" {
		t.Fatalf("thread subject = %q, want newest message subject", tr.Subject)
	}
	if len(tr.Messages) != 3 {
		t.Fatalf("len(messages) = %d, want 3", len(tr.Messages))
	}
	if tr.Messages[0].UID != 1 || tr.Messages[1].UID != 2 || tr.Messages[2].UID != 3 {
		t.Fatalf("messages not oldest-first: uids %d %d %d", tr.Messages[0].UID, tr.Messages[1].UID, tr.Messages[2].UID)
	}
	if got := tr.Messages[2]; got.InReplyTo != reply.MessageID || !reflect.DeepEqual(got.References, []string{root.MessageID, reply.MessageID}) {
		t.Fatalf("thread headers = %q %v", got.InReplyTo, got.References)
	}

	page, err := s.QueryThreads(box, ListOptions{Limit: 2})
	if err != nil {
		t.Fatalf("QueryThreads page 1: %v", err)
	}
	if len(page) != 2 || page[0].LatestDate != 400 || page[1].LatestDate != 300 {
		t.Fatalf("page 1 = %+v", page)
	}
	page, err = s.QueryThreads(box, ListOptions{Limit: 2, Offset: 2})
	if err != nil {
		t.Fatalf("QueryThreads page 2: %v", err)
	}
	if len(page) != 1 || page[0].ThreadKey != root.MessageID {
		t.Fatalf("page 2 = %+v", page)
	}

	unseen, err := s.QueryThreads(box, ListOptions{UnseenOnly: true})
	if err != nil {
		t.Fatalf("QueryThreads unseen: %v", err)
	}
	if len(unseen) != 1 || unseen[0].ThreadKey != root.MessageID || unseen[0].Count != 1 || unseen[0].Unread != 1 {
		t.Fatalf("unseen threads = %+v", unseen)
	}
}

func TestThreadKeyLookupAndBackfill(t *testing.T) {
	s := newTestStore(t)
	acct := createAccount(t, s, "backfill@example.com")
	box := createMailbox(t, s, acct, "INBOX")

	root := testMessage(acct, box, 1, "Root")
	root.MessageID = "root@example.com"
	root.ThreadKey = root.MessageID
	if _, err := s.UpsertMessageID(root); err != nil {
		t.Fatalf("UpsertMessageID(root): %v", err)
	}

	late := testMessage(acct, box, 2, "Re: Root")
	late.MessageID = "late@example.com"
	late.Date = 200
	lateID, err := s.UpsertMessageID(late)
	if err != nil {
		t.Fatalf("UpsertMessageID(late): %v", err)
	}

	if key, found, err := s.GetThreadKeyForMessageID(acct, "root@example.com"); err != nil || !found || key != "root@example.com" {
		t.Fatalf("lookup root = %q %v %v", key, found, err)
	}
	for _, id := range []string{"late@example.com", "missing@example.com", ""} {
		if _, found, err := s.GetThreadKeyForMessageID(acct, id); err != nil || found {
			t.Fatalf("lookup %q = found %v err %v, want not found", id, found, err)
		}
	}

	if err := s.UpdateMessageThreadHeaders(lateID, "root@example.com", []string{"root@example.com"}, "root@example.com"); err != nil {
		t.Fatalf("UpdateMessageThreadHeaders: %v", err)
	}
	if key, found, err := s.GetThreadKeyForMessageID(acct, "late@example.com"); err != nil || !found || key != "root@example.com" {
		t.Fatalf("lookup after backfill = %q %v %v", key, found, err)
	}
	threads, err := s.QueryThreads(box, ListOptions{})
	if err != nil {
		t.Fatalf("QueryThreads: %v", err)
	}
	if len(threads) != 1 || threads[0].Count != 2 {
		t.Fatalf("threads after backfill = %+v", threads)
	}
	m, err := s.GetMessage(lateID)
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	if m.InReplyTo != "root@example.com" || !reflect.DeepEqual(m.References, []string{"root@example.com"}) {
		t.Fatalf("backfilled headers = %q %v", m.InReplyTo, m.References)
	}

	// An empty key keeps the existing one.
	if err := s.UpdateMessageThreadHeaders(lateID, "", nil, ""); err != nil {
		t.Fatalf("UpdateMessageThreadHeaders empty: %v", err)
	}
	if key, found, err := s.GetThreadKeyForMessageID(acct, "late@example.com"); err != nil || !found || key != "root@example.com" {
		t.Fatalf("key after empty update = %q %v %v", key, found, err)
	}
}

func TestUpsertPreservesThreadFields(t *testing.T) {
	s := newTestStore(t)
	acct := createAccount(t, s, "upsert@example.com")
	box := createMailbox(t, s, acct, "INBOX")

	m := testMessage(acct, box, 1, "Hi")
	m.MessageID = "a@example.com"
	m.ThreadKey = "a@example.com"
	m.References = []string{"p@example.com"}
	if _, err := s.UpsertMessageID(m); err != nil {
		t.Fatalf("UpsertMessageID: %v", err)
	}

	// A later metadata-only refresh carries no thread data; existing values win.
	refresh := testMessage(acct, box, 1, "Hi")
	refresh.MessageID = "a@example.com"
	if _, err := s.UpsertMessageID(refresh); err != nil {
		t.Fatalf("UpsertMessageID(refresh): %v", err)
	}
	got := getByUID(t, s, box, 1)
	if got.ThreadKey != "a@example.com" || !reflect.DeepEqual(got.References, []string{"p@example.com"}) {
		t.Fatalf("after refresh: key %q refs %v", got.ThreadKey, got.References)
	}

	// New non-empty references overwrite; the existing thread key is kept.
	refresh.References = []string{"q@example.com"}
	refresh.ThreadKey = "other-key"
	if _, err := s.UpsertMessageID(refresh); err != nil {
		t.Fatalf("UpsertMessageID(new refs): %v", err)
	}
	got = getByUID(t, s, box, 1)
	if got.ThreadKey != "a@example.com" || !reflect.DeepEqual(got.References, []string{"q@example.com"}) {
		t.Fatalf("after new refs: key %q refs %v", got.ThreadKey, got.References)
	}
}

func TestMigrateAddsThreadColumns(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	// Simulate a database created before thread support existed.
	for _, stmt := range []string{
		`DROP INDEX idx_messages_thread`,
		`DROP INDEX idx_messages_account_msgid`,
		`ALTER TABLE messages DROP COLUMN in_reply_to`,
		`ALTER TABLE messages DROP COLUMN references_json`,
		`ALTER TABLE messages DROP COLUMN thread_key`,
	} {
		if _, err := s.db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	s2, err := Open(dir)
	if err != nil {
		t.Fatalf("re-Open after dropping thread columns: %v", err)
	}
	defer s2.Close()

	acctID := createAccount(t, s2, "threads@example.com")
	mbID := createMailbox(t, s2, acctID, "INBOX")
	m := testMessage(acctID, mbID, 1, "Migrated thread")
	m.MessageID = "migrated@example.com"
	m.InReplyTo = "parent@example.com"
	m.References = []string{"root@example.com", "parent@example.com"}
	m.ThreadKey = "root@example.com"
	id, err := s2.UpsertMessageID(m)
	if err != nil {
		t.Fatalf("UpsertMessageID after migrate: %v", err)
	}
	got, err := s2.GetMessage(id)
	if err != nil {
		t.Fatalf("GetMessage after migrate: %v", err)
	}
	if got.InReplyTo != m.InReplyTo || !reflect.DeepEqual(got.References, m.References) || got.ThreadKey != m.ThreadKey {
		t.Fatalf("migrated headers = %q %v %q", got.InReplyTo, got.References, got.ThreadKey)
	}
}

func TestSecretSettingRoundTrip(t *testing.T) {
	s := newTestStore(t)

	if got, err := s.SecretSetting("proxyPassword"); err != nil || got != "" {
		t.Fatalf("SecretSetting on missing key = %q, %v; want \"\", nil", got, err)
	}

	const secret = "s3cret-proxy-pw"
	if err := s.SetSecretSetting("proxyPassword", secret); err != nil {
		t.Fatalf("SetSecretSetting: %v", err)
	}
	got, err := s.SecretSetting("proxyPassword")
	if err != nil {
		t.Fatalf("SecretSetting: %v", err)
	}
	if got != secret {
		t.Fatalf("SecretSetting = %q, want %q", got, secret)
	}

	var enc []byte
	if err := s.db.QueryRow(`SELECT value FROM settings_secret WHERE key='proxyPassword'`).Scan(&enc); err != nil {
		t.Fatalf("query settings_secret: %v", err)
	}
	if strings.Contains(string(enc), secret) {
		t.Fatal("secret stored in plaintext")
	}

	// Secrets must never surface through the plaintext settings map.
	settings, err := s.Settings()
	if err != nil {
		t.Fatalf("Settings: %v", err)
	}
	if _, ok := settings["proxyPassword"]; ok {
		t.Fatal("proxyPassword leaked into the settings map")
	}

	if err := s.DeleteSecretSetting("proxyPassword"); err != nil {
		t.Fatalf("DeleteSecretSetting: %v", err)
	}
	if got, err := s.SecretSetting("proxyPassword"); err != nil || got != "" {
		t.Fatalf("SecretSetting after delete = %q, %v; want \"\", nil", got, err)
	}
}

func TestUpdateSettingsAndSecret(t *testing.T) {
	s := newTestStore(t)

	pw := "first"
	if err := s.UpdateSettingsAndSecret(map[string]string{"proxyHost": "127.0.0.1"}, "proxyPassword", &pw); err != nil {
		t.Fatalf("UpdateSettingsAndSecret: %v", err)
	}
	if got, _ := s.SecretSetting("proxyPassword"); got != pw {
		t.Fatalf("secret = %q, want %q", got, pw)
	}
	if got, _ := s.Settings(); got["proxyHost"] != "127.0.0.1" {
		t.Fatalf("proxyHost = %q", got["proxyHost"])
	}

	// nil leaves the secret alone.
	if err := s.UpdateSettingsAndSecret(map[string]string{"proxyHost": "10.0.0.1"}, "proxyPassword", nil); err != nil {
		t.Fatalf("UpdateSettingsAndSecret(nil secret): %v", err)
	}
	if got, _ := s.SecretSetting("proxyPassword"); got != pw {
		t.Fatalf("secret changed on nil update = %q", got)
	}

	// An empty string clears it.
	empty := ""
	if err := s.UpdateSettingsAndSecret(nil, "proxyPassword", &empty); err != nil {
		t.Fatalf("UpdateSettingsAndSecret(empty secret): %v", err)
	}
	if got, _ := s.SecretSetting("proxyPassword"); got != "" {
		t.Fatalf("secret after clear = %q, want \"\"", got)
	}
}

// A secret write that fails must leave the settings table untouched.
func TestUpdateSettingsAndSecretIsAtomic(t *testing.T) {
	s := newTestStore(t)
	if err := s.UpdateSettings(map[string]string{"proxyHost": "before"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if _, err := s.db.Exec(`DROP TABLE settings_secret`); err != nil {
		t.Fatalf("drop settings_secret: %v", err)
	}

	pw := "pw"
	if err := s.UpdateSettingsAndSecret(map[string]string{"proxyHost": "after"}, "proxyPassword", &pw); err == nil {
		t.Fatal("UpdateSettingsAndSecret succeeded with a missing settings_secret table")
	}
	got, err := s.Settings()
	if err != nil {
		t.Fatalf("Settings: %v", err)
	}
	if got["proxyHost"] != "before" {
		t.Fatalf("proxyHost = %q, want %q (partial commit)", got["proxyHost"], "before")
	}
}
