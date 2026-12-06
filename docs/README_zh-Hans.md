# OFPD-Parser 文档总入口

本目录按源码目录结构组织 `OFPD-Parser` 的双语模块文档，每篇文档成对维护并保持中英文逐行对齐

## 1. 文档导航

| 文档 | 覆盖范围 | 说明 |
|---|---|---|
| [cmd/ofpd-parser_zh-Hans.md](cmd/ofpd-parser_zh-Hans.md) | `cmd/ofpd-parser/main.go` | CLI 参数、提取流水线、临时目录清理与 `-inspect` 只读审阅 |
| [internal/build_zh-Hans.md](internal/build_zh-Hans.md) | `internal/build/{build,meta,sceneasset}.go` | OFPD 容器组装、61 张表白名单、文本与场景出生点行集、自校验 |
| [pkg/extractors_zh-Hans.md](pkg/extractors_zh-Hans.md) | `pkg/unityfs/`、`pkg/il2cppproto/` | YooAsset 清单定位、UnityFS TextAsset 解包、IL2CPP 网络描述符还原 |

## 2. 职责范围

- `pkg/protocoldata` 内置完整的 OFPD 容器编解码、只读审阅与语义化版本校验实现
- 本仓库完全独立运行，只负责将本地客户端副本转换为 OFPD 容器，不提交任何生成的容器文件
