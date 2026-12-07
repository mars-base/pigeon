package mailer

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	gomail "github.com/wneessen/go-mail"

	"github.com/mars-base/pigeon/internal/store"
)

func crlf(lines ...string) string {
	return strings.Join(lines, "\r\n")
}

func TestParseRawMultipart(t *testing.T) {
	raw := crlf(
		"From: Alice <alice@example.com>",
		"To: Bob <bob@example.com>",
		"Subject: Test message",
		"MIME-Version: 1.0",
		`Content-Type: multipart/mixed; boundary="outer"`,
		"",
		"--outer",
		`Content-Type: multipart/alternative; boundary="inner"`,
		"",
		"--inner",
		"Content-Type: text/plain; charset=utf-8",
		"Content-Transfer-Encoding: quoted-printable",
		"",
		"Hello =E4=B8=96=E7=95=8C, this is the plain part.",
		"--inner",
		"Content-Type: text/html; charset=utf-8",
		"",
		"<html><body><p>Hello <b>HTML</b> world</p></body></html>",
		"--inner--",
		"--outer",
		`Content-Type: application/pdf; name="doc.pdf"`,
		`Content-Disposition: attachment; filename="doc.pdf"`,
		"Content-Transfer-Encoding: base64",
		"",
		"JVBERi0xLjQK",
		"--outer--",
		"",
	)

	got := parseRaw([]byte(raw))
	if !strings.Contains(got.Text, "Hello 世界") {
		t.Fatalf("text = %q, want decoded UTF-8 plain part", got.Text)
	}
	if !strings.Contains(got.HTML, "<b>HTML</b>") {
		t.Fatalf("html = %q, want raw HTML part", got.HTML)
	}
	if !got.HasAttachments {
		t.Fatal("HasAttachments = false, want true")
	}
	if !strings.HasPrefix(got.Snippet, "Hello 世界") {
		t.Fatalf("snippet = %q, want plain text prefix", got.Snippet)
	}
}

func TestParseRawHTMLOnly(t *testing.T) {
	raw := crlf(
		"From: Alice <alice@example.com>",
		"Subject: HTML only",
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=utf-8",
		"",
		"<html><head><style>p{color:red}</style><script>alert('x')</script></head>",
		"<body><p>Important   notice</p></body></html>",
		"",
	)

	got := parseRaw([]byte(raw))
	if !strings.Contains(got.HTML, "Important") {
		t.Fatalf("html = %q, want HTML body", got.HTML)
	}
	if got.Text == "" {
		t.Fatal("text is empty, want text derived from HTML")
	}
	if strings.Contains(got.Snippet, "alert") || strings.Contains(got.Snippet, "color:red") {
		t.Fatalf("snippet = %q, want script/style stripped", got.Snippet)
	}
	if !strings.Contains(got.Snippet, "Important notice") {
		t.Fatalf("snippet = %q, want collapsed whitespace text", got.Snippet)
	}
	if got.HasAttachments {
		t.Fatal("HasAttachments = true, want false")
	}
}

func TestParseRawInvalid(t *testing.T) {
	got := parseRaw([]byte("this is not a mime message"))
	if got.Text != "" || got.HTML != "" || got.Snippet != "" || got.HasAttachments {
		t.Fatalf("parseRaw(invalid) = %+v, want zero value", got)
	}
}

func TestNewestUncachedUIDs(t *testing.T) {
	cached := map[uint32]struct{}{7: {}, 9: {}}

	got := newestUncachedUIDs([]imap.UID{5, 3, 9, 7, 1}, cached, 10)
	if want := []imap.UID{1, 3, 5}; !slices.Equal(got, want) {
		t.Fatalf("newestUncachedUIDs = %v; want %v", got, want)
	}

	// A limit smaller than the uncached set keeps the newest UIDs.
	got = newestUncachedUIDs([]imap.UID{5, 3, 9, 7, 1}, cached, 2)
	if want := []imap.UID{3, 5}; !slices.Equal(got, want) {
		t.Fatalf("newestUncachedUIDs(limit=2) = %v; want %v", got, want)
	}

	if got := newestUncachedUIDs([]imap.UID{7, 9}, cached, 5); len(got) != 0 {
		t.Fatalf("newestUncachedUIDs(all cached) = %v; want empty", got)
	}
	if got := newestUncachedUIDs(nil, cached, 5); len(got) != 0 {
		t.Fatalf("newestUncachedUIDs(nil) = %v; want empty", got)
	}
	if got := newestUncachedUIDs([]imap.UID{1}, cached, 0); len(got) != 0 {
		t.Fatalf("newestUncachedUIDs(limit=0) = %v; want empty", got)
	}
}

