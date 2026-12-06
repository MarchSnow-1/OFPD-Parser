# internal/build Container Assembly Package

`internal/build` turns extracted descriptors, binary static tables, and scene JSON in the temporary directory into a complete OFPD container and decodes it back for verification

## 1. Entrypoint and Self-Verification

`Build(clientDataDir)` (`internal/build/build.go:53-97`) runs four steps:

1. Reads required `pb/net_full_descriptor_set.bytes` and `pb/cfg_descriptor_set.bytes`, compiling the config descriptor set via `protocoldata.DescriptorFiles`
2. Calls `buildTables` (`internal/build/build.go:104`), `buildTexts` (`internal/build/build.go:160`), and `buildSceneAssets` (`internal/build/build.go:207`) to produce the three JSON row-set sections
3. Calls `protocoldata.Encode(ClientDataVersion(clientDataDir), sections)` to write all five sections
4. Immediately calls `protocoldata.Decode` on the encoded bytes so any encoder/decoder mismatch fails before writing to disk

## 2. Table and Text Whitelists

- `protocolTables` (`internal/build/build.go:30-39`) lists the 61 static tables required by the server; any missing table causes `buildTables` to fail instead of emitting an incomplete container
- `textSheets` (`internal/build/build.go:44`) currently includes `StringItemText` and `StringScene` for display names

## 3. Version Metadata and Scene Assets

- `ClientDataVersion(clientDir)` (`internal/build/meta.go:18-33`) reads the `version=` line from `extract_meta.txt` as the container's `sourceVersion`, returning an empty string when absent
- `ParseSceneAsset` (`internal/build/sceneasset.go:108`) and `SceneAssetRows` (`internal/build/sceneasset.go:168`) parse `ScenesConfigAsset.json`, accepting both `Born` and `Borns` keys and scaling coordinates and rotations by 100 into fixed-point integers (`fixedPoint`, `internal/build/sceneasset.go:86`) for the `SceneConfig` and `MiniGame` row sets
