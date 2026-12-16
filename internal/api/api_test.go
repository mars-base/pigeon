package api

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/mars-base/pigeon/internal/i18n"
	"github.com/mars-base/pigeon/internal/mailer"
	"github.com/mars-base/pigeon/internal/store"
)

const loopbackAddr = "127.0.0.1:54321"

const remoteAddr = "198.51.100.7:40000"

func newTestHandler(t *testing.T) (*Server, http.Handler) {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	webFS := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html>ok</html>")}}
	s := New(st, mailer.New(st, log), log, "test-version", webFS)
	return s, s.Handler()
}

func request(t *testing.T, h http.Handler, method, path string, body any, remote, token string) *httptest.ResponseRecorder {
	t.Helper()
	return do(t, h, method, path, body, remote, func(req *http.Request) {
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	})
}

// do issues a request and applies mutate before it is served.
func do(t *testing.T, h http.Handler, method, path string, body any, remote string, mutate func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rd)
	req.RemoteAddr = remote
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if mutate != nil {
		mutate(req)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return v
}

func TestHealthIsPublic(t *testing.T) {
	_, h := newTestHandler(t)
	rec := request(t, h, http.MethodGet, "/api/health", nil, remoteAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	got := decode[map[string]any](t, rec)
	if got["ok"] != true || got["version"] != "test-version" {
		t.Fatalf("health = %v", got)
	}
}

func TestAuth(t *testing.T) {
	s, h := newTestHandler(t)

	rec := request(t, h, http.MethodGet, "/api/accounts", nil, remoteAddr, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("remote without token status = %d, want 401", rec.Code)
	}

	rec = request(t, h, http.MethodGet, "/api/accounts", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("loopback without token status = %d, want 200", rec.Code)
	}

	token, _, err := s.Store.CreateToken("test", 0)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	rec = request(t, h, http.MethodGet, "/api/accounts", nil, remoteAddr, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("remote with token status = %d, want 200", rec.Code)
	}
	rec = request(t, h, http.MethodGet, "/api/accounts", nil, remoteAddr, "pigeon_bogus")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("remote with bad token status = %d, want 401", rec.Code)
	}
	rec = request(t, h, http.MethodGet, "/api/accounts", nil, loopbackAddr, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("loopback with valid token status = %d, want 200", rec.Code)
	}
	rec = request(t, h, http.MethodGet, "/api/accounts", nil, loopbackAddr, "pigeon_bogus")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("loopback with bad token status = %d, want 401", rec.Code)
	}

	rec = request(t, h, http.MethodOptions, "/api/accounts", nil, remoteAddr, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("missing CORS header")
	}
}

func TestSessionAuth(t *testing.T) {
	s, h := newTestHandler(t)
	token, tok, err := s.Store.CreateToken("browser", 0)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}

	createSession := func(t *testing.T, token string, mutate func(*http.Request)) *http.Cookie {
		t.Helper()
		rec := do(t, h, http.MethodPost, "/api/session", map[string]string{"token": token}, remoteAddr, mutate)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("POST /api/session status = %d, body %s", rec.Code, rec.Body.String())
		}
		cookies := rec.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("cookies = %v, want exactly one", cookies)
		}
		return cookies[0]
	}

	c := createSession(t, token, nil)
	if c.Name != sessionCookieName || c.Value != token {
		t.Fatalf("cookie = %+v", c)
	}
	if !c.HttpOnly || c.Path != "/" || c.Secure || c.SameSite != http.SameSiteLaxMode || c.MaxAge != sessionMaxAge {
		t.Fatalf("cookie attributes = %+v", c)
	}

	// Cookie alone authenticates remote requests.
	rec := do(t, h, http.MethodGet, "/api/accounts", nil, remoteAddr, func(req *http.Request) {
		req.AddCookie(c)
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("cookie auth status = %d, want 200", rec.Code)
	}

	// Bad tokens are rejected without setting a cookie.
	for _, body := range []map[string]string{{"token": "pigeon_bogus"}, {}} {
		rec = request(t, h, http.MethodPost, "/api/session", body, remoteAddr, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("POST /api/session %v status = %d, want 401", body, rec.Code)
		}
		if len(rec.Result().Cookies()) != 0 {
			t.Fatalf("POST /api/session %v must not set a cookie", body)
		}
	}

	// Malformed JSON is a 400, not a 401.
	raw := httptest.NewRequest(http.MethodPost, "/api/session", strings.NewReader("{"))
	raw.RemoteAddr = remoteAddr
	raw.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, raw)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("malformed JSON status = %d, want 400", rec.Code)
	}

	// Secure is set for TLS and for an HTTPS reverse proxy.
	if sc := createSession(t, token, func(req *http.Request) {
		req.Header.Set("X-Forwarded-Proto", "https")
	}); !sc.Secure {
		t.Fatalf("X-Forwarded-Proto https cookie not Secure: %+v", sc)
	}
	if sc := createSession(t, token, func(req *http.Request) {
		req.TLS = &tls.ConnectionState{}
	}); !sc.Secure {
		t.Fatalf("TLS cookie not Secure: %+v", sc)
	}

	// CSRF: cookie-authenticated writes need a matching Origin.
	withCookie := func(req *http.Request) { req.AddCookie(c) }
	evilOrigin := func(req *http.Request) { req.Header.Set("Origin", "http://evil.example") }
	expiredToken, _, err := s.Store.CreateToken("expired", time.Now().Add(-time.Minute).Unix())
	if err != nil {
		t.Fatalf("CreateToken expired: %v", err)
	}
	withExpiredCookie := func(req *http.Request) {
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: expiredToken})
	}
	withExpiredBearer := func(req *http.Request) {
		req.Header.Set("Authorization", "Bearer "+expiredToken)
	}
	cases := []struct {
		name   string
		method string
		path   string
		body   any
		remote string
		mutate func(*http.Request)
		want   int
	}{
		{"cookie write cross-origin", http.MethodPut, "/api/settings", map[string]string{"lang": "zh"}, remoteAddr,
			func(req *http.Request) { withCookie(req); evilOrigin(req) }, http.StatusForbidden},
		{"cookie write same origin", http.MethodPut, "/api/settings", map[string]string{"lang": "zh"}, remoteAddr,
			func(req *http.Request) {
				withCookie(req)
				req.Header.Set("Origin", "http://"+req.Host)
			}, http.StatusOK},
		{"cookie write no origin", http.MethodPut, "/api/settings", map[string]string{"lang": "zh"}, remoteAddr, withCookie, http.StatusOK},
		{"cookie read cross-origin", http.MethodGet, "/api/accounts", nil, remoteAddr,
			func(req *http.Request) { withCookie(req); evilOrigin(req) }, http.StatusOK},
		{"bearer write cross-origin", http.MethodPut, "/api/settings", map[string]string{"lang": "zh"}, remoteAddr,
			func(req *http.Request) {
				req.Header.Set("Authorization", "Bearer "+token)
				evilOrigin(req)
			}, http.StatusOK},
		{"loopback cookie write cross-origin", http.MethodPut, "/api/settings", map[string]string{"lang": "zh"}, loopbackAddr,
			func(req *http.Request) { withCookie(req); evilOrigin(req) }, http.StatusForbidden},
		{"loopback without credentials", http.MethodPut, "/api/settings", map[string]string{"lang": "zh"}, loopbackAddr,
			evilOrigin, http.StatusOK},
		{"loopback expired bearer", http.MethodGet, "/api/accounts", nil, loopbackAddr, withExpiredBearer, http.StatusUnauthorized},
		{"loopback expired cookie", http.MethodGet, "/api/accounts", nil, loopbackAddr, withExpiredCookie, http.StatusUnauthorized},
		{"remote expired bearer", http.MethodGet, "/api/accounts", nil, remoteAddr, withExpiredBearer, http.StatusUnauthorized},
	}
	for _, tc := range cases {
		rec = do(t, h, tc.method, tc.path, tc.body, tc.remote, tc.mutate)
		if rec.Code != tc.want {
			t.Fatalf("%s status = %d, want %d (body %s)", tc.name, rec.Code, tc.want, rec.Body.String())
		}
	}

	// Logout clears the cookie.
	rec = request(t, h, http.MethodDelete, "/api/session", nil, remoteAddr, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE /api/session status = %d, want 204", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != sessionCookieName || cookies[0].Value != "" || cookies[0].MaxAge > 0 {
		t.Fatalf("logout cookies = %+v", cookies)
	}

	// Revoking the token invalidates live sessions immediately.
	if err := s.Store.RevokeToken(tok.ID); err != nil {
		t.Fatalf("RevokeToken: %v", err)
	}
	rec = do(t, h, http.MethodGet, "/api/accounts", nil, remoteAddr, withCookie)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked token status = %d, want 401", rec.Code)
	}
}

