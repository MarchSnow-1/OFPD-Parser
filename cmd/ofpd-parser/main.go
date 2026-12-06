// 本文件是 OFPD 协议数据容器的命令行解析入口，以只读方式读取本地配置与描述符并打包为 OFPD 容器
// 中间结果暂存于临时目录，容器生成后自动清理
//
// This file is the CLI entrypoint for building OFPD protocol data containers from local configuration and descriptor files in read-only mode
// Intermediate files live in a temporary directory and are removed once the container is written
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/proto"

	"ofpd-parser/internal/build"
	"ofpd-parser/pkg/il2cppproto"
	"ofpd-parser/pkg/unityfs"
	"ofpd-parser/pkg/protocoldata"
)

// bundleSpec 描述一类需要从资源包中提取的资源及其落盘子目录
//
// bundleSpec describes one kind of asset to pull out of the resource bundles and the subdirectory it lands in
type bundleSpec struct {
	subdir string
	match  func(assetPath string) bool
}

// targetSpecs 按业务用途筛选包含协议描述集、场景配置和静态数值表的目标资源包
//
// targetSpecs filters the bundles holding Protobuf descriptor sets, scene configs and static data tables
var targetSpecs = []bundleSpec{
	{
		subdir: "pb",
		match: func(p string) bool {
			return strings.HasPrefix(p, "Assets/ResBundle/XLuaScripts/")
		},
	},
	{
		subdir: "config",
		match: func(p string) bool {
			return strings.HasPrefix(p, "Assets/ResBundle/Config/")
		},
	},
	{
		subdir: "tables",
		match: func(p string) bool {
			return strings.HasPrefix(p, "Assets/Development/Excel/Scripts/PBStaticConfigure/ResBundle/PBStaticConfigure/")
		},
	},
}

// version 是解析器版本号，默认与产出的 OFPD 容器格式版本一致，发版构建可通过 -ldflags 注入
//
// version is the parser version, defaulting to the emitted OFPD container format version and overridable via -ldflags
var version = protocoldata.ContainerFormat

func main() {
	clientDir := flag.String("client", "", "Path to local OverField client directory containing launcher_Data")
	containerPath := flag.String("out", "./tables.ofpd", "Path of the OFPD container to write")
	inspectPath := flag.String("inspect", "", "Print an existing protocol data container as readable JSON and exit")
	flag.Parse()

	// 只读审阅模式不接触客户端目录
	//
	// The read-only review mode never touches the client directory
	if *inspectPath != "" {
		if err := protocoldata.Inspect(*inspectPath, os.Stdout); err != nil {
			log.Fatalf("inspect %s: %v", *inspectPath, err)
		}
		return
	}

	if *clientDir == "" {
		log.Fatal("missing required -client flag (example: -client /path/to/OverField)")
	}
	if *containerPath == "" {
		log.Fatal("missing required -out flag (example: -client /path/to/OverField -out ./tables.ofpd)")
	}

	if err := run(*clientDir, *containerPath); err != nil {
		log.Fatalf("%v", err)
	}
}

// run 把客户端解析成协议数据容器并写入目标路径，中间目录用临时目录承载并在结束时删除
//
// run renders the client into a protocol data container at targetPath, keeping the intermediate directory in a temporary location that is removed on return
func run(clientDir, targetPath string) error {
	rawDir, err := os.MkdirTemp("", "ofpd-parser-")
	if err != nil {
		return fmt.Errorf("create temporary directory: %w", err)
	}
	defer os.RemoveAll(rawDir)

	if err := extractAssets(clientDir, rawDir); err != nil {
		return err
	}
	if err := extractNetworkDescriptors(clientDir, rawDir); err != nil {
		return err
	}
	return writeContainer(rawDir, targetPath)
}