func TestStartOfDay(t *testing.T) {
	loc := time.UTC
	got := startOfDay(time.Date(2026, 12, 2, 15, 30, 45, 0, loc))
	want := time.Date(2026, 12, 2, 0, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("startOfDay = %v; want %v", got, want)
	}
}

func TestUnquoteDisplayName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Kitty", "Kitty"},
		{`"Kitty"`, "Kitty"},
		{`"Dw Wang"`, "Dw Wang"},
		{`"Kitty \"Admin\""`, `Kitty "Admin"`},
		{`"Kitty" "Admin"`, `"Kitty" "Admin"`},
		{`Kitty "Admin"`, `Kitty "Admin"`},
		{`"unbalanced`, `"unbalanced`},
		{`""`, ""},
	}
	for _, c := range cases {
		if got := unquoteDisplayName(c.in); got != c.want {
			t.Errorf("unquoteDisplayName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestAttachFiles(t *testing.T) {
	newMsg := func() *gomail.Msg {
		msg := gomail.NewMsg()
		if err := msg.From("sender@example.com"); err != nil {
			t.Fatalf("From: %v", err)
		}
		if err := msg.To("rcpt@example.com"); err != nil {
			t.Fatalf("To: %v", err)
		}
		msg.Subject("with attachment")
		msg.SetBodyString(gomail.TypeTextPlain, "see attached")
		return msg
	}

	msg := newMsg()
	err := attachFiles(msg, []Attachment{{
		Filename:    "notes.txt",
		ContentType: "text/plain",
		Content:     "aGVsbG8gYXR0YWNobWVudA==", // "hello attachment"
	}})
	if err != nil {
		t.Fatalf("attachFiles: %v", err)
	}
	var raw bytes.Buffer
	if _, err := msg.WriteTo(&raw); err != nil {
		t.Fatalf("WriteTo: %v", err)
	}
	dump := raw.String()
	for _, want := range []string{"notes.txt", "text/plain", "multipart/mixed", "aGVsbG8gYXR0YWNobWVudA"} {
		if !strings.Contains(dump, want) {
			t.Fatalf("serialized message missing %q:\n%s", want, dump)
		}
	}

	filenameOnly := newMsg()
	if err := attachFiles(filenameOnly, []Attachment{{Filename: "raw.bin", Content: "AAECAwQ="}}); err != nil {
		t.Fatalf("attachFiles without contentType: %v", err)
	}

	cases := []struct {
		name string
		att  Attachment
	}{
		{"empty filename", Attachment{Content: "AA=="}},
		{"crlf filename", Attachment{Filename: "evil\r\nX: y", Content: "AA=="}},
		{"bad base64", Attachment{Filename: "a.txt", Content: "not base64!"}},
		{"bad content type", Attachment{Filename: "a.txt", ContentType: "text/plain; ;", Content: "AA=="}},
		{"oversize payload", Attachment{Filename: "big.bin", Content: strings.Repeat("A", base64.StdEncoding.EncodedLen(maxSendAttachmentBytes+1))}},
	}
	for _, c := range cases {
		err := attachFiles(newMsg(), []Attachment{c.att})
		if err == nil {
			t.Errorf("%s: attachFiles accepted invalid attachment", c.name)
			continue
		}
		if !errors.Is(err, ErrInvalidSendRequest) {
			t.Errorf("%s: error %v is not ErrInvalidSendRequest", c.name, err)
		}
	}
}

func TestMessageFromFetchReplyTo(t *testing.T) {
	acct := &store.Account{ID: 1}
	buf := &imapclient.FetchMessageBuffer{
		UID: 42,
		Envelope: &imap.Envelope{
			Subject:   "Need help",
			MessageID: "msg-42@example.com",
			From:      []imap.Address{{Name: "Bot", Mailbox: "noreply", Host: "example.com"}},
			ReplyTo:   []imap.Address{{Name: "Human", Mailbox: "support", Host: "example.com"}},
		},
	}
	msg, _ := messageFromFetch(acct, 7, buf, nil)
	if len(msg.ReplyTo) != 1 || msg.ReplyTo[0].Address != "support@example.com" || msg.ReplyTo[0].Name != "Human" {
		t.Fatalf("ReplyTo = %+v, want support@example.com (Human)", msg.ReplyTo)
	}
}

func TestTLSConfigForHost(t *testing.T) {
	cases := []struct {
		host string
		want string
	}{
		{"imap.corp.netease.com", "corp.netease.com"},
		{"SMTP.CORP.NETEASE.COM", "corp.netease.com"},
		{"imap.gmail.com", "imap.gmail.com"},
	}
	for _, c := range cases {
		cfg := tlsConfigForHost(c.host)
		if cfg.ServerName != c.want {
			t.Errorf("tlsConfigForHost(%q).ServerName = %q, want %q", c.host, cfg.ServerName, c.want)
		}
		if cfg.InsecureSkipVerify {
			t.Errorf("tlsConfigForHost(%q) unexpectedly disabled verification", c.host)
		}
	}
}

func TestHasStringAttr(t *testing.T) {
	attrs := []string{`\Inbox`, `\Trash`}
	if !hasStringAttr(attrs, `\trash`) {
		t.Fatal("case-insensitive match failed")
	}
	if hasStringAttr(attrs, `\Sent`) {
		t.Fatal("unexpected match for \\Sent")
	}
	if hasStringAttr(nil, `\Trash`) {
		t.Fatal("nil attrs matched")
	}
}

func TestFindTrashPathUsesCachedAttrs(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	acctID, err := st.CreateAccount(&store.Account{
		Name: "trash", Email: "trash@example.com", Username: "trash@example.com",
		IMAPHost: "imap.example.com", IMAPPort: 993, IMAPSecurity: "tls",
		SMTPHost: "smtp.example.com", SMTPPort: 465, SMTPSecurity: "tls", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	if _, err := st.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "INBOX", Path: "INBOX"}); err != nil {
		t.Fatalf("UpsertMailbox(INBOX): %v", err)
	}
	if _, err := st.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "Trash", Path: "Deleted Items", Attrs: []string{`\trash`}}); err != nil {
		t.Fatalf("UpsertMailbox(Trash): %v", err)
	}
	svc := New(st, slog.New(slog.NewTextHandler(io.Discard, nil)))
	// A nil client is fine here: the cached \Trash attr short-circuits the live LIST.
	path, err := svc.findTrashPath(nil, acctID)
	if err != nil {
		t.Fatalf("findTrashPath: %v", err)
	}
	if path != "Deleted Items" {
		t.Fatalf("findTrashPath = %q, want %q", path, "Deleted Items")
	}
}

