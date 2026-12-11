---
title: MCP Server
description: Connect AI clients to Pigeon over stdio or Streamable HTTP.
weight: 90
icon: fa-solid fa-robot
menus:
  main:
    identifier: docs-mcp
    parent: docs
    weight: 90
    params:
      icon: fa-solid fa-robot
---

Pigeon ships an MCP server exposing ten mail tools. The recommended setup is
the `/mcp` HTTP endpoint of a running `pigeon serve`; stdio is only meant for
clients that can launch MCP servers exclusively as local subprocesses.

**After adding the server, restart your agent** (or start a new session) —
an agent already running does not pick up a server added mid-session, so the
tools stay invisible until it restarts.

## Streamable HTTP (recommended)

`pigeon serve` mounts the MCP endpoint at `/mcp`. It is stateless and replies
with JSON (`application/json`, not SSE). Authentication is the same as the REST
API: loopback clients connect without credentials, non-loopback clients must
send a bearer token.

```json
{
  "mcpServers": {
    "pigeon-mail": {
      "type": "http",
      "url": "http://127.0.0.1:8787/mcp",
      "headers": { "Authorization": "Bearer pigeon_xxx" }
    }
  }
}
```

Instead of the CLI, you can edit `~/.claude.json` directly: put this object
under the top-level `mcpServers` to make it available to every project, or
under `projects → "<project path>" → mcpServers` for a single project. Adding
a new key only appends one entry — other MCP servers already configured are
untouched. The key name becomes the tool namespace.
Run `claude mcp list` to verify the entry.

## Connecting from Claude Code

The MCP setup is client-side; it is the same whichever Claude model the
client runs (Opus, Sonnet, …). Claude Code registers the endpoint in one
command:

```bash
claude mcp add --transport http pigeon-mail http://127.0.0.1:8787/mcp
```

The registration defaults to **local scope**: it is stored in
`~/.claude.json` under the current project path and only applies when Claude
Code runs in that directory. Other scopes:

```bash
# available in every project on this machine
claude mcp add --scope user --transport http pigeon-mail http://127.0.0.1:8787/mcp

# shared with the repository through .mcp.json
claude mcp add --scope project --transport http pigeon-mail http://127.0.0.1:8787/mcp
```

When the endpoint is not on loopback, the token is created on the server host
and used on the client host. On the server:

```bash
pigeon token create --name claude
```

Copy the printed token — it is shown only once. On the client:

```bash
claude mcp add --scope user --transport http pigeon-mail http://192.168.1.10:8787/mcp \
  -H "Authorization: Bearer <token>"
```

The typical setup is the pigeon server on one host and the client on the
user's own computer or a VM in the same LAN, reaching it by IP — no domain
name is needed. Start the server on a LAN-reachable address first, e.g.
`PIGEON_ADDR=0.0.0.0:8787 pigeon serve`.

The token is written to the client config in plain text. For a shared
`.mcp.json`, keep it in an environment variable instead and reference it as
`Bearer ${PIGEON_TOKEN}`.

The server name (`pigeon-mail` above) becomes the tool namespace, so the tools
appear as `mcp__pigeon-mail__mail_list_messages` and so on. `claude mcp list`
health-checks the connection, and the ten tools load when a session
starts. Claude Desktop and other clients with custom Streamable HTTP
connectors take the same URL.

When `HTTP_PROXY`/`HTTPS_PROXY` are exported (corporate proxies), client
requests to pigeon may go through the proxy instead of connecting directly,
and Claude Code reports e.g. `Failed to connect — HTTP 502 trying to load
OAuth metadata`. Exclude loopback so requests reach pigeon directly:

```bash
export NO_PROXY=127.0.0.1,localhost
```

In Claude Code, set this permanently in the `env` block of
`~/.claude/settings.json`:

```json
{
  "env": {
    "NO_PROXY": "127.0.0.1,localhost,::1",
    "no_proxy": "127.0.0.1,localhost,::1"
  }
}
```

## Connecting from Codex

Codex CLI registers the endpoint with `codex mcp add`; the entry lands in the
user-level `~/.codex/config.toml`:

```bash
codex mcp add pigeon-mail --url http://127.0.0.1:8787/mcp
```

The equivalent entry in `~/.codex/config.toml` is:

```toml
[mcp_servers.pigeon-mail]
url = "http://127.0.0.1:8787/mcp"
```

`codex mcp list` shows configured servers and health, and
`codex mcp remove pigeon-mail` unregisters the server. For a non-loopback endpoint
the token is created on the server host and used on the client host. On the
server:

```bash
pigeon token create --name codex
```

Copy the printed token — it is shown only once. On the client, export it in
your shell profile and reference the variable from `config.toml`:

