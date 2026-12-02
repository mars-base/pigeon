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
| Outlook.com / Microsoft 365 | `outlook.com`, `hotmail.com`, `live.com`, `msn.com` |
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