func TestFindDraftsPathUsesCachedAttrs(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	acctID, err := st.CreateAccount(&store.Account{
		Name: "drafts", Email: "drafts@example.com", Username: "drafts@example.com",
		IMAPHost: "imap.example.com", IMAPPort: 993, IMAPSecurity: "tls",
		SMTPHost: "smtp.example.com", SMTPPort: 465, SMTPSecurity: "tls", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	if _, err := st.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "INBOX", Path: "INBOX"}); err != nil {
		t.Fatalf("UpsertMailbox(INBOX): %v", err)
	}
	if _, err := st.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "草稿箱", Path: "Drafts", Attrs: []string{`\drafts`}}); err != nil {
		t.Fatalf("UpsertMailbox(Drafts): %v", err)
	}
	svc := New(st, slog.New(slog.NewTextHandler(io.Discard, nil)))
	// Cached attrs short-circuit the live LIST, so the nil client is never used.
	path, err := svc.findDraftsPath(nil, acctID)
	if err != nil {
		t.Fatalf("findDraftsPath: %v", err)
	}
	if path != "Drafts" {
		t.Fatalf("findDraftsPath = %q, want %q", path, "Drafts")
	}
}

func TestBuildOutboundMessage(t *testing.T) {
	acct := &store.Account{Name: "Alice", Email: "alice@example.com"}
	msg, messageID, err := buildOutboundMessage(acct, SendRequest{
		To:        []string{"bob@example.com"},
		Cc:        []string{"carol@example.com"},
		Bcc:       []string{"dave@example.com"},
		Subject:   "Quarterly report",
		Text:      "plain body",
		HTML:      "<p>html body</p>",
		InReplyTo: "<thread-1@example.com>",
	})
	if err != nil {
		t.Fatalf("buildOutboundMessage: %v", err)
	}
	if !strings.HasSuffix(messageID, "@example.com") {
		t.Fatalf("messageID = %q, want domain suffix @example.com", messageID)
	}
	if strings.ContainsAny(messageID, "<> ") {
		t.Fatalf("messageID = %q, want raw id without brackets", messageID)
	}
	var raw bytes.Buffer
	if _, err := msg.WriteTo(&raw); err != nil {
		t.Fatalf("WriteTo: %v", err)
	}
	dump := raw.String()
	for _, want := range []string{
		`From: "Alice" <alice@example.com>`,
		"To: <bob@example.com>",
		"Cc: <carol@example.com>",
		"Subject: Quarterly report",
		"text/plain",
		"text/html",
		"In-Reply-To: <thread-1@example.com>",
		"References: <thread-1@example.com>",
		"Message-ID: <" + messageID + ">",
	} {
		if !strings.Contains(dump, want) {
			t.Fatalf("serialized message missing %q:\n%s", want, dump)
		}
	}
	// go-mail keeps Bcc out of the serialized message; it only feeds the SMTP
	// envelope, so saved drafts never expose blind recipients.
	if strings.Contains(dump, "dave@example.com") {
		t.Fatalf("serialized message leaks Bcc recipient:\n%s", dump)
	}
}

