# Try OpenStor CLI with a local OpenStor server

[Documentation index](README.md) · [简体中文](zh_CN/quickstart.md)

This guide starts a disposable local OpenStor server, configures an alias, and verifies S3 transfer and management calls.

## Start a server

Use a local OpenStor binary or container image reachable on loopback. Set your own startup credentials and keep the data directory temporary:

```sh
export OPENSTOR_ROOT_USER=openstoradmin
export OPENSTOR_ROOT_PASSWORD='change-this-local-password'
openstor server /tmp/openstor-quickstart-data \
  --address 127.0.0.1:9000 --console-address 127.0.0.1:9001
```

Port 9000 serves the S3 API. Port 9001 serves Admin v3 management routes and the OpenStor Console; the management client uses root URLs such as `http://127.0.0.1:9001`, not console page paths. For a single-listener deployment omit `--console-address`.

## Configure an alias and transfer data

In another terminal, use an isolated configuration directory:

```sh
export OPENSTOR_CLI_CONFIG_DIR="$PWD/openstor-cli-config"
openstor-cli alias set store http://127.0.0.1:9000 \
  --api S3v4 --path on --admin-url http://127.0.0.1:9001
# Supply the startup credentials when prompted.
openstor-cli ls store
openstor-cli mb store/example
printf 'Hello from OpenStor\n' > hello.txt
openstor-cli cp hello.txt store/example/hello.txt
openstor-cli cp store/example/hello.txt downloaded.txt
cmp hello.txt downloaded.txt
openstor-cli stat store/example/hello.txt
openstor-cli admin info store
```

Use HTTPS when traffic crosses an untrusted network. The local HTTP example is only for loopback evaluation. The configuration directory contains credentials; protect it and remove it when finished.

Continue with [configuration](configuration.md), [usage](usage.md), or [administration](administration.md).
