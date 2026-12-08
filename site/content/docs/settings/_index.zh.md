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
  "notifyNewMail": false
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
切到前台。与该设置无关，标签页标题也会显示未读徽标——`(12) Pigeon`——统计
各账号收件箱的未读总数，每次同步后更新。

浏览器只在安全上下文中提供通知：`http://127.0.0.1` 与 `http://localhost`
访问时可直接使用。从其他机器经明文 HTTP 访问 Pigeon 时，请配置 HTTPS
反向代理（见[安全与部署](../security/)）；非安全上下文下 Firefox 与 Chrome
都不会发送通知。