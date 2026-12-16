---
title: 安全与部署
description: Pigeon 如何保护凭据与 Token，以及如何远程运行。
weight: 110
icon: fa-solid fa-shield-halved
menus:
  main:
    identifier: docs-security
    parent: docs
    weight: 110
    params:
      icon: fa-solid fa-shield-halved
---

Pigeon 是本地优先的：邮件直接来自你的 IMAP 服务器，存入本地 SQLite，由同一个
进程对外提供服务。没有云端中间人，也没有遥测。

## 凭据落盘

- 账号密码使用 **AES-256-GCM** 加密。
- 256 位密钥保存在数据目录的 `secret.key`，首次启动时以 `0600` 权限创建。
- 接口从不返回密码，只包含非敏感账号字段。
- **请把 `secret.key` 与数据库一起备份。** 丢失密钥后已存密码无法解密，只能
  重新添加账号并输入密码。

可选的出站代理密码（见[客户端设置 → 出站代理](../settings/#出站代理)）使用
同样的 AES-256-GCM 与同一把 `secret.key` 加密，但存放在单独的
`settings_secret` 表中，因此不会进入明文设置表。`GET /api/settings` 只返回
`proxyPasswordSet`，代理相关错误也只点明协议与 `host:port`，绝不包含用户名
或密码。

SQLite 中的邮件正文、主题与地址**未加密**——如有需要，请为主机启用磁盘加密。
所有敏感材料都在数据目录中，建议对目录设置 `chmod 700`。

## API Token

- Token 形如 `pigeon_<随机串>`，只在创建时返回**一次**。
- 数据库只保存 **SHA-256 哈希**；即使数据库泄露也无法直接得到可用 Token。
- `lastUsedAt` 记录最近一次成功鉴权的时间。
- 吊销（`DELETE /api/tokens/{id}` 或 `pigeon token delete`）立即生效。
- `pigeon serve` 首次启动打印的初始 Token 只出现在日志中一次——请把日志文件
  视为敏感信息。

## 鉴权模型

| 请求来源 | 访问权限 |
| --- | --- |
| 回环（`127.0.0.1`、`::1`） | 免凭据 |
| 其他任何地址 | 需要 `Authorization: Bearer pigeon_…` 或已登录的网页会话 |
| `GET /api/health` | 公开 |

有四类操作无论是否携带凭据都只允许回环，因为它们决定了邮件凭据发往哪里、
会动用代理凭据，或决定了什么可以被删除：

| 操作 | 非回环结果 |
| --- | --- |
| `PUT /api/settings` 携带任意 `proxy*` 字段 | `403 Forbidden` |
| `PATCH /api/accounts/{id}` 携带 `locked` | `403 Forbidden` |
| `PATCH /api/accounts/{id}` 携带 `useProxy` | `403 Forbidden` |
| `POST /api/proxy/test` | `403 Forbidden` |

回环判断基于 TCP **对端地址**，由此带来：

- 回环请求只要携带凭据仍会校验：过期或已吊销的 Bearer Token / 会话 Cookie
  即使来自 `127.0.0.1` 也返回 `401`；只有不带任何凭据的请求才享受豁免。
- **同机反向代理**：从 `127.0.0.1` 连入的代理会被信任，等于代理后面的 API
  没有鉴权。请在代理层做认证，或让 Pigeon 运行在客户端不是回环的环境（例如
  桥接网络的容器）中。
- **Docker `-p 8787:8787`**：连接来自网桥网关而非回环，因此必须携带 Token。
  这是推荐的远程方式。
- **SSH 隧道 / VPN**：访问 `127.0.0.1` 的流量仍是回环，跳过 Token；访问控制
  由隧道本身提供。

CORS 按设计允许任意来源（API 面向本地工具与 Agent）。非回环请求仍然强制鉴权；
不要把服务在没有 TLS 和 Token 的情况下暴露到公网。

## Web UI 登录

在网页界面登录会把 API Token 换成浏览器会话 Cookie：

- `POST /api/session` 提交 `{"token": "pigeon_…"}` 后，服务端下发
  `pigeon_token` Cookie，属性为 `HttpOnly`（页面脚本读不到）与
  `SameSite=Lax`。
- 请求经 HTTPS（直接 TLS 或反向代理的 `X-Forwarded-Proto: https`）到达时会
  自动加上 `Secure`。明文 HTTP 的局域网访问依然可用，但 Token 在传输中不加密。
- Cookie 中保存的就是 Token 本身，每个请求都会查库校验，因此吊销 Token 会
  立刻登出所有浏览器。
- 设置 → 安全 中有**退出此浏览器登录**按钮，调用 `DELETE /api/session`
  清除 Cookie。
- 使用 Cookie 鉴权的写请求要求 `Origin` 头与请求 Host 一致，用于防 CSRF。
  若反向代理改写了 `Host` 头，请保留原始 Host 以保证两者匹配。

## 传输安全

- IMAP：隐式 TLS、STARTTLS 或明文；TLS 模式最低 TLS 1.2。
- SMTP：默认强制 TLS；`tls` 为隐式 TLS（SMTPS），`starttls` 升级连接，
  `none` 也会尝试 STARTTLS 但允许明文。
- 正文拉取使用 `BODY.PEEK`，阅读与同步都不会改变服务器上的已读状态。

## 远程运行

默认 Pigeon 只监听 `127.0.0.1:8787`，只有本机可以访问。要让其他机器调用 REST
API（以及 `/mcp` 端点），可用 `--addr` 或 `PIGEON_ADDR` 绑定可达的地址：

```bash
pigeon serve --addr 0.0.0.0:8787
# 或
PIGEON_ADDR=0.0.0.0:8787 pigeon serve
```

`--addr` 优先于 `PIGEON_ADDR`。服务对其他主机可达后，来自它们的每个请求都
必须携带 Bearer Token：

```bash
# 在服务器上
pigeon token create --name remote

# 在其他机器上
curl -H "Authorization: Bearer pigeon_…" http://<server-ip>:8787/api/accounts
curl -H "Authorization: Bearer pigeon_…" \
  'http://<server-ip>:8787/api/mailboxes/1/messages?limit=10'
```

这是明文 HTTP，Token 会以未加密的形式在网络上传输。请只在可信网络内使用，或在
暴露到更大范围之前加一层终止 TLS 的反向代理。

按保守程度从高到低：

1. **SSH 隧道** — Pigeon 只监听 `127.0.0.1`，通过 SSH 转发端口，完全不暴露
   公网。
2. **私有网络 / VPN** — 绑定可信网卡并携带 Token。
3. **容器端口映射** — Dockerfile 以非 root 用户运行；非回环请求需要 Token。
4. **带 TLS 的反向代理** — 在代理层终止 TLS 并同时做认证，因为 Pigeon 会
   信任代理的回环连接。

## 尚未加密或沙箱的部分

- Web UI 中的 HTML 邮件在沙箱 iframe 中渲染（禁用脚本、无同源权限），远程
  图片默认拦截，需对该邮件点击“显示图片”后才加载。
- Web UI 访问远程服务器时会把 API Token 保存在 `HttpOnly` 会话 Cookie 中，
  页面脚本读不到；但能使用该浏览器配置的人仍可沿用登录状态，直到 Cookie
  过期或 Token 被吊销。建议使用专用 Token 并及时吊销。
- 没有内置限流；面向公网部署时请依赖代理或网络边界。