// extractAssets 按 targetSpecs 遍历资源包并写出其中的 TextAsset
//
// extractAssets walks the resource bundles selected by targetSpecs and writes out their TextAssets
func extractAssets(clientDir, rawDir string) error {
	manifestPath, err := unityfs.FindLatestManifest(clientDir)
	if err != nil {
		return fmt.Errorf("find manifest: %w", err)
	}
	log.Printf("Using YooAsset manifest: %s", manifestPath)

	manifest, err := unityfs.ParseYooManifest(manifestPath)
	if err != nil {
		return fmt.Errorf("parse manifest: %w", err)
	}
	log.Printf("Manifest loaded: package=%s version=%s assets=%d bundles=%d",
		manifest.PackageName, manifest.PackageVersion, len(manifest.Assets), len(manifest.Bundles))

	seenBundles := make(map[int32]string)
	for _, a := range manifest.Assets {
		for _, sp := range targetSpecs {
			if sp.match(a.AssetPath) {
				seenBundles[a.BundleID] = sp.subdir
				break
			}
		}
	}

	total := 0
	for bid, subdir := range seenBundles {
		b := manifest.Bundles[bid]
		bPath, err := unityfs.ResolveBundleFile(clientDir, b)
		if err != nil {
			log.Printf("WARN: %v", err)
			continue
		}
		log.Printf("Extracting bundle [%s] (%s, %d bytes) -> %s/", b.BundleName, filepath.Base(bPath), b.FileSize, subdir)

		textAssets, err := unityfs.ExtractTextAssets(bPath)
		if err != nil {
			return fmt.Errorf("extract bundle %s: %w", b.BundleName, err)
		}

		dstDir := filepath.Join(rawDir, subdir)
		if err := os.MkdirAll(dstDir, 0o755); err != nil {
			return fmt.Errorf("mkdir %s: %w", dstDir, err)
		}
		for _, ta := range textAssets {
			outPath := filepath.Join(dstDir, assetFileName(subdir, ta.Name, ta.Data))
			if err := os.WriteFile(outPath, ta.Data, 0o644); err != nil {
				return fmt.Errorf("write %s: %w", outPath, err)
			}
			total++
		}
		log.Printf("  -> extracted %d TextAssets from %s", len(textAssets), b.BundleName)
	}

	// 版本摘要写入临时目录，供容器记录来源版本
	//
	// The version summary lands in the temporary directory so the container can record its source version
	meta := fmt.Sprintf("package=%s\nversion=%s\nmanifest=%s\nextracted_assets=%d\n",
		manifest.PackageName, manifest.PackageVersion, filepath.Base(manifestPath), total)
	if err := os.WriteFile(filepath.Join(rawDir, "extract_meta.txt"), []byte(meta), 0o644); err != nil {
		return fmt.Errorf("write extract_meta.txt: %w", err)
	}
	log.Printf("Extracted %d files from %s", total, manifestPath)
	return nil
}

// assetFileName 为不同子目录的 TextAsset 补上合适的扩展名
//
// assetFileName appends the extension appropriate for each subdirectory to a TextAsset name
func assetFileName(subdir, name string, data []byte) string {
	switch subdir {
	case "tables":
		if !strings.HasSuffix(name, ".bytes") {
			return name + ".bytes"
		}
	case "pb":
		if !strings.Contains(name, ".") {
			if strings.HasSuffix(name, "_set") {
				return name + ".bytes"
			}
			return name + ".lua.txt"
		}
	case "config":
		if !strings.Contains(name, ".") {
			if len(data) > 0 && (data[0] == '{' || data[0] == '[') {
				return name + ".json"
			}
			return name + ".bytes"
		}
	}
	return name
}

// extractNetworkDescriptors 读取本地协议描述元数据并组装网络协议描述集
//
// extractNetworkDescriptors reads local protocol descriptor metadata and assembles the network descriptor set
func extractNetworkDescriptors(clientDir, rawDir string) error {
	targets := []string{"enum.proto", "common.proto", "player.proto", "scene_config.proto"}
	log.Printf("Extracting network descriptors (%s) from GameAssembly.dll...", strings.Join(targets, ", "))

	fds, err := il2cppproto.ExtractNetworkDescriptorSet(clientDir, targets)
	if err != nil {
		return fmt.Errorf("extract network descriptors: %w", err)
	}
	raw, err := proto.Marshal(fds)
	if err != nil {
		return fmt.Errorf("marshal FileDescriptorSet: %w", err)
	}

	pbDir := filepath.Join(rawDir, "pb")
	if err := os.MkdirAll(pbDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", pbDir, err)
	}
	descPath := filepath.Join(pbDir, "net_full_descriptor_set.bytes")
	if err := os.WriteFile(descPath, raw, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", descPath, err)
	}
	log.Printf("Wrote network FileDescriptorSet (%d files, %d bytes)", len(fds.File), len(raw))
	return nil
}

// writeContainer 把临时目录解析成协议数据容器并写到目标路径
//
// writeContainer renders the temporary directory into a protocol data container at the target path
func writeContainer(rawDir, targetPath string) error {
	if build.ClientDataVersion(rawDir) == "" {
		log.Printf("WARN: client version metadata is missing, the container records an empty source version")
	}
	container, err := build.BuildWithProducer(rawDir, version)
	if err != nil {
		return fmt.Errorf("build protocol data: %w", err)
	}
	if dir := filepath.Dir(targetPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create directory %s: %w", dir, err)
		}
	}
	if err := os.WriteFile(targetPath, container, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", targetPath, err)
	}
	log.Printf("Protocol data written to %s (%d bytes)", targetPath, len(container))
	return nil
}
