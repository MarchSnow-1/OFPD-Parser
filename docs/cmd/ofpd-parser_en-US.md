# cmd/ofpd-parser CLI Entrypoint

`cmd/ofpd-parser` orchestrates read-only extraction and container packaging without modifying the local client directory or leaving intermediate files in the workspace

## 1. CLI Flags

Defined in `cmd/ofpd-parser/main.go:56-82`:

| Flag | Default | Description |
|---|---|---|
| `-client` | `""` | Path to the local client directory (containing `launcher_Data` and `GameAssembly.dll`), required for extraction |
| `-out` | `./tables.ofpd` | Output path for the generated OFPD container, must be non-empty in extraction mode |
| `-inspect` | `""` | Path to an existing OFPD container; prints metadata and sections as indented JSON to stdout and exits without touching any client directory |

## 2. Execution Pipeline

`run(clientDir, targetPath)` (`cmd/ofpd-parser/main.go:87-101`) runs three sequential stages and removes the temporary directory via `defer os.RemoveAll(rawDir)` on return:

1. `extractAssets` (`cmd/ofpd-parser/main.go:106-169`): locates the latest YooAsset manifest, filters `pb/`, `config/`, and `tables/` bundles via `targetSpecs` (`cmd/ofpd-parser/main.go:35-54`), unpacks TextAssets through `unityfs.ExtractTextAssets`, and writes the version summary to `extract_meta.txt`
2. `extractNetworkDescriptors` (`cmd/ofpd-parser/main.go:201-224`): calls `il2cppproto.ExtractNetworkDescriptorSet` for `enum.proto`, `common.proto`, `player.proto`, and `scene_config.proto`, then marshals the result to `pb/net_full_descriptor_set.bytes`
3. `writeContainer` (`cmd/ofpd-parser/main.go:229-247`): calls `build.Build(rawDir)` to assemble and self-verify the OFPD container, creates parent directories as needed, and writes `targetPath`

## 3. Filename Extension Rules

`assetFileName` (`cmd/ofpd-parser/main.go:174-196`) appends extensions to extensionless TextAssets by target subdirectory:

- `tables`: appends `.bytes`
- `pb`: appends `.bytes` when ending in `_set`, otherwise `.lua.txt`
- `config`: appends `.json` when the first byte is `{` or `[`, otherwise `.bytes`
