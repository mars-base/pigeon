---
title: Settings
description: Read and update web UI settings shared by every browser.
weight: 85
icon: fa-solid fa-sliders
menus:
  main:
    identifier: docs-settings
    parent: docs
    weight: 85
    params:
      icon: fa-solid fa-sliders
---

Client settings live in the server's SQLite database, so every browser
pointing at the same Pigeon instance shares the same language, auto-sync
interval and reader preferences. A new database is created and seeded with
the defaults on first start.

## The settings object

```json
{
  "lang": "en",
  "refreshIntervalMs": 60000,
  "imagesBanner": false,
  "groupBySender": false,
  "threadView": false,
  "serverSyncIntervalMs": 0,
  "notifyNewMail": false
}
```

| Field | Type | Description |
| --- | --- | --- |
| `lang` | string | Web UI language: `en` or `zh`. Default `en`. |
| `refreshIntervalMs` | integer | How often the web UI auto-syncs mailboxes while the page is open. `0` turns auto-sync off. Default `60000` (one minute). |
| `imagesBanner` | boolean | Automatically load remote images when a message opens. When off, remote images are blocked and a banner with a “Show images” button appears above the message body. Default `false`. |
| `groupBySender` | boolean | Collapse the message list into one row per sender. Clicking a row shows that sender's messages in the reader pane, and clicking one expands it in place. Default `false`. |
| `threadView` | boolean | Group replies into one row per conversation in plain mailbox lists. Search results, starred mail and the unified inbox stay flat. Default `false`. |
| `serverSyncIntervalMs` | integer | How often `pigeon serve` syncs every account's inbox in the background, with or without a browser open. `0` turns it off. Default `0`. |
| `notifyNewMail` | boolean | Show a browser notification when an auto-sync brings new mail. Requires notification permission; the page must stay open. Default `false`. |

Allowed `refreshIntervalMs` values: `0` (off), `30000`, `60000`, `120000`,
`300000`, `900000`. Allowed `serverSyncIntervalMs` values: `0` (off),
`300000` (5 min), `900000` (15 min), `1800000` (30 min), `3600000` (1 hour).

## Get settings

`GET /api/settings`

```bash
curl http://127.0.0.1:8787/api/settings
```

## Update settings

`PUT /api/settings` — send any subset of the fields; omitted ones keep their
current values. Returns the full settings object.

```bash
curl -X PUT http://127.0.0.1:8787/api/settings \
  -H 'Content-Type: application/json' \
  -d '{"lang": "zh", "refreshIntervalMs": 300000}'
```

An invalid language or an unsupported interval returns `400 Bad Request`.

## Account signatures

Each account's signature is edited in the Web UI under **Settings → Accounts**:
every account card has a signature textarea below the display name. Like other
settings, edits are only previewed while the panel is open — **Done** saves
them (closing with `Esc` discards them) — and saving issues
`PATCH /api/accounts/{id}` with `{"signature": "…"}`.

The signature belongs to the account (it is not part of the settings object and
is shared by every browser). Clearing the textarea stores an empty signature.
The Web UI appends it to new messages and replies; the REST API never adds it
automatically. See [Sending mail → Signatures and rich text](../send/#signatures-and-rich-text)
for where it appears.

## Conversation view

`threadView` switches plain mailbox lists to one row per conversation. A row
shows the latest subject, the participants, the latest snippet, the number of
messages and an unread dot; clicking it opens the whole conversation stacked in
the reader pane, oldest message first, and marks its unread messages as read.
Reply, forward, star and delete act on each message individually, and keyboard
navigation (↑/↓, `k`/`j`) moves between conversation rows. Multi-select is
hidden while conversation view is on, and **search results, starred mail and
the unified inbox always stay flat**.

In the Web UI the switch lives under **Settings → Reading → Conversation view**
and follows the same Done-to-save rule as every other setting (Esc discards).
The data comes from `GET /api/mailboxes/{id}/threads`; grouping rules and the
response shape are documented in
[Messages → List conversations](../messages/#list-conversations-threads).

## Server background sync

`serverSyncIntervalMs` lets the `pigeon serve` process sync every account's
inbox on its own, so mail keeps arriving (and the local cache stays warm for
the REST API and MCP) even while no browser is open. The Web UI exposes it
under **Settings → General → Background sync (server)** with options off,
5, 15, 30 and 60 minutes; like every setting it is saved on **Done**.

Background runs are cooperative: each account's sync takes the same global
lock as user-triggered syncs and **skips its turn** (logged, retried on the
next tick) whenever a browser operation is in progress, so an open page's
syncs always win. The setting is re-read every tick — enabling or changing it
takes effect without a restart, and a disabled server polls once a minute so
enabling it is picked up promptly. Errors (a broken credential, an unreachable
provider) are logged to the server log and never stop the loop.

## New-mail notifications

`notifyNewMail` makes the Web UI show a browser notification whenever one of
its auto-syncs downloads new mail — useful when Pigeon sits in a background
tab. Ticking the box under **Settings → General → New-mail notifications**
asks for the browser's notification permission right away; if the permission
is denied (or unsupported) the box rolls back and no setting changes. Like
every setting, it is still saved only on **Done**.

Notifications come from the page itself: Pigeon uses no service worker and no
push service, so **the page must stay open** (minimized or in a background tab
is fine — with notifications on, the auto-sync keeps running while the tab is
hidden). Each notification shows the account and the number of new messages,
and clicking it focuses the Pigeon tab. Independently of this setting, the tab
title shows an unread badge — `(12) Pigeon` — that sums every account's inbox
unread count and updates after each sync.

Browsers expose notifications only in a secure context: `http://127.0.0.1` and
`http://localhost` qualify, so the default loopback setup works as-is. When you
reach Pigeon over plain HTTP from another machine, put it behind HTTPS (see
[Security & Deployment](../security/)); without a secure context Firefox and
Chrome do not deliver notifications.