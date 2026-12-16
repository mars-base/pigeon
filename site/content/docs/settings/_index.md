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
  "notifyNewMail": false,
  "proxyEnabled": false,
  "proxyType": "socks5",
  "proxyHost": "",
  "proxyPort": 1080,
  "proxyUsername": "",
  "proxyPasswordSet": false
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
| `proxyEnabled` | boolean | Route connections to your mail providers through the outbound proxy. Default `false`. |
| `proxyType` | string | `socks5` or `http` (HTTP `CONNECT`). Default `socks5`. |
| `proxyHost` | string | Proxy hostname or IP, without a scheme. Default empty. |
| `proxyPort` | integer | Proxy port, 1–65535. Default `1080`. |
| `proxyUsername` | string | Proxy user name, optional. Default empty. |
| `proxyPasswordSet` | boolean | Read-only: whether a proxy password is stored. The password itself is never returned. |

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

## Outbound proxy

Pigeon can route connections to your mail providers through one proxy. It
lives under **Settings → Network** and, like every other setting, is saved on
**Done** — changes take effect on the next connection, no restart needed.

Two protocols are supported:

| Protocol | Handshake | Authentication |
| --- | --- | --- |
| `socks5` | SOCKS5 (RFC 1928) | Optional RFC 1929 user name and password |
| `http` | HTTP `CONNECT` | Optional HTTP Basic |

**What goes through the proxy:** IMAP (sync, fetch, move, delete), SMTP
(sending), and the provider hostname probes used by account auto-detection —
for the accounts that are ticked (see below).

**What does not:** the update check (GitHub) and the DNS MX lookup that feeds
the built-in provider database. The MX lookup only resolves which *embedded*
provider entry applies, and proxying it would break split-horizon DNS and
internal resolvers.

### Per-account proxy

The proxy itself is configured once, but **which accounts use it is decided per
account** — an overseas Gmail account may need it while a domestic account is
faster without it. The list sits below the proxy form in **Settings → Network**:
tick an account to route its IMAP and SMTP traffic through the proxy, leave it
unticked to connect directly. A newly added account always starts unticked.

Each account carries a `useProxy` boolean, so the choice is per account and
survives edits to its other fields:

```bash
curl -X PATCH http://127.0.0.1:8787/api/accounts/1 \
  -H 'Content-Type: application/json' \
  -d '{"useProxy": true}'
```

Like `locked`, `useProxy` may only be changed from loopback — it decides
whether that account's credentials travel through a third-party server. An
account that is not ticked never reads the proxy configuration at all, so a
broken or unreachable proxy cannot affect it.

Provider detection is the one exception: it runs while an account is still
being added, so there is no opt-in to consult and it always follows the global
setting.

**Upgrading.** An installation that already had the proxy enabled keeps every
existing account routed through it; the per-account flags are only ever
backfilled once, on the upgrade itself.

**Domain resolution.** With SOCKS5, Pigeon always sends the hostname to the
proxy rather than resolving it locally (the `socks5h` behaviour), so your
local resolver never sees the mail hostnames. A consequence: a mail host that
only your local resolver can see is not reachable through the proxy. Use HTTP
`CONNECT` or a direct connection in that case.

**The password is write-only.** It is stored AES-256-GCM encrypted in a
separate `settings_secret` table (see
[Security & Deployment](../security/#credentials-at-rest)), never appears in
`GET /api/settings` — which only reports `proxyPasswordSet` — and is never
written to a log or an error message. In the Web UI the field is always empty
when you reopen the panel: leaving it empty keeps the stored password, and
“Remove saved password” deletes it.

**Loopback only.** Because the proxy decides which server receives your mail
credentials, `proxy*` fields may only be changed from the machine running
Pigeon (`127.0.0.1`). Any other request carrying one gets `403 Forbidden`,
and the Web UI greys the pane out with an explanation. The same restriction
applies to the per-account `useProxy` flag.

```bash
curl -X PUT http://127.0.0.1:8787/api/settings \
  -H 'Content-Type: application/json' \
  -d '{"proxyEnabled": true, "proxyType": "socks5", "proxyHost": "127.0.0.1", "proxyPort": 1080}'
```

Send `proxyPassword` only when you want to set or clear it: omitting the field
keeps the stored value, and `""` removes it. An inconsistent combination —
enabled with an empty host, an unknown protocol, a port outside 1–65535 —
returns `400 Bad Request` and nothing is written.

**When the proxy is unreachable**, Pigeon fails loudly instead of falling back
to a direct connection: silently bypassing a proxy you configured for privacy
would be worse than an error. The message names the proxy and the stage, e.g.
`proxy socks5 127.0.0.1:1080: auth to imap.example.com:993: …`. Because the
Web UI itself is served over loopback, you can always open
`http://127.0.0.1:8787` and untick the box to recover. As a last resort:

```bash
sqlite3 ~/.pigeon/pigeon.db "UPDATE settings SET value='false' WHERE key='proxyEnabled'"
```

### Test the proxy

**Settings → Network** has a **Test proxy** button. Clicking it opens a dialog
immediately — the probe can take a few seconds — and the result replaces the
spinner; **2 seconds after the result appears the dialog closes by itself**.
You can also close it earlier with the × button, by clicking outside it, or
with `Esc`.

Three things are worth knowing before you read the verdict:

- **It tests what is on screen, not what is saved.** The fields are read at the
  moment you click, so you can fill in a host and test it without pressing
  **Done**. Nothing is written: the test never saves, and your unsaved edits
  are still exactly what **Done** would commit.
- **The password field may stay empty.** An empty field means “use the stored
  password”, same as when saving.
- **It really opens a TCP connection through the proxy.** There is no such
  thing as pinging a SOCKS5 or HTTP `CONNECT` proxy on its own — both protocols
  require a target — so the probe asks the proxy to open a tunnel to a mail
  server and closes it at once. No IMAP bytes are exchanged.

The target is the **IMAP host of the first account that is ticked to use the
proxy**, or the first account if none is ticked, or `example.com:443` when no
account exists yet. Using the real mail host is deliberate: a proxy that allows
port 443 but blocks 993 is the most common failure, and a fixed target would
report success while mail still could not sync.

The probe gives up after 8 seconds. A failure names the stage it stopped at —
invalid settings, proxy unreachable, credentials rejected, an unexpected
handshake, or the proxy refusing the target — and the underlying error is
shown below it. Every run is also written to the server log as a `proxy test`
line, which is where to look if the dialog closed before you finished reading.

The endpoint is `POST /api/proxy/test`, loopback only (`403 Forbidden` from
anywhere else):

```bash
curl -X POST http://127.0.0.1:8787/api/proxy/test \
  -H 'Content-Type: application/json' \
  -d '{"proxyType": "socks5", "proxyHost": "127.0.0.1", "proxyPort": 1080}'
```

A probe that ran and failed is still a successful call — the answer carries
`ok`, `stage`, `target`, `proxy`, `elapsedMs` and `detail`. `400 Bad Request`
means the request itself was wrong (invalid JSON, or a combination the proxy
package rejects); `404 Not Found` means the `accountId` you passed does not
exist. To aim the probe at a specific account, add `"accountId": 1`.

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
and clicking it focuses the Pigeon tab.

Browsers expose notifications only in a secure context: `http://127.0.0.1` and
`http://localhost` qualify, so the default loopback setup works as-is. When you
reach Pigeon over plain HTTP from another machine, put it behind HTTPS (see
[Security & Deployment](../security/)); without a secure context Firefox and
Chrome do not deliver notifications.