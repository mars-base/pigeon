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
  "groupBySender": false
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `lang` | string | Web 界面语言：`en` 或 `zh`，默认 `en`。 |
| `refreshIntervalMs` | integer | 页面打开期间自动同步邮箱的频率，`0` 表示关闭自动同步。默认 `60000`（每分钟）。 |
| `imagesBanner` | boolean | 打开邮件时自动加载远程图片；关闭时拦截远程图片，并在正文顶部显示带「显示图片」按钮的提示条。默认 `false`。 |
| `groupBySender` | boolean | 将邮件列表按发件人聚合为每个发件人一行。点击某行后右侧显示该发件人的全部邮件，点击单封邮件在原地展开阅读。默认 `false`。 |

`refreshIntervalMs` 允许的取值：`0`（关闭）、`30000`、`60000`、`120000`、
`300000`、`900000`。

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