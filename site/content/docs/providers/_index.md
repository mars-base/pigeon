---
title: Supported Providers
description: Mail providers Pigeon recognises out of the box.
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

Pigeon works with any standard IMAP/SMTP provider. These are recognised out of
the box via the bundled Thunderbird ISPDB database and MX lookup:

| Provider | Example domains |
| --- | --- |
| Gmail | `gmail.com`, `googlemail.com` |
| Outlook.com / Microsoft 365 | `outlook.com`, `hotmail.com`, `live.com`, `msn.com` (consumer accounts cannot sign in — see below) |
| Yahoo Mail | `yahoo.com`, `ymail.com`, `rocketmail.com` |
| iCloud Mail | `icloud.com`, `me.com`, `mac.com` |
| AOL Mail | `aol.com` |
| GMX | `gmx.com`, `gmx.net` |
| mail.com | `mail.com` |
| Mail.ru | `mail.ru`, `inbox.ru`, `bk.ru`, `list.ru` |
| Yandex Mail | `yandex.ru`, `yandex.com`, `ya.ru` |
| Zoho Mail | `zoho.com`, `zoho.eu`, `zoho.com.cn` |
| Fastmail | `fastmail.com` |
| Posteo | `posteo.de` |
| WEB.DE | `web.de` |
| Naver Mail | `naver.com` |
| Seznam Mail | `seznam.cz`, `email.cz` |
| QQ Mail | `qq.com` |
| NetEase Mail | `163.com`, `126.com`, `yeah.net` |

Enterprise mail on your own domain is detected through MX records (Microsoft
365, NetEase Exmail, Alibaba Mail, Coremail, Sina Exmail, Zoho, Fastmail). Any
other domain falls back to `imap.<domain>` / `smtp.<domain>` on port 993/465,
and server settings can always be entered manually. See
[Accounts & Autodetection](../accounts/) for how detection works.

## Gmail

Google no longer accepts your regular account password for IMAP/SMTP. Use an
**App Password** instead:

1. Turn on **2-Step Verification** at
   [myaccount.google.com/security](https://myaccount.google.com/security).
   App Passwords are only available once it is enabled.
2. Open
   [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords)
   (or Security → 2-Step Verification → App passwords).
3. Name it `Pigeon` and create it; Google shows a 16-character password like
   `abcd efgh ijkl mnop`.
4. Sign in to Pigeon with your Gmail address and that 16-character password
   (the spaces are optional).

The same App Password covers both IMAP and SMTP, so receiving and sending work
alike. On a Google Workspace (work or school) account the administrator may
need to allow App Passwords first, and accounts enrolled in the Advanced
Protection Program cannot create them. OAuth sign-in is not supported yet.

## NetEase Mail (163.com, 126.com, yeah.net)

NetEase does not accept your account login password; it requires an
**authorization code** (shown as an “app password”):

1. Sign in to the NetEase webmail ([mail.163.com](https://mail.163.com/),
   [mail.126.com](https://mail.126.com/) or the matching site for your domain).
2. Open **Settings → IMAP/SMTP** and enable the IMAP/SMTP service. NetEase may
   ask you to verify with the Mail Master app first.
3. Generate the authorization code and copy it.
4. Paste that code into the password field when adding the account in Pigeon;
   the same code covers both receiving and sending.

If you regenerate or delete the code in webmail later, update the account
password in Pigeon to match.

## Outlook.com (outlook.com, hotmail.com, live.com, msn.com)

Pigeon **cannot** sign in to Outlook.com. Microsoft has turned off password
sign-in for IMAP, POP and SMTP on Outlook.com accounts and accepts only OAuth2,
which Pigeon does not support yet. This applies to every Outlook.com address,
including `hotmail.com`, `live.com` and `msn.com`.

There is nothing to configure and no password to enter:

- Your **account password** is refused at the login step with
  `Basic authentication is disabled`.
- An **app password** is refused the same way. App passwords are a form of basic
  authentication, so Microsoft's deprecation covers them too.

Use a different mailbox with Pigeon for now. Server settings are still detected
automatically (IMAP `outlook.office365.com:993` SSL/TLS, SMTP
`smtp-mail.outlook.com:587` STARTTLS) in case OAuth2 support arrives later.

Work or school Microsoft 365 accounts on a custom domain are different: they are
managed by an administrator and may still allow password sign-in. Ask your
administrator, or see
[Deprecation of Basic authentication in Exchange Online](https://learn.microsoft.com/en-us/exchange/clients-and-mobile-in-exchange-online/deprecation-of-basic-authentication-exchange-online).
Microsoft's own reference for consumer accounts is
[POP, IMAP, and SMTP settings for Outlook.com](https://support.microsoft.com/en-us/outlook/pop-imap-and-smtp-settings-for-outlook-com).

## Other providers

Policies differ between providers and are not tested exhaustively here, but
the pattern is usually the same: if sign-in fails with an authentication error,
look for an **app password / authorization code / third-party login** option in
the provider's account security settings and use that instead of your login
password. Enterprise domains managed by an administrator may also need IMAP
enabled server-side (or an exception for app passwords) — ask the
administrator if in doubt.