func TestBuildOutboundMessageNoNameAndErrors(t *testing.T) {
	msg, _, err := buildOutboundMessage(&store.Account{Email: "bare@example.com"}, SendRequest{
		To: []string{"bob@example.com"}, Subject: "s", Text: "t",
	})
	if err != nil {
		t.Fatalf("buildOutboundMessage without name: %v", err)
	}
	var raw bytes.Buffer
	if _, err := msg.WriteTo(&raw); err != nil {
		t.Fatalf("WriteTo: %v", err)
	}
	if !strings.Contains(raw.String(), "From: <bare@example.com>") {
		t.Fatalf("missing bare From header:\n%s", raw.String())
	}

	if _, _, err := buildOutboundMessage(&store.Account{Email: "bare@example.com"}, SendRequest{
		To: []string{"not-an-address"}, Text: "t",
	}); err == nil {
		t.Fatal("invalid To address accepted")
	}

	if _, _, err := buildOutboundMessage(&store.Account{Email: "bare@example.com"}, SendRequest{
		Text:        "t",
		Attachments: []Attachment{{Filename: "a.txt", Content: "not base64!"}},
	}); !errors.Is(err, ErrInvalidSendRequest) {
		t.Fatalf("invalid attachment error = %v, want ErrInvalidSendRequest", err)
	}
}

