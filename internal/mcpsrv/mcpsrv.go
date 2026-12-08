// Package mcpsrv exposes Pigeon's mail store to AI agents over the Model
// Context Protocol, both as a stdio server and as an HTTP endpoint.
package mcpsrv

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/mars-base/pigeon/internal/mailer"
	"github.com/mars-base/pigeon/internal/store"
)

const instructions = `Pigeon is a local email client. These tools read and send mail for the user's
configured IMAP/SMTP accounts.

Guidance:
- Start with mail_list_accounts and mail_list_mailboxes. If a mailbox looks empty, call mail_sync_mailbox to pull fresh mail.
- Read tools never mark messages as read; use mail_set_message_flags when the user wants that.
- For text search use mail_search_messages: it matches subject and sender/recipient metadata, and body=true
  also matches cached snippets and bodies. mail_list_messages only lists one mailbox newest-first.
- Message bodies are fetched from the IMAP server on first access and may take a second.
- mail_send_email delivers immediately over SMTP. Only call it when the user clearly asked to send a message,
  and confirm recipients and content before sending.
- mail_delete_message changes the IMAP server, not just the local cache. Only call it when the user clearly
  asked to delete the message; prefer the default (move to Trash) unless they asked for permanent deletion.
- mail_move_message changes the IMAP server too: it moves a message between mailboxes of the same account
  (e.g. into Archive, or back to INBOX to restore it from Trash).`

type emptyInput struct{}

func New(st *store.Store, m *mailer.Service, version string) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:        "pigeon",
		Title:       "Pigeon Mail",
		Description: "A simple, local-first email client",
		Version:     version,
	}, &mcp.ServerOptions{Instructions: instructions})
	registerTools(server, st, m)
	return server
}

