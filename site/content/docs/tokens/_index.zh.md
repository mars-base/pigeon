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
  "lastUsedAt": 1764553600
}
```

| 字段 | 说明 |
| --- | --- |
| `id` | 用于吊销 Token 的不透明字符串 |
| `name` | 自由标签，如 `agent`、`ci` |
| `createdAt` | Unix 秒 |
| `lastUsedAt` | 最近一次成功鉴权的 Unix 秒；从未使用时为 `0` |

Token 本身以 `pigeon_` 开头，只会在创建接口中返回。

## 创建 Token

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

请立即保存 `token`——之后无法再次获取。丢失后只能吊销并新建。

CLI 等价且适合初始化：

```bash
pigeon token create --name agent   # Token 输出到 stdout，id/name 到 stderr
```

`pigeon serve` 首次启动时也会自动创建初始 Token，并在日志中打印一次。

## 查看 Token 列表

`GET /api/tokens` 返回 Token 对象数组（不含密钥）：

```bash
curl http://127.0.0.1:8787/api/tokens
```

```bash
pigeon token list
```

## 吊销 Token

`DELETE /api/tokens/{id}` 返回 `204`。吊销立即生效，使用该 Token 的客户端
会开始收到 `401`。

```bash
curl -X DELETE http://127.0.0.1:8787/api/tokens/3f6a1c9e
```

```bash
pigeon token delete 3f6a1c9e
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

## 鉴权规则

| 来源 | 要求 |
| --- | --- |
| 回环地址（`127.0.0.1`、`::1`） | 无需 Token |
| 其他任何地址 | 有效的 `Authorization: Bearer pigeon_…` 请求头 |
| `/api/health` | 永远公开 |

回环豁免基于 **TCP 对端地址**，不读取 `X-Forwarded-For`。当 Pigeon 位于同机
反向代理之后时，代理发起的回环连接会被信任——请在代理层保护站点，或让 Pigeon
运行在远端地址不是回环的容器/网络命名空间中。详见[安全与部署](../security/)。