```bash
export PIGEON_TOKEN=<token>
```

```toml
[mcp_servers.pigeon-mail]
url = "http://192.168.1.10:8787/mcp"
bearer_token_env_var = "PIGEON_TOKEN"
```

`enabled = false` skips a server without deleting its config, and
`required = true` makes `codex exec` fail when the server cannot start.
Codex honours `NO_PROXY`, so when `HTTP_PROXY`/`HTTPS_PROXY` are set, add
`NO_PROXY=127.0.0.1,localhost` just like for Claude Code.

## stdio (not recommended)

`pigeon mcp` is only for clients that cannot speak HTTP MCP. Each client spawns
its own process, which opens the same data directory directly and bypasses the
HTTP token layer — the OS user running the process is the only access boundary.
Every client also needs its own configuration. Prefer the HTTP endpoint above.

```json
{
  "mcpServers": {
    "pigeon-mail": {
      "command": "pigeon",
      "args": ["mcp"]
    }
  }
}
```

The process reads MCP JSON-RPC on stdin/stdout and logs to stderr. It opens the
same data directory as `pigeon serve` (`~/.pigeon` by default); pass
`--data DIR` in `args` if you use a custom location.

## Tools

Tool names carry a `mail_` prefix so they stay unambiguous when other MCP
servers are connected.

| Tool | Parameters | Description |
| --- | --- | --- |
| `mail_list_accounts` | — | Accounts with unread counts |
| `mail_list_mailboxes` | `account`? | Mailboxes with unread/total counts and attributes |
| `mail_list_messages` | `account`?, `mailbox`?, `limit`?, `unseenOnly`? | Message summaries, newest first; listing only, no text search |
| `mail_read_message` | `id`, `includeHtml`? | Full message; fetches the body if uncached |
| `mail_search_messages` | `query`?, `from`?, `subject`?, `body`?, `since`?, `until`?, `account`?, `limit`? | Search cached mail across mailboxes; same matching as the web UI search bar |
| `mail_sync_mailbox` | `account`?, `mailbox`? | Fetch new mail over IMAP |
| `mail_set_message_flags` | `id`, `seen`?, `flagged`? | Change read/starred state on server and locally |
| `mail_delete_message` | `id`, `permanent`? | Move to Trash on the server (permanent when already in Trash or `permanent=true`) |
| `mail_move_message` | `id`, `mailbox` | Move a message to another mailbox of the same account (archive, restore, file into a folder) |
| `mail_send_email` | `account`?, `to`, `cc`?, `bcc`?, `subject`, `text`, `html`?, `inReplyTo`?, `attachments`? | Send over SMTP and archive to Sent |

Parameter notes:

- `account` accepts an account **ID, email address or name**. It may be omitted
  when exactly one account is configured.
- `mailbox` accepts a **path or display name** and defaults to `INBOX`.
- `mail_list_messages` defaults to 20 results, maximum 100; `mail_search_messages` the
  same for hits.
- Text search goes through `mail_search_messages` only — the same matching the web
  UI's search bar performs. `mail_list_messages` takes no text filter; it lists one
  mailbox newest-first.
- `mail_search_messages` requires at least one of `query`, `from`, `subject`,
  `since` or `until`, and searches all accounts unless `account` is given.
  `since`/`until` accept `YYYY-MM-DD` (local time, `until` inclusive through
  end of day) or RFC3339 timestamps.
- `mail_read_message` returns text truncated to 64 KiB and, with `includeHtml`,
  HTML up to 256 KiB. It does **not** mark the message as read. When the
  message has attachments, an `attachments` array of `{id, filename,
  contentType, size}` metadata is included — bytes download through the REST
  endpoint `GET /api/attachments/{id}`. Stored attachments are capped at 25 MB
  each; larger files are skipped and do not appear in the array.
- `mail_send_email` accepts an `attachments` array of `{filename, contentType?,
  content}` objects, where `content` is standard base64. It requires explicit
  user intent. It is annotated as non-idempotent
  and OpenWorld, so MCP clients that surface confirmations will ask first.
- `mail_delete_message` removes the message on the IMAP server and locally. The
  default moves it to the account's Trash mailbox; a message already in Trash,
  or `permanent=true`, is deleted outright. Accounts without a Trash mailbox
  reject the default with an error, so retry with `permanent=true` once the
  user confirms. Locked accounts cannot delete mail. The tool is annotated as
  destructive, so MCP clients that surface confirmations will ask first.
- `mail_move_message` resolves `mailbox` on the message's own account — an exact
  path first, then a unique display name; the error lists the available paths.
  Archiving means moving to the mailbox with the `\Archive` attribute, and
  restoring from Trash means moving back to the inbox. Locked accounts may
  still move mail (locks only forbid deletion). The tool is annotated as
  OpenWorld, so MCP clients that surface confirmations may ask first.

