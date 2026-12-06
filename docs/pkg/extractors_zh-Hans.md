# pkg/unityfs 与 pkg/il2cppproto 提取包

两个包均以只读方式解析客户端本地文件，不依赖外部工具或游戏运行期环境

## 1. pkg/unityfs（YooAsset 与 UnityFS）

| 函数 | 位置 | 职责 |
|---|---|---|
| `FindLatestManifest(clientDir)` | `pkg/unityfs/yooasset.go:272` | 在客户端目录中定位最新的 `PackageManifest_*.bytes` 清单文件 |
| `ParseYooManifest(path)` | `pkg/unityfs/yooasset.go:160` | 解析 YooAsset 清单，返回资产路径与资源包条目表 |
| `ResolveBundleFile(clientDir, b)` | `pkg/unityfs/yooasset.go:301` | 将清单中的资源包条目映射到本地磁盘文件 |
| `ExtractTextAssets(bundlePath)` | `pkg/unityfs/unityfs.go:133` | 解压 UnityFS 块（经 `decompressChunk`，`pkg/unityfs/unityfs.go:102`）并解析 SerializedFile 提取全部 `TextAsset` |

## 2. pkg/il2cppproto（IL2CPP 网络描述符还原）

| 函数 | 位置 | 职责 |
|---|---|---|
| `ExtractNetworkDescriptorSet(clientDir, targetNames)` | `pkg/il2cppproto/extract.go:40` | 从 `GameAssembly.dll` 与 `global-metadata.dat` 定位目标 `.proto` 反射构造函数并拼装 `FileDescriptorSet` |
| `loadMetadataLiterals(metaPath)` | `pkg/il2cppproto/extract.go:178` | 读取 `global-metadata.dat` 中的字符串字面量表 |
| `parsePData` / `findFunction` | `pkg/il2cppproto/extract.go:209`、`:224` | 解析 PE `.pdata` 表定位函数边界，限定扫描范围 |
| `reconstructFileDescriptor` / `tryDecodeDescriptor` | `pkg/il2cppproto/extract.go:234`、`:324` | 从函数内提取 Base64 分片并解码验证为 `FileDescriptorProto` |