func registerTools(server *mcp.Server, st *store.Store, m *mailer.Service) {
	mcp.AddTool(server, tool("mail_list_accounts",
		"List the mail accounts Pigeon can reach, with unread counts.",
		readOnly), func(ctx context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, accountsOutput, error) {
		accounts, err := st.ListAccounts()
		if err != nil {
			return nil, accountsOutput{}, err
		}
		out := accountsOutput{Accounts: make([]accountInfo, 0, len(accounts))}
		for _, a := range accounts {
			out.Accounts = append(out.Accounts, accountInfo{ID: a.ID, Name: a.Name, Email: a.Email, Unread: a.Unread})
		}
		return nil, out, nil
	})

	mcp.AddTool(server, tool("mail_list_mailboxes",
		"List an account's mailboxes with unread and total counts, newest sync state included.",
		readOnly), func(ctx context.Context, _ *mcp.CallToolRequest, in listMailboxesInput) (*mcp.CallToolResult, mailboxesOutput, error) {
		acct, err := resolveAccount(st, in.Account)
		if err != nil {
			return nil, mailboxesOutput{}, err
		}
		mailboxes, err := st.ListMailboxes(acct.ID)
		if err != nil {
			return nil, mailboxesOutput{}, err
		}
		out := mailboxesOutput{Account: acct.Email, Mailboxes: make([]mailboxInfo, 0, len(mailboxes))}
		for _, mb := range mailboxes {
			out.Mailboxes = append(out.Mailboxes, mailboxInfo{
				ID: mb.ID, Name: mb.Name, Path: mb.Path, Unread: mb.Unread, Total: mb.Total,
				Attrs: mb.Attrs, LastSyncAt: formatUnix(mb.LastSyncAt),
			})
		}
		return nil, out, nil
	})

	mcp.AddTool(server, tool("mail_list_messages",
		"List messages in one mailbox, newest first, with sender, subject, date and snippet."+
			" This does not search; use mail_search_messages for text queries.",
		readOnly), func(ctx context.Context, _ *mcp.CallToolRequest, in listMessagesInput) (*mcp.CallToolResult, messagesOutput, error) {
		acct, mb, err := resolveMailbox(st, in.Account, in.Mailbox)
		if err != nil {
			return nil, messagesOutput{}, err
		}
		limit := clampLimit(in.Limit)
		messages, err := st.ListMessages(mb.ID, store.ListOptions{
			Limit:      limit,
			UnseenOnly: in.UnseenOnly,
		})
		if err != nil {
			return nil, messagesOutput{}, err
		}
		out := messagesOutput{Account: acct.Email, Mailbox: mb.Path, Messages: toMessageInfos(messages)}
		return nil, out, nil
	})

	mcp.AddTool(server, tool("mail_read_message",
		"Read one message. Fetches the body from the IMAP server when it is not cached. Does not mark it read.",
		readOnly), func(ctx context.Context, _ *mcp.CallToolRequest, in readMessageInput) (*mcp.CallToolResult, messageDetail, error) {
		msg, err := st.GetMessage(in.ID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, messageDetail{}, fmt.Errorf("message %d not found", in.ID)
			}
			return nil, messageDetail{}, err
		}
		if !msg.BodyLoaded {
			if err := m.EnsureBody(msg); err != nil {
				return nil, messageDetail{}, fmt.Errorf("fetch body: %w", err)
			}
			if refreshed, err := st.GetMessage(in.ID); err == nil {
				msg = refreshed
			}
		}
		out := messageDetail{
			messageInfo: toMessageInfo(*msg),
			MessageID:   msg.MessageID,
			To:          msg.To,
			Cc:          msg.Cc,
			Text:        truncate(msg.BodyText, 64<<10),
			Flags:       msg.Flags,
		}
		if in.IncludeHTML {
			out.HTML = truncate(msg.BodyHTML, 256<<10)
		}
		if msg.HasAttachments {
			_ = m.EnsureAttachments(msg)
			if atts, err := st.ListMessageAttachments(msg.ID); err == nil {
				out.Attachments = atts
			}
		}
		return nil, out, nil
	})

	mcp.AddTool(server, tool("mail_search_messages",
		"Search cached mail across mailboxes and accounts — the same search the web UI performs. The"+
			" free-text query matches subject and sender/recipient metadata (not snippets); set body=true"+
			" to also match cached snippets and bodies.",
		readOnly), func(ctx context.Context, _ *mcp.CallToolRequest, in searchInput) (*mcp.CallToolResult, searchOutput, error) {
		if strings.TrimSpace(in.Query) == "" && strings.TrimSpace(in.From) == "" &&
			strings.TrimSpace(in.Subject) == "" && in.Since == "" && in.Until == "" {
			return nil, searchOutput{}, errors.New("query, from, subject, since or until is required")
		}
		var accountID int64
		if in.Account != "" {
			acct, err := resolveAccount(st, in.Account)
			if err != nil {
				return nil, searchOutput{}, err
			}
			accountID = acct.ID
		}
		since, err := parseDateBound(in.Since, false)
		if err != nil {
			return nil, searchOutput{}, fmt.Errorf("since: %w", err)
		}
		until, err := parseDateBound(in.Until, true)
		if err != nil {
			return nil, searchOutput{}, fmt.Errorf("until: %w", err)
		}
		if since > 0 && until > 0 && since > until {
			return nil, searchOutput{}, errors.New("since must not be after until")
		}
		messages, err := st.SearchMessages(store.SearchOptions{
			Query:     in.Query,
			From:      in.From,
			Subject:   in.Subject,
			Body:      in.Body,
			Since:     since,
			Until:     until,
			AccountID: accountID,
			Limit:     clampLimit(in.Limit),
		})
		if err != nil {
			return nil, searchOutput{}, err
		}
		return nil, searchOutput{Query: in.Query, Results: toMessageInfos(messages)}, nil
	})

	mcp.AddTool(server, tool("mail_sync_mailbox",
		"Fetch new mail from the IMAP server for one mailbox (default INBOX) and refresh mailbox counts.",
		nil), func(ctx context.Context, _ *mcp.CallToolRequest, in syncInput) (*mcp.CallToolResult, mailer.SyncResult, error) {
		acct, err := resolveAccount(st, in.Account)
		if err != nil {
			return nil, mailer.SyncResult{}, err
		}
		res, err := m.SyncAccount(acct.ID, in.Mailbox)
		if err != nil {
			return nil, mailer.SyncResult{}, err
		}
		return nil, *res, nil
	})

	mcp.AddTool(server, tool("mail_set_message_flags",
		"Change a message's read or flagged state, on the IMAP server and locally.",
		nil), func(ctx context.Context, _ *mcp.CallToolRequest, in setFlagsInput) (*mcp.CallToolResult, messageInfo, error) {
		if in.Seen == nil && in.Flagged == nil {
			return nil, messageInfo{}, errors.New("pass seen and/or flagged")
		}
		msg, err := m.SetFlags(in.ID, in.Seen, in.Flagged)
		if err != nil {
			return nil, messageInfo{}, err
		}
		return nil, toMessageInfo(*msg), nil
	})

	mcp.AddTool(server, tool("mail_delete_message",
		"Delete one message on the IMAP server and locally. By default the message is moved to the Trash"+
			" mailbox; a message already in Trash, or permanent=true, is deleted permanently. Accounts without"+
			" a Trash mailbox reject a regular delete, so retry with permanent=true after the user confirms.",
		deleteAnnotations), func(ctx context.Context, _ *mcp.CallToolRequest, in deleteMessageInput) (*mcp.CallToolResult, deleteOutput, error) {
		if err := m.DeleteMessage(in.ID, in.Permanent); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, deleteOutput{}, fmt.Errorf("message %d not found", in.ID)
			}
			return nil, deleteOutput{}, err
		}
		return nil, deleteOutput{OK: true}, nil
	})

	mcp.AddTool(server, tool("mail_move_message",
		"Move one message to another mailbox of the same account, on the IMAP server and locally."+
			" Use it to archive mail, file it into a folder, or restore a message from Trash back to INBOX.",
		moveAnnotations), func(ctx context.Context, _ *mcp.CallToolRequest, in moveMessageInput) (*mcp.CallToolResult, moveOutput, error) {
		msg, err := st.GetMessage(in.ID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, moveOutput{}, fmt.Errorf("message %d not found", in.ID)
			}
			return nil, moveOutput{}, err
		}
		dest, err := resolveAccountMailbox(st, msg.AccountID, in.Mailbox)
		if err != nil {
			return nil, moveOutput{}, err
		}
		if _, err := m.MoveMessage(in.ID, dest.ID); err != nil {
			return nil, moveOutput{}, err
		}
		return nil, moveOutput{OK: true, Mailbox: dest.Path}, nil
	})

	mcp.AddTool(server, tool("mail_send_email",
		"Sends an email immediately over SMTP and saves a copy to the Sent mailbox. Requires explicit user intent.",
		sendAnnotations), func(ctx context.Context, _ *mcp.CallToolRequest, in sendInput) (*mcp.CallToolResult, sendOutput, error) {
		acct, err := resolveAccount(st, in.Account)
		if err != nil {
			return nil, sendOutput{}, err
		}
		if len(in.To)+len(in.Cc)+len(in.Bcc) == 0 {
			return nil, sendOutput{}, errors.New("at least one recipient is required")
		}
		res, err := m.Send(ctx, acct.ID, mailer.SendRequest{
			To:          in.To,
			Cc:          in.Cc,
			Bcc:         in.Bcc,
			Subject:     in.Subject,
			Text:        in.Text,
			HTML:        in.HTML,
			InReplyTo:   in.InReplyTo,
			Attachments: in.Attachments,
		})
		if err != nil {
			return nil, sendOutput{}, err
		}
		return nil, sendOutput{OK: true, MessageID: res.MessageID, Appended: res.Appended, Warning: res.Warning}, nil
	})
}