## Output shapes

MCP outputs are JSON-friendly variants of the REST objects. Dates are ISO-8601
UTC strings (e.g. `2026-12-01T08:30:00Z`) rather than Unix seconds. Examples:

```json
// mail_list_messages
{
  "account": "someone@qq.com",
  "mailbox": "INBOX",
  "messages": [
    {
      "id": 42,
      "accountId": 1,
      "subject": "Invoice for November",
      "from": [{"name": "Billing", "address": "billing@example.com"}],
      "date": "2026-11-30T10:00:00Z",
      "snippet": "Your invoice is attached…",
      "seen": false,
      "flagged": false,
      "hasAttachments": true
    }
  ]
}
```

```json
// mail_sync_mailbox
{"mailbox": "INBOX", "mailboxes": 6, "newMessages": 2, "total": 128, "unread": 3}
```

```json
// mail_send_email
{"ok": true, "messageId": "b2f4…@qq.com", "appended": true}
```

```json
// mail_move_message
{"ok": true, "mailbox": "Archive"}
```

## Recommended flow

The server's built-in instructions suggest this pattern to agents:

1. `mail_list_accounts` → `mail_list_mailboxes` to learn what exists.
2. If a mailbox looks empty or stale, `mail_sync_mailbox`.
3. `mail_list_messages` / `mail_search_messages` to find mail, `mail_read_message` for the
   body.
4. Use `mail_set_message_flags` only when the user wants read/starred state changed.
5. Use `mail_move_message` to archive or file a message, or to restore it from Trash.
6. Use `mail_delete_message` only when the user clearly asked to delete a message;
   keep the default Trash behaviour unless they asked for permanent deletion.
7. Call `mail_send_email` only with clear user intent, after confirming recipients
   and content.

## Example prompts

Tool names carry the server name, so mention the server in the prompt and the
client picks the pigeon tools instead of another MCP server's. Use whatever name
you registered — `pigeon-mail` in the setup examples above:

- "Use pigeon-mail to check today's mail."
- "Search pigeon-mail for messages with 'alert' in the subject, last 7 days only."

The prompts below are meant to be pasted as-is. Each drives a chain of tools;
the note says which, so you can tell what the agent will do before sending.

**Summarise today and flag what matters**

> Summarise today's mail with pigeon-mail and tell me which messages look
> important or need a reply.

`mail_search_messages` with only `since` set to today returns everything that
arrived today across all accounts — no query text required. Asking what is
*important* is what makes the agent open bodies with `mail_read_message` instead
of stopping at the subject list.

**Triage the unread pile**

> Go through my unread mail in pigeon-mail and tell me which threads are still
> waiting on me.

`mail_list_accounts` shows where the unread counts are, then
`mail_list_messages` with `unseenOnly`. With more than one account configured
the agent has to pass `account` — otherwise the tool answers with the list of
accounts to pick from.

**Find one thing**

> In pigeon-mail, find the invoice from Acme last month and tell me the amount
> and the due date.

`mail_search_messages` with `from` plus a `since`/`until` window, then
`mail_read_message` on the hit. Add "search the body too" and the agent sets
`body=true`, which also matches cached snippets and bodies — slower on large
mailboxes.

**Sync first, then report**

> Sync INBOX with pigeon-mail, then tell me what is new since yesterday.

`mail_sync_mailbox` pulls from IMAP before the search runs, so the report covers
mail the cache has not seen. Worth saying explicitly: without it the agent
reports whatever was cached at the last sync.

**Read, then act**

> Search pigeon-mail for unread messages with "notice" in the subject, read
> them, then mark them all as read.

Reading never marks a message as read on its own, so the
`mail_set_message_flags` step is separate and deliberate.

**File what is done**

> With pigeon-mail, show me the read messages in INBOX older than 30 days, then
> archive them.

`mail_search_messages` finds the candidates and `mail_move_message` files each
one into the account's archive mailbox — `mail_list_mailboxes` exposes the
`attrs` that identify it. Moving mail changes the IMAP server, not just the
local cache, so asking to see the list first is reasonable.

**Draft a reply for review**

> Find the latest message from my landlord in pigeon-mail, draft a reply saying
> I will be there on Friday, and show it to me before sending.

`mail_send_email` delivers immediately over SMTP, so asking to see the draft
first keeps the send deliberate. Clients that surface confirmations will ask
before it goes out.

In Claude Code, `/mcp` shows the configured MCP servers with their status, tool
list and authentication. When you are not sure what a server can do, just ask:
"what tools does pigeon-mail have?"