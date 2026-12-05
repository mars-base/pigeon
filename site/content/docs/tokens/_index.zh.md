---
title: Token 与鉴权
description: 为远程客户端与 Agent 创建、查看和吊销 API Token。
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

API Token 用于鉴权不来自回环地址的客户端。Token 只在创建时显示**一次**，
数据库中只保存其 SHA-256 哈希。

## Token 对象

```json
{
  "id": "3f6a1c9e",
  "name": "agent",
  "createdAt": 1764550000,
  "lastUsedAt": 1764553600,
  "expiresAt": 0
}
```

| 字段 | 说明 |
| --- | --- |
| `id` | 用于吊销 Token 的不透明字符串 |
| `name` | 由 1–64 个字母、数字、`-` 或 `_` 组成的标签，如 `agent`、`ci` |
| `createdAt` | Unix 秒 |
| `lastUsedAt` | 最近一次成功鉴权的 Unix 秒；从未使用时为 `0` |
| `expiresAt` | 过期时间（Unix 秒），到期后 Token 失效；`0` 表示永久有效 |

Token 本身以 `pigeon_` 开头，只会在创建接口中返回。

## 创建 Token

```bash
pigeon token create --name agent              # 永久有效
pigeon token create --name agent --expire 30  # 30 天后过期
```

不传 `--expire 天数` 时 Token 永久有效；到期后与无效 Token 一样被拒绝（`401`）。

`pigeon serve` 首次启动时也会创建名为 `initial` 的初始 Token，并在日志中
打印一次。这仅在 `tokens` 表为空时发生——之后的启动不会重复生成；如果删除了
所有 Token，下次启动会重新生成一个新的 `initial` Token。

REST API 等价——`POST /api/tokens`：

```bash
curl -X POST http://127.0.0.1:8787/api/tokens \
  -H 'Content-Type: application/json' \
  -d '{"name": "agent", "expireDays": 30}'
```

```json
{
  "token": "pigeon_edf58beef210f1462bc3fcc35c8589acf4f7b555c4313017",
  "id": "3f6a1c9e",
  "name": "agent",
  "expiresAt": 1767145600
}
```

省略 `expireDays`（或传 `0`）即为永久有效的 Token。

请立即保存 `token`——之后无法再次获取。丢失后只能吊销并新建。

## 查看 Token 列表

```bash
pigeon token list
```

```
ID                NAME     CREATED           LAST USED  EXPIRES
e7f7e83b68bd02a6  initial  2026-12-01 18:16  2026-12-02 15:48  never
97934e60b55cb9bf  e2e      2026-12-01 18:21  2026-12-03 09:42  2026-12-31 18:21
```

列表中不会显示 Token 明文：数据库只保存其 SHA-256 哈希，创建后密钥无法
找回。用 `id` 列吊销 Token；如果密钥丢失，只能删除该 Token 后重新创建。

`GET /api/tokens` 返回同样的元数据（Token 对象数组，不含密钥）：

```bash
curl http://127.0.0.1:8787/api/tokens
```

## 吊销 Token

```bash
pigeon token delete 3f6a1c9e   # 按 id
pigeon token delete agent      # 按名称：吊销所有名为 "agent" 的 Token
```

参数先按 id 匹配；没有匹配的 id 时视为名称，吊销该名称下的全部 Token。

`DELETE /api/tokens/{id}` 返回 `204`。吊销立即生效，使用该 Token 的客户端
会开始收到 `401`。

```bash
curl -X DELETE http://127.0.0.1:8787/api/tokens/3f6a1c9e
```

## 使用 Token

每个请求都通过 Bearer 头携带：

```bash
curl -H "Authorization: Bearer pigeon_xxx" http://server:8787/api/accounts
```

MCP HTTP 端点使用同样的请求头：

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

## Web UI 登录

从非回环地址打开 Web UI 时会要求输入 Token，并一次性提交到
`POST /api/session`。浏览器随后保存一个 `HttpOnly`、`SameSite=Lax` 的
`pigeon_token` Cookie（HTTPS 下再加 `Secure`），页面脚本始终读不到 Token。
`DELETE /api/session` 会清除 Cookie（设置 → 安全中的**退出此浏览器登录**同样
可用）；吊销 Token 会立即登出所有已登录的浏览器。

## 鉴权规则

| 来源 | 要求 |
| --- | --- |
| 回环地址（`127.0.0.1`、`::1`） | 无需 Token |
| 其他任何地址 | 有效的 `Authorization: Bearer pigeon_…` 请求头，或已登录的网页会话 |
| `/api/health` | 永远公开 |

只要请求携带了凭据就会校验：回环地址的请求若携带过期或已吊销的 Bearer Token
或会话 Cookie，同样返回 `401`，过期 Token 不会因为来自回环而被放行。

回环豁免基于 **TCP 对端地址**，不读取 `X-Forwarded-For`。当 Pigeon 位于同机
反向代理之后时，代理发起的回环连接会被信任——请在代理层保护站点，或让 Pigeon
运行在远端地址不是回环的容器/网络命名空间中。详见[安全与部署](../security/)。