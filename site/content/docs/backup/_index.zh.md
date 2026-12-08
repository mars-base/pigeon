---
title: 数据备份
description: 把数据库、secret.key 与清单打包成一个归档，并安全地恢复。
weight: 18
icon: fa-solid fa-box-archive
menus:
  main:
    identifier: docs-backup
    parent: docs
    weight: 18
    params:
      icon: fa-solid fa-box-archive
---

`pigeon backup` 生成恢复实例所需的 gzip 压缩 tar 归档。它只通过 CLI 提供——
不经过服务器与 API，而是像 `pigeon digest` 一样直接打开数据目录。

```bash
pigeon backup                        # 生成 ./pigeon-backup-YYYYMMDD-HHMMSS.tar.gz
pigeon backup -o /backup/pigeon.tar.gz
pigeon backup --to-dir /backup/pigeon   # 时间戳归档写入该目录
```

## 归档内容

| 文件 | 内容 |
| --- | --- |
| `pigeon.db` | SQLite 一致性快照：账号、缓存的邮件、附件、设置与 Token |
| `secret.key` | 解密账号密码的 AES-256-GCM 密钥 |
| `manifest.json` | 归档格式版本、应用版本、创建时间与各文件的 SHA-256 校验和 |

`<数据目录>/logs` 下的运行日志不包含在内。

快照使用 SQLite 的 `VACUUM INTO` 生成，因此备份期间服务器可以继续运行。邮箱
较大时建议在低峰执行——长时间快照会推迟 WAL checkpoint。

## 注意事项

**不要手动复制 `pigeon.db` 当备份（`cp`、`rsync`、`scp`、只对单文件打快照等
都不行）。** Pigeon 的 SQLite 运行在 WAL 模式，最近的写入可能还在
`pigeon.db-wal` 里：只拷 `pigeon.db` 会丢数据；在服务器持续写入时逐个拷
`.db`/`-wal`/`-shm` 还可能拿到读写交错的不一致快照，`integrity_check` 都可能
直接失败。备份一律使用 `pigeon backup`——`VACUUM INTO` 产出的是事务一致的
快照，服务器运行中也可以执行。

如果确实只能做文件级复制，请先停掉 `pigeon serve` / `pigeon mcp`，再复制整个
数据目录（至少要把 `pigeon.db` 和当时存在的 `pigeon.db-wal`、`pigeon.db-shm`
一起复制）。

快照会写在输出文件所在的文件系统上，因此该处需要约等于数据库大小的可用空间。
在线备份对服务几乎没有影响：快照本身只读，`pigeon backup` 只在打开数据库时
持有毫秒级的写锁。

## 参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-o` | `./pigeon-backup-<时间戳>.tar.gz` | 输出文件；必须不存在；不能与 `--to-dir` 同时使用 |
| `--to-dir` | — | 时间戳归档写入的目录；不存在时创建（`0700`）；可单独使用，无需 `-o` |
| `--data` | `~/.pigeon` | 数据目录 |

缺少 `pigeon.db` 或 `secret.key` 时命令会直接报错：为现有数据库新建密钥只会
产出一个永远无法解密旧密码的归档。输出文件权限为 `0600`，绝不覆盖已有文件，
失败时会删除半成品。

## 示例

### 集中保存备份

```bash
pigeon backup --to-dir /backup/pigeon
# → /backup/pigeon/pigeon-backup-20261208-103241.tar.gz
```

`--to-dir` 在目录不存在时以 `0700` 创建，并沿用时间戳文件名，无需再给 `-o`。

### 备份服务器上的数据目录

```bash
sudo -u pigeon pigeon backup --data /srv/pigeon --to-dir /backup/pigeon
# 等价的写法：用环境变量指定数据目录
PIGEON_DATA=/srv/pigeon pigeon backup --to-dir /backup/pigeon
```

请用拥有数据目录的用户执行；显式 `--data`（或 `PIGEON_DATA`）让命令不再依赖
当前工作目录。

### 用 cron 每天备份

```cron
# /etc/cron.d/pigeon-backup — 每天 03:17 备份，30 天后清理
17 3 * * * pigeon /usr/local/bin/pigeon backup --data /srv/pigeon --to-dir /backup/pigeon
30 3 * * * pigeon find /backup/pigeon -name 'pigeon-backup-*.tar.gz' -mtime +30 -delete
```

cron 的 `PATH` 很精简，请写绝对路径；显式 `--data`/`--to-dir` 可避免依赖工作
目录。邮件量大的实例请错开高峰（见上文注意事项）。

### 异地保存前加密归档

```bash
age -r age1ql3z7hjy54pw3hyww5a… \
  -o /backup/pigeon/pigeon-backup-20261208-103241.tar.gz.age \
  /backup/pigeon/pigeon-backup-20261208-103241.tar.gz
```

归档里含 `secret.key`，离开本机前请先加密（也可用 `gpg`）。

### 不恢复也能检查归档

```bash
tar tzf pigeon-backup-20261208-103241.tar.gz            # pigeon.db、secret.key、manifest.json
mkdir /tmp/pigeon-check
tar xzf pigeon-backup-20261208-103241.tar.gz -C /tmp/pigeon-check
cd /tmp/pigeon-check && sha256sum pigeon.db secret.key   # 与 manifest.json 对照
rm -rf /tmp/pigeon-check                                 # 密钥刚被解包到这里，用完即删
```

## 安全提示

**归档里包含解密邮件密码的密钥，请像对待密码一样对待它。** 异地保存前建议再
加密（例如 `age` 或 `gpg`），搬运后可用 `manifest.json` 里的校验和确认完整性：

```bash
sha256sum pigeon.db secret.key   # 与 manifest.json 对比
```

## 恢复备份

用 `pigeon restore` 把备份解包回数据目录：

```bash
pigeon restore -f pigeon-backup-20261204-153005.tar.gz            # 恢复到 ~/.pigeon
pigeon restore --data /srv/pigeon -f /backup/pigeon.tar.gz
```

它会先用 `manifest.json` 里的 SHA-256 校验每个文件，确认 `secret.key` 为
32 字节、数据库通过 SQLite 的 `integrity_check`，全部通过后才写入。目标
目录里不能已有 `pigeon.db`、`secret.key` 或残留的 `-wal`/`-shm` 文件——命令
会拒绝而不是覆盖。目标目录不存在时会以 `0700` 创建。

覆盖已有实例的典型流程：

1. 停止运行中的服务器（`pigeon serve` / `pigeon mcp`）。
2. 移走或删除旧的状态文件：

   ```bash
   cd ~/.pigeon
   rm -f pigeon.db pigeon.db-wal pigeon.db-shm secret.key
   ```

3. 恢复并重新启动：

   ```bash
   pigeon restore -f /path/to/pigeon-backup-20261204-153005.tar.gz
   pigeon serve
   ```

归档保留每个文件的 `0600` 权限；请用运行 Pigeon 的同一用户执行恢复。归档
本身就是普通 tar.gz，也可以手动解包。

### 恢复到并行实例

```bash
pigeon restore --data /srv/pigeon-test -f /backup/pigeon/pigeon-backup-20261208-103241.tar.gz
PIGEON_DATA=/srv/pigeon-test pigeon serve --addr 127.0.0.1:8788
```

恢复到新路径即可在不碰线上实例的前提下翻看旧邮件。目标目录不能已有
`pigeon.db`、`secret.key` 或残留的 `-wal`/`-shm` 文件。看完后停掉测试服务器
并删除该目录。