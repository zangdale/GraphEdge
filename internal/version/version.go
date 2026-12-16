package version

import (
	"runtime/debug"
	"strings"
)

// Name 项目名称（对外展示）。
const Name = "万象图录"

// Slug 命令行、Docker、MCP 配置等英文标识（仓库目录名常为 GraphEdge）。
const Slug = "graphedge"

// Version 可由 -ldflags -X 注入（CI 短 SHA）；未注入时用构建信息里的 vcs.revision。
var Version = "dev"

func Display() string {
	if v := strings.TrimSpace(Version); v != "" && v != "dev" {
		return v
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		rev, dirty := "", ""
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				rev = s.Value
				if len(rev) > 8 {
					rev = rev[:8]
				}
			case "vcs.modified":
				if s.Value == "true" {
					dirty = "+"
				}
			}
		}
		if rev != "" {
			return rev + dirty
		}
	}
	return "dev"
}