var readOnly = &mcp.ToolAnnotations{ReadOnlyHint: true}

var sendAnnotations = &mcp.ToolAnnotations{
	Title:          "Send email",
	ReadOnlyHint:   false,
	IdempotentHint: false,
	OpenWorldHint:  boolPtr(true),
}

var deleteAnnotations = &mcp.ToolAnnotations{
	Title:           "Delete message",
	ReadOnlyHint:    false,
	DestructiveHint: boolPtr(true),
	IdempotentHint:  false,
	OpenWorldHint:   boolPtr(true),
}

var moveAnnotations = &mcp.ToolAnnotations{
	Title:          "Move message",
	ReadOnlyHint:   false,
	IdempotentHint: false,
	OpenWorldHint:  boolPtr(true),
}

func tool(name, description string, annotations *mcp.ToolAnnotations) *mcp.Tool {
	return &mcp.Tool{Name: name, Description: description, Annotations: annotations}
}

func boolPtr(b bool) *bool { return &b }

// ---- input types ----

type listMailboxesInput struct {
	Account string `json:"account,omitempty" jsonschema:"account ID, email address or name; optional when exactly one account is configured"`
}

type listMessagesInput struct {
	Account    string `json:"account,omitempty" jsonschema:"account ID, email address or name; optional when exactly one account is configured"`
	Mailbox    string `json:"mailbox,omitempty" jsonschema:"mailbox path or display name (e.g. INBOX, Sent, Archive); defaults to INBOX"`
	Limit      int    `json:"limit,omitempty" jsonschema:"maximum number of messages to return (default 20, max 100)"`
	UnseenOnly bool   `json:"unseenOnly,omitempty" jsonschema:"only return unread messages"`
}

