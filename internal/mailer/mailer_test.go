package mailer

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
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
