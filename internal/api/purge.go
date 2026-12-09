package api

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/mars-base/pigeon/internal/mailer"
	"github.com/mars-base/pigeon/internal/store"
)

// Purge job states. Only stateDone means the account row is gone.
const (
	purgeRunning   = "running"
	purgeDone      = "done"
	purgeFailed    = "failed"
	purgeCancelled = "cancelled"
)

var errPurgeBusy = errors.New("a mail purge is already running")

// purgeSnapshot is the progress the browser polls for. It is copied under the
// job lock so the handler never races with the worker.
type purgeSnapshot struct {
	AccountID       int64  `json:"accountId"`
	State           string `json:"state"`
	Mailbox         string `json:"mailbox"`
	MailboxIndex    int    `json:"mailboxIndex"`
	MailboxTotal    int    `json:"mailboxTotal"`
	Done            int    `json:"done"`
	Total           int    `json:"total"`
	Error           string `json:"error"`
	CancelRequested bool   `json:"cancelRequested"`
	StartedAt       int64  `json:"startedAt"`
	FinishedAt      int64  `json:"finishedAt"`
}

type purgeJob struct {
	mu     sync.Mutex
	snap   purgeSnapshot
	cancel context.CancelFunc
}

func (j *purgeJob) snapshot() purgeSnapshot {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.snap
}

func (j *purgeJob) finish(state, errMsg string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	// A batch already in flight when the user pressed Cancel keeps running
	// until it times out, so the error it raises says nothing about why the job
	// stopped. Reporting that as a failure would send the user looking for a
	// problem that is not there. Only failures are downgraded: a job that
	// emptied every mailbox really did remove the account.
	if state == purgeFailed && j.snap.CancelRequested {
		state = purgeCancelled
		errMsg = ""
	}
	j.snap.State = state
	j.snap.Error = errMsg
	j.snap.FinishedAt = time.Now().Unix()
}

// purgeManager holds the single in-flight purge. One slot keeps IMAP pressure
// bounded and matches the UI, which only ever runs one removal at a time.
type purgeManager struct {
	mu  sync.Mutex
	job *purgeJob
}

// start claims the slot. A finished job for any account is replaced; a running
// one blocks every account.
func (m *purgeManager) start(accountID int64) (*purgeJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if cur := m.job; cur != nil {
		if s := cur.snapshot(); s.State == purgeRunning {
			return nil, errPurgeBusy
		}
	}
	j := &purgeJob{snap: purgeSnapshot{
		AccountID: accountID,
		State:     purgeRunning,
		StartedAt: time.Now().Unix(),
	}}
	m.job = j
	return j, nil
}

func (m *purgeManager) get(accountID int64) *purgeJob {
	m.mu.Lock()
	defer m.mu.Unlock()
	if j := m.job; j != nil && j.snapshot().AccountID == accountID {
		return j
	}
	return nil
}

// handleStartPurge begins deleting an account's mail on the IMAP server. The
// account row is removed only once every mailbox is empty, so any failure
// leaves the account in place and the purge can be retried.
func (s *Server) handleStartPurge(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid account id")
		return
	}
	acct, err := s.Store.GetAccount(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "account not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// Same status as account deletion: a locked account may not be removed.
	if acct.Locked {
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": "account is locked; unlock it first",
			"code":  "account_locked",
		})
		return
	}
	job, err := s.purge.start(id)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": err.Error(),
			"code":  "purge_busy",
		})
		return
	}
	go s.runPurge(job, id)
	writeJSON(w, http.StatusAccepted, job.snapshot())
}

func (s *Server) handleGetPurge(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid account id")
		return
	}
	job := s.purge.get(id)
	if job == nil {
		// Also the answer after a restart: the worker is gone, so the account
		// was kept. The browser must treat this as a failure, never as success.
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "no purge job for this account",
			"code":  "no_job",
		})
		return
	}
	writeJSON(w, http.StatusOK, job.snapshot())
}

func (s *Server) handleCancelPurge(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid account id")
		return
	}
	job := s.purge.get(id)
	if job == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "no purge job for this account",
			"code":  "no_job",
		})
		return
	}
	job.mu.Lock()
	job.snap.CancelRequested = true
	cancel := job.cancel
	job.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) runPurge(job *purgeJob, accountID int64) {
	ctx, cancel := context.WithCancel(context.Background())
	job.mu.Lock()
	job.cancel = cancel
	job.mu.Unlock()
	defer cancel()
	// The finished job stays in the slot so the browser can still read why it
	// stopped; a later start() replaces it.

	err := s.Mailer.PurgeAccount(ctx, accountID, func(p mailer.PurgeProgress) error {
		job.mu.Lock()
		defer job.mu.Unlock()
		job.snap.Mailbox = p.Mailbox
		job.snap.MailboxIndex = p.MailboxIndex
		job.snap.MailboxTotal = p.MailboxTotal
		job.snap.Done = p.Done
		job.snap.Total = p.Total
		return ctx.Err()
	})
	if errors.Is(err, mailer.ErrPurgeCancelled) {
		job.finish(purgeCancelled, "")
		return
	}
	if err != nil {
		job.finish(purgeFailed, err.Error())
		return
	}
	// Every mailbox is empty; now drop the account. Taking the sync lock keeps a
	// concurrent sync from inserting rows for an account that no longer exists.
	if err := s.Mailer.WithSyncLock(func() error { return s.Store.DeleteAccount(accountID) }); err != nil {
		job.finish(purgeFailed, err.Error())
		return
	}
	job.finish(purgeDone, "")
}