func TestParseMessageIDs(t *testing.T) {
	cases := []struct {
		header string
		want   []string
	}{
		{"<a@example.com> <b@example.com>", []string{"a@example.com", "b@example.com"}},
		{"a@example.com b@example.com", []string{"a@example.com", "b@example.com"}},
		{"  <a@example.com>\r\n <b@example.com>  ", []string{"a@example.com", "b@example.com"}},
		{"", nil},
		{"   ", nil},
	}
	for _, c := range cases {
		if got := parseMessageIDs(c.header); !slices.Equal(got, c.want) {
			t.Errorf("parseMessageIDs(%q) = %v, want %v", c.header, got, c.want)
		}
	}
}

func TestNormalizeSubject(t *testing.T) {
	cases := []struct{ subject, want string }{
		{"Re: Hello World", "hello world"},
		{"RE: Fwd: Hello", "hello"},
		{"回复：Re:  Foo   Bar", "foo bar"},
		{"转发: 测试邮件", "测试邮件"},
		{"Plain Subject", "plain subject"},
		{"", ""},
	}
	for _, c := range cases {
		if got := normalizeSubject(c.subject); got != c.want {
			t.Errorf("normalizeSubject(%q) = %q, want %q", c.subject, got, c.want)
		}
	}
}

func TestRawThreadHeaders(t *testing.T) {
	raw := []byte(crlf(
		"From: Alice <alice@example.com>",
		"In-Reply-To: <parent@example.com>",
		"References: <root@example.com> <parent@example.com>",
		"Subject: Re: Test",
		"",
		"body",
	))
	inReplyTo, refs := rawThreadHeaders(raw)
	if inReplyTo != "parent@example.com" {
		t.Fatalf("InReplyTo = %q", inReplyTo)
	}
	if want := []string{"root@example.com", "parent@example.com"}; !slices.Equal(refs, want) {
		t.Fatalf("References = %v, want %v", refs, want)
	}
	if inReplyTo, refs := rawThreadHeaders([]byte("not a message")); inReplyTo != "" || refs != nil {
		t.Fatalf("garbage raw = %q %v", inReplyTo, refs)
	}
}

func TestResolveThreadKey(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	acctID, err := st.CreateAccount(&store.Account{
		Name: "thread", Email: "thread@example.com", Username: "thread@example.com",
		IMAPHost: "imap.example.com", IMAPPort: 993, IMAPSecurity: "tls",
		SMTPHost: "smtp.example.com", SMTPPort: 465, SMTPSecurity: "tls", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	boxID, err := st.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "INBOX", Path: "INBOX"})
	if err != nil {
		t.Fatalf("UpsertMailbox: %v", err)
	}
	ancestor := &store.Message{AccountID: acctID, MailboxID: boxID, UID: 1, Subject: "Root",
		MessageID: "root@example.com", ThreadKey: "root@example.com"}
	if _, err := st.UpsertMessageID(ancestor); err != nil {
		t.Fatalf("UpsertMessageID: %v", err)
	}
	svc := New(st, slog.New(slog.NewTextHandler(io.Discard, nil)))

	cases := []struct {
		name string
		msg  store.Message
		want string
	}{
		{"cached reference", store.Message{References: []string{"missing@example.com", "root@example.com"}}, "root@example.com"},
		{"cached in-reply-to", store.Message{References: []string{"missing@example.com"}, InReplyTo: "root@example.com"}, "root@example.com"},
		{"root reference", store.Message{References: []string{"r0@example.com", "r1@example.com"}, InReplyTo: "i@example.com"}, "r0@example.com"},
		{"in-reply-to", store.Message{InReplyTo: "i@example.com"}, "i@example.com"},
		{"own message id", store.Message{MessageID: "self@example.com"}, "self@example.com"},
		{"subject fallback", store.Message{Subject: "Re: Fwd:  Hello  World"}, "subj:hello world"},
		{"no identifiers", store.Message{Subject: "  "}, ""},
	}
	for _, c := range cases {
		got, err := svc.resolveThreadKey(acctID, &c.msg)
		if err != nil {
			t.Errorf("%s: resolveThreadKey: %v", c.name, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: key = %q, want %q", c.name, got, c.want)
		}
	}
}
