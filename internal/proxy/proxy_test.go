package proxy

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---- fake proxies ----

// socks5Request is what a fake SOCKS5 server observed.
type socks5Request struct {
	methods     []byte
	authVersion byte
	user        string
	pass        string
	atyp        byte
	addr        string
	port        uint16
}

type socks5Server struct {
	addr string

	mu       sync.Mutex
	requests []socks5Request

	requireAuth bool
	rejectAuth  bool
	replyCode   byte
	silent      bool // accept and never answer, to exercise ctx cancellation
}

func newSOCKS5Server(t *testing.T, s *socks5Server) *socks5Server {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	s.addr = ln.Addr().String()
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(conn)
		}
	}()
	return s
}

func (s *socks5Server) port(t *testing.T) int {
	t.Helper()
	_, portStr, err := net.SplitHostPort(s.addr)
	if err != nil {
		t.Fatalf("split %q: %v", s.addr, err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("atoi %q: %v", portStr, err)
	}
	return port
}

func (s *socks5Server) last(t *testing.T) socks5Request {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.requests) == 0 {
		t.Fatal("no SOCKS5 request recorded")
	}
	return s.requests[len(s.requests)-1]
}

func (s *socks5Server) serve(conn net.Conn) {
	defer conn.Close()
	if s.silent {
		// Hold the connection open so the client blocks on the greeting.
		time.Sleep(2 * time.Second)
		return
	}

	br := bufio.NewReader(conn)
	head := make([]byte, 2)
	if _, err := io.ReadFull(br, head); err != nil {
		return
	}
	methods := make([]byte, head[1])
	if _, err := io.ReadFull(br, methods); err != nil {
		return
	}
	rec := socks5Request{methods: methods}

	method := byte(socksAuthNone)
	if s.requireAuth {
		method = socksAuthUserPass
		if !containsByte(methods, socksAuthUserPass) {
			conn.Write([]byte{socks5Version, socksAuthNoAccept})
			return
		}
	}
	conn.Write([]byte{socks5Version, method})

	if method == socksAuthUserPass {
		h := make([]byte, 2)
		if _, err := io.ReadFull(br, h); err != nil {
			return
		}
		rec.authVersion = h[0]
		user := make([]byte, h[1])
		if _, err := io.ReadFull(br, user); err != nil {
			return
		}
		n := make([]byte, 1)
		if _, err := io.ReadFull(br, n); err != nil {
			return
		}
		pass := make([]byte, n[0])
		if _, err := io.ReadFull(br, pass); err != nil {
			return
		}
		rec.user, rec.pass = string(user), string(pass)
		if s.rejectAuth {
			conn.Write([]byte{socksUserPassVersion, 0x01})
			s.record(rec)
			return
		}
		conn.Write([]byte{socksUserPassVersion, 0x00})
	}

	h := make([]byte, 4)
	if _, err := io.ReadFull(br, h); err != nil {
		return
	}
	rec.atyp = h[3]
	var addrLen int
	switch rec.atyp {
	case socksAddrIPv4:
		addrLen = net.IPv4len
	case socksAddrIPv6:
		addrLen = net.IPv6len
	case socksAddrDomain:
		n := make([]byte, 1)
		if _, err := io.ReadFull(br, n); err != nil {
			return
		}
		addrLen = int(n[0])
	default:
		return
	}
	raw := make([]byte, addrLen+2)
	if _, err := io.ReadFull(br, raw); err != nil {
		return
	}
	if rec.atyp == socksAddrDomain {
		rec.addr = string(raw[:addrLen])
	} else {
		rec.addr = net.IP(raw[:addrLen]).String()
	}
	rec.port = uint16(raw[addrLen])<<8 | uint16(raw[addrLen+1])
	s.record(rec)

	// Reply with a zeroed bound address; the client must drain it.
	conn.Write([]byte{socks5Version, s.replyCode, 0x00, socksAddrIPv4, 0, 0, 0, 0, 0, 0})
	if s.replyCode == 0x00 {
		// Echo whatever the client sends, so callers can prove the tunnel works.
		io.Copy(conn, br)
	}
}

