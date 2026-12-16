package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mars-base/pigeon/internal/proxy"
	"github.com/mars-base/pigeon/internal/store"
)

// probeCall is what the stubbed prober observed.
type probeCall struct {
	cfg    proxy.Config
	target string
}

// stubProbe replaces the network call and restores it when the test ends.
func stubProbe(t *testing.T, fn func(cfg proxy.Config, target string) error) *[]probeCall {
	t.Helper()
	calls := &[]probeCall{}
	orig := probeProxy
	probeProxy = func(_ context.Context, d *proxy.Dialer, target string) (time.Duration, error) {
		*calls = append(*calls, probeCall{cfg: d.Config, target: target})
		if err := fn(d.Config, target); err != nil {
			return 12 * time.Millisecond, err
		}
		return 12 * time.Millisecond, nil
	}
	t.Cleanup(func() { probeProxy = orig })
	return calls
}

func okProbe(t *testing.T) *[]probeCall {
	t.Helper()
	return stubProbe(t, func(proxy.Config, string) error { return nil })
}

func addProxyTestAccount(t *testing.T, s *Server, email, imapHost string, imapPort int) int64 {
	t.Helper()
	id, err := s.Store.CreateAccount(&store.Account{
		Name: email, Email: email, Username: email,
		IMAPHost: imapHost, IMAPPort: imapPort, IMAPSecurity: "tls",
		SMTPHost: "smtp.example.com", SMTPPort: 465, SMTPSecurity: "tls", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount(%s): %v", email, err)
	}
	return id
}

func validProxyBody() map[string]any {
	return map[string]any{
		"proxyType": "socks5",
		"proxyHost": "127.0.0.1",
		"proxyPort": 1080,
	}
}

func TestProxyTestRequiresLoopback(t *testing.T) {
	s, h := newTestHandler(t)
	okProbe(t)

	token, _, err := s.Store.CreateToken("remote-proxy-test", 0)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}

	rec := request(t, h, http.MethodPost, "/api/proxy/test", validProxyBody(), remoteAddr, token)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("remote status = %d, want 403: %s", rec.Code, rec.Body)
	}
	if got := decode[map[string]any](t, rec); got["error"] == nil || got["error"] == "" {
		t.Fatalf("403 body = %v, want an error message", got)
	}

	// Without credentials a remote request never reaches the handler.
	if rec := request(t, h, http.MethodPost, "/api/proxy/test", validProxyBody(), remoteAddr, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("remote without a token status = %d, want 401: %s", rec.Code, rec.Body)
	}

	if rec := request(t, h, http.MethodPost, "/api/proxy/test", validProxyBody(), loopbackAddr, ""); rec.Code == http.StatusForbidden {
		t.Fatalf("loopback was refused: %s", rec.Body)
	}
}

// The probe reports on the form in front of the user; it must never save.
func TestProxyTestNeverWrites(t *testing.T) {
	_, h := newTestHandler(t)
	snapshot := func() string {
		t.Helper()
		return request(t, h, http.MethodGet, "/api/settings", nil, loopbackAddr, "").Body.String()
	}
	stubProbe(t, func(proxy.Config, string) error {
		return &proxy.Error{Stage: "auth", Proxy: "socks5 127.0.0.1:1080", Target: "imap.example.com:993"}
	})

	before := snapshot()
	for _, body := range []map[string]any{
		validProxyBody(),
		{"proxyType": "http", "proxyHost": "10.0.0.9", "proxyPort": 3128, "proxyUsername": "alice"},
		{"proxyType": "ftp", "proxyHost": "127.0.0.1", "proxyPort": 1080}, // rejected, 400
	} {
		request(t, h, http.MethodPost, "/api/proxy/test", body, loopbackAddr, "")
	}
	if after := snapshot(); after != before {
		t.Fatalf("the proxy test changed settings:\n before %s\n after  %s", before, after)
	}
}

func TestProxyTestInvalidConfig(t *testing.T) {
	_, h := newTestHandler(t)
	okProbe(t)

	invalid := []struct {
		name string
		body map[string]any
	}{
		{"unknown protocol", map[string]any{"proxyType": "ftp", "proxyHost": "127.0.0.1", "proxyPort": 1080}},
		{"missing protocol", map[string]any{"proxyHost": "127.0.0.1", "proxyPort": 1080}},
		{"empty host", map[string]any{"proxyType": "socks5", "proxyHost": "", "proxyPort": 1080}},
		{"port zero", map[string]any{"proxyType": "socks5", "proxyHost": "127.0.0.1", "proxyPort": 0}},
		{"port too large", map[string]any{"proxyType": "socks5", "proxyHost": "127.0.0.1", "proxyPort": 70000}},
		{"host with a scheme", map[string]any{"proxyType": "socks5", "proxyHost": "socks5://127.0.0.1", "proxyPort": 1080}},
		{"host with a path", map[string]any{"proxyType": "socks5", "proxyHost": "127.0.0.1/x", "proxyPort": 1080}},
		{"password with a control character", map[string]any{"proxyType": "socks5", "proxyHost": "127.0.0.1", "proxyPort": 1080, "proxyPassword": "pw\x00"}},
	}
	for _, c := range invalid {
		t.Run(c.name, func(t *testing.T) {
			rec := request(t, h, http.MethodPost, "/api/proxy/test", c.body, loopbackAddr, "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body)
			}
			if got := decode[map[string]any](t, rec); got["error"] == nil || got["error"] == "" {
				t.Fatalf("400 body = %v, want an error message", got)
			}
		})
	}

	// A bodyless POST is a client mistake, not a proxy failure.
	if rec := request(t, h, http.MethodPost, "/api/proxy/test", nil, loopbackAddr, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("bodyless status = %d, want 400: %s", rec.Code, rec.Body)
	}
}

