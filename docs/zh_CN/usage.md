# 传输与同步数据

[文档目录](README.md) · [配置](configuration.md) · [English](../usage.md)

命令接受本地路径或 `别名/桶/对象` 地址：

```sh
printf 'hello OpenStor\n' > hello.txt
openstor-cli ls store
openstor-cli mb store/example
openstor-cli cp hello.txt store/example/hello.txt
openstor-cli cp store/example/hello.txt downloaded.txt
openstor-cli stat store/example/hello.txt
openstor-cli du store/example
```

`cp` 不会删除目标端多余对象；递归使用 `--recursive`。`mirror` 同步源与目标，仅在指定 `--remove` 时删除目标对象，`--overwrite` 允许覆盖。`watch` 与 `mirror --watch` 使用服务端 `listen-notification`；服务端通知目标仅支持 Webhook。`version`、`tag`、`retention`、`legalhold`、`ilm`、`share`、`encrypt` 等支持保留的对象功能；`encrypt` 仅支持本地 SSE-S3，SSE-C 通过客户密钥参数使用。外部 KMS/SSE-KMS 会被拒绝。

`sql`/S3 Select 已移除；RestoreObject 仅支持标准 `<Days>` 类型，SELECT 类型会被拒绝。脚本中使用 `--json`、`--no-color` 和独立 `--config-dir`；`doctor` 输出不包含凭据。具体参数以 `openstor-cli COMMAND --help` 为准。
