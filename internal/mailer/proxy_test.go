package mailer

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"io"
	"math/big"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"

	"github.com/mars-base/pigeon/internal/proxy"
	"github.com/mars-base/pigeon/internal/store"
)

// ---- helpers ----

// testCert returns a self-signed certificate for 127.0.0.1 plus a pool that
// trusts it.
func testCert(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "pigeon-test"},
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
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse certificate: %v", err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, pool
}

// tunnelProxy accepts one connection, performs a SOCKS5 handshake and then
// pipes the tunnelled bytes to target.
type tunnelProxy struct {
	addr    string
	targets chan string
}

func newTunnelProxy(t *testing.T, target string) *tunnelProxy {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })

	p := &tunnelProxy{addr: ln.Addr().String(), targets: make(chan string, 8)}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go p.serve(conn, target)
		}
	}()
	return p
}

func (p *tunnelProxy) port(t *testing.T) int {
	t.Helper()
	_, portStr, _ := net.SplitHostPort(p.addr)
	port, _ := strconv.Atoi(portStr)
	return port
}

func (p *tunnelProxy) dialer(t *testing.T) *proxy.Dialer {
	t.Helper()
	return &proxy.Dialer{Config: proxy.Config{Type: "socks5", Host: "127.0.0.1", Port: p.port(t)}}
}

func (p *tunnelProxy) serve(conn net.Conn, target string) {
	defer conn.Close()
	br := bufio.NewReader(conn)

	// Greeting: version, method count, methods.
	head := make([]byte, 2)
	if _, err := io.ReadFull(br, head); err != nil {
		return
	}
	if _, err := io.ReadFull(br, make([]byte, head[1])); err != nil {
		return
	}
	conn.Write([]byte{0x05, 0x00})

	// Request: version, command, reserved, ATYP, address, port.
	req := make([]byte, 4)
	if _, err := io.ReadFull(br, req); err != nil {
		return
	}
	var addrLen int
	switch req[3] {
	case 0x01:
		addrLen = net.IPv4len
	case 0x04:
		addrLen = net.IPv6len
	case 0x03:
		n := make([]byte, 1)
		if _, err := io.ReadFull(br, n); err != nil {
			return
		}
		addrLen = int(n[0])
	default:
		return
	}
	if _, err := io.ReadFull(br, make([]byte, addrLen+2)); err != nil {
		return
	}

	select {
	case p.targets <- target:
	default:
	}

	upstream, err := net.Dial("tcp", target)
	if err != nil {
		conn.Write([]byte{0x05, 0x05, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	defer upstream.Close()
	conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0})

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); io.Copy(upstream, br) }()
	go func() { defer wg.Done(); io.Copy(conn, upstream) }()
	wg.Wait()
}

// fakeIMAPServer answers a greeting and enough of the protocol for connect().
func fakeIMAPServer(t *testing.T, tlsConf *tls.Config) (addr string) {
	t.Helper()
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
			if tlsConf != nil {
				tlsConn := tls.Server(conn, tlsConf)
				if err := tlsConn.Handshake(); err != nil {
					conn.Close()
					continue
				}
				conn = tlsConn
			}
			go serveFakeIMAP(conn)
		}
	}()
	return ln.Addr().String()
}

func serveFakeIMAP(conn net.Conn) {
	defer conn.Close()
	conn.Write([]byte("* OK pigeon test server ready\r\n"))
	br := bufio.NewReader(conn)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		fields := strings.Fields(strings.TrimRight(line, "\r\n"))
		if len(fields) < 2 {
			continue
		}
		tag, cmd := fields[0], strings.ToUpper(fields[1])
		switch cmd {
		case "STARTTLS":
			// Not exercised: the STARTTLS path is covered by go-imap itself.
			conn.Write([]byte(tag + " NO not supported\r\n"))
		case "LOGIN":
			conn.Write([]byte(tag + " OK logged in\r\n"))
		case "ID":
			conn.Write([]byte("* ID (\"name\" \"fake\")\r\n" + tag + " OK\r\n"))
		case "LOGOUT":
			conn.Write([]byte("* BYE\r\n" + tag + " OK\r\n"))
			return
		default:
			conn.Write([]byte(tag + " OK\r\n"))
		}
	}
}

