package mailer

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/emersion/go-imap/v2"
	imapclient "github.com/emersion/go-imap/v2/imapclient"
)

// ErrNoDrafts reports that the account has no mailbox flagged \Drafts, so
// the draft cannot be stored on the server.
var ErrNoDrafts = errors.New("account has no Drafts mailbox")

// ErrDraftRemote reports that saving the draft on the IMAP server failed.
var ErrDraftRemote = errors.New("imap draft save failed")

type DraftResult struct {
	Path      string `json:"path"`
	UID       uint32 `json:"uid"`
	MessageID string `json:"messageId"`
}

// SaveDraft appends the message to the account's \Drafts mailbox with the
// \Draft and \Seen flags. Recipients are optional: drafts may be incomplete.
func (s *Service) SaveDraft(ctx context.Context, accountID int64, req SendRequest) (*DraftResult, error) {
	acct, err := s.Store.GetAccount(accountID)
	if err != nil {
		return nil, err
	}
	msg, messageID, err := buildOutboundMessage(acct, req)
	if err != nil {
		return nil, err
	}
	var raw bytes.Buffer
	if _, err := msg.WriteTo(&raw); err != nil {
		return nil, fmt.Errorf("serialize draft: %w", err)
	}

	c, err := s.connect(acct)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDraftRemote, err)
	}
	defer c.Close()

	path, err := s.findDraftsPath(c, accountID)
	if err != nil {
		return nil, fmt.Errorf("%w: imap list: %v", ErrDraftRemote, err)
	}
	if path == "" {
		return nil, ErrNoDrafts
	}

	data, err := imapReply(c, imapAppendTimeout, func() (*imap.AppendData, error) {
		appendCmd := c.Append(path, int64(raw.Len()), &imap.AppendOptions{
			Flags: []imap.Flag{imap.FlagDraft, imap.FlagSeen},
		})
		if _, err := appendCmd.Write(raw.Bytes()); err != nil {
			return nil, err
		}
		if err := appendCmd.Close(); err != nil {
			return nil, err
		}
		return appendCmd.Wait()
	})
	if err != nil {
		return nil, fmt.Errorf("%w: imap append %s: %v", ErrDraftRemote, path, err)
	}
	res := &DraftResult{Path: path, MessageID: messageID}
	if data != nil {
		res.UID = uint32(data.UID)
	}
	return res, nil
}

// findDraftsPath resolves the mailbox flagged \Drafts. Cached attrs are
// checked first; a live LIST serves as the fallback (mirrors findTrashPath).
func (s *Service) findDraftsPath(c *imapclient.Client, accountID int64) (string, error) {
	boxes, err := s.Store.ListMailboxes(accountID)
	if err == nil {
		for _, mb := range boxes {
			if hasStringAttr(mb.Attrs, string(imap.MailboxAttrDrafts)) {
				return mb.Path, nil
			}
		}
	}
	list, err := imapReply(c, imapReplyTimeout, func() ([]*imap.ListData, error) {
		return c.List("", "*", nil).Collect()
	})
	if err != nil {
		return "", err
	}
	for _, ld := range list {
		if hasMailboxAttr(ld.Attrs, imap.MailboxAttrDrafts) {
			return ld.Mailbox, nil
		}
	}
	return "", nil
}
