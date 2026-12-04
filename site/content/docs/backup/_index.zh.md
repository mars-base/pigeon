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

## 参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-o` | `./pigeon-backup-<时间戳>.tar.gz` | 输出文件；必须不存在 |
| `--data` | `~/.pigeon` | 数据目录 |

缺少 `pigeon.db` 或 `secret.key` 时命令会直接报错：为现有数据库新建密钥只会
产出一个永远无法解密旧密码的归档。输出文件权限为 `0600`，绝不覆盖已有文件，
失败时会删除半成品。

## 安全提示

**归档里包含解密邮件密码的密钥，请像对待密码一样对待它。** 异地保存前建议再
加密（例如 `age` 或 `gpg`），搬运后可用 `manifest.json` 里的校验和确认完整性：

```bash
sha256sum pigeon.db secret.key   # 与 manifest.json 对比
```

## 恢复备份

1. 停止运行中的服务器。
2. 把归档解包到数据目录，覆盖旧的数据库与密钥。先删除残留的 WAL 文件，避免
   旧预写日志污染恢复后的数据库：

   ```bash
   cd ~/.pigeon
   rm -f pigeon.db pigeon.db-wal pigeon.db-shm secret.key
   tar -xzf /path/to/pigeon-backup-20261204-153005.tar.gz
   ```

3. 重新启动 `pigeon serve`。

归档保留每个文件的 `0600` 权限；请用运行 Pigeon 的同一用户解包。