func TestMCPInitializeOverHTTP(t *testing.T) {
	_, h := newTestHandler(t)
	body := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "test", "version": "0"},
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(b))
	req.RemoteAddr = loopbackAddr
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("MCP initialize status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "pigeon") {
		t.Fatalf("MCP initialize response missing server name: %s", rec.Body.String())
	}
}

func TestAccountCRUD(t *testing.T) {
	srv, h := newTestHandler(t)

	payload := map[string]any{
		"email":    "alice@example.com",
		"password": "secret-pw",
		"imapHost": "imap.example.com",
		"smtpHost": "smtp.example.com",
	}
	rec := request(t, h, http.MethodPost, "/api/accounts", payload, loopbackAddr, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", rec.Code, rec.Body.String())
	}
	created := decode[store.Account](t, rec)
	if created.ID == 0 || created.Name != "alice" {
		t.Fatalf("created account = %+v", created)
	}
	if created.IMAPPort != 993 || created.SMTPPort != 465 || created.IMAPSecurity != "tls" {
		t.Fatalf("defaults not applied: %+v", created)
	}

	rec = request(t, h, http.MethodGet, "/api/accounts", nil, loopbackAddr, "")
	accounts := decode[[]store.Account](t, rec)
	if len(accounts) != 1 || accounts[0].ID != created.ID {
		t.Fatalf("accounts = %+v", accounts)
	}

	update := map[string]any{
		"email":        "alice@example.com",
		"name":         "Alice",
		"username":     "alice@example.com",
		"imapHost":     "imap.example.com",
		"imapPort":     993,
		"imapSecurity": "tls",
		"smtpHost":     "smtp.example.com",
		"smtpPort":     465,
		"smtpSecurity": "tls",
	}
	rec = request(t, h, http.MethodPut, "/api/accounts/"+itoa(created.ID), update, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", rec.Code, rec.Body.String())
	}
	updated := decode[store.Account](t, rec)
	if updated.Name != "Alice" {
		t.Fatalf("updated name = %q", updated.Name)
	}

	// PATCH changes only the display name and keeps the rest intact.
	rec = request(t, h, http.MethodPatch, "/api/accounts/"+itoa(created.ID), map[string]any{"name": " Alice Cooper "}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("patch status = %d, body = %s", rec.Code, rec.Body.String())
	}
	patched := decode[store.Account](t, rec)
	if patched.Name != "Alice Cooper" {
		t.Fatalf("patched name = %q, want trimmed", patched.Name)
	}
	if patched.Email != "alice@example.com" || patched.IMAPHost != "imap.example.com" || patched.IMAPPort != 993 {
		t.Fatalf("patch clobbered other fields: %+v", patched)
	}

	// PATCH updates just the signature, preserving everything else.
	sig := "Sent from Pigeon\n\n-- \nAda"
	rec = request(t, h, http.MethodPatch, "/api/accounts/"+itoa(created.ID), map[string]any{"signature": sig}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("patch signature status = %d, body = %s", rec.Code, rec.Body.String())
	}
	sigAcct := decode[store.Account](t, rec)
	if sigAcct.Signature != sig || sigAcct.Name != "Alice Cooper" || sigAcct.Email != "alice@example.com" {
		t.Fatalf("signature patch = %+v", sigAcct)
	}

	rec = request(t, h, http.MethodPatch, "/api/accounts/"+itoa(created.ID), map[string]any{"name": "  "}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty patch name status = %d, want 400", rec.Code)
	}

	// PATCH can also replace just the stored password.
	rec = request(t, h, http.MethodPatch, "/api/accounts/"+itoa(created.ID), map[string]any{"password": "new-app-pw"}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("patch password status = %d, body = %s", rec.Code, rec.Body.String())
	}
	pw, err := srv.Store.AccountPassword(created.ID)
	if err != nil {
		t.Fatalf("AccountPassword: %v", err)
	}
	if pw != "new-app-pw" {
		t.Fatalf("password = %q, want updated", pw)
	}
	rec = request(t, h, http.MethodPatch, "/api/accounts/"+itoa(created.ID), map[string]any{"password": ""}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty patch password status = %d, want 400", rec.Code)
	}

	// PATCH can toggle the lock flag.
	rec = request(t, h, http.MethodPatch, "/api/accounts/"+itoa(created.ID), map[string]any{"locked": true}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("patch locked status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if lockedAcc := decode[store.Account](t, rec); !lockedAcc.Locked {
		t.Fatal("patch locked did not set the flag")
	}
	if acct, err := srv.Store.GetAccount(created.ID); err != nil || !acct.Locked {
		t.Fatalf("store lock state = %+v, err = %v, want locked", acct, err)
	}
	rec = request(t, h, http.MethodPatch, "/api/accounts/"+itoa(created.ID), map[string]any{"locked": false}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("patch unlock status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if lockedAcc := decode[store.Account](t, rec); lockedAcc.Locked {
		t.Fatal("patch unlock did not clear the flag")
	}

	// Changing the lock is loopback-only: remote API clients are rejected.
	token, _, err := srv.Store.CreateToken("remote-lock", 0)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	rec = request(t, h, http.MethodPatch, "/api/accounts/"+itoa(created.ID), map[string]any{"locked": true}, remoteAddr, token)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("remote patch locked status = %d, want 403", rec.Code)
	}
	if acct, err := srv.Store.GetAccount(created.ID); err != nil || acct.Locked {
		t.Fatalf("remote lock change leaked: %+v, err = %v", acct, err)
	}

	rec = request(t, h, http.MethodPatch, "/api/accounts/"+itoa(created.ID), map[string]any{}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty patch status = %d, want 400", rec.Code)
	}

	rec = request(t, h, http.MethodPatch, "/api/accounts/99999", map[string]any{"name": "X"}, loopbackAddr, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("patch unknown account status = %d, want 404", rec.Code)
	}

	rec = request(t, h, http.MethodPatch, "/api/accounts/99999", map[string]any{"locked": true}, loopbackAddr, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("patch locked unknown account status = %d, want 404", rec.Code)
	}

	invalid := map[string]any{"email": "not-an-email"}
	rec = request(t, h, http.MethodPost, "/api/accounts", invalid, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid create status = %d, want 400", rec.Code)
	}

	if err := srv.Store.SetAccountLocked(created.ID, true); err != nil {
		t.Fatalf("SetAccountLocked: %v", err)
	}
	rec = request(t, h, http.MethodDelete, "/api/accounts/"+itoa(created.ID), nil, loopbackAddr, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("delete locked account status = %d, want 409", rec.Code)
	}
	if _, err := srv.Store.GetAccount(created.ID); err != nil {
		t.Fatalf("locked account was deleted: %v", err)
	}
	if err := srv.Store.SetAccountLocked(created.ID, false); err != nil {
		t.Fatalf("SetAccountLocked: %v", err)
	}

	rec = request(t, h, http.MethodDelete, "/api/accounts/"+itoa(created.ID), nil, loopbackAddr, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, body = %s", rec.Code, rec.Body.String())
	}
	rec = request(t, h, http.MethodDelete, "/api/accounts/"+itoa(created.ID), nil, loopbackAddr, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("second delete status = %d, want 404", rec.Code)
	}
}

func TestAccountUseProxyAPI(t *testing.T) {
	srv, h := newTestHandler(t)

	payload := map[string]any{
		"email":    "gmail@example.com",
		"password": "secret-pw",
		"imapHost": "imap.gmail.com",
		"smtpHost": "smtp.gmail.com",
		// The full account payload must not carry the opt-in: a newly added
		// account has to connect directly until it is explicitly ticked.
		"useProxy": true,
	}
	rec := request(t, h, http.MethodPost, "/api/accounts", payload, loopbackAddr, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", rec.Code, rec.Body.String())
	}
	created := decode[store.Account](t, rec)
	if created.UseProxy {
		t.Fatal("POST /api/accounts honoured useProxy; a new account must default to direct")
	}

	path := "/api/accounts/" + itoa(created.ID)
	rec = request(t, h, http.MethodPatch, path, map[string]any{"useProxy": true}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("patch useProxy status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if acct := decode[store.Account](t, rec); !acct.UseProxy {
		t.Fatal("patch useProxy did not set the flag")
	}
	if acct, err := srv.Store.GetAccount(created.ID); err != nil || !acct.UseProxy {
		t.Fatalf("store opt-in state = %+v, err = %v, want opted in", acct, err)
	}

	rec = request(t, h, http.MethodPatch, path, map[string]any{"useProxy": false}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("patch opt-out status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if acct := decode[store.Account](t, rec); acct.UseProxy {
		t.Fatal("patch useProxy:false did not clear the flag")
	}

	// Routing an account's credentials through a third-party server is as
	// sensitive as the lock flag, so remote API clients are rejected.
	token, _, err := srv.Store.CreateToken("remote-proxy", 0)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	rec = request(t, h, http.MethodPatch, path, map[string]any{"useProxy": true}, remoteAddr, token)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("remote patch useProxy status = %d, want 403", rec.Code)
	}
	if acct, err := srv.Store.GetAccount(created.ID); err != nil || acct.UseProxy {
		t.Fatalf("remote opt-in change leaked: %+v, err = %v", acct, err)
	}

	rec = request(t, h, http.MethodPatch, "/api/accounts/99999", map[string]any{"useProxy": true}, loopbackAddr, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("patch useProxy unknown account status = %d, want 404", rec.Code)
	}
}

func TestSendRejectsInvalidAttachment(t *testing.T) {
	s, h := newTestHandler(t)
	acctID, err := s.Store.CreateAccount(&store.Account{
		Name: "Alice", Email: "alice@example.com", Username: "alice@example.com",
		IMAPHost: "imap.example.com", IMAPPort: 993, IMAPSecurity: "tls",
		SMTPHost: "smtp.example.com", SMTPPort: 465, SMTPSecurity: "tls", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	// Attachment validation runs before dialing SMTP, so no network is involved.
	rec := request(t, h, http.MethodPost, "/api/accounts/"+itoa(acctID)+"/send", map[string]any{
		"to":      []string{"bob@example.com"},
		"subject": "hi",
		"text":    "hello",
		"attachments": []map[string]any{
			{"filename": "a.txt", "content": "not-base64!"},
		},
	}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad attachment status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "a.txt") {
		t.Fatalf("error does not name the attachment: %s", rec.Body.String())
	}
}

func TestMessagesAndSearch(t *testing.T) {
	s, h := newTestHandler(t)

	acctID, err := s.Store.CreateAccount(&store.Account{
		Name: "Alice", Email: "alice@example.com", Username: "alice@example.com",
		IMAPHost: "imap.example.com", IMAPPort: 993, IMAPSecurity: "tls",
		SMTPHost: "smtp.example.com", SMTPPort: 465, SMTPSecurity: "tls", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	boxID, err := s.Store.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "INBOX", Path: "INBOX"})
	if err != nil {
		t.Fatalf("UpsertMailbox: %v", err)
	}
	if err := s.Store.UpdateMailboxCounts(boxID, 1, 1); err != nil {
		t.Fatalf("UpdateMailboxCounts: %v", err)
	}
	if err := s.Store.UpsertMessage(&store.Message{
		AccountID: acctID, MailboxID: boxID, UID: 1,
		Subject: "Hello Pigeon", From: []store.Address{{Name: "Bob", Address: "bob@example.com"}},
		To:   []store.Address{{Address: "alice@example.com"}},
		Date: 1700000000, Snippet: "welcome to pigeon", BodyText: "welcome to pigeon, full text here",
		BodyLoaded: true,
	}); err != nil {
		t.Fatalf("UpsertMessage: %v", err)
	}
	msgs, _ := s.Store.ListMessages(boxID, store.ListOptions{})
	if len(msgs) != 1 {
		t.Fatalf("seeded messages = %d", len(msgs))
	}
	msgID := msgs[0].ID

	rec := request(t, h, http.MethodGet, "/api/mailboxes/"+itoa(boxID)+"/messages?limit=10", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list messages status = %d", rec.Code)
	}
	if got := decode[[]store.Message](t, rec); len(got) != 1 || got[0].Subject != "Hello Pigeon" {
		t.Fatalf("messages = %+v", got)
	}

	rec = request(t, h, http.MethodGet, "/api/messages/"+itoa(msgID), nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get message status = %d, body = %s", rec.Code, rec.Body.String())
	}
	full := decode[store.Message](t, rec)
	if full.BodyText != "welcome to pigeon, full text here" || full.Mailbox != "INBOX" {
		t.Fatalf("message = %+v", full)
	}

	rec = request(t, h, http.MethodGet, "/api/search?q=pigeon", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("search status = %d", rec.Code)
	}
	if hits := decode[[]store.Message](t, rec); len(hits) != 1 || hits[0].ID != msgID {
		t.Fatalf("search hits = %+v", hits)
	}

	// A second message whose body-only text mentions pigeon: hidden from
	// metadata search, visible with body=1, newest first.
	if err := s.Store.UpsertMessage(&store.Message{
		AccountID: acctID, MailboxID: boxID, UID: 2,
		Subject: "Price list", From: []store.Address{{Name: "Carol", Address: "carol@example.com"}},
		Date: 1700000100, Snippet: "pigeon feed prices", BodyText: "pigeon feed prices, order now",
		BodyLoaded: true,
	}); err != nil {
		t.Fatalf("UpsertMessage: %v", err)
	}

	rec = request(t, h, http.MethodGet, "/api/search?q=pigeon", nil, loopbackAddr, "")
	if hits := decode[[]store.Message](t, rec); len(hits) != 1 || hits[0].ID != msgID {
		t.Fatalf("metadata search hits = %+v", hits)
	}

	rec = request(t, h, http.MethodGet, "/api/search?q=pigeon&body=1", nil, loopbackAddr, "")
	bodyHits := decode[[]store.Message](t, rec)
	if rec.Code != http.StatusOK || len(bodyHits) != 2 || bodyHits[0].Subject != "Price list" {
		t.Fatalf("body search = status %d, %+v", rec.Code, bodyHits)
	}
	if bodyHits[0].AccountID != acctID || bodyHits[0].Mailbox != "INBOX" {
		t.Fatalf("search result context = %+v", bodyHits[0])
	}

	rec = request(t, h, http.MethodGet, "/api/search?from=carol", nil, loopbackAddr, "")
	if hits := decode[[]store.Message](t, rec); rec.Code != http.StatusOK || len(hits) != 1 || hits[0].Subject != "Price list" {
		t.Fatalf("from search = status %d, %+v", rec.Code, hits)
	}

	rec = request(t, h, http.MethodGet, "/api/search?subject=price", nil, loopbackAddr, "")
	if hits := decode[[]store.Message](t, rec); rec.Code != http.StatusOK || len(hits) != 1 {
		t.Fatalf("subject search = status %d, %+v", rec.Code, hits)
	}

	rec = request(t, h, http.MethodGet, "/api/search?subject=price&limit=1&offset=1", nil, loopbackAddr, "")
	if hits := decode[[]store.Message](t, rec); rec.Code != http.StatusOK || len(hits) != 0 {
		t.Fatalf("offset search = status %d, %+v", rec.Code, hits)
	}

	rec = request(t, h, http.MethodGet, "/api/search?q=", nil, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty search status = %d, want 400", rec.Code)
	}

	rec = request(t, h, http.MethodGet, "/api/search", nil, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing search status = %d, want 400", rec.Code)
	}

	rec = request(t, h, http.MethodGet, "/api/search?since=200&until=100", nil, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("inverted date range status = %d, want 400", rec.Code)
	}
}

func TestTokenAPI(t *testing.T) {
	_, h := newTestHandler(t)

	rec := request(t, h, http.MethodPost, "/api/tokens", map[string]any{"name": "cli"}, loopbackAddr, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create token status = %d, body = %s", rec.Code, rec.Body.String())
	}
	created := decode[struct {
		Token     string `json:"token"`
		ID        string `json:"id"`
		Name      string `json:"name"`
		ExpiresAt int64  `json:"expiresAt"`
	}](t, rec)
	if !strings.HasPrefix(created.Token, "pigeon_") || created.Name != "cli" {
		t.Fatalf("created token = %+v", created)
	}
	if created.ExpiresAt != 0 {
		t.Fatalf("token without expireDays expires at %d, want 0 (never)", created.ExpiresAt)
	}

	before := time.Now().Unix()
	rec = request(t, h, http.MethodPost, "/api/tokens", map[string]any{"name": "temp", "expireDays": 30}, loopbackAddr, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create expiring token status = %d, body = %s", rec.Code, rec.Body.String())
	}
	expiring := decode[struct {
		ExpiresAt int64 `json:"expiresAt"`
	}](t, rec)
	if got, want := expiring.ExpiresAt, before+30*24*60*60; got < want || got > want+60 {
		t.Fatalf("expiresAt = %d, want about %d", got, want)
	}

	rec = request(t, h, http.MethodPost, "/api/tokens", map[string]any{"name": "bad", "expireDays": -1}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("negative expireDays status = %d, want 400", rec.Code)
	}

	rec = request(t, h, http.MethodPost, "/api/tokens", map[string]any{"name": "bad name!"}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid token name status = %d, want 400", rec.Code)
	}

	rec = request(t, h, http.MethodGet, "/api/tokens", nil, loopbackAddr, "")
	if got := decode[[]store.Token](t, rec); len(got) != 2 || got[0].ID != created.ID && got[1].ID != created.ID {
		t.Fatalf("tokens = %+v", got)
	}

	rec = request(t, h, http.MethodDelete, "/api/tokens/"+created.ID, nil, loopbackAddr, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete token status = %d", rec.Code)
	}
	rec = request(t, h, http.MethodDelete, "/api/tokens/"+created.ID, nil, loopbackAddr, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("second delete status = %d, want 404", rec.Code)
	}
}

func TestDetect(t *testing.T) {
	_, h := newTestHandler(t)
	rec := request(t, h, http.MethodGet, "/api/detect?email=someone@gmail.com", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("detect status = %d, body = %s", rec.Code, rec.Body.String())
	}
	type detectResp struct {
		Provider string `json:"provider"`
		IMAP     struct {
			Host string `json:"host"`
			Port int    `json:"port"`
		} `json:"imap"`
		SMTP struct {
			Host string `json:"host"`
		} `json:"smtp"`
	}
	got := decode[detectResp](t, rec)
	if got.IMAP.Host == "" || got.SMTP.Host == "" {
		t.Fatalf("detect = %+v, want imap/smtp hosts", got)
	}

	rec = request(t, h, http.MethodGet, "/api/detect", nil, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("detect without email status = %d, want 400", rec.Code)
	}
}

func TestStaticFilesServed(t *testing.T) {
	_, h := newTestHandler(t)
	rec := request(t, h, http.MethodGet, "/", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("GET / status = %d body = %q", rec.Code, rec.Body.String())
	}
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}

func TestSettingsAPI(t *testing.T) {
	_, h := newTestHandler(t)
	rec := request(t, h, http.MethodGet, "/api/settings", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200", rec.Code)
	}
	got := decode[map[string]any](t, rec)
	if got["lang"] != "en" || got["refreshIntervalMs"] != float64(60000) || got["imagesBanner"] != false || got["groupBySender"] != false || got["unifiedInbox"] != false || got["serverSyncIntervalMs"] != float64(0) || got["notifyNewMail"] != false {
		t.Fatalf("default settings = %v", got)
	}

	rec = request(t, h, http.MethodPut, "/api/settings", map[string]any{"lang": "zh", "refreshIntervalMs": 300000, "imagesBanner": true, "groupBySender": true, "unifiedInbox": true, "serverSyncIntervalMs": 900000, "notifyNewMail": true}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want 200: %s", rec.Code, rec.Body)
	}
	got = decode[map[string]any](t, rec)
	if got["lang"] != "zh" || got["refreshIntervalMs"] != float64(300000) || got["imagesBanner"] != true || got["groupBySender"] != true || got["unifiedInbox"] != true || got["serverSyncIntervalMs"] != float64(900000) || got["notifyNewMail"] != true {
		t.Fatalf("updated settings = %v", got)
	}

	rec = request(t, h, http.MethodPut, "/api/settings", map[string]any{"refreshIntervalMs": 0}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT off status = %d, want 200", rec.Code)
	}
	rec = request(t, h, http.MethodPut, "/api/settings", map[string]any{"refreshIntervalMs": 12345}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT invalid interval status = %d, want 400", rec.Code)
	}
	rec = request(t, h, http.MethodPut, "/api/settings", map[string]any{"serverSyncIntervalMs": 12345}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT invalid server sync interval status = %d, want 400", rec.Code)
	}
	rec = request(t, h, http.MethodPut, "/api/settings", map[string]any{"lang": "klingon"}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT invalid lang status = %d, want 400", rec.Code)
	}

	// Partial updates leave the other fields untouched.
	rec = request(t, h, http.MethodGet, "/api/settings", nil, loopbackAddr, "")
	got = decode[map[string]any](t, rec)
	if got["lang"] != "zh" || got["refreshIntervalMs"] != float64(0) || got["imagesBanner"] != true || got["groupBySender"] != true || got["unifiedInbox"] != true || got["serverSyncIntervalMs"] != float64(900000) || got["notifyNewMail"] != true {
		t.Fatalf("settings after partial updates = %v", got)
	}
}

func TestSettingsLangWhitelist(t *testing.T) {
	_, h := newTestHandler(t)
	for _, l := range i18n.Supported {
		rec := request(t, h, http.MethodPut, "/api/settings", map[string]any{"lang": l.Code}, loopbackAddr, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("PUT lang=%s status = %d, want 200: %s", l.Code, rec.Code, rec.Body)
		}
		if got := decode[map[string]any](t, rec); got["lang"] != l.Code {
			t.Fatalf("PUT lang=%s read back %v", l.Code, got["lang"])
		}
	}
	// Codes that Intl or a browser would accept but the registry does not:
	// accepting them would leave the UI with no translation file.
	for _, bad := range []string{"xx", "klingon", "", "EN", "en-US", "zh_CN", "../etc"} {
		rec := request(t, h, http.MethodPut, "/api/settings", map[string]any{"lang": bad}, loopbackAddr, "")
		if rec.Code != http.StatusBadRequest {
			t.Errorf("PUT lang=%q status = %d, want 400", bad, rec.Code)
		}
	}
	// A stale value in the database degrades to the default instead of
	// leaking an unsupported code to the client.
	s, h2 := newTestHandler(t)
	if err := s.Store.UpdateSettings(map[string]string{"lang": "klingon"}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	rec := request(t, h2, http.MethodGet, "/api/settings", nil, loopbackAddr, "")
	if got := decode[map[string]any](t, rec); got["lang"] != i18n.Default {
		t.Fatalf("stale lang read back %v, want %q", got["lang"], i18n.Default)
	}
}

func TestSettingsProxyAPI(t *testing.T) {
	s, h := newTestHandler(t)

	snapshot := func() string {
		t.Helper()
		rec := request(t, h, http.MethodGet, "/api/settings", nil, loopbackAddr, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET status = %d, want 200", rec.Code)
		}
		return rec.Body.String()
	}

	rec := request(t, h, http.MethodGet, "/api/settings", nil, loopbackAddr, "")
	got := decode[map[string]any](t, rec)
	if got["proxyEnabled"] != false || got["proxyType"] != "socks5" || got["proxyHost"] != "" ||
		got["proxyPort"] != float64(1080) || got["proxyUsername"] != "" || got["proxyPasswordSet"] != false {
		t.Fatalf("default proxy settings = %v", got)
	}

	const password = "s3cr3t-proxy-pw"
	rec = request(t, h, http.MethodPut, "/api/settings", map[string]any{
		"proxyEnabled":  true,
		"proxyType":     "socks5",
		"proxyHost":     "127.0.0.1",
		"proxyPort":     1080,
		"proxyUsername": "alice",
		"proxyPassword": password,
	}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want 200: %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), password) {
		t.Fatalf("the response echoed the proxy password: %s", rec.Body)
	}
	got = decode[map[string]any](t, rec)
	if got["proxyEnabled"] != true || got["proxyType"] != "socks5" || got["proxyHost"] != "127.0.0.1" ||
		got["proxyPort"] != float64(1080) || got["proxyUsername"] != "alice" || got["proxyPasswordSet"] != true {
		t.Fatalf("updated proxy settings = %v", got)
	}

	// The password is write-only: no response ever carries it back.
	if body := snapshot(); strings.Contains(body, password) {
		t.Fatalf("GET echoed the proxy password: %s", body)
	}

	// Omitting the password keeps the stored one.
	rec = request(t, h, http.MethodPut, "/api/settings", map[string]any{"proxyPort": 1081}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT without a password status = %d, want 200: %s", rec.Code, rec.Body)
	}
	got = decode[map[string]any](t, rec)
	if got["proxyPort"] != float64(1081) || got["proxyPasswordSet"] != true {
		t.Fatalf("settings after omitting the password = %v", got)
	}

	// A rejected update must leave the whole settings object untouched.
	before := snapshot()
	invalid := []struct {
		name string
		body map[string]any
	}{
		{"unknown protocol", map[string]any{"proxyType": "ftp"}},
		{"port zero", map[string]any{"proxyPort": 0}},
		{"port too large", map[string]any{"proxyPort": 70000}},
		{"host with a scheme", map[string]any{"proxyHost": "socks5://127.0.0.1"}},
		{"host with a path", map[string]any{"proxyHost": "127.0.0.1/x"}},
		{"enabled without a host", map[string]any{"proxyEnabled": true, "proxyHost": ""}},
		{"password with a control character", map[string]any{"proxyPassword": "pw\x00"}},
	}
	for _, c := range invalid {
		t.Run(c.name, func(t *testing.T) {
			rec := request(t, h, http.MethodPut, "/api/settings", c.body, loopbackAddr, "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body)
			}
			if after := snapshot(); after != before {
				t.Fatalf("a rejected update was partially committed:\n before %s\n after  %s", before, after)
			}
		})
	}

	// The proxy redirects every mail credential, so only loopback may set it.
	token, _, err := s.Store.CreateToken("remote-proxy", 0)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	for _, body := range []map[string]any{
		{"proxyEnabled": true},
		{"proxyType": "http"},
		{"proxyHost": "evil.example.com"},
		{"proxyPort": 3128},
		{"proxyUsername": "mallory"},
		{"proxyPassword": "x"},
	} {
		rec := request(t, h, http.MethodPut, "/api/settings", body, remoteAddr, token)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("remote PUT %v status = %d, want 403: %s", body, rec.Code, rec.Body)
		}
	}
	if after := snapshot(); after != before {
		t.Fatalf("a rejected remote update changed the settings:\n before %s\n after  %s", before, after)
	}

	// Unrelated settings stay writable from a remote client.
	rec = request(t, h, http.MethodPut, "/api/settings", map[string]any{"lang": "zh"}, remoteAddr, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("remote non-proxy PUT status = %d, want 200: %s", rec.Code, rec.Body)
	}

	// An empty password clears the stored one.
	rec = request(t, h, http.MethodPut, "/api/settings", map[string]any{"proxyPassword": ""}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("clear password status = %d, want 200: %s", rec.Code, rec.Body)
	}
	if got := decode[map[string]any](t, rec); got["proxyPasswordSet"] != false {
		t.Fatalf("proxyPasswordSet = %v, want false after clearing", got["proxyPasswordSet"])
	}
}

func TestInboxMessagesAPI(t *testing.T) {
	s, h := newTestHandler(t)

	addAccount := func(email string, date int64) {
		t.Helper()
		acctID, err := s.Store.CreateAccount(&store.Account{
			Name: email, Email: email, Username: email,
			IMAPHost: "imap.example.com", IMAPPort: 993, IMAPSecurity: "tls",
			SMTPHost: "smtp.example.com", SMTPPort: 465, SMTPSecurity: "tls", SentMailbox: "Sent",
		}, "pw")
		if err != nil {
			t.Fatalf("CreateAccount(%s): %v", email, err)
		}
		inboxID, err := s.Store.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "INBOX", Path: "INBOX"})
		if err != nil {
			t.Fatalf("UpsertMailbox INBOX(%s): %v", email, err)
		}
		sentID, err := s.Store.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "Sent", Path: "Sent"})
		if err != nil {
			t.Fatalf("UpsertMailbox Sent(%s): %v", email, err)
		}
		seed := func(boxID int64, uid uint32, subject string, at int64) {
			t.Helper()
			if err := s.Store.UpsertMessage(&store.Message{
				AccountID: acctID, MailboxID: boxID, UID: uid, Subject: subject,
				From: []store.Address{{Address: "bob@example.com"}},
				To:   []store.Address{{Address: email}},
				Date: at, Snippet: subject,
			}); err != nil {
				t.Fatalf("UpsertMessage(%s): %v", subject, err)
			}
		}
		seed(inboxID, 1, "inbox "+email, date)
		seed(sentID, 1, "sent "+email, date+1000)
	}
	addAccount("alice@example.com", 200)
	addAccount("bob@example.com", 100)

	rec := request(t, h, http.MethodGet, "/api/inbox/messages?limit=10", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("inbox messages status = %d", rec.Code)
	}
	got := decode[[]store.Message](t, rec)
	if len(got) != 2 || got[0].Subject != "inbox alice@example.com" || got[1].Subject != "inbox bob@example.com" {
		t.Fatalf("inbox messages = %+v", got)
	}
	if got[0].AccountID == got[1].AccountID {
		t.Fatalf("merged inbox spans a single account: %+v", got)
	}
}

