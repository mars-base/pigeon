// Package detect finds IMAP and SMTP settings for an email address using the
// Thunderbird ISPDB provider database (via the godwit-email/mailservers
// package), falling back to MX record inspection and a hostname guess.
package detect

import (
	"context"
	"net"
	"net/mail"
	"sort"
	"strings"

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

// Detect resolves settings for email. It makes DNS queries when the provider
// database has no entry for the address's domain.
func Detect(ctx context.Context, email string) (*Result, error) {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return nil, err
	}
	i := strings.LastIndexByte(addr.Address, '@')
	domain := strings.ToLower(addr.Address[i+1:])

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

	return &Result{
		Provider: domain,
		IMAP:     Server{Host: "imap." + domain, Port: 993, Security: "tls", Username: addr.Address},
		SMTP:     Server{Host: "smtp." + domain, Port: 465, Security: "tls", Username: addr.Address},
		Source:   "guess",
	}, nil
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
