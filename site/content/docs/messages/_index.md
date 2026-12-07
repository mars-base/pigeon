---
title: Messages & Flags
description: List and read mail, fetch bodies lazily and change read or flagged state.
weight: 50
icon: fa-solid fa-envelope
menus:
  main:
    identifier: docs-messages
    parent: docs
    weight: 50
    params:
      icon: fa-solid fa-envelope
---

## The message object

```json
{
  "id": 42,
  "accountId": 1,
  "mailboxId": 1,
  "mailbox": "INBOX",
  "uid": 507,
  "messageId": "<abc@example.com>",
  "subject": "Invoice for November",
  "from": [{"name": "Billing", "address": "billing@example.com"}],
  "to": [{"name": "", "address": "someone@qq.com"}],
  "cc": [],
  "date": 1764500000,
  "snippet": "Your invoice is attached…",
  "flags": ["\\Seen"],
  "seen": true,
  "flagged": false,
  "answered": false,
  "hasAttachments": true,
  "size": 48211,
  "inReplyTo": "<def@example.com>",
  "references": ["<abc@example.com>", "<def@example.com>"],
  "threadKey": "<abc@example.com>",
  "bodyLoaded": true,
  "attachments": [
    {"id": 7, "filename": "invoice.pdf", "contentType": "application/pdf", "size": 48211}
  ]
}
```

List endpoints return summaries (no bodies). `inReplyTo`, `references` and
`threadKey` are omitted when empty. Opening a message adds:

| Field | Description |
| --- | --- |
| `bodyText` | Plain-text body; derived from HTML when the mail has no text part |
| `bodyHtml` | HTML body, when present |
| `bodyError` | Transient message set when a body fetch failed |
| `attachments` | Stored attachment metadata (`id`, `filename`, `contentType`, `size`); present when the message has attachments and they are cached locally |

Passwords aside, `bodyText`/`bodyHtml` are omitted when empty. Attachment
payloads are never inlined into the message object — download them through
`GET /api/attachments/{id}`.

## List messages in a mailbox

`GET /api/mailboxes/{id}/messages`

| Query | Default | Description |
| --- | --- | --- |
| `limit` | `50` | Page size, maximum `200` |
| `offset` | `0` | Skip this many messages |
| `q` | — | Case-insensitive substring match on subject, snippet or body text |
| `unseen` | — | `1` or `true` returns only unread messages |
| `since` | — | Unix seconds; only messages dated at or after this value |

```bash
curl 'http://127.0.0.1:8787/api/mailboxes/1/messages?limit=20&offset=0'
curl 'http://127.0.0.1:8787/api/mailboxes/1/messages?unseen=1'
```

Messages are ordered newest first (`date DESC, id DESC`). The list reads only
the local cache — it does not contact IMAP and does not mark anything as read.

## List conversations (threads)

`GET /api/mailboxes/{id}/threads`

Accepts the same `limit`, `offset`, `q`, `unseen` and `since` parameters as the
message listing, but pages over whole conversations instead of single messages.

```bash
curl 'http://127.0.0.1:8787/api/mailboxes/1/threads?limit=20'
```

```json
[
  {
    "threadKey": "<abc@example.com>",
    "subject": "Re: Invoice for November",
    "latestDate": 1764500000,
    "count": 3,
    "unread": 1,
    "messages": [
      {"id": 42, "subject": "Invoice for November", "inReplyTo": "", "threadKey": "<abc@example.com>"},
      {"id": 57, "subject": "Re: Invoice for November", "inReplyTo": "<abc@example.com>"},
      {"id": 61, "subject": "Re: Invoice for November", "inReplyTo": "<def@example.com>"}
    ]
  }
]
```

Threads are ordered newest first by their latest message; `messages` inside a
thread are oldest first (`date ASC, id ASC`). `subject` is the subject of the
newest message, and `count`/`unread` cover the whole conversation within this
mailbox. Each entry in `messages` is an ordinary message summary (the fields
`inReplyTo`, `references` and `threadKey` are omitted when empty). Like the
message listing, this endpoint reads only the local cache.

Grouping is resolved during sync from each message's In-Reply-To and References
headers: Pigeon inherits the thread key of the first reference it already knows
locally, then of In-Reply-To, then uses the message's own Message-ID — and for
mail with no Message-ID at all, a normalized-subject fallback (stripped
`Re:`/`Fwd:` prefixes, collapsed whitespace, lowercased, `subj:` prefix).
Messages synced before thread tracking existed each fall back to their own
`uid:` key and remain single-message threads; opening an already-cached
message does not refetch it, so its headers are not backfilled. A reply that
arrives before its parent can also split off temporarily until the parent
shows up in a later sync.

