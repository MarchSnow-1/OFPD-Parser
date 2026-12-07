<div align="center">
  <h1 align="center">OFPD-Parser</h1>

  <p>
    <strong>OFPD</strong> 协议数据容器格式解析与构建工具
  </p>

![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-blue?style=for-the-badge)
[![License](https://img.shields.io/github/license/MarchSnow-1/OFPD-Parser?style=for-the-badge)](LICENSE)
[![GitHub Last Commit](https://img.shields.io/github/last-commit/MarchSnow-1/OFPD-Parser?style=for-the-badge)](https://github.com/MarchSnow-1/OFPD-Parser/commits/main/)
![GitHub Repo stars](https://img.shields.io/github/stars/MarchSnow-1/OFPD-Parser?style=for-the-badge)

[English](README.md) | [简体中文](README_zh-Hans.md)

</div>

---

## 免责声明

> [!IMPORTANT]
> This project is not affiliated with or endorsed by OverField / INUTAN / NEKOTAN / Sichuan Xingqiling Information Technology Co., Ltd.

使用须知：

- 本工具通过读取指定客户端的协议配置来生成外部 OFPD 容器
- 本项目仅限个人学习, 不得用于任何商业运营或盈利性私服架设
- 本项目不内置、不提供任何第三方游戏数据, 相关权利归权利人所有; 请勿提交或二次分发生成的容器产物
- 项目按“原样”提供, 开发者/贡献者不对项目作任何保证, 使用本项目产生的任何后果均由使用者自行承担

**使用本项目即表示您已阅读、理解并同意以上声明**

## 项目简介

`OFPD-Parser`(`cmd/ofpd-parser`) 以只读方式解析本地客户端目录, 将协议描述符与静态配置表暂存到临时目录, 组装成单个 OFPD 容器后自动清理临时目录

## 前置条件

- 本地客户端副本目录(内含 `launcher_Data` 与 `GameAssembly.dll`)
- 从 [Releases](https://github.com/MarchSnow-1/OFPD-Parser/releases) 页面下载对应平台的预编译二进制文件

## 使用方法

### 生成 OFPD 容器

Windows：

```powershell
.\ofpd-parser.exe -client "C:\path\to\OverField" -out .\tables.ofpd
```

Linux / macOS：

```bash
./ofpd-parser -client "/path/to/OverField" -out ./tables.ofpd
```

- `-client`：本地客户端目录路径(提取模式必填)
- `-out`：输出 OFPD 容器路径(默认为 `./tables.ofpd`)

### 审阅已有容器

```powershell
.\ofpd-parser.exe -inspect .\tables.ofpd
```

- `-inspect`：只读模式, 将容器元信息与各段以缩进 JSON 输出到标准输出, 不接触客户端目录

## 输出段说明

`-out` 写出的 OFPD 容器包含五个数据段：

| 段名 | 类型 | 内容 |
|---|---|---|
| `net_descriptors` | 原始字节 | 网络协议 `FileDescriptorSet` |
| `cfg_descriptors` | 原始字节 | 静态配置表 `FileDescriptorSet` |
| `tables` | JSON 行集 | 白名单静态表, 键为 `表名.子表名` |
| `texts` | JSON 行集 | 多语言显示名子表(`zh-Hans`/`zh-Hant`/`en-US`/`ja-JP`/`ko-KR` 的 `<lang>.StringItemText` 与 `<lang>.StringScene`, 并保留无前缀默认键) |
| `scene_assets` | JSON 行集 | 场景出生点与小游戏条目(`SceneConfig`、`MiniGame`) |

## 推荐的接入方版本兼容判断规则

`OFPD-Parser` 自身的版本号直接与解析产出的 OFPD 容器格式版本一致 (当前为 `1.3.0`), 容器头部会同时记录格式版本、解析器版本与来源客户端资源版本

接入方加载 OFPD 容器时, 建议将容器头部版本按完整语义化版本 (`major.minor.patch`) 拆分并与自身目标版本逐段比对：

- 拒绝非完整三段语义化版本(例如缺少修订号的 `1.1`)
- 要求主版本一致：`container.major == target.major`
- 要求次版本不低于目标：`container.minor >= target.minor`
- 次版本相同时, 要求修订版本不低于目标：`container.patch >= target.patch`

校验不通过时直接报错退出, 并提示使用对应版本的 `OFPD-Parser` 重新生成容器

## 目录结构

```
cmd/ofpd-parser     命令行入口与提取编排
internal/build      OFPD 容器组装(静态表、文本、场景资产、版本元数据)
pkg/protocoldata    OFPD 容器编解码、只读审阅与语义化版本校验
pkg/unityfs         YooAsset 清单与 UnityFS TextAsset 读取
pkg/il2cppproto     从 IL2CPP 元数据提取网络 FileDescriptorSet
docs/               双语模块文档
```

## 文档

更多关于命令行流水线、容器组装与提取包的细节见 [docs/README_zh-Hans.md](docs/README_zh-Hans.md)

## 从源码构建

从源码构建需要 Go 1.27.4 及以上版本

```powershell
$env:GOMEMLIMIT="2GiB"
go build ./...
go vet ./...
```
