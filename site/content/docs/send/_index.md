---
title: Sending Mail
description: Send mail over SMTP, archive a copy to the Sent mailbox, and save drafts to the Drafts mailbox.
weight: 70
icon: fa-solid fa-paper-plane
menus:
  main:
    identifier: docs-send
    parent: docs
    weight: 70
    params:
      icon: fa-solid fa-paper-plane
---

`POST /api/accounts/{id}/send` delivers a message over SMTP and appends a copy
to the account's Sent mailbox.

## Request

```bash
curl -X POST http://127.0.0.1:8787/api/accounts/1/send \
  -H 'Content-Type: application/json' \
  -d '{
    "to": ["ops@example.com"],
    "cc": ["team@example.com"],
    "subject": "Hello from Pigeon",
    "text": "Hi! This was sent by the Pigeon API.",
    "html": "<p>Hi! This was sent by <b>Pigeon</b>.</p>",
    "attachments": [
      {
        "filename": "report.txt",
        "contentType": "text/plain",
        "content": "SGVsbG8gYXR0YWNobWVudA=="
      }
    ]
  }'
```

| Field | Description |
| --- | --- |
| `to`, `cc`, `bcc` | Arrays of plain email address strings; at least one recipient in total is required |
| `subject` | Subject line |
| `text` | Plain-text body |
| `html` | Optional HTML alternative |
| `inReplyTo` | Optional `Message-ID` of the message being replied to |
| `attachments` | Optional array of files, see below |

Recipients are strings (`"ops@example.com"`), not address objects. Provide
`text`, or `html` (or both); Pigeon always sends a plain-text part, adding the
HTML version as an alternative when present.

Each attachment is an object:

| Field | Description |
| --- | --- |
| `filename` | Required file name |
| `contentType` | Optional MIME type; inferred from the file extension when omitted |
| `content` | File bytes, standard base64 |

The whole request body is limited to 36 MB (attachments count base64-encoded).
Decoded attachments are additionally capped at **25 MB total per message**;
exceeding either limit returns `400` before any SMTP connection is opened.
Most mail providers also reject messages beyond roughly 25 MB at delivery
time, in which case the result is a `502`.

## Response

```json
{
  "messageId": "b2f4…@qq.com",
  "appended": true
}
```

| Field | Description |
| --- | --- |
| `messageId` | Generated `Message-ID` of the sent mail |
| `appended` | Whether a copy was appended to the Sent mailbox via IMAP |
| `warning` | Present when sending succeeded but archiving failed |

The copy goes to `sentMailbox`, updated automatically to the server's `\Sent`
mailbox when one exists. If the append fails, the send still succeeds and the
result carries a `warning` instead of an error.

## Errors

| Status | Meaning |
| --- | --- |
| `400` | Invalid request body: malformed JSON, an attachment without `filename`, `content` that is not valid base64, or decoded attachments totalling more than 25 MB |
| `404` | Account not found |
| `502` | SMTP delivery failed, or addresses/configuration were rejected |

`502` covers connection and authentication failures as well as invalid
recipient addresses — Pigeon could not hand the message to the mail server.
Check the error string; it includes the SMTP host and the cause.

## Notes

- Delivery is synchronous; the request returns after the SMTP conversation
  finishes (30-second timeout).
- The SMTP client enforces TLS: `tls` mode uses implicit TLS (SMTPS), `starttls`
  upgrades the plain connection, and `none` still attempts STARTTLS but allows
  plain text.
- SMTP authentication uses `PLAIN`. Accounts with an empty username skip auth
  (useful for local relays).
- Sent mail is not written to the local message cache directly; sync the Sent
  mailbox to list it through the API.

## Suggesting recipients

`GET /api/contacts?q=<query>&limit=8`

```bash
curl 'http://127.0.0.1:8787/api/contacts?q=ann&limit=8'
```

Returns up to `limit` (default 8, maximum 50) `{"name", "address"}` suggestions
aggregated from the From/To/Cc headers of the 3000 most recent cached messages.
Ranking: prefix matches (address or name) first, then frequency, then most
recent use. `q` (at least one character) is required and filtering is
case-insensitive. Results come from the local cache only — no IMAP connection
is made.

The Web UI calls this endpoint for the To/Cc/Bcc fields and shows a typeahead:
↑/↓ highlight an entry, Enter/Tab picks it, Esc dismisses the list, and
clicking picks an entry. Picking inserts `Name <address>` for the token after
the last separator (comma, semicolon or whitespace) and appends `, `.