func (s *socks5Server) record(rec socks5Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, rec)
}

func containsByte(b []byte, want byte) bool {
	return slices.Contains(b, want)
}

type httpProxyServer struct {
	addr string

	mu       sync.Mutex
	requests []string
	auth     []string

	status      string // defaults to "200 Connection Established"
	earlyWrite  string // written right after the status line
	hangForever bool
}

func newHTTPProxyServer(t *testing.T, s *httpProxyServer) *httpProxyServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	s.addr = ln.Addr().String()
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(conn)
		}
	}()
	return s
}

func (s *httpProxyServer) port(t *testing.T) int {
	t.Helper()
	_, portStr, _ := net.SplitHostPort(s.addr)
	port, _ := strconv.Atoi(portStr)
	return port
}

func (s *httpProxyServer) lastRequest(t *testing.T) string {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.requests) == 0 {
		t.Fatal("no CONNECT request recorded")
	}
	return s.requests[len(s.requests)-1]
}

func (s *httpProxyServer) lastAuth(t *testing.T) string {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.auth) == 0 {
		return ""
	}
	return s.auth[len(s.auth)-1]
}

func (s *httpProxyServer) serve(conn net.Conn) {
	defer conn.Close()
	if s.hangForever {
		time.Sleep(2 * time.Second)
		return
	}
	br := bufio.NewReader(conn)
	var lines []string
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return
	}

	s.mu.Lock()
	s.requests = append(s.requests, lines[0])
	for _, line := range lines[1:] {
		if v, ok := strings.CutPrefix(line, "Proxy-Authorization: "); ok {
			s.auth = append(s.auth, v)
		}
	}
	s.mu.Unlock()

	status := s.status
	if status == "" {
		status = "200 Connection Established"
	}
	conn.Write([]byte("HTTP/1.1 " + status + "\r\n\r\n"))
	if s.earlyWrite != "" {
		conn.Write([]byte(s.earlyWrite))
	}
	io.Copy(conn, br)
}

// ---- tests ----

func TestSOCKS5SendsFQDN(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{})
	d := &Dialer{Config: Config{Type: "socks5", Host: "127.0.0.1", Port: srv.port(t)}}

	conn, err := d.DialContext(context.Background(), "tcp", "imap.example.com:993")
	if err != nil {
		t.Fatalf("DialContext: %v", err)
	}
	defer conn.Close()

	got := srv.last(t)
	if got.atyp != socksAddrDomain {
		t.Fatalf("ATYP = %#x, want %#x (the proxy must resolve the name)", got.atyp, socksAddrDomain)
	}
	if got.addr != "imap.example.com" {
		t.Fatalf("address = %q, want imap.example.com", got.addr)
	}
	if got.port != 993 {
		t.Fatalf("port = %d, want 993", got.port)
	}
	if len(got.methods) != 1 || got.methods[0] != socksAuthNone {
		t.Fatalf("offered methods = %v, want [00]", got.methods)
	}
}

func TestSOCKS5UserPass(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{requireAuth: true})
	d := &Dialer{Config: Config{
		Type: "socks5", Host: "127.0.0.1", Port: srv.port(t),
		Username: "alice", Password: "s3cret",
	}}

	conn, err := d.DialContext(context.Background(), "tcp", "imap.example.com:993")
	if err != nil {
		t.Fatalf("DialContext: %v", err)
	}
	defer conn.Close()

	got := srv.last(t)
	if len(got.methods) != 2 || !containsByte(got.methods, socksAuthUserPass) {
		t.Fatalf("offered methods = %v, want [00 02]", got.methods)
	}
	if got.authVersion != socksUserPassVersion {
		t.Fatalf("auth version = %d, want 1", got.authVersion)
	}
	if got.user != "alice" || got.pass != "s3cret" {
		t.Fatalf("credentials = %q/%q, want alice/s3cret", got.user, got.pass)
	}
}

