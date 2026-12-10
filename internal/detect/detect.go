// Package detect finds IMAP and SMTP settings for an email address using the
// Thunderbird ISPDB provider database (via the godwit-email/mailservers
// package), falling back to MX record inspection and a hostname guess.
package detect

import (
	"context"
	"crypto/tls"
	"net"
	"net/mail"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/godwit-email/mailservers"
)

type Server struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Security string `json:"security"` // tls, starttls or none
	Username string `json:"username"`
}

type Result struct {
	Provider  string `json:"provider"`
	IMAP      Server `json:"imap"`
	SMTP      Server `json:"smtp"`
	HelpURL   string `json:"helpUrl,omitempty"`
	EnableURL string `json:"enableUrl,omitempty"`
	Source    string `json:"source"` // domain, mx or guess
}

type preset struct {
	provider string
	imapHost string
	imapPort int
	imapSec  string
	smtpHost string
	smtpPort int
	smtpSec  string
}

var builtinProviders = map[string]preset{
	"corp.netease.com": {
		provider: "corp.netease.com",
		imapHost: "imap.corp.netease.com",
		imapPort: 993,
		imapSec:  "tls",
		smtpHost: "smtp.corp.netease.com",
		smtpPort: 465,
		smtpSec:  "tls",
	},
}

// DialFunc establishes a TCP connection to addr. A nil DialFunc means connect
// directly. The package deliberately does not import internal/proxy or
// internal/store, so callers pass the dialer in.
type DialFunc func(ctx context.Context, network, addr string) (net.Conn, error)

// Detect resolves settings for email. It makes DNS queries when the provider
// database has no entry for the address's domain.
//
// The MX lookup always goes straight to the local resolver: it only feeds the
// embedded ISPDB, and proxying it would break split-horizon and internal
// resolvers. dial applies to the hostname probes only.
func Detect(ctx context.Context, email string, dial DialFunc) (*Result, error) {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return nil, err
	}
	i := strings.LastIndexByte(addr.Address, '@')
	domain := strings.ToLower(addr.Address[i+1:])

	if p, ok := builtinProviders[domain]; ok {
		return &Result{
			Provider: p.provider,
			IMAP:     Server{Host: p.imapHost, Port: p.imapPort, Security: p.imapSec, Username: addr.Address},
			SMTP:     Server{Host: p.smtpHost, Port: p.smtpPort, Security: p.smtpSec, Username: addr.Address},
			Source:   "domain",
		}, nil
	}

	if p, ok := mailservers.ByDomain(domain); ok {
		if r, ok := fromProvider(p, addr.Address, "domain"); ok {
			return r, nil
		}
	}

	var resolver net.Resolver
	if mxs, err := resolver.LookupMX(ctx, domain); err == nil && len(mxs) > 0 {
		sort.SliceStable(mxs, func(i, j int) bool { return mxs[i].Pref < mxs[j].Pref })
		for _, mx := range mxs {
			if p, ok := mailservers.ByMX(domain, strings.TrimSuffix(mx.Host, ".")); ok {
				if r, ok := fromProvider(p, addr.Address, "mx"); ok {
					return r, nil
				}
			}
		}
	}

	// No database entry: probe the conventional hostnames over TLS (verifying
	// the certificate and checking the protocol banner). Some private
	// deployments (e.g. corp.netease.com) serve mail from the domain itself,
	// and their certificate only covers the bare domain, so imap.<domain>
	// fails hostname verification. Fall back to the plain domain in that case.
	probe := func(ctx context.Context, host string, port int, ok func(string) bool) bool {
		return probeTLSText(ctx, dial, host, port, ok)
	}
	imapHost := pickHost(ctx, probe, "imap."+domain, domain, 993, imapBanner)
	smtpHost := pickHost(ctx, probe, "smtp."+domain, domain, 465, smtpBanner)
	return &Result{
		Provider: domain,
		IMAP:     Server{Host: imapHost, Port: 993, Security: "tls", Username: addr.Address},
		SMTP:     Server{Host: smtpHost, Port: 465, Security: "tls", Username: addr.Address},
		Source:   "guess",
	}, nil
}

const probeTimeout = 3 * time.Second

func imapBanner(b string) bool {
	return strings.HasPrefix(b, "* OK") || strings.HasPrefix(b, "* PREAUTH")
}
func smtpBanner(b string) bool { return strings.HasPrefix(b, "220") }

// pickHost returns prefixed when it answers as expected, otherwise domain if
// it does, otherwise prefixed (the conventional guess) unchanged.
func pickHost(ctx context.Context, probe func(context.Context, string, int, func(string) bool) bool, prefixed, domain string, port int, ok func(string) bool) string {
	type answer struct {
		host string
		live bool
	}
	ch := make(chan answer, 2)
	for _, h := range []string{prefixed, domain} {
		go func(h string) { ch <- answer{h, probe(ctx, h, port, ok)} }(h)
	}
	reachable := map[string]bool{}
	for range 2 {
		a := <-ch
		reachable[a.host] = a.live
	}
	if reachable[prefixed] || !reachable[domain] {
		return prefixed
	}
	return domain
}

// probeTLSText dials host:port with certificate and hostname verification and
// checks the server greeting against ok.
//
// The TLS handshake is explicit because a custom dial returns a bare
// connection, whereas tls.Dialer.DialContext would have completed it.
func probeTLSText(ctx context.Context, dial DialFunc, host string, port int, ok func(string) bool) bool {
	dctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	addr := net.JoinHostPort(host, strconv.Itoa(port))
	var (
		raw net.Conn
		err error
	)
	if dial != nil {
		raw, err = dial(dctx, "tcp", addr)
	} else {
		raw, err = (&net.Dialer{}).DialContext(dctx, "tcp", addr)
	}
	if err != nil {
		return false
	}
	defer raw.Close()

	conn := tls.Client(raw, &tls.Config{ServerName: host})
	if err := conn.HandshakeContext(dctx); err != nil {
		return false
	}
	conn.SetReadDeadline(time.Now().Add(probeTimeout))
	buf := make([]byte, 128)
	n, err := conn.Read(buf)
	if err != nil {
		return false
	}
	return ok(string(buf[:n]))
}

func fromProvider(p mailservers.Provider, email, source string) (*Result, bool) {
	imap, ok := pick(p.IMAP)
	if !ok {
		return nil, false
	}
	smtp, ok := pick(p.SMTP)
	if !ok {
		return nil, false
	}
	r := &Result{
		Provider: p.Name,
		IMAP:     convert(imap, email),
		SMTP:     convert(smtp, email),
		HelpURL:  p.HelpURL,
		Source:   source,
	}
	if p.Enable != nil {
		r.EnableURL = p.Enable.URL
	}
	return r, true
}

var securityScore = map[string]int{"tls": 3, "starttls": 2, "plain": 1}

// pick returns the most secure server entry.
func pick(list []mailservers.Server) (mailservers.Server, bool) {
	var best mailservers.Server
	bestScore := 0
	found := false
	for _, s := range list {
		if s.Type != "" || s.Host == "" {
			continue
		}
		score := securityScore[s.Security]
		if !found || score > bestScore {
			best, bestScore, found = s, score, true
		}
	}
	return best, found
}

func convert(s mailservers.Server, email string) Server {
	security := s.Security
	if security == "plain" || security == "" {
		security = "none"
	}
	username := mailservers.Login(s, email)
	if username == "" {
		username = email
	}
	return Server{Host: s.Host, Port: s.Port, Security: security, Username: username}
}
