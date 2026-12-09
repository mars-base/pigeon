package api

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/mars-base/pigeon/internal/store"
)

// purgeAccount creates an account whose IMAP host cannot be reached, so a
// purge job reliably fails without touching a real server.
func purgeAccount(t *testing.T, srv *Server, email string) int64 {
	t.Helper()
	id, err := srv.Store.CreateAccount(&store.Account{
		Name: "purge", Email: email, Username: email,
		IMAPHost: "127.0.0.1", IMAPPort: 1, IMAPSecurity: "tls",
		SMTPHost: "127.0.0.1", SMTPPort: 1, SMTPSecurity: "tls", SentMailbox: "Sent",
	}, "pw")
	if err != nil {
		t.Fatalf("CreateAccount: %v", err)
	}
	return id
}

// waitPurge polls until the job leaves the running state.
func waitPurge(t *testing.T, h http.Handler, id int64) purgeSnapshot {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		rec := request(t, h, http.MethodGet, "/api/accounts/"+itoa(id)+"/purge", nil, loopbackAddr, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("poll status = %d, body = %s", rec.Code, rec.Body.String())
		}
		snap := decode[purgeSnapshot](t, rec)
		if snap.State != purgeRunning {
			return snap
		}
		if time.Now().After(deadline) {
			t.Fatalf("purge still running after 10s: %+v", snap)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestPurgeLockedAccount(t *testing.T) {
	srv, h := newTestHandler(t)
	id := purgeAccount(t, srv, "locked@example.com")
	if err := srv.Store.SetAccountLocked(id, true); err != nil {
		t.Fatalf("SetAccountLocked: %v", err)
	}

	rec := request(t, h, http.MethodPost, "/api/accounts/"+itoa(id)+"/purge", map[string]any{}, loopbackAddr, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("purge locked status = %d, want 409, body = %s", rec.Code, rec.Body.String())
	}
	body := decode[map[string]string](t, rec)
	if body["code"] != "account_locked" {
		t.Errorf("code = %q, want account_locked", body["code"])
	}
	if _, err := srv.Store.GetAccount(id); err != nil {
		t.Fatalf("locked account was touched: %v", err)
	}
	// No job may exist for a refused start.
	if rec := request(t, h, http.MethodGet, "/api/accounts/"+itoa(id)+"/purge", nil, loopbackAddr, ""); rec.Code != http.StatusNotFound {
		t.Errorf("poll after refusal = %d, want 404", rec.Code)
	}
}

func TestPurgeInvalidID(t *testing.T) {
	_, h := newTestHandler(t)
	for _, path := range []string{"/api/accounts/abc/purge", "/api/accounts/0/purge", "/api/accounts/-1/purge"} {
		rec := request(t, h, http.MethodPost, path, map[string]any{}, loopbackAddr, "")
		if rec.Code != http.StatusBadRequest {
			t.Errorf("POST %s status = %d, want 400", path, rec.Code)
		}
	}
}

func TestPurgeUnknownAccount(t *testing.T) {
	_, h := newTestHandler(t)
	rec := request(t, h, http.MethodPost, "/api/accounts/99999/purge", map[string]any{}, loopbackAddr, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("purge unknown status = %d, want 404", rec.Code)
	}
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		rec := request(t, h, method, "/api/accounts/99999/purge", nil, loopbackAddr, "")
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s unknown status = %d, want 404", method, rec.Code)
		}
		if code := decode[map[string]string](t, rec)["code"]; code != "no_job" {
			t.Errorf("%s code = %q, want no_job", method, code)
		}
	}
}

// The central guarantee: a purge that cannot reach the server must leave the
// account exactly as it was, so the user can retry.
func TestPurgeFailedKeepsAccount(t *testing.T) {
	srv, h := newTestHandler(t)
	id := purgeAccount(t, srv, "unreachable@example.com")

	rec := request(t, h, http.MethodPost, "/api/accounts/"+itoa(id)+"/purge", map[string]any{}, loopbackAddr, "")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("start status = %d, want 202, body = %s", rec.Code, rec.Body.String())
	}
	started := decode[purgeSnapshot](t, rec)
	if started.AccountID != id || started.StartedAt == 0 {
		t.Fatalf("start snapshot = %+v", started)
	}

	snap := waitPurge(t, h, id)
	if snap.State != purgeFailed {
		t.Fatalf("state = %q, want failed: %+v", snap.State, snap)
	}
	if snap.Error == "" {
		t.Error("failed snapshot has no error text")
	}
	if snap.FinishedAt == 0 {
		t.Error("failed snapshot has no finishedAt")
	}
	if _, err := srv.Store.GetAccount(id); err != nil {
		t.Fatalf("account was deleted despite a failed purge: %v", err)
	}
}

