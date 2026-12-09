package mailer

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// ErrPurgeCancelled reports that the caller asked PurgeAccount to stop, which
// it does at the next batch boundary. Mail deleted so far stays deleted.
var ErrPurgeCancelled = errors.New("purge cancelled")

const (
	// purgeBatchUIDs is the number of UIDs per STORE + UID EXPUNGE pair. 500
	// UIDs is roughly 3KB of command line, far below the ~64KB servers accept,
	// and keeps each round trip short enough that cancelling feels responsive.
	purgeBatchUIDs = 500

	// purgeBatchTimeout covers both commands of one batch. It is longer than
	// imapReplyTimeout because expunging 500 messages can make a slow server
	// take minutes to answer.
	purgeBatchTimeout = 5 * time.Minute
)

// PurgeProgress is one observation of a running PurgeAccount.
type PurgeProgress struct {
	Mailbox      string // mailbox being emptied; empty during the initial scan
	MailboxIndex int    // 1-based position among the selected mailboxes
	MailboxTotal int
	Done         int // messages expunged so far, across every mailbox
	Total        int // estimate from the scan; fixed for the whole run
}

// PurgeAccount permanently deletes every message in every mailbox of the
// account on the IMAP server. It never touches the local store: the caller
// deletes the account row only after this returns nil, so a failure anywhere
// leaves the account intact and the purge can simply be retried.
//
// onProgress runs after every batch; returning an error from it stops the run
// with ErrPurgeCancelled. The lock is only checked at entry, so an account
// locked mid-run does not abort it — the local rows are about to be deleted
// anyway.
func (s *Service) PurgeAccount(ctx context.Context, accountID int64, onProgress func(PurgeProgress) error) error {
	acct, err := s.Store.GetAccount(accountID)
	if err != nil {
		return err
	}
	if acct.Locked {
		return ErrAccountLocked
	}

	s.purgeMu.Lock()
	defer s.purgeMu.Unlock()

	c, err := s.connect(acct)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrDeleteRemote, err)
	}
	defer c.Close()

	// Without UIDPLUS the only way to expunge is a bare EXPUNGE, which also
	// removes messages other clients already flagged \Deleted. Refusing is
	// safer than deleting mail the user did not ask about.
	if !c.Caps().Has(imap.CapUIDPlus) {
		return fmt.Errorf("%w: server lacks UIDPLUS; refusing to purge", ErrDeleteRemote)
	}

	list, err := imapReply(c, imapReplyTimeout, func() ([]*imap.ListData, error) {
		return c.List("", "*", nil).Collect()
	})
	if err != nil {
		return fmt.Errorf("%w: imap list: %v", ErrDeleteRemote, err)
	}
	paths := make([]string, 0, len(list))
	for _, ld := range list {
		if hasMailboxAttr(ld.Attrs, imap.MailboxAttrNoSelect) || hasMailboxAttr(ld.Attrs, imap.MailboxAttrNonExistent) {
			continue
		}
		paths = append(paths, ld.Mailbox)
	}

	prog := PurgeProgress{MailboxTotal: len(paths)}
	for _, path := range paths {
		status, err := imapReply(c, imapReplyTimeout, func() (*imap.StatusData, error) {
			return c.Status(path, &imap.StatusOptions{NumMessages: true}).Wait()
		})
		if err != nil {
			return fmt.Errorf("%w: imap status %s: %v", ErrDeleteRemote, path, err)
		}
		if status.NumMessages != nil {
			prog.Total += int(*status.NumMessages)
		}
	}
	if onProgress != nil {
		if err := onProgress(prog); err != nil {
			return ErrPurgeCancelled
		}
	}

	for i, path := range paths {
		if err := ctx.Err(); err != nil {
			return ErrPurgeCancelled
		}
		prog.Mailbox = path
		prog.MailboxIndex = i + 1

		sel, err := imapReply(c, imapReplyTimeout, func() (*imap.SelectData, error) {
			return c.Select(path, nil).Wait()
		})
		if err != nil {
			return fmt.Errorf("%w: imap select %s: %v", ErrDeleteRemote, path, err)
		}
		// A read-only mailbox cannot be emptied; skipping it is not a failure.
		if sel.ReadOnly {
			s.Log.Warn("skipping read-only mailbox during purge", "path", path, "account", acct.Email)
			continue
		}

		uids, err := imapReply(c, imapReplyTimeout, func() ([]imap.UID, error) {
			data, err := c.UIDSearch(&imap.SearchCriteria{}, nil).Wait()
			if err != nil {
				return nil, err
			}
			return data.AllUIDs(), nil
		})
		if err != nil {
			return fmt.Errorf("%w: imap search %s: %v", ErrDeleteRemote, path, err)
		}
		// Some servers truncate long SEARCH replies. Expunging what we did get
		// is still correct, but the count would understate the work.
		if missing := int(sel.NumMessages) - len(uids); missing > 0 {
			s.Log.Warn("search returned fewer UIDs than the mailbox holds",
				"path", path, "account", acct.Email, "expected", sel.NumMessages, "got", len(uids))
		}

		for _, batch := range chunkUIDs(uids, purgeBatchUIDs) {
			if err := expungeUIDSet(c, imap.UIDSetNum(batch...)); err != nil {
				return fmt.Errorf("%w: mailbox %s: %v", ErrDeleteRemote, path, err)
			}
			prog.Done += len(batch)
			if onProgress != nil {
				if err := onProgress(prog); err != nil {
					return ErrPurgeCancelled
				}
			}
		}
	}
	return nil
}

// expungeUIDSet flags a whole set \Deleted and expunges exactly those UIDs.
// It skips ensureExpungeSafe because PurgeAccount only runs against servers
// with UIDPLUS, where the extra SEARCH is pure overhead.
func expungeUIDSet(c *imapclient.Client, set imap.UIDSet) error {
	if err := imapReplyErr(c, purgeBatchTimeout, func() error {
		flags := &imap.StoreFlags{Op: imap.StoreFlagsAdd, Silent: true, Flags: []imap.Flag{imap.FlagDeleted}}
		return c.Store(set, flags, nil).Close()
	}); err != nil {
		return fmt.Errorf("imap store deleted flag: %w", err)
	}
	if err := imapReplyErr(c, purgeBatchTimeout, func() error {
		return c.UIDExpunge(set).Close()
	}); err != nil {
		return fmt.Errorf("imap uid expunge: %w", err)
	}
	return nil
}

// chunkUIDs splits uids into slices of at most n, preserving order. A nil or
// empty input yields no batches rather than one empty batch.
func chunkUIDs(uids []imap.UID, n int) [][]imap.UID {
	if len(uids) == 0 || n <= 0 {
		return nil
	}
	batches := make([][]imap.UID, 0, (len(uids)+n-1)/n)
	for start := 0; start < len(uids); start += n {
		end := min(start+n, len(uids))
		batches = append(batches, uids[start:end])
	}
	return batches
}