func TestSOCKS5AuthRejected(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{requireAuth: true, rejectAuth: true})
	d := &Dialer{Config: Config{
		Type: "socks5", Host: "127.0.0.1", Port: srv.port(t),
		Username: "alice", Password: "s3cret",
	}}

	_, err := d.DialContext(context.Background(), "tcp", "imap.example.com:993")
	if err == nil {
		t.Fatal("DialContext succeeded with rejected credentials")
	}
	var pe *Error
	if !errors.As(err, &pe) {
		t.Fatalf("error %v is not a *proxy.Error", err)
	}
	if pe.Stage != "auth" {
		t.Fatalf("stage = %q, want auth", pe.Stage)
	}
	if strings.Contains(err.Error(), "s3cret") || strings.Contains(err.Error(), "alice") {
		t.Fatalf("credentials leaked into the error: %v", err)
	}
}

func TestSOCKS5ReplyCodeMapsToText(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{replyCode: 0x05})
	d := &Dialer{Config: Config{Type: "socks5", Host: "127.0.0.1", Port: srv.port(t)}}

	_, err := d.DialContext(context.Background(), "tcp", "imap.example.com:993")
	if err == nil {
		t.Fatal("DialContext succeeded with reply code 0x05")
	}
	var pe *Error
	if !errors.As(err, &pe) || pe.Stage != "target" {
		t.Fatalf("error = %v, want stage target", err)
	}
	if !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("error = %v, want it to mention connection refused", err)
	}
	if !errors.Is(err, ErrProxy) {
		t.Fatal("errors.Is(err, ErrProxy) = false")
	}
}

func TestSOCKS5IPv4LiteralKeepsIPv4ATYP(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{})
	d := &Dialer{Config: Config{Type: "socks5", Host: "127.0.0.1", Port: srv.port(t)}}

	conn, err := d.DialContext(context.Background(), "tcp", "10.0.0.7:143")
	if err != nil {
		t.Fatalf("DialContext: %v", err)
	}
	defer conn.Close()

	got := srv.last(t)
	if got.atyp != socksAddrIPv4 || got.addr != "10.0.0.7" {
		t.Fatalf("ATYP = %#x addr = %q, want IPv4 10.0.0.7", got.atyp, got.addr)
	}
}

func TestHTTPConnectRequest(t *testing.T) {
	srv := newHTTPProxyServer(t, &httpProxyServer{})
	d := &Dialer{Config: Config{
		Type: "http", Host: "127.0.0.1", Port: srv.port(t),
		Username: "alice", Password: "s3cret",
	}}

	conn, err := d.DialContext(context.Background(), "tcp", "imap.example.com:993")
	if err != nil {
		t.Fatalf("DialContext: %v", err)
	}
	defer conn.Close()

	if got := srv.lastRequest(t); got != "CONNECT imap.example.com:993 HTTP/1.1" {
		t.Fatalf("request line = %q", got)
	}
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("alice:s3cret"))
	if got := srv.lastAuth(t); got != want {
		t.Fatalf("Proxy-Authorization = %q, want %q", got, want)
	}
}

func TestHTTPConnectWithoutCredentialsSendsNoAuthHeader(t *testing.T) {
	srv := newHTTPProxyServer(t, &httpProxyServer{})
	d := &Dialer{Config: Config{Type: "http", Host: "127.0.0.1", Port: srv.port(t)}}

	conn, err := d.DialContext(context.Background(), "tcp", "imap.example.com:993")
	if err != nil {
		t.Fatalf("DialContext: %v", err)
	}
	defer conn.Close()

	if got := srv.lastAuth(t); got != "" {
		t.Fatalf("Proxy-Authorization = %q, want none", got)
	}
}

