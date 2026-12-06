// 本文件从本地元数据摘要中读取资源版本，供 OFPD 容器记录来源版本
//
// This file reads the resource version from the local metadata summary so the OFPD container records its source version

package build

import (
	"os"
	"path/filepath"
	"strings"
)

// ClientDataVersion 从 clientDir/extract_meta.txt 读取 version 字段
// 文件不存在或没有版本行时返回空字符串，调用方据此跳过版本比较而不是猜测版本
//
// ClientDataVersion reads the version field from clientDir/extract_meta.txt
// It returns an empty string when the file or the version line is absent, so callers skip the comparison instead of guessing
func ClientDataVersion(clientDir string) string {
	if clientDir == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(clientDir, "extract_meta.txt"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if version, ok := strings.CutPrefix(line, "version="); ok {
			return strings.TrimSpace(version)
		}
	}
	return ""
}