type readMessageInput struct {
	ID          int64 `json:"id" jsonschema:"message ID from mail_list_messages or mail_search_messages"`
	IncludeHTML bool  `json:"includeHtml,omitempty" jsonschema:"also return the HTML body when present"`
}

type searchInput struct {
	Query   string `json:"query,omitempty" jsonschema:"text to look for in the subject, sender and recipient fields (and the body when body=true)"`
	From    string `json:"from,omitempty" jsonschema:"only messages whose sender name or address contains this text"`
	Subject string `json:"subject,omitempty" jsonschema:"only messages whose subject contains this text"`
	Body    bool   `json:"body,omitempty" jsonschema:"also match cached message bodies with query; slower on large mailboxes"`
	Since   string `json:"since,omitempty" jsonschema:"only messages on or after this date (YYYY-MM-DD or RFC3339)"`
	Until   string `json:"until,omitempty" jsonschema:"only messages on or before this date (YYYY-MM-DD or RFC3339)"`
	Account string `json:"account,omitempty" jsonschema:"limit the search to one account (ID, email or name); omit to search all"`
	Limit   int    `json:"limit,omitempty" jsonschema:"maximum number of results (default 20, max 100)"`
}

type syncInput struct {
	Account string `json:"account,omitempty" jsonschema:"account ID, email address or name; optional when exactly one account is configured"`
	Mailbox string `json:"mailbox,omitempty" jsonschema:"mailbox path to sync; defaults to INBOX"`
}

type setFlagsInput struct {
	ID      int64 `json:"id" jsonschema:"message ID"`
	Seen    *bool `json:"seen,omitempty" jsonschema:"set or clear the read flag"`
	Flagged *bool `json:"flagged,omitempty" jsonschema:"set or clear the starred/flagged flag"`
}

type deleteMessageInput struct {
	ID        int64 `json:"id" jsonschema:"message ID"`
	Permanent bool  `json:"permanent,omitempty" jsonschema:"delete permanently instead of moving the message to the Trash mailbox"`
}

type moveMessageInput struct {
	ID      int64  `json:"id" jsonschema:"message ID"`
	Mailbox string `json:"mailbox" jsonschema:"destination mailbox path or display name inside the same account (e.g. Archive, INBOX, Trash)"`
}