func TestHTTPConnectStatusMapping(t *testing.T) {
	tests := []struct {
		status string
		stage  string
	}{
		{"407 Proxy Authentication Required", "auth"},
		{"403 Forbidden", "auth"},
		{"502 Bad Gateway", "handshake"},
	}
	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			srv := newHTTPProxyServer(t, &httpProxyServer{status: tt.status})
			d := &Dialer{Config: Config{
				Type: "http", Host: "127.0.0.1", Port: srv.port(t),
				Username: "alice", Password: "s3cret",
			}}

			_, err := d.DialContext(context.Background(), "tcp", "imap.example.com:993")
			if err == nil {
				t.Fatalf("DialContext succeeded with status %q", tt.status)
			}
			var pe *Error
			if !errors.As(err, &pe) {
				t.Fatalf("error %v is not a *proxy.Error", err)
			}
			if pe.Stage != tt.stage {
				t.Fatalf("stage = %q, want %q", pe.Stage, tt.stage)
			}
			if strings.Contains(err.Error(), "s3cret") || strings.Contains(err.Error(), "alice") {
				t.Fatalf("credentials leaked into the error: %v", err)
			}
		})
	}
}

// A proxy that answers 200 and immediately writes tunnel bytes must not lose
// them to the bufio.Reader used to parse the response.
func TestBufferedBytesPreserved(t *testing.T) {
	srv := newHTTPProxyServer(t, &httpProxyServer{earlyWrite: "HELLO"})
	d := &Dialer{Config: Config{Type: "http", Host: "127.0.0.1", Port: srv.port(t)}}

	conn, err := d.DialContext(context.Background(), "tcp", "imap.example.com:993")
	if err != nil {
		t.Fatalf("DialContext: %v", err)
	}
	defer conn.Close()

	buf := make([]byte, 5)
	if _, err := io.ReadFull(conn, buf); err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(buf) != "HELLO" {
		t.Fatalf("first bytes = %q, want HELLO", buf)
	}
}

// The handshake deadline must be cleared, or a long-lived IMAP session dies
// after a few seconds.
func TestDeadlineCleared(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{})
	d := &Dialer{Config: Config{Type: "socks5", Host: "127.0.0.1", Port: srv.port(t)}}

	conn, err := d.DialContext(context.Background(), "tcp", "imap.example.com:993")
	if err != nil {
		t.Fatalf("DialContext: %v", err)
	}
	defer conn.Close()

	// The fake server echoes; wait well past any handshake timeout first.
	time.Sleep(300 * time.Millisecond)
	if _, err := conn.Write([]byte("ping")); err != nil {
		t.Fatalf("write after pause: %v", err)
	}
	buf := make([]byte, 4)
	if _, err := io.ReadFull(conn, buf); err != nil {
		t.Fatalf("read after pause: %v", err)
	}
	if string(buf) != "ping" {
		t.Fatalf("echo = %q, want ping", buf)
	}
}

func TestCtxCancelDuringHandshake(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{silent: true})
	d := &Dialer{Config: Config{Type: "socks5", Host: "127.0.0.1", Port: srv.port(t)}}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := d.DialContext(ctx, "tcp", "imap.example.com:993")
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("DialContext succeeded against a silent proxy")
	}
	if elapsed > time.Second {
		t.Fatalf("DialContext took %v, want it to give up promptly", elapsed)
	}
	var pe *Error
	if !errors.As(err, &pe) || pe.Stage != "handshake" {
		t.Fatalf("error = %v, want stage handshake", err)
	}
}

func TestDialContextRejectsNonTCP(t *testing.T) {
	d := &Dialer{Config: Config{Type: "socks5", Host: "127.0.0.1", Port: 1080}}
	if _, err := d.DialContext(context.Background(), "udp", "imap.example.com:993"); err == nil {
		t.Fatal("DialContext accepted a udp network")
	}
}

func TestNoSecretInErrors(t *testing.T) {
	const password = "sup3r-s3cret-pw"
	srv := newSOCKS5Server(t, &socks5Server{requireAuth: true, rejectAuth: true})
	d := &Dialer{Config: Config{
		Type: "socks5", Host: "127.0.0.1", Port: srv.port(t),
		Username: "alice", Password: password,
	}}

	_, err := d.DialContext(context.Background(), "tcp", "imap.example.com:993")
	if err == nil {
		t.Fatal("DialContext succeeded with rejected credentials")
	}
	if strings.Contains(err.Error(), password) {
		t.Fatalf("password leaked into the error: %v", err)
	}
	if strings.Contains(d.Config.String(), password) {
		t.Fatalf("password leaked into Config.String(): %s", d.Config.String())
	}
}

