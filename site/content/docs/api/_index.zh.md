---
title: REST API 基础
description: 服务地址、鉴权、错误格式与接口总览。
weight: 20
icon: fa-solid fa-code
menus:
  main:
    identifier: docs-api
    parent: docs
    weight: 20
    params:
      icon: fa-solid fa-code
---

Web UI 和 CLI 能做的事情，都可以通过 JSON HTTP 接口完成。API 面向脚本、
命令行用户和 AI Agent 设计。

## 服务地址

`pigeon serve` 默认监听 `http://127.0.0.1:8787`，可用 `--addr` 或环境变量
`PIGEON_ADDR` 修改：

```bash
PIGEON_ADDR=127.0.0.1:8788 pigeon serve
```

要让其他机器调用 API，请绑定它们可达的地址：

```bash
pigeon serve --addr 0.0.0.0:8787
```

此后远程请求必须携带 Bearer Token，见下方“鉴权”；部署方式的取舍见
[安全与部署](../security/)。

| 路径 | 用途 |
| --- | --- |
| `/api/*` | REST API（本文档） |
| `/mcp` | Streamable HTTP 方式的 MCP 端点 |
| `/` | 内嵌 Web UI（邮箱登录与邮件阅读） |

## 通用约定

- 请求与响应均为 UTF-8 JSON；请求请带 `Content-Type: application/json`。
- 时间戳为 Unix 秒（整数），不是字符串。
- 地址是对象：`{"name": "Ada", "address": "ada@example.com"}`。
- 资源 ID 为整数；Token ID 是字符串。
- 列表接口返回数组，不会返回 `null`。

## 鉴权

来自回环地址（`127.0.0.1`、`::1`）的请求默认免鉴权，便于本机开发，也方便与
Pigeon 同机运行的 Agent。其他来源的请求必须携带 Bearer Token：

```bash
curl -H "Authorization: Bearer pigeon_xxx" http://server:8787/api/accounts
```

创建 Token 可以用 CLI 或接口：

```bash
pigeon token create --name agent   # Token 只输出一次
```

Token 接口见 [Token 与鉴权](../tokens/)；反向代理场景的注意事项见
[安全与部署](../security/)。

## 错误

错误响应格式统一：

```json
{"error": "invalid email address \"nope\""}
```

| 状态码 | 含义 |
| --- | --- |
| `400` | JSON 非法、参数缺失或无效 |
| `401` | 未携带或 Token 无效（非回环请求） |
| `403` | 跨源 Cookie 请求，或从其他主机发起仅限回环的修改（账号锁定、代理设置、代理测试） |
| `404` | 账号、邮箱、邮件或 Token 不存在 |
| `405` | HTTP 方法不匹配 |
| `409` | 冲突（如删除时账号没有回收站邮箱、UIDVALIDITY 已变化） |
| `423` | 账号已锁定 |
| `500` | 内部错误（数据库、加密） |
| `502` | 上游 IMAP/SMTP 失败（连接、登录、网络） |

`502` 表示 Pigeon 无法连接或登录邮件服务器；网络恢复后重试通常即可成功。

## CORS

服务器对 `OPTIONS` 预检请求返回 `204`，允许任意来源、`Authorization` 与
`Content-Type` 请求头，以及 `GET`、`POST`、`PUT`、`PATCH`、`DELETE` 方法。非回环
请求仍然强制鉴权。

## 接口总览

| 业务 | 接口 | 文档 |
| --- | --- | --- |
| 健康与元信息 | `GET /api/health`、`GET /api/meta` | 本页 |
| 账号 | `GET/POST /api/accounts`、`PUT/PATCH/DELETE /api/accounts/{id}` | [账号与自动探测](../accounts/) |
| 服务商探测 | `GET /api/detect?email=` | [账号与自动探测](../accounts/) |
| 邮箱与同步 | `GET /api/accounts/{id}/mailboxes`、`POST /api/accounts/{id}/sync`、`POST /api/mailboxes/{id}/fetch-older` | [邮箱与同步](../mailboxes/) |
| 邮件 | `GET /api/mailboxes/{id}/messages`、`GET /api/mailboxes/{id}/threads`、`GET /api/messages/{id}`、`GET /api/messages/{id}/raw`、`POST /api/messages/{id}/flags`、`POST /api/messages/{id}/move`、`DELETE /api/messages/{id}`、`GET /api/attachments/{id}` | [邮件与标记](../messages/) |
| 搜索 | `GET /api/search?q=`（另支持 `from`、`subject`、`since`、`until`、`body`、`account`、`limit`、`offset`） | [搜索](../search/) |
| 发信 | `POST /api/accounts/{id}/send`、`POST /api/accounts/{id}/draft`、`GET /api/contacts?q=` | [发信](../send/) |
| Token | `GET/POST /api/tokens`、`DELETE /api/tokens/{id}` | [Token 与鉴权](../tokens/) |
| 设置 | `GET/PUT /api/settings` | [客户端设置](../settings/) |
| 代理 | `POST /api/proxy/test` | [客户端设置](../settings/#测试代理) |

## 健康与元信息

`GET /api/health` 公开可用，用于存活检查：

```bash
curl http://127.0.0.1:8787/api/health
```

`GET /api/meta` 需要鉴权，返回客户端看到的来源信息：

```bash
curl http://127.0.0.1:8787/api/meta
```

`loopback` 为 `false` 表示请求来自网络；Web 客户端可据此决定是否显示 Token
登录界面。