type sendInput struct {
	Account     string              `json:"account,omitempty" jsonschema:"account ID, email address or name; optional when exactly one account is configured"`
	To          []string            `json:"to" jsonschema:"recipient email addresses"`
	Cc          []string            `json:"cc,omitempty" jsonschema:"CC recipients"`
	Bcc         []string            `json:"bcc,omitempty" jsonschema:"BCC recipients"`
	Subject     string              `json:"subject" jsonschema:"subject line"`
	Text        string              `json:"text" jsonschema:"plain-text body"`
	HTML        string              `json:"html,omitempty" jsonschema:"optional HTML body sent as an alternative"`
	InReplyTo   string              `json:"inReplyTo,omitempty" jsonschema:"Message-ID of the message being replied to"`
	Attachments []mailer.Attachment `json:"attachments,omitempty" jsonschema:"files to attach; content is standard base64"`
}

// ---- output types ----

type accountsOutput struct {
	Accounts []accountInfo `json:"accounts"`
}

type accountInfo struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Unread int    `json:"unread"`
}

type mailboxesOutput struct {
	Account   string        `json:"account"`
	Mailboxes []mailboxInfo `json:"mailboxes"`
}

type mailboxInfo struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	Path       string   `json:"path"`
	Unread     int      `json:"unread"`
	Total      int      `json:"total"`
	Attrs      []string `json:"attrs"`
	LastSyncAt string   `json:"lastSyncAt,omitempty"`
}

type messageInfo struct {
	ID             int64           `json:"id"`
	AccountID      int64           `json:"accountId"`
	Mailbox        string          `json:"mailbox,omitempty"`
	Subject        string          `json:"subject"`
	From           []store.Address `json:"from"`
	Date           string          `json:"date"`
	Snippet        string          `json:"snippet,omitempty"`
	Seen           bool            `json:"seen"`
	Flagged        bool            `json:"flagged"`
	HasAttachments bool            `json:"hasAttachments"`
}

type messageDetail struct {
	messageInfo
	MessageID   string             `json:"messageId"`
	To          []store.Address    `json:"to"`
	Cc          []store.Address    `json:"cc"`
	Text        string             `json:"text"`
	HTML        string             `json:"html,omitempty"`
	Flags       []string           `json:"flags"`
	Attachments []store.Attachment `json:"attachments,omitempty"`
}

type messagesOutput struct {
	Account  string        `json:"account"`
	Mailbox  string        `json:"mailbox"`
	Messages []messageInfo `json:"messages"`
}

type searchOutput struct {
	Query   string        `json:"query"`
	Results []messageInfo `json:"results"`
}

type sendOutput struct {
	OK        bool   `json:"ok"`
	MessageID string `json:"messageId"`
	Appended  bool   `json:"appended"`
	Warning   string `json:"warning,omitempty"`
}

type deleteOutput struct {
	OK bool `json:"ok"`
}

type moveOutput struct {
	OK      bool   `json:"ok"`
	Mailbox string `json:"mailbox"`
}

// ---- helpers ----

func resolveAccount(st *store.Store, ref string) (*store.Account, error) {
	accounts, err := st.ListAccounts()
	if err != nil {
		return nil, err
	}
	if len(accounts) == 0 {
		return nil, errors.New("no mail account is configured yet")
	}
	ref = strings.TrimSpace(ref)
	if ref == "" {
		if len(accounts) == 1 {
			return &accounts[0], nil
		}
		return nil, fmt.Errorf("multiple accounts are configured; pass one of: %s", accountList(accounts))
	}
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil {
		for i := range accounts {
			if accounts[i].ID == id {
				return &accounts[i], nil
			}
		}
	}
	for i := range accounts {
		a := &accounts[i]
		if strings.EqualFold(a.Email, ref) || strings.EqualFold(a.Name, ref) {
			return a, nil
		}
	}
	return nil, fmt.Errorf("account %q not found; configured: %s", ref, accountList(accounts))
}

func accountList(accounts []store.Account) string {
	parts := make([]string, 0, len(accounts))
	for _, a := range accounts {
		parts = append(parts, fmt.Sprintf("%d=%s (%s)", a.ID, a.Email, a.Name))
	}
	return strings.Join(parts, ", ")
}