func TestPurgeBusy(t *testing.T) {
	srv, h := newTestHandler(t)
	first := purgeAccount(t, srv, "first@example.com")
	second := purgeAccount(t, srv, "second@example.com")

	// Occupy the slot directly: a running job must block every account.
	job, err := srv.purge.start(first)
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	rec := request(t, h, http.MethodPost, "/api/accounts/"+itoa(second)+"/purge", map[string]any{}, loopbackAddr, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("second purge status = %d, want 409, body = %s", rec.Code, rec.Body.String())
	}
	if code := decode[map[string]string](t, rec)["code"]; code != "purge_busy" {
		t.Errorf("code = %q, want purge_busy", code)
	}

	// A finished job frees the slot for another account.
	job.finish(purgeFailed, "boom")
	if _, err := srv.purge.start(second); err != nil {
		t.Fatalf("start after finish: %v", err)
	}
}

func TestPurgeCancelIdempotent(t *testing.T) {
	srv, h := newTestHandler(t)
	id := purgeAccount(t, srv, "cancel@example.com")
	job, err := srv.purge.start(id)
	if err != nil {
		t.Fatalf("start: %v", err)
	}

	for i := range 2 {
		rec := request(t, h, http.MethodDelete, "/api/accounts/"+itoa(id)+"/purge", nil, loopbackAddr, "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("cancel %d status = %d, want 204", i, rec.Code)
		}
		if snap := job.snapshot(); !snap.CancelRequested {
			t.Fatalf("cancel %d did not set cancelRequested: %+v", i, snap)
		}
	}
}

// A batch already in flight when the user presses Cancel still runs to its
// timeout, so its error must not be reported as the reason the job stopped.
func TestPurgeCancelWinsOverLateError(t *testing.T) {
	srv, _ := newTestHandler(t)
	id := purgeAccount(t, srv, "late@example.com")
	job, err := srv.purge.start(id)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	job.mu.Lock()
	job.snap.CancelRequested = true
	job.mu.Unlock()

	// finish() is what runPurge calls once PurgeAccount has returned an error.
	job.finish(purgeFailed, "imap: no response within 1m0s")
	if snap := job.snapshot(); snap.State != purgeCancelled {
		t.Fatalf("state = %q, want cancelled: %+v", snap.State, snap)
	}

	// Without a cancel request the same error still reports as a failure.
	other, err := srv.purge.start(id)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	other.finish(purgeFailed, "imap: no response within 1m0s")
	if snap := other.snapshot(); snap.State != purgeFailed {
		t.Fatalf("state = %q, want failed: %+v", snap.State, snap)
	}
}

// Another account's job must never be readable or cancellable through this
// account's URL.
func TestPurgeJobIsScopedToItsAccount(t *testing.T) {
	srv, h := newTestHandler(t)
	owner := purgeAccount(t, srv, "owner@example.com")
	other := purgeAccount(t, srv, "other@example.com")
	if _, err := srv.purge.start(owner); err != nil {
		t.Fatalf("start: %v", err)
	}

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		rec := request(t, h, method, "/api/accounts/"+itoa(other)+"/purge", nil, loopbackAddr, "")
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s other account status = %d, want 404", method, rec.Code)
		}
	}
}

// Deleting an account without purging must behave exactly as before, so the
// existing setup rollback keeps working.
func TestDeleteAccountUnchangedByPurge(t *testing.T) {
	srv, h := newTestHandler(t)
	id := purgeAccount(t, srv, "plain@example.com")

	rec := request(t, h, http.MethodDelete, "/api/accounts/"+itoa(id), nil, loopbackAddr, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204, body = %s", rec.Code, rec.Body.String())
	}
	if _, err := srv.Store.GetAccount(id); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("account survived delete: %v", err)
	}
}
