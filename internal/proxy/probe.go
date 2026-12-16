package proxy

import (
	"context"
	"time"
)

// Probe dials target through the proxy and closes the connection at once. It
// answers "can this proxy open a tunnel to target", not "is the mail server
// healthy": no application-level bytes are exchanged. The returned duration
// covers the dial plus the handshake.
//
// Errors are *Error, so callers can read Stage. Probe owns the connection
// lifecycle on purpose — DialContext hands back a conn with no deadline,
// meant for a long-lived session, and a caller that forgets to close it would
// leak a live tunnel.
func (d *Dialer) Probe(ctx context.Context, target string) (time.Duration, error) {
	start := time.Now()
	conn, err := d.DialContext(ctx, "tcp", target)
	elapsed := time.Since(start)
	if err != nil {
		return elapsed, err
	}
	conn.Close()
	return elapsed, nil
}