func TestFromSettings(t *testing.T) {
	base := func() map[string]string {
		return map[string]string{
			KeyEnabled: "true",
			KeyType:    "socks5",
			KeyHost:    "127.0.0.1",
			KeyPort:    "1080",
		}
	}

	tests := []struct {
		name     string
		mutate   func(map[string]string)
		password string
		want     Config
		wantErr  bool
	}{
		{
			name:   "disabled",
			mutate: func(m map[string]string) { m[KeyEnabled] = "false" },
			want:   Config{},
		},
		{
			name: "enabled",
			want: Config{Type: "socks5", Host: "127.0.0.1", Port: 1080},
		},
		{
			name:   "socks5h normalizes to socks5",
			mutate: func(m map[string]string) { m[KeyType] = "socks5h" },
			want:   Config{Type: "socks5", Host: "127.0.0.1", Port: 1080},
		},
		{
			name:   "https normalizes to http",
			mutate: func(m map[string]string) { m[KeyType] = "HTTPS" },
			want:   Config{Type: "http", Host: "127.0.0.1", Port: 1080},
		},
		{
			name:     "credentials",
			mutate:   func(m map[string]string) { m[KeyUsername] = "alice" },
			password: "pw",
			want:     Config{Type: "socks5", Host: "127.0.0.1", Port: 1080, Username: "alice", Password: "pw"},
		},
		{
			name:    "unknown type",
			mutate:  func(m map[string]string) { m[KeyType] = "socks4" },
			wantErr: true,
		},
		{
			name:    "empty type",
			mutate:  func(m map[string]string) { m[KeyType] = "" },
			wantErr: true,
		},
		{
			name:    "empty host",
			mutate:  func(m map[string]string) { m[KeyHost] = "" },
			wantErr: true,
		},
		{
			name:    "host with scheme",
			mutate:  func(m map[string]string) { m[KeyHost] = "socks5://127.0.0.1" },
			wantErr: true,
		},
		{
			name:    "host with path",
			mutate:  func(m map[string]string) { m[KeyHost] = "127.0.0.1/path" },
			wantErr: true,
		},
		{
			name:    "host with credentials",
			mutate:  func(m map[string]string) { m[KeyHost] = "user@127.0.0.1" },
			wantErr: true,
		},
		{
			name:    "host with whitespace",
			mutate:  func(m map[string]string) { m[KeyHost] = "127.0.0.1 x" },
			wantErr: true,
		},
		{
			name:    "host too long",
			mutate:  func(m map[string]string) { m[KeyHost] = strings.Repeat("a", 254) },
			wantErr: true,
		},
		{
			name:    "port zero",
			mutate:  func(m map[string]string) { m[KeyPort] = "0" },
			wantErr: true,
		},
		{
			name:    "port too large",
			mutate:  func(m map[string]string) { m[KeyPort] = "65536" },
			wantErr: true,
		},
		{
			name:    "port not a number",
			mutate:  func(m map[string]string) { m[KeyPort] = "http" },
			wantErr: true,
		},
		{
			name:    "username too long",
			mutate:  func(m map[string]string) { m[KeyUsername] = strings.Repeat("u", 256) },
			wantErr: true,
		},
		{
			name:     "password too long",
			password: strings.Repeat("p", 256),
			wantErr:  true,
		},
		{
			name:     "password with a control character",
			password: "pw\ninjected",
			wantErr:  true,
		},
		{
			name:    "username with a control character",
			mutate:  func(m map[string]string) { m[KeyUsername] = "alice\x00" },
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := base()
			if tt.mutate != nil {
				tt.mutate(m)
			}
			got, err := FromSettings(m, tt.password)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("FromSettings(%v) = %+v, want an error", m, got)
				}
				var pe *Error
				if !errors.As(err, &pe) || pe.Stage != "config" {
					t.Fatalf("error = %v, want a config-stage proxy error", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("FromSettings: %v", err)
			}
			if got != tt.want {
				t.Fatalf("FromSettings = %+v, want %+v", got, tt.want)
			}
		})
	}
}

