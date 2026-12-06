# cmd/ofpd-parser 命令行入口

`cmd/ofpd-parser` 编排完整的只读提取与容器打包流程，不修改本地客户端目录，也不在工作目录遗留中间提取文件

## 1. 命令行参数

入口定义在 `cmd/ofpd-parser/main.go:56-82`：

| 参数 | 默认值 | 说明 |
|---|---|---|
| `-client` | `""` | 本地客户端目录（含 `launcher_Data` 与 `GameAssembly.dll`），提取模式必填 |
| `-out` | `./tables.ofpd` | 输出的 OFPD 容器文件路径，提取模式不可为空 |
| `-inspect` | `""` | 指定已有 OFPD 容器路径，以缩进 JSON 打印元信息与各段后直接退出，不访问客户端目录 |

## 2. 执行流水线

`run(clientDir, targetPath)`（`cmd/ofpd-parser/main.go:87-101`）按三步顺序执行，并在函数返回前通过 `defer os.RemoveAll(rawDir)` 清理临时目录：

1. `extractAssets`（`cmd/ofpd-parser/main.go:106-169`）：定位最新 YooAsset 清单，按 `targetSpecs`（`cmd/ofpd-parser/main.go:35-54`）筛选 `pb/`、`config/`、`tables/` 三类资源包，经 `unityfs.ExtractTextAssets` 写出 TextAsset，并将版本摘要写入 `extract_meta.txt`
2. `extractNetworkDescriptors`（`cmd/ofpd-parser/main.go:201-224`）：调用 `il2cppproto.ExtractNetworkDescriptorSet` 提取 `enum.proto`、`common.proto`、`player.proto`、`scene_config.proto`，序列化为 `pb/net_full_descriptor_set.bytes`
3. `writeContainer`（`cmd/ofpd-parser/main.go:229-247`）：调用 `build.Build(rawDir)` 组装并自校验 OFPD 容器，最后创建父目录并写入 `targetPath`

## 3. 扩展名补全规则

`assetFileName`（`cmd/ofpd-parser/main.go:174-196`）按目标子目录为无扩展名的 TextAsset 补全后缀：

- `tables`：补 `.bytes`
- `pb`：以 `_set` 结尾补 `.bytes`，其余补 `.lua.txt`
- `config`：首字节为 `{` 或 `[` 时补 `.json`，其余补 `.bytes`
