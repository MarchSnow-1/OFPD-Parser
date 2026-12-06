<div align="center">
  <h1 align="center">OFPD-Parser</h1>

  <p>
    Parser and container builder for the <strong>OFPD</strong> protocol data format
  </p>

![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-blue?style=for-the-badge)
[![License](https://img.shields.io/github/license/MarchSnow-1/OFPD-Parser?style=for-the-badge)](LICENSE)
[![GitHub Last Commit](https://img.shields.io/github/last-commit/MarchSnow-1/OFPD-Parser?style=for-the-badge)](https://github.com/MarchSnow-1/OFPD-Parser/commits/main/)
![GitHub Repo stars](https://img.shields.io/github/stars/MarchSnow-1/OFPD-Parser?style=for-the-badge)

[English](README.md) | [简体中文](README_zh-Hans.md)

</div>

---

## Disclaimer

> [!IMPORTANT]
> This project is not affiliated with or endorsed by OverField / INUTAN / NEKOTAN / Sichuan Xingqiling Information Technology Co., Ltd.

Please note:

- This tool reads protocol configuration from a specified client to generate an external OFPD container
- This project is for personal study only; it must not be used for commercial operation or for running a monetised private server
- This project ships and provides no third-party game data, and all rights remain with the rights holder; do not commit or redistribute generated container files
- The project is provided "as is", with the developers and contributors making no warranty of any kind; any consequences of using it rest with the user

**By using this project you confirm that you have read, understood, and accepted the statements above**

## Overview

`OFPD-Parser` (`cmd/ofpd-parser`) reads a local client directory in read-only mode, extracts Protobuf descriptors and static configuration tables into a temporary directory, packages them into a single OFPD container, and deletes the temporary directory on exit

## Prerequisites

- A local client directory containing `launcher_Data` and `GameAssembly.dll`
- Download the prebuilt binary for your platform from [Releases](https://github.com/MarchSnow-1/OFPD-Parser/releases)

## Usage

### Build an OFPD container

Windows:

```powershell
.\ofpd-parser.exe -client "C:\path\to\OverField" -out .\tables.ofpd
```

Linux / macOS:

```bash
./ofpd-parser -client "/path/to/OverField" -out ./tables.ofpd
```

- `-client`: path to the local client directory (required for extraction)
- `-out`: output path for the generated OFPD container (defaults to `./tables.ofpd`)

### Inspect an existing container

```powershell
.\ofpd-parser.exe -inspect .\tables.ofpd
```

- `-inspect`: prints container metadata and sections as indented JSON to stdout without touching any client directory

## Output Sections

An OFPD container written by `-out` holds five sections:

| Section | Type | Contents |
|---|---|---|
| `net_descriptors` | Raw bytes | Network protocol `FileDescriptorSet` |
| `cfg_descriptors` | Raw bytes | Static config `FileDescriptorSet` |
| `tables` | JSON row set | Whitelisted static tables keyed by `Table.Sheet` |
| `texts` | JSON row set | Localized display name sheets (`<lang>.StringItemText`, `<lang>.StringScene` for `zh-Hans`/`zh-Hant`/`en-US`/`ja-JP`/`ko-KR`, plus unprefixed default keys) |
| `scene_assets` | JSON row set | Scene spawn points and mini-game entries (`SceneConfig`, `MiniGame`) |

## Recommended Consumer Version Compatibility Check

`OFPD-Parser` shares its own release version directly with the OFPD container format version it emits (currently `1.2.0`), and records the format version, parser version, and source client asset version in the container header

Consumers loading an OFPD container are recommended to validate the full semantic version (`major.minor.patch`) component by component against their own build target:

- Reject non-full semantic versions (such as `1.1` without a patch segment)
- Require `container.major == target.major`
- Require `container.minor >= target.minor`
- When `container.minor == target.minor`, require `container.patch >= target.patch`

When a container fails the check, prompt the user to regenerate it with a matching version of `OFPD-Parser`

## Project Layout

```
cmd/ofpd-parser     CLI entrypoint and extraction orchestration
internal/build      OFPD container assembly (tables, texts, scene assets, metadata)
pkg/protocoldata    OFPD container codec, inspector, and semver version validation
pkg/unityfs         YooAsset manifest and UnityFS TextAsset reader
pkg/il2cppproto     Network FileDescriptorSet extraction from IL2CPP metadata
docs/               Bilingual module documentation
```

## Documentation

See [docs/README_en-US.md](docs/README_en-US.md) for detailed module documentation covering the CLI pipeline, container builder, and extractor packages

## Build from Source

Building from source requires Go 1.27.4 or later

```powershell
$env:GOMEMLIMIT="2GiB"
go build ./...
go vet ./...
```