// ---- IMAP ----

func TestDialIMAPViaProxyInsecure(t *testing.T) {
	target := fakeIMAPServer(t, nil)
	tp := newTunnelProxy(t, target)

	c, err := dialIMAPViaProxy(tp.dialer(t), target, "none", &imapclient.Options{})
	if err != nil {
		t.Fatalf("dialIMAPViaProxy: %v", err)
	}
	defer c.Close()
	if err := c.WaitGreeting(); err != nil {
		t.Fatalf("WaitGreeting: %v", err)
	}
	if err := c.Login("alice", "pw").Wait(); err != nil {
		t.Fatalf("Login: %v", err)
	}
	select {
	case got := <-tp.targets:
		if got != target {
			t.Fatalf("proxy tunnelled to %q, want %q", got, target)
		}
	default:
		t.Fatal("the proxy never saw a connection")
	}
}

func TestDialIMAPViaProxyTLS(t *testing.T) {
	cert, pool := testCert(t)
	target := fakeIMAPServer(t, &tls.Config{Certificates: []tls.Certificate{cert}})
	tp := newTunnelProxy(t, target)

	opts := &imapclient.Options{TLSConfig: &tls.Config{
		ServerName: "127.0.0.1",
		RootCAs:    pool,
		MinVersion: tls.VersionTLS12,
	}}
	c, err := dialIMAPViaProxy(tp.dialer(t), target, "tls", opts)
	if err != nil {
		t.Fatalf("dialIMAPViaProxy: %v", err)
	}
	defer c.Close()
	if err := c.WaitGreeting(); err != nil {
		t.Fatalf("WaitGreeting: %v", err)
	}
	if err := c.Login("alice", "pw").Wait(); err != nil {
		t.Fatalf("Login: %v", err)
	}
}

// The proxied "tls" path must negotiate ALPN "imap", exactly as
// imapclient.DialTLS would.
func TestDialIMAPViaProxyTLSNegotiatesALPN(t *testing.T) {
	cert, pool := testCert(t)

	var mu sync.Mutex
	var gotALPN string
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		tlsConn := tls.Server(conn, &tls.Config{
			Certificates: []tls.Certificate{cert},
			NextProtos:   []string{"imap"},
			GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
				mu.Lock()
				gotALPN = strings.Join(hello.SupportedProtos, ",")
				mu.Unlock()
				return nil, nil
			},
		})
		if err := tlsConn.Handshake(); err != nil {
			return
		}
		tlsConn.Write([]byte("* OK ready\r\n"))
		io.Copy(io.Discard, tlsConn)
	}()

	tp := newTunnelProxy(t, ln.Addr().String())
	opts := &imapclient.Options{TLSConfig: &tls.Config{
		ServerName: "127.0.0.1",
		RootCAs:    pool,
		MinVersion: tls.VersionTLS12,
	}}
	c, err := dialIMAPViaProxy(tp.dialer(t), ln.Addr().String(), "tls", opts)
	if err != nil {
		t.Fatalf("dialIMAPViaProxy: %v", err)
	}
	defer c.Close()
	if err := c.WaitGreeting(); err != nil {
		t.Fatalf("WaitGreeting: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if !strings.Contains(gotALPN, "imap") {
		t.Fatalf("client offered ALPN %q, want it to include imap", gotALPN)
	}
}

