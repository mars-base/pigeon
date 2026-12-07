---
title: 删除邮件
description: 把邮件移入回收站邮箱，或永久删除。
weight: 55
icon: fa-solid fa-trash-can
menus:
  main:
    identifier: docs-delete
    parent: docs
    weight: 55
    params:
      icon: fa-solid fa-trash-can
---

删除是服务器端操作：Pigeon 先在 IMAP 服务器上执行删除，成功后才删除本地缓存行——
请求失败时缓存保持不变。REST API、MCP 的 `delete_message` 工具（见
[MCP Server](../mcp/)）与 Web UI 使用同一套语义。

## Web UI

内置 Web UI 提供同样的入口：阅读器工具栏的垃圾桶按钮、悬停列表行时出现的按钮，
以及打开邮件时按 Delete 键。删除回收站中的邮件会先弹出确认框，因为该操作无法撤销。
账号没有回收站时，请求以 `code: "no_trash"` 失败，UI 会询问是否永久删除，并以
`permanent=true` 重试。

## 移入回收站与永久删除

`DELETE /api/messages/{id}`

```bash
# 移入回收站
curl -X DELETE http://127.0.0.1:8787/api/messages/42

# 永久删除
curl -X DELETE 'http://127.0.0.1:8787/api/messages/42?permanent=true'
```

默认行为是把邮件复制到账号的 `\Trash` 回收站邮箱，再从原邮箱中 expunge；邮件本来就在
回收站中时直接永久删除。传 `permanent=1`（或 `permanent=true`）可跳过回收站复制，
直接永久删除。

是否算「在回收站中」由邮件当前所在邮箱的 `\Trash` 属性决定，而不是路径字符串——
与 Gmail 的语义一致。

## 安全的 expunge

expunge 对 UID 是安全的：服务器支持 `UIDPLUS`（IMAP4rev2 隐含支持）时 Pigeon 使用
`UID EXPUNGE`，只删除目标邮件。没有 UIDPLUS 时退回普通 `EXPUNGE`，若邮箱中已有其他
邮件带 `\Deleted` 标记，则返回 `502` 拒绝操作——该检查在任何改动之前执行，服务器保持
原状。若复制到回收站成功但 expunge 失败，邮件会在服务器上同时存在于两个邮箱，请求
返回 `502`；下次同步会反映真实状态。

## 锁定账号

锁定账号（见 `pigeon account lock`，或在本机 Web UI「设置 → 锁定」中解除）不允许
删除邮件，需先解锁。

## 状态码

| 状态码 | 含义 |
| --- | --- |
| `204` | 已删除，无响应体 |
| `400` | 邮件 ID 非法 |
| `404` | 邮件不存在 |
| `409` | 账号没有回收站邮箱（`code: "no_trash"`，可改用 `permanent=true` 重试）；或邮箱 UIDVALIDITY 已变化——先执行同步 |
| `423` | 账号已锁定——先解锁 |
| `500` | 本地数据库更新失败 |
| `502` | IMAP 操作失败；本地缓存保持不变 |