## Signatures and rich text

Each account can store a plain-text signature under **Settings → Accounts**
(saved when you click **Done**). The Web UI appends it automatically:

- **New messages**: signature at the bottom, cursor placed above it.
- **Replies**: signature followed by the quoted original in a blockquote.
- **Switching the From account** rewrites the signature to the new account's.

The compose body is a rich-text editor with bold, italic, underline, bulleted
and numbered lists, links, and clear-formatting tools. Pasting inserts plain
text only, and HTML restored from a draft is reduced to a small whitelist
(paragraphs, line breaks, basic emphasis, lists, blockquotes, headings, and
`http(s)`/`mailto` links) before it reaches the editor. Sending attaches the
HTML part as an alternative and fills `text` from its plain-text rendering;
drafts keep the HTML as well, so reopening one restores the formatting.

The API itself is unchanged — pass `html` (and optionally `text`) explicitly.
Signatures belong to the account (`signature` field) and only the Web UI
injects them; API callers compose their own bodies.

## Forwarding

The Web UI reader offers two forwarding actions:

- **Forward** opens the composer with `Fwd: <subject>` pre-filled, a forwarded
  header block (From/Date/To/Subject) followed by the original plain text, and
  the original attachments re-fetched from `GET /api/attachments/{id}`.
- **Forward as attachment** downloads the original RFC822 source as an `.eml`
  file and opens the composer with it attached, so the recipient gets the
  message byte-for-byte, including its HTML part and headers.

Both actions only pre-fill the composer; the mail is sent through the normal
`POST /api/accounts/{id}/send` endpoint, and neither sets `inReplyTo` (a
forward starts a new thread).

### Raw message source

`GET /api/messages/{id}/raw` streams the message as stored on the IMAP server.

```bash
curl -OJ http://127.0.0.1:8787/api/messages/42/raw
```

The response has `Content-Type: message/rfc822` and
`Content-Disposition: attachment; filename="<subject>.eml"`. The file name
keeps letters (including CJK), digits, spaces, `.`, `_` and `-`, and drops
everything else; an empty result falls back to `message-<id>`.

| Status | Meaning |
| --- | --- |
| `200` | Raw source returned |
| `400` | Invalid message id |
| `404` | Message not found |
| `409` | The mailbox's UIDVALIDITY changed (`code: "uid_validity_changed"`); sync the mailbox first |
| `502` | Could not fetch the source from the IMAP server (`code: "raw_fetch_failed"`) |

The source is fetched live from the IMAP server and is not cached locally.

## Drafts

`POST /api/accounts/{id}/draft` stores the current composer state instead of
sending it. The request body is identical to `/send`, except that **recipients
are optional** — a draft may be incomplete.

```bash
curl -X POST http://127.0.0.1:8787/api/accounts/1/draft \
  -H 'Content-Type: application/json' \
  -d '{"to": ["ops@example.com"], "subject": "WIP", "text": "half done"}'
```

The message is appended to the account's `\Drafts` mailbox (located via the
`\Drafts` attribute, the same way `\Sent` is used for sending) with the `\Draft`
and `\Seen` flags. On success the response is `201`:

```json
{
  "path": "Drafts",
  "uid": 4211,
  "messageId": "b2f4…@qq.com"
}
```

| Field | Description |
| --- | --- |
| `path` | Path of the mailbox the draft was appended to |
| `uid` | UID of the new draft; `0` when the server lacks UIDPLUS |
| `messageId` | Generated `Message-ID` of the draft |

| Status | Meaning |
| --- | --- |
| `201` | Draft stored |
| `400` | Invalid request body (same rules as sending) |
| `404` | Account not found |
| `409` | The account has no `\Drafts` mailbox (`code: "no_drafts"`) |
| `502` | IMAP connection, listing or append failed |

In the Web UI the compose and reply modals gain a **Save draft** button.
Drafts appear in the Drafts mailbox like any other mail; the reader replaces
Reply with **Continue editing**, reopening the composer with To/Cc/subject/body
pre-filled and attachments restored from the server. Saving again replaces the
previous revision (the new draft is stored before the old copy is deleted
permanently), and sending deletes the draft afterwards.

Limitations: the local message cache stores neither Bcc nor threading headers,
so re-opening a draft cannot restore its Bcc field or its
`In-Reply-To`/`References` headers. A reply's quoted text is part of the body
and survives, but the Bcc recipients would be dropped when the edited draft is
saved or sent again, and sending loses the thread linkage.