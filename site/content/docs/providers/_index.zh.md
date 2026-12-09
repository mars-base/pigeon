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

Outlook.com **默认关闭 IMAP**，密码再对也连不上，必须先手动开启；并且它要求
使用应用密码或 OAuth2——Pigeon 走的是应用密码这条路。

1. 登录 [Outlook 网页版](https://outlook.live.com/mail/)。
2. 进入「设置 → 邮件 → 转发和 IMAP」。
3. 在「POP 和 IMAP」下把「允许设备和应用使用 IMAP」开关打开，点击「保存」。
4. 在 Pigeon 中用**微软账号的登录密码**登录即可。

到这里就够了——除非账号已开启两步验证。此时微软会拒绝普通密码，必须改用
**应用密码**：

1. 打开
   [account.live.com/proofs/AppPassword](https://account.live.com/proofs/AppPassword)。
2. 在「Two-step verification」下点「Turn on」并完成验证。**App passwords
   区域在开启两步验证之前不会出现**——没开启时页面上根本没有可创建的东西。
3. 该区域出现后，点「Create a new app password」，复制生成的密码。
4. 把它粘贴到 Pigeon 的密码框。

微软建议开启两步验证前先绑好**三个**安全信息：丢失验证方式可能意味着要等
30 天才能找回账号，甚至永久失去访问权限。另外，**不要**为需要 IMAP 收信的
邮箱开启「Passwordless account」——它会移除 IMAP 所依赖的密码。

微软官方说明见
[POP、IMAP、SMTP settings for Outlook.com](https://support.microsoft.com/en-us/outlook/pop-imap-and-smtp-settings-for-outlook-com)
和
[How to get and use app passwords](https://support.microsoft.com/en-us/accounts-billing/manage/how-to-get-and-use-app-passwords)。
服务器地址会自动识别：IMAP `outlook.office365.com:993`（SSL/TLS）、SMTP
`smtp-mail.outlook.com:587`（STARTTLS）。

开启 IMAP 后仍然登录失败的话，打开
[account.live.com/activity](https://account.live.com/activity)，展开与报错时间
对应的那条会话，点「这是我本人」（This was me）——微软会把未确认的 IMAP 登录
拦在这里。

使用自有域名的企业版 Microsoft 365 账号情况不同：IMAP 开关由管理员控制，
而且整个租户可能已经禁用基本认证。遇到这种情况请直接联系管理员，背景见
[Exchange Online 基本认证弃用说明](https://learn.microsoft.com/en-us/exchange/clients-and-mobile-in-exchange-online/deprecation-of-basic-authentication-exchange-online)。

## 其他邮箱

各服务商政策不同，这里没有逐一实测，但处理方式大多相同：**如果登录时报认证
失败，先到服务商账号安全设置里找「应用专用密码 / 授权码 / 第三方登录」之类的
选项**，用它代替登录密码。企业域名由管理员统一管理时，可能还需要管理员在服务端
开启 IMAP（或允许客户端专用密码），不清楚的话直接联系管理员。