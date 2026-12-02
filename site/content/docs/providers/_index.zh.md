---
title: 支持的服务商
description: Pigeon 开箱即用识别的邮箱服务商。
weight: 25
icon: fa-solid fa-globe
menus:
  main:
    identifier: docs-providers
    parent: docs
    weight: 25
    params:
      icon: fa-solid fa-globe
---

Pigeon 支持任何标准 IMAP/SMTP 邮箱；以下服务商开箱即用（内置 Thunderbird
ISPDB 数据库 + MX 记录识别）：

| 服务商 | 示例域名 |
| --- | --- |
| Gmail | `gmail.com`、`googlemail.com` |
| Outlook.com / Microsoft 365 | `outlook.com`、`hotmail.com`、`live.com`、`msn.com` |
| Yahoo 邮箱 | `yahoo.com`、`ymail.com`、`rocketmail.com` |
| iCloud 邮箱 | `icloud.com`、`me.com`、`mac.com` |
| AOL 邮箱 | `aol.com` |
| GMX | `gmx.com`、`gmx.net` |
| mail.com | `mail.com` |
| Mail.ru | `mail.ru`、`inbox.ru`、`bk.ru`、`list.ru` |
| Yandex 邮箱 | `yandex.ru`、`yandex.com`、`ya.ru` |
| Zoho Mail | `zoho.com`、`zoho.eu`、`zoho.com.cn` |
| Fastmail | `fastmail.com` |
| Posteo | `posteo.de` |
| WEB.DE | `web.de` |
| Naver 邮箱 | `naver.com` |
| Seznam 邮箱 | `seznam.cz`、`email.cz` |
| QQ 邮箱 | `qq.com` |
| 网易邮箱 | `163.com`、`126.com`、`yeah.net` |

企业邮箱使用自有域名时按 MX 记录识别（Microsoft 365、网易企业邮箱、阿里企业邮箱、
Coremail、新浪企业邮箱、Zoho、Fastmail）。其他域名自动回退到
`imap.<域名>` / `smtp.<域名>`（993/465 端口），创建账号时也可以手动填写服务器
地址。识别原理见[账号与自动探测](../accounts/)。

## Gmail

Google 已不再允许用账号登录密码直连 IMAP/SMTP，需要改用**应用专用密码**
（App Password）：

1. 到 [myaccount.google.com/security](https://myaccount.google.com/security)
   开启**两步验证**——只有开启后才能创建应用专用密码。
2. 打开
   [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords)
   （或「安全 → 两步验证 → 应用专用密码」）。
3. 应用名填 `Pigeon` 后创建，Google 会显示一串 16 位密码（形如
   `abcd efgh ijkl mnop`）。
4. 在 Pigeon 中登录 Gmail：邮箱填 Gmail 地址，密码填这串 16 位应用专用密码
   （空格可省略）。

应用专用密码同时适用于 IMAP 和 SMTP，收信发信都一样。如果账号属于组织管理
（Google Workspace 工作或学校账号），可能需要管理员先允许应用专用密码；加入
高级保护计划的账号无法创建应用专用密码。OAuth 登录暂不支持。