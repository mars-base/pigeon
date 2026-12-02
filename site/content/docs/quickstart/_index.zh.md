---
title: 快速开始
description: 安装 Pigeon、启动服务并添加第一个邮箱账号。
weight: 10
icon: fa-solid fa-rocket
menus:
  main:
    identifier: docs-quickstart
    parent: docs
    weight: 10
    params:
      icon: fa-solid fa-rocket
---

几分钟内让 Pigeon 运行起来并拉取第一批邮件。

## 安装与启动

Linux 下一键安装（自动识别 x86_64 / aarch64，下载最新 release 并放入
`/usr/local/bin` 或 `~/.local/bin`）：

```bash
curl -fsSL https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.sh | bash
```

指定版本或安装目录：`bash -s -- --version v0.1.0 --prefix ~/.local/bin`。
也可以从源码构建：`make build && sudo install -m 0755 pigeon /usr/local/bin/`。

启动服务：

```bash
pigeon serve      # http://127.0.0.1:8787
```

## API Token

首次启动时 Pigeon 会创建 `~/.config/pigeon` 数据目录、生成加密密钥，并打印一次
初始 API Token：

```
level=INFO msg="created initial API token (shown once, keep it safe)" token=pigeon_…
level=INFO msg="pigeon is listening" url=http://127.0.0.1:8787
```

请保存好这个 Token——浏览器登录与远程客户端都会用到（本机回环访问除外）。

## 打开浏览器

访问 http://127.0.0.1:8787，如提示输入 API Token 就粘贴启动日志中的 Token，
然后输入邮箱地址与密码添加账号（Gmail 需应用专用密码，QQ 邮箱 / 163 需授权码）。
Pigeon 会自动识别服务商配置并加载最近一周的邮件。