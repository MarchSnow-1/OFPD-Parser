# pkg/unityfs and pkg/il2cppproto Extractor Packages

Both packages read local client files in read-only mode without requiring external tools or a running game process

## 1. pkg/unityfs (YooAsset and UnityFS)

| Function | Location | Role |
|---|---|---|
| `FindLatestManifest(clientDir)` | `pkg/unityfs/yooasset.go:272` | Locates the latest `PackageManifest_*.bytes` file in the client directory |
| `ParseYooManifest(path)` | `pkg/unityfs/yooasset.go:160` | Parses a YooAsset manifest into asset paths and bundle entries |
| `ResolveBundleFile(clientDir, b)` | `pkg/unityfs/yooasset.go:301` | Resolves a manifest bundle entry to its file path on disk |
| `ExtractTextAssets(bundlePath)` | `pkg/unityfs/unityfs.go:133` | Decompresses UnityFS blocks (`decompressChunk`, `pkg/unityfs/unityfs.go:102`) and parses SerializedFiles to extract every `TextAsset` |

## 2. pkg/il2cppproto (IL2CPP Network Descriptor Recovery)

| Function | Location | Role |
|---|---|---|
| `ExtractNetworkDescriptorSet(clientDir, targetNames)` | `pkg/il2cppproto/extract.go:40` | Locates target `.proto` reflection constructors in `GameAssembly.dll` and `global-metadata.dat` to assemble a `FileDescriptorSet` |
| `loadMetadataLiterals(metaPath)` | `pkg/il2cppproto/extract.go:178` | Reads the string literal table from `global-metadata.dat` |
| `parsePData` / `findFunction` | `pkg/il2cppproto/extract.go:209`, `:224` | Parses the PE `.pdata` table to bound each function range |
| `reconstructFileDescriptor` / `tryDecodeDescriptor` | `pkg/il2cppproto/extract.go:234`, `:324` | Collects Base64 descriptor chunks inside the function and decodes/validates them into a `FileDescriptorProto` |
