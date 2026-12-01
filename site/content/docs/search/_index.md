---
title: Search
description: Search cached mail across mailboxes and accounts.
weight: 60
icon: fa-solid fa-magnifying-glass
menus:
  main:
    identifier: docs-search
    parent: docs
    weight: 60
    params:
      icon: fa-solid fa-magnifying-glass
---

`GET /api/search` searches the local cache for a substring in the subject,
snippet or body text.

| Query | Default | Description |
| --- | --- | --- |
| `q` | required | Text to look for; `400` when missing or empty |
| `account` | `0` (all) | Restrict results to one account ID |
| `limit` | `20` | Maximum results, capped at `100` |

```bash
# Across all accounts
curl 'http://127.0.0.1:8787/api/search?q=invoice'

# One account, more results
curl 'http://127.0.0.1:8787/api/search?q=invoice&account=1&limit=50'
```

Results are message summaries ordered newest first, and include the mailbox
path so you can tell where each hit lives:

```json
[
  {
    "id": 42,
    "accountId": 1,
    "mailboxId": 1,
    "mailbox": "INBOX",
    "uid": 507,
    "messageId": "<abc@example.com>",
    "subject": "Invoice for November",
    "from": [{"name": "Billing", "address": "billing@example.com"}],
    "date": 1764500000,
    "snippet": "Your invoice is attached…",
    "seen": true,
    "flagged": false,
    "hasAttachments": true,
    "size": 48211
  }
]
```

Use [read message](../messages/#read-one-message) with a result `id` to fetch
the full body.

## Scope and limits

- Search covers **only locally cached messages**. Run a
  [sync](../mailboxes/) first if the mailbox was never fetched.
- Matching is a case-insensitive `LIKE` substring; `%` and `_` in the query
  are escaped, so they match literally.
- Body text is searchable because Pigeon derives it from HTML when an email
  has no plain-text part.
- There is no dedicated full-text index yet — predicates run over SQLite's
  `LIKE`. For the cached window (the last 7 days per mailbox on first sync
  plus incremental batches) this is fast.

MCP clients can call the equivalent `search_messages` tool with the same
semantics; see [MCP Server](../mcp/).