# Transfer and synchronize data

[Documentation index](README.md) · [Configuration](configuration.md) · [简体中文](zh_CN/usage.md)

Commands accept local paths and `ALIAS/bucket/object` URLs. This example uses the `store` alias:

```sh
printf 'hello OpenStor\n' > hello.txt
openstor-cli ls store
openstor-cli mb store/example
openstor-cli cp hello.txt store/example/hello.txt
openstor-cli cp store/example/hello.txt downloaded.txt
openstor-cli stat store/example/hello.txt
openstor-cli du store/example
```

## Copy, move, and remove

`cp` copies selected objects; it does not delete destination-only objects. Use `--recursive` for prefixes. `mirror` synchronizes source to target and only removes target objects with `--remove`; `--overwrite` permits replacement. Mirroring supports local filesystems and S3 targets supported by OpenStor.

`mv` copies then removes the source. `rm` removes objects; use `--recursive`, `--versions`, and `--bypass` only when the target policy permits them. `--older-than` and `--newer-than` filter by age. `cat` streams object contents.

## Watch and notifications

`openstor-cli watch ALIAS/bucket[/prefix]` and `openstor-cli mirror --watch` use the `listen-notification` API. The server must allow the subscription; notifications on the server side support Webhook targets only.

## Object features

```sh
openstor-cli version enable store/example
openstor-cli version info store/example
openstor-cli tag set store/example/hello.txt purpose=demo
openstor-cli retention set governance 30d store/example/hello.txt
openstor-cli legalhold set store/example/hello.txt
openstor-cli ilm add --expiry-days 30 store/example
openstor-cli share download --expire 1h store/example/hello.txt
```

`encrypt set --algorithm sse-s3` / `encrypt info` / `encrypt clear` configure local SSE-S3. SSE-C is used through `--encrypt-key` or `--encrypt` with customer keys. External KMS/SSE-KMS is not supported and is rejected by the server.

S3 Select/SQL commands were removed and fail as unknown commands. Restore metadata operations use standard S3 `<Days>` restore requests; SELECT-type restore requests are rejected.

## Scripting

Use `--json` for structured output, `--no-color` for stable logs, and `--config-dir` for isolated configuration. `doctor` produces credential-free diagnostics:

```sh
openstor-cli --json --no-color ls store/example
openstor-cli --json doctor --online store
```

Use `openstor-cli COMMAND --help` for the exact flags of the installed build.
