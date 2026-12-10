// Package proxy dials TCP connections through an outbound SOCKS5 or HTTP
// CONNECT proxy. It is used for mail-provider traffic only: IMAP, SMTP and
// provider host detection. Update checks and DNS MX lookups stay direct.
//
// The package depends on the standard library alone and does not import
// internal/store, so it can be tested without a database.
package proxy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultTimeout bounds dialing the proxy plus its handshake.
const DefaultTimeout = 30 * time.Second

// ErrProxy is the sentinel every proxy failure wraps, so callers can tell a
// proxy problem from a mail-provider problem.
var ErrProxy = errors.New("proxy")

// Error describes a failure at one stage of establishing a proxied connection.
// It never carries proxy credentials.
type Error struct {
	Stage  string // "config" | "connect" | "auth" | "handshake" | "target"
	Proxy  string // "socks5 127.0.0.1:1080" — type and host:port only
	Target string
	Err    error
}

func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString(ErrProxy.Error())
	if e.Proxy != "" {
		b.WriteByte(' ')
		b.WriteString(e.Proxy)
	}
	if e.Stage != "" {
		b.WriteString(": ")
		b.WriteString(e.Stage)
		if e.Target != "" {
			b.WriteString(" to ")
			b.WriteString(e.Target)
		}
	}
	if e.Err != nil {
		b.WriteString(": ")
		b.WriteString(e.Err.Error())
	}
	return b.String()
}

func (e *Error) Unwrap() error { return e.Err }

func (e *Error) Is(target error) bool { return target == ErrProxy }

func configError(format string, args ...any) error {
	return &Error{Stage: "config", Err: fmt.Errorf(format, args...)}
}

// Config is a validated outbound proxy.
type Config struct {
	Type     string // "http" | "socks5"
	Host     string
	Port     int
	Username string
	Password string // never appears in an error or a log line
}

func (c Config) Enabled() bool { return c.Type != "" && c.Host != "" && c.Port > 0 }

func (c Config) Addr() string { return net.JoinHostPort(c.Host, strconv.Itoa(c.Port)) }

// String describes the proxy without its credentials, for errors and logs.
func (c Config) String() string { return c.Type + " " + c.Addr() }

// Dialer establishes TCP connections through Config.
type Dialer struct {
	Config  Config
	Timeout time.Duration // zero means DefaultTimeout
}

// DialContext connects to addr through the proxy. network must be tcp, tcp4
// or tcp6.
//
// The returned connection carries no deadline: imapclient and go-mail install
// their own read and write timeouts, and a leftover deadline would silently
// cut a long-lived IMAP session.
func (d *Dialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	switch network {
	case "tcp", "tcp4", "tcp6":
	default:
		return nil, &Error{Stage: "config", Proxy: d.Config.String(), Target: addr,
			Err: fmt.Errorf("unsupported network %q", network)}
	}
	if !d.Config.Enabled() {
		return nil, configError("proxy is not configured")
	}

	timeout := d.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	raw, err := (&net.Dialer{}).DialContext(ctx, "tcp", d.Config.Addr())
	if err != nil {
		return nil, &Error{Stage: "connect", Proxy: d.Config.String(), Target: addr, Err: err}
	}

	// A connection is not interruptible by ctx once established, so the
	// handshake needs a deadline of its own plus a watchdog that trips it.
	guard := newDeadlineGuard(raw, ctx)
	conn, err := d.handshake(raw, addr)
	if err != nil {
		guard.release()
		raw.Close()
		return nil, err
	}
	guard.release()
	return conn, nil
}

func (d *Dialer) handshake(raw net.Conn, addr string) (net.Conn, error) {
	if d.Config.Type == "socks5" {
		return d.socks5(raw, addr)
	}
	return d.httpConnect(raw, addr)
}

// deadlineGuard keeps a deadline on a connection while a handshake runs and
// clears it afterwards. The mutex matters: without it a context that expires
// just after the handshake finished could still stamp a past deadline onto a
// connection that is about to be handed to a long-lived session.
type deadlineGuard struct {
	mu   sync.Mutex
	conn net.Conn
	done bool
}

func newDeadlineGuard(conn net.Conn, ctx context.Context) *deadlineGuard {
	g := &deadlineGuard{conn: conn}
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	go func() {
		<-ctx.Done()
		g.mu.Lock()
		defer g.mu.Unlock()
		if !g.done {
			_ = conn.SetDeadline(time.Unix(1, 0))
		}
	}()
	return g
}

func (g *deadlineGuard) release() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.done = true
	_ = g.conn.SetDeadline(time.Time{})
}
