# Embedded UMID runtime-info helpers

These are the official Qoder `umid/runtime-info` SGSDK helpers, embedded so the
Go server can obtain a real machine fingerprint for check-in without installing
Qoder.app or Qoder CLI.

| file | source | sha256 |
| --- | --- | --- |
| `runtime-info-linux-amd64` | Qoder CLI 1.1.47 `qodercli-linux-x64.tar.gz` | `e30b307eaae12680d2f4e220d4d34b0ea4f70355a624d6d55ee916e03f7d7478` |
| `runtime-info-linux-arm64` | Qoder CLI 1.1.47 `qodercli-linux-arm64.tar.gz` | `2df9d2c5aa44cb6c45ad27f493bf3dca2aaf1e067fa0ad6e88c6cad0153329fe` |
| `runtime-info-darwin-arm64` | Qoder.app 0.6.11 `Contents/Resources/umid/runtime-info` | `bcb1ab7f8931549c238b53663c11372435ae6e9d95a9ca7f28528f5032e98d6c` |

`runtime_embed.go` selects one based on GOOS/GOARCH, writes it to a private
cache file, and executes it. `QODER_RUNTIME_INFO` can override the embedded
helper. Linux helpers are dynamically linked and need glibc + `libstdc++6`; the
Docker image installs `libstdc++6`.
