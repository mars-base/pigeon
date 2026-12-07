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