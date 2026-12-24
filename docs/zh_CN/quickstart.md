# 在本机试用 OpenStor CLI

[文档目录](README.md) · [English](../quickstart.md)

本指南启动一次性本机 OpenStor 服务，配置别名并验证 S3 传输和管理操作。

```sh
export OPENSTOR_ROOT_USER=openstoradmin
export OPENSTOR_ROOT_PASSWORD='change-this-local-password'
openstor server /tmp/openstor-quickstart-data \
  --address 127.0.0.1:9000 --console-address 127.0.0.1:9001
```

9000 提供 S3 API；9001 提供 Admin v3 管理入口与 OpenStor Console。管理客户端使用服务根地址，不填写控制台页面路径。单端口部署省略 `--console-address`。

在另一终端使用独立配置目录：

```sh
export OPENSTOR_CLI_CONFIG_DIR="$PWD/openstor-cli-config"
openstor-cli alias set store http://127.0.0.1:9000 \
  --api S3v4 --path on --admin-url http://127.0.0.1:9001
# 按提示输入启动凭据。
openstor-cli ls store
openstor-cli mb store/example
printf 'Hello from OpenStor\n' > hello.txt
openstor-cli cp hello.txt store/example/hello.txt
openstor-cli cp store/example/hello.txt downloaded.txt
cmp hello.txt downloaded.txt
openstor-cli stat store/example/hello.txt
openstor-cli admin info store
```

跨不可信网络使用 HTTPS。配置目录包含凭据，请保护并在完成后清理。后续阅读[配置](configuration.md)、[常用操作](usage.md)和[管理](administration.md)。
