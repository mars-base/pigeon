---
title: Tokens & Auth
description: Create, list and revoke API tokens for remote clients and agents.
weight: 15
icon: fa-solid fa-key
menus:
  main:
    identifier: docs-tokens
    parent: docs
    weight: 15
    params:
      icon: fa-solid fa-key
---

API tokens authenticate clients that do not connect from the loopback address.
They are shown **once** at creation; only a SHA-256 hash is stored.

## The token object

```json
{
  "id": "3f6a1c9e",
  "name": "agent",
  "createdAt": 1764550000,
  "lastUsedAt": 1764553600
}
```

| Field | Description |
| --- | --- |
| `id` | Opaque string used to revoke the token |
| `name` | Free-form label such as `agent` or `ci` |
| `createdAt` | Unix seconds |
| `lastUsedAt` | Unix seconds of the last successful authentication, `0` if never used |

Tokens themselves always start with `pigeon_` and are only returned by the
creation call.

## Create a token

`POST /api/tokens`

```bash
curl -X POST http://127.0.0.1:8787/api/tokens \
  -H 'Content-Type: application/json' \
  -d '{"name": "agent"}'
```

```json
{
  "token": "pigeon_edf58beef210f1462bc3fcc35c8589acf4f7b555c4313017",
  "id": "3f6a1c9e",
  "name": "agent"
}
```

Store the `token` value now — it cannot be retrieved again. If it is lost,
revoke the token and create a new one.

The CLI is equivalent and is handy when bootstrapping:

```bash
pigeon token create --name agent   # token to stdout, id/name to stderr
```

`pigeon serve` also creates an initial token on first start and prints it in
the log exactly once.

## List tokens

`GET /api/tokens` returns an array of token objects (never the secrets):

```bash
curl http://127.0.0.1:8787/api/tokens
```

```bash
pigeon token list
```

## Revoke a token

`DELETE /api/tokens/{id}` returns `204`. Revocation is immediate; clients
using that token start receiving `401`.

```bash
curl -X DELETE http://127.0.0.1:8787/api/tokens/3f6a1c9e
```

```bash
pigeon token delete 3f6a1c9e
```

## Using a token

Send it as a bearer token on every request:

```bash
curl -H "Authorization: Bearer pigeon_xxx" http://server:8787/api/accounts
```

The MCP HTTP endpoint uses the same header:

```json
{
  "mcpServers": {
    "pigeon": {
      "type": "http",
      "url": "http://server:8787/mcp",
      "headers": { "Authorization": "Bearer pigeon_xxx" }
    }
  }
}
```

## Authentication rules

| Source | Requirement |
| --- | --- |
| Loopback (`127.0.0.1`, `::1`) | No token needed |
| Any other address | Valid `Authorization: Bearer pigeon_…` header |
| `/api/health` | Always public |

The loopback exemption is based on the **TCP remote address**, not on
`X-Forwarded-For`. When Pigeon runs behind a reverse proxy on the same host,
the proxy's loopback connection is trusted — protect the site at the proxy
layer or run Pigeon in a network namespace/container where remote addresses
are not loopback. See [Security & Deployment](../security/).