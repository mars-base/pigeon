package proxy

import (
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestProbeSOCKS5Success(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{})
	d := &Dialer{Config: Config{Type: "socks5", Host: "127.0.0.1", Port: srv.port(t)}}

	elapsed, err := d.Probe(context.Background(), "imap.example.com:993")
	if err != nil {
		t.Fatalf("Probe: %v", err)
	}
	if elapsed <= 0 {
		t.Fatalf("elapsed = %v, want a positive duration", elapsed)
	}
	got := srv.last(t)
	if got.addr != "imap.example.com" || got.port != 993 {
		t.Fatalf("target = %s:%d, want imap.example.com:993", got.addr, got.port)
	}
}

func TestProbeHTTPConnectSuccess(t *testing.T) {
	srv := newHTTPProxyServer(t, &httpProxyServer{})
	d := &Dialer{Config: Config{Type: "http", Host: "127.0.0.1", Port: srv.port(t)}}

	if _, err := d.Probe(context.Background(), "imap.example.com:993"); err != nil {
		t.Fatalf("Probe: %v", err)
	}
	if got := srv.lastRequest(t); got != "CONNECT imap.example.com:993 HTTP/1.1" {
		t.Fatalf("request line = %q", got)
	}
}

func TestProbeStageAuth(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{requireAuth: true, rejectAuth: true})
	d := &Dialer{Config: Config{
		Type: "socks5", Host: "127.0.0.1", Port: srv.port(t),
		Username: "alice", Password: "s3cret",
	}}

	_, err := d.Probe(context.Background(), "imap.example.com:993")
	var pe *Error
	if !errors.As(err, &pe) || pe.Stage != "auth" {
		t.Fatalf("error = %v, want stage auth", err)
	}
}

func TestProbeStageTarget(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{replyCode: 0x05})
	d := &Dialer{Config: Config{Type: "socks5", Host: "127.0.0.1", Port: srv.port(t)}}

	_, err := d.Probe(context.Background(), "imap.example.com:993")
	var pe *Error
	if !errors.As(err, &pe) || pe.Stage != "target" {
		t.Fatalf("error = %v, want stage target", err)
	}
	if !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("error = %v, want it to mention connection refused", err)
	}
}

func TestProbeStageHandshake(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{silent: true})
	d := &Dialer{
		Config:  Config{Type: "socks5", Host: "127.0.0.1", Port: srv.port(t)},
		Timeout: 200 * time.Millisecond,
	}

	start := time.Now()
	_, err := d.Probe(context.Background(), "imap.example.com:993")
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Probe took %v, want it to give up promptly", elapsed)
	}
	var pe *Error
	if !errors.As(err, &pe) || pe.Stage != "handshake" {
		t.Fatalf("error = %v, want stage handshake", err)
	}
}

func TestProbeStageConnect(t *testing.T) {
	// A port nothing listens on: the dial to the proxy itself fails.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	_, portStr, _ := net.SplitHostPort(ln.Addr().String())
	ln.Close()
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("atoi %q: %v", portStr, err)
	}

	d := &Dialer{Config: Config{Type: "socks5", Host: "127.0.0.1", Port: port}}
	_, err = d.Probe(context.Background(), "imap.example.com:993")
	if err == nil {
		t.Fatal("Probe succeeded against a closed proxy port")
	}
	var pe *Error
	if !errors.As(err, &pe) || pe.Stage != "connect" {
		t.Fatalf("error = %v, want stage connect", err)
	}
}

func TestProbeHTTPStatusMapping(t *testing.T) {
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

			_, err := d.Probe(context.Background(), "imap.example.com:993")
			var pe *Error
			if !errors.As(err, &pe) || pe.Stage != tt.stage {
				t.Fatalf("error = %v, want stage %q", err, tt.stage)
			}
		})
	}
}

// A UI-triggered probe must honour Dialer.Timeout, not fall back to the 30s
// DefaultTimeout sized for a background sync.
func TestProbeTimeoutOverridesDefault(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{silent: true})
	d := &Dialer{
		Config:  Config{Type: "socks5", Host: "127.0.0.1", Port: srv.port(t)},
		Timeout: 100 * time.Millisecond,
	}

	start := time.Now()
	if _, err := d.Probe(context.Background(), "imap.example.com:993"); err == nil {
		t.Fatal("Probe succeeded against a silent proxy")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Probe took %v, want it under a second", elapsed)
	}
}

func TestProbeNeverLeaksCredentials(t *testing.T) {
	const password = "sup3r-s3cret-pw"
	srv := newSOCKS5Server(t, &socks5Server{requireAuth: true, rejectAuth: true})
	d := &Dialer{Config: Config{
		Type: "socks5", Host: "127.0.0.1", Port: srv.port(t),
		Username: "alice", Password: password,
	}}

	_, err := d.Probe(context.Background(), "imap.example.com:993")
	if err == nil {
		t.Fatal("Probe succeeded with rejected credentials")
	}
	if strings.Contains(err.Error(), password) {
		t.Fatalf("password leaked into the error: %v", err)
	}
	if strings.Contains(d.Config.String(), password) {
		t.Fatalf("password leaked into Config.String(): %s", d.Config.String())
	}
}

// The fake server echoes forever once the tunnel is up, so returning promptly
// proves Probe closed the connection instead of handing back a live tunnel.
func TestProbeClosesTunnel(t *testing.T) {
	srv := newSOCKS5Server(t, &socks5Server{})
	d := &Dialer{Config: Config{Type: "socks5", Host: "127.0.0.1", Port: srv.port(t)}}

	done := make(chan error, 1)
	go func() {
		_, err := d.Probe(context.Background(), "imap.example.com:993")
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Probe: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Probe did not return; the tunnel is still open")
	}
}
