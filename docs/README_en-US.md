# OFPD-Parser Documentation Hub

This directory mirrors the source tree of `OFPD-Parser` with paired bilingual module documentation aligned line by line

## 1. Navigation

| Document | Coverage | Summary |
|---|---|---|
| [cmd/ofpd-parser_en-US.md](cmd/ofpd-parser_en-US.md) | `cmd/ofpd-parser/main.go` | CLI flags, extraction pipeline, temp-dir cleanup, and `-inspect` read-only review |
| [internal/build_en-US.md](internal/build_en-US.md) | `internal/build/{build,meta,sceneasset}.go` | OFPD container assembly, 61-table whitelist, text and scene row sets, self-verification |
| [pkg/extractors_en-US.md](pkg/extractors_en-US.md) | `pkg/unityfs/`, `pkg/il2cppproto/` | YooAsset manifest lookup, UnityFS TextAsset unpacking, IL2CPP descriptor recovery |

## 2. Scope

- `pkg/protocoldata` provides self-contained OFPD container encoding, decoding, inspection, and semver format checks
- This repository is standalone: it converts a local client copy into an OFPD container and tracks no generated container files
