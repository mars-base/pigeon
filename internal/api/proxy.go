package api

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/mars-base/pigeon/internal/proxy"
	"github.com/mars-base/pigeon/internal/store"
)

const (
	// proxyTestTimeout bounds a UI-triggered probe. It is far below
	// proxy.DefaultTimeout (30s), which is sized for a background sync.
	proxyTestTimeout = 8 * time.Second

	// proxyTestFallbackTarget is aimed at when no account exists yet. SOCKS5
	// and HTTP CONNECT both require a target, so there is no way to test "the
	// proxy alone"; 443 is the port least likely to be blocked.
	proxyTestFallbackTarget = "example.com:443"
)

// probeProxy is a variable so tests can stub the network call, the way
// fetchLatestRelease is stubbed in update.go.
var probeProxy = func(ctx context.Context, d *proxy.Dialer, target string) (time.Duration, error) {
	return d.Probe(ctx, target)
}

// handleTestProxy opens a tunnel through the proxy to one account's IMAP host
// and reports whether it worked. It answers "would this proxy work if it were
// enabled", so the proxyEnabled setting is deliberately ignored.
//
// A probe that ran and failed is still a successful API call: the answer
// carries the stage, which a 4xx body could not.
func (s *Server) handleTestProxy(w http.ResponseWriter, r *http.Request) {
	// The probe uses the proxy credentials and reveals where the proxy can
	// reach, so only the loopback host may run it.
	if !isLoopback(r) {
		writeError(w, http.StatusForbidden, "testing the proxy is only allowed from loopback (127.0.0.1)")
		return
	}

	var req struct {
		ProxyType          string `json:"proxyType"`
		ProxyHost          string `json:"proxyHost"`
		ProxyPort          int    `json:"proxyPort"`
		ProxyUsername      string `json:"proxyUsername"`
		ProxyPassword      string `json:"proxyPassword"`
		ProxyPasswordClear bool   `json:"proxyPasswordClear"`
		AccountID          int64  `json:"accountId"`
	}
	if !readJSON(w, r, &req) {
		return
	}

	// An empty password means "keep the stored one", matching
	// handleUpdateSettings; a clear flag drops it without saving that.
	password := req.ProxyPassword
	if password == "" && !req.ProxyPasswordClear {
		stored, err := s.Store.SecretSetting(proxy.SecretKey)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		password = stored
	}

	cfg, err := proxy.FromSettings(map[string]string{
		proxy.KeyEnabled:  "true",
		proxy.KeyType:     req.ProxyType,
		proxy.KeyHost:     req.ProxyHost,
		proxy.KeyPort:     strconv.Itoa(req.ProxyPort),
		proxy.KeyUsername: req.ProxyUsername,
	}, password)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	target, account, err := s.proxyTestTarget(req.AccountID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "account not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Both bounds matter: Dialer.Timeout covers the dial and the handshake
	// deadline guard, the context covers the store reads.
	ctx, cancel := context.WithTimeout(r.Context(), proxyTestTimeout)
	defer cancel()
	dialer := &proxy.Dialer{Config: cfg, Timeout: proxyTestTimeout}

	elapsed, err := probeProxy(ctx, dialer, target)

	var stage, detail string
	if err != nil {
		detail = err.Error()
		var pe *proxy.Error
		if errors.As(err, &pe) {
			stage = pe.Stage
		}
	}
	s.Log.Info("proxy test", "ok", err == nil, "stage", stage, "proxy", cfg.String(),
		"target", target, "elapsedMs", elapsed.Milliseconds())

	// Named detail, not error, so it never collides with the {"error": …} shape.
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        err == nil,
		"stage":     stage,
		"proxy":     cfg.String(),
		"target":    target,
		"account":   account,
		"elapsedMs": elapsed.Milliseconds(),
		"detail":    detail,
	})
}

// proxyTestTarget picks what the tunnel aims at: the requested account, else
// the first account opted into the proxy, else the first account, else a
// neutral fallback. A fixed target would miss the commonest real failure — a
// proxy that allows 443 but blocks 993.
func (s *Server) proxyTestTarget(accountID int64) (target, account string, err error) {
	if accountID != 0 {
		acc, err := s.Store.GetAccount(accountID)
		if err != nil {
			return "", "", err
		}
		return net.JoinHostPort(acc.IMAPHost, strconv.Itoa(acc.IMAPPort)), acc.Email, nil
	}
	accounts, err := s.Store.ListAccounts()
	if err != nil {
		return "", "", err
	}
	if len(accounts) == 0 {
		return proxyTestFallbackTarget, "", nil
	}
	pick := accounts[0]
	for _, acc := range accounts {
		if acc.UseProxy {
			pick = acc
			break
		}
	}
	return net.JoinHostPort(pick.IMAPHost, strconv.Itoa(pick.IMAPPort)), pick.Email, nil
}