type fakeSource struct {
	settings map[string]string
	secret   string
	err      error
}

func (f fakeSource) Settings() (map[string]string, error) { return f.settings, f.err }
func (f fakeSource) SecretSetting(string) (string, error) { return f.secret, nil }

func TestLoad(t *testing.T) {
	t.Run("disabled returns nil", func(t *testing.T) {
		d, err := Load(fakeSource{settings: map[string]string{KeyEnabled: "false"}})
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if d != nil {
			t.Fatalf("Load = %+v, want nil so callers keep the direct path", d)
		}
	})

	t.Run("enabled returns a dialer", func(t *testing.T) {
		d, err := Load(fakeSource{
			settings: map[string]string{
				KeyEnabled: "true", KeyType: "http", KeyHost: "10.0.0.1", KeyPort: "3128",
			},
			secret: "pw",
		})
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if d == nil || d.Config.Type != "http" || d.Config.Port != 3128 || d.Config.Password != "pw" {
			t.Fatalf("Load = %+v", d)
		}
	})

	t.Run("invalid surfaces an error", func(t *testing.T) {
		if _, err := Load(fakeSource{settings: map[string]string{
			KeyEnabled: "true", KeyType: "socks5", KeyHost: "", KeyPort: "1080",
		}}); err == nil {
			t.Fatal("Load accepted an enabled proxy without a host")
		}
	})

	t.Run("settings error propagates", func(t *testing.T) {
		want := errors.New("boom")
		if _, err := Load(fakeSource{err: want}); !errors.Is(err, want) {
			t.Fatalf("Load error = %v, want %v", err, want)
		}
	})
}

func TestLoadAccount(t *testing.T) {
	t.Run("opted out never reads the settings", func(t *testing.T) {
		// The source would fail on any access, so a non-nil dialer or error
		// here would mean the opt-out path still consulted the configuration.
		d, err := LoadAccount(fakeSource{err: errors.New("boom")}, false)
		if err != nil {
			t.Fatalf("LoadAccount(false): %v", err)
		}
		if d != nil {
			t.Fatalf("LoadAccount(false) = %+v, want nil so callers keep the direct path", d)
		}
	})

	t.Run("opted out survives an invalid global configuration", func(t *testing.T) {
		d, err := LoadAccount(fakeSource{settings: map[string]string{
			KeyEnabled: "true", KeyType: "socks5", KeyHost: "", KeyPort: "1080",
		}}, false)
		if err != nil || d != nil {
			t.Fatalf("LoadAccount(false) = (%+v, %v), want (nil, nil)", d, err)
		}
	})

	t.Run("opted in returns a dialer", func(t *testing.T) {
		d, err := LoadAccount(fakeSource{
			settings: map[string]string{
				KeyEnabled: "true", KeyType: "http", KeyHost: "10.0.0.1", KeyPort: "3128",
			},
			secret: "pw",
		}, true)
		if err != nil {
			t.Fatalf("LoadAccount(true): %v", err)
		}
		if d == nil || d.Config.Type != "http" || d.Config.Port != 3128 || d.Config.Password != "pw" {
			t.Fatalf("LoadAccount(true) = %+v", d)
		}
	})

	t.Run("opted in with the proxy disabled returns nil", func(t *testing.T) {
		d, err := LoadAccount(fakeSource{settings: map[string]string{KeyEnabled: "false"}}, true)
		if err != nil || d != nil {
			t.Fatalf("LoadAccount(true) = (%+v, %v), want (nil, nil)", d, err)
		}
	})

	t.Run("opted in surfaces an invalid configuration", func(t *testing.T) {
		if _, err := LoadAccount(fakeSource{settings: map[string]string{
			KeyEnabled: "true", KeyType: "socks5", KeyHost: "", KeyPort: "1080",
		}}, true); err == nil {
			t.Fatal("LoadAccount(true) accepted an enabled proxy without a host")
		}
	})
}