func TestDialIMAPViaProxyStartTLS(t *testing.T) {
	cert, pool := testCert(t)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		br := bufio.NewReader(conn)
		conn.Write([]byte("* OK ready\r\n"))
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		if !strings.Contains(strings.ToUpper(line), "STARTTLS") {
			return
		}
		// Echo back the client's own tag; go-imap rejects an unknown one.
		tag, _, _ := strings.Cut(strings.TrimRight(line, "\r\n"), " ")
		conn.Write([]byte(tag + " OK begin TLS\r\n"))
		tlsConn := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{cert}})
		if err := tlsConn.Handshake(); err != nil {
			return
		}
		serveFakeIMAPAfterStartTLS(tlsConn)
	}()

	tp := newTunnelProxy(t, ln.Addr().String())
	opts := &imapclient.Options{TLSConfig: &tls.Config{
		ServerName: "127.0.0.1",
		RootCAs:    pool,
		MinVersion: tls.VersionTLS12,
	}}
	c, err := dialIMAPViaProxy(tp.dialer(t), ln.Addr().String(), "starttls", opts)
	if err != nil {
		t.Fatalf("dialIMAPViaProxy: %v", err)
	}
	defer c.Close()
	if err := c.Login("alice", "pw").Wait(); err != nil {
		t.Fatalf("Login after STARTTLS: %v", err)
	}
}

// serveFakeIMAPAfterStartTLS answers the post-handshake commands on an
// already-upgraded connection. The reader must be created over the TLS
// connection: the pre-upgrade one would read the client's records as
// cleartext.
func serveFakeIMAPAfterStartTLS(conn net.Conn) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		fields := strings.Fields(strings.TrimRight(line, "\r\n"))
		if len(fields) < 2 {
			continue
		}
		tag, cmd := fields[0], strings.ToUpper(fields[1])
		switch cmd {
		case "CAPABILITY":
			conn.Write([]byte("* CAPABILITY IMAP4rev1 ID\r\n" + tag + " OK\r\n"))
		case "LOGIN":
			conn.Write([]byte(tag + " OK logged in\r\n"))
		case "ID":
			conn.Write([]byte("* ID (\"name\" \"fake\")\r\n" + tag + " OK\r\n"))
		default:
			conn.Write([]byte(tag + " OK\r\n"))
		}
	}
}

func TestDialIMAPViaProxyUnreachableProxy(t *testing.T) {
	// Port 1 on loopback is not listening.
	d := &proxy.Dialer{Config: proxy.Config{Type: "socks5", Host: "127.0.0.1", Port: 1}}
	_, err := dialIMAPViaProxy(d, "imap.example.com:993", "none", &imapclient.Options{})
	if err == nil {
		t.Fatal("dialIMAPViaProxy succeeded against a closed proxy port")
	}
	if !errors.Is(err, proxy.ErrProxy) {
		t.Fatalf("error = %v, want it to wrap proxy.ErrProxy", err)
	}
}

// ---- SMTP ----

// Invariant 1: security=="tls" must return a fully handshaken *tls.Conn.
// Without the wrapping, go-mail would authenticate in cleartext.
func TestSMTPDialViaProxyTLSWraps(t *testing.T) {
	cert, _ := testCert(t)
	target := fakeIMAPServer(t, &tls.Config{Certificates: []tls.Certificate{cert}})
	tp := newTunnelProxy(t, target)

	acct := &store.Account{SMTPHost: "127.0.0.1", SMTPSecurity: "tls"}
	conn, err := smtpDialViaProxy(tp.dialer(t), acct)(context.Background(), "tcp", target)

	// tlsConfigForHost does not know the test CA, so verification fails — but
	// a verification failure already proves the TLS wrapper ran.
	if err != nil {
		if _, ok := errors.AsType[*tls.CertificateVerificationError](err); !ok {
			t.Fatalf("error = %v, want a certificate verification error", err)
		}
		return
	}
	defer conn.Close()
	tc, ok := conn.(*tls.Conn)
	if !ok {
		t.Fatalf("dial returned %T, want *tls.Conn", conn)
	}
	if !tc.ConnectionState().HandshakeComplete {
		t.Fatal("the returned *tls.Conn has not completed its handshake")
	}
}