// The proxyEnabled checkbox decides whether mail traffic uses the proxy. The
// test answers whether it *would* work, so the flag must not disable it.
func TestProxyTestIgnoresEnabledFlag(t *testing.T) {
	_, h := newTestHandler(t)
	calls := okProbe(t)

	rec := request(t, h, http.MethodPost, "/api/proxy/test", map[string]any{
		"proxyType": "socks5", "proxyHost": "127.0.0.1", "proxyPort": 1080,
	}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	if len(*calls) != 1 || !(*calls)[0].cfg.Enabled() {
		t.Fatalf("prober saw %+v, want one enabled config", *calls)
	}
}

func TestProxyTestUsesStoredPassword(t *testing.T) {
	_, h := newTestHandler(t)
	const password = "s3cr3t-proxy-pw"

	rec := request(t, h, http.MethodPut, "/api/settings", map[string]any{
		"proxyEnabled": true, "proxyType": "socks5", "proxyHost": "127.0.0.1",
		"proxyPort": 1080, "proxyUsername": "alice", "proxyPassword": password,
	}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want 200: %s", rec.Code, rec.Body)
	}

	calls := okProbe(t)
	rec = request(t, h, http.MethodPost, "/api/proxy/test", validProxyBody(), loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	if got := (*calls)[0].cfg.Password; got != password {
		t.Fatalf("prober saw password %q, want the stored one", got)
	}
	if strings.Contains(rec.Body.String(), password) {
		t.Fatalf("the response echoed the proxy password: %s", rec.Body)
	}

	// An explicit clear must not silently fall back to the stored secret.
	calls = okProbe(t)
	rec = request(t, h, http.MethodPost, "/api/proxy/test", map[string]any{
		"proxyType": "socks5", "proxyHost": "127.0.0.1", "proxyPort": 1080,
		"proxyPasswordClear": true,
	}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("clear status = %d, want 200: %s", rec.Code, rec.Body)
	}
	if got := (*calls)[0].cfg.Password; got != "" {
		t.Fatalf("prober saw password %q after an explicit clear", got)
	}
}

func TestProxyTestNeverEchoesPassword(t *testing.T) {
	_, h := newTestHandler(t)
	const password = "sup3r-s3cret-pw"
	stubProbe(t, func(proxy.Config, string) error {
		return &proxy.Error{Stage: "auth", Proxy: "socks5 127.0.0.1:1080", Target: "imap.example.com:993"}
	})

	rec := request(t, h, http.MethodPost, "/api/proxy/test", map[string]any{
		"proxyType": "socks5", "proxyHost": "127.0.0.1", "proxyPort": 1080,
		"proxyUsername": "alice", "proxyPassword": password,
	}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), password) {
		t.Fatalf("the response echoed the proxy password: %s", rec.Body)
	}
}

// A probe that ran and failed is still a successful API call: only 200 can
// carry the stage, because api() surfaces nothing but error and code otherwise.
func TestProxyTestReportsFailure(t *testing.T) {
	_, h := newTestHandler(t)
	stubProbe(t, func(proxy.Config, string) error {
		return &proxy.Error{
			Stage: "auth", Proxy: "socks5 127.0.0.1:1080", Target: "imap.example.com:993",
			Err: context.DeadlineExceeded,
		}
	})

	rec := request(t, h, http.MethodPost, "/api/proxy/test", validProxyBody(), loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	got := decode[map[string]any](t, rec)
	if got["ok"] != false || got["stage"] != "auth" {
		t.Fatalf("body = %v, want ok=false stage=auth", got)
	}
	if detail, _ := got["detail"].(string); detail == "" {
		t.Fatalf("body = %v, want a detail string", got)
	}
	if got["proxy"] != "socks5 127.0.0.1:1080" {
		t.Fatalf("proxy = %v, want the credential-free description", got["proxy"])
	}
}

func TestProxyTestReportsSuccess(t *testing.T) {
	_, h := newTestHandler(t)
	okProbe(t)

	rec := request(t, h, http.MethodPost, "/api/proxy/test", validProxyBody(), loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	got := decode[map[string]any](t, rec)
	if got["ok"] != true || got["stage"] != "" || got["detail"] != "" {
		t.Fatalf("body = %v, want a clean success", got)
	}
}

func TestProxyTestTargetSelection(t *testing.T) {
	t.Run("no accounts", func(t *testing.T) {
		_, h := newTestHandler(t)
		calls := okProbe(t)

		rec := request(t, h, http.MethodPost, "/api/proxy/test", validProxyBody(), loopbackAddr, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
		}
		if (*calls)[0].target != "example.com:443" {
			t.Fatalf("target = %q, want the fallback", (*calls)[0].target)
		}
		if got := decode[map[string]any](t, rec); got["account"] != "" {
			t.Fatalf("account = %v, want empty", got["account"])
		}
	})

	t.Run("one account", func(t *testing.T) {
		s, h := newTestHandler(t)
		addProxyTestAccount(t, s, "solo@example.com", "imap.solo.example", 993)
		calls := okProbe(t)

		rec := request(t, h, http.MethodPost, "/api/proxy/test", validProxyBody(), loopbackAddr, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
		}
		if (*calls)[0].target != "imap.solo.example:993" {
			t.Fatalf("target = %q, want the account's IMAP host", (*calls)[0].target)
		}
		got := decode[map[string]any](t, rec)
		if got["target"] != "imap.solo.example:993" || got["account"] != "solo@example.com" {
			t.Fatalf("body = %v, want the account target named", got)
		}
	})

	t.Run("prefers an opted-in account", func(t *testing.T) {
		s, h := newTestHandler(t)
		addProxyTestAccount(t, s, "direct@example.com", "imap.direct.example", 993)
		opted := addProxyTestAccount(t, s, "proxied@example.com", "imap.proxied.example", 1993)
		if err := s.Store.SetAccountUseProxy(opted, true); err != nil {
			t.Fatalf("SetAccountUseProxy: %v", err)
		}
		calls := okProbe(t)

		if rec := request(t, h, http.MethodPost, "/api/proxy/test", validProxyBody(), loopbackAddr, ""); rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
		}
		if (*calls)[0].target != "imap.proxied.example:1993" {
			t.Fatalf("target = %q, want the opted-in account", (*calls)[0].target)
		}
	})

	t.Run("explicit accountId", func(t *testing.T) {
		s, h := newTestHandler(t)
		addProxyTestAccount(t, s, "first@example.com", "imap.first.example", 993)
		second := addProxyTestAccount(t, s, "second@example.com", "imap.second.example", 1993)
		calls := okProbe(t)

		body := validProxyBody()
		body["accountId"] = second
		if rec := request(t, h, http.MethodPost, "/api/proxy/test", body, loopbackAddr, ""); rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
		}
		if (*calls)[0].target != "imap.second.example:1993" {
			t.Fatalf("target = %q, want the requested account", (*calls)[0].target)
		}

		body["accountId"] = 99999
		rec := request(t, h, http.MethodPost, "/api/proxy/test", body, loopbackAddr, "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("unknown account status = %d, want 404: %s", rec.Code, rec.Body)
		}
		if got := decode[map[string]any](t, rec); got["error"] == nil || got["error"] == "" {
			t.Fatalf("404 body = %v, want an error message", got)
		}
	})
}

// api() returns null for a non-JSON 2xx body without raising, which would
// read as "no result" in the UI. Every path must answer with JSON.
func TestProxyTestAlwaysJSON(t *testing.T) {
	s, h := newTestHandler(t)
	stubProbe(t, func(proxy.Config, string) error {
		return &proxy.Error{Stage: "target", Proxy: "socks5 127.0.0.1:1080", Target: "x:1"}
	})
	token, _, err := s.Store.CreateToken("json-proxy-test", 0)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}

	cases := []struct {
		name   string
		body   map[string]any
		remote string
		token  string
	}{
		{"success", validProxyBody(), loopbackAddr, ""},
		{"probe failure", validProxyBody(), loopbackAddr, ""},
		{"invalid config", map[string]any{"proxyType": "ftp", "proxyHost": "h", "proxyPort": 1}, loopbackAddr, ""},
		{"not loopback", validProxyBody(), remoteAddr, token},
		{"unknown account", map[string]any{"proxyType": "socks5", "proxyHost": "127.0.0.1", "proxyPort": 1080, "accountId": 99999}, loopbackAddr, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := request(t, h, http.MethodPost, "/api/proxy/test", c.body, c.remote, c.token)
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				t.Fatalf("Content-Type = %q, want JSON", ct)
			}
			var v map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
				t.Fatalf("body %q is not JSON: %v", rec.Body.String(), err)
			}
			if v["error"] == nil && v["ok"] == nil {
				t.Fatalf("body = %v, want either ok or error", v)
			}
		})
	}
}
