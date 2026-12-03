package detect

import (
	"context"
	"testing"
)

func stubProbe(live map[string]bool) func(context.Context, string, int, func(string) bool) bool {
	return func(_ context.Context, host string, _ int, _ func(string) bool) bool {
		return live[host]
	}
}

func TestPickHost(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name     string
		live     map[string]bool
		expected string
	}{
		{"conventional host reachable", map[string]bool{"imap.example.com": true}, "imap.example.com"},
		{"both reachable", map[string]bool{"imap.example.com": true, "example.com": true}, "imap.example.com"},
		{"bare domain only", map[string]bool{"example.com": true}, "example.com"},
		{"none reachable", map[string]bool{}, "imap.example.com"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := pickHost(ctx, stubProbe(c.live), "imap.example.com", "example.com", 993, imapBanner)
			if got != c.expected {
				t.Fatalf("pickHost = %q, want %q", got, c.expected)
			}
		})
	}
}

func TestBanners(t *testing.T) {
	if !imapBanner("* OK Coremail IMap Server Ready\r\n") {
		t.Error("imapBanner rejected a valid IMAP greeting")
	}
	if !imapBanner("* PREAUTH welcome\r\n") {
		t.Error("imapBanner rejected a PREAUTH greeting")
	}
	if imapBanner("220 smtp.example.com ESMTP\r\n") {
		t.Error("imapBanner accepted an SMTP greeting")
	}
	if !smtpBanner("220 smtp.example.com ESMTP\r\n") {
		t.Error("smtpBanner rejected a valid SMTP greeting")
	}
	if smtpBanner("* OK IMAP ready\r\n") {
		t.Error("smtpBanner accepted an IMAP greeting")
	}
}

func TestDetectCorpNetease(t *testing.T) {
	// Canceled context ensures no network probe or DNS fallback is attempted.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, err := Detect(ctx, "Alice <alice@CORP.NETEASE.COM>")
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if res.Source != "domain" || res.Provider != "corp.netease.com" {
		t.Fatalf("unexpected source/provider: %+v", res)
	}
	wantIMAP := Server{Host: "imap.corp.netease.com", Port: 993, Security: "tls", Username: "alice@CORP.NETEASE.COM"}
	wantSMTP := Server{Host: "smtp.corp.netease.com", Port: 465, Security: "tls", Username: "alice@CORP.NETEASE.COM"}
	if res.IMAP != wantIMAP {
		t.Fatalf("IMAP = %+v, want %+v", res.IMAP, wantIMAP)
	}
	if res.SMTP != wantSMTP {
		t.Fatalf("SMTP = %+v, want %+v", res.SMTP, wantSMTP)
	}
}
