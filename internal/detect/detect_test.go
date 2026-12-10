package detect

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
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
	res, err := Detect(ctx, "Alice <alice@CORP.NETEASE.COM>", nil)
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

// selfSignedCert returns a certificate for 127.0.0.1 and the path of a PEM
// file holding it. probeTLSText builds its own tls.Config, so pointing
// SSL_CERT_FILE at that file is the only way to make it trust a test CA.
func selfSignedCert(t *testing.T) (tls.Certificate, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "pigeon-detect-test"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	path := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatalf("write certificate: %v", err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, path
}

// A probe behind a custom dialer must still complete the TLS handshake: the
// dial function hands back a bare connection, so reading the banner without an
// explicit handshake would see cleartext.
func TestProbeTLSTextViaCustomDial(t *testing.T) {
	cert, certPath := selfSignedCert(t)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				tlsConn := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{cert}})
				if err := tlsConn.Handshake(); err != nil {
					return
				}
				tlsConn.Write([]byte("* OK pigeon test ready\r\n"))
				io.Copy(io.Discard, tlsConn)
			}()
		}
	}()

	_, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	t.Setenv("SSL_CERT_FILE", certPath)

	called := false
	dial := func(ctx context.Context, network, addr string) (net.Conn, error) {
		called = true
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	if !probeTLSText(context.Background(), dial, "127.0.0.1", port, imapBanner) {
		t.Fatal("probeTLSText rejected a banner served over a handshaken TLS connection")
	}
	if !called {
		t.Fatal("probeTLSText did not use the supplied dial function")
	}

	// A nil dial must keep the direct path working.
	if !probeTLSText(context.Background(), nil, "127.0.0.1", port, imapBanner) {
		t.Fatal("probeTLSText with a nil dial rejected the same server")
	}
}
