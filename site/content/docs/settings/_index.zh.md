---
title: 客户端设置
description: 读取与修改所有浏览器共用的 Web 界面设置。
weight: 85
icon: fa-solid fa-sliders
menus:
  main:
    identifier: docs-settings
    parent: docs
    weight: 85
    params:
      icon: fa-solid fa-sliders
---

客户端设置保存在服务端的 SQLite 数据库中，因此访问同一 Pigeon 实例的所有
浏览器共用同一份语言、自动同步频率与阅读器偏好。首次启动时会自动创建数据库
并写入默认值。

## 设置对象

```json
{
  "lang": "en",
  "refreshIntervalMs": 60000,
  "imagesBanner": false,
  "groupBySender": false,
  "threadView": false,
  "serverSyncIntervalMs": 0,
  "notifyNewMail": false,
  "proxyEnabled": false,
  "proxyType": "socks5",
  "proxyHost": "",
  "proxyPort": 1080,
  "proxyUsername": "",
  "proxyPasswordSet": false
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `lang` | string | Web 界面语言：`en` 或 `zh`，默认 `en`。 |
| `refreshIntervalMs` | integer | 页面打开期间自动同步邮箱的频率，`0` 表示关闭自动同步。默认 `60000`（每分钟）。 |
| `imagesBanner` | boolean | 打开邮件时自动加载远程图片；关闭时拦截远程图片，并在正文顶部显示带「显示图片」按钮的提示条。默认 `false`。 |
| `groupBySender` | boolean | 将邮件列表按发件人聚合为每个发件人一行。点击某行后右侧显示该发件人的全部邮件，点击单封邮件在原地展开阅读。默认 `false`。 |
| `threadView` | boolean | 在普通邮箱列表里把同一会话的回复合并为一行。搜索结果、星标邮件与统一收件箱保持平铺。默认 `false`。 |
| `serverSyncIntervalMs` | integer | `pigeon serve` 在服务端后台同步各账号收件箱的频率，无需打开浏览器。`0` 表示关闭，默认 `0`。 |
| `notifyNewMail` | boolean | 自动同步收到新邮件时弹出浏览器通知。需要通知权限，页面需保持打开。默认 `false`。 |
| `proxyEnabled` | boolean | 让与邮箱服务商的连接走出站代理。默认 `false`。 |
| `proxyType` | string | `socks5` 或 `http`（HTTP `CONNECT`）。默认 `socks5`。 |
| `proxyHost` | string | 代理主机名或 IP，不要带协议头。默认为空。 |
| `proxyPort` | integer | 代理端口，1–65535。默认 `1080`。 |
| `proxyUsername` | string | 代理用户名，可选。默认为空。 |
| `proxyPasswordSet` | boolean | 只读：是否已保存代理密码。密码本身绝不返回。 |

`refreshIntervalMs` 允许的取值：`0`（关闭）、`30000`、`60000`、`120000`、
`300000`、`900000`。`serverSyncIntervalMs` 允许的取值：`0`（关闭）、
`300000`（5 分钟）、`900000`（15 分钟）、`1800000`（30 分钟）、`3600000`（1 小时）。

## 读取设置

`GET /api/settings`

```bash
curl http://127.0.0.1:8787/api/settings
```

## 修改设置

`PUT /api/settings` — 只需传入要修改的字段，未传入的保持原值。返回修改后的
完整设置对象。

```bash
curl -X PUT http://127.0.0.1:8787/api/settings \
  -H 'Content-Type: application/json' \
  -d '{"lang": "zh", "refreshIntervalMs": 300000}'
```

非法的语言或不受支持的频率返回 `400 Bad Request`。

## 出站代理

Pigeon 可以让与邮箱服务商的连接都走同一个代理。入口在「**设置 → 网络**」，
与其他设置一样点「完成」才保存——保存后下一次连接即生效，无需重启。

支持两种协议：

| 协议 | 握手 | 认证 |
| --- | --- | --- |
| `socks5` | SOCKS5（RFC 1928） | 可选 RFC 1929 用户名密码 |
| `http` | HTTP `CONNECT` | 可选 HTTP Basic |

**走代理的：** IMAP（同步、抓取、移动、删除）、SMTP（发信），以及添加账号时
自动探测服务商所用的主机探测——仅限被勾选的账号（见下）。

**不走代理的：** 更新检查（GitHub），以及为内嵌服务商数据库提供依据的
DNS MX 查询。MX 查询只用来确定该用**内嵌**的哪一条服务商记录，代理它会破坏
企业 split-horizon DNS 与内网解析器。

### 按账号启用代理

代理本身只配置一次，但**哪些账号使用它按账号决定**——海外的 Gmail 账号可能
需要它，而国内账号不走代理反而更快。列表在「**设置 → 网络**」代理表单下方：
勾选某个账号，它的 IMAP 与 SMTP 流量就走代理；不勾选则直连。新添加的账号
默认不勾选。

每个账号带一个 `useProxy` 布尔字段，因此该选择是按账号的，修改账号的其他
字段也不会影响它：

```bash
curl -X PATCH http://127.0.0.1:8787/api/accounts/1 \
  -H 'Content-Type: application/json' \
  -d '{"useProxy": true}'
