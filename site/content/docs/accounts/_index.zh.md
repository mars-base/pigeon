---
title: 账号与自动探测
description: 创建、查看、修改和删除邮箱账号，以及自动探测服务商配置。
weight: 30
icon: fa-solid fa-at
menus:
  main:
    identifier: docs-accounts
    parent: docs
    weight: 30
    params:
      icon: fa-solid fa-at
---

账号保存 IMAP/SMTP 配置与加密后的密码。任何标准 IMAP/SMTP 服务商都可以接入。

## 账号对象

```json
{
  "id": 1,
  "name": "Personal",
  "email": "someone@qq.com",
  "username": "someone@qq.com",
  "imapHost": "imap.qq.com",
  "imapPort": 993,
  "imapSecurity": "tls",
  "smtpHost": "smtp.qq.com",
  "smtpPort": 465,
  "smtpSecurity": "tls",
  "sentMailbox": "Sent",
  "signature": "",
  "createdAt": 1764550000,
  "unread": 3,
  "locked": false,
  "useProxy": false
}
```

| 字段 | 说明 |
| --- | --- |
| `id` | 账号 ID，其他接口用它引用账号 |
| `name` | 显示名称（默认为邮箱 @ 前的部分） |
| `email` | 邮箱地址 |
| `username` | IMAP/SMTP 登录名（默认等于邮箱地址） |
| `imapHost`、`imapPort`、`imapSecurity` | 收件服务器；security 取 `tls`、`starttls`、`none` |
| `smtpHost`、`smtpPort`、`smtpSecurity` | 发件服务器；security 取值相同 |
| `sentMailbox` | 发信后存档的邮箱（默认 `Sent`） |
| `signature` | 纯文本签名；Web UI 会把它加到新邮件和回复中。默认为空。 |
| `createdAt` | Unix 秒 |
| `unread` | 已缓存邮箱的未读总数 |
| `locked` | 锁定标记，默认 `false`。锁定的账号无法删除（`DELETE` 返回 `409`），删除邮件返回 `423`，需先解锁；用 `pigeon account lock` / `unlock` 切换，或在 Web UI「设置 → 锁定」页切换（仅限本机回环访问）。 |
| `useProxy` | 该账号的 IMAP 与 SMTP 流量是否走[出站代理](../settings/#按账号启用代理)，默认 `false`。新添加的账号始终直连。在 Web UI「设置 → 网络」页切换（仅限本机回环访问）。 |

任何接口都不会返回密码。密码使用 AES-256-GCM 加密落盘，见[安全](../security/)。

## 查看账号列表

```bash
curl http://127.0.0.1:8787/api/accounts
```

返回账号对象数组，其中 `unread` 为聚合未读数。

## 创建账号

`POST /api/accounts`

```bash
curl -X POST http://127.0.0.1:8787/api/accounts \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "someone@qq.com",
    "password": "授权码",
    "name": "Personal",
    "imapHost": "imap.qq.com", "imapPort": 993, "imapSecurity": "tls",
    "smtpHost": "smtp.qq.com", "smtpPort": 465, "smtpSecurity": "tls"
  }'
```

必填字段为 `email`、`password`、`imapHost` 和 `smtpHost`，其余自动补默认值：

- `name` 默认为邮箱 @ 前的部分，`username` 默认等于 `email`
- `imapPort`/`smtpPort` 默认 `993`/`465`
- `imapSecurity`/`smtpSecurity` 默认 `tls`
- `sentMailbox` 默认 `Sent`（同步时发现带 `\Sent` 标记的邮箱会自动更新）

创建成功返回 `201` 和存储后的账号（不含密码）。校验会拒绝：非法邮箱地址、
缺少主机、端口超出 1–65535、security 不是 `tls`/`starttls`/`none`。

创建账号不会连接邮件服务器。要验证凭据并拉取邮箱列表，请调用[同步](../mailboxes/)。

## 修改账号

`PUT /api/accounts/{id}` 用与创建相同的请求体替换账号配置。省略 `password`
则保留原密码：

```bash
curl -X PUT http://127.0.0.1:8787/api/accounts/1 \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "someone@qq.com",
    "name": "Work",
    "imapHost": "imap.qq.com", "imapPort": 993, "imapSecurity": "tls",
    "smtpHost": "smtp.qq.com", "smtpPort": 465, "smtpSecurity": "tls"
  }'
```

返回保存后的账号。传入非空 `password` 会重新加密并替换密码。

## 修改显示名、密码、签名、锁定状态或代理开关

`PATCH /api/accounts/{id}` 更新显示名 `name`、存储的密码 `password`、
签名 `signature`、锁定标记 `locked` 和/或代理开关 `useProxy`，其余配置保持不变：

```bash
curl -X PATCH http://127.0.0.1:8787/api/accounts/1 \
  -H 'Content-Type: application/json' \
  -d '{"name": "Work"}'

curl -X PATCH http://127.0.0.1:8787/api/accounts/1 \
  -H 'Content-Type: application/json' \
  -d '{"password": "新的授权码"}'

curl -X PATCH http://127.0.0.1:8787/api/accounts/1 \
  -H 'Content-Type: application/json' \
  -d '{"signature": "此致\n敬礼"}'

curl -X PATCH http://127.0.0.1:8787/api/accounts/1 \
  -H 'Content-Type: application/json' \
  -d '{"locked": true}'

curl -X PATCH http://127.0.0.1:8787/api/accounts/1 \
  -H 'Content-Type: application/json' \
  -d '{"useProxy": true}'
```

`name`、`password`、`signature`、`locked`、`useProxy` 至少传入一个；显示名与
密码都会去除首尾空白且不能为空，签名按原样保存（包括换行），可传 `""` 清空。
未知账号返回 `404`。修改 `locked` 或 `useProxy` 仅接受来自回环地址
（`127.0.0.1` / `::1`）的请求，其他来源返回 `403`——远程 API token 既无法解锁
账号，也无法把该账号的凭据改道到自己指定的代理。Web 界面可在「设置 → 账号」页
修改显示名和签名，在「设置 → 安全」页更新授权码，在「设置 → 锁定」页切换锁定，
在「设置 → 网络」页切换代理开关（后两者仅本机打开页面时显示）；保存密码后会立即
同步一次以验证新凭据。

## 删除账号

`DELETE /api/accounts/{id}` 返回 `204`。该账号的邮箱与缓存邮件会一并删除，
服务器上的邮件不受影响。锁定的账号会返回 `409`，需先用 `pigeon account unlock`
解除锁定。

## 探测服务商配置

`GET /api/detect?email={address}` 可在创建账号前获取 IMAP/SMTP 配置：

```bash
curl 'http://127.0.0.1:8787/api/detect?email=someone@gmail.com'
```

```json
{
  "provider": "Google Mail",
  "imap": {"host": "imap.gmail.com", "port": 993, "security": "tls", "username": "someone@gmail.com"},
  "smtp": {"host": "smtp.gmail.com", "port": 465, "security": "tls", "username": "someone@gmail.com"},
  "helpUrl": "https://support.google.com/mail/answer/7126229",
  "source": "domain"
}
```

| 字段 | 说明 |
| --- | --- |
| `provider` | 数据库中的服务商名称，或邮箱域名 |
| `imap`、`smtp` | 主机、端口、加密方式与登录名 |
| `helpUrl` | 服务商帮助页（若已知） |
| `enableUrl` | IMAP 开启说明页（若已知） |
| `source` | 结果来源：`domain`、`mx` 或 `guess` |

探测分三级：

1. **Thunderbird ISPDB** — 邮箱域名对应的服务商条目
2. **MX 记录** — 把已知邮件交换记录映射到服务商条目
3. **猜测** — 使用 `imap.<domain>` / `smtp.<domain>`，端口 993/465，TLS

MX 步骤会做 DNS 查询，未知域名可能稍慢。地址非法返回 `400`。

Gmail 需要开启两步验证并使用应用专用密码。QQ 邮箱、163 等服务商需要先在网页端
设置中开启 IMAP，并使用授权码代替登录密码。