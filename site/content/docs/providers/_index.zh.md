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
| Outlook.com / Microsoft 365 | `outlook.com`、`hotmail.com`、`live.com`、`msn.com`（消费级账号无法登录，见下文） |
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

## 网易邮箱（163.com、126.com、yeah.net）

网易邮箱不接受账号登录密码，需要使用**授权码**（网易称「专用密码」）：

1. 登录网易邮箱网页版（[mail.163.com](https://mail.163.com/)、
   [mail.126.com](https://mail.126.com/) 或自己域名对应的站点）。
2. 点击「设置 → IMAP/SMTP」，启用 IMAP/SMTP 服务；网易可能会先要求用邮箱
   大师 App 完成验证。
3. 按提示生成授权码，复制保存。
4. 在 Pigeon 中添加账号时，把授权码粘贴到密码框；收信和发信都使用这一串。

之后如果在网页版重新生成或删除了授权码，需要到 Pigeon 里同步更新账号密码。

## Outlook.com（outlook.com、hotmail.com、live.com、msn.com）

Pigeon **无法**登录 Outlook.com。微软已关闭 Outlook.com 账号在 IMAP、POP 和 SMTP
上的密码登录，只接受 OAuth2，而 Pigeon 目前还不支持。所有 Outlook.com 邮箱都是
如此，包括 `hotmail.com`、`live.com` 和 `msn.com`。

没有可以修改的设置，也没有能填进去让登录成功的密码：

- **账号密码**会在登录这一步被拒绝，返回 `Basic authentication is disabled`。
- **应用密码**同样被拒绝。应用密码本身也是基本认证的一种，已被微软一并禁用。

暂时请在 Pigeon 里使用其他邮箱。服务器地址仍会自动识别（IMAP
`outlook.office365.com:993` SSL/TLS，SMTP `smtp-mail.outlook.com:587` STARTTLS），
以备将来支持 OAuth2 后直接可用。

使用自有域名的企业版 Microsoft 365 账号情况不同：由管理员管理，可能仍然允许密码
登录。请直接联系管理员，背景见
[Exchange Online 基本认证弃用说明](https://learn.microsoft.com/en-us/exchange/clients-and-mobile-in-exchange-online/deprecation-of-basic-authentication-exchange-online)。
消费级账号的官方说明见
[POP、IMAP、SMTP settings for Outlook.com](https://support.microsoft.com/en-us/outlook/pop-imap-and-smtp-settings-for-outlook-com)。

## 其他邮箱

各服务商政策不同，这里没有逐一实测，但处理方式大多相同：**如果登录时报认证
失败，先到服务商账号安全设置里找「应用专用密码 / 授权码 / 第三方登录」之类的
选项**，用它代替登录密码。企业域名由管理员统一管理时，可能还需要管理员在服务端
开启 IMAP（或允许客户端专用密码），不清楚的话直接联系管理员。