func resolveMailbox(st *store.Store, accountRef, mailboxRef string) (*store.Account, *store.Mailbox, error) {
	acct, err := resolveAccount(st, accountRef)
	if err != nil {
		return nil, nil, err
	}
	mailboxes, err := st.ListMailboxes(acct.ID)
	if err != nil {
		return nil, nil, err
	}
	if len(mailboxes) == 0 {
		return nil, nil, fmt.Errorf("no mailboxes cached for %s; call mail_sync_mailbox first", acct.Email)
	}
	want := strings.TrimSpace(mailboxRef)
	if want == "" {
		for i := range mailboxes {
			if strings.EqualFold(mailboxes[i].Path, "INBOX") || hasAttr(mailboxes[i].Attrs, `\Inbox`) {
				return acct, &mailboxes[i], nil
			}
		}
		return acct, &mailboxes[0], nil
	}
	for i := range mailboxes {
		if strings.EqualFold(mailboxes[i].Path, want) || strings.EqualFold(mailboxes[i].Name, want) {
			return acct, &mailboxes[i], nil
		}
	}
	names := make([]string, 0, len(mailboxes))
	for _, mb := range mailboxes {
		names = append(names, mb.Path)
	}
	return nil, nil, fmt.Errorf("mailbox %q not found in %s; available: %s", want, acct.Email, strings.Join(names, ", "))
}

func hasAttr(attrs []string, want string) bool {
	for _, a := range attrs {
		if strings.EqualFold(a, want) {
			return true
		}
	}
	return false
}

// resolveAccountMailbox locates a destination inside one account: an exact
// path match wins, otherwise a unique display-name match.
func resolveAccountMailbox(st *store.Store, accountID int64, ref string) (*store.Mailbox, error) {
	want := strings.TrimSpace(ref)
	if want == "" {
		return nil, errors.New("mailbox is required")
	}
	mailboxes, err := st.ListMailboxes(accountID)
	if err != nil {
		return nil, err
	}
	for i := range mailboxes {
		if strings.EqualFold(mailboxes[i].Path, want) {
			return &mailboxes[i], nil
		}
	}
	var matches []*store.Mailbox
	for i := range mailboxes {
		if strings.EqualFold(mailboxes[i].Name, want) {
			matches = append(matches, &mailboxes[i])
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	names := make([]string, 0, len(mailboxes))
	for _, mb := range mailboxes {
		names = append(names, mb.Path)
	}
	return nil, fmt.Errorf("mailbox %q not found; available: %s", want, strings.Join(names, ", "))
}

func toMessageInfos(messages []store.Message) []messageInfo {
	out := make([]messageInfo, 0, len(messages))
	for _, m := range messages {
		out = append(out, toMessageInfo(m))
	}
	return out
}

func toMessageInfo(m store.Message) messageInfo {
	return messageInfo{
		ID:             m.ID,
		AccountID:      m.AccountID,
		Mailbox:        m.Mailbox,
		Subject:        m.Subject,
		From:           nonNilAddresses(m.From),
		Date:           formatUnix(m.Date),
		Snippet:        m.Snippet,
		Seen:           m.Seen,
		Flagged:        m.Flagged,
		HasAttachments: m.HasAttachments,
	}
}

func nonNilAddresses(in []store.Address) []store.Address {
	if in == nil {
		return []store.Address{}
	}
	return in
}

func formatUnix(sec int64) string {
	if sec == 0 {
		return ""
	}
	return time.Unix(sec, 0).Format(time.RFC3339)
}

func clampLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

// parseDateBound parses a YYYY-MM-DD date or RFC3339 timestamp into Unix
// seconds. Date-only values resolve to local midnight; endOfDay extends them
// to the last second of that day.
func parseDateBound(v string, endOfDay bool) (int64, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, nil
	}
	if t, err := time.ParseInLocation("2006-01-02", v, time.Local); err == nil {
		if endOfDay {
			t = t.AddDate(0, 0, 1).Add(-time.Second)
		}
		return t.Unix(), nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return 0, fmt.Errorf("invalid date %q, want YYYY-MM-DD or RFC3339", v)
	}
	return t.Unix(), nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := s[:max]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return cut + "…"
}
