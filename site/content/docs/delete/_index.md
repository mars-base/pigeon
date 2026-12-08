---
title: Deleting Mail
description: Move messages to the Trash mailbox or delete them permanently.
weight: 55
icon: fa-solid fa-trash-can
menus:
  main:
    identifier: docs-delete
    parent: docs
    weight: 55
    params:
      icon: fa-solid fa-trash-can
---

Deleting is a server-side operation: Pigeon deletes on the IMAP server first
and only removes the local row after the server accepted the change, so a
failed request leaves the cache untouched. The REST API, the MCP
`mail_delete_message` tool (see [MCP Server](../mcp/)) and the web UI all share the
same semantics.

## In the web UI

The web UI exposes the action through the trash button in the reader toolbar,
the button that appears on a hovered list row, and the Delete key while a
message is open. Deleting a message that is already in Trash asks for
confirmation because it cannot be undone. When the account has no Trash
mailbox the request fails with `code: "no_trash"`; the UI then asks whether to
delete the message permanently and retries with `permanent=true`.

### Bulk actions

Click the select button in the list toolbar to enter selection mode. Rows show
checkboxes instead of avatars — click a row (or press Enter/Space) to toggle
it, and the checkbox in the bottom bar selects every message in the list.
The bar shows the selection count and offers two actions: **Delete** moves the
selected messages to Trash (any that already live there are deleted
permanently), while **Delete permanently** skips Trash and removes all of them
from the server outright — handy for clearing out accumulated newsletter mail.
Both actions ask for confirmation first. Messages are deleted one API call at
a time; a progress dialog in the middle of the screen tracks the run —
labelled Deleting for Trash moves and Permanently deleting for server-side
removal — and closes itself when done, followed by a toast summarizing
successes or failures.
Press Esc to leave selection mode. With sender grouping on, selection mode
keeps the grouped list: each sender row shows a checkbox on the right that
selects every message from that sender at once (a partially selected group
shows a dash). Clicking the rest of a group row still opens the group, and the
select-all checkbox in the bottom bar covers every message in the list.

Opening a group also shows a select button at the top of the message list in
the reader pane. That selection applies only to the messages of the open
group: tick individual messages or select the whole group, then use the
Delete / Delete permanently buttons in the bar at the bottom of the group
view. The list on the left is untouched.

## Move to Trash or delete permanently

`DELETE /api/messages/{id}`

```bash
# Move to the Trash mailbox
curl -X DELETE http://127.0.0.1:8787/api/messages/42

# Delete permanently
curl -X DELETE 'http://127.0.0.1:8787/api/messages/42?permanent=true'
```

By default the message is copied to the account's `\Trash` mailbox and expunged
from its current mailbox; a message that already lives in Trash is deleted
permanently instead. Pass `permanent=1` (or `permanent=true`) to skip the Trash
copy and delete outright.

Whether a message counts as "in Trash" is decided by the `\Trash` attribute of
the mailbox it currently lives in, not by its path — the same rule Gmail
follows.

## Safe expunge

The expunge is UID-safe. On servers with `UIDPLUS` (IMAP4rev2 implies it)
Pigeon uses `UID EXPUNGE` so only the target message is removed. Without
UIDPLUS the client falls back to a plain `EXPUNGE` and refuses with `502` when
another message in the mailbox already carries `\Deleted` — the check runs
before any change, so the server stays untouched. If the copy to Trash succeeds
but the expunge fails, the message remains in both mailboxes on the server and
the request reports `502`; the next sync reflects the real state.

## Locked accounts

Deleting mail is disabled for locked accounts (see `pigeon account lock`, or
toggle the lock in Settings → Lock when the web UI is opened locally); unlock
the account first.

## Status codes

| Status | Meaning |
| --- | --- |
| `204` | Deleted; no response body |
| `400` | Invalid message ID |
| `404` | Message not found |
| `409` | The account has no Trash mailbox (`code: "no_trash"`; retry with `permanent=true`), or the mailbox UIDVALIDITY changed — run a sync first |
| `423` | The account is locked — unlock it first |
| `500` | Local database update failed |
| `502` | The IMAP operation failed; the local cache is unchanged |