// Invariant 2: starttls and none must hand go-mail a bare TCP connection.
func TestSMTPDialViaProxyReturnsRawConn(t *testing.T) {
	target := fakeIMAPServer(t, nil)
	tp := newTunnelProxy(t, target)

	for _, security := range []string{"starttls", "none", ""} {
		t.Run(security, func(t *testing.T) {
			acct := &store.Account{SMTPHost: "127.0.0.1", SMTPSecurity: security}
			conn, err := smtpDialViaProxy(tp.dialer(t), acct)(context.Background(), "tcp", target)
			if err != nil {
				t.Fatalf("dial: %v", err)
			}
			defer conn.Close()
			if _, ok := conn.(*tls.Conn); ok {
				t.Fatalf("security %q returned a *tls.Conn; go-mail would issue STARTTLS on top of it", security)
			}
		})
	}
}

// Invariant 3: with the proxy dialer in place, a real send must still
// authenticate over TLS rather than fail with "unencrypted connection".
func TestSendThroughProxyAuthenticatesOverTLS(t *testing.T) {
	cert, _ := testCert(t)

	// A minimal implicit-TLS SMTP server behind the tunnel.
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
			go serveFakeSMTP(conn, cert)
		}
	}()

	target := ln.Addr().String()
	tp := newTunnelProxy(t, target)

	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	host, portStr, _ := net.SplitHostPort(target)
	port, _ := strconv.Atoi(portStr)
	acct := &store.Account{
		Name: "proxy-test", Email: "alice@example.com", Username: "alice",
		IMAPHost: host, IMAPPort: port, IMAPSecurity: "none",
		SMTPHost: host, SMTPPort: port, SMTPSecurity: "tls",
		SentMailbox: "Sent",
	}
	id, err := st.CreateAccount(acct, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	if err := st.SetAccountUseProxy(id, true); err != nil {
		t.Fatalf("SetAccountUseProxy: %v", err)
	}
	if err := st.UpdateSettings(map[string]string{
		proxy.KeyEnabled: "true",
		proxy.KeyType:    "socks5",
		proxy.KeyHost:    "127.0.0.1",
		proxy.KeyPort:    strconv.Itoa(tp.port(t)),
	}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	s := New(st, nil)
	// The test CA is unknown to the system pool, so TLS verification fails —
	// that still proves the connection was wrapped: an unwrapped connection
	// would fail with "unencrypted connection" from plainAuth instead.
	_, err = s.Send(context.Background(), id, SendRequest{
		To: []string{"bob@example.com"}, Subject: "hi", Text: "body",
	})
	if err == nil {
		return // accepted the self-signed cert somehow; the send worked
	}
	if strings.Contains(err.Error(), "unencrypted connection") {
		t.Fatalf("SMTP auth ran on a cleartext connection: %v", err)
	}
	if !strings.Contains(err.Error(), "certificate") && !strings.Contains(err.Error(), "x509") {
		t.Fatalf("error = %v, want a TLS verification failure", err)
	}
	// Without this the test would still pass while the account silently took
	// the direct path and stopped exercising the proxy at all.
	select {
	case got := <-tp.targets:
		if got != target {
			t.Fatalf("proxy tunnelled to %q, want %q", got, target)
		}
	default:
		t.Fatal("the proxy never saw a connection")
	}
}

// An account that does not opt in must bypass the proxy entirely, even when a
// proxy is configured globally — that is the whole point of the per-account
// switch, and a broken proxy must never take a direct account down with it.
func TestSendDirectWhenAccountOptsOut(t *testing.T) {
	cert, _ := testCert(t)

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
			go serveFakeSMTP(conn, cert)
		}
	}()

	target := ln.Addr().String()
	tp := newTunnelProxy(t, target)

	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	host, portStr, _ := net.SplitHostPort(target)
	port, _ := strconv.Atoi(portStr)
	acct := &store.Account{
		Name: "direct-test", Email: "qq@example.com", Username: "qq",
		IMAPHost: host, IMAPPort: port, IMAPSecurity: "none",
		SMTPHost: host, SMTPPort: port, SMTPSecurity: "tls",
		SentMailbox: "Sent",
	}
	id, err := st.CreateAccount(acct, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	// Deliberately no SetAccountUseProxy: the account stays on the direct path.
	// Point the global proxy at a dead port so a leaked route would be obvious.
	if err := st.UpdateSettings(map[string]string{
		proxy.KeyEnabled: "true",
		proxy.KeyType:    "socks5",
		proxy.KeyHost:    "127.0.0.1",
		proxy.KeyPort:    strconv.Itoa(tp.port(t)),
	}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}

	s := New(st, nil)
	_, err = s.Send(context.Background(), id, SendRequest{
		To: []string{"bob@example.com"}, Subject: "hi", Text: "body",
	})
	// Reaching the fake SMTP directly means the TLS handshake ran against its
	// self-signed cert; a proxied send would have failed earlier, at the tunnel.
	if err != nil && !strings.Contains(err.Error(), "certificate") && !strings.Contains(err.Error(), "x509") {
		t.Fatalf("error = %v, want a TLS verification failure from the direct connection", err)
	}
	select {
	case got := <-tp.targets:
		t.Fatalf("an account that opted out was routed through the proxy to %q", got)
	default:
	}
}