The Web UI's conversation view is covered in
[Settings → Conversation view](../settings/#conversation-view); search
results, starred mail and the unified inbox are always listed flat via
`/messages`.

## List starred messages

`GET /api/starred/messages`

```bash
curl 'http://127.0.0.1:8787/api/starred/messages?limit=20&offset=0'
```

Returns every starred (`flagged`) message across all accounts, newest first
(`date DESC, id DESC`). Accepts the same `limit`, `offset`, `q`, `unseen` and
`since` parameters as the mailbox listing above (`limit` defaults to 50,
maximum 200). Like the mailbox list it reads only the local cache; no starred
mail is returned as an empty array, not `404`.

## Read one message

`GET /api/messages/{id}`

```bash
curl http://127.0.0.1:8787/api/messages/42
```

If the body was not cached during sync, Pigeon selects the mailbox read-only,
fetches the single message with `BODY.PEEK` (so it stays unread) and stores the
body before responding. If that fetch fails, the response still contains the
message with `bodyError` set and `bodyLoaded: false`.

Attachments travel with the raw MIME message and are stored locally in the same
fetch. Each file is capped at **25 MB** — larger attachments are skipped (they
do not appear in the `attachments` array and cannot be downloaded), while the
rest of the mail, including its other attachments, is stored normally. Mail
cached before attachment storage existed is backfilled on first open: Pigeon
refetches the raw message once, extracts the attachments and serves them on
every later request without touching the network. A failed backfill is logged
and does not block the message itself.

Error codes: `404` when the message does not exist, `400` for an invalid ID.

## Download an attachment

`GET /api/attachments/{id}`

```bash
curl -OJ http://127.0.0.1:8787/api/attachments/7
```

Responds with the raw file bytes and `Content-Disposition: attachment` carrying
the attachment's **original filename**, so clients save it under that name —
`curl -OJ` and browsers both honor it. Non-ASCII names use RFC 5987
(`filename*=`). Attachments that arrived without a filename are served as
`attachment`. Downloads are served from the local SQLite cache — no IMAP
round-trip — and support `Range` requests.

| Status | Meaning |
| --- | --- |
| `400` | Invalid attachment ID |
| `404` | Attachment not found (or not cached yet — open its message first) |

## Change flags

`POST /api/messages/{id}/flags`

```bash
# Mark read and star
curl -X POST http://127.0.0.1:8787/api/messages/42/flags \
  -H 'Content-Type: application/json' \
  -d '{"seen": true, "flagged": true}'

# Mark unread
curl -X POST http://127.0.0.1:8787/api/messages/42/flags \
  -H 'Content-Type: application/json' \
  -d '{"seen": false}'
```

| Field | Description |
| --- | --- |
| `seen` | Read/unread (`\Seen`) |
| `flagged` | Starred (`\Flagged`) |

Pass at least one field; both are optional pointers, so omitted fields are left
untouched. The local cache is always updated — starring works even when the
provider does not support `\Flagged` or the mailbox is read-only. Pigeon first
makes a best-effort `STORE` on the IMAP server; if that fails (unsupported
flag, read-only mailbox, unreachable server) the error is logged and the change
is kept locally only. The response returns the updated message.

| Status | Meaning |
| --- | --- |
| `400` | Neither `seen` nor `flagged` provided |
| `404` | Message not found |
| `500` | Local database update failed |

Reading mail through the API never marks it as read automatically — clients
should call this endpoint explicitly (the built-in web UI does so when a
message is opened). MCP read tools follow the same rule.

## Move a message

`POST /api/messages/{id}/move`

```bash
curl -X POST http://127.0.0.1:8787/api/messages/42/move \
  -H 'Content-Type: application/json' \
  -d '{"mailboxId": 7}'
```

| Field | Description |
| --- | --- |
| `mailboxId` | Destination mailbox; must belong to the message's account |

The move happens on the IMAP server first: Pigeon copies the message into the
destination and expunges the source copy (UID-safe when the server supports
UIDPLUS), then updates the local cache in one transaction — the message keeps
its local `id`, moves to the destination mailbox, and both mailboxes' counters
are adjusted. Archiving and restoring are ordinary moves: archiving targets the
mailbox carrying the `\Archive` attribute, and restoring from Trash targets the
inbox. Locked accounts may still move mail; locks only forbid deletion.

Response: `{"ok": true, "message": {…}}` with the moved message. When the
server does not advertise UIDPLUS the destination UID is unknown at that
moment; `message` is `null` and the copy reappears in the destination mailbox
on its next sync.

| Status | Meaning |
| --- | --- |
| `400` | Invalid ID, missing/invalid `mailboxId`, or the destination belongs to another account |
| `404` | Message or mailbox not found |
| `409` | The mailbox's UIDVALIDITY changed on the server; sync the mailbox and retry |
| `502` | IMAP move failed (connection, login, server error) |

## Delete a message

`DELETE /api/messages/{id}`

```bash
# Move to the Trash mailbox
curl -X DELETE http://127.0.0.1:8787/api/messages/42

# Delete permanently
curl -X DELETE 'http://127.0.0.1:8787/api/messages/42?permanent=true'
```

Pigeon deletes on the IMAP server first and only removes the local row after
the server accepted the change, so a failed request leaves the cache untouched.
By default the message is moved to the account's Trash mailbox; pass
`permanent=true` to skip the Trash copy and delete outright. Trash detection,
UID-safe expunge, locked accounts and the full status table are covered in
[Deleting Mail](../delete/).