func TestFetchOlder(t *testing.T) {
	_, h := newTestHandler(t)

	rec := request(t, h, http.MethodPost, "/api/mailboxes/abc/fetch-older", nil, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status = %d, want 400", rec.Code)
	}

	rec = request(t, h, http.MethodPost, "/api/mailboxes/999/fetch-older", nil, loopbackAddr, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing mailbox status = %d, want 404; body=%s", rec.Code, rec.Body.String())
	}

	rec = request(t, h, http.MethodPost, "/api/mailboxes/999/fetch-older", "not-json", loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad body status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
}

func TestSendEmptyRecipientReturns400(t *testing.T) {
	s, h := newTestHandler(t)
	acctID, err := s.Store.CreateAccount(&store.Account{
		Email:        "sender@example.com",
		IMAPHost:     "imap.example.com",
		IMAPPort:     993,
		IMAPSecurity: "tls",
		SMTPHost:     "smtp.example.com",
		SMTPPort:     465,
		SMTPSecurity: "tls",
		Username:     "sender@example.com",
	}, "secret")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}

	rec := request(t, h, http.MethodPost, "/api/accounts/"+itoa(acctID)+"/send", map[string]any{
		"to":      []string{},
		"subject": "No recipient",
		"text":    "hello",
	}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty recipient status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
}

func TestSaveDraftAPI(t *testing.T) {
	s, h := newTestHandler(t)

	rec := request(t, h, http.MethodPost, "/api/accounts/abc/draft", map[string]any{}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid account id status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}

	rec = request(t, h, http.MethodPost, "/api/accounts/999/draft", map[string]any{"subject": "x"}, loopbackAddr, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown account status = %d, want 404; body=%s", rec.Code, rec.Body.String())
	}

	acctID, err := s.Store.CreateAccount(&store.Account{
		Email:        "sender@example.com",
		IMAPHost:     "127.0.0.1",
		IMAPPort:     1,
		IMAPSecurity: "none",
		SMTPHost:     "127.0.0.1",
		SMTPPort:     1,
		SMTPSecurity: "none",
		Username:     "sender@example.com",
	}, "secret")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	// No recipients on purpose: drafts may be incomplete, so the handler must
	// proceed to the (unreachable) IMAP server instead of returning 400.
	rec = request(t, h, http.MethodPost, "/api/accounts/"+itoa(acctID)+"/draft", map[string]any{
		"subject": "unreachable",
		"text":    "half done",
	}, loopbackAddr, "")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("unreachable imap status = %d, want 502; body=%s", rec.Code, rec.Body.String())
	}
}

