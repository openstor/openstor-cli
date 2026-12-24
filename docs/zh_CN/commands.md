# 命令参考

[文档目录](README.md) · [管理](administration.md) · [English](../commands.md)

使用 `openstor-cli --help` 与 `openstor-cli COMMAND --help` 查看当前构建的参数。

- 数据操作：`ls`、`cp`、`mv`、`rm`、`cat`、`find`、`stat`、`du`、`diff`、`mirror`、`watch`、`share`、`mb`、`rb`、`anonymous`。
- 对象与桶功能：`version`、`tag`、`retention`、`legalhold`、`ilm`、`replicate`、`event`、`encrypt`。
- 别名与诊断：`alias set|list|remove`、`doctor`、`doctor --online`、`admin trace|console|profile`。
- 管理：`admin service|info|user|group|policy|config|profile|top|trace|console|prometheus|bucket`。`admin bucket remote` 管理 Replication/ILM 远端目标，`admin bucket quota` 管理桶配额。

已移除且不可用：`sql`、`update`、`config` 导入/迁移组、`admin kms`、`admin subnet`、`admin health`、`admin report`、`admin heal`、`alias add`、`mirror --force`、`admin prometheus generate --metrics-type legacy`、`admin console --type openstor`。Replication/ILM 通过 CLI 与 Server Admin API 管理，控制台不提供对应页面。
