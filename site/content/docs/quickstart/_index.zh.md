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

Linux 与 macOS —— 一条命令，自动识别 x86_64 / arm64，下载最新 release 并放入
`/usr/local/bin` 或 `~/.local/bin`：

```bash
curl -fsSL https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.sh | bash
```

Windows —— 在 PowerShell 里同样一条命令，无需管理员权限：仅对当前用户安装，
并在桌面与开始菜单各留一个 **Pigeon-Mail** 图标：

```powershell
irm https://raw.githubusercontent.com/mars-base/pigeon/main/scripts/install.ps1 | iex
```

双击该图标即可启动并自动打开浏览器——没有需要一直开着的命令行窗口。要卸载，
先退出 Pigeon，再删除 `%LOCALAPPDATA%\Pigeon-Mail` 与两个快捷方式。

指定版本或安装目录：`bash -s -- --version v0.1.0 --prefix ~/.local/bin`，
Windows 上则是 `-Version v0.1.0 -Prefix C:\Pigeon`。
也可以从源码构建：`make build && sudo install -m 0755 pigeon /usr/local/bin/`。

启动服务：

```bash
pigeon serve      # http://127.0.0.1:8787
```

要让它在终端关闭后继续运行，就把它放到后台：

```bash
nohup pigeon serve >/dev/null 2>&1 &
```

两种方式日志都写入 `~/.pigeon/logs/pigeon-YYYY-MM-DD.log`，所以重定向掉输出
不会丢任何东西。用 `pkill -x pigeon` 停止。

## API Token

首次启动时 Pigeon 会创建 `~/.pigeon` 数据目录、生成加密密钥，并把初始
API Token 写入日志文件——只写这一次：

```
level=INFO msg="created initial API token (shown once, keep it safe)" token=pigeon_…
level=INFO msg="pigeon is listening" url=http://127.0.0.1:8787
```

`pigeon serve` 只打印它监听的 URL，上面这些日志行写入
`~/.pigeon/logs/pigeon-YYYY-MM-DD.log`。请保存好这个 Token——浏览器登录与远程
客户端都会用到（本机回环访问除外）。丢了就用 `pigeon token create --name web`
再建一个。

## 打开浏览器

Pigeon 会自动打开 http://127.0.0.1:8787。若没有打开，手动访问该地址，如提示
输入 API Token 就粘贴上面日志里的 Token，然后输入邮箱地址与密码添加账号
（Gmail 需应用专用密码，QQ 邮箱 / 163 需授权码）。
Pigeon 会自动识别服务商配置并加载最近一周的邮件。