func TestStarredMessagesAPI(t *testing.T) {
	s, h := newTestHandler(t)

	rec := request(t, h, http.MethodGet, "/api/starred/messages", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("empty starred status = %d", rec.Code)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
		t.Fatalf("empty starred body = %q, want []", body)
	}

	acctA, err := s.Store.CreateAccount(&store.Account{
		Name: "a", Email: "a@example.com", Username: "a@example.com",
		IMAPHost: "imap.example.com", IMAPPort: 993, IMAPSecurity: "tls",
		SMTPHost: "smtp.example.com", SMTPPort: 465, SMTPSecurity: "tls", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount(a): %v", err)
	}
	acctB, err := s.Store.CreateAccount(&store.Account{
		Name: "b", Email: "b@example.com", Username: "b@example.com",
		IMAPHost: "imap.example.com", IMAPPort: 993, IMAPSecurity: "tls",
		SMTPHost: "smtp.example.com", SMTPPort: 465, SMTPSecurity: "tls", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount(b): %v", err)
	}
	boxA, err := s.Store.UpsertMailbox(&store.Mailbox{AccountID: acctA, Name: "INBOX", Path: "INBOX"})
	if err != nil {
		t.Fatalf("UpsertMailbox(a): %v", err)
	}
	boxB, err := s.Store.UpsertMailbox(&store.Mailbox{AccountID: acctB, Name: "INBOX", Path: "INBOX"})
	if err != nil {
		t.Fatalf("UpsertMailbox(b): %v", err)
	}
	seed := func(acctID, boxID int64, uid uint32, subject string, flagged bool, date int64) {
		t.Helper()
		if err := s.Store.UpsertMessage(&store.Message{
			AccountID: acctID, MailboxID: boxID, UID: uid, Subject: subject,
			From: []store.Address{{Address: "bob@example.com"}},
			Date: date, Snippet: subject, Flagged: flagged,
		}); err != nil {
			t.Fatalf("UpsertMessage(%s): %v", subject, err)
		}
	}
	seed(acctA, boxA, 1, "a starred newest", true, 300)
	seed(acctA, boxA, 2, "a plain", false, 250)
	seed(acctA, boxA, 3, "a starred oldest", true, 100)
	seed(acctB, boxB, 1, "b starred middle", true, 200)

	rec = request(t, h, http.MethodGet, "/api/starred/messages?limit=10", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("starred status = %d", rec.Code)
	}
	got := decode[[]store.Message](t, rec)
	if len(got) != 3 ||
		got[0].Subject != "a starred newest" || got[1].Subject != "b starred middle" || got[2].Subject != "a starred oldest" {
		t.Fatalf("starred = %+v", got)
	}
	if got[0].AccountID == got[1].AccountID {
		t.Fatalf("starred list spans a single account: %+v", got)
	}

	rec = request(t, h, http.MethodGet, "/api/starred/messages?limit=1&offset=1", nil, loopbackAddr, "")
	got = decode[[]store.Message](t, rec)
	if len(got) != 1 || got[0].Subject != "b starred middle" {
		t.Fatalf("starred page = %+v", got)
	}
}

func TestSetFlagsLocalFirst(t *testing.T) {
	s, h := newTestHandler(t)

	acctID, err := s.Store.CreateAccount(&store.Account{
		Name: "offline", Email: "offline@example.com", Username: "offline@example.com",
		IMAPHost: "127.0.0.1", IMAPPort: 1, IMAPSecurity: "none",
		SMTPHost: "127.0.0.1", SMTPPort: 1, SMTPSecurity: "none", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	boxID, err := s.Store.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "INBOX", Path: "INBOX"})
	if err != nil {
		t.Fatalf("UpsertMailbox: %v", err)
	}
	msgID, err := s.Store.UpsertMessageID(&store.Message{
		AccountID: acctID, MailboxID: boxID, UID: 1, Subject: "unreachable server",
		From: []store.Address{{Address: "bob@example.com"}},
		Date: 100, Snippet: "unreachable server",
	})
	if err != nil {
		t.Fatalf("UpsertMessage: %v", err)
	}

	rec := request(t, h, http.MethodPost, "/api/messages/"+itoa(msgID)+"/flags", map[string]any{
		"flagged": true, "seen": true,
	}, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("set flags status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	got, err := s.Store.GetMessage(msgID)
	if err != nil {
		t.Fatalf("GetMessage: %v", err)
	}
	if !got.Flagged || !got.Seen {
		t.Fatalf("flags after unreachable IMAP = seen:%v flagged:%v, want both true", got.Seen, got.Flagged)
	}
}

func TestDeleteMessageAPI(t *testing.T) {
	s, h := newTestHandler(t)

	acctID, err := s.Store.CreateAccount(&store.Account{
		Name: "offline", Email: "offline@example.com", Username: "offline@example.com",
		IMAPHost: "127.0.0.1", IMAPPort: 1, IMAPSecurity: "none",
		SMTPHost: "127.0.0.1", SMTPPort: 1, SMTPSecurity: "none", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	inboxID, err := s.Store.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "INBOX", Path: "INBOX"})
	if err != nil {
		t.Fatalf("UpsertMailbox(INBOX): %v", err)
	}
	trashID, err := s.Store.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "Trash", Path: "Trash", Attrs: []string{`\Trash`}})
	if err != nil {
		t.Fatalf("UpsertMailbox(Trash): %v", err)
	}
	seed := func(boxID int64, uid uint32, subject string) int64 {
		t.Helper()
		id, err := s.Store.UpsertMessageID(&store.Message{
			AccountID: acctID, MailboxID: boxID, UID: uid, Subject: subject,
			From: []store.Address{{Address: "bob@example.com"}},
			Date: 100, Snippet: subject,
		})
		if err != nil {
			t.Fatalf("UpsertMessage(%s): %v", subject, err)
		}
		return id
	}
	inboxMsg := seed(inboxID, 1, "inbox message")
	trashMsg := seed(trashID, 1, "trash message")

	rec := request(t, h, http.MethodDelete, "/api/messages/abc", nil, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status = %d, want 400", rec.Code)
	}

	rec = request(t, h, http.MethodDelete, "/api/messages/99999", nil, loopbackAddr, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown id status = %d, want 404; body=%s", rec.Code, rec.Body.String())
	}

	// IMAP is unreachable, so the delete must fail without touching the cache.
	for _, path := range []string{
		"/api/messages/" + itoa(inboxMsg),
		"/api/messages/" + itoa(inboxMsg) + "?permanent=true",
		"/api/messages/" + itoa(trashMsg),
	} {
		rec = request(t, h, http.MethodDelete, path, nil, loopbackAddr, "")
		if rec.Code != http.StatusBadGateway {
			t.Fatalf("delete %s status = %d, want 502; body=%s", path, rec.Code, rec.Body.String())
		}
	}
	for _, id := range []int64{inboxMsg, trashMsg} {
		if _, err := s.Store.GetMessage(id); err != nil {
			t.Fatalf("message %d disappeared after failed delete: %v", id, err)
		}
	}

	if err := s.Store.SetAccountLocked(acctID, true); err != nil {
		t.Fatalf("SetAccountLocked: %v", err)
	}
	rec = request(t, h, http.MethodDelete, "/api/messages/"+itoa(inboxMsg), nil, loopbackAddr, "")
	if rec.Code != http.StatusLocked {
		t.Fatalf("locked account status = %d, want 423; body=%s", rec.Code, rec.Body.String())
	}
	if _, err := s.Store.GetMessage(inboxMsg); err != nil {
		t.Fatalf("message vanished on locked account: %v", err)
	}
}

func TestGetRawMessageAPI(t *testing.T) {
	s, h := newTestHandler(t)

	acctID, err := s.Store.CreateAccount(&store.Account{
		Name: "offline", Email: "offline@example.com", Username: "offline@example.com",
		IMAPHost: "127.0.0.1", IMAPPort: 1, IMAPSecurity: "none",
		SMTPHost: "127.0.0.1", SMTPPort: 1, SMTPSecurity: "none", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	inboxID, err := s.Store.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "INBOX", Path: "INBOX"})
	if err != nil {
		t.Fatalf("UpsertMailbox: %v", err)
	}
	msgID, err := s.Store.UpsertMessageID(&store.Message{
		AccountID: acctID, MailboxID: inboxID, UID: 1, Subject: "raw test",
		From: []store.Address{{Address: "bob@example.com"}},
		Date: 100, Snippet: "raw",
	})
	if err != nil {
		t.Fatalf("UpsertMessageID: %v", err)
	}

	rec := request(t, h, http.MethodGet, "/api/messages/abc/raw", nil, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status = %d, want 400", rec.Code)
	}

	rec = request(t, h, http.MethodGet, "/api/messages/99999/raw", nil, loopbackAddr, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown id status = %d, want 404; body=%s", rec.Code, rec.Body.String())
	}

	// IMAP is unreachable, so the raw fetch fails with a gateway error.
	rec = request(t, h, http.MethodGet, "/api/messages/"+itoa(msgID)+"/raw", nil, loopbackAddr, "")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("unreachable IMAP status = %d, want 502; body=%s", rec.Code, rec.Body.String())
	}
}

func TestRawFilename(t *testing.T) {
	cases := []struct{ subject, want string }{
		{"Hello world", "Hello world.eml"},
		{"原始邮件：测试", "原始邮件测试.eml"},
		{"a/b\\c:d*e?f\"g<h>i|j", "abcdefghij.eml"},
		{"  ...  ", "message-7.eml"},
		{strings.Repeat("长", 100), strings.Repeat("长", 80) + ".eml"},
	}
	for _, tc := range cases {
		got := rawFilename(&store.Message{ID: 7, Subject: tc.subject})
		if got != tc.want {
			t.Errorf("rawFilename(%q) = %q, want %q", tc.subject, got, tc.want)
		}
	}
}

func TestMoveMessageAPI(t *testing.T) {
	s, h := newTestHandler(t)

	mkAcct := func(name string) (int64, int64, int64) {
		t.Helper()
		acctID, err := s.Store.CreateAccount(&store.Account{
			Name: name, Email: name + "@example.com", Username: name + "@example.com",
			IMAPHost: "127.0.0.1", IMAPPort: 1, IMAPSecurity: "none",
			SMTPHost: "127.0.0.1", SMTPPort: 1, SMTPSecurity: "none", SentMailbox: "Sent",
		}, "pw")
		if err != nil {
			t.Fatalf("CreateAccount(%s): %v", name, err)
		}
		inboxID, err := s.Store.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "INBOX", Path: "INBOX"})
		if err != nil {
			t.Fatalf("UpsertMailbox(%s INBOX): %v", name, err)
		}
		archiveID, err := s.Store.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "Archive", Path: "Archive"})
		if err != nil {
			t.Fatalf("UpsertMailbox(%s Archive): %v", name, err)
		}
		return acctID, inboxID, archiveID
	}
	acctID, inboxID, archiveID := mkAcct("alice")
	_, _, otherArchiveID := mkAcct("bob")

	msgID, err := s.Store.UpsertMessageID(&store.Message{
		AccountID: acctID, MailboxID: inboxID, UID: 1, Subject: "movable",
		From: []store.Address{{Address: "bob@example.com"}},
		Date: 100, Snippet: "movable",
	})
	if err != nil {
		t.Fatalf("UpsertMessageID: %v", err)
	}

	rec := request(t, h, http.MethodPost, "/api/messages/abc/move", map[string]any{"mailboxId": archiveID}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status = %d, want 400", rec.Code)
	}
	rec = request(t, h, http.MethodPost, "/api/messages/"+itoa(msgID)+"/move", map[string]any{}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing mailboxId status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	rec = request(t, h, http.MethodPost, "/api/messages/99999/move", map[string]any{"mailboxId": archiveID}, loopbackAddr, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown message status = %d, want 404; body=%s", rec.Code, rec.Body.String())
	}
	rec = request(t, h, http.MethodPost, "/api/messages/"+itoa(msgID)+"/move", map[string]any{"mailboxId": otherArchiveID}, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("cross-account status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}

	// IMAP is unreachable; a locked account may still attempt the move, which
	// fails at the gateway rather than with 423.
	if err := s.Store.SetAccountLocked(acctID, true); err != nil {
		t.Fatalf("SetAccountLocked: %v", err)
	}
	rec = request(t, h, http.MethodPost, "/api/messages/"+itoa(msgID)+"/move", map[string]any{"mailboxId": archiveID}, loopbackAddr, "")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("unreachable IMAP status = %d, want 502; body=%s", rec.Code, rec.Body.String())
	}
	if _, err := s.Store.GetMessage(msgID); err != nil {
		t.Fatalf("message vanished after failed move: %v", err)
	}
}

func TestContactsAPI(t *testing.T) {
	s, h := newTestHandler(t)

	acctID, err := s.Store.CreateAccount(&store.Account{
		Name: "acct", Email: "me@example.com", Username: "me@example.com",
		IMAPHost: "imap.example.com", IMAPPort: 993, IMAPSecurity: "tls",
		SMTPHost: "smtp.example.com", SMTPPort: 465, SMTPSecurity: "tls", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	inboxID, err := s.Store.UpsertMailbox(&store.Mailbox{AccountID: acctID, Name: "INBOX", Path: "INBOX"})
	if err != nil {
		t.Fatalf("UpsertMailbox: %v", err)
	}
	seed := []store.Message{
		{UID: 1, From: []store.Address{{Name: "Zoe Zhang", Address: "zoe@example.com"}}, Date: 100},
		{UID: 2, From: []store.Address{{Address: "me@example.com"}}, To: []store.Address{{Name: "Zack", Address: "zack@example.com"}}, Date: 200},
	}
	for i := range seed {
		seed[i].AccountID = acctID
		seed[i].MailboxID = inboxID
		seed[i].Subject = "seed"
		if _, err := s.Store.UpsertMessageID(&seed[i]); err != nil {
			t.Fatalf("UpsertMessageID: %v", err)
		}
	}

	rec := request(t, h, http.MethodGet, "/api/contacts", nil, loopbackAddr, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing q status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}

	rec = request(t, h, http.MethodGet, "/api/contacts?q=z", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("contacts status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	var contacts []store.Contact
	if err := json.Unmarshal(rec.Body.Bytes(), &contacts); err != nil {
		t.Fatalf("decode contacts: %v", err)
	}
	if len(contacts) != 2 ||
		contacts[0].Address != "zack@example.com" || contacts[0].Name != "Zack" ||
		contacts[1].Address != "zoe@example.com" || contacts[1].Name != "Zoe Zhang" {
		t.Fatalf("contacts = %+v", contacts)
	}

	rec = request(t, h, http.MethodGet, "/api/contacts?q=z&limit=1", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("limit status = %d, want 200", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &contacts); err != nil {
		t.Fatalf("decode limited contacts: %v", err)
	}
	if len(contacts) != 1 || contacts[0].Address != "zack@example.com" {
		t.Fatalf("limited contacts = %+v", contacts)
	}
}