func serveFakeSMTP(conn net.Conn, cert tls.Certificate) {
	defer conn.Close()
	tlsConn := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{cert}})
	if err := tlsConn.Handshake(); err != nil {
		return
	}
	br := bufio.NewReader(tlsConn)
	tlsConn.Write([]byte("220 pigeon test ESMTP\r\n"))
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		cmd := strings.ToUpper(strings.TrimRight(line, "\r\n"))
		switch {
		case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
			tlsConn.Write([]byte("250-pigeon\r\n250 AUTH PLAIN\r\n"))
		case strings.HasPrefix(cmd, "AUTH"):
			tlsConn.Write([]byte("235 authenticated\r\n"))
		case strings.HasPrefix(cmd, "MAIL FROM"), strings.HasPrefix(cmd, "RCPT TO"):
			tlsConn.Write([]byte("250 ok\r\n"))
		case strings.HasPrefix(cmd, "DATA"):
			tlsConn.Write([]byte("354 go ahead\r\n"))
			for {
				dataLine, err := br.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimRight(dataLine, "\r\n") == "." {
					break
				}
			}
			tlsConn.Write([]byte("250 queued\r\n"))
		case strings.HasPrefix(cmd, "QUIT"):
			tlsConn.Write([]byte("221 bye\r\n"))
			return
		default:
			tlsConn.Write([]byte("250 ok\r\n"))
		}
	}
}

// Send must not build a go-mail client with AutoDiscover or Opportunistic
// auth: both read isEncrypted, which is always false behind a custom dialer.
func TestSendOptionsUseExplicitAuth(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	acct := &store.Account{
		Name: "t", Email: "alice@example.com", Username: "alice",
		IMAPHost: "127.0.0.1", IMAPPort: 1, IMAPSecurity: "none",
		SMTPHost: "127.0.0.1", SMTPPort: 1, SMTPSecurity: "tls",
		SentMailbox: "Sent",
	}
	id, err := st.CreateAccount(acct, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}

	s := New(st, nil)
	_, err = s.Send(context.Background(), id, SendRequest{To: []string{"bob@example.com"}, Text: "x"})
	if err == nil {
		t.Fatal("Send succeeded against a closed port")
	}
	// The failure must come from dialing, not from picking an auth mechanism.
	if strings.Contains(err.Error(), "unencrypted connection") {
		t.Fatalf("auth mechanism was chosen before connecting: %v", err)
	}
}
