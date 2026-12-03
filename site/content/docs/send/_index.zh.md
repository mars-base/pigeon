---
title: 发信
description: 通过 SMTP 发送邮件，并归档一份到已发送邮箱。
weight: 70
icon: fa-solid fa-paper-plane
menus:
  main:
    identifier: docs-send
    parent: docs
    weight: 70
    params:
      icon: fa-solid fa-paper-plane
---

`POST /api/accounts/{id}/send` 通过 SMTP 发送邮件，并把一份副本追加到账号的
已发送邮箱。

## 请求

```bash
curl -X POST http://127.0.0.1:8787/api/accounts/1/send \
  -H 'Content-Type: application/json' \
  -d '{
    "to": ["ops@example.com"],
    "cc": ["team@example.com"],
    "subject": "Hello from Pigeon",
    "text": "Hi! This was sent by the Pigeon API.",
    "html": "<p>Hi! This was sent by <b>Pigeon</b>.</p>",
    "attachments": [
      {
        "filename": "report.txt",
        "contentType": "text/plain",
        "content": "SGVsbG8gYXR0YWNobWVudA=="
      }
    ]
  }'
```

| 字段 | 说明 |
| --- | --- |
| `to`、`cc`、`bcc` | 纯邮箱地址字符串数组；三者合计至少一个收件人 |
| `subject` | 主题 |
| `text` | 纯文本正文 |
| `html` | 可选的 HTML 备选正文 |
| `inReplyTo` | 可选，被回复邮件的 `Message-ID` |
| `attachments` | 可选，附件数组，见下 |

收件人是字符串（`"ops@example.com"`），不是地址对象。请提供 `text` 或 `html`
（也可以都给）；Pigeon 始终发送纯文本部分，有 HTML 时作为 alternative 附上。

每个附件是一个对象：

| 字段 | 说明 |
| --- | --- |
| `filename` | 必填，附件文件名 |
| `contentType` | 可选，MIME 类型；省略时按文件扩展名推断 |
| `content` | 文件内容，标准 base64 编码 |

整个请求体上限 32 MB（附件 base64 后计入其中）。解码后的附件总量另有
**单封 25 MB** 的上限；两者任一超限都会在建立 SMTP 连接之前直接返回 `400`。
多数邮件服务商在投递时也会拒绝总大小超过约 25 MB 的邮件，此时返回 `502`。

## 响应

```json
{
  "messageId": "b2f4…@qq.com",
  "appended": true
}
```

| 字段 | 说明 |
| --- | --- |
| `messageId` | 生成的 `Message-ID` |
| `appended` | 是否已通过 IMAP 追加到已发送邮箱 |
| `warning` | 发送成功但归档失败时的警告 |

副本写入 `sentMailbox`；服务器存在 `\Sent` 邮箱时会自动更新为该邮箱。追加失败
不影响发送结果，此时返回 `warning` 而不是错误。

## 错误

| 状态码 | 含义 |
| --- | --- |
| `400` | 请求体无效：JSON 解析失败、附件缺少 `filename`、`content` 不是合法 base64，或解码后附件总量超过 25 MB |
| `404` | 账号不存在 |
| `502` | SMTP 投递失败，或地址/配置被拒绝 |

`502` 覆盖连接与认证失败，以及收件人地址非法——Pigeon 无法把邮件交给邮件
服务器。错误信息包含 SMTP 主机和具体原因。

## 说明

- 投递是同步的：请求在 SMTP 会话结束后返回（超时 30 秒）。
- SMTP 客户端强制 TLS：`tls` 模式使用隐式 TLS（SMTPS），`starttls` 升级明文
  连接，`none` 也会尝试 STARTTLS 但允许明文。
- SMTP 认证使用 `PLAIN`。用户名为空时跳过认证（适用于本机中继）。
- 已发送邮件不会直接写入本地缓存；要能通过 API 列出发件记录，请同步 Sent
  邮箱。