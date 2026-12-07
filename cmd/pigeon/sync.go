package main

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/mars-base/pigeon/internal/mailer"
	"github.com/mars-base/pigeon/internal/store"
)

// serverSyncPoll is how often the loop re-reads the setting while background
// sync is disabled, so enabling it takes effect without a restart.
const serverSyncPoll = time.Minute

// runServerSync periodically syncs every account's INBOX while `pigeon serve`
// runs. The interval comes from the serverSyncIntervalMs setting (0 = off);
// syncs are skipped, not queued, while a user operation holds the mailer.
func runServerSync(ctx context.Context, st *store.Store, m *mailer.Service, log *slog.Logger) {
	for {
		interval := serverSyncInterval(st)
		if interval > 0 {
			syncAllAccounts(ctx, st, m, log)
		} else {
			interval = serverSyncPoll
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

func serverSyncInterval(st *store.Store) time.Duration {
	m, err := st.Settings()
	if err != nil {
		return 0
	}
	ms, err := strconv.ParseInt(m["serverSyncIntervalMs"], 10, 64)
	if err != nil || ms <= 0 {
		return 0
	}
	return time.Duration(ms) * time.Millisecond
}

func syncAllAccounts(ctx context.Context, st *store.Store, m *mailer.Service, log *slog.Logger) {
	accounts, err := st.ListAccounts()
	if err != nil {
		log.Warn("background sync: list accounts", "error", err)
		return
	}
	for _, acct := range accounts {
		if ctx.Err() != nil {
			return
		}
		res, err := m.TrySyncAccount(acct.ID, "INBOX")
		switch {
		case errors.Is(err, mailer.ErrSyncBusy):
			log.Debug("background sync skipped, mailer busy", "account", acct.Email)
		case err != nil:
			log.Warn("background sync failed", "account", acct.Email, "error", err)
		default:
			log.Debug("background sync done", "account", acct.Email, "mailbox", res.Mailbox,
				"newMessages", res.NewMessages)
		}
	}
}