```

与 `locked` 一样，`useProxy` 只允许从本机回环修改——它决定该账号的凭据是否
经第三方服务器转发。未勾选的账号**完全不会读取**代理配置，因此一个配置错误
或不可达的代理不可能影响到它。

唯一的例外是服务商探测：它在账号尚未添加完成时运行，此时没有可供参考的
账号级开关，因此始终跟随全局设置。

**升级。** 升级前就已启用代理的安装，升级后所有既有账号仍保持走代理；
按账号的回填只在升级那一刻执行一次。

**域名解析。** 使用 SOCKS5 时，Pigeon 总是把主机名交给代理去解析，而不在本地
解析（即 `socks5h` 语义），因此本地解析器不会看到邮件主机名。代价是：只有
本地解析器能解析的邮件主机无法通过代理访问。这种情况请改用 HTTP `CONNECT`
或直连。

**密码只写。** 密码以 AES-256-GCM 加密存放在单独的 `settings_secret` 表中
（见[安全与部署](../security/#凭据静态存储)），不会出现在
`GET /api/settings` 的响应里——接口只返回 `proxyPasswordSet`——也不会写入任何
日志或错误信息。Web 界面里重新打开面板时密码框始终为空：留空即保持已保存的
密码，点「删除已保存的密码」则清除它。

**仅限本机。** 因为代理决定了哪个服务器会收到你的邮件凭据，`proxy*` 字段
只允许在运行 Pigeon 的本机（`127.0.0.1`）修改。其他来源的请求只要带上其中
任意一个字段就返回 `403 Forbidden`，Web 界面也会把该页置灰并给出说明。
按账号的 `useProxy` 字段同样受此限制。

```bash
curl -X PUT http://127.0.0.1:8787/api/settings \
  -H 'Content-Type: application/json' \
  -d '{"proxyEnabled": true, "proxyType": "socks5", "proxyHost": "127.0.0.1", "proxyPort": 1080}'
```

`proxyPassword` 只在需要设置或清除时才传：不传表示保持原值，传 `""` 表示
删除。不一致的组合——启用但主机为空、未知协议、端口超出 1–65535——返回
`400 Bad Request`，且不会写入任何内容。

**代理不可达时** Pigeon 会明确报错，而不会回退到直连：悄悄绕过你为隐私而
配置的代理，比报错更糟。错误信息会点明代理与失败阶段，例如
`proxy socks5 127.0.0.1:1080: auth to imap.example.com:993: …`。由于 Web 界面
本身通过回环提供服务，你随时可以打开 `http://127.0.0.1:8787` 取消勾选来恢复。
最后的兜底手段：

```bash
sqlite3 ~/.pigeon/pigeon.db "UPDATE settings SET value='false' WHERE key='proxyEnabled'"
```

## 账号签名

每个账号的签名在 Web 界面「**设置 → 账号**」页编辑：每张账号卡片在显示名
下方有签名文本域。与其他设置一样，面板打开期间的修改只是预览——点「完成」
才保存（按 `Esc` 关闭会丢弃修改）——保存时向 `PATCH /api/accounts/{id}` 发送
`{"signature": "…"}`。

签名属于账号（不在设置对象里，所有浏览器共用）。清空文本域即保存空签名。
Web UI 会把签名加到新邮件和回复中；REST API 不会自动添加。签名出现的位置见
[发信 → 签名与富文本](../send/#签名与富文本)。

## 会话视图

`threadView` 把普通邮箱列表切换为每个会话一行。行内显示最新主题、参与者、
最新摘要、邮件封数与未读圆点；点击后在阅读器里按旧→新堆叠展示整个会话，
并把其中的未读邮件标为已读。回复、转发、星标、删除均作用于单封邮件，方向键
（↑/↓、`k`/`j`）在会话行之间移动。会话视图开启时会隐藏多选；
**搜索结果、星标邮件与统一收件箱始终平铺展示**。

Web 界面的开关位于「**设置 → 阅读 → 会话视图**」，与其他设置一样点「完成」
才保存（按 `Esc` 关闭会丢弃修改）。数据来自
`GET /api/mailboxes/{id}/threads`，分组规则与响应结构见
[邮件 → 列出会话](../messages/#列出会话线程)。

## 服务端后台同步

`serverSyncIntervalMs` 让 `pigeon serve` 进程自行定时同步各账号收件箱，
即使没有打开浏览器，邮件也会持续收进来（并保持 REST API 与 MCP 的本地
缓存在最新状态）。Web 界面入口在「**设置 → 常规 → 后台同步（服务端）**」，
可选关闭、5、15、30、60 分钟；与其他设置一样点「完成」才保存。

后台同步是协作式的：每个账号的同步与用户触发的同步共用同一把全局锁，
浏览器操作进行中时后台会**跳过本轮**（记录日志，下个周期重试），保证页面
上的操作始终优先。设置每个周期都会重新读取——开启或修改无需重启即可生效；
关闭状态下服务端每分钟轮询一次，以便及时感知开启。出错（凭据失效、服务商
不可达等）只写入服务端日志，不会中断循环。

## 新邮件通知

`notifyNewMail` 让 Web 界面在自动同步拉到新邮件时弹出浏览器通知——把 Pigeon
放在后台标签页时尤其有用。在「**设置 → 常规 → 新邮件通知**」勾选时会立即
请求浏览器的通知权限；若权限被拒绝（或浏览器不支持），复选框会回滚，设置
保持不变。与其他设置一样，仍然点「完成」才保存。

通知由页面本身发出：Pigeon 不使用 Service Worker，也没有推送服务，因此
**页面必须保持打开**（最小化或放在后台标签页均可——开启通知后，标签页隐藏
时自动同步仍会继续）。每条通知显示账号与新邮件数量，点击会把 Pigeon 标签页
切到前台。

浏览器只在安全上下文中提供通知：`http://127.0.0.1` 与 `http://localhost`
访问时可直接使用。从其他机器经明文 HTTP 访问 Pigeon 时，请配置 HTTPS
反向代理（见[安全与部署](../security/)）；非安全上下文下 Firefox 与 Chrome
都不会发送通知。