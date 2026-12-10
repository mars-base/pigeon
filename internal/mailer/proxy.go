package mailer

import (
	"context"
	"crypto/tls"
	"net"
	"time"

	"github.com/emersion/go-imap/v2/imapclient"
	gomail "github.com/wneessen/go-mail"

	"github.com/mars-base/pigeon/internal/proxy"
	"github.com/mars-base/pigeon/internal/store"
)

// imapDialTimeout matches imapclient's own defaultDialTimeout so a proxied
// connection gets no more time than a direct one.
const imapDialTimeout = 30 * time.Second

// dialIMAPViaProxy establishes an IMAP connection over an already-tunnelled
// connection.
//
// It bypasses imapclient.DialTLS / DialStartTLS / DialInsecure on purpose:
// Options.Dialer is a concrete *net.Dialer, so a proxy.Dialer cannot be
// plugged in, and all three helpers dial with Dial rather than DialContext.
func dialIMAPViaProxy(d *proxy.Dialer, addr, security string, opts *imapclient.Options) (*imapclient.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), imapDialTimeout)
	defer cancel()

	raw, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}

	switch security {
	case "starttls":
		// NewStartTLS sends STARTTLS and completes the handshake itself, and
		// closes the connection when either fails.
		return imapclient.NewStartTLS(raw, opts)
	case "none":
		// New performs no I/O; connect() waits for the greeting afterwards.
		return imapclient.New(raw, opts), nil
	default: // "tls"
		// The handshake must finish before New is called, because New starts
		// the reader goroutine immediately and it would race with it.
		cfg := opts.TLSConfig.Clone()
		if cfg.NextProtos == nil {
			cfg.NextProtos = []string{"imap"} // what DialTLS would have set
		}
		tc := tls.Client(raw, cfg)
		if err := tc.HandshakeContext(ctx); err != nil {
			raw.Close()
			return nil, err
		}
		return imapclient.New(tc, opts), nil
	}
}

// smtpDialViaProxy returns a go-mail DialContextFunc that routes SMTP through
// the proxy.
//
// The TLS wrapping is not optional (go-mail v0.8.2):
//
//   - client.go:1222 DialToSMTPClientWithContext only wraps its own dialer in a
//     tls.Dialer when no DialContextFunc is set. Supplying one means useSSL is
//     skipped entirely at dial time and isEncrypted stays false.
//   - client.go:1899 c.tls() is skipped when useSSL is true, so STARTTLS is
//     not attempted twice on an already-encrypted connection.
//   - smtp.go:146 smtp.NewClient decides TLS by conn.(*tls.Conn), which is
//     what plainAuth.Start checks — so a wrapped connection passes it.
//   - client.go:1257 go-mail sets its own deadline on the connection, so
//     clearing ours after the handshake is safe.
//
// Send() must therefore keep WithSSL() and an explicit WithSMTPAuth
// (SMTPAuthPlain or SMTPAuthNoAuth): AutoDiscover and Opportunistic read
// isEncrypted, which is always false here, and would pick the wrong mechanism.
func smtpDialViaProxy(d *proxy.Dialer, acct *store.Account) gomail.DialContextFunc {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		raw, err := d.DialContext(ctx, network, address)
		if err != nil {
			return nil, err
		}
		if acct.SMTPSecurity != "tls" {
			return raw, nil // starttls / none: go-mail issues STARTTLS itself
		}
		tc := tls.Client(raw, tlsConfigForHost(acct.SMTPHost))
		if err := tc.HandshakeContext(ctx); err != nil {
			raw.Close()
			return nil, err
		}
		return tc, nil
	}
}
