# internal/build 容器组装包

`internal/build` 负责把临时提取目录中的描述符、二进制静态表和场景 JSON 组装成完整 OFPD 容器，并在返回前重新解码校验

## 1. 入口与自校验

`Build(clientDataDir)`（`internal/build/build.go:53-97`）依次完成：

1. 读取必需的 `pb/net_full_descriptor_set.bytes` 与 `pb/cfg_descriptor_set.bytes`，调用 `protocoldata.DescriptorFiles` 编译配置描述集
2. 调用 `buildTables`（`internal/build/build.go:104`）、`buildTexts`（`internal/build/build.go:160`）、`buildSceneAssets`（`internal/build/build.go:207`）生成三段 JSON 行集
3. 调用 `protocoldata.Encode(ClientDataVersion(clientDataDir), sections)` 写入 5 个段
4. 对生成的字节立即调用 `protocoldata.Decode` 自校验，若编解码不一致直接返回错误

## 2. 静态表与文本白名单

- `protocolTables`（`internal/build/build.go:30-39`）列出服务端运行期依赖的 61 张静态表；任意一张缺失都会让 `buildTables` 报错中止，避免产出残缺容器
- `textSheets`（`internal/build/build.go:44`）当前包含 `StringItemText` 与 `StringScene` 两张显示名子表

## 3. 版本元数据与场景资产

- `ClientDataVersion(clientDir)`（`internal/build/meta.go:18-33`）从 `extract_meta.txt` 读取 `version=` 字段作为容器的 `sourceVersion`，缺失时返回空字符串
- `ParseSceneAsset`（`internal/build/sceneasset.go:108`）与 `SceneAssetRows`（`internal/build/sceneasset.go:168`）解析 `ScenesConfigAsset.json`，兼容 `Born` 与 `Borns` 两种字段名，坐标与旋转按 100 倍定点整数（`fixedPoint`，`internal/build/sceneasset.go:86`）编码为 `SceneConfig` 与 `MiniGame` 行集
